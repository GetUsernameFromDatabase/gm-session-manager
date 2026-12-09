package web

import (
	"context"
	"fmt"
	"net/http"
	"slices"

	"github.com/gin-gonic/gin"

	"gm-session-manager/internal/db/sqlc"
	"gm-session-manager/internal/hub"
	"gm-session-manager/internal/perm"
	"gm-session-manager/internal/route"
	"gm-session-manager/internal/web/core"
	"gm-session-manager/internal/web/views"
)

// The display window is public: the GM putting a picture there is showing it
// to the table, so its page, its picture and its websocket need no login.

// queryDisplay marks the websocket of a display window, which sees nothing
// but its campaign's [views.LiveDisplay].
const queryDisplay = "display"

// displayForm is the GM's pick; an empty kind clears the display.
type displayForm struct {
	Kind string `form:"kind" validate:"omitempty,oneof=image attachment join"`
	ID   int64  `form:"id"`
}

// displayFile is where a resolved pick's picture comes from.
type displayFile struct {
	link string           // an external image link to redirect to
	att  *sqlc.Attachment // an uploaded file to serve
	join bool             // the campaign's join QR code
}

// resolvePick loads what pick shows in campaignID. found is false when it
// shows nothing (any more): the picture is gone, in another campaign, or not
// an image.
func (a *App) resolvePick(
	ctx context.Context,
	campaignID int64,
	pick displayPick,
) (views.DisplayView, displayFile, bool, error) {
	v := views.DisplayView{CampaignID: campaignID}
	var f displayFile
	key := pick.key()
	switch pick.Kind {
	case views.DisplayImage:
		img, err := a.Store.GetImage(ctx, pick.ID)
		if err != nil || img.CampaignID != campaignID {
			return v, f, false, core.NotFoundIsNil(err)
		}
		v.Name = img.Name
		key += ":" + perm.ImageVersion(img.Url, img.AttachmentID)
		if img.AttachmentID.Valid {
			att, err := a.Store.GetAttachment(ctx, img.AttachmentID.Int64)
			if err != nil {
				return v, f, false, core.NotFoundIsNil(err)
			}
			f.att = &att
		} else {
			f.link = img.Url.String
		}
	case views.DisplayAttachment:
		att, err := a.Store.GetAttachment(ctx, pick.ID)
		if err != nil || att.CampaignID != campaignID || !slices.Contains(inlineTypes, att.Mime) {
			return v, f, false, core.NotFoundIsNil(err)
		}
		// Only what the GM may read: never a picture in a player's private block.
		block, err := a.attachmentBlock(ctx, att)
		if err != nil || !perm.CanReadAttachment(perm.GM, block) {
			return v, f, false, err
		}
		v.Name, f.att = att.Name, &att
	case views.DisplayJoin:
		v.Name, f.join = "Join", true
	default:
		return v, f, false, nil
	}
	v.Pick, v.Src = pick.key(), views.DisplaySrc(campaignID, key)
	return v, f, true, nil
}

// displayState resolves the campaign's current pick, with its picture
// source and the key a picture request must name.
func (a *App) displayState(
	ctx context.Context,
	campaignID int64,
) (views.DisplayView, displayFile, error) {
	camp, err := a.Store.GetCampaign(ctx, campaignID)
	if err != nil {
		return views.DisplayView{}, displayFile{}, err
	}
	st, _ := a.state.get()
	v := views.DisplayView{CampaignID: campaignID, Campaign: camp.Name}
	pick, ok := st.Display[campaignID]
	if !ok {
		return v, displayFile{}, nil
	}
	shown, f, found, err := a.resolvePick(ctx, campaignID, pick)
	if err != nil || !found {
		return v, displayFile{}, err
	}
	shown.Campaign = camp.Name
	return shown, f, nil
}

// displayView is the campaign's display as anyone sees it.
func (a *App) displayView(ctx context.Context, campaignID int64) (views.DisplayView, error) {
	v, _, err := a.displayState(ctx, campaignID)
	return v, err
}

// loadDisplayLive is the display marker (id = campaign), for anyone.
func (a *App) loadDisplayLive(ctx context.Context, _ viewerCtx, k liveKey) (liveView, error) {
	v, err := a.displayView(ctx, k.num())
	if err != nil {
		return liveView{}, core.NotFoundIsNil(err)
	}
	return liveView{
		html:  views.DisplayMarker(v),
		shape: views.DisplayMarker(v.Shape()),
		hot:   v.Hot,
		ok:    true,
	}, nil
}

// displayPage is the display window, for anyone.
func (a *App) displayPage(c *gin.Context) error {
	id, ok := a.IDParam(c, "campaign")
	if !ok {
		return nil
	}
	// The position first: what the page shows is read after it, so no change is missed.
	epoch, seq := a.Hub.Position()
	v, err := a.displayView(c.Request.Context(), id)
	if err != nil {
		return err
	}
	ws := views.WS{
		URL:   fmt.Sprintf("%s?%s=%d&%s=1", route.WS, queryCampaign, id, queryDisplay),
		Epoch: epoch,
		Seq:   seq,
	}
	a.Render(c, http.StatusOK, views.DisplayPage(v, ws))
	return nil
}

// displayPicture serves the campaign's current pick to anyone. The version
// in the query must be the current one, so a stale address is a 404 and the
// answer can be cached for good.
func (a *App) displayPicture(c *gin.Context) error {
	id, ok := a.IDParam(c, "campaign")
	if !ok {
		return nil
	}
	v, f, err := a.displayState(c.Request.Context(), id)
	if err != nil {
		return err
	}
	if v.Pick == "" || c.Query("v") == "" || v.Src != views.DisplaySrc(id, c.Query("v")) {
		a.Fail(c, http.StatusNotFound, "Not found.")
		return nil
	}
	switch {
	case f.att != nil:
		a.serveAttachment(c, *f.att, cacheForever)
	case f.join:
		// The code follows the host's address, so it is never cached.
		c.Header("Cache-Control", "no-store")
		c.Redirect(http.StatusFound, views.JoinQRSrc(id))
	default:
		c.Header("Cache-Control", cacheForever)
		c.Redirect(http.StatusFound, f.link)
	}
	return nil
}

// setDisplayPick is the GM's pick (or clearing) of the display window.
func (a *App) setDisplayPick(c *gin.Context) error {
	id, ok := a.IDParam(c, "campaign")
	if !ok {
		return nil
	}
	if _, _, ok := a.CampaignAccess(c, id); !ok {
		return nil
	}
	var form displayForm
	if !a.BindForm(c, &form) {
		return nil
	}
	var pick *displayPick
	if form.Kind != "" {
		p := displayPick(form)
		if p.Kind == views.DisplayJoin {
			p.ID = 0
		}
		_, _, found, err := a.resolvePick(c.Request.Context(), id, p)
		if err != nil {
			return err
		}
		if !found {
			return core.Userf("That picture is not one of this campaign's images.")
		}
		pick = &p
	}
	if err := a.setDisplay(id, pick); err != nil {
		return err
	}
	a.Hub.Publish(id, hub.Topic{Kind: hub.TopicDisplay, ID: id})
	c.Status(http.StatusNoContent)
	return nil
}
