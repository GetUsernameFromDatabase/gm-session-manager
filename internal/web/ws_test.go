package web

import (
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"

	"gm-session-manager/internal/auth"
	"gm-session-manager/internal/enum"
	"gm-session-manager/internal/hub"
	"gm-session-manager/internal/route"
	"gm-session-manager/internal/web/views"
)

// dial connects a websocket as a device and says hello at the current
// hub position, watching the given live views.
func dial(
	t *testing.T,
	e testEnv,
	srv *httptest.Server,
	query, cookie string,
	watch ...string,
) *websocket.Conn {
	t.Helper()
	h := http.Header{}
	if cookie != "" {
		h.Set("Cookie", auth.CookieName+"="+cookie)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	conn, res, err := websocket.Dial(
		ctx,
		"ws"+strings.TrimPrefix(srv.URL, "http")+route.WS+query,
		&websocket.DialOptions{
			HTTPHeader:      h,
			CompressionMode: websocket.CompressionContextTakeover,
		},
	)
	if res != nil && res.Body != nil {
		_ = res.Body.Close()
	}
	if err != nil {
		t.Fatal(err)
	}
	// Same cap as the server's.
	conn.SetReadLimit(hub.ReadLimit)
	t.Cleanup(func() { _ = conn.CloseNow() })
	epoch, seq := e.app.Hub.Position()
	hello, _ := json.Marshal(
		map[string]any{"type": "hello", "epoch": epoch, "seq": seq, "watch": watch},
	)
	if err := conn.Write(ctx, websocket.MessageText, hello); err != nil {
		t.Fatal(err)
	}
	return conn
}

// TestWebsocketPendingGone: a request that no longer exists (its socket
// dropped) gets a clean "gone" close, which htmx does not retry.
func TestWebsocketPendingGone(t *testing.T) {
	t.Parallel()
	e := newTestEnv(t)
	// Test connections come from loopback, which is the GM: look like a phone.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.RemoteAddr = lanAddr
		e.router.ServeHTTP(w, r)
	}))
	t.Cleanup(srv.Close)
	wsURL := "ws" + strings.TrimPrefix(srv.URL, "http") + route.WS + "?pending=unknown"
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	conn, res, err := websocket.Dial(ctx, wsURL, nil)
	if res != nil && res.Body != nil {
		_ = res.Body.Close()
	}
	if err != nil {
		t.Fatalf("a visitor with an unknown request must upgrade: %v", err)
	}
	t.Cleanup(func() { _ = conn.CloseNow() })
	_, data, err := conn.Read(ctx)
	if err != nil || !strings.Contains(string(data), `"type":"gone"`) {
		t.Fatalf("first message %q, %v", data, err)
	}
	if _, _, err := conn.Read(ctx); websocket.CloseStatus(err) != websocket.StatusNormalClosure {
		t.Errorf("close status %v, want normal closure", websocket.CloseStatus(err))
	}
}

// TestWebsocketRefusesForeignOrigin: another site's page cannot open the
// socket with the visitor's cookie.
func TestWebsocketRefusesForeignOrigin(t *testing.T) {
	t.Parallel()
	e := newTestEnv(t)
	srv := httptest.NewServer(e.router)
	t.Cleanup(srv.Close)
	h := http.Header{
		"Cookie": {auth.CookieName + "=" + e.token(t, enum.RolePlayer)},
		"Origin": {"https://evil.example"},
	}
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	conn, res, err := websocket.Dial(
		ctx,
		"ws"+strings.TrimPrefix(srv.URL, "http")+route.WS,
		&websocket.DialOptions{HTTPHeader: h},
	)
	if res != nil && res.Body != nil {
		_ = res.Body.Close()
	}
	if err == nil {
		_ = conn.CloseNow()
		t.Fatal("a foreign origin upgraded")
	}
	if res == nil || res.StatusCode != http.StatusForbidden {
		t.Errorf("response %v, want 403", res)
	}
}

// wsMessage is what the hub sends.
type wsMessage struct {
	Type  string `json:"type"`
	Seq   uint64 `json:"seq"`
	Views []struct {
		V       string         `json:"v"`
		Set     map[string]any `json:"set"`
		Del     []string       `json:"del"`
		Refetch bool           `json:"refetch"`
	} `json:"views"`
	raw string
}

// readUntil reads messages until match accepts one.
func readUntil(
	t *testing.T,
	conn *websocket.Conn,
	what string,
	match func(wsMessage) bool,
) wsMessage {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	for {
		_, data, err := conn.Read(ctx)
		if err != nil {
			t.Fatalf("waiting for %s: %v", what, err)
		}
		var m wsMessage
		if err := json.Unmarshal(data, &m); err != nil {
			t.Fatalf("not JSON: %s", data)
		}
		m.raw = string(data)
		if match(m) {
			return m
		}
	}
}

// patchOf returns the message's entry for view, if any.
func patchOf(m wsMessage, view string) (set map[string]any, ok bool) {
	for _, v := range m.Views {
		if v.V == view {
			return v.Set, true
		}
	}
	return nil, false
}

func TestLiveUpdatesAndKick(t *testing.T) {
	t.Parallel()
	e := newTestEnv(t)
	srv := httptest.NewServer(e.router)
	t.Cleanup(srv.Close)
	player := e.token(t, enum.RolePlayer)
	sess, err := e.mgr.Resolve(t.Context(), player)
	if err != nil {
		t.Fatal(err)
	}
	roster := views.LiveKey(views.LiveRoster, e.campaignID)
	sheet := views.LiveKey(views.LiveCharacter, e.characterID)
	encounters := views.LiveKey(views.LiveEncounters, e.campaignID, 0)
	hello := func(m wsMessage) bool { return m.Type == "patch" && len(m.Views) == 0 }

	// httptest connects from 127.0.0.1: no cookie is the localhost GM.
	gm := dial(t, e, srv, fmt.Sprintf("?campaign=%d", e.campaignID), "", roster, sheet)
	readUntil(t, gm, "the GM's hello", hello)
	// A GM tab on the combat page shows no sheet, so it never gets one.
	combat := dial(t, e, srv, fmt.Sprintf("?campaign=%d", e.campaignID), "", encounters)
	readUntil(t, combat, "the combat tab's hello", hello)
	phone := dial(t, e, srv, "", player, sheet)
	readUntil(t, phone, "the phone's hello", hello)

	// The phone moves from the folded offline devices to the online rows.
	readUntil(t, gm, "the phone online", rosterRefetch(roster))

	cmd := func(c string) {
		t.Helper()
		form := url.Values{"cmd": {c}}
		req, _ := http.NewRequestWithContext(
			t.Context(),
			http.MethodPost,
			srv.URL+route.Path(route.CharacterCmd, e.characterID),
			strings.NewReader(form.Encode()),
		)
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set("HX-Request", "true")
		req.AddCookie(&http.Cookie{Name: auth.CookieName, Value: player})
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		_ = res.Body.Close()
		if res.StatusCode != http.StatusOK {
			t.Fatalf("%s: %d", c, res.StatusCode)
		}
	}

	// Max HP is not bound: the sheet changed shape, so the hub sends only a
	// refetch order.
	cmd("maxhp =12")
	for _, conn := range []*websocket.Conn{gm, phone} {
		readUntil(t, conn, "the refetch order", func(m wsMessage) bool {
			for _, v := range m.Views {
				if v.V == sheet {
					if len(v.Set) > 0 {
						t.Errorf("refetch carried values: %s", m.raw)
					}
					return v.Refetch
				}
			}
			return false
		})
	}

	sheetMsg := func(m wsMessage) bool { _, ok := patchOf(m, sheet); return ok }

	// HP is bound: only that one value travels.
	cmd("hp =7")
	for _, conn := range []*websocket.Conn{gm, phone} {
		m := readUntil(t, conn, "the hp patch", sheetMsg)
		if set, _ := patchOf(m, sheet); len(set) != 1 || set["hp"] != "7" {
			t.Errorf("hp patch %s, want only hp", m.raw)
		}
		if len(m.raw) > 200 {
			t.Errorf("hp patch is %d bytes: %s", len(m.raw), m.raw)
		}
	}

	// A feature's uses are bound too: spending one patches just its label.
	// The hub reads state when it writes, so wait for each change before the
	// next: otherwise a late refetch already carries the spent use.
	cmd("feature add Lucky")
	readUntil(t, phone, "the new feature", sheetMsg)
	cmd("feature set Lucky uses=1")
	readUntil(t, phone, "the feature's uses", sheetMsg)
	cmd("use Lucky")
	readUntil(t, phone, "the uses patch", func(m wsMessage) bool {
		set, _ := patchOf(m, sheet)
		for k, v := range set {
			if strings.HasPrefix(k, "use.") && v == "0/1 left" {
				return true
			}
		}
		return false
	})

	// The combat tab heard none of it: its first message is its own view.
	if w := e.do(
		t,
		http.MethodPost,
		route.Path(route.CampaignEncounters, e.campaignID),
		e.token(t, enum.RoleAdmin),
		url.Values{"name": {"Ambush"}},
		true,
	); w.Code >= 400 {
		t.Fatalf("create encounter: %d", w.Code)
	}
	m := readUntil(t, combat, "any message", func(wsMessage) bool { return true })
	if _, ok := patchOf(m, encounters); !ok || len(m.Views) != 1 {
		t.Errorf("combat tab got %s, want only its encounter list", m.raw)
	}

	e.app.Hub.CloseSession(sess.ID)
	readUntil(t, phone, "the reload", func(m wsMessage) bool { return m.Type == "reload" })
}

// TestDeviceSeenOnLeave: a page left open sends no requests, so closing it
// records the device's last seen time and what it is, and the GM's device
// list hears of it.
func TestDeviceSeenOnLeave(t *testing.T) {
	t.Parallel()
	e := newTestEnv(t)
	srv := httptest.NewServer(e.router)
	t.Cleanup(srv.Close)
	player := e.token(t, enum.RolePlayer)
	sess, err := e.mgr.Resolve(t.Context(), player)
	if err != nil {
		t.Fatal(err)
	}
	roster := views.LiveKey(views.LiveRoster, e.campaignID)
	hello := func(m wsMessage) bool { return m.Type == "patch" && len(m.Views) == 0 }
	gm := dial(t, e, srv, fmt.Sprintf("?campaign=%d", e.campaignID), "", roster)
	readUntil(t, gm, "the GM's hello", hello)
	phone := dial(t, e, srv, "", player)
	readUntil(t, phone, "the phone's hello", hello)

	// The phone's last request was long ago; only its socket stayed open.
	if _, err := e.conn.ExecContext(
		t.Context(),
		`UPDATE sessions SET last_seen_at = datetime('now', '-1 hour') WHERE id = ?`,
		sess.ID,
	); err != nil {
		t.Fatal(err)
	}
	_ = phone.Close(websocket.StatusNormalClosure, "")
	for deadline := time.Now().Add(5 * time.Second); ; time.Sleep(20 * time.Millisecond) {
		got, err := e.app.Store.GetSession(t.Context(), sess.ID)
		if err != nil {
			t.Fatal(err)
		}
		if time.Since(got.LastSeenAt) < time.Minute && got.UserAgent != "" {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("after the phone left: last seen %v, device %q", got.LastSeenAt, got.UserAgent)
		}
	}
	readUntil(t, gm, "the device list reloading", rosterRefetch(roster))
}

// rosterRefetch matches a message ordering the GM's device list reloaded.
func rosterRefetch(roster string) func(wsMessage) bool {
	return func(m wsMessage) bool {
		for _, v := range m.Views {
			if v.V == roster && v.Refetch {
				return true
			}
		}
		return false
	}
}

// Our modules import by ./ and ../; vendored bundles by /assets/vendor/….
var moduleImport = regexp.MustCompile(`(?:from|import)\s*"(/assets/[^"]+|\.\.?/[^"]+)"`)

// TestModuleImportsResolve walks every page module's import graph through the
// embedded files, so a missing vendored file fails here, not on a phone.
func TestModuleImportsResolve(t *testing.T) {
	t.Parallel()
	sub, _ := fs.Sub(assetsFS, "assets")
	seen := map[string]bool{}
	var visit func(p string)
	visit = func(p string) {
		if seen[p] || p == "js/shared.js" { // built in Go, has no imports
			return
		}
		seen[p] = true
		body, err := fs.ReadFile(sub, p)
		if err != nil {
			t.Errorf("missing module %s", p)
			return
		}
		for _, m := range moduleImport.FindAllStringSubmatch(string(body), -1) {
			spec := m[1]
			if strings.HasPrefix(spec, ".") {
				visit(path.Join(path.Dir(p), spec))
			} else {
				visit(strings.TrimPrefix(spec, "/assets/"))
			}
		}
	}
	for _, m := range []string{"js/notes.js", "js/fields.js", "js/app.js", "js/live.js"} {
		visit(m)
	}
	if len(seen) < 10 {
		t.Errorf("only %d modules reached; the import pattern may be wrong", len(seen))
	}
	for _, f := range []string{"vendor/htmx.min.js", "vendor/htmx-ws.js", "js/app.js", "css/output.css"} {
		if _, err := fs.Stat(sub, f); err != nil {
			t.Errorf("missing asset %s", f)
		}
	}
}
