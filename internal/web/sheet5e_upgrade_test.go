package web

import (
	"testing"

	"gm-session-manager/internal/compendium"
	"gm-session-manager/internal/db/sqlc"
	"gm-session-manager/internal/dnd5e"
)

// TestUpgradeSheets: a feature saved before the parser read its uses gets
// them once; uses already set stay, and a second run changes nothing.
func TestUpgradeSheets(t *testing.T) {
	t.Parallel()
	e := newTestEnv(t)
	ctx := t.Context()
	if _, err := compendium.Import(ctx, e.app.Store, "../compendium/testdata"); err != nil {
		t.Fatal(err)
	}
	s := dnd5e.NewSheet()
	s.EffectsVersion = dnd5e.OldestEffectsVersion
	s.Classes = []dnd5e.ClassLevel{
		{Slug: "wizard", Name: "Wizard", Level: 2, HitDie: 6, Caster: dnd5e.CasterFull},
	}
	const desc = "You can use it a number of times equal to your proficiency bonus."
	s.Features = []dnd5e.Feature{
		{Name: "Old", Source: "Wizard", Description: desc},
		{Name: "Set", Source: "Wizard", Description: desc, Uses: dnd5e.Uses{Fixed: 1, Used: 1}},
	}
	raw, err := s.JSON()
	if err != nil {
		t.Fatal(err)
	}
	if err := e.q().
		UpdateCharacterSheet(ctx, sqlc.UpdateCharacterSheetParams{ID: e.characterID, SheetJson: raw}); err != nil {
		t.Fatal(err)
	}

	for run, want := range []int{1, 0} {
		if n, err := UpgradeSheets(ctx, e.app.Store); err != nil || n != want {
			t.Fatalf("run %d: changed %d, err %v", run, n, err)
		}
	}
	row, err := e.q().GetCharacter(ctx, e.characterID)
	if err != nil {
		t.Fatal(err)
	}
	got, err := dnd5e.ParseSheet(row.SheetJson)
	if err != nil {
		t.Fatal(err)
	}
	if !got.Features[0].Uses.Prof || got.Features[1].Uses.Prof || got.Features[1].Uses.Fixed != 1 ||
		got.Features[1].Uses.Used != 1 ||
		got.EffectsVersion != dnd5e.EffectsVersion {
		t.Errorf("features %+v, version %d", got.Features, got.EffectsVersion)
	}
}

// TestUpgradeWeaponBase: an old sheet's weapon named after a compendium magic
// item gets that item's base weapon (so it counts as mastered), not its
// bonuses; a weapon that has a base or no such item stays; a second run changes nothing.
func TestUpgradeWeaponBase(t *testing.T) {
	t.Parallel()
	e := newTestEnv(t)
	e.source(t, "test", "2024")
	if err := e.upsertEntry(t.Context(), sqlc.UpsertCompendiumEntryParams{
		Kind:        "item",
		Slug:        "berserker-battleaxe",
		Name:        "Berserker Battleaxe",
		SourceKey:   "test",
		ContentHash: "x",
		DataJson:    `{"category":"weapon","damage":"1d8 slashing","mastery":"Topple","base":"Battleaxe","magic_attack":1,"magic_damage":1,"desc":""}`,
	}); err != nil {
		t.Fatal(err)
	}
	s := dnd5e.NewSheet()
	s.EffectsVersion = 5
	s.Masteries = []string{"Battleaxe"}
	s.Weapons = []dnd5e.Weapon{
		{Name: "Berserker Battleaxe", Ability: dnd5e.Str, Dice: "1d8", Mastery: "Topple"},
		{Name: "Berserker Battleaxe", Base: "Greataxe", Ability: dnd5e.Str, Dice: "1d8"},
		{Name: "Homemade Club", Ability: dnd5e.Str, Dice: "1d4"},
	}
	e.setSheet(t, s)
	for run, want := range []int{1, 0} {
		if n, err := UpgradeSheets(t.Context(), e.app.Store); err != nil || n != want {
			t.Fatalf("run %d: changed %d, err %v", run, n, err)
		}
	}
	got := e.sheet(t)
	if got.EffectsVersion != dnd5e.EffectsVersion {
		t.Errorf("version %d", got.EffectsVersion)
	}
	for i, want := range []string{"Battleaxe", "Greataxe", ""} {
		if got.Weapons[i].Base != want {
			t.Errorf("weapon %d base %q, want %q", i, got.Weapons[i].Base, want)
		}
	}
	if w := got.Weapons[0]; w.MagicAttack != 0 || w.MagicDamage != 0 || !got.Masters(w.Kind()) {
		t.Errorf("bonuses copied or kind not mastered: %+v", w)
	}
	if got.Masters(got.Weapons[1].Kind()) {
		t.Error("a weapon with its own base took another's mastery")
	}
}
