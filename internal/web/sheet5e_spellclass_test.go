package web

import (
	"net/http"
	"strconv"
	"strings"
	"testing"

	"gm-session-manager/internal/db/sqlc"
	"gm-session-manager/internal/dnd5e"
	"gm-session-manager/internal/enum"
	"gm-session-manager/internal/route"
)

func wizardCleric() dnd5e.Sheet {
	s := dnd5e.NewSheet()
	s.Classes = []dnd5e.ClassLevel{
		{Slug: "wizard", Name: "Wizard", Level: 3, HitDie: 6, Caster: dnd5e.CasterFull},
		{Slug: "cleric", Name: "Cleric", Level: 1, HitDie: 8, Caster: dnd5e.CasterFull},
	}
	return s
}

func (e testEnv) spellEntry(t *testing.T, slug, name, classes string) {
	t.Helper()
	if err := e.upsertEntry(t.Context(), sqlc.UpsertCompendiumEntryParams{
		Kind: "spell", Slug: slug, Name: name, SourceKey: "test", ContentHash: "x",
		DataJson: `{"level":1,"classes":[` + classes + `],"desc":"x"}`,
	}); err != nil {
		t.Fatal(err)
	}
}

// TestSpellPickerClasses: on a multiclass sheet a spell one class lists adds
// under it at once, one several or no class lists gets a button per
// candidate class, and a single-class sheet's rows stay as they were.
func TestSpellPickerClasses(t *testing.T) {
	t.Parallel()
	e := newTestEnv(t)
	e.source(t, "test", "2024")
	e.spellEntry(t, "arcane-bolt", "Arcane Bolt", `"wizard"`)
	e.spellEntry(t, "shared-glow", "Shared Glow", `"wizard","cleric"`)
	e.spellEntry(t, "lone-ember", "Lone Ember", `"druid"`)
	e.allowEntrySources(t)
	player := e.token(t, enum.RolePlayer)
	search := func(q string, characterID int64) string {
		w := e.do(
			t,
			http.MethodGet,
			route.Compendium+route.CompendiumSearch+"?kind=spell&q="+q+"&character="+strconv.FormatInt(
				characterID,
				10,
			),
			player,
			nil,
			true,
		)
		return w.Body.String()
	}
	e.setSheet(t, wizardCleric())
	for _, tt := range []struct {
		name, q string
		has     []string
		hasNot  []string
	}{
		{"one lister adds tagged", "arcane", []string{"spell add arcane-bolt wizard"}, []string{"spell add arcane-bolt cleric"}},
		{"several listers: a button each", "shared", []string{"spell add shared-glow wizard", "spell add shared-glow cleric", "Wizard", "Cleric"}, nil},
		{"no lister: every class", "lone", []string{"spell add lone-ember wizard", "spell add lone-ember cleric"}, nil},
	} {
		body := search(tt.q, e.characterID)
		for _, want := range tt.has {
			if !strings.Contains(body, want) {
				t.Errorf("%s: no %q in %s", tt.name, want, body)
			}
		}
		for _, bad := range tt.hasNot {
			if strings.Contains(body, bad) {
				t.Errorf("%s: has %q", tt.name, bad)
			}
		}
	}
	// Another player's multiclass sheet: the rows show, its classes do not.
	raw, err := wizardCleric().JSON()
	if err != nil {
		t.Fatal(err)
	}
	other, err := e.q().CreateCharacterWithSheet(t.Context(), sqlc.CreateCharacterWithSheetParams{
		CampaignID: e.campaignID, Name: "Bram", System: "dnd5e", SheetJson: raw,
	})
	if err != nil {
		t.Fatal(err)
	}
	if body := search("shared", other.ID); !strings.Contains(body, "spell add shared-glow") ||
		strings.Contains(body, "spell add shared-glow wizard") ||
		strings.Contains(body, "spell add shared-glow cleric") {
		t.Errorf("another player's sheet offers its classes: %s", body)
	}
	single := dnd5e.NewSheet()
	single.Classes = wizardCleric().Classes[:1]
	e.setSheet(t, single)
	if body := search("arcane", e.characterID); !strings.Contains(body, "spell add arcane-bolt") ||
		strings.Contains(body, "spell add arcane-bolt wizard") {
		t.Errorf("single class row: %s", body)
	}
}

// TestHomebrewSpellClass: a new homebrew spell joins a multiclass sheet under
// its one listing class, else the class last levelled, else the first; a
// single-class sheet's stays untagged.
func TestHomebrewSpellClass(t *testing.T) {
	t.Parallel()
	multi := wizardCleric()
	multi.LastClass = "cleric"
	single := dnd5e.NewSheet()
	single.Classes = multi.Classes[:1]
	noLast := wizardCleric()
	for _, tt := range []struct {
		name    string
		sheet   dnd5e.Sheet
		classes string
		want    string
	}{
		{"one lister", multi, `"wizard"`, "wizard"},
		{"several listers: the last class", multi, `"wizard","cleric"`, "cleric"},
		{"none: the last class", multi, ``, "cleric"},
		{"no last class: the first", noLast, ``, "wizard"},
		{"single class untagged", single, `"wizard"`, ""},
	} {
		raw, err := tt.sheet.JSON()
		if err != nil {
			t.Fatal(err)
		}
		got, err := homebrewSpellClass(
			raw,
			sqlc.CompendiumEntry{Slug: "x", DataJson: `{"level":1,"classes":[` + tt.classes + `]}`},
		)
		if err != nil || got != tt.want {
			t.Errorf("%s: %q, %v; want %q", tt.name, got, err, tt.want)
		}
	}
}

// TestUpgradeSpellClasses: version 7 tags an untagged class spell on a
// multiclass sheet when exactly one sheet class lists it; two listers, a feat
// spell and a single-class sheet stay as they are.
func TestUpgradeSpellClasses(t *testing.T) {
	t.Parallel()
	e := newTestEnv(t)
	e.source(t, "test", "2024")
	e.spellEntry(t, "arcane-bolt", "Arcane Bolt", `"wizard"`)
	e.spellEntry(t, "shared-glow", "Shared Glow", `"wizard","cleric"`)
	spells := []dnd5e.Spell{
		{Slug: "arcane-bolt", Name: "Arcane Bolt", Level: 1},
		{Slug: "shared-glow", Name: "Shared Glow", Level: 1},
		{Slug: "arcane-bolt", Name: "Arcane Bolt", Level: 1, Feat: "Magic Initiate (Wizard)"},
		{Slug: "gone", Name: "Gone", Level: 1},
	}
	s := wizardCleric()
	s.EffectsVersion = 6
	s.Spells = spells
	e.setSheet(t, s)
	for run, want := range []int{1, 0} {
		if n, err := UpgradeSheets(t.Context(), e.app.Store); err != nil || n != want {
			t.Fatalf("run %d: changed %d, err %v", run, n, err)
		}
	}
	got := e.sheet(t)
	for i, want := range []string{"wizard", "", "", ""} {
		if got.Spells[i].Class != want {
			t.Errorf("spell %d class %q, want %q", i, got.Spells[i].Class, want)
		}
	}

	single := dnd5e.NewSheet()
	single.Classes = wizardCleric().Classes[:1]
	single.EffectsVersion = 6
	single.Spells = []dnd5e.Spell{spells[0]}
	e.setSheet(t, single)
	if _, err := UpgradeSheets(t.Context(), e.app.Store); err != nil {
		t.Fatal(err)
	}
	if c := e.sheet(t).Spells[0].Class; c != "" {
		t.Errorf("single class tagged %q", c)
	}
}

// TestUpgradeCountsSheets: one sheet fixed in two version blocks (a weapon
// base at version 6, a spell class at version 7) counts once, not twice.
func TestUpgradeCountsSheets(t *testing.T) {
	t.Parallel()
	e := newTestEnv(t)
	e.source(t, "test", "2024")
	e.spellEntry(t, "arcane-bolt", "Arcane Bolt", `"wizard"`)
	if err := e.upsertEntry(t.Context(), sqlc.UpsertCompendiumEntryParams{
		Kind: "item", Slug: "berserker-battleaxe", Name: "Berserker Battleaxe",
		SourceKey: "test", ContentHash: "x",
		DataJson: `{"category":"weapon","damage":"1d8 slashing","base":"Battleaxe","desc":""}`,
	}); err != nil {
		t.Fatal(err)
	}
	s := wizardCleric()
	s.EffectsVersion = 5
	s.Spells = []dnd5e.Spell{{Slug: "arcane-bolt", Name: "Arcane Bolt", Level: 1}}
	s.Weapons = []dnd5e.Weapon{{Name: "Berserker Battleaxe", Ability: dnd5e.Str, Dice: "1d8"}}
	e.setSheet(t, s)
	for run, want := range []int{1, 0} {
		if n, err := UpgradeSheets(t.Context(), e.app.Store); err != nil || n != want {
			t.Fatalf("run %d: changed %d, err %v", run, n, err)
		}
	}
}

// TestBackgroundIncreasesMark: an old-shaped sheet (background done without a
// snapshot, abilities not done) with a raised score is marked; the same at
// default scores, with a snapshot, or with abilities done is not.
func TestBackgroundIncreasesMark(t *testing.T) {
	t.Parallel()
	raised := func(s *dnd5e.Sheet) { s.Scores[dnd5e.Int] = 12 }
	for _, tt := range []struct {
		name  string
		setup []string
		snap  bool
		edit  func(*dnd5e.Sheet)
		want  bool
	}{
		{"old sheet, raised scores", []string{"class", "background"}, false, raised, true},
		{"finished sheet, default scores", []string{"class", "background"}, false, nil, false},
		{"snapshot held", []string{"class", "background"}, true, raised, false},
		{"abilities done", []string{"class", "background", "abilities"}, false, raised, false},
		{"background not done", []string{"class"}, false, raised, false},
	} {
		s := dnd5e.NewSheet()
		s.SetupDone = tt.setup
		if tt.snap {
			s.SetupSnapshots = map[string]dnd5e.SetupSnapshot{"background": {}}
		}
		if tt.edit != nil {
			tt.edit(&s)
		}
		if got := markBackgroundIncreases(&s); got != tt.want || s.BackgroundIncreases != tt.want {
			t.Errorf("%s: marked %v / %v, want %v", tt.name, got, s.BackgroundIncreases, tt.want)
		}
	}
}

// TestWizardReadsBackgroundMark: the abilities step tells a marked sheet its
// background's increases are added already, and offers an unmarked one the form.
func TestWizardReadsBackgroundMark(t *testing.T) {
	t.Parallel()
	e := newTestEnv(t)
	player := e.token(t, enum.RolePlayer)
	page := func(marked bool) string {
		s := dnd5e.NewSheet()
		s.SetupDone = []string{"class", "background"}
		s.BackgroundIncreases = marked
		e.setSheet(t, s)
		return e.do(
			t,
			http.MethodGet,
			route.Path(route.CharacterCreate, e.characterID)+"/abilities",
			player,
			nil,
			false,
		).Body.String()
	}
	const added = "already added to your scores"
	if body := page(true); !strings.Contains(body, added) {
		t.Errorf("marked sheet: %s", body)
	}
	if body := page(false); strings.Contains(body, added) {
		t.Errorf("unmarked sheet: %s", body)
	}
}
