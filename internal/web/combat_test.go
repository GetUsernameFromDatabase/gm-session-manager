package web

import (
	"database/sql"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"gm-session-manager/internal/db/sqlc"
	"gm-session-manager/internal/enum"
	"gm-session-manager/internal/route"
	"gm-session-manager/internal/web/core"
)

// TestConditionExpiresOnTurn checks a timed condition lasts through its
// rounds and ends as its creature's turn starts, not when the round turns.
func TestConditionExpiresOnTurn(t *testing.T) {
	t.Parallel()
	e := newTestEnv(t)
	ctx := t.Context()
	gm := e.token(t, enum.RoleAdmin)
	enc, _ := e.q().
		CreateEncounter(ctx, sqlc.CreateEncounterParams{CampaignID: e.campaignID, Name: "Ambush"})
	for _, name := range []string{"Ana", "Bo"} {
		ent, _ := e.q().
			CreateEntity(ctx, sqlc.CreateEntityParams{CampaignID: e.campaignID, Kind: "npc", Name: name, FieldsJson: "{}"})
		if w := e.do(
			t,
			http.MethodPost,
			route.Path(route.EncounterCombatants, enc.ID),
			gm,
			url.Values{"kind": {"entity"}, "id": {fmt.Sprint(ent.ID)}},
			true,
		); w.Code != http.StatusOK {
			t.Fatalf("add %s: %d %s", name, w.Code, w.Body)
		}
	}
	rows, _ := e.q().ListCombatants(ctx, enc.ID)
	for i, r := range rows { // Ana goes first
		e.do(
			t,
			http.MethodPost,
			route.Path(route.CombatantAction, r.ID, "initiative"),
			gm,
			url.Values{"initiative": {fmt.Sprint(20 - i)}},
			true,
		)
	}
	bo := rows[1].ID
	e.do(t, http.MethodPost, route.Path(route.EncounterAction, enc.ID, "start"), gm, nil, true)
	if w := e.do(
		t,
		http.MethodPost,
		route.Path(route.CombatantAction, bo, "condition"),
		gm,
		url.Values{"slug": {"prone"}, "rounds": {"1"}},
		true,
	); w.Code != http.StatusOK {
		t.Fatalf("condition: %d %s", w.Code, w.Body)
	}
	// Turns after start: Bo r1, Ana r2, Bo r2.
	for i, want := range []bool{true, true, false} {
		if w := e.do(
			t,
			http.MethodPost,
			route.Path(route.EncounterAction, enc.ID, "next"),
			gm,
			nil,
			true,
		); w.Code != http.StatusOK {
			t.Fatalf("next: %d %s", w.Code, w.Body)
		}
		conds, _ := e.q().ListConditionsByEncounter(ctx, enc.ID)
		if got := len(conds) == 1; got != want {
			t.Fatalf("turn %d: prone present %v, want %v", i+1, got, want)
		}
	}
}

// TestEncounterTransitions checks start and end only move an encounter along
// preparing → active → ended, with a restart from ended.
func TestEncounterTransitions(t *testing.T) {
	t.Parallel()
	e := newTestEnv(t)
	ctx := t.Context()
	gm := e.token(t, enum.RoleAdmin)
	tests := []struct {
		from   enum.EncounterStatus
		action string
		want   enum.EncounterStatus // "" means refused
	}{
		{enum.EncounterPreparing, "start", enum.EncounterActive},
		{enum.EncounterActive, "start", ""},
		{enum.EncounterEnded, "start", enum.EncounterActive},
		{enum.EncounterPreparing, "end", ""},
		{enum.EncounterActive, "end", enum.EncounterEnded},
		{enum.EncounterEnded, "end", ""},
	}
	for _, tt := range tests {
		t.Run(string(tt.from)+" "+tt.action, func(t *testing.T) {
			enc, _ := e.q().
				CreateEncounter(ctx, sqlc.CreateEncounterParams{CampaignID: e.campaignID, Name: "Ambush"})
			ana, _ := e.q().
				CreateCombatant(ctx, sqlc.CreateCombatantParams{EncounterID: enc.ID, Name: "Ana", Initiative: sql.NullInt64{Int64: 12, Valid: true}})
			if err := e.q().
				UpdateEncounterState(ctx, sqlc.UpdateEncounterStateParams{ID: enc.ID, Status: tt.from, Round: 3, ActiveCombatantID: core.NullID(ana.ID)}); err != nil {
				t.Fatal(err)
			}
			w := e.do(
				t,
				http.MethodPost,
				route.Path(route.EncounterAction, enc.ID, tt.action),
				gm,
				nil,
				true,
			)
			got, _ := e.q().GetEncounter(ctx, enc.ID)
			switch {
			case tt.want == "" && (w.Code == http.StatusOK || got.Status != tt.from || got.Round != 3):
				t.Errorf("accepted: %d, now %s round %d", w.Code, got.Status, got.Round)
			case tt.want != "" && got.Status != tt.want:
				t.Errorf("status %s, want %s (%d %s)", got.Status, tt.want, w.Code, w.Body)
			}
		})
	}
}

// TestCombatantNamesFollowSource checks renaming a character or NPC renames
// its combatants, while monsters keep their numbered names.
func TestCombatantNamesFollowSource(t *testing.T) {
	t.Parallel()
	e := newTestEnv(t)
	ctx := t.Context()
	enc, _ := e.q().
		CreateEncounter(ctx, sqlc.CreateEncounterParams{CampaignID: e.campaignID, Name: "Ambush"})
	ch, _ := e.q().GetCharacter(ctx, e.characterID)
	ent, _ := e.q().
		CreateEntity(ctx, sqlc.CreateEntityParams{CampaignID: e.campaignID, Kind: "npc", Name: "Ana", FieldsJson: "{}"})
	for _, p := range []sqlc.CreateCombatantParams{
		{EncounterID: enc.ID, CharacterID: core.NullID(ch.ID), Name: ch.Name},
		{EncounterID: enc.ID, EntityID: core.NullID(ent.ID), Name: ent.Name},
		{EncounterID: enc.ID, Name: "Goblin 2"},
	} {
		if _, err := e.q().CreateCombatant(ctx, p); err != nil {
			t.Fatal(err)
		}
	}
	if err := e.q().
		UpdateCharacter(ctx, sqlc.UpdateCharacterParams{Name: "Renamed PC", Hp: ch.Hp, MaxHp: ch.MaxHp, TempHp: ch.TempHp, SheetJson: ch.SheetJson, ID: ch.ID}); err != nil {
		t.Fatal(err)
	}
	if err := e.q().
		UpdateEntity(ctx, sqlc.UpdateEntityParams{Name: "Renamed NPC", FieldsJson: "{}", ID: ent.ID}); err != nil {
		t.Fatal(err)
	}
	rows, _ := e.q().ListCombatants(ctx, enc.ID)
	got := map[string]bool{}
	for _, r := range rows {
		got[r.Name] = true
	}
	for _, want := range []string{"Renamed PC", "Renamed NPC", "Goblin 2"} {
		if !got[want] {
			t.Errorf("missing %q in %v", want, got)
		}
	}
}

// TestMonsterPortrait: a monster's compendium picture shows in the tracker
// for everyone, since every player may read the compendium.
func TestMonsterPortrait(t *testing.T) {
	t.Parallel()
	e := newTestEnv(t)
	ctx := t.Context()
	const pic = "https://example.com/goblin.png"
	if err := e.upsertEntry(
		ctx,
		sqlc.UpsertCompendiumEntryParams{
			Kind:      "monster",
			Slug:      "goblin",
			Name:      "Goblin",
			SourceKey: "test",
			DataJson:  "{}",
		},
	); err != nil {
		t.Fatal(err)
	}
	m, _ := e.q().
		GetCompendiumEntryBySlug(ctx, sqlc.GetCompendiumEntryBySlugParams{Kind: "monster", Slug: "goblin"})
	if _, err := e.q().
		SetCompendiumImage(ctx, sqlc.SetCompendiumImageParams{ImageUrl: sql.NullString{String: pic, Valid: true}, ID: m.ID}); err != nil {
		t.Fatal(err)
	}
	enc, _ := e.q().
		CreateEncounter(ctx, sqlc.CreateEncounterParams{CampaignID: e.campaignID, Name: "Ambush"})
	for _, p := range []sqlc.CreateCombatantParams{
		{EncounterID: enc.ID, CharacterID: core.NullID(e.characterID), Name: "pc"},
		{EncounterID: enc.ID, MonsterRef: core.NullID(m.ID), Name: "Goblin"},
	} {
		if _, err := e.q().CreateCombatant(ctx, p); err != nil {
			t.Fatal(err)
		}
	}
	if err := e.q().
		UpdateEncounterState(ctx, sqlc.UpdateEncounterStateParams{ID: enc.ID, Status: "active", Round: 1}); err != nil {
		t.Fatal(err)
	}
	combat := route.Path(route.CampaignCombat, e.campaignID)
	for _, role := range []enum.Role{enum.RoleAdmin, enum.RolePlayer} {
		if body := e.do(
			t,
			http.MethodGet,
			combat,
			e.token(t, role),
			nil,
			false,
		).Body.String(); !strings.Contains(
			body,
			pic,
		) {
			t.Errorf("%v: combat misses the monster picture", role)
		}
	}
}

// activeFight starts an encounter of n combatants with distinct initiative
// and walks it to the turn of number turn (1-based). The test character is
// combatant number pc (1-based), or none for 0.
func activeFight(
	t *testing.T,
	e testEnv,
	gm string,
	n, turn, pc int,
) (sqlc.Encounter, []sqlc.ListCombatantsRow) {
	t.Helper()
	ctx := t.Context()
	enc, _ := e.q().
		CreateEncounter(ctx, sqlc.CreateEncounterParams{CampaignID: e.campaignID, Name: "Ambush"})
	for i := range n {
		p := sqlc.CreateCombatantParams{
			EncounterID: enc.ID,
			Name:        fmt.Sprint("C", i+1),
			Initiative:  sql.NullInt64{Int64: int64(100 - i), Valid: true},
		}
		if i+1 == pc {
			p.CharacterID = core.NullID(e.characterID)
		}
		if _, err := e.q().CreateCombatant(ctx, p); err != nil {
			t.Fatal(err)
		}
	}
	e.do(t, http.MethodPost, route.Path(route.EncounterAction, enc.ID, "start"), gm, nil, true)
	for range turn - 1 {
		e.do(t, http.MethodPost, route.Path(route.EncounterAction, enc.ID, "next"), gm, nil, true)
	}
	rows, _ := e.q().ListCombatants(ctx, enc.ID)
	return enc, rows
}

// TestDeleteActiveCombatant checks removing the combatant whose turn it is
// hands the turn to the next one, in the same round.
func TestDeleteActiveCombatant(t *testing.T) {
	t.Parallel()
	e := newTestEnv(t)
	ctx := t.Context()
	gm := e.token(t, enum.RoleAdmin)
	enc, rows := activeFight(t, e, gm, 6, 4, 0)
	e.do(t, http.MethodPost, route.Path(route.CombatantAction, rows[3].ID, "delete"), gm, nil, true)
	got, _ := e.q().GetEncounter(ctx, enc.ID)
	if got.ActiveCombatantID.Int64 != rows[4].ID || got.Round != 1 {
		t.Fatalf(
			"after delete: active %d round %d, want %d round 1",
			got.ActiveCombatantID.Int64,
			got.Round,
			rows[4].ID,
		)
	}
	e.do(t, http.MethodPost, route.Path(route.EncounterAction, enc.ID, "next"), gm, nil, true)
	got, _ = e.q().GetEncounter(ctx, enc.ID)
	if got.ActiveCombatantID.Int64 != rows[5].ID || got.Round != 1 {
		t.Errorf(
			"next: active %d round %d, want %d round 1",
			got.ActiveCombatantID.Int64,
			got.Round,
			rows[5].ID,
		)
	}
}

// TestDeleteActiveCombatantSkipsOut checks the turn passes over a combatant
// out of the fight, as Next does.
func TestDeleteActiveCombatantSkipsOut(t *testing.T) {
	t.Parallel()
	e := newTestEnv(t)
	gm := e.token(t, enum.RoleAdmin)
	enc, rows := activeFight(t, e, gm, 4, 2, 0)
	if err := e.q().
		SetCombatantHP(t.Context(), sqlc.SetCombatantHPParams{ID: rows[2].ID, Hp: 0, MaxHp: 7}); err != nil {
		t.Fatal(err)
	}
	e.do(t, http.MethodPost, route.Path(route.CombatantAction, rows[1].ID, "delete"), gm, nil, true)
	got, _ := e.q().GetEncounter(t.Context(), enc.ID)
	if got.ActiveCombatantID.Int64 != rows[3].ID || got.Round != 1 {
		t.Errorf(
			"active %d round %d, want %d round 1",
			got.ActiveCombatantID.Int64,
			got.Round,
			rows[3].ID,
		)
	}
}

// TestDeleteActiveCombatantLast checks the last one's turn wraps to the
// first of the next round.
func TestDeleteActiveCombatantLast(t *testing.T) {
	t.Parallel()
	e := newTestEnv(t)
	gm := e.token(t, enum.RoleAdmin)
	enc, rows := activeFight(t, e, gm, 3, 3, 0)
	e.do(t, http.MethodPost, route.Path(route.CombatantAction, rows[2].ID, "delete"), gm, nil, true)
	got, _ := e.q().GetEncounter(t.Context(), enc.ID)
	if got.ActiveCombatantID.Int64 != rows[0].ID || got.Round != 2 {
		t.Errorf(
			"active %d round %d, want %d round 2",
			got.ActiveCombatantID.Int64,
			got.Round,
			rows[0].ID,
		)
	}
}

// TestDeleteCharacterActiveCombatant checks deleting the character whose
// turn it is hands the turn on, as deleting the combatant does.
func TestDeleteCharacterActiveCombatant(t *testing.T) {
	t.Parallel()
	e := newTestEnv(t)
	gm := e.token(t, enum.RoleAdmin)
	enc, rows := activeFight(t, e, gm, 3, 2, 2)
	e.do(t, http.MethodPost, route.Path(route.CharacterRemove, e.characterID), gm, nil, true)
	got, _ := e.q().GetEncounter(t.Context(), enc.ID)
	if got.ActiveCombatantID.Int64 != rows[2].ID || got.Round != 1 {
		t.Errorf(
			"active %d round %d, want %d round 1",
			got.ActiveCombatantID.Int64,
			got.Round,
			rows[2].ID,
		)
	}
}

// TestNextTwice checks a repeated Next from a stale tracker does not skip a turn.
func TestNextTwice(t *testing.T) {
	t.Parallel()
	e := newTestEnv(t)
	gm := e.token(t, enum.RoleAdmin)
	enc, rows := activeFight(t, e, gm, 4, 1, 0)
	form := url.Values{"active": {fmt.Sprint(rows[0].ID)}, "round": {"1"}}
	for range 2 {
		e.do(t, http.MethodPost, route.Path(route.EncounterAction, enc.ID, "next"), gm, form, true)
	}
	got, _ := e.q().GetEncounter(t.Context(), enc.ID)
	if got.ActiveCombatantID.Int64 != rows[1].ID {
		t.Errorf("active %d, want %d", got.ActiveCombatantID.Int64, rows[1].ID)
	}
}
