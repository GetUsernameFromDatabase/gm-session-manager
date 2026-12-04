package views

// The one door from system-neutral views (the combat tracker, live keys)
// into D&D 5e rules, so those files never import dnd5e (depguard in
// .golangci.yml checks it).

import (
	"cmp"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"gm-session-manager/internal/db/sqlc"
	"gm-session-manager/internal/dnd5e"
	selectcomp "gm-session-manager/internal/web/components/select"
)

// Defenses are how a combatant takes damage.
type Defenses = dnd5e.Defenses

// customCondition is the condition slug whose note is its name.
const customCondition = dnd5e.TrackCustom

// SpeedLabel is how the sheet names the speed stat.
const SpeedLabel = "Speed"

// ModBits say what an effect row's modifiers change, one text per
// modifier ("Strength score +2"), none for a plain condition.
func ModBits(c sqlc.Condition) []string {
	var out []string
	for _, m := range condMods(c) {
		out = append(out, cmp.Or(ModTargetLabel(m.Target), m.Target)+" "+dnd5e.Signed(m.Value))
	}
	return out
}

// condMods are the modifiers an effect row carries.
func condMods(c sqlc.Condition) []dnd5e.CustomMod {
	var mods []dnd5e.CustomMod
	if c.ModsJson == "" || c.ModsJson == "[]" || json.Unmarshal([]byte(c.ModsJson), &mods) != nil {
		return nil
	}
	return mods
}

// ModTargetLabel names a modifier target for people.
func ModTargetLabel(t string) string {
	if name, ok := dnd5e.AbilityNames[t]; ok {
		return name + " score"
	}
	kind, rest, _ := strings.Cut(t, ".")
	switch kind {
	case "save":
		return dnd5e.AbilityNames[rest] + " save"
	case "skill":
		for _, sk := range dnd5e.Skills {
			if sk.Key == rest {
				return sk.Name
			}
		}
	case dnd5e.ModAttack:
		if rest != "" {
			return rest + " to hit"
		}
		return "All attacks to hit"
	case dnd5e.ModDamage:
		if rest != "" {
			return rest + " damage"
		}
		return "All weapon damage"
	}
	return map[string]string{dnd5e.ModAC: "Armor class", dnd5e.ModSpeed: SpeedLabel, dnd5e.ModInit: "Initiative", dnd5e.ModPassive: "Passive perception"}[t]
}

// conditionSummary is a one-line reminder of a condition's effect; custom
// effects have none.
func conditionSummary(slug string) (string, bool) {
	tip, ok := dnd5e.ConditionSummaries[slug]
	return tip, ok
}

// ConditionItems offer every condition, concentration and a custom effect.
func ConditionItems() []selectcomp.ItemData {
	var items []selectcomp.ItemData
	for _, slug := range dnd5e.Conditions {
		items = append(items, selectcomp.ItemData{Value: slug, Label: slug})
	}
	return append(items,
		selectcomp.ItemData{Value: dnd5e.TrackConcentration, Label: "concentration"},
		selectcomp.ItemData{Value: customCondition, Label: "custom…"},
	)
}

// damageTypeItems offers untyped damage first, then each type a defense
// names, then each conditional defense's types as "<type>@<index>"
// (damageChoice reads them back).
func damageTypeItems(d Defenses) []selectcomp.ItemData {
	d.ResistAll = false // Petrified has its own note
	effect := map[int]string{
		0: "immune, none",
		2: "resisted, half",
		4: "resisted and vulnerable",
		8: "vulnerable, double",
	}
	items := []selectcomp.ItemData{
		{Value: " ", Label: "Other"},
	} //nolint:goconst // unrelated to the other "Other" labels
	for _, t := range dnd5e.DamageTypes {
		if slices.ContainsFunc(
			d.List,
			func(def dnd5e.Defense) bool { return def.When == "" && slices.Contains(def.Types, t) },
		) {
			items = append(
				items,
				selectcomp.ItemData{
					Value: t,
					Label: fmt.Sprintf(
						"%s (%s)",
						Capitalized([]string{t})[0],
						effect[d.Taken(4, t, -1)],
					),
				},
			)
		}
	}
	for i, def := range d.List {
		if def.When == "" {
			continue
		}
		for _, t := range def.Types {
			items = append(
				items,
				selectcomp.ItemData{
					Value: fmt.Sprintf("%s@%d", t, i),
					Label: fmt.Sprintf(
						"%s %s (%s)",
						Capitalized([]string{t})[0],
						def.When,
						effect[d.Taken(4, t, i)],
					),
				},
			)
		}
	}
	return items
}
