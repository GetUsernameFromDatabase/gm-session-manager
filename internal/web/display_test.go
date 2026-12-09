package web

import (
	"database/sql"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"testing"

	"gm-session-manager/internal/db/sqlc"
	"gm-session-manager/internal/enum"
	"gm-session-manager/internal/hub"
	"gm-session-manager/internal/perm"
	"gm-session-manager/internal/route"
	"gm-session-manager/internal/web/core"
	"gm-session-manager/internal/web/views"
)

// displayFixture is a campaign with a linked image, an uploaded picture, a
// text file, a picture in a player's private block, and an image of another
// campaign.
type displayFixture struct {
	testEnv
	image, upload, text, private, foreign int64
	other                                 int64
}

func newDisplayFixture(t *testing.T) displayFixture {
	t.Helper()
	e := newTestEnv(t)
	ctx := t.Context()
	f := displayFixture{testEnv: e}
	img, err := e.q().CreateImage(ctx, sqlc.CreateImageParams{
		CampaignID: e.campaignID,
		Name:       "Tavern",
		Url:        sql.NullString{String: "https://example.com/tavern.png", Valid: true},
	})
	if err != nil {
		t.Fatal(err)
	}
	f.image = img.ID
	pic, err := e.app.storeFile(
		ctx,
		e.campaignID,
		sql.NullInt64{},
		"map.png",
		strings.NewReader(pngHead),
	)
	if err != nil {
		t.Fatal(err)
	}
	f.upload = pic.ID
	txt, err := e.app.storeFile(
		ctx,
		e.campaignID,
		sql.NullInt64{},
		"notes.txt",
		strings.NewReader("plain text"),
	)
	if err != nil {
		t.Fatal(err)
	}
	f.text = txt.ID
	note, err := e.q().CreateNote(ctx, sqlc.CreateNoteParams{
		CampaignID:       e.campaignID,
		Kind:             enum.NoteGeneric,
		Title:            "Mine",
		OwnerCharacterID: core.NullID(e.characterID),
	})
	if err != nil {
		t.Fatal(err)
	}
	mine, err := e.q().
		CreateBlock(ctx, sqlc.CreateBlockParams{NoteID: note.ID, Visibility: enum.VisOwner})
	if err != nil {
		t.Fatal(err)
	}
	f.private = e.attachFile(t, mine.ID, "secret.png").ID
	other, err := e.q().
		CreateCampaign(ctx, sqlc.CreateCampaignParams{Name: "Elsewhere", System: "dnd5e", Edition: "2024"})
	if err != nil {
		t.Fatal(err)
	}
	f.other = other.ID
	far, err := e.q().CreateImage(ctx, sqlc.CreateImageParams{
		CampaignID: other.ID,
		Name:       "Far",
		Url:        sql.NullString{String: "https://example.com/far.png", Valid: true},
	})
	if err != nil {
		t.Fatal(err)
	}
	f.foreign = far.ID
	return f
}

// pick posts the GM's pick and returns the answer's status.
func (f displayFixture) pick(t *testing.T, cookie, kind string, id int64) int {
	t.Helper()
	form := url.Values{"kind": {kind}}
	if id != 0 {
		form.Set("id", strconv.FormatInt(id, 10))
	}
	return f.do(t, http.MethodPost, views.DisplayURL(f.campaignID), cookie, form, true).Code
}

// stateOf is a view's live state for a display window's socket (no role).
func (f displayFixture) stateOf(t *testing.T, view string) (hub.State, bool) {
	t.Helper()
	k := parseLiveKey(view)
	st, ok, err := f.app.State(t.Context(), hub.NewClient(k.num(), perm.Viewer{}, 0, "test"), view)
	if err != nil {
		t.Fatal(err)
	}
	return st, ok
}

// TestDisplayPick: only the GM picks, only this campaign's pictures, and the
// pick outlives a restart (settings.json).
func TestDisplayPick(t *testing.T) {
	t.Parallel()
	f := newDisplayFixture(t)
	gm := f.token(t, enum.RoleAdmin)
	player := f.token(t, enum.RolePlayer)
	tests := []struct {
		name   string
		cookie string
		kind   string
		id     int64
		want   int
		pick   string // the saved pick afterwards
	}{
		{
			name:   "GM shows an image",
			cookie: gm,
			kind:   views.DisplayImage,
			id:     f.image,
			want:   http.StatusNoContent,
			pick:   views.ImagePick(f.image),
		},
		{
			name:   "GM shows an uploaded picture",
			cookie: gm,
			kind:   views.DisplayAttachment,
			id:     f.upload,
			want:   http.StatusNoContent,
			pick:   fmt.Sprintf("%s:%d", views.DisplayAttachment, f.upload),
		},
		{
			name:   "GM shows the join code",
			cookie: gm,
			kind:   views.DisplayJoin,
			want:   http.StatusNoContent,
			pick:   views.DisplayJoin,
		},
		{
			name:   "another campaign's image",
			cookie: gm,
			kind:   views.DisplayImage,
			id:     f.foreign,
			want:   http.StatusUnprocessableEntity,
			pick:   views.DisplayJoin,
		},
		{
			name:   "a file that is no picture",
			cookie: gm,
			kind:   views.DisplayAttachment,
			id:     f.text,
			want:   http.StatusUnprocessableEntity,
			pick:   views.DisplayJoin,
		},
		{
			name:   "a picture in a player's private block",
			cookie: gm,
			kind:   views.DisplayAttachment,
			id:     f.private,
			want:   http.StatusUnprocessableEntity,
			pick:   views.DisplayJoin,
		},
		{
			name:   "an image that does not exist",
			cookie: gm,
			kind:   views.DisplayImage,
			id:     9999,
			want:   http.StatusUnprocessableEntity,
			pick:   views.DisplayJoin,
		},
		{
			name:   "an unknown kind",
			cookie: gm,
			kind:   "note",
			id:     f.image,
			want:   http.StatusUnprocessableEntity,
			pick:   views.DisplayJoin,
		},
		{
			name:   "a player",
			cookie: player,
			kind:   views.DisplayImage,
			id:     f.image,
			want:   http.StatusForbidden,
			pick:   views.DisplayJoin,
		},
		{
			name: "a visitor",
			kind: views.DisplayImage,
			id:   f.image,
			want: http.StatusForbidden,
			pick: views.DisplayJoin,
		},
		{name: "an empty kind clears", cookie: gm, want: http.StatusNoContent},
	}
	for _, tt := range tests { // sequential: each row builds on the saved pick
		if got := f.pick(t, tt.cookie, tt.kind, tt.id); got != tt.want {
			t.Errorf("%s: %d, want %d", tt.name, got, tt.want)
		}
		st, err := loadSettings(f.app.DataDir)
		if err != nil {
			t.Fatal(err)
		}
		got := ""
		if p, ok := st.Display[f.campaignID]; ok {
			got = p.key()
		}
		if got != tt.pick {
			t.Errorf("%s: saved %q, want %q", tt.name, got, tt.pick)
		}
	}
}

// TestDisplayPublic: the page and the current picture need no login, a stale
// address is a 404, and nothing shown means no picture.
func TestDisplayPublic(t *testing.T) {
	t.Parallel()
	f := newDisplayFixture(t)
	gm := f.token(t, enum.RoleAdmin)
	player := f.token(t, enum.RolePlayer)
	pic := route.Path(route.CampaignDisplayPicture, f.campaignID)

	for name, cookie := range map[string]string{"visitor": "", "player": player, "GM": gm} {
		if w := f.do(
			t,
			http.MethodGet,
			views.DisplayURL(f.campaignID),
			cookie,
			nil,
			false,
		); w.Code != http.StatusOK {
			t.Errorf("%s: page %d", name, w.Code)
		}
	}
	// A player of another campaign reads it too: it is the table's screen.
	if w := f.do(
		t,
		http.MethodGet,
		views.DisplayURL(f.other),
		player,
		nil,
		false,
	); w.Code != http.StatusOK {
		t.Errorf("player of another campaign: page %d", w.Code)
	}
	if w := f.do(
		t,
		http.MethodGet,
		views.DisplayURL(9999),
		"",
		nil,
		false,
	); w.Code != http.StatusNotFound {
		t.Errorf("unknown campaign: page %d", w.Code)
	}

	if w := f.do(
		t,
		http.MethodGet,
		pic+"?v=anything",
		"",
		nil,
		false,
	); w.Code != http.StatusNotFound {
		t.Errorf("nothing shown: %d", w.Code)
	}
	if got := f.pick(t, gm, views.DisplayAttachment, f.upload); got != http.StatusNoContent {
		t.Fatalf("pick: %d", got)
	}
	v, err := f.app.displayView(t.Context(), f.campaignID)
	if err != nil || v.Src == "" {
		t.Fatalf("view %+v %v", v, err)
	}
	w := f.do(t, http.MethodGet, v.Src, "", nil, false)
	if w.Code != http.StatusOK || w.Header().Get("Content-Type") != "image/png" ||
		w.Header().Get("Cache-Control") != cacheForever {
		t.Errorf("current picture: %d %v", w.Code, w.Header())
	}
	for _, stale := range []string{pic, pic + "?v=", pic + "?v=attachment%3A9999", pic + "?v=image%3A9999"} {
		if w := f.do(t, http.MethodGet, stale, "", nil, false); w.Code != http.StatusNotFound {
			t.Errorf("%s: %d", stale, w.Code)
		}
	}

	// A linked image redirects to its link; the join code to its QR.
	if got := f.pick(t, gm, views.DisplayImage, f.image); got != http.StatusNoContent {
		t.Fatalf("pick: %d", got)
	}
	v, _ = f.app.displayView(t.Context(), f.campaignID)
	if w := f.do(t, http.MethodGet, v.Src, "", nil, false); w.Code != http.StatusFound ||
		w.Header().Get("Location") != "https://example.com/tavern.png" {
		t.Errorf("linked image: %d %v", w.Code, w.Header())
	}
	if got := f.pick(t, gm, views.DisplayJoin, 0); got != http.StatusNoContent {
		t.Fatalf("pick: %d", got)
	}
	v, _ = f.app.displayView(t.Context(), f.campaignID)
	if w := f.do(t, http.MethodGet, v.Src, "", nil, false); w.Code != http.StatusFound ||
		w.Header().Get("Location") != views.JoinQRSrc(f.campaignID) {
		t.Errorf("join code: %d %v", w.Code, w.Header())
	}
}

// TestDisplayFollowsImage: a deleted image empties the display, a replaced
// one changes its picture address, and a deleted campaign drops its pick.
func TestDisplayFollowsImage(t *testing.T) {
	t.Parallel()
	f := newDisplayFixture(t)
	gm := f.token(t, enum.RoleAdmin)
	if got := f.pick(t, gm, views.DisplayImage, f.image); got != http.StatusNoContent {
		t.Fatalf("pick: %d", got)
	}
	before, err := f.app.displayView(t.Context(), f.campaignID)
	if err != nil || before.Pick == "" || before.Name != "Tavern" || before.Campaign == "" {
		t.Fatalf("view %+v %v", before, err)
	}

	if err := f.q().UpdateImage(t.Context(), sqlc.UpdateImageParams{
		ID:   f.image,
		Name: "Tavern",
		Url:  sql.NullString{String: "https://example.com/tavern2.png", Valid: true},
	}); err != nil {
		t.Fatal(err)
	}
	after, _ := f.app.displayView(t.Context(), f.campaignID)
	if after.Pick != before.Pick || after.Src == before.Src {
		t.Errorf("replaced: pick %q src %q, was %q", after.Pick, after.Src, before.Src)
	}
	// The old address no longer serves.
	if w := f.do(t, http.MethodGet, before.Src, "", nil, false); w.Code != http.StatusNotFound {
		t.Errorf("old address: %d", w.Code)
	}

	if w := f.do(
		t,
		http.MethodPost,
		route.Path(route.Image+route.Delete, f.image),
		gm,
		nil,
		true,
	); w.Code >= 400 {
		t.Fatalf("delete: %d %s", w.Code, w.Body)
	}
	if gone, _ := f.app.displayView(t.Context(), f.campaignID); gone.Pick != "" || gone.Src != "" {
		t.Errorf("after delete: %+v", gone)
	}

	if got := f.pick(t, gm, views.DisplayJoin, 0); got != http.StatusNoContent {
		t.Fatalf("pick: %d", got)
	}
	if w := f.do(
		t,
		http.MethodPost,
		route.Path(route.CampaignDelete, f.campaignID),
		gm,
		nil,
		true,
	); w.Code >= 400 {
		t.Fatalf("delete campaign: %d %s", w.Code, w.Body)
	}
	st, _ := loadSettings(f.app.DataDir)
	if _, ok := st.Display[f.campaignID]; ok {
		t.Errorf("settings still hold the deleted campaign's pick: %+v", st.Display)
	}
}

// TestDisplayLiveState: the marker's keys are always the same three, empty
// while nothing is shown, so a pick never changes its shape.
func TestDisplayLiveState(t *testing.T) {
	t.Parallel()
	f := newDisplayFixture(t)
	gm := f.token(t, enum.RoleAdmin)
	view := views.LiveKey(views.LiveDisplay, f.campaignID)
	empty, ok := f.stateOf(t, view)
	if !ok || empty["display.pick"] != "" || empty["display.src"] != "" {
		t.Fatalf("empty: %v %v", empty, ok)
	}
	if got := f.pick(t, gm, views.DisplayImage, f.image); got != http.StatusNoContent {
		t.Fatalf("pick: %d", got)
	}
	shown, ok := f.stateOf(t, view)
	if !ok || shown["display.pick"] == "" || shown["display.src"] == "" ||
		shown["display.name"] != "Tavern" {
		t.Fatalf("shown: %v %v", shown, ok)
	}
	if empty[hub.HashKey] != shown[hub.HashKey] {
		t.Errorf("a pick changed the shape: %v, %v", empty, shown)
	}
	if _, ok := f.stateOf(t, views.LiveKey(views.LiveDisplay, 9999)); ok {
		t.Error("an unknown campaign has a display")
	}
}
