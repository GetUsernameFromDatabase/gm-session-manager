package web

import (
	"cmp"
	"encoding/json"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"

	"gm-session-manager/internal/db/sqlc"
	"gm-session-manager/internal/enum"
	"gm-session-manager/internal/export"
	"gm-session-manager/internal/route"
	"gm-session-manager/internal/web/core"
	"gm-session-manager/internal/web/views"
)

// acMods is the modifier list of a "+2 AC" effect, as the effect form stores it.
const acMods = `[{"target":"ac","value":2,"note":"x"}]`

func fileCond(id int64, slug, note string, heldBy int64) export.TakeHomeCondition {
	return export.TakeHomeCondition{
		ID:     id,
		Slug:   slug,
		Note:   note,
		HeldBy: heldBy,
		Mods:   json.RawMessage(noMods),
	}
}

func tableCond(id int64, slug, note string, heldBy int64) sqlc.Condition {
	return sqlc.Condition{
		ID:       id,
		Slug:     slug,
		Note:     note,
		HeldBy:   core.NullID(heldBy),
		ModsJson: noMods,
	}
}

func TestPlanConditions(t *testing.T) {
	t.Parallel()
	conc := slugConcentration
	tests := []struct {
		name       string
		in         conditionIn
		wantDelete []int64
		wantCreate []int64 // file ids
		wantLines  []string
		// wantBoth is a conflict: one slug added on both sides.
		wantBoth bool
	}{
		{
			name: "unchanged",
			in: conditionIn{
				Base:  []int64{1},
				Table: []sqlc.Condition{tableCond(1, "prone", "", 0)},
				File:  []export.TakeHomeCondition{fileCond(10, "prone", "", 0)},
				Maps:  map[int64]int64{10: 1},
			},
		},
		{
			name: "ended at home",
			in: conditionIn{
				Base: []int64{1, 2},
				Table: []sqlc.Condition{
					tableCond(1, "prone", "", 0),
					tableCond(2, "custom", "Blessed", 0),
				},
				File: []export.TakeHomeCondition{fileCond(10, "prone", "", 0)},
				Maps: map[int64]int64{10: 1, 11: 2},
			},
			wantDelete: []int64{2},
			wantLines:  []string{"Ended: Blessed"},
		},
		{
			name: "ended at the table",
			in: conditionIn{
				Base:  []int64{1, 2},
				Table: []sqlc.Condition{tableCond(1, "prone", "", 0)},
				File: []export.TakeHomeCondition{
					fileCond(10, "prone", "", 0),
					fileCond(11, "stunned", "", 0),
				},
				Maps: map[int64]int64{10: 1, 11: 2},
			},
		},
		{
			name: "added at the table meanwhile stays",
			in: conditionIn{
				Base: []int64{1},
				Table: []sqlc.Condition{
					tableCond(1, "prone", "", 0),
					tableCond(5, "poisoned", "", 0),
				},
				File: []export.TakeHomeCondition{fileCond(10, "prone", "", 0)},
				Maps: map[int64]int64{10: 1},
			},
		},
		{
			name: "new at home",
			in: conditionIn{
				Base:  []int64{1},
				Table: []sqlc.Condition{tableCond(1, "prone", "", 0)},
				File: []export.TakeHomeCondition{
					fileCond(10, "prone", "", 0),
					fileCond(20, "poisoned", "", 0),
				},
				Maps: map[int64]int64{10: 1},
			},
			wantCreate: []int64{20},
			wantLines:  []string{"Added: poisoned"},
		},
		{
			name: "concentration ended at home takes what it holds",
			in: conditionIn{
				Base: []int64{1, 2},
				Table: []sqlc.Condition{
					tableCond(1, conc, "Haste", 0),
					tableCond(2, "custom", "Blessed", 1),
				},
				Maps: map[int64]int64{10: 1, 11: 2},
			},
			wantDelete: []int64{1, 2},
			wantLines: []string{
				"Ended: concentration (Haste), with what it holds at the table",
				"Ended: Blessed",
			},
		},
		{
			name: "new row held by a mapped holder",
			in: conditionIn{
				Base:  []int64{1},
				Table: []sqlc.Condition{tableCond(1, conc, "Haste", 0)},
				File: []export.TakeHomeCondition{
					fileCond(10, conc, "Haste", 0),
					fileCond(20, "custom", "Spark", 10),
				},
				Maps: map[int64]int64{10: 1},
			},
			wantCreate: []int64{20},
			wantLines:  []string{"Added: Spark"},
		},
		{
			name: "new row held by a new holder",
			in: conditionIn{
				File: []export.TakeHomeCondition{
					fileCond(21, "custom", "Spark", 20),
					fileCond(20, conc, "Haste", 0),
				},
			},
			wantCreate: []int64{20, 21},
			wantLines:  []string{"Added: concentration (Haste)", "Added: Spark"},
		},
		{
			name: "holder gone at the table",
			in: conditionIn{
				Base: []int64{1},
				File: []export.TakeHomeCondition{
					fileCond(10, conc, "Haste", 0),
					fileCond(20, "custom", "Spark", 10),
				},
				Maps: map[int64]int64{10: 1},
			},
			wantLines: []string{"Not added: Spark (its concentration ended at the table)"},
		},
		{
			name: "the same effect is already there",
			in: conditionIn{
				Table: []sqlc.Condition{tableCond(5, "prone", "", 0)},
				File:  []export.TakeHomeCondition{fileCond(20, "prone", "", 0)},
			},
		},
		{
			name: "only one of two identical custom rows is skipped",
			in: conditionIn{
				Table: []sqlc.Condition{tableCond(5, "custom", "Spark", 0)},
				File: []export.TakeHomeCondition{
					fileCond(20, "custom", "Spark", 0),
					fileCond(21, "custom", "Spark", 0),
				},
			},
			wantCreate: []int64{21},
			wantLines:  []string{"Added: Spark"},
		},
		{
			name: "exhaustion raised on both sides, home picked",
			in: conditionIn{
				Base:  []int64{1},
				Table: []sqlc.Condition{tableCond(2, "exhaustion", "3", 0)},
				File:  []export.TakeHomeCondition{fileCond(20, "exhaustion", "2", 0)},
			},
			wantDelete: []int64{2},
			wantCreate: []int64{20},
			wantBoth:   true,
		},
		{
			name: "exhaustion raised on both sides, table picked",
			in: conditionIn{
				Base:  []int64{1},
				Table: []sqlc.Condition{tableCond(2, "exhaustion", "3", 0)},
				File:  []export.TakeHomeCondition{fileCond(20, "exhaustion", "2", 0)},
				Pick:  sideTable,
			},
			wantBoth: true,
		},
		{
			name: "the same concentration on both sides holds what home added under it",
			in: conditionIn{
				Table: []sqlc.Condition{tableCond(2, conc, "Haste", 0)},
				File: []export.TakeHomeCondition{
					fileCond(20, conc, "Haste", 0),
					fileCond(21, "custom", "Spark", 20),
				},
			},
			wantCreate: []int64{21},
			wantLines:  []string{"Added: Spark"},
		},
		{
			name: "a hand-made second row of one slug is left out",
			in: conditionIn{
				File: []export.TakeHomeCondition{
					fileCond(20, "prone", "", 0),
					fileCond(21, "prone", "", 0),
				},
			},
			wantCreate: []int64{20},
			wantLines:  []string{"Added: prone"},
		},
		{
			name: "exhaustion raised alike on both sides",
			in: conditionIn{
				Base:  []int64{1},
				Table: []sqlc.Condition{tableCond(2, "exhaustion", "2", 0)},
				File:  []export.TakeHomeCondition{fileCond(20, "exhaustion", "2", 0)},
			},
		},
		{
			name: "concentration begun on both sides, home picked",
			in: conditionIn{
				Table: []sqlc.Condition{tableCond(2, conc, "Bless", 0)},
				File: []export.TakeHomeCondition{
					fileCond(20, conc, "Haste", 0),
					fileCond(21, "custom", "Spark", 20),
				},
			},
			wantDelete: []int64{2},
			wantCreate: []int64{20, 21},
			wantLines:  []string{"Added: Spark"},
			wantBoth:   true,
		},
		{
			name: "concentration begun on both sides, table picked",
			in: conditionIn{
				Table: []sqlc.Condition{tableCond(2, conc, "Bless", 0)},
				File: []export.TakeHomeCondition{
					fileCond(20, conc, "Haste", 0),
					fileCond(21, "custom", "Spark", 20),
				},
				Pick: sideTable,
			},
			wantLines: []string{"Not added: Spark (the table's concentration was kept)"},
			wantBoth:  true,
		},
		{
			name: "a row ended and added again at home is not taken for the one ending",
			in: conditionIn{
				Base:  []int64{5},
				Table: []sqlc.Condition{tableCond(5, "prone", "", 0)},
				File:  []export.TakeHomeCondition{fileCond(20, "prone", "", 0)},
			},
			wantDelete: []int64{5},
			wantCreate: []int64{20},
			wantLines:  []string{"Ended: prone", "Added: prone"},
		},
		{
			name: "a take-out without a base ends nothing",
			in: conditionIn{
				Table: []sqlc.Condition{tableCond(1, "prone", "", 0)},
			},
		},
		{
			name: "the same effect held by another holder is another effect",
			in: conditionIn{
				Table: []sqlc.Condition{tableCond(5, "custom", "Spark", 3)},
				File:  []export.TakeHomeCondition{fileCond(20, "custom", "Spark", 0)},
			},
			wantCreate: []int64{20},
			wantLines:  []string{"Added: Spark"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			p := planConditions(tt.in)
			var del, create []int64
			for _, c := range p.Delete {
				del = append(del, c.ID)
			}
			for _, c := range p.Create {
				create = append(create, c.ID)
			}
			lines := p.Group.Lines
			if p.Group.Note != "" { // a conflict group holds its other lines in the note
				lines = strings.Split(p.Group.Note, " · ")
			}
			if !slices.Equal(del, tt.wantDelete) || !slices.Equal(create, tt.wantCreate) ||
				!slices.Equal(lines, tt.wantLines) {
				t.Errorf(
					"delete %v, create %v, lines %q; want %v, %v, %q",
					del,
					create,
					lines,
					tt.wantDelete,
					tt.wantCreate,
					tt.wantLines,
				)
			}
			if p.touched() != (len(tt.wantDelete)+len(tt.wantCreate) > 0) {
				t.Errorf("touched = %v", p.touched())
			}
			if (p.Group.Badge == "Both") != tt.wantBoth {
				t.Errorf("badge %q, want both %v", p.Group.Badge, tt.wantBoth)
			}
		})
	}
}

// The columns of a conflicting slug tell each side's row apart, and say what the
// table's concentration takes with it.
func TestPlanConditionsConflictColumns(t *testing.T) {
	t.Parallel()
	blindedRest := tableCond(2, "blinded", "", 0)
	blindedRest.EndsOn = enum.EffectEndShortRest
	acBlinded := fileCond(20, "blinded", "", 0)
	acBlinded.Mods = json.RawMessage(acMods)
	tests := []struct {
		name            string
		table           sqlc.Condition
		file            export.TakeHomeCondition
		home, tableSide string
	}{
		{
			name:      "levels",
			table:     tableCond(2, "exhaustion", "3", 0),
			file:      fileCond(20, "exhaustion", "2", 0),
			home:      "exhaustion (2)",
			tableSide: "exhaustion (3)",
		},
		{
			name:      "end and modifiers",
			table:     blindedRest,
			file:      acBlinded,
			home:      "blinded, ac +2",
			tableSide: "blinded, ends on a short rest",
		},
		{
			name:      "concentration",
			table:     tableCond(2, slugConcentration, "Bless", 0),
			file:      fileCond(20, slugConcentration, "Haste", 0),
			home:      "concentration (Haste)",
			tableSide: "concentration (Bless), with what it holds at the table",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			p := planConditions(conditionIn{
				Table: []sqlc.Condition{tt.table},
				File:  []export.TakeHomeCondition{tt.file},
			})
			if len(p.Group.Columns) != 2 ||
				!slices.Equal(p.Group.Columns[0].Lines, []string{tt.home}) ||
				!slices.Equal(p.Group.Columns[1].Lines, []string{tt.tableSide}) {
				t.Errorf("columns %+v", p.Group.Columns)
			}
		})
	}
}

// The columns of a conflicting preset show what each side holds, not only its name.
func TestPresetConflictColumns(t *testing.T) {
	t.Parallel()
	home := filePreset("S", "custom")
	home.Rounds, home.EndsOn = 10, enum.EffectEndLongRest
	home.Mods = json.RawMessage(acMods)
	table := tablePreset("S", "custom")
	table.Note = "Raging"
	p := planPresets(presetIn{
		Base:  map[string]string{"S": keyOf("a")},
		Table: []sqlc.EffectPreset{table},
		File:  []export.TakeHomePreset{home},
	})
	if len(p.Group.Columns) != 2 ||
		!slices.Equal(
			p.Group.Columns[0].Lines,
			[]string{"S: custom, 10 rounds, ends on a long rest, ac +2"},
		) ||
		!slices.Equal(p.Group.Columns[1].Lines, []string{"S: custom, “Raging”"}) {
		t.Errorf("columns %+v", p.Group.Columns)
	}
}

func keyOf(slug string) string { return presetKey(slug, "", enum.EffectEndNone, 0, noMods) }

func filePreset(name, slug string) export.TakeHomePreset {
	return export.TakeHomePreset{Name: name, Slug: slug, Mods: json.RawMessage(noMods)}
}

func tablePreset(name, slug string) sqlc.EffectPreset {
	return sqlc.EffectPreset{ID: 1, Name: name, Slug: slug, ModsJson: noMods}
}

func TestPlanPresets(t *testing.T) {
	t.Parallel()
	one := func(name, slug string) []export.TakeHomePreset {
		return []export.TakeHomePreset{filePreset(name, slug)}
	}
	base := map[string]string{"S": keyOf("a")}
	tests := []struct {
		name string
		in   presetIn
		// wantUpsert holds name/slug of each preset saved.
		wantUpsert []string
		wantDelete []int64
		wantLines  []string
		wantBoth   bool
	}{
		{
			name: "unchanged",
			in: presetIn{
				Base:  base,
				Table: []sqlc.EffectPreset{tablePreset("S", "a")},
				File:  one("S", "a"),
			},
		},
		{
			name: "changed at home",
			in: presetIn{
				Base:  base,
				Table: []sqlc.EffectPreset{tablePreset("S", "a")},
				File:  one("S", "b"),
			},
			wantUpsert: []string{"S/b"},
			wantLines:  []string{"Changed: S"},
		},
		{
			name: "changed at the table",
			in: presetIn{
				Base:  base,
				Table: []sqlc.EffectPreset{tablePreset("S", "b")},
				File:  one("S", "a"),
			},
		},
		{
			name: "the same change on both sides",
			in: presetIn{
				Base:  base,
				Table: []sqlc.EffectPreset{tablePreset("S", "b")},
				File:  one("S", "b"),
			},
		},
		{
			name: "changed on both sides, home picked",
			in: presetIn{
				Base:  base,
				Table: []sqlc.EffectPreset{tablePreset("S", "b")},
				File:  one("S", "c"),
			},
			wantUpsert: []string{"S/c"},
			wantBoth:   true,
		},
		{
			name: "changed on both sides, table picked",
			in: presetIn{
				Base:  base,
				Table: []sqlc.EffectPreset{tablePreset("S", "b")},
				File:  one("S", "c"),
				Pick:  sideTable,
			},
			wantBoth: true,
		},
		{
			name:       "new at home",
			in:         presetIn{File: one("N", "a")},
			wantUpsert: []string{"N/a"},
			wantLines:  []string{"New: N"},
		},
		{
			name: "deleted at the table stays deleted",
			in:   presetIn{Base: base, File: one("S", "a")},
		},
		{
			name:       "deleted at the table but changed at home",
			in:         presetIn{Base: base, File: one("S", "b")},
			wantUpsert: []string{"S/b"},
			wantLines:  []string{"Kept (changed at home): S"},
		},
		{
			name: "deleted at home",
			in: presetIn{
				Base:  base,
				Table: []sqlc.EffectPreset{tablePreset("S", "a")},
			},
			wantDelete: []int64{1},
			wantLines:  []string{"Deleted: S"},
		},
		{
			name: "deleted at home but changed at the table",
			in: presetIn{
				Base:  base,
				Table: []sqlc.EffectPreset{tablePreset("S", "b")},
			},
		},
		{
			name: "deleted on both sides",
			in:   presetIn{Base: base},
		},
		{
			name: "the same name made on both sides, different",
			in: presetIn{
				Table: []sqlc.EffectPreset{tablePreset("N", "b")},
				File:  one("N", "a"),
			},
			wantUpsert: []string{"N/a"},
			wantBoth:   true,
		},
		{
			name: "the same name made on both sides, alike",
			in: presetIn{
				Table: []sqlc.EffectPreset{tablePreset("N", "a")},
				File:  one("N", "a"),
			},
		},
		{
			name: "a take-out without presets keeps the table's",
			in:   presetIn{Table: []sqlc.EffectPreset{tablePreset("S", "a")}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			p := planPresets(tt.in)
			var up []string
			for _, u := range p.Upsert {
				up = append(up, u.Name+"/"+u.Slug)
			}
			if !slices.Equal(up, tt.wantUpsert) || !slices.Equal(p.Delete, tt.wantDelete) ||
				!slices.Equal(
					p.Group.Lines,
					tt.wantLines,
				) || (p.Group.Badge == "Both") != tt.wantBoth {
				t.Errorf(
					"upsert %v, delete %v, lines %q, badge %q; want %v, %v, %q, both %v",
					up,
					p.Delete,
					p.Group.Lines,
					p.Group.Badge,
					tt.wantUpsert,
					tt.wantDelete,
					tt.wantLines,
					tt.wantBoth,
				)
			}
			if p.touched() != (len(tt.wantUpsert)+len(tt.wantDelete) > 0) {
				t.Errorf("touched = %v", p.touched())
			}
		})
	}
}

// ownEffect gives a character an effect through the effect form, so the row is as the app writes
// it.
func (f effectFix) ownEffect(
	t *testing.T,
	characterID int64,
	name string,
	holder int64,
) sqlc.Condition {
	t.Helper()
	if w := f.effect(t, f.gm, characterID, acBonusForm(name, holder)); w.Code != http.StatusOK {
		t.Fatalf("effect %s: %d %s", name, w.Code, w.Body)
	}
	for _, c := range f.conds(t, characterID) {
		if c.Note == name {
			return c
		}
	}
	t.Fatalf("effect %s was not saved", name)
	return sqlc.Condition{}
}

func (f effectFix) preset(t *testing.T, name, slug string) {
	t.Helper()
	if _, err := f.q().UpsertEffectPreset(t.Context(), sqlc.UpsertEffectPresetParams{
		CampaignID: f.campaignID,
		Owner:      core.NullID(f.characterID),
		Name:       name,
		Slug:       slug,
		ModsJson:   acMods,
	}); err != nil {
		t.Fatal(err)
	}
}

func (f effectFix) presets(t *testing.T) map[string]sqlc.EffectPreset {
	t.Helper()
	rows, err := f.q().ListEffectPresets(
		t.Context(),
		sqlc.ListEffectPresetsParams{CampaignID: f.campaignID, Owner: core.NullID(f.characterID)},
	)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]sqlc.EffectPreset{}
	for _, p := range rows {
		out[p.Name] = p
	}
	return out
}

func slugsOf(rows []sqlc.Condition) []string {
	out := make([]string, len(rows))
	for i, r := range rows {
		out[i] = cmp.Or(r.Note, r.Slug)
	}
	slices.Sort(out)
	return out
}

// TestTakeHomeEffects: the file holds the character's own conditions and presets,
// and the take-out records what was sent.
func TestTakeHomeEffects(t *testing.T) {
	t.Parallel()
	f := newEffectFix(t)
	ctx := t.Context()
	own := f.concentrating(t, f.characterID, 0)
	blessed := f.ownEffect(t, f.characterID, "Blessed", own.ID)
	prone := f.row(
		t,
		sqlc.CreateConditionParams{
			CharacterID:  core.NullID(f.characterID),
			Slug:         "prone",
			ExpiresRound: core.NullID(3),
			EndsOn:       enum.EffectEndLongRest,
		},
	)
	// Held by another character's concentration: the holder does not travel.
	cass := f.concentrating(t, f.cass.ID, 0)
	foreign := f.ownEffect(t, f.characterID, "Spark", cass.ID)
	// Someone else's rows and presets stay at the table.
	f.ownEffect(t, f.bram.ID, "Bram's", 0)
	f.preset(t, "Shield", "custom")

	w := f.takeHomeRequest(t, http.MethodPost, loopbackAddr, "")
	if w.Code != http.StatusOK {
		t.Fatalf("take home: %d %s", w.Code, w.Body)
	}
	file := readZip(t, w.Body.Bytes())
	got := map[int64]export.TakeHomeCondition{}
	for _, c := range file.Conditions {
		got[c.ID] = c
	}
	if len(got) != 4 || got[own.ID].HeldBy != 0 || got[blessed.ID].HeldBy != own.ID ||
		got[foreign.ID].HeldBy != 0 || got[foreign.ID].Note != "Spark" {
		t.Errorf("conditions %+v", file.Conditions)
	}
	if c := got[prone.ID]; c.ExpiresRound == nil || *c.ExpiresRound != 3 ||
		c.EndsOn != enum.EffectEndLongRest || string(c.Mods) != noMods {
		t.Errorf("prone %+v", c)
	}
	if c := got[blessed.ID]; string(c.Mods) != blessed.ModsJson {
		t.Errorf("mods %s, want the stored %s", c.Mods, blessed.ModsJson)
	}
	if len(file.Presets) != 1 || file.Presets[0].Name != "Shield" ||
		string(file.Presets[0].Mods) != acMods {
		t.Errorf("presets %+v", file.Presets)
	}

	rec, err := f.q().LatestOpenTakeHome(ctx, f.characterID)
	if err != nil {
		t.Fatal(err)
	}
	var base export.TakeHomeBase
	if err := json.Unmarshal([]byte(rec.BaseJson), &base); err != nil {
		t.Fatal(err)
	}
	if len(base.Conditions) != 4 || !slices.Contains(base.Conditions, prone.ID) ||
		base.Presets["Shield"] != presetKey("custom", "", enum.EffectEndNone, 0, acMods) {
		t.Errorf("base %+v", base)
	}
}

// bringBackEffects is the bring-back of the env's character with the given conditions and
// presets (home ids), changed by mutate.
func (f effectFix) bringBackEffects(
	t *testing.T,
	rec sqlc.TakeHome,
	conds []export.TakeHomeCondition,
	maps map[int64]int64,
	presets []export.TakeHomePreset,
	mutate func(*export.TakeHome),
) []byte {
	t.Helper()
	return f.bringBackZip(t, rec, func(th *export.TakeHome) {
		th.Conditions, th.Presets = conds, presets
		th.Maps = &export.HomeIDMaps{Conditions: maps}
		if mutate != nil {
			mutate(th)
		}
	})
}

// uploadAndReview uploads a bring-back as the GM and returns the review's stamp and address.
func (f effectFix) uploadAndReview(t *testing.T, zip []byte) (was, review string) {
	t.Helper()
	if w := f.uploadBringBack(t, zip, f.gm); w.Code != http.StatusNoContent {
		t.Fatalf("upload: %d %s", w.Code, w.Body)
	}
	file, was := f.waitingFile(t)
	return was, route.Path(route.CampaignHomeFile, f.campaignID, file.id)
}

func TestBringBackEffects(t *testing.T) {
	t.Parallel()
	f := newEffectFix(t)
	conc := f.concentrating(t, f.characterID, 0)
	blessed := f.ownEffect(t, f.characterID, "Blessed", conc.ID)
	prone := f.row(
		t,
		sqlc.CreateConditionParams{CharacterID: core.NullID(f.characterID), Slug: "prone"},
	)
	f.preset(t, "Shield", "custom")
	f.preset(t, "Old", "custom")
	f.preset(t, "Both", "custom")
	rec := f.takeOut(t)

	// At the table meanwhile: a new row stays; one preset changed.
	meanwhile := f.row(
		t,
		sqlc.CreateConditionParams{CharacterID: core.NullID(f.characterID), Slug: "poisoned"},
	)
	if _, err := f.q().UpsertEffectPreset(t.Context(), sqlc.UpsertEffectPresetParams{
		CampaignID: f.campaignID, Owner: core.NullID(f.characterID),
		Name: "Both", Slug: "table-side", ModsJson: acMods,
	}); err != nil {
		t.Fatal(err)
	}

	// At home: prone ended, two rows added (one held by the concentration), Shield
	// changed, Old deleted, Fresh made, Both changed too.
	zip := f.bringBackEffects(t, rec,
		[]export.TakeHomeCondition{
			fileCond(11, conc.Slug, conc.Note, 0),
			{
				ID:     12,
				Slug:   blessed.Slug,
				Note:   blessed.Note,
				HeldBy: 11,
				Mods:   json.RawMessage(blessed.ModsJson),
			},
			fileCond(13, "frightened", "", 0),
			fileCond(14, "custom", "Spark", 11),
		},
		map[int64]int64{11: conc.ID, 12: blessed.ID},
		[]export.TakeHomePreset{
			{Name: "Shield", Slug: "home-side", Mods: json.RawMessage(acMods)},
			{Name: "Fresh", Slug: "custom", Mods: json.RawMessage(noMods)},
			{Name: "Both", Slug: "home-side", Mods: json.RawMessage(acMods)},
		},
		nil,
	)
	was, review := f.uploadAndReview(t, zip)
	page := f.do(t, http.MethodGet, review, f.gm, nil, false).Body.String()
	for _, want := range []string{
		"Ended: prone", "Added: frightened", "Added: Spark", "Changed: Shield", "Deleted: Old",
		"New: Fresh", "Effect presets",
	} {
		if !strings.Contains(page, want) {
			t.Errorf("review lacks %q", want)
		}
	}
	w := f.do(t, http.MethodPost, review+route.Accept, f.gm, url.Values{formWas: {was}}, true)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "is back at the table") {
		t.Fatalf("accept: %d %s", w.Code, w.Body)
	}
	rows := f.conds(t, f.characterID)
	if got := slugsOf(
		rows,
	); !slices.Equal(
		got,
		[]string{"Blessed", "Haste", "Spark", "frightened", "poisoned"},
	) {
		t.Errorf("conditions after: %v", got)
	}
	byID := map[int64]sqlc.Condition{}
	for _, r := range rows {
		byID[r.ID] = r
	}
	if _, ok := byID[prone.ID]; ok {
		t.Error("prone, ended at home, is still at the table")
	}
	if _, ok := byID[meanwhile.ID]; !ok || byID[conc.ID].ID == 0 ||
		byID[blessed.ID].HeldBy.Int64 != conc.ID {
		t.Errorf("rows kept: %+v", rows)
	}
	for _, r := range rows {
		if r.Note == "Spark" && r.HeldBy.Int64 != conc.ID {
			t.Errorf("Spark held by %d, want the concentration %d", r.HeldBy.Int64, conc.ID)
		}
		if r.Note == "Spark" && r.AppliedBy.Valid {
			t.Errorf("a row from a file must not name who applied it: %+v", r)
		}
	}
	presets := f.presets(t)
	if presets["Shield"].Slug != "home-side" || presets["Fresh"].Name == "" ||
		presets["Old"].Name != "" {
		t.Errorf("presets %+v", presets)
	}
	if presets["Both"].Slug != "home-side" {
		t.Errorf("a conflict defaults to the home's side: %+v", presets["Both"])
	}
}

// Ending the concentration at home ends the effect it holds on another character
// at the table, and that character's page is told.
func TestBringBackEndedConcentrationReachesHeldOwner(t *testing.T) {
	t.Parallel()
	f := newEffectFix(t)
	conc := f.concentrating(t, f.characterID, 0)
	own := f.ownEffect(t, f.characterID, "Blessed", conc.ID)
	f.ownEffect(t, f.bram.ID, shieldOfFaith, conc.ID)
	base := f.shown(t, f.bram.ID).ArmorClass() - 2
	rec := f.takeOut(t)

	zip := f.bringBackEffects(
		t,
		rec,
		nil,
		map[int64]int64{11: conc.ID, 12: own.ID},
		nil,
		nil,
	)
	was, review := f.uploadAndReview(t, zip)
	page := f.do(t, http.MethodGet, review, f.gm, nil, false).Body.String()
	if !strings.Contains(page, "Ended: concentration (Haste), with what it holds at the table") {
		t.Errorf("the review does not say what ending the concentration takes: %s", page)
	}
	wait := watchSheets(t, f, f.bram.ID)
	if w := f.do(
		t,
		http.MethodPost,
		review+route.Accept,
		f.gm,
		url.Values{formWas: {was}},
		true,
	); w.Code != http.StatusOK {
		t.Fatalf("accept: %d %s", w.Code, w.Body)
	}
	if rows := f.conds(t, f.characterID); len(rows) != 0 {
		t.Errorf("Alice keeps %+v", rows)
	}
	if rows := f.conds(t, f.bram.ID); len(rows) != 0 {
		t.Errorf("Bram keeps %+v", rows)
	}
	if got := f.shown(t, f.bram.ID).ArmorClass(); got != base {
		t.Errorf("Bram's AC %d, want %d", got, base)
	}
	wait()
}

// A file of a format before conditions says nothing about them: the table keeps its own.
func TestBringBackEffectsOlderFormat(t *testing.T) {
	t.Parallel()
	f := newEffectFix(t)
	conc := f.concentrating(t, f.characterID, 0)
	f.preset(t, "Shield", "custom")
	rec := f.takeOut(t)
	zip := f.bringBackEffects(t, rec, nil, nil, nil, func(th *export.TakeHome) {
		th.Manifest.Format = 2
	})
	was, review := f.uploadAndReview(t, zip)
	file, _ := f.waitingFile(t)
	rv, err := f.app.reviewBringBack(t.Context(), f.q(), file, func(string) string { return "" })
	if err != nil {
		t.Fatal(err)
	}
	for _, g := range rv.plan.Groups {
		if g.Key == groupConditions || g.Key == groupPresets {
			t.Errorf("an older file got the group %q", g.Key)
		}
	}
	if w := f.do(
		t,
		http.MethodPost,
		review+route.Accept,
		f.gm,
		url.Values{formWas: {was}},
		true,
	); w.Code != http.StatusOK {
		t.Fatalf("accept: %d %s", w.Code, w.Body)
	}
	if rows := f.conds(t, f.characterID); len(rows) != 1 || rows[0].ID != conc.ID {
		t.Errorf("conditions %+v, want the concentration kept", rows)
	}
	if _, ok := f.presets(t)["Shield"]; !ok {
		t.Error("the preset was deleted by a file that holds none")
	}
}

// The GM's pick on a conflicting preset: the table's side keeps the table's.
func TestBringBackPresetPickTable(t *testing.T) {
	t.Parallel()
	f := newEffectFix(t)
	f.preset(t, "Shield", "custom")
	rec := f.takeOut(t)
	f.preset(t, "Shield", "table-side")
	zip := f.bringBackEffects(
		t,
		rec,
		nil,
		nil,
		[]export.TakeHomePreset{{Name: "Shield", Slug: "home-side", Mods: json.RawMessage(acMods)}},
		nil,
	)
	was, review := f.uploadAndReview(t, zip)
	pick := url.Values{formWas: {was}, views.PickParam(groupPresets): {sideTable}}
	if w := f.do(
		t,
		http.MethodPost,
		review+route.Accept,
		f.gm,
		pick,
		true,
	); w.Code != http.StatusOK {
		t.Fatalf("accept: %d %s", w.Code, w.Body)
	}
	if got := f.presets(t)["Shield"].Slug; got != "table-side" {
		t.Errorf("Shield is %q, want the table's", got)
	}
}

// Exhaustion raised on both sides is one row: the GM's pick decides its level.
func TestBringBackConditionPick(t *testing.T) {
	t.Parallel()
	for pick, want := range map[string]string{"": "2", sideTable: "3"} {
		t.Run("pick "+cmp.Or(pick, "home"), func(t *testing.T) {
			t.Parallel()
			f := newEffectFix(t)
			rec := f.takeOut(t)
			f.row(t, sqlc.CreateConditionParams{
				CharacterID: core.NullID(f.characterID),
				Slug:        "exhaustion",
				Note:        "3",
			})
			zip := f.bringBackEffects(
				t,
				rec,
				[]export.TakeHomeCondition{fileCond(20, "exhaustion", "2", 0)},
				nil,
				nil,
				nil,
			)
			was, review := f.uploadAndReview(t, zip)
			form := url.Values{formWas: {was}, views.PickParam(groupConditions): {pick}}
			if w := f.do(
				t,
				http.MethodPost,
				review+route.Accept,
				f.gm,
				form,
				true,
			); w.Code != http.StatusOK {
				t.Fatalf("accept: %d %s", w.Code, w.Body)
			}
			if rows := f.conds(t, f.characterID); len(rows) != 1 || rows[0].Note != want {
				t.Errorf("conditions %+v, want one exhaustion at %s", rows, want)
			}
		})
	}
}

// What the table could not keep is refused at the door, and nothing waits.
func TestBringBackEffectsRefusals(t *testing.T) {
	t.Parallel()
	bad := func(mods string) []export.TakeHomeCondition {
		c := fileCond(11, "custom", "Odd", 0)
		c.Mods = json.RawMessage(mods)
		return []export.TakeHomeCondition{c}
	}
	tests := []struct {
		name    string
		conds   []export.TakeHomeCondition
		presets []export.TakeHomePreset
		want    string
	}{
		{
			"a change to nothing",
			bad(`[{"target":"bogus","value":1,"note":"x"}]`),
			nil,
			"cannot change",
		},
		{"a zero change", bad(`[{"target":"ac","value":0,"note":"x"}]`), nil, "non-zero"},
		{
			"too many changes",
			bad(
				"[" + strings.Repeat(
					`{"target":"ac","value":1,"note":"x"},`,
					10,
				) + `{"target":"ac","value":1,"note":"x"}]`,
			),
			nil,
			"at most",
		},
		{
			"a field of a newer app",
			bad(`[{"target":"ac","value":1,"note":"x","later":1}]`),
			nil,
			"newer player app",
		},
		{"mods that are no list", bad(`{"target":"ac"}`), nil, "not valid"},
		{"no slug", []export.TakeHomeCondition{fileCond(11, "", "Odd", 0)}, nil, "not valid"},
		{
			"a note too long",
			[]export.TakeHomeCondition{fileCond(11, "custom", strings.Repeat("n", 201), 0)},
			nil,
			"not valid",
		},
		{"a bad end", []export.TakeHomeCondition{func() export.TakeHomeCondition {
			c := fileCond(11, "custom", "Odd", 0)
			c.EndsOn = "weekly"
			return c
		}()}, nil, "not valid"},
		{
			"a holder the file lacks",
			[]export.TakeHomeCondition{fileCond(11, "custom", "Odd", 99)},
			nil,
			"held by a row",
		},
		{
			"a preset with mods that fail",
			nil,
			[]export.TakeHomePreset{
				{
					Name: "P",
					Slug: "custom",
					Mods: json.RawMessage(`[{"target":"bogus","value":1,"note":"x"}]`),
				},
			},
			"cannot change",
		},
		{
			"a preset without a name",
			nil,
			[]export.TakeHomePreset{{Slug: "custom", Mods: json.RawMessage(noMods)}},
			"not valid",
		},
		{
			"rounds past the limit",
			nil,
			[]export.TakeHomePreset{
				{Name: "P", Slug: "custom", Rounds: 1001, Mods: json.RawMessage(noMods)},
			},
			"not valid",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			f := newEffectFix(t)
			rec := f.takeOut(t)
			w := f.uploadBringBack(
				t,
				f.bringBackEffects(t, rec, tt.conds, nil, tt.presets, nil),
				f.gm,
			)
			if w.Code != http.StatusUnprocessableEntity ||
				!strings.Contains(w.Body.String(), tt.want) {
				t.Errorf("status %d, want 422 with %q: %s", w.Code, tt.want, w.Body)
			}
			if len(f.app.homeFiles.list()) != 0 || f.fileCount(t) != 0 {
				t.Error("a refused file was kept")
			}
		})
	}
}

// The review's stamp covers the character's conditions: one added meanwhile makes it stale.
func TestBringBackEffectsStale(t *testing.T) {
	t.Parallel()
	f := newEffectFix(t)
	rec := f.takeOut(t)
	was, review := f.uploadAndReview(t, f.bringBackEffects(t, rec, nil, nil, nil, nil))
	f.row(t, sqlc.CreateConditionParams{CharacterID: core.NullID(f.characterID), Slug: "prone"})
	w := f.do(t, http.MethodPost, review+route.Accept, f.gm, url.Values{formWas: {was}}, true)
	if w.Code != http.StatusOK ||
		!strings.Contains(w.Body.String(), "changed at the table meanwhile") {
		t.Errorf("accept of a stale review: %d %s", w.Code, w.Body)
	}
	if len(f.app.homeFiles.list()) != 1 {
		t.Error("a stale accept dropped the file")
	}
}

// homeEffects are a concentration with an effect it holds and a plain row, and a preset,
// as a take-home file carries them (table ids).
func homeEffects(th *export.TakeHome) {
	round := int64(5)
	th.Conditions = []export.TakeHomeCondition{
		fileCond(31, slugConcentration, "Haste", 0),
		{
			ID: 32, Slug: "custom", Note: "Blessed", HeldBy: 31, ExpiresRound: &round,
			EndsOn: enum.EffectEndShortRest, Mods: json.RawMessage(acMods),
		},
		fileCond(33, "prone", "", 0),
	}
	th.Presets = []export.TakeHomePreset{
		{Name: "Shield", Slug: "custom", Rounds: 10, Mods: json.RawMessage(acMods)},
	}
}

// checkHeld checks the three rows of [homeEffects] as written for a character, and
// returns them by note or slug.
func checkHeld(t *testing.T, rows []sqlc.Condition) map[string]sqlc.Condition {
	t.Helper()
	by := map[string]sqlc.Condition{}
	for _, r := range rows {
		by[cmp.Or(r.Note, r.Slug)] = r
	}
	conc, blessed := by["Haste"], by["Blessed"]
	if len(rows) != 3 || conc.ID == 0 || conc.HeldBy.Valid || blessed.HeldBy.Int64 != conc.ID ||
		blessed.ExpiresRound.Int64 != 5 || !blessed.ExpiresRound.Valid ||
		blessed.EndsOn != enum.EffectEndShortRest || blessed.ModsJson != acMods ||
		by["prone"].ExpiresRound.Valid || by["prone"].ModsJson != noMods {
		t.Errorf("rows %+v", rows)
	}
	return by
}

// TestHomeEffects: a take-home file brings the conditions and presets home, the bring-back
// file carries them back with the id maps, and a home copy gets its own.
func TestHomeEffects(t *testing.T) {
	t.Parallel()
	e := newPlayerEnv(t)
	ctx := t.Context()
	q := e.q()
	w := e.importRequest(t, sampleTakeHome(t, homeEffects), "", nil)
	if w.Code != http.StatusNoContent {
		t.Fatalf("import: %d %s", w.Code, w.Body)
	}
	sess, err := e.mgr.Resolve(ctx, homeCookie(w).Value)
	if err != nil {
		t.Fatal(err)
	}
	id := sess.CharacterID.Int64
	ch, err := q.GetCharacter(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	rows, err := q.ListConditionsByCharacter(ctx, core.NullID(id))
	if err != nil {
		t.Fatal(err)
	}
	by := checkHeld(t, rows)
	presets, _ := q.ListEffectPresets(
		ctx,
		sqlc.ListEffectPresetsParams{CampaignID: ch.CampaignID, Owner: core.NullID(id)},
	)
	if len(presets) != 1 || presets[0].Name != "Shield" || presets[0].Rounds != 10 ||
		presets[0].ModsJson != acMods {
		t.Errorf("presets %+v", presets)
	}

	// The bring-back file: home ids, mapped to the table's.
	file, _ := e.homeFileOf(t, id, export.KindBringBack)
	if len(file.Conditions) != 3 || len(file.Presets) != 1 || len(file.Maps.Conditions) != 3 {
		t.Fatalf("bring-back %+v maps %+v", file.TakeHome, file.Maps)
	}
	table := map[string]int64{"Haste": 31, "Blessed": 32, "prone": 33}
	for name, row := range by {
		if file.Maps.Conditions[row.ID] != table[name] {
			t.Errorf(
				"%s: home %d maps to %d, want %d",
				name,
				row.ID,
				file.Maps.Conditions[row.ID],
				table[name],
			)
		}
	}
	for _, c := range file.Conditions {
		if c.Note == "Blessed" && c.HeldBy != by["Haste"].ID {
			t.Errorf(
				"Blessed is held by %d, want the home concentration %d",
				c.HeldBy,
				by["Haste"].ID,
			)
		}
	}

	// A copy has rows of its own, held by its own concentration.
	if w := e.postPlayer(
		t,
		route.Path(route.AtHomeMakeCopy, id),
		nil,
	); w.Code != http.StatusNoContent {
		t.Fatalf("copy: %d %s", w.Code, w.Body)
	}
	cp := e.homeCharacterByName(t, "Aria (copy)")
	copyRows, _ := q.ListConditionsByCharacter(ctx, core.NullID(cp.ID))
	copied := checkHeld(t, copyRows)
	if copied["Haste"].ID == by["Haste"].ID {
		t.Error("the copy shares the original's rows")
	}
	if cps, _ := q.ListEffectPresets(
		ctx,
		sqlc.ListEffectPresetsParams{CampaignID: cp.CampaignID, Owner: core.NullID(cp.ID)},
	); len(cps) != 1 || cps[0].Name != "Shield" {
		t.Errorf("the copy's presets %+v", cps)
	}
	if got, _ := q.ListEffectPresets(
		ctx,
		sqlc.ListEffectPresetsParams{CampaignID: ch.CampaignID, Owner: core.NullID(cp.ID)},
	); len(got) != 0 {
		t.Errorf("the copy's presets leaked into the original's campaign: %+v", got)
	}
}

// A new character's file brings its conditions and presets to the table.
func TestNewCharacterEffects(t *testing.T) {
	t.Parallel()
	e := newTestEnv(t)
	ctx := t.Context()
	gm := e.token(t, enum.RoleAdmin)
	add := route.Path(route.CampaignNewCharacter, e.campaignID)
	zip := e.newCharacterZip(t, func(th *export.TakeHome) {
		homeEffects(th)
		th.Conditions = append(th.Conditions, fileCond(34, "custom", "Orphan", 99)) // refused below
	})
	if w := e.doFile(
		t, add, gm, nil, formFile, "x.zip", string(zip),
	); w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("a row held by nothing: %d %s", w.Code, w.Body)
	}

	// A hand-made second prone row is left out, as the review says.
	zip = e.newCharacterZip(t, func(th *export.TakeHome) {
		homeEffects(th)
		th.Conditions = append(th.Conditions, fileCond(35, "prone", "", 0))
	})
	if w := e.doFile(
		t,
		add,
		gm,
		nil,
		formFile,
		"x.zip",
		string(zip),
	); w.Code != http.StatusSeeOther {
		t.Fatalf("upload: %d %s", w.Code, w.Body)
	}
	f := e.app.homeFiles.list()[0]
	review := route.Path(route.CampaignHomeFile, e.campaignID, f.id)
	page := e.do(t, http.MethodGet, review, gm, nil, false).Body.String()
	for _, want := range []string{
		"Added: concentration (Haste)", "Added: Blessed", "Added: prone", "New: Shield",
	} {
		if !strings.Contains(page, want) {
			t.Errorf("review lacks %q", want)
		}
	}
	rv, err := e.app.reviewHomeFile(ctx, e.q(), f, func(string) string { return "" })
	if err != nil {
		t.Fatal(err)
	}
	if w := e.do(
		t, http.MethodPost, review+route.Accept, gm, url.Values{formWas: {rv.was}}, true,
	); w.Code != http.StatusOK {
		t.Fatalf("add: %d %s", w.Code, w.Body)
	}
	chars, _ := e.q().ListCharactersByCampaign(ctx, e.campaignID)
	var bryn sqlc.Character
	for _, c := range chars {
		if c.Name == "Bryn" {
			bryn = c
		}
	}
	rows, _ := e.q().ListConditionsByCharacter(ctx, core.NullID(bryn.ID))
	checkHeld(t, rows)
	presets, _ := e.q().ListEffectPresets(
		ctx,
		sqlc.ListEffectPresetsParams{CampaignID: e.campaignID, Owner: core.NullID(bryn.ID)},
	)
	if len(presets) != 1 || presets[0].Name != "Shield" {
		t.Errorf("presets %+v", presets)
	}
	// The GM's own presets (no owner) are not touched.
	if gms, _ := e.q().ListEffectPresets(
		ctx,
		sqlc.ListEffectPresetsParams{CampaignID: e.campaignID},
	); len(gms) != 0 {
		t.Errorf("the GM's presets %+v", gms)
	}
}
