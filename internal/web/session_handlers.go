package web

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/mileusna/useragent"
	qrcode "github.com/skip2/go-qrcode"

	"gm-session-manager/internal/auth"
	"gm-session-manager/internal/db/sqlc"
	"gm-session-manager/internal/hub"
	"gm-session-manager/internal/perm"
	"gm-session-manager/internal/route"
	"gm-session-manager/internal/web/core"
	"gm-session-manager/internal/web/views"
)

type adminLoginForm struct {
	Username string `form:"username" validate:"required"`
	Password string `form:"password" validate:"required"`
}

type nameForm struct {
	Name string `form:"name" validate:"required,max=100"`
}

// playerForm is who a visitor says they are, shown to the GM with a join
// request and kept only in memory.
type playerForm struct {
	Player string `form:"player" validate:"required,max=12"`
}

// home sends everyone where they belong: the GM to the campaigns, a player
// to their character, a visitor to the join flow.
func (a *App) home(c *gin.Context) error {
	w, err := a.Whoami(c)
	if err != nil {
		return err
	}
	switch {
	case w.IsGM():
		campaigns, err := a.Store.ListCampaigns(c.Request.Context())
		if err != nil {
			return err
		}
		unread, err := a.unreadReports()
		if err != nil {
			return err
		}
		// Capped like the Download and Mark read requests that carry these names.
		fb := views.FeedbackBox{Path: a.feedbackPath()}
		for _, r := range unread[:min(len(unread), maxFeedbackShown)] {
			fb.Unread = append(fb.Unread, r.folder)
		}
		a.Render(
			c,
			http.StatusOK,
			views.GMHome(
				a.Layout(w, "Campaigns", views.NavHome, nil, false),
				campaigns,
				a.joinInfo(0),
				fb,
			),
		)
	case w.Character != nil:
		c.Redirect(http.StatusSeeOther, route.Path(route.Character, w.Character.ID))
	case a.Player:
		c.Redirect(http.StatusSeeOther, route.AtHome)
	default:
		c.Redirect(http.StatusSeeOther, route.Join)
	}
	return nil
}

// joinURLs are the addresses players can reach this host at, ending in path.
func (a *App) joinURLs(path string) []string {
	var out []string
	for _, ip := range a.LANIPs {
		out = append(
			out,
			fmt.Sprintf("https://%s%s", net.JoinHostPort(ip.String(), fmt.Sprint(a.Port)), path),
		)
	}
	return out
}

// joinPath is where players land: the campaign's join page, or the campaign
// list when campaignID is 0.
func joinPath(campaignID int64) string {
	if campaignID == 0 {
		return route.Join
	}
	return route.Path(route.JoinCampaign, campaignID)
}

func (a *App) joinInfo(campaignID int64) views.JoinInfo {
	return views.JoinInfo{
		URLs:        a.joinURLs(joinPath(campaignID)),
		QR:          views.JoinQRSrc(campaignID),
		Fingerprint: a.Fingerprint,
	}
}

// queryCampaign picks the campaign a join QR code leads to ([views.JoinQRSrc]).
const queryCampaign = "campaign"

// qrSize is the join QR code's width in pixels.
const qrSize = 256

// joinQR is the QR code for the first join address, shown on the GM page.
func (a *App) joinQR(c *gin.Context) error {
	var campaignID int64
	if v := c.Query(queryCampaign); v != "" {
		id, err := strconv.ParseInt(v, 10, 64)
		if err != nil || id <= 0 {
			c.Status(http.StatusBadRequest)
			return nil
		}
		campaignID = id
	}
	urls := a.joinURLs(joinPath(campaignID))
	if len(urls) == 0 {
		c.Status(http.StatusNotFound)
		return nil
	}
	png, err := qrcode.Encode(urls[0], qrcode.Medium, qrSize)
	if err != nil {
		return err
	}
	c.Header("Cache-Control", "no-cache")
	c.Data(http.StatusOK, "image/png", png)
	return nil
}

const titleAdminLogin = "GM login"

func (a *App) adminLoginForm(c *gin.Context) {
	if auth.FromContext(c).Session != nil {
		c.Redirect(http.StatusSeeOther, route.Home)
		return
	}
	a.Render(c, http.StatusOK, views.AdminLogin(views.Layout{Title: titleAdminLogin}, ""))
}

// adminLogin creates an admin session for a device that knows the .env
// credentials. A device that already has a session must log out first: a
// device holds one session, and its role is chosen at login.
func (a *App) adminLogin(c *gin.Context) error {
	if auth.FromContext(c).Session != nil {
		c.AbortWithStatus(http.StatusConflict)
		return nil
	}

	var form adminLoginForm
	if err := c.ShouldBind(&form); err != nil {
		a.Render(
			c,
			http.StatusBadRequest,
			views.AdminLogin(
				views.Layout{Title: titleAdminLogin},
				"Enter a username and password.",
			),
		)
		return nil
	}

	token, _, err := a.Auth.LoginAdmin(c.Request.Context(), form.Username, form.Password)
	if errors.Is(err, auth.ErrBadCredentials) {
		a.Render(
			c,
			http.StatusUnauthorized,
			views.AdminLogin(views.Layout{Title: titleAdminLogin}, "Wrong username or password."),
		)
		return nil
	}
	if err != nil {
		return err
	}

	a.Auth.SetCookie(c, token)
	c.Redirect(http.StatusSeeOther, route.Home)
	return nil
}

// logout deletes this device's session row, the same thing a kick does. On
// localhost this is also how a player switches back to admin.
func (a *App) logout(c *gin.Context) error {
	if err := a.dropSession(c); err != nil {
		return err
	}
	a.Auth.ClearCookie(c)
	c.Redirect(http.StatusSeeOther, route.Home)
	return nil
}

// visitorOnly refuses join actions from a device that already has a role.
func visitorOnly(c *gin.Context) bool {
	if auth.FromContext(c).Session != nil {
		c.Redirect(http.StatusSeeOther, route.Home)
		return false
	}
	return true
}

func (a *App) joinCampaigns(c *gin.Context) error {
	if !visitorOnly(c) {
		return nil
	}
	campaigns, err := a.Store.ListCampaigns(c.Request.Context())
	if err != nil {
		return err
	}
	if len(campaigns) == 1 {
		c.Redirect(http.StatusSeeOther, joinPath(campaigns[0].ID))
		return nil
	}
	a.Render(c, http.StatusOK, views.JoinCampaigns(views.Layout{Title: "Join"}, campaigns))
	return nil
}

func (a *App) joinCharacters(c *gin.Context) {
	if !visitorOnly(c) {
		return
	}
	camp, ok := a.joinCampaign(c)
	if !ok {
		return
	}
	a.renderJoinCharacters(c, http.StatusOK, camp, "")
}

func (a *App) renderJoinCharacters(c *gin.Context, status int, camp sqlc.Campaign, msg string) {
	chars, err := a.Store.ListCharactersByCampaign(c.Request.Context(), camp.ID)
	if err != nil {
		a.ServerError(c, err)
		return
	}
	a.Render(c, status, views.JoinCharacters(views.Layout{Title: camp.Name}, camp, chars, msg))
}

func (a *App) joinCampaign(c *gin.Context) (sqlc.Campaign, bool) {
	id, ok := a.IDParam(c, "campaign")
	if !ok {
		return sqlc.Campaign{}, false
	}
	camp, err := a.Store.GetCampaign(c.Request.Context(), id)
	return camp, a.Found(c, err)
}

// joinCreate creates a character. With open_join the session is created at
// once; otherwise the request waits for the GM like a claim.
func (a *App) joinCreate(c *gin.Context) error {
	if !visitorOnly(c) {
		return nil
	}
	camp, ok := a.joinCampaign(c)
	if !ok {
		return nil
	}
	var form nameForm
	if err := c.ShouldBind(&form); err != nil {
		a.renderJoinCharacters(
			c,
			http.StatusUnprocessableEntity,
			camp,
			"Give your character a name (up to 100 characters).",
		)
		return nil
	}
	name := strings.TrimSpace(form.Name)
	if !camp.OpenJoin {
		a.startRequest(c, camp, hub.PendingCreate, 0, name)
		return nil
	}
	id, err := a.createAndLogin(c, camp.ID, name)
	if err != nil {
		return err
	}
	c.Redirect(http.StatusSeeOther, wizardPath(id, wizardSteps[0].Key))
	return nil
}

// createAndLogin creates a character and a session for it on this device,
// returning the character's id.
func (a *App) createAndLogin(c *gin.Context, campaignID int64, name string) (int64, error) {
	ctx := c.Request.Context()
	sheet, err := newSheetJSON()
	if err != nil {
		return 0, err
	}
	ch, err := a.Store.CreateCharacterWithSheet(ctx, sqlc.CreateCharacterWithSheetParams{
		CampaignID: campaignID, Name: name, System: gameSystem, SheetJson: sheet,
	})
	if err != nil {
		return 0, err
	}
	if err := a.login(c, ch); err != nil {
		if delErr := a.Store.DeleteCharacter(ctx, ch.ID); delErr != nil {
			slog.Error("delete character after failed login", "character", ch.ID, "err", delErr)
		}
		return 0, err
	}
	return ch.ID, nil
}

func (a *App) login(c *gin.Context, ch sqlc.Character) error {
	token, _, err := a.Auth.IssuePlayer(c.Request.Context(), ch.ID)
	if err != nil {
		return err
	}
	a.Auth.SetCookie(c, token)
	a.Hub.Publish(ch.CampaignID, hub.Topic{Kind: hub.TopicCampaign, ID: ch.CampaignID})
	return nil
}

func (a *App) joinClaim(c *gin.Context) error {
	if !visitorOnly(c) {
		return nil
	}
	camp, ok := a.joinCampaign(c)
	if !ok {
		return nil
	}
	charID, ok := a.IDParam(c, "character")
	if !ok {
		return nil
	}
	ch, err := a.Store.GetCharacter(c.Request.Context(), charID)
	if err != nil {
		return err
	}
	if ch.CampaignID != camp.ID {
		a.Fail(c, http.StatusNotFound, "Not found.")
		return nil
	}
	a.startRequest(c, camp, hub.PendingClaim, ch.ID, ch.Name)
	return nil
}

// startRequest records a pending request and shows the waiting page, whose
// websocket keeps the request alive.
func (a *App) startRequest(
	c *gin.Context,
	camp sqlc.Campaign,
	kind hub.PendingKind,
	characterID int64,
	name string,
) {
	var form playerForm
	if err := c.ShouldBind(&form); err != nil {
		a.renderJoinCharacters(
			c,
			http.StatusUnprocessableEntity,
			camp,
			"Tell the GM your name (up to 12 characters).",
		)
		return
	}
	ua := useragent.Parse(c.Request.UserAgent())
	addr, _, err := net.SplitHostPort(c.Request.RemoteAddr)
	if err != nil {
		addr = c.Request.RemoteAddr
	}
	p, ok := a.Hub.AddPending(hub.Pending{
		Addr:         addr,
		CampaignID:   camp.ID,
		CampaignName: camp.Name,
		Kind:         kind,
		CharacterID:  characterID,
		Name:         name,
		Player:       strings.TrimSpace(form.Player),
		Device:       userAgentSummary(ua),
		Phone:        ua.Mobile,
		Host:         lanHostname(c.Request.Context(), c.Request.RemoteAddr),
	})
	if !ok {
		a.renderJoinCharacters(
			c,
			http.StatusTooManyRequests,
			camp,
			"Too many people are waiting to join. Ask the GM to answer the requests first.",
		)
		return
	}
	epoch, seq := a.Hub.Position()
	l := views.Layout{
		Title: "Waiting",
		WS:    &views.WS{URL: route.WS + "?pending=" + p.Secret, Epoch: epoch, Seq: seq},
	}
	a.Render(
		c,
		http.StatusOK,
		views.JoinWaiting(l, views.Waiting{Secret: p.Secret, Name: p.Name, State: stateWaiting}),
	)
}

// requestGone answers an approval whose character or campaign was deleted.
const requestGone = "That character or campaign is gone. Please ask again."

// completeRequest redeems an approved request: the session is created and
// the cookie set on the device that asked.
func (a *App) completeRequest(c *gin.Context) error {
	if auth.FromContext(c).Session != nil {
		c.AbortWithStatus(http.StatusConflict)
		return nil
	}
	p, ok := a.Hub.TakeApproved(c.PostForm("secret"))
	if !ok {
		a.Fail(c, http.StatusNotFound, "That request is no longer waiting. Please ask again.")
		return nil
	}
	var err error
	next := route.Home
	if p.Kind == hub.PendingCreate {
		// Deleted while the request waited (TestCompleteRequestGone).
		if _, gerr := a.Store.GetCampaign(
			c.Request.Context(),
			p.CampaignID,
		); errors.Is(
			gerr,
			sql.ErrNoRows,
		) {
			a.Fail(c, http.StatusNotFound, requestGone)
			return nil
		} else if gerr != nil {
			return gerr
		}
		var id int64
		id, err = a.createAndLogin(c, p.CampaignID, p.Name)
		next = wizardPath(id, wizardSteps[0].Key)
	} else {
		// A claim, or a new character the GM added (CharacterID is its id).
		ch, gerr := a.Store.GetCharacter(c.Request.Context(), p.CharacterID)
		if errors.Is(gerr, sql.ErrNoRows) { // deleted while the request waited
			a.Fail(c, http.StatusNotFound, requestGone)
			return nil
		} else if gerr != nil {
			return gerr
		}
		err = a.login(c, ch)
	}
	if err != nil {
		return err
	}
	core.Redirect(c, next)
	return nil
}

// decideRequest is the GM's approve or deny.
func (a *App) decideRequest(c *gin.Context) {
	campID, ok := a.IDParam(c, "campaign")
	if !ok {
		return
	}
	approve, ok := a.decision(c)
	if !ok {
		return
	}
	if !a.Hub.Decide(campID, c.Param("request"), approve) {
		a.Fail(c, http.StatusConflict, "That request is no longer waiting.")
		return
	}
	a.Render(c, http.StatusOK, views.PendingRequests(a.pendingViews()))
}

// decision reads the approve or deny in the URL, answering 404 otherwise.
func (a *App) decision(c *gin.Context) (approve, ok bool) {
	switch c.Param("decision") {
	case "approve":
		return true, true
	case "deny":
		return false, true
	}
	a.Fail(c, http.StatusNotFound, "Not found.")
	return false, false
}

// idsForm is the requests a campaign's approve-all or deny-all bar showed.
type idsForm struct {
	IDs []string `form:"id" validate:"required,dive,required"`
}

// decideAll approves or denies the requests the GM saw; any already decided
// or gone are skipped, and newer ones keep waiting.
func (a *App) decideAll(c *gin.Context) {
	campID, ok := a.IDParam(c, "campaign")
	if !ok {
		return
	}
	approve, ok := a.decision(c)
	if !ok {
		return
	}
	var form idsForm
	if !a.BindForm(c, &form) {
		return
	}
	for _, id := range form.IDs {
		a.Hub.Decide(campID, id, approve)
	}
	a.Render(c, http.StatusOK, views.PendingRequests(a.pendingViews()))
}

// websocket connects a page to the hub. The GM names the campaign; a
// player's campaign is their character's; a visitor needs a pending
// request's secret.
func (a *App) websocket(c *gin.Context) {
	w, err := a.Whoami(c)
	if err != nil {
		a.ServerError(c, err)
		return
	}
	ua := userAgentSummary(useragent.Parse(c.Request.UserAgent()))
	var sessionID int64
	if w.ID.Session != nil {
		sessionID = w.ID.Session.ID
	}
	var client *hub.Client
	var display bool
	switch {
	case w.IsGM():
		// Pages outside a campaign still get join requests.
		client = hub.NewClient(formIntQuery(c, queryCampaign), w.Viewer, sessionID, ua)
	case c.Query(queryDisplay) != "":
		// Anyone's display window, a player's device included: no role and no
		// session, so it never counts as a device or sees a player's views.
		id := formIntQuery(c, queryCampaign)
		if _, err := a.Store.GetCampaign(c.Request.Context(), id); err != nil {
			if !errors.Is(err, sql.ErrNoRows) {
				a.ServerError(c, err)
				return
			}
			a.Hub.ServeGone(c.Writer, c.Request)
			return
		}
		client = hub.NewClient(id, perm.Viewer{}, 0, ua)
		display = true
	case w.Character != nil:
		client = hub.NewClient(w.Character.CampaignID, w.Viewer, sessionID, ua)
	default:
		p, ok := a.Hub.PendingBySecret(c.Query("pending"))
		if w.ID.Session != nil {
			c.Status(http.StatusUnauthorized)
			return
		}
		if !ok {
			// The request was dropped with its socket; say so, so the page stops retrying.
			a.Hub.ServeGone(c.Writer, c.Request)
			return
		}
		client = hub.NewClient(p.CampaignID, perm.Viewer{}, 0, ua)
		client.Pending = p
	}
	a.Hub.Serve(c.Writer, c.Request, client)
	if w.Character != nil && sessionID != 0 && !display {
		a.seenLeaving(c.Request.Context(), sessionID, ua)
	}
}

// seenLeaving records a player device's page closing, so the GM's list of
// offline devices can say what and when. The hub tells that list once the
// device's leave grace ends, well after this write.
func (a *App) seenLeaving(ctx context.Context, sessionID int64, userAgent string) {
	if err := a.Store.LeaveSession(
		context.WithoutCancel(ctx),
		sqlc.LeaveSessionParams{ID: sessionID, UserAgent: userAgent},
	); err != nil { // the request is over
		slog.Error("record device leaving", "err", err)
	}
}
