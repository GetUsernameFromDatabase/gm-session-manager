package web

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"gm-session-manager/internal/db/sqlc"
	"gm-session-manager/internal/dnd5e"
	"gm-session-manager/internal/enum"
	"gm-session-manager/internal/route"
)

// TestCreateInMissingCampaign: a stale tab of a deleted campaign gets a 404,
// not a foreign key 500 (which would also write an automatic bug report).
func TestCreateInMissingCampaign(t *testing.T) {
	t.Parallel()
	e := newTestEnv(t)
	gm := e.token(t, enum.RoleAdmin)
	for _, r := range []string{route.CampaignEncounters, route.CampaignEntities, route.CampaignImages} {
		w := e.do(
			t,
			http.MethodPost,
			route.Path(r, 9999),
			gm,
			url.Values{"name": {"Goblin"}},
			false,
		)
		if w.Code != http.StatusNotFound {
			t.Errorf("%s: status %d, want 404", r, w.Code)
		}
	}
	// A CSV import uploaded before the campaign was deleted.
	token, err := e.app.imports.put(
		csvImport{
			CampaignID: 9999,
			Header:     []string{"name", "link"},
			Rows:       [][]string{{"Mira", "https://x.test/mira.png"}},
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	if w := e.do(
		t,
		http.MethodPost,
		route.Path(route.CampaignImagesImportReview, 9999, token),
		gm,
		url.Values{},
		false,
	); w.Code != http.StatusNotFound {
		t.Errorf("import commit: status %d, want 404", w.Code)
	}
}

// TestDeleteRestoreImport: a player deletes their character, which hides it
// and logs them out; the GM restores it, downloads it and imports the file
// as a new character.
func TestDeleteRestoreImport(t *testing.T) {
	t.Parallel()
	e := newTestEnv(t)
	ctx := t.Context()
	gm := e.token(t, enum.RoleAdmin)
	player := e.token(t, enum.RolePlayer)
	other, err := e.q().
		CreateCharacterWithSheet(ctx, sqlc.CreateCharacterWithSheetParams{CampaignID: e.campaignID, Name: "Bram", System: "dnd5e", SheetJson: "{}"})
	if err != nil {
		t.Fatal(err)
	}
	sheet := route.Path(route.Character, e.characterID)
	overview := route.Path(route.Campaign, e.campaignID)

	// Another player's character cannot be deleted.
	if w := e.do(
		t,
		http.MethodPost,
		route.Path(route.CharacterRemove, other.ID),
		player,
		nil,
		true,
	); w.Code == http.StatusOK &&
		w.Header().Get("HX-Redirect") != "" {
		t.Fatal("deleted another player's character")
	}
	if _, err := e.q().GetCharacter(ctx, other.ID); err != nil {
		t.Fatalf("other character gone: %v", err)
	}

	w := e.do(
		t,
		http.MethodPost,
		route.Path(route.CharacterRemove, e.characterID),
		player,
		nil,
		true,
	)
	if w.Header().Get("HX-Redirect") != route.Home {
		t.Fatalf("remove: %d %v %s", w.Code, w.Header(), w.Body)
	}
	if _, err := e.q().GetCharacter(ctx, e.characterID); err == nil {
		t.Error("deleted character still visible")
	}
	if w := e.do(
		t,
		http.MethodGet,
		sheet,
		player,
		nil,
		false,
	); w.Code == http.StatusOK &&
		strings.Contains(w.Body.String(), "Alice") {
		t.Error("the deleted character's device still sees it")
	}
	body := e.do(t, http.MethodGet, overview, gm, nil, false).Body.String()
	if !strings.Contains(body, "Deleted characters") ||
		!strings.Contains(body, route.Path(route.CharacterRestore, e.characterID)) {
		t.Errorf("overview lacks the deleted character: %s", body)
	}

	if w := e.do(
		t,
		http.MethodPost,
		route.Path(route.CharacterRestore, e.characterID),
		player,
		nil,
		true,
	); w.Code == http.StatusOK {
		t.Error("a visitor restored a character")
	}
	if w := e.do(
		t,
		http.MethodPost,
		route.Path(route.CharacterRestore, e.characterID),
		gm,
		nil,
		true,
	); w.Code != http.StatusOK {
		t.Fatalf("restore: %d %s", w.Code, w.Body)
	}
	if _, err := e.q().GetCharacter(ctx, e.characterID); err != nil {
		t.Errorf("restored character hidden: %v", err)
	}

	// A stored sheet is always current ([UpgradeSheets] runs at start), so its file imports.
	current, err := newSheetJSON()
	if err != nil {
		t.Fatal(err)
	}
	if err := e.q().UpdateCharacterSheet(
		ctx,
		sqlc.UpdateCharacterSheetParams{ID: e.characterID, SheetJson: current},
	); err != nil {
		t.Fatal(err)
	}
	file := e.do(
		t,
		http.MethodGet,
		route.Path(route.CharacterDownload, e.characterID),
		gm,
		nil,
		false,
	)
	if file.Code != http.StatusOK || !strings.Contains(file.Body.String(), `"name": "Alice"`) {
		t.Fatalf("download: %d %s", file.Code, file.Body)
	}
	importPath := route.Path(route.CampaignNewCharacter, e.campaignID)
	if w := e.doFile(
		t,
		importPath,
		gm,
		nil,
		"file",
		"alice.json",
		file.Body.String(),
	); w.Code != http.StatusSeeOther {
		t.Fatalf("import: %d %s", w.Code, w.Body)
	}
	if w := e.doFile(
		t,
		importPath,
		gm,
		nil,
		"file",
		"bad.json",
		fmt.Sprintf(
			`{"name":"X","system":"dnd5e","sheet":{"effects_version":%d,"abilities":{"str":99}}}`,
			dnd5e.EffectsVersion,
		),
	); w.Code != http.StatusUnprocessableEntity {
		t.Errorf("invalid sheet imported: %d", w.Code)
	}
	if w := e.doFile(
		t,
		importPath,
		gm,
		nil,
		"file",
		"big.json",
		strings.Repeat(" ", maxCharacterFileBytes+1),
	); w.Code != http.StatusUnprocessableEntity ||
		!strings.Contains(w.Body.String(), "too large") {
		t.Errorf("oversize file: %d %s", w.Code, w.Body)
	}
	chars, _ := e.q().ListCharactersByCampaign(ctx, e.campaignID)
	if len(chars) != 3 {
		t.Errorf("after import: %d characters", len(chars))
	}
}

// TestImportCatchesUpOldSheet: a file exported before the latest
// [dnd5e.EffectsVersion] is upgraded at import, not at the next start; one
// older than [dnd5e.OldestEffectsVersion] is refused.
func TestImportCatchesUpOldSheet(t *testing.T) {
	t.Parallel()
	e := newTestEnv(t)
	gm := e.token(t, enum.RoleAdmin)
	importFile := func(version int) *httptest.ResponseRecorder {
		return e.doFile(
			t,
			route.Path(route.CampaignNewCharacter, e.campaignID),
			gm,
			nil,
			"file",
			"knight.json",
			fmt.Sprintf(
				`{"name":"Knight","system":"dnd5e","sheet":{"effects_version":%d}}`,
				version,
			),
		)
	}
	if w := importFile(dnd5e.OldestEffectsVersion - 1); w.Code != http.StatusUnprocessableEntity ||
		!strings.Contains(w.Body.String(), "before 0.1.0") {
		t.Errorf("too old a file: %d %s", w.Code, w.Body)
	}
	if w := importFile(dnd5e.OldestEffectsVersion); w.Code != http.StatusSeeOther {
		t.Fatalf("import: %d %s", w.Code, w.Body)
	}
	chars, err := e.q().ListCharactersByCampaign(t.Context(), e.campaignID)
	if err != nil {
		t.Fatal(err)
	}
	for _, ch := range chars {
		if ch.Name != "Knight" {
			continue
		}
		got, err := e.q().GetCharacter(t.Context(), ch.ID)
		if err != nil {
			t.Fatal(err)
		}
		if s, err := dnd5e.ParseSheet(got.SheetJson); err != nil ||
			s.EffectsVersion != dnd5e.EffectsVersion {
			t.Errorf("imported sheet not caught up: %s", got.SheetJson)
		}
		return
	}
	t.Fatal("imported character missing")
}

// TestRenameDeleteCampaign: only the GM renames or deletes a campaign, and
// deleting it removes its characters and so their devices.
func TestRenameDeleteCampaign(t *testing.T) {
	t.Parallel()
	e := newTestEnv(t)
	ctx := t.Context()
	gm := e.token(t, enum.RoleAdmin)
	player := e.token(t, enum.RolePlayer)
	overview := route.Path(route.Campaign, e.campaignID)
	name := url.Values{"name": {"  Curse of Strahd  "}}

	if w := e.do(
		t,
		http.MethodPost,
		route.Path(route.CampaignRename, e.campaignID),
		player,
		name,
		true,
	); w.Code < http.StatusBadRequest {
		t.Errorf("player rename: %d", w.Code)
	}
	if w := e.do(
		t,
		http.MethodPost,
		route.Path(route.CampaignDelete, e.campaignID),
		player,
		nil,
		true,
	); w.Code < http.StatusBadRequest {
		t.Errorf("player delete: %d", w.Code)
	}

	if w := e.do(
		t,
		http.MethodPost,
		route.Path(route.CampaignRename, e.campaignID),
		gm,
		name,
		true,
	); w.Header().
		Get("HX-Redirect") !=
		overview {
		t.Fatalf("rename: %d %v %s", w.Code, w.Header(), w.Body)
	}
	if camp, err := e.q().
		GetCampaign(ctx, e.campaignID); err != nil ||
		camp.Name != "Curse of Strahd" {
		t.Errorf("renamed campaign: %q %v", camp.Name, err)
	}

	if w := e.do(
		t,
		http.MethodPost,
		route.Path(route.CampaignDelete, e.campaignID),
		gm,
		nil,
		true,
	); w.Header().
		Get("HX-Redirect") !=
		route.Home {
		t.Fatalf("delete: %d %v %s", w.Code, w.Header(), w.Body)
	}
	if w := e.do(t, http.MethodGet, overview, gm, nil, false); w.Code != http.StatusNotFound {
		t.Errorf("deleted campaign: %d", w.Code)
	}
	if _, err := e.q().GetCharacterAny(ctx, e.characterID); err == nil {
		t.Error("character outlived its campaign")
	}
}
