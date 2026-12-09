package web

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"gm-session-manager/internal/auth"
	"gm-session-manager/internal/db"
	"gm-session-manager/internal/db/sqlc"
	"gm-session-manager/internal/enum"
	"gm-session-manager/internal/route"
	"gm-session-manager/internal/web/core"
	"gm-session-manager/internal/web/views"
)

const (
	testAdminUser = "gm"
	testAdminPass = "correct horse"
	lanAddr       = "192.168.1.20:51000"
	loopbackAddr  = "127.0.0.1:51000"
)

var adminCreds = url.Values{"username": {testAdminUser}, "password": {testAdminPass}}

type testEnv struct {
	router      *gin.Engine
	mgr         *auth.Manager
	app         *App
	campaignID  int64
	characterID int64
	conn        *sql.DB
}

// allowEntrySources ticks, for the test campaign, every source an entry
// uses: a real campaign gets every source when created, but tests fill the
// compendium after creating theirs.
// Call it once after the test's compendium data is in.
func (e testEnv) allowEntrySources(t testing.TB) {
	t.Helper()
	if _, err := e.conn.ExecContext(
		t.Context(),
		`INSERT OR IGNORE INTO campaign_sources (campaign_id, source_key)
		SELECT DISTINCT ?, source_key FROM compendium_entries WHERE source_key <> 'homebrew'`,
		e.campaignID,
	); err != nil {
		t.Fatal(err)
	}
}

func newTestEnv(t testing.TB) testEnv {
	t.Helper()
	ctx := t.Context()
	conn, err := db.Open(ctx, testDBPath(t, "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })

	q := db.NewStore(conn)
	camp, err := q.CreateCampaign(
		ctx,
		sqlc.CreateCampaignParams{Name: "Test", System: "dnd5e", Edition: "2024"},
	)
	if err != nil {
		t.Fatal(err)
	}
	char, err := q.CreateCharacterWithSheet(
		ctx,
		sqlc.CreateCharacterWithSheetParams{
			CampaignID: camp.ID,
			Name:       "Alice",
			System:     "dnd5e",
			SheetJson:  "{}",
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	mgr := auth.NewManager(q, testAdminUser, testAdminPass)
	app := New(core.Deps{Auth: mgr, Store: q, DataDir: t.TempDir(), Port: 8080})
	t.Cleanup(app.Close)
	return testEnv{
		router:      app.Router(),
		mgr:         mgr,
		app:         app,
		campaignID:  camp.ID,
		characterID: char.ID,
		conn:        conn,
	}
}

// token issues a session of the given role, or returns "" for none.
func (e testEnv) token(t testing.TB, role enum.Role) string {
	t.Helper()
	var tok string
	var err error
	switch role {
	case enum.RolePlayer:
		tok, _, err = e.mgr.IssuePlayer(t.Context(), e.characterID)
	case enum.RoleAdmin:
		tok, _, err = e.mgr.LoginAdmin(t.Context(), testAdminUser, testAdminPass)
	}
	if err != nil {
		t.Fatal(err)
	}
	return tok
}

func (e testEnv) post(
	t *testing.T,
	path, remoteAddr string,
	form url.Values,
	cookie string,
) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(
		t.Context(),
		http.MethodPost,
		path,
		strings.NewReader(form.Encode()),
	)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.RemoteAddr = remoteAddr
	if cookie != "" {
		req.AddCookie(&http.Cookie{Name: auth.CookieName, Value: cookie})
	}
	w := httptest.NewRecorder()
	e.router.ServeHTTP(w, req)
	return w
}

func (e testEnv) alive(t *testing.T, token string) bool {
	t.Helper()
	_, err := e.mgr.Resolve(t.Context(), token)
	return err == nil
}

func sessionCookie(w *httptest.ResponseRecorder) *http.Cookie {
	for _, c := range w.Result().Cookies() {
		if c.Name == auth.CookieName {
			return c
		}
	}
	return nil
}

func TestAdminLogin(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name       string
		existing   enum.Role
		form       url.Values
		wantStatus int
	}{
		{"correct", "", adminCreds, http.StatusSeeOther},
		{
			"wrong password",
			"",
			url.Values{"username": {testAdminUser}, "password": {"nope"}},
			http.StatusUnauthorized,
		},
		{
			"wrong user",
			"",
			url.Values{"username": {"bob"}, "password": {testAdminPass}},
			http.StatusUnauthorized,
		},
		{"missing password", "", url.Values{"username": {testAdminUser}}, http.StatusBadRequest},
		{"empty", "", url.Values{}, http.StatusBadRequest},
		{"already a player: log out first", enum.RolePlayer, adminCreds, http.StatusConflict},
		{"already an admin: log out first", enum.RoleAdmin, adminCreds, http.StatusConflict},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := newTestEnv(t)
			existing := e.token(t, tt.existing)

			w := e.post(t, route.AdminLogin, lanAddr, tt.form, existing)
			if w.Code != tt.wantStatus {
				t.Fatalf("status %d, want %d", w.Code, tt.wantStatus)
			}
			if existing != "" && !e.alive(t, existing) {
				t.Error("refused login must not touch the existing session")
			}

			c := sessionCookie(w)
			if wantCookie := tt.wantStatus == http.StatusSeeOther; (c != nil) != wantCookie {
				t.Fatalf("cookie set = %v, want %v", c != nil, wantCookie)
			}
			if c == nil {
				return
			}
			if !c.Secure || !c.HttpOnly || c.SameSite != http.SameSiteLaxMode || c.MaxAge <= 0 ||
				c.Path != "/" {
				t.Errorf("cookie attributes: %+v", c)
			}
			if !e.alive(t, c.Value) {
				t.Error("new admin session not usable")
			}
		})
	}
}

func TestLogout(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name       string
		remoteAddr string
		role       enum.Role
	}{
		{"lan player", lanAddr, enum.RolePlayer},
		{"lan admin", lanAddr, enum.RoleAdmin},
		{"loopback player switching back to admin", loopbackAddr, enum.RolePlayer},
		{"no session", lanAddr, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := newTestEnv(t)
			tok := e.token(t, tt.role)

			w := e.post(t, route.Logout, tt.remoteAddr, nil, tok)
			if w.Code != http.StatusSeeOther {
				t.Fatalf("status %d", w.Code)
			}
			if c := sessionCookie(w); c == nil || c.MaxAge >= 0 {
				t.Error("cookie not cleared")
			}
			if tok != "" && e.alive(t, tok) {
				t.Error("session row survived logout")
			}
		})
	}
}

// TestCrossSiteRefused: another site in the host's browser must not act as
// the cookie-less localhost admin.
func TestCrossSiteRefused(t *testing.T) {
	t.Parallel()
	e := newTestEnv(t)
	for site, want := range map[string]int{"cross-site": http.StatusForbidden, "same-origin": http.StatusSeeOther, "": http.StatusSeeOther} {
		req := httptest.NewRequestWithContext(
			t.Context(),
			http.MethodPost,
			route.Path(route.CampaignOpenJoin, e.campaignID),
			nil,
		)
		req.RemoteAddr = loopbackAddr
		if site != "" {
			req.Header.Set("Sec-Fetch-Site", site)
		}
		w := httptest.NewRecorder()
		e.router.ServeHTTP(w, req)
		if w.Code != want {
			t.Errorf("Sec-Fetch-Site %q: status %d, want %d", site, w.Code, want)
		}
	}
}

// migratedDB is a migrated, empty database file, built once so no test migrates its own.
var migratedDB []byte

func buildMigratedDB() []byte {
	dir, err := os.MkdirTemp("", "gsm-template")
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = os.RemoveAll(dir) }()
	ctx := context.Background()
	conn, err := db.Open(ctx, filepath.Join(dir, "live.db"))
	if err != nil {
		log.Fatal(err)
	}
	tmpl := filepath.Join(dir, "template.db")
	// VACUUM INTO writes one clean file, without WAL side files.
	if _, err := conn.ExecContext(ctx, "VACUUM INTO ?", tmpl); err != nil {
		log.Fatal(err)
	}
	if err := conn.Close(); err != nil {
		log.Fatal(err)
	}
	b, err := os.ReadFile(tmpl)
	if err != nil {
		log.Fatal(err)
	}
	return b
}

// testDBPath gives a new database file in the test's temp dir, already migrated.
func testDBPath(t testing.TB, name string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(p, migratedDB, 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestMain(m *testing.M) {
	gin.SetMode(gin.TestMode)
	migratedDB = buildMigratedDB()
	os.Exit(m.Run())
}

func TestCampaignJoinLinks(t *testing.T) {
	t.Parallel()
	e := newTestEnv(t)
	e.app.LANIPs = []net.IP{net.ParseIP("192.168.1.10")}
	gm := e.token(t, enum.RoleAdmin)

	cases := []struct {
		path, url, qr string
	}{
		{"/", "https://192.168.1.10:8080" + route.Join + "<", `src="` + route.JoinQR + `"`},
		{
			route.Path(route.Campaign, e.campaignID),
			"https://192.168.1.10:8080" + route.Path(route.JoinCampaign, e.campaignID) + "<",
			fmt.Sprintf(`src="%s?campaign=%d"`, route.JoinQR, e.campaignID),
		},
		{
			route.Path(route.CampaignImages, e.campaignID),
			"Show join QR",
			fmt.Sprintf(`data-show="%s"`, views.DisplayJoin),
		},
	}
	for _, tc := range cases {
		body := e.do(t, http.MethodGet, tc.path, gm, nil, false).Body.String()
		if !strings.Contains(body, tc.url) || !strings.Contains(body, tc.qr) {
			t.Errorf("%s: missing %q or %q", tc.path, tc.url, tc.qr)
		}
	}

	for q, want := range map[string]int{"": http.StatusOK, "?campaign=1": http.StatusOK, "?campaign=x": http.StatusBadRequest, "?campaign=0": http.StatusBadRequest} {
		if w := e.do(t, http.MethodGet, route.JoinQR+q, gm, nil, false); w.Code != want {
			t.Errorf("%s%s: %d, want %d", route.JoinQR, q, w.Code, want)
		}
	}
}

func TestShortHost(t *testing.T) {
	t.Parallel()
	for in, want := range map[string]string{
		"miras-pc.lan.":       "miras-pc",
		"miras-iphone.local.": "miras-iphone",
		"pixel-8.home.arpa.":  "pixel-8",
		"bare":                "bare",
		"":                    "",
	} {
		if got := shortHost(in); got != want {
			t.Errorf("shortHost(%q) = %q, want %q", in, got, want)
		}
	}
}
