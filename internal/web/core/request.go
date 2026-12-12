package core

import (
	"bytes"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/a-h/templ"
	"github.com/gin-gonic/gin"

	"gm-session-manager/internal/auth"
	"gm-session-manager/internal/db/sqlc"
	"gm-session-manager/internal/hub"
	"gm-session-manager/internal/perm"
	"gm-session-manager/internal/route"
	"gm-session-manager/internal/web/views"
)

type ctxKey int

// [FailMsgKey] and [FailStatusKey] hold what [App.Fail] sent back, which the
// request log prefers over the HTML it was wrapped in.
const (
	FailMsgKey ctxKey = iota
	FailStatusKey
	// ServerErrKey holds the real error behind a 500: kept here, not in
	// c.Errors, which gin's logger would print a second time.
	ServerErrKey
	// heldTopicsKey holds the topics of effects deleted by a cascade during
	// the request ([CollectHeld]).
	heldTopicsKey
)

// Who is the requester: their identity, viewer and (for players) character.
type Who struct {
	ID        auth.Identity
	Viewer    perm.Viewer
	Character *sqlc.Character
}

// IsGM reports whether the requester is the GM.
func (w Who) IsGM() bool { return w.Viewer.IsGM }

// CampaignID is the player's campaign (0 for the GM and visitors).
func (w Who) CampaignID() int64 {
	if w.Character == nil {
		return 0
	}
	return w.Character.CampaignID
}

// Whoami resolves the requester. A player whose character vanished is
// treated as a visitor (the session row cascaded away with it).
func (a *App) Whoami(c *gin.Context) (Who, error) {
	id := auth.FromContext(c)
	w := Who{ID: id}
	if id.IsAdmin() {
		w.Viewer = perm.GM
		return w, nil
	}
	if charID, ok := id.CharacterID(); ok {
		ch, err := a.Store.GetCharacter(c.Request.Context(), charID)
		if errors.Is(err, sql.ErrNoRows) {
			return w, nil
		}
		if err != nil {
			return w, err
		}
		w.Viewer, w.Character = perm.Player(charID), &ch
		w.Viewer.AtHome = a.Player
	}
	return w, nil
}

// CampaignAccess loads a campaign the requester may see: the GM sees every
// campaign, a player only their own. It writes the error response itself.
func (a *App) CampaignAccess(c *gin.Context, campaignID int64) (Who, sqlc.Campaign, bool) {
	w, err := a.Whoami(c)
	if err != nil {
		a.ServerError(c, err)
		return w, sqlc.Campaign{}, false
	}
	if !w.IsGM() && (w.Character == nil || w.Character.CampaignID != campaignID) {
		a.Fail(c, http.StatusForbidden, "You are not part of that campaign.")
		return w, sqlc.Campaign{}, false
	}
	camp, err := a.Store.GetCampaign(c.Request.Context(), campaignID)
	if !a.Found(c, err) {
		return w, sqlc.Campaign{}, false
	}
	return w, camp, true
}

// UserError marks an error caused by the request, shown to the user as is.
type UserError struct{ error }

// NewUserError marks err as caused by the request (the embedded field is unexported).
func NewUserError(err error) UserError { return UserError{err} }

// Userf is a [UserError] shown to the player as a sentence.
func Userf(format string, args ...any) UserError { return UserError{fmt.Errorf(format, args...)} }

// NotFoundIsNil turns a missing row into "not visible".
func NotFoundIsNil(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	return err
}

// H adapts a handler that returns an error: a [UserError] is a 422, a
// missing row a 404, anything else a server error.
func (a *App) H(fn func(c *gin.Context) error) gin.HandlerFunc {
	return func(c *gin.Context) { a.Failed(c, fn(c)) }
}

// Failed answers err as H does; false (nothing written) when err is nil.
func (a *App) Failed(c *gin.Context, err error) bool {
	ue, isUser := errors.AsType[UserError](err)
	switch {
	case err == nil:
		return false
	case isUser:
		a.Fail(c, http.StatusUnprocessableEntity, ue.Error())
	case errors.Is(err, sql.ErrNoRows):
		a.Fail(c, http.StatusNotFound, "Not found.")
	default:
		a.ServerError(c, err)
	}
	return true
}

// Found handles a single-row lookup error: false (with a response written)
// for no rows or a real error.
func (a *App) Found(c *gin.Context, err error) bool { return !a.Failed(c, err) }

// IDParam parses a numeric route parameter, answering 404 when malformed.
func (a *App) IDParam(c *gin.Context, name string) (int64, bool) {
	id, err := strconv.ParseInt(c.Param(name), 10, 64)
	if err != nil || id <= 0 {
		a.Fail(c, http.StatusNotFound, "Not found.")
		return 0, false
	}
	return id, true
}

// IsHTMX reports whether htmx sent the request.
func IsHTMX(c *gin.Context) bool { return c.GetHeader("HX-Request") == StrTrue }

// StrTrue is a true flag as forms, headers and build settings spell it.
const StrTrue = "true"

// Fail reports an error: as an out-of-band flash for htmx requests (status
// 422, whose flash htmx swaps out of band: app.js sets noSwap for 4xx), or as a
// plain page.
func (a *App) Fail(c *gin.Context, status int, msg string) {
	a.FailBack(c, status, msg, route.Home, "Back to the start")
}

// GMOnly shows the error page to a player who opens a GM page; htmx
// requests keep the bare 403 (Fail would turn it into a 422 flash).
func (a *App) GMOnly(c *gin.Context) {
	if IsHTMX(c) {
		c.AbortWithStatus(http.StatusForbidden)
		return
	}
	a.Fail(c, http.StatusForbidden, "Only the GM can open this page.")
}

// FailBack is Fail with the error page linking to backURL instead of home.
func (a *App) FailBack(c *gin.Context, status int, msg, backURL, backLabel string) {
	c.Set(FailMsgKey, msg)
	c.Set(FailStatusKey, status)
	if IsHTMX(c) {
		// Only the out-of-band toast: an outerHTML target must not be emptied,
		// and a toast is seen wherever the user clicked.
		c.Header("HX-Reswap", "none")
		a.Render(c, http.StatusUnprocessableEntity, views.Toast(msg, true))
		c.Abort()
		return
	}
	a.Render(
		c,
		status,
		views.ErrorPage(views.Layout{Title: http.StatusText(status)}, msg, backURL, backLabel),
	)
	c.Abort()
}

// ServerError logs err and answers 500 without showing it.
func (a *App) ServerError(c *gin.Context, err error) {
	slog.Error("request failed", "path", c.FullPath(), "err", err)
	c.Set(ServerErrKey, err.Error()) // for the request log in bug reports
	a.Fail(c, http.StatusInternalServerError, "Something went wrong on the host. Check its log.")
}

// Render answers status with the component's HTML.
func (a *App) Render(c *gin.Context, status int, comp templ.Component) {
	var buf bytes.Buffer
	if err := comp.Render(c.Request.Context(), &buf); err != nil {
		slog.Error("render", "path", c.FullPath(), "err", err)
		c.Status(http.StatusInternalServerError)
		return
	}
	c.Data(status, "text/html; charset=utf-8", buf.Bytes())
}

// Redirect navigates: HX-Redirect for htmx requests, 303 otherwise.
func Redirect(c *gin.Context, url string) {
	if IsHTMX(c) {
		c.Header("HX-Redirect", url)
		c.Status(http.StatusNoContent)
		return
	}
	c.Redirect(http.StatusSeeOther, url)
}

// Changed publishes topics to the campaign. Every open page, the actor's
// included, gets the changed data over its websocket; the response only
// clears the flash (live.js refetches the page's views itself when its
// websocket is down).
func (a *App) Changed(c *gin.Context, campaignID int64, topics ...hub.Topic) {
	a.ChangedNotice(c, campaignID, "", topics...)
}

// ChangedNotice is Changed with a success message in the flash.
func (a *App) ChangedNotice(c *gin.Context, campaignID int64, msg string, topics ...hub.Topic) {
	a.ChangedWith(c, campaignID, views.Flash(msg, false), topics...)
}

// ChangedWith is Changed answering htmx with res, such as a [views.Toast].
func (a *App) ChangedWith(
	c *gin.Context,
	campaignID int64,
	res templ.Component,
	topics ...hub.Topic,
) {
	a.Publish(c, campaignID, topics...)
	if !IsHTMX(c) {
		back := c.GetHeader("Referer")
		if back == "" {
			back = route.Home
		}
		c.Redirect(http.StatusSeeOther, back)
		return
	}
	a.Render(c, http.StatusOK, res)
}

// NullID is id as a nullable column, NULL for 0.
func NullID(id int64) sql.NullInt64 {
	return sql.NullInt64{Int64: id, Valid: id != 0}
}

// FormInt reads an optional integer form field.
func FormInt(c *gin.Context, name string) (int64, bool) {
	v := strings.TrimSpace(c.PostForm(name))
	if v == "" {
		return 0, false
	}
	n, err := strconv.ParseInt(v, 10, 64)
	return n, err == nil
}

// BindForm binds and validates a form struct, answering 422 on failure.
func (a *App) BindForm(c *gin.Context, dst any) bool {
	if err := c.ShouldBind(dst); err != nil {
		a.Fail(c, http.StatusUnprocessableEntity, "Please check the form: "+err.Error())
		return false
	}
	return true
}
