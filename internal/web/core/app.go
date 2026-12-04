// Package core holds the web layer's shared state and request/response plumbing.
package core

import (
	"fmt"
	"net"

	"gm-session-manager/internal/auth"
	"gm-session-manager/internal/db"
	"gm-session-manager/internal/db/sqlc"
	"gm-session-manager/internal/hub"
	"gm-session-manager/internal/route"
	"gm-session-manager/internal/web/views"
)

// Deps is what the web layer needs from main.
type Deps struct {
	Auth  *auth.Manager
	Store *db.Store
	// DataDir holds attachments/ and compendium/.
	DataDir string
	Port    int
	// Player is the player app (--player); Version is this binary's version.
	Player  bool
	Version string
	// LANIPs and Fingerprint are shown on the GM's join panel.
	LANIPs      []net.IP
	Fingerprint string
}

// App is the state every handler shares: the dependencies and the websocket hub.
type App struct {
	Deps
	Hub *hub.Hub
	// GMLayout fills the parts of the frame only the GM sees; the web App sets it.
	GMLayout func(l *views.Layout)
}

// Layout fills the frame for a page. Pages that show live data pass a
// websocket URL; the hub position is read here, before the page's data.
func (a *App) Layout(w Who, title, active string, camp *sqlc.Campaign, live bool) views.Layout {
	l := views.Layout{
		Title:      title,
		Active:     active,
		IsGM:       w.IsGM(),
		HasSession: w.ID.Session != nil,
		PlayerApp:  a.Player,
	}
	if w.Character != nil {
		l.CharacterID = w.Character.ID
	}
	if camp != nil {
		l.CampaignID, l.CampaignName = camp.ID, camp.Name
	}
	// The GM's pages are all live: join requests show wherever they are.
	if live && camp != nil || w.IsGM() {
		epoch, seq := a.Hub.Position()
		url := route.WS
		if w.IsGM() {
			url = fmt.Sprintf("%s?campaign=%d", route.WS, l.CampaignID)
		}
		l.WS = &views.WS{URL: url, Epoch: epoch, Seq: seq}
	}
	if w.IsGM() {
		a.GMLayout(&l)
	}
	return l
}
