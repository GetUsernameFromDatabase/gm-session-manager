package web

import (
	"cmp"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"gm-session-manager/internal/auth"
	"gm-session-manager/internal/compendium"
	"gm-session-manager/internal/db/sqlc"
	"gm-session-manager/internal/enum"
	"gm-session-manager/internal/hub"
	"gm-session-manager/internal/perm"
	"gm-session-manager/internal/route"
	"gm-session-manager/internal/web/views"
)

// sourcesAdmin guards the routes that add or manage sources: GM-only at the
// table, and in the player app also the home player (gm refuses everyone else).
func (a *App) sourcesAdmin(gm gin.HandlerFunc) gin.HandlerFunc {
	return func(c *gin.Context) {
		if a.Player {
			w, err := a.whoami(c)
			if err != nil {
				a.serverError(c, err)
				c.Abort()
				return
			}
			if perm.CanAddSources(w.viewer) {
				return // the chain continues
			}
		}
		gm(c)
	}
}

// compendiumRoutes are the compendium's pages under one base (g).
func (a *App) compendiumRoutes(g *gin.RouterGroup, gm gin.HandlerFunc) {
	src := a.sourcesAdmin(gm)
	g.GET("", a.h(a.compendiumPage))
	g.GET(route.CompendiumSearch, a.h(a.compendiumSearch))
	g.GET(route.CompendiumRandom, a.h(a.compendiumRandom))
	g.GET(route.CompendiumLookup, a.h(a.compendiumLookup))
	g.GET(route.CompendiumFind, a.h(a.compendiumFind))
	g.GET(route.CompendiumEntry, a.h(a.compendiumEntry))
	g.GET(route.CompendiumCompare, gm, a.h(a.compendiumCompare))
	// Homebrew: the handlers check who may write (perm.CanEditHomebrew).
	g.GET(route.CompendiumEntryEdit, a.h(a.homebrewEdit))
	g.POST(route.CompendiumEntry, a.h(a.homebrewUpdate))
	g.POST(route.CompendiumEntryDelete, a.h(a.homebrewDelete))
	g.POST(route.CompendiumEntryCampaigns, gm, a.h(a.homebrewLink))
	g.POST(route.CompendiumEntryCampaignDelete, gm, a.h(a.homebrewUnlink))
	g.POST(route.CompendiumEntryImage, gm, a.h(a.compendiumImage))
	g.GET(route.CompendiumHabitats, gm, a.h(a.habitatsPage))
	g.POST(route.CompendiumHabitatCell, gm, a.h(a.habitatCell))
	g.POST(route.CompendiumHabitatAny, gm, a.h(a.habitatAny))
	g.POST(route.CompendiumHabitatBatch, gm, a.h(a.habitatBatch))
	g.POST(route.CompendiumHabitatFill, gm, a.h(a.habitatFill))
	g.POST(route.CompendiumHabitatCopy, gm, a.h(a.habitatCopy))
	g.GET(route.CompendiumHomebrewNew, a.homebrewNew)
	g.POST(route.CompendiumHomebrew, a.h(a.homebrewCreate))
	g.POST(route.CompendiumImport, src, a.h(a.compendiumImport))
	g.POST(route.CompendiumFolder, src, a.h(a.compendiumFolder))
	g.GET(route.CompendiumFiveTools, src, a.h(a.fiveToolsList))
	g.POST(route.CompendiumFiveTools, src, a.h(a.fiveToolsImport))
	g.POST(route.CompendiumFiveToolsBookDelete, src, a.h(a.fiveToolsRemove))
	g.POST(route.CompendiumFiveToolsAuto, src, a.h(a.fiveToolsAuto))
	g.POST(route.CompendiumImportDismiss, src, a.importDismiss)
	g.POST(route.CompendiumOpen5e, src, a.h(a.open5eImport))
	g.POST(route.CompendiumSourceDelete, src, a.h(a.sourceDelete))
	g.POST(route.CompendiumSourceOrder, src, a.h(a.sourceOrder))
	g.POST(route.CompendiumSourceSort, src, a.h(a.sourceSort))
	g.POST(route.CompendiumPagePreview, src, a.h(a.compendiumPagePreview))
	g.POST(route.CompendiumPage, src, a.h(a.compendiumPageSave))
}

// Keys for what compendiumCampaign resolved: the path's campaign and the
// requester, so the handler does not look them up again.
const (
	compendiumCampKey = "compendium-campaign"
	compendiumWhoKey  = "compendium-who"
)

// compendiumCampaign opens the compendium as one campaign sees it: any
// campaign for the GM, only their own for a player.
func (a *App) compendiumCampaign(c *gin.Context) {
	id, ok := a.idParam(c, "campaign")
	if !ok {
		c.Abort()
		return
	}
	w, camp, ok := a.campaignAccess(c, id)
	if !ok {
		c.Abort()
		return
	}
	c.Set(compendiumCampKey, &camp)
	c.Set(compendiumWhoKey, w)
	c.Request = c.Request.WithContext(views.WithCampaign(c.Request.Context(), camp.ID))
}

// compendiumWhole sends page loads of the unscoped compendium to the
// campaign they show, so the address names it: a player's own campaign, and
// the GM's old ?campaign= links. Background requests (htmx) stay put.
func (a *App) compendiumWhole(c *gin.Context) {
	if c.Request.Method != http.MethodGet || isHTMX(c) {
		return
	}
	q := c.Request.URL.Query()
	id, _ := strconv.ParseInt(q.Get(oldCampaignKey), 10, 64)
	q.Del(oldCampaignKey)
	if id == 0 {
		w, err := a.whoami(c)
		if err != nil {
			a.serverError(c, err)
			c.Abort()
			return
		}
		if w.isGM() {
			return
		}
		id = w.campaignID()
	}
	if id == 0 {
		return // a visitor: compendiumReader refuses them
	}
	target := views.CompendiumBase(id) + views.CompendiumRest(c.Request.URL.Path)
	if len(q) > 0 {
		target += "?" + q.Encode()
	}
	c.Redirect(http.StatusSeeOther, target)
	c.Abort()
}

// oldCampaignKey is the query key that named the GM's campaign before the
// campaign moved into the path.
const oldCampaignKey = "campaign"

// compendiumReader allows the GM and any player: the compendium is rules
// text, shared by every campaign. The campaign is the one in the path, or
// the player's (nil: everything, for the GM).
func (a *App) compendiumReader(c *gin.Context) (who, *sqlc.Campaign, bool) {
	if camp := pathCampaign(c); camp != nil {
		return c.MustGet(compendiumWhoKey).(who), camp, true // compendiumCampaign checked access
	}
	w, err := a.whoami(c)
	if err != nil {
		a.serverError(c, err)
		return w, nil, false
	}
	if !w.isGM() && w.character == nil {
		a.fail(c, http.StatusForbidden, "Join a campaign first.")
		return w, nil, false
	}
	if w.isGM() {
		return w, nil, true
	}
	camp, err := a.Store.GetCampaign(c.Request.Context(), w.campaignID())
	if !a.found(c, err) {
		return w, nil, false
	}
	return w, &camp, true
}

// pathCampaign is the campaign in the request's path (nil for the whole
// compendium).
func pathCampaign(c *gin.Context) *sqlc.Campaign {
	camp, _ := c.Get(compendiumCampKey)
	p, _ := camp.(*sqlc.Campaign)
	return p
}

// compendiumPath is rest under the request's compendium base.
func compendiumPath(c *gin.Context, rest string) string {
	return views.CompendiumPath(c.Request.Context(), rest)
}

// compendiumLayout is the frame of a compendium page: the campaign's, with
// the GM's switcher to the same page elsewhere.
func (a *App) compendiumLayout(
	c *gin.Context,
	w who,
	title string,
	camp *sqlc.Campaign,
) (views.Layout, error) {
	// Live for players too: Browse reloads when the compendium changes.
	l := a.layout(w, title, views.NavCompendium, camp, true)
	if !w.isGM() {
		return l, nil
	}
	campaigns, err := a.Store.ListCampaigns(c.Request.Context())
	here := views.CompendiumRest(c.Request.URL.Path)
	if c.Request.Method != http.MethodGet {
		here = "" // a form's answer: the switcher opens the list
	} else if c.Request.URL.RawQuery != "" {
		here += "?" + c.Request.URL.RawQuery
	}
	l.Switch = &views.CampaignSwitch{
		Campaigns: campaigns,
		Base:      views.CompendiumBase,
		All:       "All sources",
		Here:      here,
	}
	return l, err
}

// viewerCampaign is the campaign whose sources and player homebrew the
// viewer sees: the player's, or 0 for the GM, who sees it all.
func viewerCampaign(camp *sqlc.Campaign) int64 {
	if camp == nil {
		return 0
	}
	return camp.ID
}

// entryVisible reports whether a player in campaignID may see entry e.
func (a *App) entryVisible(
	ctx context.Context,
	e sqlc.CompendiumEntry,
	campaignID int64,
) (bool, error) {
	if !e.Scoped || campaignID == 0 {
		return true, nil
	}
	linked, err := a.Store.ListEntryCampaigns(ctx, e.ID)
	return perm.CanSeeEntry(campaignID, e.Scoped, linked), err
}

// entryBySlug finds an entry by kind and slug that a player in campaignID
// may see; sql.ErrNoRows otherwise.
func (a *App) entryBySlug(
	ctx context.Context,
	kind enum.CompendiumKind,
	slug string,
	campaignID int64,
) (sqlc.CompendiumEntry, error) {
	e, err := a.Store.GetCompendiumEntryBySlug(
		ctx,
		sqlc.GetCompendiumEntryBySlugParams{Kind: kind, Slug: slug},
	)
	if err != nil {
		return e, err
	}
	visible, err := a.entryVisible(ctx, e, campaignID)
	if err == nil && !visible {
		err = sql.ErrNoRows
	}
	return e, err
}

// decodeLinked is e's data with its cross-reference tokens resolved for a
// viewer in campaignID.
func (a *App) decodeLinked(
	ctx context.Context,
	e sqlc.CompendiumEntry,
	campaignID int64,
) (any, error) {
	js, err := a.resolveCompendiumLinks(ctx, e.DataJson, campaignID)
	if err != nil {
		return nil, err
	}
	return compendium.DecodeData(e.Kind, js)
}

// compendiumBatch is how many rows one search or scroll step loads.
const compendiumBatch = 100

// browsePageSize is the first batch's size: a Browse reload asks for as many
// rows as the page shows (rows), so it keeps them, capped at 20 batches.
func browsePageSize(c *gin.Context) int {
	rows, _ := strconv.Atoi(c.Query(views.RowsKey))
	return min(max(rows, compendiumBatch), 20*compendiumBatch)
}

func (a *App) compendiumPage(c *gin.Context) error {
	return a.renderCompendium(c, views.ImportNotice{Tab: c.Query("import")})
}

// facetCounts counts the facet values of each selected kind that has facets;
// none on the shared list.
func (a *App) facetCounts(ctx context.Context, v *views.CompendiumView, facets string) error {
	if v.Shared != "" {
		return nil
	}
	selected := strings.Split(v.Kind, ",")
	for _, k := range compendium.Kinds {
		if !slices.Contains(selected, string(k)) || len(compendium.KindFacets(k)) == 0 {
			continue
		}
		rows, err := a.Store.CountFacetValues(ctx, sqlc.CountFacetValuesParams{
			Facets:     facets,
			Defs:       compendium.FacetDefs(k),
			Kind:       string(k),
			CampaignID: v.Campaign,
		})
		if err != nil {
			return err
		}
		if v.FacetCounts == nil {
			v.FacetCounts = map[string][]sqlc.CountFacetValuesRow{}
		}
		for _, r := range rows {
			v.FacetCounts[r.Facet] = append(v.FacetCounts[r.Facet], r)
		}
	}
	return nil
}

func (a *App) renderCompendium(c *gin.Context, notice views.ImportNotice) error {
	w, camp, ok := a.compendiumReader(c)
	if !ok {
		return nil
	}
	ctx := c.Request.Context()
	v := views.CompendiumView{
		Query:     strings.TrimSpace(c.Query(views.QueryKey)),
		Kind:      c.Query(views.KindKey),
		IsGM:      w.isGM(),
		CanImport: perm.CanAddSources(w.viewer),
		Import:    notice,
		Tab:       c.Query(views.TabKey),
		Campaign:  viewerCampaign(camp),
	}
	if a.Player && w.character != nil {
		v.Import.HomeName = w.character.Name
	}
	v.Import.Dir, v.Import.OnHost, v.Import.Job = a.compendiumDir(), w.id.Loopback, a.fiveTools.get()
	v.Multi = c.Query(views.MultiKey) == views.MultiOn
	var err error
	// A source's shared entries, from the GM's priority card; a search leaves them.
	if perm.CanAddSources(w.viewer) && v.Query == "" {
		v.Shared = c.Query(views.SharedKey)
	}
	// The shared list has no facets, so nothing hidden filters it.
	if v.Shared == "" {
		v.Picks = compendium.ReadPicks(v.Kind, c.Query)
	}
	facets := v.Picks.Filter()
	if v.Shared != "" {
		if err := a.sharedEntries(c, &v); err != nil {
			return err
		}
	} else if v.Query != "" {
		if v.Results, v.TextResults, err = compendium.Search(
			ctx,
			a.Store.Queries,
			v.Query,
			v.Kind,
			facets,
			viewerCampaign(camp),
			compendiumBatch,
		); err != nil {
			return err
		}
	} else {
		// Browse the kind ("" is every kind) a batch at a time; the last row
		// of a full batch is the cursor for the next.
		afterID, _ := strconv.ParseInt(c.Query(views.AfterIDKey), 10, 64)
		pageSize := browsePageSize(c)
		rows, err := a.Store.ListCompendiumByKind(
			ctx,
			sqlc.ListCompendiumByKindParams{
				Kind:       v.Kind,
				Facets:     facets,
				AfterName:  c.Query(views.AfterNameKey),
				AfterID:    afterID,
				CampaignID: viewerCampaign(camp),
				PageSize:   int64(pageSize),
			},
		)
		if err != nil {
			return err
		}
		for _, r := range rows {
			v.Results = append(v.Results, sqlc.SearchCompendiumRow(r))
		}
		if len(rows) == pageSize {
			last := rows[len(rows)-1]
			next := url.Values{
				views.KindKey:      {v.Kind},
				views.AfterNameKey: {last.Name},
				views.AfterIDKey:   {strconv.FormatInt(last.ID, 10)},
			}
			v.Picks.Encode(next)
			if v.Multi {
				next.Set(views.MultiKey, views.MultiOn)
			}
			v.More = views.CompendiumURL(next, v.Campaign)
		}
	}
	if c.Query(views.AfterIDKey) != "" {
		a.render(c, http.StatusOK, views.CompendiumRows(v))
		return nil
	}
	if v.Shared == "" { // the shared list counted its own kinds
		if v.Counts, err = a.Store.CountCompendium(ctx, viewerCampaign(camp)); err != nil {
			return err
		}
	}
	if err := a.facetCounts(ctx, &v, facets); err != nil {
		return err
	}
	if isHTMX(c) {
		switch c.GetHeader(headerHXTarget) {
		case views.CompendiumResultsID:
			a.render(c, http.StatusOK, views.CompendiumSearch(v))
			return nil
		case views.CompendiumBrowseID:
			a.render(c, http.StatusOK, views.CompendiumBrowse(v))
			return nil
		}
	}
	if err := a.homebrewLists(ctx, w, &v); err != nil {
		return err
	}
	if perm.CanAddSources(w.viewer) {
		if v.Sources, v.SharedCounts, v.EntryCounts, err = a.sourcesCard(
			ctx,
			viewerCampaign(camp),
		); err != nil {
			return err
		}
	}
	l, err := a.compendiumLayout(c, w, "Compendium", camp)
	if err != nil {
		return err
	}
	if l.Switch != nil {
		v.Campaigns = l.Switch.Campaigns // the homebrew links pick from the same list
	}
	a.render(c, http.StatusOK, views.CompendiumPage(l, v))
	return nil
}

// sharedEntries fills v with a batch of v.Shared's entries that another
// source of v.Campaign (v.With, if set) also holds, each with its copy
// order, or with v.Only those no other source holds, and the counts for the
// source and kind chips.
func (a *App) sharedEntries(c *gin.Context, v *views.CompendiumView) error {
	ctx := c.Request.Context()
	v.Only = c.Query(views.SharedOnlyKey) == views.SharedOnlyOn
	if !v.Only {
		v.With = c.Query(views.SharedWithKey)
	}
	afterID, _ := strconv.ParseInt(c.Query(views.AfterIDKey), 10, 64)
	pageSize := browsePageSize(c)
	rows, err := a.Store.ListSharedEntries(
		ctx,
		sqlc.ListSharedEntriesParams{
			SourceKey:  v.Shared,
			With:       v.With,
			Only:       v.Only,
			Kind:       v.Kind,
			AfterName:  c.Query(views.AfterNameKey),
			AfterID:    afterID,
			CampaignID: v.Campaign,
			PageSize:   int64(pageSize),
		},
	)
	if err != nil {
		return err
	}
	for _, r := range rows {
		v.Results = append(v.Results, sqlc.SearchCompendiumRow(r))
	}
	if len(rows) == pageSize {
		last := rows[len(rows)-1]
		q := url.Values{
			views.SharedKey:     {v.Shared},
			views.SharedWithKey: {v.With},
			views.KindKey:       {v.Kind},
			views.AfterNameKey:  {last.Name},
			views.AfterIDKey:    {strconv.FormatInt(last.ID, 10)},
		}
		if v.Only {
			q.Set(views.SharedOnlyKey, views.SharedOnlyOn)
		}
		v.More = views.CompendiumURL(q, v.Campaign)
	}
	if len(rows) > 0 && !v.Only { // only-here entries have no other copy to order
		order, err := a.Store.ListSharedOrder(
			ctx,
			sqlc.ListSharedOrderParams{SourceKey: v.Shared, CampaignID: v.Campaign},
		)
		if err != nil {
			return err
		}
		v.CopyOrder = map[string][]string{}
		for _, o := range order {
			k := views.CopyKey(o.Kind, o.Slug)
			v.CopyOrder[k] = append(v.CopyOrder[k], o.SourceKey)
		}
	}
	if c.Query(views.AfterIDKey) != "" {
		return nil // a later batch: the chips are already on the page
	}
	kinds, err := a.Store.CountSharedByKind(
		ctx,
		sqlc.CountSharedByKindParams{
			SourceKey:  v.Shared,
			With:       v.With,
			Only:       v.Only,
			CampaignID: v.Campaign,
		},
	)
	for _, k := range kinds {
		v.Counts = append(v.Counts, sqlc.CountCompendiumRow(k))
	}
	if err != nil {
		return err
	}
	v.SharedWith, err = a.Store.ListSharedWith(
		ctx,
		sqlc.ListSharedWithParams{SourceKey: v.Shared, CampaignID: v.Campaign},
	)
	return err
}

// homebrewLists fills the page's homebrew: all of it with its campaign
// links for the GM, a player's own entries for them.
func (a *App) homebrewLists(ctx context.Context, w who, v *views.CompendiumView) error {
	var err error
	if w.character != nil {
		v.MyHomebrew, err = a.Store.ListHomebrewByOwner(ctx, nullID(w.character.ID))
		return err
	}
	if v.Homebrew, err = a.Store.ListHomebrew(ctx); err != nil {
		return err
	}
	links, err := a.Store.ListHomebrewLinks(ctx)
	v.HomebrewLinks = map[int64][]sqlc.ListHomebrewLinksRow{}
	for _, l := range links {
		v.HomebrewLinks[l.EntryID] = append(v.HomebrewLinks[l.EntryID], l)
	}
	return err
}

// maxSuggestions keeps a text field's suggestion list short.
const maxSuggestions = 8

// compendiumSearch is the inline picker (or, with format=combobox, an
// itemPicker's options). Only the GM may use it for the
// combat tracker and NPC links; spells for a sheet need sheet rights,
// which the command endpoint checks again.
func (a *App) compendiumSearch(c *gin.Context) error {
	w, camp, ok := a.compendiumReader(c)
	if !ok {
		return nil
	}
	var t views.PickerTarget
	t.EncounterID, _ = strconv.ParseInt(c.Query("encounter"), 10, 64)
	t.EntityID, _ = strconv.ParseInt(c.Query("entity"), 10, 64)
	t.CharacterID, _ = strconv.ParseInt(c.Query("character"), 10, 64)
	if !w.isGM() {
		t.EncounterID, t.EntityID = 0, 0
	}
	if strings.TrimSpace(c.Query(views.QueryKey)) == "" {
		c.Status(http.StatusOK) // cleared box: empty list, so the dropdown hides
		return nil
	}
	campaignID, err := a.pickerCampaign(c.Request.Context(), t, viewerCampaign(camp))
	if err != nil {
		return err
	}
	names, text, err := compendium.Search(
		c.Request.Context(),
		a.Store.Queries,
		c.Query(views.QueryKey),
		c.Query(views.KindKey),
		"",
		campaignID,
		maxPicks,
	)
	if err != nil {
		return err
	}
	// The picker's entry links open that campaign's compendium.
	c.Request = c.Request.WithContext(views.WithCampaign(c.Request.Context(), campaignID))
	if c.Query("format") == "combobox" {
		all := append(names, text...)
		a.render(c, http.StatusOK, views.SearchComboItems(all[:min(len(all), maxSuggestions)]))
		return nil
	}
	a.render(c, http.StatusOK, views.SearchResults(names, text, t))
	return nil
}

// pickerCampaign is the campaign whose sources the GM's combat and NPC
// pickers offer: the encounter's or the NPC's (campaignID when neither).
func (a *App) pickerCampaign(
	ctx context.Context,
	t views.PickerTarget,
	campaignID int64,
) (int64, error) {
	switch {
	case t.EncounterID != 0:
		enc, err := a.Store.GetEncounter(ctx, t.EncounterID)
		if errors.Is(err, sql.ErrNoRows) {
			return campaignID, nil // the add itself reports the missing encounter
		}
		return enc.CampaignID, err
	case t.EntityID != 0:
		en, err := a.Store.GetEntity(ctx, t.EntityID)
		if errors.Is(err, sql.ErrNoRows) {
			return campaignID, nil
		}
		return en.CampaignID, err
	}
	return campaignID, nil
}

func (a *App) entryParam(c *gin.Context) (sqlc.CompendiumEntry, bool) {
	id, ok := a.idParam(c, "entry")
	if !ok {
		return sqlc.CompendiumEntry{}, false
	}
	e, err := a.Store.GetCompendiumEntry(c.Request.Context(), id)
	return e, a.found(c, err)
}

// compendiumFind redirects to the entry of a kind and slug the viewer would
// see, for links that know a slug but not an id (a weapon's mastery).
func (a *App) compendiumFind(c *gin.Context) error {
	_, camp, ok := a.compendiumReader(c)
	if !ok {
		return nil
	}
	e, err := a.entryBySlug(
		c.Request.Context(),
		enum.CompendiumKind(c.Param(views.KindKey)),
		c.Param("slug"),
		viewerCampaign(camp),
	)
	if err != nil {
		return err
	}
	c.Redirect(http.StatusSeeOther, compendiumPath(c, route.Path(route.CompendiumEntry, e.ID)))
	return nil
}

func (a *App) compendiumEntry(c *gin.Context) error {
	w, camp, ok := a.compendiumReader(c)
	if !ok {
		return nil
	}
	e, ok := a.entryParam(c)
	if !ok {
		return nil
	}
	if visible, err := a.entryVisible(
		c.Request.Context(),
		e,
		viewerCampaign(camp),
	); err != nil ||
		!visible {
		return cmp.Or(err, sql.ErrNoRows)
	}
	data, err := a.decodeLinked(c.Request.Context(), e, viewerCampaign(camp))
	if err != nil {
		return err
	}
	habitats, err := a.Store.ListEntryHabitats(c.Request.Context(), e.ID)
	if err != nil {
		return err
	}
	if c.Query("preview") != "" {
		a.render(c, http.StatusOK, views.EntryPreview(e, data, habitats))
		return nil
	}
	src, err := a.Store.GetCompendiumSource(c.Request.Context(), e.SourceKey)
	if err != nil {
		return err
	}
	copies, err := a.entryCopies(c.Request.Context(), e, viewerCampaign(camp))
	if err != nil {
		return err
	}
	v := views.EntryView{
		Entry:    e,
		Source:   src,
		Data:     data,
		IsGM:     w.isGM(),
		Habitats: habitats,
		Copies:   copies,
		CanEdit: e.SourceKey == compendium.HomebrewSource &&
			perm.CanEditHomebrew(w.viewer, e.OwnerCharacterID.Int64),
	}
	if v.IsGM && e.Kind == enum.KindMonster && len(habitats) == 0 {
		for _, cp := range copies {
			h, err := a.Store.ListEntryHabitats(c.Request.Context(), cp.ID)
			if err != nil {
				return err
			}
			if len(h) > 0 {
				v.HabitatCopies = append(v.HabitatCopies, views.HabitatCopy{Copy: cp, Habitats: h})
			}
		}
	}
	// Set after a page import: back to the list, page tab open for the next page.
	if back, ok := c.GetQuery("back"); ok {
		q, _ := url.ParseQuery(compendiumBack(back))
		q.Set("import", views.ImportTabPage)
		v.Back = views.CompendiumURL(q, viewerCampaign(camp)) + "#compendium-import"
	} else if ref, err := url.Parse(c.Request.Referer()); err == nil && ref.Path == compendiumPath(c, "") {
		// Back to the list as it was: the search keeps its filters in the URL.
		// Only the path and query are kept, so the link never leaves the app.
		v.Back = ref.RequestURI()
	}
	l, err := a.compendiumLayout(c, w, e.Name, camp)
	if err != nil {
		return err
	}
	a.render(c, http.StatusOK, views.EntryPage(l, v))
	return nil
}

// compendiumCompare sets every copy of a kind and slug side by side, in
// priority order, for the GM to choose between sources: only the sources the
// campaign allows, and player homebrew it may see. The first is the one shown.
func (a *App) compendiumCompare(c *gin.Context) error {
	w, camp, ok := a.compendiumReader(c)
	if !ok {
		return nil
	}
	ctx := c.Request.Context()
	kind, slug := enum.CompendiumKind(c.Param(views.KindKey)), c.Param("slug")
	if !compendium.ValidKind(kind) {
		return sql.ErrNoRows
	}
	rows, err := a.Store.ListEntryCopies(ctx, sqlc.ListEntryCopiesParams{Kind: kind, Slug: slug})
	if err != nil {
		return err
	}
	var v views.CompareView
	for _, r := range rows {
		allowed, err := sourceAllowed(ctx, a.Store.Queries, viewerCampaign(camp), r.SourceKey)
		if err != nil {
			return err
		}
		if !allowed {
			continue
		}
		e, err := a.Store.GetCompendiumEntry(ctx, r.ID)
		if err != nil {
			return err
		}
		visible, err := a.entryVisible(ctx, e, viewerCampaign(camp))
		if err != nil {
			return err
		}
		if !visible {
			continue
		}
		data, err := a.decodeLinked(ctx, e, viewerCampaign(camp))
		if err != nil {
			return err
		}
		v.Copies = append(v.Copies, views.CompareCopy{Entry: e, Source: r, Data: data})
	}
	if len(v.Copies) == 0 {
		return sql.ErrNoRows
	}
	l, err := a.compendiumLayout(c, w, v.Copies[0].Entry.Name, camp)
	if err != nil {
		return err
	}
	a.render(c, http.StatusOK, views.ComparePage(l, v))
	return nil
}

// compendiumLookup is one entry's body found by kind and slug, as a
// character sheet links them (a spell's details when its row is opened), or
// by name, as an inventory names its items. A name that matches nothing
// gets an empty answer: most items are not in the compendium.
func (a *App) compendiumLookup(c *gin.Context) error {
	_, camp, ok := a.compendiumReader(c)
	if !ok {
		return nil
	}
	ctx := c.Request.Context()
	kind, name := enum.CompendiumKind(c.Query(views.KindKey)), strings.TrimSpace(c.Query("name"))
	var e sqlc.CompendiumEntry
	var err error
	if name != "" {
		e, err = a.Store.GetCompendiumEntryByName(
			ctx,
			sqlc.GetCompendiumEntryByNameParams{Kind: kind, Name: name},
		)
		if err == nil {
			if visible, verr := a.entryVisible(
				ctx,
				e,
				viewerCampaign(camp),
			); verr != nil ||
				!visible {
				err = cmp.Or(verr, sql.ErrNoRows)
			}
		}
		if errors.Is(err, sql.ErrNoRows) {
			c.Status(http.StatusOK)
			return nil
		}
	} else {
		e, err = a.entryBySlug(ctx, kind, c.Query("slug"), viewerCampaign(camp))
		if errors.Is(err, sql.ErrNoRows) {
			c.String(http.StatusOK, "Not in the compendium.")
			return nil
		}
	}
	if err != nil {
		return err
	}
	data, err := a.decodeLinked(ctx, e, viewerCampaign(camp))
	if err != nil {
		return err
	}
	a.render(c, http.StatusOK, views.EntryDetails(data))
	return nil
}

// compendiumRandom jumps to a random entry of the chosen kind (or any kind).
func (a *App) compendiumRandom(c *gin.Context) error {
	_, camp, ok := a.compendiumReader(c)
	if !ok {
		return nil
	}
	kind := c.Query(views.KindKey)
	id, err := a.Store.RandomCompendiumEntry(
		c.Request.Context(),
		sqlc.RandomCompendiumEntryParams{
			Kind:       kind,
			Facets:     compendium.ReadPicks(kind, c.Query).Filter(),
			CampaignID: viewerCampaign(camp),
		},
	)
	if err != nil {
		return err
	}
	redirect(c, compendiumPath(c, route.Path(route.CompendiumEntry, id)))
	return nil
}

// monsterImageForm sets a monster's picture link; empty clears it for good.
type monsterImageForm struct {
	ImageURL string `form:"image_url" validate:"omitempty,url,startswith=https://,max=2048"`
}

// compendiumImage lets the GM replace or clear a monster's picture link.
func (a *App) compendiumImage(c *gin.Context) error {
	e, ok := a.entryParam(c)
	if !ok {
		return nil
	}
	var f monsterImageForm
	if err := c.ShouldBind(&f); err != nil {
		a.fail(c, http.StatusUnprocessableEntity, "The picture link must be an https:// URL.")
		return nil
	}
	n, err := a.Store.SetCompendiumImage(
		c.Request.Context(),
		sqlc.SetCompendiumImageParams{
			ImageUrl: sql.NullString{String: f.ImageURL, Valid: true},
			ID:       e.ID,
		},
	)
	if err != nil {
		return err
	}
	if n == 0 {
		a.fail(c, http.StatusUnprocessableEntity, "Only monsters have pictures.")
		return nil
	}
	encounters, err := a.Store.ListEncountersByMonster(c.Request.Context(), nullID(e.ID))
	if err != nil {
		return err
	}
	for _, enc := range encounters {
		a.Hub.Publish(enc.CampaignID, hub.Topic{Kind: hub.TopicEncounter, ID: enc.ID})
	}
	redirect(c, compendiumPath(c, route.Path(route.CompendiumEntry, e.ID)))
	return nil
}

// compendiumDir is the absolute DATA_DIR/compendium, shown to the GM.
func (a *App) compendiumDir() string {
	dir := filepath.Join(a.DataDir, "compendium")
	if abs, err := filepath.Abs(dir); err == nil {
		return abs
	}
	return dir
}

func (a *App) compendiumImport(c *gin.Context) error {
	reports, err := compendium.Import(c.Request.Context(), a.Store, a.compendiumDir())
	if err != nil {
		return err
	}
	msg, failed := ImportSummary(reports)
	a.Hub.Publish(0, hub.Topic{Kind: hub.TopicCompendium}) // global: no campaign
	notice := views.ImportNotice{Tab: views.ImportTabFolder, Msg: msg, Failed: failed}
	// A folder import never ticks sources; in a campaign's compendium the
	// notice offers those it imported that the campaign leaves off.
	if camp := pathCampaign(c); camp != nil {
		on, err := a.Store.ListCampaignSources(c.Request.Context(), camp.ID)
		if err != nil {
			return err
		}
		for _, r := range reports {
			if r.Err == nil && r.Source != compendium.HomebrewSource &&
				!slices.Contains(on, r.Source) {
				notice.Off = append(notice.Off, r.Source)
			}
		}
		notice.Campaign = camp.ID
	}
	return a.renderCompendium(c, notice)
}

// compendiumFolder opens DATA_DIR/compendium in the host's file manager. Only
// a browser on the host itself may ask: elsewhere it would open on a screen
// the GM is not looking at.
func (a *App) compendiumFolder(c *gin.Context) error {
	if !auth.IsLoopback(c.Request) {
		a.fail(
			c,
			http.StatusForbidden,
			"The folder opens only from a browser on the host computer.",
		)
		return nil
	}
	dir := a.compendiumDir()
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return err
	}
	opener := "xdg-open"
	switch runtime.GOOS {
	case "windows":
		opener = "explorer"
	case "darwin":
		opener = "open"
	}
	// explorer exits non-zero even when it opened the folder, so only a
	// failure to start counts; the file manager outlives the request.
	ctx := context.WithoutCancel(c.Request.Context())
	//nolint:gosec // dir is the configured data directory, not request input
	cmd := exec.CommandContext(ctx, opener, dir)
	if err := cmd.Start(); err != nil {
		return err
	}
	go func() { _ = cmd.Wait() }() // reaps it, or it stays a zombie on Linux
	c.Status(http.StatusNoContent)
	return nil
}

// pageForm is a link to a page of one of compendium.Sites to preview.
type pageForm struct {
	Page string `form:"page" validate:"required,max=500"`
}

// compendiumPagePreview fetches one site page and shows it in the
// homebrew editor for review; nothing is saved yet.
func (a *App) compendiumPagePreview(c *gin.Context) error {
	w, ok := a.homebrewWriter(c)
	if !ok {
		return nil
	}
	// The search keeps the page URL in step, so the referrer is the list
	// as filtered now; after an error the page carries it in a field.
	back := c.PostForm("back")
	if ref, err := url.Parse(c.Request.Referer()); err == nil && ref.Path == compendiumPath(c, "") {
		back = ref.RawQuery
	}
	back = compendiumBack(back)
	var f pageForm
	if err := c.ShouldBind(&f); err != nil {
		return a.renderCompendium(
			c,
			views.ImportNotice{
				Tab:    views.ImportTabPage,
				Back:   back,
				Msg:    "Paste a link to a page of one of the sites below.",
				Failed: true,
			},
		)
	}
	p, err := compendium.FetchPage(c.Request.Context(), f.Page)
	if err != nil {
		return a.renderCompendium(
			c,
			views.ImportNotice{
				Tab:    views.ImportTabPage,
				Back:   back,
				Page:   f.Page,
				Msg:    netErrMsg("Import failed", err),
				Failed: true,
			},
		)
	}
	return a.renderPagePreview(
		c,
		http.StatusOK,
		w,
		views.HomebrewView{Input: compendium.InputForEntry(p.Entry), Page: p, Back: back},
	)
}

// compendiumBack keeps only the list filter (q, kind) of a query string, so
// a back link always stays on the compendium page.
func compendiumBack(query string) string {
	in, _ := url.ParseQuery(query)
	out := url.Values{}
	for _, k := range []string{views.QueryKey, views.KindKey} {
		if v := in.Get(k); v != "" {
			out.Set(k, v)
		}
	}
	return out.Encode()
}

// renderPagePreview shows a page's review form, linking the entry an
// earlier import of the page made, which saving replaces.
func (a *App) renderPagePreview(c *gin.Context, status int, w who, v views.HomebrewView) error {
	rows, err := a.Store.ListCompendiumKeysBySource(
		c.Request.Context(),
		compendium.PageSourceKey(v.Page.Site.Key, v.Page.ID),
	)
	if err != nil {
		return err
	}
	if len(rows) > 0 {
		v.Replaces = rows[0].ID
	}
	a.renderHomebrew(c, status, w, v)
	return nil
}

// compendiumPageSave saves a reviewed site page and opens its entry.
func (a *App) compendiumPageSave(c *gin.Context) error {
	w, ok := a.homebrewWriter(c)
	if !ok {
		return nil
	}
	ctx := c.Request.Context()
	site, ok := compendium.SiteByKey(c.PostForm("site"))
	if !ok {
		c.String(http.StatusBadRequest, "unknown site")
		return nil
	}
	var in compendium.HomebrewInput
	err := c.ShouldBind(&in)
	p := compendium.Page{
		Site:  site,
		ID:    c.PostForm("page"),
		Book:  c.PostForm("book"),
		Image: strings.TrimSpace(c.PostForm("image_url")),
	}
	back := compendiumBack(c.PostForm("back"))
	var key string
	if err == nil {
		if p.Entry, err = in.Entry(); err == nil {
			key, err = compendium.SavePage(ctx, a.Store, p)
		}
	}
	if err != nil {
		return a.renderPagePreview(
			c,
			http.StatusUnprocessableEntity,
			w,
			views.HomebrewView{Input: in, Page: p, Back: back, Error: err.Error()},
		)
	}
	a.Hub.Publish(0, hub.Topic{Kind: hub.TopicCompendium})
	// Saved from a campaign's compendium (its path), the page's source is
	// ticked there, or the entry it opens next would be hidden.
	if err := a.allowSources(ctx, viewerCampaign(pathCampaign(c)), []string{key}); err != nil {
		return err
	}
	rows, err := a.Store.ListCompendiumKeysBySource(ctx, key)
	if err != nil || len(rows) == 0 {
		return cmp.Or(err, errors.New("imported page has no entry"))
	}
	redirect(
		c,
		compendiumPath(
			c,
			route.Path(route.CompendiumEntry, rows[0].ID)+"?",
		)+url.Values{
			"back": {back},
		}.Encode(),
	)
	return nil
}

// ImportSummary describes import results, one line per source, and
// reports whether any source failed.
func ImportSummary(reports []compendium.Report) (string, bool) {
	if len(reports) == 0 {
		return "No source folders found in the compendium folder.", true
	}
	var lines []string
	failed := false
	entries, removed := 0, 0
	for _, r := range reports {
		switch {
		case r.Err != nil:
			lines = append(lines, r.Source+": failed: "+r.Err.Error())
			failed = true
		case r.Unchanged:
			lines = append(lines, r.Source+": unchanged")
		default:
			lines = append(
				lines,
				fmt.Sprintf("%s: %d entries imported, %d removed", r.Source, r.Entries, r.Removed),
			)
			entries, removed = entries+r.Entries, removed+r.Removed
		}
	}
	if len(reports) > 1 {
		lines = append(
			[]string{
				fmt.Sprintf(
					"%d sources: %d entries imported, %d removed in all",
					len(reports),
					entries,
					removed,
				),
			},
			lines...)
	}
	return strings.Join(lines, "\n"), failed
}
