package web

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"testing"

	"gm-session-manager/internal/auth"
	"gm-session-manager/internal/db/sqlc"
	"gm-session-manager/internal/dnd5e"
	"gm-session-manager/internal/enum"
	"gm-session-manager/internal/hub"
	"gm-session-manager/internal/perm"
	"gm-session-manager/internal/route"
	"gm-session-manager/internal/web/core"
)

// TestNoteTitleEnterPosts: Enter in a note's title posts the rename through
// htmx; with only a change trigger the browser submits the form as a GET
// to the page, putting the title in the address.
func TestNoteTitleEnterPosts(t *testing.T) {
	t.Parallel()
	e := newTestEnv(t)
	note, err := e.q().
		CreateNote(t.Context(), sqlc.CreateNoteParams{CampaignID: e.campaignID, Kind: enum.NoteGeneric, Title: "Plans"})
	if err != nil {
		t.Fatal(err)
	}
	w := e.do(
		t,
		http.MethodGet,
		route.Path(route.Note, note.ID),
		e.token(t, enum.RoleAdmin),
		nil,
		false,
	)
	form := regexp.MustCompile(`<form[^>]*hx-post="` + regexp.QuoteMeta(route.Path(route.NoteRename, note.ID)) + `"[^>]*hx-trigger="([^"]*)"`).
		FindStringSubmatch(w.Body.String())
	if form == nil {
		t.Fatalf("no title form with an hx-trigger on the note page")
	}
	if !strings.Contains(form[1], "submit") {
		t.Errorf("title form triggers on %q, want submit too", form[1])
	}
}

// TestNoteViewAudiences: each 'listed' block of one note shows its own
// audience to the GM, and a player sees only the blocks listing them.
func TestNoteViewAudiences(t *testing.T) {
	t.Parallel()
	e := newTestEnv(t)
	ctx := t.Context()
	bram, err := e.q().
		CreateCharacterWithSheet(ctx, sqlc.CreateCharacterWithSheetParams{CampaignID: e.campaignID, Name: "Bram", System: "dnd5e", SheetJson: "{}"})
	if err != nil {
		t.Fatal(err)
	}
	note, err := e.q().
		CreateNote(ctx, sqlc.CreateNoteParams{CampaignID: e.campaignID, Kind: enum.NoteGeneric, Title: "Plans"})
	if err != nil {
		t.Fatal(err)
	}
	want := [][]int64{{e.characterID}, {bram.ID}, {e.characterID, bram.ID}, nil}
	var ids []int64
	for _, who := range want {
		b, err := e.q().
			CreateBlock(ctx, sqlc.CreateBlockParams{NoteID: note.ID, Visibility: enum.VisListed})
		if err != nil {
			t.Fatal(err)
		}
		for _, c := range who {
			if err := e.q().
				AddBlockAudience(ctx, sqlc.AddBlockAudienceParams{BlockID: b.ID, CharacterID: c}); err != nil {
				t.Fatal(err)
			}
		}
		ids = append(ids, b.ID)
	}
	nv, _, err := e.app.noteView(ctx, perm.GM, note)
	if err != nil {
		t.Fatal(err)
	}
	if len(nv.Blocks) != len(want) {
		t.Fatalf("gm sees %d blocks, want %d", len(nv.Blocks), len(want))
	}
	for i, b := range nv.Blocks {
		if b.ID != ids[i] || !slices.Equal(b.Audience, want[i]) {
			t.Errorf("block %d audience %v, want %v", i, b.Audience, want[i])
		}
	}
	nv, _, err = e.app.noteView(ctx, perm.Player(bram.ID), note)
	if err != nil {
		t.Fatal(err)
	}
	if len(nv.Blocks) != 2 || nv.Blocks[0].ID != ids[1] || nv.Blocks[1].ID != ids[2] ||
		nv.Blocks[0].Audience != nil {
		t.Errorf("player's blocks: %+v", nv.Blocks)
	}
}

// do sends a request as a device. htmx marks the request as an htmx one.
func (e testEnv) do(
	t testing.TB,
	method, path, cookie string,
	form url.Values,
	htmx bool,
) *httptest.ResponseRecorder {
	t.Helper()
	var body io.Reader
	if form != nil {
		body = strings.NewReader(form.Encode())
	}
	req := httptest.NewRequestWithContext(t.Context(), method, path, body)
	if form != nil {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	if htmx {
		req.Header.Set("HX-Request", "true")
	}
	req.RemoteAddr = lanAddr
	if cookie != "" {
		req.AddCookie(&http.Cookie{Name: auth.CookieName, Value: cookie})
	}
	w := httptest.NewRecorder()
	e.router.ServeHTTP(w, req)
	return w
}

func (e testEnv) doJSON(t *testing.T, path, cookie string, body any) *httptest.ResponseRecorder {
	t.Helper()
	b, _ := json.Marshal(body)
	req := httptest.NewRequestWithContext(
		t.Context(),
		http.MethodPost,
		path,
		strings.NewReader(string(b)),
	)
	req.Header.Set("Content-Type", "application/json")
	req.RemoteAddr = lanAddr
	req.AddCookie(&http.Cookie{Name: auth.CookieName, Value: cookie})
	w := httptest.NewRecorder()
	e.router.ServeHTTP(w, req)
	return w
}

func (e testEnv) q() *sqlc.Queries { return e.app.Store.Queries }

func TestJoinOpenCampaign(t *testing.T) {
	t.Parallel()
	e := newTestEnv(t)
	w := e.do(
		t,
		http.MethodPost,
		route.Path(route.JoinCreate, e.campaignID),
		"",
		url.Values{"name": {"Bob"}},
		false,
	)
	if w.Code != http.StatusSeeOther {
		t.Fatalf("status %d: %s", w.Code, w.Body)
	}
	c := sessionCookie(w)
	if c == nil || !e.alive(t, c.Value) {
		t.Fatal("open join did not log the device in")
	}
	// A new sheet has nothing to catch up at the next startup.
	chars, err := e.q().ListCharactersByCampaign(t.Context(), e.campaignID)
	if err != nil {
		t.Fatal(err)
	}
	for _, ch := range chars {
		s, err := dnd5e.ParseSheet(ch.SheetJson)
		if ch.Name == "Bob" && (err != nil || s.EffectsVersion != dnd5e.EffectsVersion) {
			t.Errorf("new sheet effects version %d (%v)", s.EffectsVersion, err)
		}
	}
	// A device with a session cannot join again without logging out.
	join := route.Path(route.JoinCreate, e.campaignID)
	w = e.do(t, http.MethodPost, join, c.Value, url.Values{"name": {"Eve"}}, false)
	if sessionCookie(w) != nil {
		t.Error("second join issued another session")
	}
}

func TestClaimNeedsApproval(t *testing.T) {
	t.Parallel()
	e := newTestEnv(t)
	gm := e.token(t, enum.RoleAdmin)

	claim := route.Path(route.JoinClaim, e.campaignID, e.characterID)
	for _, player := range []string{"", "Thirteen char"} {
		if w := e.do(
			t,
			http.MethodPost,
			claim,
			"",
			url.Values{"player": {player}},
			false,
		); w.Code != http.StatusUnprocessableEntity {
			t.Errorf("player %q: status %d", player, w.Code)
		}
	}
	if len(e.app.Hub.PendingList(e.campaignID)) != 0 {
		t.Fatal("a refused claim left a request")
	}
	w := e.do(t, http.MethodPost, claim, "", url.Values{"player": {"Mira"}}, false)
	if w.Code != http.StatusOK || sessionCookie(w) != nil {
		t.Fatalf("claim: status %d, cookie %v", w.Code, sessionCookie(w))
	}
	pending := e.app.Hub.PendingList(e.campaignID)
	if len(pending) != 1 || pending[0].Player != "Mira" {
		t.Fatalf("pending %+v", pending)
	}
	p, _ := e.app.Hub.PendingBySecret(pendingSecret(t, e, pending[0].ID))

	// Before approval the secret redeems nothing.
	w = e.do(t, http.MethodPost, route.RequestsComplete, "", url.Values{"secret": {p.Secret}}, true)
	if sessionCookie(w) != nil {
		t.Fatal("redeemed before approval")
	}
	// A player cannot approve; the GM can.
	player := e.token(t, enum.RolePlayer)
	approve := route.Path(route.CampaignRequestDecision, e.campaignID, p.ID, "approve")
	if w := e.do(t, http.MethodPost, approve, player, nil, true); w.Code != http.StatusForbidden {
		t.Errorf("player approve: %d", w.Code)
	}
	if w := e.do(t, http.MethodPost, approve, gm, nil, true); w.Code != http.StatusOK {
		t.Fatalf("approve: %d %s", w.Code, w.Body)
	}
	w = e.do(t, http.MethodPost, route.RequestsComplete, "", url.Values{"secret": {p.Secret}}, true)
	c := sessionCookie(w)
	if c == nil || w.Header().Get("HX-Redirect") != "/" {
		t.Fatalf("complete: %d %v", w.Code, w.Header())
	}
	sess, err := e.mgr.Resolve(t.Context(), c.Value)
	if err != nil || sess.CharacterID.Int64 != e.characterID {
		t.Fatalf("session %+v %v", sess, err)
	}

	// Kick: the session is gone and the device is anonymous again.
	if w := e.do(
		t,
		http.MethodPost,
		route.Path(route.SessionKick, sess.ID),
		gm,
		nil,
		true,
	); w.Code != http.StatusOK {
		t.Fatalf("kick: %d %s", w.Code, w.Body)
	}
	if e.alive(t, c.Value) {
		t.Error("kicked session still works")
	}
}

// TestJoinBurst is the table scanning the code at once: approve-all takes
// only the requests the GM saw, on any GM page.
func TestJoinBurst(t *testing.T) {
	t.Parallel()
	e := newTestEnv(t)
	gm := e.token(t, enum.RoleAdmin)
	if err := e.q().
		SetCampaignOpenJoin(t.Context(), sqlc.SetCampaignOpenJoinParams{ID: e.campaignID, OpenJoin: false}); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"Ann", "Ben", "Cat"} {
		e.do(
			t,
			http.MethodPost,
			route.Path(route.JoinCreate, e.campaignID),
			"",
			url.Values{"name": {name}, "player": {name}},
			false,
		)
	}
	p := e.app.Hub.PendingList(e.campaignID)
	if len(p) != 3 {
		t.Fatalf("pending %+v", p)
	}
	if w := e.do(
		t,
		http.MethodGet,
		route.Compendium,
		gm,
		nil,
		false,
	); !strings.Contains(w.Body.String(), route.Path(route.CampaignRequestsDecision, e.campaignID, "approve")) ||
		!strings.Contains(w.Body.String(), "Cat") {
		t.Error("compendium page does not show the requests")
	}

	// The GM saw only the first two when they clicked.
	all := func(decision string) string {
		return route.Path(route.CampaignRequestsDecision, e.campaignID, decision)
	}
	if w := e.do(
		t,
		http.MethodPost,
		all("approve"),
		gm,
		url.Values{"id": {p[0].ID, p[1].ID}},
		true,
	); w.Code != http.StatusOK {
		t.Fatalf("approve all: %d %s", w.Code, w.Body)
	}
	if left := e.app.Hub.PendingList(e.campaignID); len(left) != 1 || left[0].ID != p[2].ID {
		t.Fatalf("still waiting %+v", left)
	}
	for _, r := range p[:2] {
		redeem := url.Values{"secret": {r.Secret}}
		w := e.do(t, http.MethodPost, route.RequestsComplete, "", redeem, true)
		if sessionCookie(w) == nil {
			t.Errorf("%s not logged in", r.Name)
		}
		w = e.do(t, http.MethodPost, route.RequestsComplete, "", redeem, true)
		if sessionCookie(w) != nil {
			t.Errorf("%s redeemed twice", r.Name)
		}
	}

	if w := e.do(
		t,
		http.MethodPost,
		all("deny"),
		gm,
		url.Values{"id": {p[2].ID}},
		true,
	); w.Code != http.StatusOK {
		t.Fatalf("deny all: %d %s", w.Code, w.Body)
	}
	if left := e.app.Hub.PendingList(e.campaignID); len(left) != 0 {
		t.Errorf("still waiting after deny %+v", left)
	}
	w := e.do(
		t,
		http.MethodPost,
		route.RequestsComplete,
		"",
		url.Values{"secret": {p[2].Secret}},
		true,
	)
	if sessionCookie(w) != nil {
		t.Error("denied request logged in")
	}
}

// pendingSecret finds a request's secret the way the visitor's page does.
func pendingSecret(t *testing.T, e testEnv, id string) string {
	t.Helper()
	for _, p := range e.app.Hub.PendingList(e.campaignID) {
		if p.ID == id {
			return p.Secret
		}
	}
	t.Fatal("request not found")
	return ""
}

func TestWaitingPageCarriesSecret(t *testing.T) {
	t.Parallel()
	e := newTestEnv(t)
	if err := e.q().
		SetCampaignOpenJoin(t.Context(), sqlc.SetCampaignOpenJoinParams{ID: e.campaignID, OpenJoin: false}); err != nil {
		t.Fatal(err)
	}
	w := e.do(
		t,
		http.MethodPost,
		route.Path(route.JoinCreate, e.campaignID),
		"",
		url.Values{"name": {"Zed"}, "player": {"Mira"}},
		false,
	)
	if sessionCookie(w) != nil {
		t.Fatal("closed campaign created a session without approval")
	}
	p := e.app.Hub.PendingList(e.campaignID)
	if len(p) != 1 || p[0].Kind != hub.PendingCreate {
		t.Fatalf("pending %+v", p)
	}
	if !strings.Contains(w.Body.String(), route.WS+"?pending="+p[0].Secret) {
		t.Error("waiting page does not connect its websocket")
	}
}

func TestCommandPermissions(t *testing.T) {
	t.Parallel()
	e := newTestEnv(t)
	player := e.token(t, enum.RolePlayer)
	gm := e.token(t, enum.RoleAdmin)
	other, err := e.q().
		CreateCharacterWithSheet(t.Context(), sqlc.CreateCharacterWithSheetParams{CampaignID: e.campaignID, Name: "Bob", System: "dnd5e", SheetJson: "{}"})
	if err != nil {
		t.Fatal(err)
	}
	bob, _, err := e.mgr.IssuePlayer(t.Context(), other.ID)
	if err != nil {
		t.Fatal(err)
	}
	cmdPath := route.Path(route.CharacterCmd, e.characterID)
	tests := []struct {
		name, cookie, cmd string
		want              int
	}{
		{"owner sheet", player, "set ac 15", http.StatusOK},
		{"owner hp", player, "maxhp =20", http.StatusOK},
		{"gm hp", gm, "hp -3", http.StatusOK},
		{"gm condition", gm, "toggle prone", http.StatusOK},
		{"gm sheet refused", gm, "set ac 18", http.StatusUnprocessableEntity},
		{"other player refused", bob, "hp -1", http.StatusUnprocessableEntity},
		{"bad command", player, "dance", http.StatusUnprocessableEntity},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := e.do(t, http.MethodPost, cmdPath, tt.cookie, url.Values{"cmd": {tt.cmd}}, true)
			if w.Code != tt.want {
				t.Errorf("status %d, want %d: %s", w.Code, tt.want, w.Body)
			}
		})
	}
	ch, _ := e.q().GetCharacter(t.Context(), e.characterID)
	if !strings.Contains(ch.SheetJson, `"ac_bonus":15`) || ch.MaxHp != 20 || ch.Hp != -3 {
		t.Errorf("character after commands: %+v", ch)
	}
	conds, _ := e.q().ListConditionsByCharacter(t.Context(), core.NullID(e.characterID))
	if len(conds) != 1 || conds[0].Slug != "prone" {
		t.Errorf("conditions %+v", conds)
	}
}

// TestHPQuickForm checks the HP card's form names a missing amount instead
// of failing as an unknown command.
func TestHPQuickForm(t *testing.T) {
	t.Parallel()
	e := newTestEnv(t)
	player := e.token(t, enum.RolePlayer)
	cmdPath := route.Path(route.CharacterCmd, e.characterID)
	for _, tt := range []struct {
		name, op, amount string
		want             int
	}{
		{"maxhp first", "", "", http.StatusOK},
		{"empty heal", "heal", "", http.StatusUnprocessableEntity},
		{"zero damage", "damage", "0", http.StatusUnprocessableEntity},
		{"bad op", "explode", "3", http.StatusUnprocessableEntity},
		{"damage", "damage", "3", http.StatusOK},
	} {
		t.Run(tt.name, func(t *testing.T) {
			form := url.Values{"hp_op": {tt.op}, "hp_amount": {tt.amount}}
			if tt.op == "" {
				form = url.Values{"cmd": {"maxhp =20"}}
			}
			w := e.do(t, http.MethodPost, cmdPath, player, form, true)
			if w.Code != tt.want {
				t.Errorf("status %d, want %d: %s", w.Code, tt.want, w.Body)
			}
			if tt.want != http.StatusOK &&
				(!strings.Contains(w.Body.String(), "hit points") || strings.Contains(w.Body.String(), "unknown command")) {
				t.Errorf("message: %s", w.Body)
			}
		})
	}
	if ch, _ := e.q().GetCharacter(t.Context(), e.characterID); ch.Hp != -3 {
		t.Errorf("hp %d, want -3", ch.Hp)
	}
}

// TestCommandBuilder renders every builder form for the owner only, and
// checks that its fields become commands with free text kept as typed.
func TestCommandBuilder(t *testing.T) {
	t.Parallel()
	e := newTestEnv(t)
	player := e.token(t, enum.RolePlayer)
	gm := e.token(t, enum.RoleAdmin)
	base := route.Path(route.CharacterBuilder, e.characterID) + "?verb="
	for _, verb := range []string{"", "hp", "conditions", "rest", "abilities", "profs", "details", "weapons", "mods", "slots", "spells", "items", "coins", "features"} {
		if w := e.do(t, http.MethodGet, base+verb, player, nil, true); w.Code != http.StatusOK {
			t.Errorf("verb %q: status %d: %s", verb, w.Code, w.Body)
		}
	}
	// The score field starts at the preselected ability's score.
	e.do(
		t,
		http.MethodPost,
		route.Path(route.CharacterCmd, e.characterID),
		player,
		url.Values{"cmd": {"set ability wis 17"}},
		true,
	)
	if w := e.do(
		t,
		http.MethodGet,
		base+"abilities&op=ability&subject=wis",
		player,
		nil,
		true,
	); !strings.Contains(
		w.Body.String(),
		`value="17"`,
	) {
		t.Errorf("ability not preselected: %s", w.Body)
	}
	if w := e.do(t, http.MethodGet, base+"hp", gm, nil, true); w.Code == http.StatusOK {
		t.Error("GM got the owner's builder")
	}
	cmdPath := route.Path(route.CharacterCmd, e.characterID)
	for _, form := range []url.Values{
		{"prefix": {"set ability"}, "subject": {"dex"}, "sign": {""}, "n": {"16"}},
		{"prefix": {"weapon add"}, "subject": {"Rapier"}, "ability": {"finesse"}, "dice": {"1d8"}, "dtype": {"piercing"}, "prof": {"prof"}},
		{"prefix": {"mod add"}, "subject": {"attack.Rapier"}, "sign": {""}, "n": {"1"}, "text": {`"Lucky" blade`}},
		{"prefix": {"set backstory"}, "text": {"Line one\nSaid \"hi\""}},
	} {
		if w := e.do(t, http.MethodPost, cmdPath, player, form, true); w.Code != http.StatusOK {
			t.Fatalf("%v: status %d: %s", form, w.Code, w.Body)
		}
	}
	// Tapping a skill or save opens just its proficiency; one tap sets it.
	for path, want := range map[string]string{
		"profs&op=skill&subject=stealth":       "Stealth",
		"profs&op=save&subject=con":            "Constitution save",
		"weapons&op=weapon-add&subject=Rapier": "weapon remove",
	} {
		if w := e.do(
			t,
			http.MethodGet,
			base+path,
			player,
			nil,
			true,
		); !strings.Contains(
			w.Body.String(),
			want,
		) {
			t.Errorf("%s lacks %q: %s", path, want, w.Body)
		}
	}
	for _, form := range []url.Values{
		{"prefix": {"prof set skill"}, "subject": {"stealth"}, "text": {"expertise"}},
		{"prefix": {"prof set save"}, "subject": {"con"}, "text": {"proficient"}},
	} {
		if w := e.do(t, http.MethodPost, cmdPath, player, form, true); w.Code != http.StatusOK {
			t.Fatalf("%v: status %d: %s", form, w.Code, w.Body)
		}
	}
	// Tapping the modifier opens it for editing.
	if w := e.do(
		t,
		http.MethodGet,
		base+"mods&op=mod-edit&subject=0",
		player,
		nil,
		true,
	); !strings.Contains(w.Body.String(), `value="mod edit"`) ||
		!strings.Contains(w.Body.String(), `Lucky`) {
		t.Errorf("edit form: %s", w.Body)
	}
	for _, form := range []url.Values{
		{"prefix": {"mod edit"}, "from": {"attack.Rapier"}, "fromnote": {`"Lucky" blade`}, "subject": {"ac"}, "sign": {""}, "n": {"2"}, "text": {"Shield spell"}},
		{"prefix": {"mod add"}, "subject": {"init"}, "sign": {""}, "n": {"5"}, "text": {"Alert"}},
		// The edit form's Remove button: its hx-vals replace the form's fields.
		{"prefix": {"mod remove"}, "subject": {"init"}, "text": {"Alert"}},
	} {
		if w := e.do(t, http.MethodPost, cmdPath, player, form, true); w.Code != http.StatusOK {
			t.Fatalf("%v: status %d: %s", form, w.Code, w.Body)
		}
	}
	ch, _ := e.q().GetCharacter(t.Context(), e.characterID)
	if !strings.Contains(
		ch.SheetJson,
		`"modifiers":[{"target":"ac","value":2,"note":"Shield spell"}]`,
	) {
		t.Errorf("modifiers after edit and remove: %s", ch.SheetJson)
	}
	for _, want := range []string{`"dex":16`, `"save_profs":["con"]`, `"skill_profs":["stealth"],"expertise":["stealth"]`, `"name":"Rapier","ability":"finesse","dice":"1d8","damage_type":"piercing","proficient":true`, `"backstory":"Line one\nSaid \"hi\""`} {
		if !strings.Contains(ch.SheetJson, want) {
			t.Errorf("sheet lacks %s: %s", want, ch.SheetJson)
		}
	}
}

// TestServerSideStripping checks that hidden data is never in a player's
// response at all, not merely hidden on the page.
func TestServerSideStripping(t *testing.T) {
	t.Parallel()
	e := newTestEnv(t)
	ctx := t.Context()
	player := e.token(t, enum.RolePlayer)

	ent, err := e.q().CreateEntity(ctx, sqlc.CreateEntityParams{
		CampaignID: e.campaignID,
		Kind:       "npc",
		Name:       "Mira",
		IsRevealed: true,
		FieldsJson: `{"role":{"value":"Innkeeper","is_revealed":true},"secret":{"value":"Is the lich","is_revealed":false}}`,
	})
	if err != nil {
		t.Fatal(err)
	}
	body := e.do(
		t,
		http.MethodGet,
		route.Path(route.Entity, ent.ID),
		player,
		nil,
		false,
	).Body.String()
	if !strings.Contains(body, "Innkeeper") || strings.Contains(body, "lich") ||
		strings.Contains(body, ">secret<") {
		t.Errorf("entity page leaks or misses fields")
	}

	note, _ := e.q().
		CreateNote(ctx, sqlc.CreateNoteParams{CampaignID: e.campaignID, Kind: "generic", Title: "Plans"})
	secret, _ := e.q().CreateBlock(ctx, sqlc.CreateBlockParams{NoteID: note.ID, Visibility: "gm"})
	if w := e.do(
		t,
		http.MethodGet,
		route.Path(route.BlockDoc, secret.ID),
		player,
		nil,
		false,
	); w.Code != http.StatusNotFound {
		t.Errorf("player read a GM block: %d", w.Code)
	}
	if w := e.do(
		t,
		http.MethodGet,
		route.Path(route.Note, note.ID),
		player,
		nil,
		false,
	); w.Code != http.StatusNotFound ||
		strings.Contains(w.Body.String(), "Plans") {
		t.Errorf("player saw a GM-only note: %d", w.Code)
	}

	enc, _ := e.q().
		CreateEncounter(ctx, sqlc.CreateEncounterParams{CampaignID: e.campaignID, Name: "Ambush"})
	if _, err := e.q().
		CreateCombatant(ctx, sqlc.CreateCombatantParams{EncounterID: enc.ID, Name: "Ogre", Hp: 59, MaxHp: 59, Ac: 11}); err != nil {
		t.Fatal(err)
	}
	if _, err := e.q().
		CreateCombatant(ctx, sqlc.CreateCombatantParams{EncounterID: enc.ID, CharacterID: core.NullID(e.characterID), Name: "Alice"}); err != nil {
		t.Fatal(err)
	}
	cb, _ := e.q().ListCombatants(ctx, enc.ID)
	if err := e.q().
		UpdateEncounterState(ctx, sqlc.UpdateEncounterStateParams{ID: enc.ID, Status: "active", Round: 1, ActiveCombatantID: core.NullID(cb[0].ID)}); err != nil {
		t.Fatal(err)
	}
	body = e.do(
		t,
		http.MethodGet,
		route.Path(route.CampaignCombat, e.campaignID),
		player,
		nil,
		false,
	).Body.String()
	if !strings.Contains(body, "Ogre") || strings.Contains(body, "59/59") {
		t.Errorf("combat page leaks monster HP or misses the monster")
	}
}

func TestSubmitStepsRefusesScriptLinks(t *testing.T) {
	t.Parallel()
	e := newTestEnv(t)
	gm := e.token(t, enum.RoleAdmin)
	note, _ := e.q().
		CreateNote(t.Context(), sqlc.CreateNoteParams{CampaignID: e.campaignID, Kind: "generic", Title: "Log"})
	b, _ := e.q().
		CreateBlock(t.Context(), sqlc.CreateBlockParams{NoteID: note.ID, Visibility: "players", PlayersCanEdit: true})
	hrefs := map[string]bool{
		"javascript:alert(1)":     false,
		"JavaScript:x":            false,
		"  javascript:x":          false,
		"java\tscript:x":          false,
		"data:text/html,x":        false,
		"vbscript:x":              false,
		"https://example.com":     true,
		"http://x":                true,
		route.Path(route.Note, 3): true,
		"#a":                      true,
		"":                        true,
		"mailto:a@example.com":    true,
		"https://x/%zz":           true, // no script; refusing would block every later snapshot
		"ftp://files.example":     true,
		"sms:123":                 true, // TipTap autolinks these
	}
	version := 0
	for href, ok := range hrefs {
		mark := map[string]any{"type": "link", "attrs": map[string]any{"href": href}}
		steps := map[string]json.RawMessage{
			"addMark": mustJSON(
				t,
				map[string]any{"stepType": "addMark", "from": 1, "to": 2, "mark": mark},
			),
			"replace": mustJSON(
				t,
				map[string]any{"stepType": "replace", "from": 1, "to": 1, "slice": map[string]any{
					"content": []any{
						map[string]any{"type": "text", "text": "a", "marks": []any{mark}},
					},
				}},
			),
		}
		for name, step := range steps {
			w := e.doJSON(
				t,
				route.Path(route.BlockSteps, b.ID),
				gm,
				map[string]any{
					"version":  version,
					"clientID": "c",
					"steps":    []json.RawMessage{step},
				},
			)
			if got := w.Code == http.StatusOK; got != ok ||
				(!ok && w.Code != http.StatusUnprocessableEntity) {
				t.Errorf("%s href %q: %d", name, href, w.Code)
			}
			if w.Code == http.StatusOK {
				version++
			}
		}
	}
	// The snapshot endpoint takes the whole document.
	for href, ok := range hrefs {
		doc := map[string]any{
			"type": "doc",
			"content": []any{map[string]any{"type": "paragraph", "content": []any{
				map[string]any{
					"type": "text",
					"text": "a",
					"marks": []any{
						map[string]any{"type": "link", "attrs": map[string]any{"href": href}},
					},
				},
			}}},
		}
		w := e.doJSON(
			t,
			route.Path(route.BlockSnapshot, b.ID),
			gm,
			map[string]any{"version": 1, "doc": doc, "text": "a", "links": []any{}},
		)
		if got := w.Code < 300; got != ok || (!ok && w.Code != http.StatusUnprocessableEntity) {
			t.Errorf("snapshot href %q: %d", href, w.Code)
		}
	}
}

func TestSubmitStepsLimits(t *testing.T) {
	t.Parallel()
	e := newTestEnv(t)
	gm := e.token(t, enum.RoleAdmin)
	note, _ := e.q().
		CreateNote(t.Context(), sqlc.CreateNoteParams{CampaignID: e.campaignID, Kind: "generic", Title: "Log"})
	b, _ := e.q().
		CreateBlock(t.Context(), sqlc.CreateBlockParams{NoteID: note.ID, Visibility: "players", PlayersCanEdit: true})
	valid := json.RawMessage(
		`{"stepType":"replace","from":1,"to":1,"slice":{"content":[{"type":"text","text":"a"}]}}`,
	)
	many := make([]json.RawMessage, maxSteps+1)
	for i := range many {
		many[i] = valid
	}
	big := mustJSON(
		t,
		map[string]any{"stepType": "replace", "pad": strings.Repeat("x", maxStepBytes)},
	)
	cases := []struct {
		name  string
		steps []json.RawMessage
		want  int
	}{
		{"too many steps", many, http.StatusBadRequest},
		{"step too big", []json.RawMessage{big}, http.StatusBadRequest},
		{"empty object", []json.RawMessage{json.RawMessage(`{}`)}, http.StatusUnprocessableEntity},
		{
			"stepType not a string",
			[]json.RawMessage{json.RawMessage(`{"stepType":5}`)},
			http.StatusUnprocessableEntity,
		},
		{"valid replace", []json.RawMessage{valid}, http.StatusOK},
	}
	for _, tc := range cases {
		w := e.doJSON(
			t,
			route.Path(route.BlockSteps, b.ID),
			gm,
			map[string]any{"version": 0, "clientID": "c", "steps": tc.steps},
		)
		if w.Code != tc.want {
			t.Errorf("%s: got %d, want %d", tc.name, w.Code, tc.want)
		}
		// notes.js shows this text in a toast.
		if tc.want == http.StatusBadRequest && !strings.Contains(w.Body.String(), "too large") {
			t.Errorf("%s: unreadable error %s", tc.name, w.Body)
		}
	}
}

func TestBlockDocGone(t *testing.T) {
	t.Parallel()
	e := newTestEnv(t)
	gm := e.token(t, enum.RoleAdmin)
	note, _ := e.q().
		CreateNote(t.Context(), sqlc.CreateNoteParams{CampaignID: e.campaignID, Kind: "generic", Title: "Log"})
	b, _ := e.q().
		CreateBlock(t.Context(), sqlc.CreateBlockParams{NoteID: note.ID, Visibility: "players"})
	// A version with no steps behind it: the document cannot be rebuilt.
	if err := e.q().
		SetBlockVersion(t.Context(), sqlc.SetBlockVersionParams{ID: b.ID, Version: 5}); err != nil {
		t.Fatal(err)
	}
	if w := e.do(
		t,
		http.MethodGet,
		route.Path(route.BlockDoc, b.ID),
		gm,
		nil,
		false,
	); w.Code != http.StatusGone {
		t.Errorf("got %d, want 410", w.Code)
	}
}

func mustJSON(t *testing.T, v any) json.RawMessage {
	t.Helper()
	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func TestCollabConflict(t *testing.T) {
	t.Parallel()
	e := newTestEnv(t)
	ctx := t.Context()
	gm := e.token(t, enum.RoleAdmin)
	note, _ := e.q().
		CreateNote(ctx, sqlc.CreateNoteParams{CampaignID: e.campaignID, Kind: "generic", Title: "Log"})
	b, _ := e.q().
		CreateBlock(ctx, sqlc.CreateBlockParams{NoteID: note.ID, Visibility: "players", PlayersCanEdit: true})
	path := route.Path(route.BlockSteps, b.ID)
	step := json.RawMessage(
		`{"stepType":"replace","from":1,"to":1,"slice":{"content":[{"type":"text","text":"a"}]}}`,
	)

	w := e.doJSON(
		t,
		path,
		gm,
		map[string]any{"version": 0, "clientID": "c1", "steps": []json.RawMessage{step}},
	)
	if w.Code != http.StatusOK {
		t.Fatalf("first submit: %d %s", w.Code, w.Body)
	}
	// A second client still at version 0 must rebase.
	w = e.doJSON(
		t,
		path,
		e.token(t, enum.RolePlayer),
		map[string]any{"version": 0, "clientID": "c2", "steps": []json.RawMessage{step}},
	)
	if w.Code != http.StatusConflict {
		t.Fatalf("stale submit: %d", w.Code)
	}
	var p stepsPayload
	if err := json.Unmarshal(
		w.Body.Bytes(),
		&p,
	); err != nil || len(p.Steps) != 1 ||
		p.ClientIDs[0] != "c1" {
		t.Errorf("conflict payload %+v %v", p, err)
	}

	snapshot := func(version int) {
		t.Helper()
		snap := map[string]any{
			"version": version,
			"doc":     json.RawMessage(`{"type":"doc","content":[]}`),
			"text":    "a",
			"links":   []any{},
		}
		if w := e.doJSON(
			t,
			route.Path(route.BlockSnapshot, b.ID),
			gm,
			snap,
		); w.Code != http.StatusNoContent {
			t.Fatalf("snapshot: %d %s", w.Code, w.Body)
		}
	}
	// A device behind a snapshot but within [keepSteps] still catches up,
	// and its unsent edit lands after a rebase.
	snapshot(1)
	if w := e.do(t, http.MethodGet, path+"?since=0", gm, nil, false); w.Code != http.StatusOK {
		t.Errorf("steps behind a snapshot: %d", w.Code)
	}
	if w := e.doJSON(
		t,
		path,
		gm,
		map[string]any{"version": 0, "clientID": "c3", "steps": []json.RawMessage{step}},
	); w.Code != http.StatusConflict {
		t.Fatalf("offline submit: %d", w.Code)
	}
	if w := e.doJSON(
		t,
		path,
		gm,
		map[string]any{"version": 1, "clientID": "c3", "steps": []json.RawMessage{step}},
	); w.Code != http.StatusOK {
		t.Fatalf("rebased submit: %d %s", w.Code, w.Body)
	}

	// Push the block well past [keepSteps]; a snapshot then trims the oldest.
	version := 2
	for _, n := range []int{500, 500, 100} {
		w := e.doJSON(
			t,
			path,
			gm,
			map[string]any{
				"version":  version,
				"clientID": "c1",
				"steps":    slices.Repeat([]json.RawMessage{step}, n),
			},
		)
		if w.Code != http.StatusOK {
			t.Fatalf("bulk submit: %d %s", w.Code, w.Body)
		}
		version += n
	}
	snapshot(version)
	kept := version - keepSteps
	for since, want := range map[int]int{kept - 1: http.StatusGone, kept: http.StatusOK, version: http.StatusOK} {
		if w := e.do(
			t,
			http.MethodGet,
			fmt.Sprintf("%s?since=%d", path, since),
			gm,
			nil,
			false,
		); w.Code != want {
			t.Errorf("since=%d: %d, want %d", since, w.Code, want)
		}
	}
	if w := e.doJSON(
		t,
		path,
		gm,
		map[string]any{"version": kept - 1, "clientID": "c3", "steps": []json.RawMessage{step}},
	); w.Code != http.StatusGone {
		t.Errorf("submit behind the kept window: %d", w.Code)
	}
}

// TestPlayerBlocksInGameSession: players add 'players' blocks to the GM's
// game session notes and manage only the blocks they wrote.
func TestPlayerBlocksInGameSession(t *testing.T) {
	t.Parallel()
	e := newTestEnv(t)
	ctx := t.Context()
	alice := e.token(t, enum.RolePlayer)
	other, err := e.q().
		CreateCharacterWithSheet(ctx, sqlc.CreateCharacterWithSheetParams{CampaignID: e.campaignID, Name: "Bob", System: "dnd5e", SheetJson: "{}"})
	if err != nil {
		t.Fatal(err)
	}
	bob, _, err := e.mgr.IssuePlayer(ctx, other.ID)
	if err != nil {
		t.Fatal(err)
	}
	log, _ := e.q().
		CreateNote(ctx, sqlc.CreateNoteParams{CampaignID: e.campaignID, Kind: "game_session", Title: "Session 1"})
	plain, _ := e.q().
		CreateNote(ctx, sqlc.CreateNoteParams{CampaignID: e.campaignID, Kind: "generic", Title: "Lore"})
	gmBlock, _ := e.q().
		CreateBlock(ctx, sqlc.CreateBlockParams{NoteID: log.ID, Visibility: "players"})

	add := func(cookie string, noteID int64, vis string) int {
		return e.do(
			t,
			http.MethodPost,
			route.Path(route.NoteBlocks, noteID),
			cookie,
			url.Values{"visibility": {vis}},
			true,
		).Code
	}
	if got := add(alice, log.ID, "players"); got != http.StatusOK {
		t.Fatalf("player add to game session: %d", got)
	}
	for _, tt := range []struct {
		name   string
		noteID int64
		vis    string
	}{{"secret", log.ID, "listed"}, {"gm only", log.ID, "gm"}, {"generic gm note", plain.ID, "players"}} {
		if got := add(alice, tt.noteID, tt.vis); got != http.StatusUnprocessableEntity {
			t.Errorf("%s: %d, want 422", tt.name, got)
		}
	}

	blocks, _ := e.q().
		ListReadableBlocks(ctx, sqlc.ListReadableBlocksParams{NoteID: log.ID, IsGm: true})
	own := blocks[len(blocks)-1]
	if own.AuthorCharacterID.Int64 != e.characterID {
		t.Fatalf("author = %v", own.AuthorCharacterID)
	}
	// The author edits without players_can_edit; other players cannot.
	step := json.RawMessage(
		`{"stepType":"replace","from":1,"to":1,"slice":{"content":[{"type":"text","text":"a"}]}}`,
	)
	steps := func(cookie string) int {
		return e.doJSON(
			t,
			route.Path(route.BlockSteps, own.ID),
			cookie,
			map[string]any{
				"version":  own.Version,
				"clientID": "c",
				"steps":    []json.RawMessage{step},
			},
		).Code
	}
	if own.PlayersCanEdit || steps(alice) != http.StatusOK || steps(bob) != http.StatusNotFound {
		t.Error("only the author may edit a block without players_can_edit")
	}
	post := func(cookie, path string, form url.Values) int {
		return e.do(t, http.MethodPost, path, cookie, form, true).Code
	}
	access := url.Values{"visibility": {"players"}, "players_can_edit": {"true"}}
	const refused = http.StatusUnprocessableEntity // a.fail answers htmx with a flash
	for _, tt := range []struct {
		name, cookie, path string
		form               url.Values
		want               int
	}{
		{"bob re-scopes alice's block", bob, route.Path(route.BlockAccess, own.ID), access, refused},
		{"bob deletes alice's block", bob, route.Path(route.BlockDelete, own.ID), nil, refused},
		{"alice deletes the gm's block", alice, route.Path(route.BlockDelete, gmBlock.ID), nil, refused},
		{"alice moves her block", alice, route.Path(route.BlockMove, own.ID), url.Values{"dir": {"up"}}, refused},
		{"alice re-scopes her block", alice, route.Path(route.BlockAccess, own.ID), access, http.StatusOK},
		{"alice deletes her block", alice, route.Path(route.BlockDelete, own.ID), nil, http.StatusOK},
	} {
		if got := post(tt.cookie, tt.path, tt.form); got != tt.want {
			t.Errorf("%s: %d, want %d", tt.name, got, tt.want)
		}
	}
}

// TestJoinRequestCapPerAddr refuses a fourth waiting request from one address.
func TestJoinRequestCapPerAddr(t *testing.T) {
	t.Parallel()
	e := newTestEnv(t)
	if err := e.q().
		SetCampaignOpenJoin(t.Context(), sqlc.SetCampaignOpenJoinParams{ID: e.campaignID, OpenJoin: false}); err != nil {
		t.Fatal(err)
	}
	path := route.Path(route.JoinCreate, e.campaignID)
	for i := range hub.MaxPendingPerAddr + 1 {
		w := e.post(
			t,
			path,
			lanAddr,
			url.Values{"name": {"Ann"}, "player": {fmt.Sprintf("P%d", i)}},
			"",
		)
		want := http.StatusOK
		if i == hub.MaxPendingPerAddr {
			want = http.StatusTooManyRequests
		}
		if w.Code != want {
			t.Fatalf("request %d: status %d, want %d", i, w.Code, want)
		}
	}
}

// TestCompleteRequestGone answers an approval whose character or campaign
// was deleted meanwhile with a 404, not a 500.
func TestCompleteRequestGone(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		name   string
		req    hub.Pending
		delete func(t *testing.T, e testEnv)
	}{
		{"claimed character deleted", hub.Pending{Kind: hub.PendingClaim, Name: "Alice"}, func(t *testing.T, e testEnv) {
			if err := e.q().SoftDeleteCharacter(t.Context(), e.characterID); err != nil {
				t.Fatal(err)
			}
		}},
		{"campaign deleted", hub.Pending{Kind: hub.PendingCreate, Name: "Newbie"}, func(t *testing.T, e testEnv) {
			if err := e.q().DeleteCampaign(t.Context(), e.campaignID); err != nil {
				t.Fatal(err)
			}
		}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			e := newTestEnv(t)
			tt.req.CampaignID, tt.req.CharacterID = e.campaignID, e.characterID
			p, ok := e.app.Hub.AddPending(tt.req)
			if !ok || !e.app.Hub.Decide(e.campaignID, p.ID, true) {
				t.Fatal("could not approve the request")
			}
			tt.delete(t, e)
			w := e.post(t, route.RequestsComplete, lanAddr, url.Values{"secret": {p.Secret}}, "")
			if w.Code != http.StatusNotFound || !strings.Contains(w.Body.String(), "ask again") {
				t.Fatalf("status %d, body %q", w.Code, w.Body.String())
			}
		})
	}
}

// TestJoinRequestCap refuses new requests once the host-wide cap is reached.
func TestJoinRequestCap(t *testing.T) {
	t.Parallel()
	e := newTestEnv(t)
	if err := e.q().
		SetCampaignOpenJoin(t.Context(), sqlc.SetCampaignOpenJoinParams{ID: e.campaignID, OpenJoin: false}); err != nil {
		t.Fatal(err)
	}
	path := route.Path(route.JoinCreate, e.campaignID)
	// One address per request: a single address is capped lower ([hub.MaxPendingPerAddr]).
	addr := func(i int) string { return fmt.Sprintf("192.168.1.%d:51000", 100+i) }
	for i := range hub.MaxPending {
		if w := e.post(
			t,
			path,
			addr(i),
			url.Values{"name": {"Ann"}, "player": {fmt.Sprintf("P%d", i)}},
			"",
		); w.Code != http.StatusOK {
			t.Fatalf("request %d: status %d", i, w.Code)
		}
	}
	w := e.post(t, path, addr(hub.MaxPending), url.Values{"name": {"Ann"}, "player": {"Late"}}, "")
	if w.Code != http.StatusTooManyRequests ||
		!strings.Contains(w.Body.String(), "Too many people are waiting to join") {
		t.Fatalf("status %d, body missing message", w.Code)
	}
	if n := len(e.app.Hub.PendingList(e.campaignID)); n != hub.MaxPending {
		t.Errorf("%d requests, want %d", n, hub.MaxPending)
	}
}
