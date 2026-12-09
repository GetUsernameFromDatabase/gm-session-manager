package sheet5e

import (
	"strings"
	"testing"

	"gm-session-manager/internal/dnd5e"
)

// TestSpellsCardClasses: on a multiclass sheet class spells show their class
// (a "class?" badge when untagged), a viewer with sheet rights gets the Class
// select, feat spells show neither, a single-class sheet shows none of it,
// and Remove is an icon button everywhere.
func TestSpellsCardClasses(t *testing.T) {
	t.Parallel()
	classes := []dnd5e.ClassLevel{
		{Slug: "wizard", Name: "Wizard", Level: 3, Caster: dnd5e.CasterFull},
		{Slug: "cleric", Name: "Cleric", Level: 1, Caster: dnd5e.CasterFull},
	}
	spells := []dnd5e.Spell{
		{Slug: "tagged-spell", Name: "Tagged Spell", Level: 1, Class: "cleric"},
		{Slug: "loose-spell", Name: "Loose Spell", Level: 1},
		{Slug: "feat-spell", Name: "Feat Spell", Level: 1, Feat: "Magic Initiate (Wizard)"},
	}
	render := func(classes []dnd5e.ClassLevel, canSheet bool) string {
		s := SheetView{
			ID:       1,
			CanSheet: canSheet,
			C:        dnd5e.Character{Sheet: dnd5e.Sheet{Classes: classes, Spells: spells}},
		}
		var b strings.Builder
		if err := CharacterSheet(s).Render(t.Context(), &b); err != nil {
			t.Fatal(err)
		}
		return b.String()
	}
	multi := render(classes, true)
	for _, want := range []string{
		"· Cleric",
		"Set the class this spell is cast with",
		"spell class tagged-spell wizard",
		"spell class loose-spell cleric",
		// The details' inherited hx-target is not found from the form: htmx would drop the post.
		`hx-target="this"`,
		`aria-label="Remove Loose Spell"`,
	} {
		if !strings.Contains(multi, want) {
			t.Errorf("multiclass sheet lacks %q", want)
		}
	}
	if n := strings.Count(multi, "Set the class this spell is cast with"); n != 1 {
		t.Errorf("%d class? badges, want 1 (feat spells get none)", n)
	}
	if strings.Contains(multi, "spell class feat-spell") {
		t.Error("a feat spell has a class select")
	}
	if watching := render(classes, false); strings.Contains(watching, "spell class loose-spell") ||
		!strings.Contains(watching, "Set the class this spell is cast with") {
		t.Error("a viewer without sheet rights gets the badge but no select")
	}
	if single := render(classes[:1], true); strings.Contains(single, "spell class loose-spell") ||
		strings.Contains(single, "Set the class this spell is cast with") ||
		!strings.Contains(single, `aria-label="Remove Loose Spell"`) {
		t.Error("single-class sheet shows class controls or lacks the icon remove")
	}
}
