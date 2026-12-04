package views

import (
	"cmp"
	"fmt"
	"strings"

	"gm-session-manager/internal/db/sqlc"
	"gm-session-manager/internal/enum"
	"gm-session-manager/internal/route"
)

// EffectBits say what an effect changes and what ends it, compactly.
func EffectBits(c sqlc.Condition, held map[int64]string) []string {
	var out []string
	if mods := ModBits(c); len(mods) > 0 {
		out = append(out, strings.Join(mods, ", "))
	}
	if c.ExpiresRound.Valid {
		out = append(out, fmt.Sprintf("until round %d", c.ExpiresRound.Int64))
	}
	switch c.EndsOn {
	case enum.EffectEndShortRest:
		out = append(out, "until short rest")
	case enum.EffectEndLongRest:
		out = append(out, "until long rest")
	}
	if c.HeldBy.Valid {
		out = append(out, "held by "+cmp.Or(held[c.HeldBy.Int64], "a concentration"))
	}
	return out
}

// EffectTarget is who an add-effect dialog adds to: a character, or a
// combatant (CombatantID).
type EffectTarget struct {
	CampaignID, CharacterID, CombatantID int64
	Name, Post, Label                    string
	// Class restyles the dialog's button (the tracker chip's dashed pill).
	Class string
}

// ID is the id of the target's form.
func (t EffectTarget) ID() string { return EffectID(t.CharacterID, t.CombatantID) }

// fieldsURL loads the form's fields, for the spell posted along with it.
func (t EffectTarget) fieldsURL() string {
	return EffectFieldsURL(t.CampaignID, t.CharacterID, t.CombatantID)
}

// presetsURL loads the viewer's preset picker.
func (t EffectTarget) presetsURL() string { return t.fieldsURL() + "&presets=1" }

// EffectFieldsURL is where an add-effect form loads its fields and rows.
func EffectFieldsURL(campaignID, characterID, combatantID int64) string {
	return route.Path(
		route.CampaignEffectSpell,
		campaignID,
	) + "?" + effectQuery(
		characterID,
		combatantID,
	)
}

// EffectID is the element id of the add-effect form of a character or combatant.
func EffectID(characterID, combatantID int64) string {
	if characterID != 0 {
		return fmt.Sprintf("effect-char-%d", characterID)
	}
	return fmt.Sprintf("effect-cb-%d", combatantID)
}

// effectQuery is the target the fields' address names.
func effectQuery(characterID, combatantID int64) string {
	if characterID != 0 {
		return fmt.Sprintf("character=%d", characterID)
	}
	return fmt.Sprintf("combatant=%d", combatantID)
}
