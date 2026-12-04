package web

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"

	"github.com/a-h/templ"
	"github.com/gin-gonic/gin"

	"gm-session-manager/internal/compendium"
	"gm-session-manager/internal/db/sqlc"
	"gm-session-manager/internal/enum"
	"gm-session-manager/internal/hub"
	"gm-session-manager/internal/web/core"
	"gm-session-manager/internal/web/views"
	views5e "gm-session-manager/internal/web/views/sheet5e"
)

// habitatCellForm is one box of the grid. The oneof lists are
// [compendium.Habitats] (TestHabitatsMatchSchema keeps them in step).
type habitatCellForm struct {
	EntryID int64  `form:"entry_id" validate:"required,gt=0"`
	Habitat string `form:"habitat"  validate:"required,oneof=Arctic Coastal Desert Forest Grassland Hill Mountain Planar Swamp Underdark Underwater Urban"`
	On      bool   `form:"on"`
}

// habitatBatchForm adds or removes a habitat for every monster whose name
// contains Filter.
type habitatBatchForm struct {
	Filter  string `form:"q"       validate:"max=200"`
	Habitat string `form:"habitat" validate:"required,oneof=Arctic Coastal Desert Forest Grassland Hill Mountain Planar Swamp Underdark Underwater Urban"`
	On      bool   `form:"on"`
}

// habitatFillForm fills every monster whose name contains Filter from its copies.
type habitatFillForm struct {
	Filter string `form:"q" validate:"max=200"`
}

// habitatCopyForm gives a monster with no habitats those of another source's copy.
type habitatCopyForm struct {
	EntryID int64 `form:"entry_id" validate:"required,gt=0"`
	FromID  int64 `form:"from_id"  validate:"required,gt=0"`
}

// habitatAnyForm toggles every habitat of one monster.
type habitatAnyForm struct {
	EntryID int64 `form:"entry_id" validate:"required,gt=0"`
}

// errNotMonster rolls back habitatAny for an entry that is not a monster.
var errNotMonster = errors.New("not a monster")

// habitatView reads the grid for the monsters whose name contains filter.
func (a *App) habitatView(ctx context.Context, filter string) (views.HabitatView, error) {
	v := views.HabitatView{Filter: filter, Has: map[int64]map[enum.Habitat]bool{}}
	var err error
	if v.Monsters, err = a.Store.ListMonstersByName(ctx, filter); err != nil {
		return v, err
	}
	rows, err := a.Store.ListMonsterHabitats(ctx)
	for _, r := range rows {
		if v.Has[r.EntryID] == nil {
			v.Has[r.EntryID] = map[enum.Habitat]bool{}
		}
		v.Has[r.EntryID][r.Habitat] = true
	}
	return v, err
}

// habitatsPage is the GM's monsters × habitats grid; typing in the filter
// swaps the grid alone.
func (a *App) habitatsPage(c *gin.Context) error {
	w, err := a.Whoami(c)
	if err != nil {
		return err
	}
	v, err := a.habitatView(c.Request.Context(), strings.TrimSpace(c.Query("q")))
	if err != nil {
		return err
	}
	if core.IsHTMX(c) && c.GetHeader(headerHXTarget) == views.HabitatGridID {
		a.Render(c, http.StatusOK, views.HabitatGrid(v))
		return nil
	}
	l, err := a.compendiumLayout(c, w, "Habitats", pathCampaign(c))
	if err != nil {
		return err
	}
	a.Render(c, http.StatusOK, views.HabitatsPage(l, v))
	return nil
}

// habitatsChanged tells open compendium pages, in every campaign, to reload.
func (a *App) habitatsChanged() {
	a.Hub.Publish(0, hub.Topic{Kind: hub.TopicHabitats})
}

// habitatCell saves one box of the grid.
func (a *App) habitatCell(c *gin.Context) error {
	var f habitatCellForm
	if err := c.ShouldBind(&f); err != nil {
		a.Fail(c, http.StatusUnprocessableEntity, "Pick a monster and a known habitat.")
		return nil
	}
	ctx := c.Request.Context()
	if !f.On {
		if err := a.Store.RemoveMonsterHabitat(
			ctx,
			sqlc.RemoveMonsterHabitatParams{EntryID: f.EntryID, Habitat: enum.Habitat(f.Habitat)},
		); err != nil {
			return err
		}
		a.habitatsChanged()
		a.Render(c, http.StatusOK, views.Flash("", false))
		return nil
	}
	n, err := a.Store.AddMonsterHabitat(
		ctx,
		sqlc.AddMonsterHabitatParams{EntryID: f.EntryID, Habitat: f.Habitat},
	)
	if err != nil {
		return err
	}
	if n == 0 {
		a.Fail(c, http.StatusUnprocessableEntity, "Only monsters have habitats.")
		return nil
	}
	a.habitatsChanged()
	a.Render(c, http.StatusOK, views.Flash("", false))
	return nil
}

// habitatAny gives a monster every habitat ("Habitat: Any"), or clears them
// all when it has every one, then redraws its row.
func (a *App) habitatAny(c *gin.Context) error {
	var f habitatAnyForm
	if err := c.ShouldBind(&f); err != nil {
		a.Fail(c, http.StatusUnprocessableEntity, "Pick a monster.")
		return nil
	}
	ctx := c.Request.Context()
	has := map[enum.Habitat]bool{}
	err := a.Store.InTx(ctx, func(q *sqlc.Queries) error {
		current, err := q.ListEntryHabitats(ctx, f.EntryID)
		if err != nil {
			return err
		}
		every := !slices.ContainsFunc(
			compendium.Habitats,
			func(h enum.Habitat) bool { return !slices.Contains(current, h) },
		)
		for _, h := range compendium.Habitats {
			if every {
				if err := q.RemoveMonsterHabitat(
					ctx,
					sqlc.RemoveMonsterHabitatParams{EntryID: f.EntryID, Habitat: h},
				); err != nil {
					return err
				}
				continue
			}
			n, err := q.AddMonsterHabitat(
				ctx,
				sqlc.AddMonsterHabitatParams{EntryID: f.EntryID, Habitat: string(h)},
			)
			if err != nil {
				return err
			}
			if n == 0 {
				return errNotMonster
			}
			has[h] = true
		}
		return nil
	})
	if errors.Is(err, errNotMonster) {
		a.Fail(c, http.StatusUnprocessableEntity, "Only monsters have habitats.")
		return nil
	}
	if err != nil {
		return err
	}
	a.habitatsChanged()
	e, err := a.Store.GetCompendiumEntry(ctx, f.EntryID)
	if err != nil {
		return err
	}
	a.Render(
		c,
		http.StatusOK,
		views.HabitatRow(sqlc.ListMonstersByNameRow{ID: e.ID, Name: e.Name}, has),
	)
	return nil
}

// habitatFill gives every match with no habitats those of its best copy, then
// redraws the grid.
func (a *App) habitatFill(c *gin.Context) error {
	var f habitatFillForm
	if err := c.ShouldBind(&f); err != nil {
		a.Fail(c, http.StatusUnprocessableEntity, "That filter is too long.")
		return nil
	}
	ctx := c.Request.Context()
	filter := strings.TrimSpace(f.Filter)
	n, err := a.Store.FillHabitatsFromCopies(ctx, filter)
	if err != nil {
		return err
	}
	a.habitatsChanged()
	v, err := a.habitatView(ctx, filter)
	if err != nil {
		return err
	}
	a.Render(
		c,
		http.StatusOK,
		templ.Join(
			views.HabitatGrid(v),
			views.Toast(fmt.Sprintf("Added %d habitats from other sources' copies.", n), false),
		),
	)
	return nil
}

// habitatCopy gives a monster with no habitats those of FromID, then redraws
// its habitat line.
func (a *App) habitatCopy(c *gin.Context) error {
	var f habitatCopyForm
	if err := c.ShouldBind(&f); err != nil {
		a.Fail(c, http.StatusUnprocessableEntity, "Pick a monster and a copy.")
		return nil
	}
	ctx := c.Request.Context()
	from, err := a.Store.ListEntryHabitats(ctx, f.FromID)
	if err != nil {
		return err
	}
	if err := compendium.SeedHabitats(ctx, a.Store.Queries, f.EntryID, from); err != nil {
		return err
	}
	a.habitatsChanged()
	e, err := a.Store.GetCompendiumEntry(ctx, f.EntryID)
	if err != nil {
		return err
	}
	has, err := a.Store.ListEntryHabitats(ctx, f.EntryID)
	if err != nil {
		return err
	}
	a.Render(c, http.StatusOK, views5e.MonsterHabitats(e, has, true, nil))
	return nil
}

// habitatBatch adds or removes a habitat for every match, then redraws the grid.
func (a *App) habitatBatch(c *gin.Context) error {
	var f habitatBatchForm
	if err := c.ShouldBind(&f); err != nil {
		a.Fail(c, http.StatusUnprocessableEntity, "Pick a known habitat.")
		return nil
	}
	ctx := c.Request.Context()
	f.Filter = strings.TrimSpace(f.Filter)
	var err error
	if f.On {
		_, err = a.Store.AddHabitatByName(
			ctx,
			sqlc.AddHabitatByNameParams{Habitat: f.Habitat, Filter: f.Filter},
		)
	} else {
		_, err = a.Store.RemoveHabitatByName(
			ctx,
			sqlc.RemoveHabitatByNameParams{Habitat: f.Habitat, Filter: f.Filter},
		)
	}
	if err != nil {
		return err
	}
	a.habitatsChanged()
	v, err := a.habitatView(ctx, f.Filter)
	if err != nil {
		return err
	}
	a.Render(c, http.StatusOK, views.HabitatGrid(v))
	return nil
}
