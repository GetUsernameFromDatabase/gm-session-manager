package web

// The conditions and effect presets of a character that travel in a take-home
// zip: what goes into the file, what a bring-back (or a new character's file)
// does to the table's, and what the checks at the file's door refuse. Like the
// other extras each is planned by a pure function over the take-out's base,
// the table now and the file, then applied in Accept's transaction.

import (
	"bytes"
	"cmp"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/gin-gonic/gin/binding"

	"gm-session-manager/internal/db/sqlc"
	"gm-session-manager/internal/enum"
	"gm-session-manager/internal/export"
	"gm-session-manager/internal/web/core"
	"gm-session-manager/internal/web/views"
)

// compactJSON is s without insignificant whitespace, s itself if it is not JSON.
func compactJSON(s string) string {
	var b bytes.Buffer
	if json.Compact(&b, []byte(s)) != nil {
		return s
	}
	return b.String()
}

// conditionName is what the review calls a condition row: a custom effect by
// its note, any other by its slug with the note after it ("exhaustion (2)").
func conditionName(note, slug string) string {
	if slug == slugCustom || note == "" {
		return cmp.Or(note, slug)
	}
	return slug + " (" + note + ")"
}

// conditionSig says two rows are the same effect: slug, note, end and modifiers
// (the round count is the fight's, not the effect's).
func conditionSig(slug, note string, ends enum.EffectEnd, mods string) string {
	return fmt.Sprintf("%q|%q|%q|%s", slug, note, ends, compactJSON(mods))
}

// presetKey is the part of a preset that can change, as one string: the
// bring-back's merge compares presets by it.
func presetKey(slug, note string, ends enum.EffectEnd, rounds int64, mods string) string {
	return fmt.Sprintf("%q|%q|%q|%d|%s", slug, note, ends, rounds, compactJSON(mods))
}

// tablePresetKey is [presetKey] of a table preset.
func tablePresetKey(p sqlc.EffectPreset) string {
	return presetKey(p.Slug, p.Note, p.EndsOn, p.Rounds, p.ModsJson)
}

// filePresetKey is [presetKey] of a file preset.
func filePresetKey(p export.TakeHomePreset) string {
	return presetKey(p.Slug, p.Note, p.EndsOn, p.Rounds, string(p.Mods))
}

// presetSummary is a preset's content as a conflict column shows it, so the GM
// sees what each side holds: "Rage: custom, “Raging”, 10 rounds, damage +2".
func presetSummary(name, slug, note string, ends enum.EffectEnd, rounds int64, mods string) string {
	parts := []string{slug}
	if note != "" {
		parts = append(parts, "“"+note+"”")
	}
	if rounds > 0 {
		parts = append(parts, fmt.Sprintf("%d rounds", rounds))
	}
	return name + ": " + strings.Join(append(parts, effectParts(ends, mods)...), ", ")
}

// conditionSummary is a condition row as a conflict column shows it: its
// [conditionName], then what else can tell two rows of one slug apart.
func conditionSummary(note, slug string, ends enum.EffectEnd, mods string, held bool) string {
	parts := effectParts(ends, mods)
	if held {
		parts = append(parts, "held by a concentration")
	}
	return strings.Join(append([]string{conditionName(note, slug)}, parts...), ", ")
}

// effectParts describes an effect's end and modifiers: "ends on a long rest", "ac +2".
func effectParts(ends enum.EffectEnd, mods string) []string {
	var parts []string
	switch ends {
	case enum.EffectEndShortRest:
		parts = append(parts, "ends on a short rest")
	case enum.EffectEndLongRest:
		parts = append(parts, "ends on a long rest")
	}
	// The modifiers' own type is 5e's; target and value are all a summary needs.
	var rows []struct {
		Target string `json:"target"`
		Value  int    `json:"value"`
	}
	_ = json.Unmarshal([]byte(mods), &rows) // a malformed list only shows nothing
	for _, m := range rows {
		parts = append(parts, fmt.Sprintf("%s %+d", m.Target, m.Value))
	}
	return parts
}

// --- The file ---

// takeHomeEffects adds the character's own conditions and effect presets to th
// and records what was sent in base. A row held by a concentration of someone
// else goes free-standing: the holder does not travel.
func takeHomeEffects(
	ctx context.Context,
	q *sqlc.Queries,
	ch sqlc.Character,
	th *export.TakeHome,
	base *export.TakeHomeBase,
) error {
	rows, err := q.ListConditionsByCharacter(ctx, core.NullID(ch.ID))
	if err != nil {
		return err
	}
	byID := map[int64]sqlc.Condition{}
	for _, r := range rows {
		byID[r.ID] = r
	}
	for _, r := range rows {
		c := export.TakeHomeCondition{
			ID:     r.ID,
			Slug:   r.Slug,
			Note:   r.Note,
			EndsOn: r.EndsOn,
			Mods:   json.RawMessage(compactJSON(cmp.Or(r.ModsJson, noMods))),
		}
		if r.ExpiresRound.Valid {
			c.ExpiresRound = &r.ExpiresRound.Int64
		}
		if holder, ok := byID[r.HeldBy.Int64]; r.HeldBy.Valid && ok && !holder.HeldBy.Valid {
			c.HeldBy = holder.ID
		}
		th.Conditions = append(th.Conditions, c)
		base.Conditions = append(base.Conditions, r.ID)
	}

	presets, err := q.ListEffectPresets(
		ctx,
		sqlc.ListEffectPresetsParams{CampaignID: ch.CampaignID, Owner: core.NullID(ch.ID)},
	)
	if err != nil {
		return err
	}
	for _, p := range presets {
		th.Presets = append(th.Presets, export.TakeHomePreset{
			Name:   p.Name,
			Slug:   p.Slug,
			Note:   p.Note,
			EndsOn: p.EndsOn,
			Rounds: p.Rounds,
			Mods:   json.RawMessage(compactJSON(cmp.Or(p.ModsJson, noMods))),
		})
		if base.Presets == nil {
			base.Presets = map[string]string{}
		}
		base.Presets[p.Name] = tablePresetKey(p)
	}
	return nil
}

// checkFileEffects checks the conditions and presets of a file as the table
// would take them (the format's own checks are in [export.ReadTakeHome]): tags,
// and the modifiers by the rules of a sheet's. [errNewerSheet] when a newer
// app wrote a modifier field this one does not know.
func checkFileEffects(file *export.TakeHomeFile) error {
	for _, c := range file.Conditions {
		if err := binding.Validator.ValidateStruct(&c); err != nil {
			return core.NewUserError(fmt.Errorf("the condition %q is not valid: %w", c.Slug, err))
		}
		if err := checkEffectModsFile(conditionName(c.Note, c.Slug), c.Mods); err != nil {
			return err
		}
	}
	for _, p := range file.Presets {
		if err := binding.Validator.ValidateStruct(&p); err != nil {
			return core.NewUserError(
				fmt.Errorf("the effect preset %q is not valid: %w", p.Name, err),
			)
		}
		if err := checkEffectModsFile(p.Name, p.Mods); err != nil {
			return err
		}
	}
	return nil
}

// checkEffectModsFile is [checkEffectMods] worded for a file: a refusal is the
// player's to fix, a newer app's field stays [errNewerSheet] for the caller.
func checkEffectModsFile(name string, mods json.RawMessage) error {
	err := checkEffectMods(name, mods)
	if err == nil || errors.Is(err, errNewerSheet) {
		return err
	}
	return core.NewUserError(fmt.Errorf("the effect %q is not valid: %w", name, err))
}

// --- Writing rows from a file ---

// createConditions writes rows as conditions of the character, those held by
// another row after the rest. A holder is one of rows (already written) or
// whatever existing (nil: nothing) says; a row whose holder is neither is left
// out. It returns the new row's id by the file's id.
func createConditions(
	ctx context.Context,
	q *sqlc.Queries,
	characterID int64,
	rows []export.TakeHomeCondition,
	existing func(fileHeldBy int64) (int64, bool),
) (map[int64]int64, error) {
	created := map[int64]int64{}
	for pass := range 2 {
		for _, r := range rows {
			if (r.HeldBy != 0) != (pass == 1) {
				continue
			}
			var held sql.NullInt64
			if r.HeldBy != 0 {
				id, ok := created[r.HeldBy]
				if !ok && existing != nil {
					id, ok = existing(r.HeldBy)
				}
				if !ok {
					continue
				}
				held = core.NullID(id)
			}
			row, err := q.CreateCondition(ctx, sqlc.CreateConditionParams{
				CharacterID: core.NullID(characterID),
				Slug:        r.Slug,
				Note:        r.Note,
				ExpiresRound: sql.NullInt64{
					Int64: derefInt(r.ExpiresRound),
					Valid: r.ExpiresRound != nil,
				},
				EndsOn:   r.EndsOn,
				HeldBy:   held,
				ModsJson: cmp.Or(string(r.Mods), noMods),
			})
			if err != nil {
				return nil, err
			}
			created[r.ID] = row.ID
		}
	}
	return created, nil
}

// derefInt is *p, 0 for nil.
func derefInt(p *int64) int64 {
	if p == nil {
		return 0
	}
	return *p
}

// createPresets saves presets as the character's own in the campaign (a
// same-name preset is overwritten).
func createPresets(
	ctx context.Context,
	q *sqlc.Queries,
	campaignID, characterID int64,
	presets []export.TakeHomePreset,
) error {
	for _, p := range presets {
		if _, err := q.UpsertEffectPreset(ctx, sqlc.UpsertEffectPresetParams{
			CampaignID: campaignID,
			Owner:      core.NullID(characterID),
			Name:       p.Name,
			Slug:       p.Slug,
			Note:       p.Note,
			EndsOn:     p.EndsOn,
			Rounds:     p.Rounds,
			ModsJson:   cmp.Or(string(p.Mods), noMods),
		}); err != nil {
			return err
		}
	}
	return nil
}

// removeCondition deletes a row, first noting who holds effects off it.
func removeCondition(ctx context.Context, q *sqlc.Queries, cond sqlc.Condition) error {
	if err := core.NoteHeld(ctx, q, concentrationIDs([]sqlc.Condition{cond})...); err != nil {
		return err
	}
	return q.DeleteCondition(ctx, cond.ID)
}

// --- Conditions ---

type conditionIn struct {
	// Base is the ids of the rows sent, Table the character's rows now, File the home's.
	Base  []int64
	Table []sqlc.Condition
	File  []export.TakeHomeCondition
	// Maps maps a home row id to the table's.
	Maps map[int64]int64
	// Pick is the GM's side for rows of one slug added on both sides.
	Pick string
}

// conditionsPlan is what Accept does to the character's conditions: rows are
// only ever added or ended, never changed.
type conditionsPlan struct {
	// Delete are the table's rows ended at home.
	Delete []sqlc.Condition
	// Create are the file's new rows.
	Create []export.TakeHomeCondition
	// Holders maps a file row id to the table row that stands for it (mapped, or the same
	// effect already there), for a new row held by it.
	Holders map[int64]int64
	Group   views.HomeFileGroup
}

func (p conditionsPlan) touched() bool { return len(p.Delete)+len(p.Create) > 0 }

func planConditions(in conditionIn) conditionsPlan {
	p := conditionsPlan{Holders: map[int64]int64{}}
	table := map[int64]sqlc.Condition{}
	for _, c := range in.Table {
		table[c.ID] = c
	}
	covered := map[int64]bool{} // table rows the file still has
	for _, f := range in.File {
		if t, mapped := in.Maps[f.ID]; mapped {
			covered[t] = true
			if _, ok := table[t]; ok {
				p.Holders[f.ID] = t
			}
		}
	}

	var lines []string
	ended := map[int64]bool{}
	for _, id := range in.Base {
		c, ok := table[id]
		if !ok || covered[id] {
			continue // gone at the table already, or kept at home
		}
		p.Delete = append(p.Delete, c)
		ended[id] = true
		line := "Ended: " + conditionName(c.Note, c.Slug)
		if c.Slug == slugConcentration {
			line += ", with what it holds at the table"
		}
		lines = append(lines, line)
	}

	// One effect is not added twice: a new custom row the table already has is left out,
	// each table row once.
	used := map[int64]bool{}
	same := func(f export.TakeHomeCondition, holder int64) (int64, bool) {
		sig := conditionSig(f.Slug, f.Note, f.EndsOn, string(f.Mods))
		for _, t := range in.Table {
			if !used[t.ID] && !ended[t.ID] && t.HeldBy.Int64 == holder &&
				conditionSig(t.Slug, t.Note, t.EndsOn, t.ModsJson) == sig {
				used[t.ID] = true
				return t.ID, true
			}
		}
		return 0, false
	}
	// Any other slug has one row per character, as adding one replaces it: the table's
	// row of the slug (one the plan is not ending) is the same row or a conflict.
	bySlug := map[string]sqlc.Condition{}
	for _, t := range in.Table {
		if _, seen := bySlug[t.Slug]; !seen && t.Slug != slugCustom && !ended[t.ID] {
			bySlug[t.Slug] = t
		}
	}
	var conflictHome, conflictTable []string
	creating, dropped := map[int64]bool{}, map[int64]bool{}
	seen := map[string]bool{} // non-custom slugs a new home row already took
	for pass := range 2 {
		for _, f := range in.File {
			if _, mapped := in.Maps[f.ID]; mapped || (f.HeldBy != 0) != (pass == 1) {
				continue
			}
			if f.Slug != slugCustom {
				if seen[f.Slug] {
					continue // only a hand-made file holds two: the app replaces a slug's row
				}
				seen[f.Slug] = true
			}
			name := conditionName(f.Note, f.Slug)
			var holder int64
			newHolder := f.HeldBy != 0 && creating[f.HeldBy]
			if f.HeldBy != 0 && !newHolder {
				t, ok := p.Holders[f.HeldBy]
				if !ok {
					why := " (its concentration ended at the table)"
					if dropped[f.HeldBy] {
						why = " (the table's concentration was kept)"
					}
					lines = append(lines, "Not added: "+name+why)
					continue
				}
				holder = t
			}
			if t, ok := bySlug[f.Slug]; ok {
				if !newHolder && t.HeldBy.Int64 == holder && conditionSig(t.Slug, t.Note, t.EndsOn,
					t.ModsJson) == conditionSig(f.Slug, f.Note, f.EndsOn, string(f.Mods)) {
					p.Holders[f.ID] = t.ID
					continue
				}
				conflictHome = append(
					conflictHome,
					conditionSummary(f.Note, f.Slug, f.EndsOn, string(f.Mods), f.HeldBy != 0),
				)
				tableLine := conditionSummary(t.Note, t.Slug, t.EndsOn, t.ModsJson, t.HeldBy.Valid)
				if t.Slug == slugConcentration {
					tableLine += ", with what it holds at the table"
				}
				conflictTable = append(conflictTable, tableLine)
				if !pickedHome(in.Pick) {
					dropped[f.ID] = true
					continue
				}
				p.Delete = append(p.Delete, t)
				ended[t.ID] = true
				creating[f.ID] = true
				p.Create = append(p.Create, f)
				continue
			}
			if f.Slug == slugCustom && !newHolder {
				if t, ok := same(f, holder); ok {
					p.Holders[f.ID] = t
					continue
				}
			}
			creating[f.ID] = true
			p.Create = append(p.Create, f)
			lines = append(lines, "Added: "+name)
		}
	}
	p.Group = changeGroup(
		groupConditions,
		"Conditions",
		lines,
		len(conflictHome) > 0,
		conflictHome,
		conflictTable,
		in.Pick,
	)
	return p
}

// apply ends and adds the rows, ended ones first.
func (p conditionsPlan) apply(
	ctx context.Context,
	q *sqlc.Queries,
	characterID int64,
) error {
	for _, c := range p.Delete {
		if err := removeCondition(ctx, q, c); err != nil {
			return err
		}
	}
	// A holder at the table can be gone since the plan: Accept's character merge ends
	// the concentration of one dropped to 0 HP.
	var lookupErr error
	_, err := createConditions(
		ctx,
		q,
		characterID,
		p.Create,
		func(fileHeldBy int64) (int64, bool) {
			t, ok := p.Holders[fileHeldBy]
			if !ok {
				return 0, false
			}
			if _, err := q.GetCondition(ctx, t); err != nil {
				if !errors.Is(err, sql.ErrNoRows) {
					lookupErr = err
				}
				return 0, false
			}
			return t, true
		},
	)
	return cmp.Or(lookupErr, err)
}

// --- Effect presets ---

type presetIn struct {
	// Base is each preset's key as sent, by name.
	Base  map[string]string
	Table []sqlc.EffectPreset
	File  []export.TakeHomePreset
	Pick  string
}

// presetsPlan is what Accept does to the character's presets.
type presetsPlan struct {
	// Upsert are the file presets saved over the table's (or new).
	Upsert []export.TakeHomePreset
	// Delete are the ids of the table's presets deleted at home.
	Delete []int64
	Group  views.HomeFileGroup
}

func (p presetsPlan) touched() bool { return len(p.Upsert)+len(p.Delete) > 0 }

// planPresets merges presets by name, the key a same-name save overwrites:
// a side that changed since the take-out wins, both changing it is a conflict
// for the GM's pick (the home's side by default).
func planPresets(in presetIn) presetsPlan {
	var p presetsPlan
	table := map[string]sqlc.EffectPreset{}
	for _, t := range in.Table {
		table[t.Name] = t
	}
	var lines, conflictHome, conflictTable []string
	var conflicts []export.TakeHomePreset
	inFile := map[string]bool{}
	for _, f := range in.File {
		inFile[f.Name] = true
		base, inBase := in.Base[f.Name]
		t, atTable := table[f.Name]
		if !atTable {
			switch {
			case !inBase:
				p.Upsert = append(p.Upsert, f)
				lines = append(lines, "New: "+f.Name)
			case filePresetKey(f) != base:
				// A change wins over a delete, as a table change does over a home delete.
				p.Upsert = append(p.Upsert, f)
				lines = append(lines, "Kept (changed at home): "+f.Name)
			}
			continue
		}
		home, now := filePresetKey(f), tablePresetKey(t)
		switch {
		case home == now, inBase && home == base:
			// the same change on both sides, or unchanged at home
		case inBase && now == base:
			p.Upsert = append(p.Upsert, f)
			lines = append(lines, "Changed: "+f.Name)
		default:
			conflicts = append(conflicts, f)
			conflictHome = append(
				conflictHome,
				presetSummary(f.Name, f.Slug, f.Note, f.EndsOn, f.Rounds, string(f.Mods)),
			)
			conflictTable = append(
				conflictTable,
				presetSummary(t.Name, t.Slug, t.Note, t.EndsOn, t.Rounds, t.ModsJson),
			)
		}
	}
	for _, name := range slices.Sorted(maps.Keys(in.Base)) {
		if t, ok := table[name]; ok && !inFile[name] && tablePresetKey(t) == in.Base[name] {
			p.Delete = append(p.Delete, t.ID)
			lines = append(lines, "Deleted: "+name)
		}
	}
	if len(conflicts) > 0 && pickedHome(in.Pick) {
		p.Upsert = append(p.Upsert, conflicts...)
	}
	p.Group = changeGroup(
		groupPresets,
		"Effect presets",
		lines,
		len(conflicts) > 0,
		conflictHome,
		conflictTable,
		in.Pick,
	)
	return p
}

func (p presetsPlan) apply(ctx context.Context, q *sqlc.Queries, ch sqlc.Character) error {
	for _, id := range p.Delete {
		if _, err := q.DeleteEffectPreset(ctx, sqlc.DeleteEffectPresetParams{
			ID:         id,
			CampaignID: ch.CampaignID,
			Owner:      core.NullID(ch.ID),
		}); err != nil {
			return err
		}
	}
	return createPresets(ctx, q, ch.CampaignID, ch.ID, p.Upsert)
}
