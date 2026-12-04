package web

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math/rand/v2"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/gin-gonic/gin"

	"gm-session-manager/internal/db/sqlc"
	"gm-session-manager/internal/enum"
	"gm-session-manager/internal/hub"
	"gm-session-manager/internal/perm"
	"gm-session-manager/internal/route"
	"gm-session-manager/internal/web/core"
	"gm-session-manager/internal/web/views"
)

func (a *App) combatPage(c *gin.Context) error {
	id, ok := a.IDParam(c, "campaign")
	if !ok {
		return nil
	}
	w, camp, ok := a.CampaignAccess(c, id)
	if !ok {
		return nil
	}
	l := a.Layout(w, "Combat", views.NavCombat, &camp, true)
	ctx := c.Request.Context()
	v := views.CombatView{CampaignID: id, IsGM: w.IsGM()}
	var err error
	want, _ := strconv.ParseInt(c.Query("encounter"), 10, 64)
	if !w.IsGM() {
		v.Want = want
		if v.Encounters, v.Current, err = a.playerCombat(ctx, w.Viewer, id, want); err != nil {
			return err
		}
		a.Render(c, http.StatusOK, views.CombatPage(l, v))
		return nil
	}

	if v.Encounters, err = a.Store.ListEncountersByCampaign(ctx, id); err != nil {
		return err
	}
	for _, e := range v.Encounters {
		// The list is ordered active first, so the default is the live fight.
		if e.ID == want || (want == 0 && v.Current == nil) {
			ev, err := a.encounterView(ctx, w.Viewer, e)
			if err != nil {
				return err
			}
			v.Current = &ev
		}
	}
	a.Render(c, http.StatusOK, views.CombatPage(l, v))
	return nil
}

func (a *App) createEncounter(c *gin.Context) error {
	id, ok := a.IDParam(c, "campaign")
	if !ok {
		return nil
	}
	var form nameForm
	if !a.BindForm(c, &form) {
		return nil
	}
	// A stale tab of a deleted campaign gets a 404, not a foreign key 500.
	if _, err := a.Store.GetCampaign(c.Request.Context(), id); err != nil {
		return err
	}
	enc, err := a.Store.CreateEncounter(
		c.Request.Context(),
		sqlc.CreateEncounterParams{CampaignID: id, Name: strings.TrimSpace(form.Name)},
	)
	if err != nil {
		return err
	}
	a.Hub.Publish(id, hub.Topic{Kind: hub.TopicEncounter, ID: enc.ID})
	c.Redirect(
		http.StatusSeeOther,
		fmt.Sprintf("%s?encounter=%d", route.Path(route.CampaignCombat, id), enc.ID),
	)
	return nil
}

func (a *App) encounterParam(c *gin.Context) (sqlc.Encounter, bool) {
	id, ok := a.IDParam(c, "encounter")
	if !ok {
		return sqlc.Encounter{}, false
	}
	enc, err := a.Store.GetEncounter(c.Request.Context(), id)
	return enc, a.Found(c, err)
}

func (a *App) encounterChanged(c *gin.Context, enc sqlc.Encounter, extra ...hub.Topic) {
	a.encounterNotice(c, enc, "", extra...)
}

func (a *App) encounterNotice(c *gin.Context, enc sqlc.Encounter, msg string, extra ...hub.Topic) {
	a.ChangedNotice(
		c,
		enc.CampaignID,
		msg,
		append([]hub.Topic{{Kind: hub.TopicEncounter, ID: enc.ID}}, extra...)...)
}

// addCombatantForm is the add form's options; count applies to monsters.
type addCombatantForm struct {
	Count     int  `form:"count"      validate:"omitempty,min=1,max=20"`
	HPVisible bool `form:"hp_visible"`
}

// addCombatant adds a PC, an NPC entity, or one or more compendium monsters.
func (a *App) addCombatant(c *gin.Context) error {
	enc, ok := a.encounterParam(c)
	if !ok {
		return nil
	}
	refID, ok := core.FormInt(c, "id")
	if !ok {
		a.Fail(c, http.StatusUnprocessableEntity, "Choose who to add.")
		return nil
	}
	var form addCombatantForm
	if !a.BindForm(c, &form) {
		return nil
	}
	ctx := c.Request.Context()
	p := sqlc.CreateCombatantParams{EncounterID: enc.ID, Ac: 10, HpVisible: form.HPVisible}
	count := 1
	switch c.PostForm("kind") {
	case views.KindPC:
		ch, err := a.Store.GetCharacter(ctx, refID)
		if !a.Found(c, err) || !a.sameCampaign(c, ch.CampaignID, enc.CampaignID) {
			return nil
		}
		ac, err := sheetArmorClass(ch.SheetJson)
		if err != nil {
			return err
		}
		p.CharacterID, p.Name, p.Ac = core.NullID(ch.ID), ch.Name, int64(ac)
	case views.KindEntity:
		e, err := a.Store.GetEntity(ctx, refID)
		if !a.Found(c, err) || !a.sameCampaign(c, e.CampaignID, enc.CampaignID) {
			return nil
		}
		p.EntityID, p.Name = core.NullID(e.ID), e.Name
		if e.CompendiumRef.Valid {
			if err := a.monsterStats(ctx, e.CompendiumRef.Int64, &p); err != nil {
				return err
			}
			p.Name = e.Name
		}
	case views.KindMonster:
		if err := a.monsterStats(ctx, refID, &p); errors.Is(err, sql.ErrNoRows) {
			a.Fail(c, http.StatusNotFound, "No such monster.")
			return nil
		} else if err != nil {
			return err
		}
		count = max(form.Count, 1)
	default:
		a.Fail(c, http.StatusUnprocessableEntity, "Unknown combatant kind.")
		return nil
	}
	base := p.Name
	err := a.Store.InTx(ctx, func(q *sqlc.Queries) error {
		for range count {
			if p.MonsterRef.Valid && !p.EntityID.Valid {
				var err error
				if p.Name, err = uniqueName(ctx, q, enc.ID, base); err != nil {
					return err
				}
			}
			if _, err := q.CreateCombatant(ctx, p); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	a.encounterChanged(c, enc)
	return nil
}

func (a *App) sameCampaign(c *gin.Context, got, want int64) bool {
	if got != want {
		a.Fail(c, http.StatusUnprocessableEntity, "That belongs to another campaign.")
		return false
	}
	return true
}

// uniqueName numbers repeated monsters: Goblin, Goblin 2, Goblin 3.
func uniqueName(
	ctx context.Context,
	q *sqlc.Queries,
	encounterID int64,
	name string,
) (string, error) {
	rows, err := q.ListCombatants(ctx, encounterID)
	if err != nil {
		return "", err
	}
	taken := func(n string) bool {
		return slices.ContainsFunc(rows, func(r sqlc.ListCombatantsRow) bool { return r.Name == n })
	}
	if !taken(name) {
		return name, nil
	}
	for i := 2; ; i++ {
		if n := fmt.Sprintf("%s %d", name, i); !taken(n) {
			return n, nil
		}
	}
}

// stepTurn moves the turn from index i by dir (1 or -1), past combatants out
// of the fight and those gone matches (nil for none), wrapping into the next
// or previous round. It returns the new index and round and the names it
// skipped. From i = -1 it finds the first turn of a fight.
func stepTurn(
	rows []sqlc.ListCombatantsRow,
	i int,
	round int64,
	dir int,
	gone func(sqlc.ListCombatantsRow) bool,
) (int, int64, []string, error) {
	var skipped []string
	for range rows {
		i += dir
		switch {
		case i >= len(rows):
			i, round = 0, round+1
		case i < 0:
			i, round = len(rows)-1, round-1
		}
		if round < 1 {
			return 0, 0, nil, core.NewUserError(errors.New("this is the first turn"))
		}
		r := rows[i] //nolint:gosec // the switch above wraps i into range
		if (gone == nil || !gone(r)) && !outOfFight(r, pcSheet(r)) {
			return i, round, skipped, nil
		}
		skipped = append(skipped, r.Name)
	}
	return 0, 0, nil, core.NewUserError(errors.New("everyone is out of the fight"))
}

// passTurn hands the turn on before the combatants that gone matches are
// deleted, so removing the active one neither restarts the order (the foreign
// key would null it) nor skips anyone still in the fight. Passing the last one's turn starts the
// next round, as Next does; with nobody left in the fight, nobody is active.
func passTurn(
	ctx context.Context,
	q *sqlc.Queries,
	encounterID int64,
	gone func(sqlc.ListCombatantsRow) bool,
) error {
	enc, err := q.GetEncounter(ctx, encounterID)
	if err != nil || enc.Status != enum.EncounterActive || !enc.ActiveCombatantID.Valid {
		return err
	}
	rows, err := q.ListCombatants(ctx, encounterID)
	if err != nil {
		return err
	}
	i := slices.IndexFunc(
		rows,
		func(r sqlc.ListCombatantsRow) bool { return r.ID == enc.ActiveCombatantID.Int64 },
	)
	if i < 0 || !gone(rows[i]) {
		return nil
	}
	next := sqlc.UpdateEncounterStateParams{ID: enc.ID, Status: enc.Status, Round: enc.Round}
	// Forward, [stepTurn]'s only error is "everyone is out of the fight".
	if j, round, _, err := stepTurn(rows, i, enc.Round, 1, gone); err == nil {
		next.ActiveCombatantID, next.Round = core.NullID(rows[j].ID), round
	}
	return q.UpdateEncounterState(ctx, next)
}

// encounterAction runs start, roll, next, prev, end and delete.
func (a *App) encounterAction(c *gin.Context) error {
	enc, ok := a.encounterParam(c)
	if !ok {
		return nil
	}
	ctx := c.Request.Context()
	if c.Param("action") == "delete" {
		err := a.Store.InTx(ctx, func(q *sqlc.Queries) error {
			conds, err := q.ListConditionsByEncounter(ctx, enc.ID)
			if err != nil {
				return err
			}
			// Only the combatants' own rows go with it; a PC's are its character's.
			own := slices.DeleteFunc(
				conds,
				func(c sqlc.Condition) bool { return !c.CombatantID.Valid },
			)
			if err := core.NoteHeld(ctx, q, concentrationIDs(own)...); err != nil {
				return err
			}
			return q.DeleteEncounter(ctx, enc.ID)
		})
		if err != nil {
			return err
		}
		a.Publish(c, enc.CampaignID, hub.Topic{Kind: hub.TopicEncounter, ID: enc.ID})
		core.Redirect(c, route.Path(route.CampaignCombat, enc.CampaignID))
		return nil
	}
	err := a.Store.InTx(ctx, func(q *sqlc.Queries) error {
		// Re-read inside the transaction, so turns sent from two devices
		// at once both count.
		enc, err := q.GetEncounter(ctx, enc.ID)
		if err != nil {
			return err
		}
		rows, err := q.ListCombatants(ctx, enc.ID)
		if err != nil {
			return err
		}
		next := sqlc.UpdateEncounterStateParams{
			ID:                enc.ID,
			Status:            enc.Status,
			Round:             enc.Round,
			ActiveCombatantID: enc.ActiveCombatantID,
		}
		needInitiative := func() error {
			if slices.ContainsFunc(
				rows,
				func(r sqlc.ListCombatantsRow) bool { return !r.Initiative.Valid },
			) {
				return core.NewUserError(errors.New("set everyone's initiative first"))
			}
			return nil
		}
		switch action := c.Param("action"); action {
		case "start": // from preparing, or again after ending
			if enc.Status == enum.EncounterActive {
				return core.NewUserError(errors.New("the encounter is already running"))
			}
			if len(rows) == 0 {
				return core.NewUserError(errors.New("add combatants first"))
			}
			if err := needInitiative(); err != nil {
				return err
			}
			// The first turn passes over anyone already out, as Next does.
			first, _, _, err := stepTurn(rows, -1, 1, 1, nil)
			if err != nil {
				return err
			}
			next.Status = enum.EncounterActive
			next.Round = 1
			next.ActiveCombatantID = core.NullID(rows[first].ID)
		case "roll":
			// Monsters and NPCs only: players say their own rolls.
			for _, r := range rows {
				if r.CharacterID.Valid || r.Initiative.Valid {
					continue
				}
				if err := q.SetCombatantInitiative(
					ctx,
					sqlc.SetCombatantInitiativeParams{ID: r.ID, Initiative: rollFor(r, nil)},
				); err != nil {
					return err
				}
			}
		case "next", "prev":
			if enc.Status != enum.EncounterActive || len(rows) == 0 {
				return core.NewUserError(errors.New("the encounter is not running"))
			}
			if err := needInitiative(); err != nil {
				return err
			}
			// The tracker names the turn it showed; a repeated or stale press must not skip one.
			seenActive, hasActive := core.FormInt(c, views.TurnActiveField)
			seenRound, hasRound := core.FormInt(c, views.TurnRoundField)
			if hasActive && seenActive != enc.ActiveCombatantID.Int64 ||
				hasRound && seenRound != enc.Round {
				return core.NewUserError(errors.New("the turn already moved on"))
			}
			i := slices.IndexFunc(
				rows,
				func(r sqlc.ListCombatantsRow) bool { return r.ID == enc.ActiveCombatantID.Int64 },
			)
			dir := 1
			if action == "prev" {
				dir = -1
			}
			// The turn card names whom this skipped (turnSkipped).
			if i, next.Round, _, err = stepTurn(rows, i, enc.Round, dir, nil); err != nil {
				return err
			}
			next.ActiveCombatantID = core.NullID(rows[i].ID)
			// Timed effects end at the start of their creature's turn; going back
			// does not restore them.
			if action == "next" {
				expire := sqlc.ExpireTurnConditionsParams{
					Round:       sql.NullInt64{Int64: next.Round, Valid: true},
					CombatantID: core.NullID(rows[i].ID),
				}
				// A concentration that runs out takes its held effects with it.
				ending, err := q.ListExpiringConditions(
					ctx,
					sqlc.ListExpiringConditionsParams(expire),
				)
				if err != nil {
					return err
				}
				if err := core.NoteHeld(ctx, q, ending...); err != nil {
					return err
				}
				if err := q.ExpireTurnConditions(ctx, expire); err != nil {
					return err
				}
			}
		case "end":
			if enc.Status != enum.EncounterActive {
				return core.NewUserError(errors.New("the encounter is not running"))
			}
			next.Status, next.ActiveCombatantID = enum.EncounterEnded, sql.NullInt64{}
			// Timed effects do not outlast the fight.
			conds, err := q.ListConditionsByEncounter(ctx, enc.ID)
			if err != nil {
				return err
			}
			timed := slices.DeleteFunc(
				conds,
				func(c sqlc.Condition) bool { return !c.ExpiresRound.Valid },
			)
			if err := core.NoteHeld(ctx, q, concentrationIDs(timed)...); err != nil {
				return err
			}
			if err := q.DeleteRoundConditions(ctx, enc.ID); err != nil {
				return err
			}
		default:
			return core.NewUserError(errors.New("unknown action"))
		}
		return q.UpdateEncounterState(ctx, next)
	})
	if err != nil {
		return err
	}
	a.encounterNotice(c, enc, "", a.pcTopics(ctx, enc.ID)...)
	return nil
}

// pcTopics lists the characters in an encounter, whose sheets show
// conditions that may have expired.
func (a *App) pcTopics(ctx context.Context, encounterID int64) []hub.Topic {
	rows, err := a.Store.ListCombatants(ctx, encounterID)
	if err != nil {
		return nil
	}
	var out []hub.Topic
	for _, r := range rows {
		if r.CharacterID.Valid {
			out = append(out, hub.Topic{Kind: hub.TopicCharacter, ID: r.CharacterID.Int64})
		}
	}
	return out
}

// combatantAction runs initiative, hp, marker, visible, condition and delete.
func (a *App) combatantAction(c *gin.Context) error {
	id, ok := a.IDParam(c, "combatant")
	if !ok {
		return nil
	}
	ctx := c.Request.Context()
	cb, err := a.Store.GetCombatant(ctx, id)
	if err != nil {
		return err
	}
	enc, err := a.Store.GetEncounter(ctx, cb.EncounterID)
	if err != nil {
		return err
	}
	var extra []hub.Topic
	if cb.CharacterID.Valid {
		extra = append(extra, hub.Topic{Kind: hub.TopicCharacter, ID: cb.CharacterID.Int64})
	}

	switch c.Param("action") {
	case "initiative":
		init := sql.NullInt64{}
		if c.PostForm("roll") != "" {
			init, err = a.rollInitiative(ctx, cb)
		} else if n, ok := core.FormInt(c, "initiative"); ok {
			init = sql.NullInt64{Int64: n, Valid: true}
		}
		if err == nil {
			err = a.Store.SetCombatantInitiative(
				ctx,
				sqlc.SetCombatantInitiativeParams{ID: id, Initiative: init},
			)
		}
	case "hp":
		err = a.combatantHP(c, cb)
	case "marker":
		marker := strings.TrimSpace(c.PostForm("marker"))
		if utf8.RuneCountInString(marker) > views.MaxMarker {
			err = core.NewUserError(fmt.Errorf("keep the marker to %d characters", views.MaxMarker))
			break
		}
		err = a.Store.SetCombatantMarker(ctx, sqlc.SetCombatantMarkerParams{ID: id, Marker: marker})
	case "visible":
		err = a.Store.ToggleCombatantHPVisible(ctx, id)
	case "condition":
		err = a.combatantCondition(c, cb, enc)
	case "delete":
		err = a.Store.InTx(ctx, func(q *sqlc.Queries) error {
			if err := passTurn(
				ctx,
				q,
				enc.ID,
				func(r sqlc.ListCombatantsRow) bool { return r.ID == id },
			); err != nil {
				return err
			}
			own, err := q.ListCombatantConditions(ctx, core.NullID(id))
			if err != nil {
				return err
			}
			if err := core.NoteHeld(ctx, q, concentrationIDs(own)...); err != nil {
				return err
			}
			return q.DeleteCombatant(ctx, id)
		})
	default:
		err = core.NewUserError(errors.New("unknown action"))
	}
	if err != nil {
		return err
	}
	a.encounterChanged(c, enc, extra...)
	return nil
}

// rollInitiative rolls d20 plus the combatant's initiative bonus: the one
// roll the app makes, so the GM can set up a fight quickly.
func (a *App) rollInitiative(ctx context.Context, cb sqlc.Combatant) (sql.NullInt64, error) {
	r, err := combatantRow(ctx, a.Store.Queries, cb)
	if err != nil {
		return sql.NullInt64{}, err
	}
	conds, err := a.Store.ListConditionsByEncounter(ctx, cb.EncounterID)
	if err != nil {
		return sql.NullInt64{}, err
	}
	return rollFor(r, conds), nil
}

// rollFor is d20 plus the row's initiative bonus, with its effects: conds
// are the fight's conditions (a PC's from its character).
func rollFor(r sqlc.ListCombatantsRow, conds []sqlc.Condition) sql.NullInt64 {
	roll := rand.IntN(20) + 1 //nolint:gosec // a game die, not a secret
	mod := initiativeMod(r, pcSheetWith(r, rowConditions(r, conds)))
	return sql.NullInt64{Int64: int64(roll + mod), Valid: true}
}

// combatantRow is cb with its character's or statblock's data.
func combatantRow(
	ctx context.Context,
	q *sqlc.Queries,
	cb sqlc.Combatant,
) (sqlc.ListCombatantsRow, error) {
	rows, err := q.ListCombatants(ctx, cb.EncounterID)
	if err != nil {
		return sqlc.ListCombatantsRow{}, err
	}
	i := slices.IndexFunc(rows, func(r sqlc.ListCombatantsRow) bool { return r.ID == cb.ID })
	if i < 0 {
		return sqlc.ListCombatantsRow{}, sql.ErrNoRows
	}
	return rows[i], nil
}

// combatantHP applies damage or healing, or sets HP, temporary HP and a
// monster's max HP. A PC's HP lives on the character, so the same rules as
// the sheet's hp command apply.
func (a *App) combatantHP(c *gin.Context, cb sqlc.Combatant) error {
	ctx := c.Request.Context()
	if c.PostForm("op") == "set" {
		return a.combatantSetHP(c, cb)
	}
	n, ok := core.FormInt(c, "amount")
	if !ok || n < 0 || n > views.MaxHPInput {
		return core.NewUserError(fmt.Errorf("enter an amount from 0 to %d", views.MaxHPInput))
	}
	heal, kind := c.PostForm("op") == "heal", strings.TrimSpace(c.PostForm("type"))
	if cb.CharacterID.Valid {
		ch, err := a.Store.GetCharacter(ctx, cb.CharacterID.Int64)
		if err != nil {
			return err
		}
		line := fmt.Sprintf("hp -%d", n)
		if heal {
			line = fmt.Sprintf("hp +%d", n)
		}
		return a.runLine(
			ctx,
			ch,
			line,
			damageArgs(
				!heal,
				kind,
				c.PostForm("crit") == "true",
			)...) // the player's rules, Petrified included
	}
	if heal {
		return a.updateMonster(ctx, cb.ID, healHP(int(n)))
	}
	// Defenses are read in the damage's transaction, so a condition added meanwhile counts.
	return a.Store.InTx(ctx, func(q *sqlc.Queries) error {
		r, err := combatantRow(ctx, q, cb)
		if err != nil {
			return err
		}
		conds, err := q.ListConditionsByEncounter(ctx, cb.EncounterID)
		if err != nil {
			return err
		}
		conds = slices.DeleteFunc(
			conds,
			func(c sqlc.Condition) bool { return c.CombatantID.Int64 != cb.ID },
		)
		d := combatantDefenses(r, pcSheet(r), conds)
		kind, when, err := damageChoice(kind, d)
		if err != nil {
			return err
		}
		return monsterHP(ctx, q, cb.ID, damageHP(int(n), d, kind, when))
	})
}

// combatantSetHP sets the fields the HP dialog sends: only those the GM
// changed, so a form opened before someone else's change does not undo it.
func (a *App) combatantSetHP(c *gin.Context, cb sqlc.Combatant) error {
	var vals [3]*int
	for i, f := range []struct {
		name, label string
		lo          int
	}{{"hp", "HP", 0}, {"max_hp", "max HP", 1}, {"temp_hp", "temporary HP", 0}} {
		if strings.TrimSpace(c.PostForm(f.name)) == "" {
			continue
		}
		n, ok := core.FormInt(c, f.name)
		if !ok || n < int64(f.lo) || n > views.MaxHPInput {
			return core.NewUserError(
				fmt.Errorf(
					"%s must be a whole number from %d to %d",
					f.label,
					f.lo,
					views.MaxHPInput,
				))

		}
		v := int(n)
		vals[i] = &v
	}
	hp, maxHP, temp := vals[0], vals[1], vals[2]
	if hp == nil && maxHP == nil && temp == nil {
		return core.NewUserError(errors.New("change a value to set"))
	}
	set := setHP(hp, maxHP, temp)
	if cb.CharacterID.Valid {
		if maxHP != nil {
			return core.NewUserError(errors.New("a character's max HP is set on their sheet"))
		}
		return a.changeCharacterHP(c.Request.Context(), cb.CharacterID.Int64, set)
	}
	return a.updateMonster(c.Request.Context(), cb.ID, set)
}

func (a *App) combatantCondition(c *gin.Context, cb sqlc.Combatant, enc sqlc.Encounter) error {
	f, err := bindEffect(c)
	if err != nil {
		return err
	}
	var expires sql.NullInt64
	if f.Rounds > 0 {
		expires = roundsEnd(enc.Round, f.Rounds)
	}
	owner := condOwner{combatantID: cb.ID}
	if cb.CharacterID.Valid {
		owner = condOwner{characterID: cb.CharacterID.Int64}
	}
	return a.addEffect(c.Request.Context(), perm.GM, owner, enc.CampaignID, f, expires)
}
