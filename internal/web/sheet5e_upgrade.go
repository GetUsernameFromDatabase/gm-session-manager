package web

import (
	"context"
	"database/sql"
	"errors"
	"slices"

	"gm-session-manager/internal/compendium"
	"gm-session-manager/internal/db"
	"gm-session-manager/internal/db/sqlc"
	"gm-session-manager/internal/dnd5e"
	"gm-session-manager/internal/enum"
	views5e "gm-session-manager/internal/web/views/sheet5e"
)

// UpgradeSheets catches saved sheets up with what the app has learned since
// ([dnd5e.EffectsVersion]), against their classes', items' and spells'
// compendium entries. It runs at startup, before any client can hold a sheet, and
// after a character file import (only that sheet can be behind then). It
// returns how many sheets changed.
func UpgradeSheets(ctx context.Context, store *db.Store) (int, error) {
	changed := 0
	err := store.InTx(ctx, func(q *sqlc.Queries) error {
		rows, err := q.ListCharacterSheets(ctx)
		if err != nil {
			return err
		}
		classes := map[string]*dnd5e.ClassInfo{}
		items := map[string]*compendium.ItemData{}
		listed := map[string][]string{}
		for _, row := range rows {
			sheet, err := dnd5e.ParseSheet(row.SheetJson)
			if err != nil || sheet.EffectsVersion >= dnd5e.EffectsVersion {
				continue // an unreadable sheet stays as it is
			}
			touched := false // any catch-up changed this sheet; counted once
			for _, cl := range sheet.Classes {
				info, err := upgradeClass(ctx, q, classes, cl)
				if err != nil {
					return err
				}
				if info != nil && sheet.CatchUpUses(*info) {
					touched = true
				}
			}
			// Versions 2 to 5 predate the schema reset: no sheet the app can
			// hold is older ([checkCharacterFileVersion]). main runs the compendium
			// import first, so the steps below read re-parsed entries.
			// Version 6: weapons named after a magic item get its base weapon.
			if sheet.EffectsVersion < 6 {
				based, err := catchUpWeaponBases(ctx, q, items, &sheet)
				if err != nil {
					return err
				}
				if based {
					touched = true
				}
			}
			// Version 7: a multiclass sheet's spells get their class; sheets
			// whose background step added the ability increases are marked.
			if sheet.EffectsVersion < 7 {
				tagged, err := catchUpSpellClasses(ctx, q, listed, &sheet)
				if err != nil {
					return err
				}
				if marked := markBackgroundIncreases(&sheet); tagged || marked {
					touched = true
				}
			}
			if touched {
				changed++
			}
			sheet.EffectsVersion = dnd5e.EffectsVersion
			raw, err := sheet.JSON()
			if err != nil {
				return err
			}
			if err := q.UpdateCharacterSheet(
				ctx,
				sqlc.UpdateCharacterSheetParams{ID: row.ID, SheetJson: raw},
			); err != nil {
				return err
			}
		}
		return nil
	})
	return changed, err
}

// upgradeItem looks a compendium item up once per upgrade; nil when the
// compendium has none of that slug.
func upgradeItem(
	ctx context.Context,
	q *sqlc.Queries,
	cache map[string]*compendium.ItemData,
	slug string,
) (*compendium.ItemData, error) {
	if d, ok := cache[slug]; ok {
		return d, nil
	}
	row, _, err := entryFor(ctx, q, enum.KindItem, slug, "")
	if errors.Is(err, sql.ErrNoRows) {
		cache[slug] = nil
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	d, err := compendium.Decode[compendium.ItemData](enum.KindItem, row.DataJson)
	if err != nil {
		return nil, err
	}
	cache[slug] = d
	return d, nil
}

// catchUpSpellClasses tags the untagged class spells of a multiclass sheet
// with the one sheet class that lists them, looking each spell up once per
// upgrade (listed, by slug and pin); one no class or several list stays untagged.
func catchUpSpellClasses(
	ctx context.Context,
	q *sqlc.Queries,
	listed map[string][]string,
	s *dnd5e.Sheet,
) (bool, error) {
	if len(s.Classes) < 2 {
		return false, nil
	}
	changed := false
	for i, sp := range s.Spells {
		if sp.Class != "" || !sp.IsClassSpell() {
			continue
		}
		key := sp.Slug + "|" + sp.Source
		classes, ok := listed[key]
		if !ok {
			row, _, err := entryFor(ctx, q, enum.KindSpell, sp.Slug, sp.Source)
			if err != nil && !errors.Is(err, sql.ErrNoRows) {
				return false, err
			}
			if err == nil {
				d, err := compendium.Decode[compendium.SpellData](enum.KindSpell, row.DataJson)
				if err != nil {
					return false, err
				}
				classes = d.Classes
			}
			listed[key] = classes
		}
		if class, err := s.SpellClass(sp.Slug, "", classes); err == nil {
			s.Spells[i].Class, changed = class, true
		}
	}
	return changed, nil
}

// markBackgroundIncreases sets [dnd5e.Sheet.BackgroundIncreases] on a sheet
// whose background step is done without a snapshot and whose abilities step
// is not, with a score above the base: the scores tell an old sheet from a
// finished new one that skipped the abilities (finished sheets drop their
// snapshots), which has no increases.
func markBackgroundIncreases(s *dnd5e.Sheet) bool {
	_, snap := s.SetupSnapshots[views5e.StepBackground]
	if s.BackgroundIncreases || !s.SetUp(views5e.StepBackground) || snap ||
		s.SetUp(views5e.StepAbilities) {
		return false
	}
	raised := slices.ContainsFunc(dnd5e.Abilities, func(a string) bool {
		return s.Scores[a] != dnd5e.BaseScore
	})
	s.BackgroundIncreases = raised
	return raised
}

// catchUpWeaponBases gives weapons without a base the one their compendium
// item names, not its magic bonuses: a custom modifier may hold them already.
func catchUpWeaponBases(
	ctx context.Context,
	q *sqlc.Queries,
	items map[string]*compendium.ItemData,
	s *dnd5e.Sheet,
) (bool, error) {
	changed := false
	for i, w := range s.Weapons {
		if w.Base != "" {
			continue
		}
		d, err := upgradeItem(ctx, q, items, compendium.Slugify(w.Name))
		if err != nil {
			return false, err
		}
		if d != nil && d.Base != "" {
			s.Weapons[i].Base, changed = d.Base, true
		}
	}
	return changed, nil
}

// upgradeClass looks a class's pinned copy up once per upgrade; nil when
// the compendium no longer has it.
func upgradeClass(
	ctx context.Context,
	q *sqlc.Queries,
	cache map[string]*dnd5e.ClassInfo,
	cl dnd5e.ClassLevel,
) (*dnd5e.ClassInfo, error) {
	key := cl.Slug + "|" + cl.Source
	if info, ok := cache[key]; ok {
		return info, nil
	}
	info, _, err := classEntry(ctx, q, cl.Slug, cl.Source)
	if errors.Is(err, sql.ErrNoRows) {
		cache[key] = nil
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	cache[key] = &info
	return &info, nil
}
