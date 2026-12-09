package dnd5e

import (
	"slices"
	"strings"
	"testing"
)

func multiclassWizardCleric() Character {
	c := fighter()
	c.Sheet.Classes = []ClassLevel{
		{Slug: "wizard", Name: "Wizard", Level: 3, HitDie: 6, Caster: CasterFull},
		{Slug: "cleric", Name: "Cleric", Level: 1, HitDie: 8, Caster: CasterFull},
	}
	return c
}

// TestSpellClass: a single-class sheet stays untagged; on a multiclass sheet the
// one lister tags, several or none are refused, a named class (which need not
// list the spell) wins, and an unknown class is refused.
func TestSpellClass(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		name    string
		classes []string
		named   string
		listed  []string
		want    string
		wantErr string // part of the refusal, "" for none
	}{
		{"single class untagged", []string{"wizard"}, "", []string{"wizard"}, "", ""},
		{"single class named is still untagged", []string{"wizard"}, "wizard", nil, "", ""},
		{"single class names another", []string{"wizard"}, "cleric", nil, "", `unknown class "cleric"`},
		{"one lister tags", []string{"wizard", "cleric"}, "", []string{"cleric", "druid"}, "cleric", ""},
		{"several listers refused", []string{"wizard", "cleric"}, "", []string{"wizard", "cleric"}, "", "name the class: spell add shield <class> (wizard, cleric)"},
		{"no lister refused", []string{"wizard", "cleric"}, "", []string{"druid"}, "", "name the class"},
		{"named class need not list it", []string{"wizard", "cleric"}, "cleric", []string{"wizard"}, "cleric", ""},
		{"unknown class refused", []string{"wizard", "cleric"}, "druid", nil, "", `unknown class "druid" (wizard, cleric)`},
	} {
		var s Sheet
		for _, slug := range tt.classes {
			s.Classes = append(s.Classes, ClassLevel{Slug: slug})
		}
		got, err := s.SpellClass("shield", tt.named, tt.listed)
		if got != tt.want || (err == nil) != (tt.wantErr == "") ||
			(err != nil && !strings.Contains(err.Error(), tt.wantErr)) {
			t.Errorf("%s: %q, %v; want %q, %q", tt.name, got, err, tt.want, tt.wantErr)
		}
	}
}

// TestSpellAddClass: spell add tags by the resolved class and leaves a spell
// already on the sheet alone.
func TestSpellAddClass(t *testing.T) {
	t.Parallel()
	spell := Spell{Slug: "shield", Name: "Shield", Level: 1}
	for _, tt := range []struct {
		name, line string
		classes    []string
		want       string
		wantErr    bool
	}{
		{"lister tags", "spell add shield", []string{"wizard"}, "wizard", false},
		{"named", "spell add shield cleric", []string{"wizard"}, "cleric", false},
		{"several refused", "spell add shield", []string{"wizard", "cleric"}, "", true},
	} {
		c := multiclassWizardCleric()
		cmd, err := Parse(tt.line)
		if err != nil {
			t.Fatalf("%s: %v", tt.name, err)
		}
		_, err = cmd.Apply(&c, Env{Spell: spell, SpellClasses: tt.classes})
		if (err != nil) != tt.wantErr {
			t.Errorf("%s: err %v", tt.name, err)
			continue
		}
		if err == nil && c.Sheet.Spells[0].Class != tt.want {
			t.Errorf("%s: class %q, want %q", tt.name, c.Sheet.Spells[0].Class, tt.want)
		}
	}
	// A single-class sheet stays untagged even when the class is named.
	c := fighter()
	c.Sheet.Classes[0].Slug = "wizard"
	cmd, _ := Parse("spell add shield wizard")
	if _, err := cmd.Apply(&c, Env{Spell: spell}); err != nil || c.Sheet.Spells[0].Class != "" {
		t.Errorf("single class: %+v, %v", c.Sheet.Spells, err)
	}
}

func TestSpellClassCommand(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		name, line string
		want       string
		wantErr    bool
	}{
		{"tags", "spell class shield cleric", "cleric", false},
		{"retags", "spell class fireball cleric", "cleric", false},
		{"unknown class", "spell class shield druid", "", true},
		{"not on the sheet", "spell class nope cleric", "", true},
		{"feat spell refused", "spell class light cleric", "", true},
		{"lineage spell refused", "spell class thaumaturgy cleric", "", true},
	} {
		c := multiclassWizardCleric()
		c.Sheet.Spells = []Spell{
			{Slug: "shield", Name: "Shield", Level: 1},
			{Slug: "fireball", Name: "Fireball", Level: 3, Class: "wizard"},
			{Slug: "light", Name: "Light", Feat: "Magic Initiate (Cleric)"},
			{Slug: "thaumaturgy", Name: "Thaumaturgy", Ability: Cha},
		}
		cmd, err := Parse(tt.line)
		if err != nil {
			t.Fatalf("%s: %v", tt.name, err)
		}
		if cmd.SpellSlug != "" {
			t.Errorf("%s: spell class needs no compendium lookup", tt.name)
		}
		_, err = cmd.Apply(&c, Env{})
		if (err != nil) != tt.wantErr {
			t.Errorf("%s: err %v", tt.name, err)
			continue
		}
		if !tt.wantErr {
			i := slices.IndexFunc(
				c.Sheet.Spells,
				func(s Spell) bool { return strings.Contains(tt.line, " "+s.Slug+" ") },
			)
			if got := c.Sheet.Spells[i].Class; got != tt.want {
				t.Errorf("%s: class %q, want %q", tt.name, got, tt.want)
			}
		}
	}
	for _, line := range []string{"spell class shield", "spell remove shield cleric", "spell prepare a b"} {
		if _, err := Parse(line); err == nil {
			t.Errorf("%q parsed, want a usage error", line)
		}
	}
}

// TestSpellClassCountsTowardCap: tagging a spell makes the prepared cap count it for that class.
func TestSpellClassCountsTowardCap(t *testing.T) {
	t.Parallel()
	c := multiclassWizardCleric()
	c.Sheet.Spells = []Spell{
		{Slug: "a", Name: "A", Level: 1, Prepared: true},
		{Slug: "b", Name: "B", Level: 1},
	}
	caps := map[string]int{"wizard": 1}
	prepare, _ := Parse("spell prepare b")
	if _, err := prepare.Apply(&c, Env{PreparedCaps: caps}); err != nil {
		t.Fatalf("untagged spells are uncapped: %v", err)
	}
	c.Sheet.Spells[1].Prepared = false
	tag, _ := Parse("spell class a wizard")
	if _, err := tag.Apply(&c, Env{}); err != nil {
		t.Fatal(err)
	}
	tagB, _ := Parse("spell class b wizard")
	if _, err := tagB.Apply(&c, Env{}); err != nil {
		t.Fatal(err)
	}
	if _, err := prepare.Apply(&c, Env{PreparedCaps: caps}); err == nil {
		t.Error("a tagged spell does not count toward its class's cap")
	}
}

// TestMulticlassTagsSpells: taking a second class tags untagged class spells
// with the first class, never feat or lineage spells, and leaves the input's
// slice alone.
func TestMulticlassTagsSpells(t *testing.T) {
	t.Parallel()
	s := NewSheet()
	s.Classes = []ClassLevel{{Slug: "wizard", Name: "Wizard", Level: 3}}
	s.Spells = []Spell{
		{Slug: "a", Name: "A", Level: 1},
		{Slug: "b", Name: "B", Level: 1, Class: "wizard"},
		{Slug: "c", Name: "C", Feat: "Magic Initiate (Cleric)"},
		{Slug: "d", Name: "D", Ability: Cha},
	}
	cleric := ClassInfo{Slug: "cleric", Name: "Cleric", HitDie: 8, Caster: CasterFull}
	got := s.withClassLevel(cleric, "")
	for i, want := range []string{"wizard", "wizard", "", ""} {
		if got.Spells[i].Class != want {
			t.Errorf("spell %s: class %q, want %q", got.Spells[i].Slug, got.Spells[i].Class, want)
		}
	}
	if s.Spells[0].Class != "" {
		t.Error("withClassLevel changed the caller's spells")
	}
	if levelled := got.withClassLevel(cleric, ""); levelled.Classes[1].Level != 2 {
		t.Errorf("a level in a class already taken: %+v", levelled.Classes)
	}
	// Levelling the only class tags nothing.
	if same := s.withClassLevel(ClassInfo{Slug: "wizard"}, ""); same.Spells[0].Class != "" {
		t.Error("a single class got tagged")
	}
}
