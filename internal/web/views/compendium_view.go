package views

import (
	"context"
	"fmt"
	"maps"
	"net/url"
	"slices"
	"strings"

	"gm-session-manager/internal/compendium"
	"gm-session-manager/internal/db/sqlc"
	"gm-session-manager/internal/dnd5e"
	"gm-session-manager/internal/enum"
	"gm-session-manager/internal/route"
	selectcomp "gm-session-manager/internal/web/components/select"
	"gm-session-manager/internal/web/components/sheet"
	"gm-session-manager/internal/web/utils"

	"github.com/a-h/templ"
)

// CompendiumView is the compendium search page.
type CompendiumView struct {
	Query   string
	Kind    string
	Results []sqlc.SearchCompendiumRow
	// TextResults are search hits in the text only, listed below Results.
	TextResults []sqlc.SearchCompendiumRow
	Counts      []sqlc.CountCompendiumRow
	// Picks are the facet values picked, FacetCounts the counted values of
	// each facet by its key (the selected kinds' facets only).
	Picks       compendium.Picks
	FacetCounts map[string][]sqlc.CountFacetValuesRow
	// Multi makes a plain chip click toggle its value (the "Pick several" switch).
	Multi bool
	IsGM  bool
	// CanImport shows the Import tab: the GM, and the home player in the player app.
	CanImport bool
	// Homebrew is every homebrew entry, with the campaigns each player
	// entry is linked to and the campaigns it could be, for the GM.
	Homebrew      []sqlc.ListHomebrewRow
	HomebrewLinks map[int64][]sqlc.ListHomebrewLinksRow
	Campaigns     []sqlc.Campaign
	// MyHomebrew is a player's own entries.
	MyHomebrew []sqlc.ListHomebrewByOwnerRow
	Import     ImportNotice
	// Sources are the imported sources in priority order (GM), with their
	// overlap and entry counts by key.
	Sources      []sqlc.CompendiumSource
	SharedCounts map[string]sqlc.CountSharedBySourceRow
	EntryCounts  map[string]sqlc.CountEntriesBySourceRow
	// Shared browses one source's entries another source also holds (GM),
	// SharedWith those other sources, With narrows to one of them; rows show
	// their CopyOrder (by [CopyKey]) and open the comparison.
	Shared     string
	SharedWith []sqlc.ListSharedWithRow
	With       string
	// Only lists Shared's entries no other source holds instead (With is
	// then ""); its rows open the entry, as there are no copies to order.
	Only      bool
	CopyOrder map[string][]string
	More      string // URL of the next batch when browsing; "" at the end
	// Tab is the page tab to open (CompendiumTab*); "" is Browse.
	Tab string
	// Campaign is the campaign in the page's path (a player's is always
	// their own); 0 for the GM's whole compendium.
	Campaign int64
}

// Page tabs of the compendium page.
const (
	CompendiumTabBrowse   = "browse"
	CompendiumTabHomebrew = "homebrew"
	CompendiumTabImport   = "import"
)

// openTab is the page tab to show first: an import message lands on Import.
func (v CompendiumView) openTab() string {
	switch {
	case v.CanImport && (v.Import.Tab != "" || v.Tab == CompendiumTabImport):
		return CompendiumTabImport
	case v.Tab == CompendiumTabHomebrew:
		return CompendiumTabHomebrew
	}
	return CompendiumTabBrowse
}

// Import tabs of the compendium page.
const (
	ImportTabFolder = "folder"
	ImportTabPage   = "page"
)

// ImportNotice is the Import section's state: the open tab and the last
// import's message, shown under that tab.
type ImportNotice struct {
	Tab    string
	Msg    string
	Failed bool
	// Page is the page link the GM pasted, kept after an error.
	Page string
	// Back is the compendium filter (q, kind) to return to after a page import.
	Back string
	// Dir is DATA_DIR/compendium; OnHost is set when the browser runs on
	// the host, which may open it in the file manager.
	Dir    string
	OnHost bool
	// Job is the background 5etools import.
	Job FiveToolsJob
	// Off is the sources a folder import in Campaign's compendium brought in
	// that the campaign leaves off (offered with "Use selected").
	Off      []string
	Campaign int64
	// HomeName is the home character's name in the player app; it shows the
	// warning that sources added here need the GM's review.
	HomeName string
}

// SourcesBackCompendium is the Sources form's back value that sends the GM
// to the campaign's compendium instead of answering with the card.
const SourcesBackCompendium = "compendium"

// bookIDs is the books' ids, upper case as 5etools writes them.
func bookIDs(books []compendium.Book) string {
	ids := make([]string, len(books))
	for i, b := range books {
		ids[i] = strings.ToUpper(b.ID)
	}
	return strings.Join(ids, ", ")
}

// CompendiumResultsID is the element htmx swaps when searching or changing kind.
const CompendiumResultsID = "compendium-results"

// CompendiumBrowseID is the Browse tab's content, reloaded whole when the
// compendium changes.
const CompendiumBrowseID = "compendium-browse"

// The Browse parts a chip click updates out of band (the filter sheet and
// its panels stay, so their open state survives).
const (
	// compendiumFiltersID is the filter sheet's panel, which moves to <body> on open.
	compendiumFiltersID     = "compendium-filters"
	compendiumFilterCountID = "compendium-filter-count"
	compendiumSharedID      = "compendium-shared"
	compendiumSummaryID     = "compendium-summary"
	compendiumKindsID       = "compendium-kinds"
	compendiumQStateID      = "compendium-q-state"
	compendiumClearID       = "compendium-clear"
)

// compendiumFiltersOpenAttr marks the Filters button; app.js reads the sheet's
// id from it and picks the side before the sheet opens.
const compendiumFiltersOpenAttr = "data-filters-open"

// facetPickedID and [facetBodyID] are a kind's panel slots: its picked chips
// beside the trigger, and its facet rows inside.
func facetPickedID(k enum.CompendiumKind) string { return "facets-" + string(k) + "-picked" }
func facetBodyID(k enum.CompendiumKind) string   { return "facets-" + string(k) + "-body" }

// facetKinds are the kinds that have facets, in display order.
func facetKinds() []enum.CompendiumKind {
	return slices.DeleteFunc(slices.Clone(compendium.Kinds), func(k enum.CompendiumKind) bool {
		return len(compendium.KindFacets(k)) == 0
	})
}

// facetKeys are the keys of a kind's facets.
func facetKeys(k enum.CompendiumKind) []string {
	var keys []string
	for _, f := range compendium.KindFacets(k) {
		keys = append(keys, f.Key())
	}
	return keys
}

// kindOn reports whether the kind is selected with facets shown (not on the shared list).
func (v CompendiumView) kindOn(k enum.CompendiumKind) bool {
	return v.Shared == "" && slices.Contains(kindSet(v.Kind), string(k))
}

// pickedOpts are the picked chips of a selected kind's facets.
func (v CompendiumView) pickedOpts(k enum.CompendiumKind) []facetOption {
	var out []facetOption
	if !v.kindOn(k) {
		return nil
	}
	for _, f := range compendium.KindFacets(k) {
		for _, o := range v.facetOpts(f) {
			if o.On {
				out = append(out, o)
			}
		}
	}
	return out
}

// filtersTriggerAttrs make the Filters button open the filter sheet.
func filtersTriggerAttrs() templ.Attributes {
	a := sheet.TriggerFor(compendiumFiltersID)
	a[compendiumFiltersOpenAttr] = compendiumFiltersID
	return a
}

// selectedKinds are the chosen kind chips ("All" is none of them).
func (v CompendiumView) selectedKinds() []facetOption {
	return slices.DeleteFunc(
		v.kindOptions(),
		func(o facetOption) bool { return !o.On || o.Value == "" },
	)
}

// summaryPicks are the picks across the selected kinds.
func (v CompendiumView) summaryPicks() []facetOption {
	var out []facetOption
	for _, k := range facetKinds() {
		out = append(out, v.pickedOpts(k)...)
	}
	return out
}

// filterCount is the selected kinds plus the picked values, for the Filters button.
func (v CompendiumView) filterCount() int {
	return len(v.selectedKinds()) + len(v.summaryPicks())
}

// CompendiumListID is the result list, whose scroll a Browse reload keeps.
const CompendiumListID = "compendium-list"

// rowFigure is a result row's right-hand text and its colour: a monster's
// CR, a spell's level, else the category; an item's is tinted by rarity, a
// subclass's (its class) by the class colour.
func rowFigure(r sqlc.SearchCompendiumRow) (text, color string) {
	switch r.Kind {
	case enum.KindMonster:
		if r.Figure == "" {
			return "", ""
		}
		return "CR " + crText(r.Figure), ""
	case enum.KindSpell:
		if r.Figure == "0" {
			return "Cantrip", ""
		}
		return "Level " + r.Figure, ""
	case enum.KindSubclass:
		return r.Classes, textOnly(classColors[r.Classes])
	case enum.KindItem:
		return strings.ReplaceAll(r.Category, "-", " "), rarityColors[strings.ToLower(r.Figure)]
	}
	return strings.ReplaceAll(r.Category, "-", " "), ""
}

// rarityColors tint an item's category; common items stay grey.
var rarityColors = map[string]string{
	"uncommon":  "text-green-600 dark:text-green-400",
	"rare":      "text-sky-600 dark:text-sky-400",
	"very rare": "text-violet-600 dark:text-violet-400",
	"legendary": "text-amber-600 dark:text-amber-400",
	"artifact":  "text-rose-600 dark:text-rose-400",
}

// textOnly keeps the text colours of a badge's classes, dropping its tint.
func textOnly(classes string) string {
	var out []string
	for c := range strings.FieldsSeq(classes) {
		if strings.HasPrefix(c, "text-") || strings.HasPrefix(c, "dark:text-") {
			out = append(out, c)
		}
	}
	return strings.Join(out, " ")
}

var crFractions = strings.NewReplacer("1/8", "⅛", "1/4", "¼", "1/2", "½")

// crText sets fractional challenge ratings as the book does.
func crText(cr string) string { return crFractions.Replace(cr) }

// chipRow wraps filter chips on desktop; on phones they make one line that
// swipes sideways, keeping the sticky filters short.
const chipRow = "flex flex-wrap gap-1.5 max-md:flex-nowrap max-md:overflow-x-auto max-md:pb-1 max-md:*:shrink-0"

// CompendiumBase is the compendium as campaign sees it (its sources and
// homebrew), or the whole compendium for 0. The campaign is in the path, so
// an address shows the same view to whoever opens it.
func CompendiumBase(campaign int64) string {
	if campaign == 0 {
		return route.Compendium
	}
	return route.Path(route.CampaignCompendium, campaign)
}

// CompendiumURL is the compendium list of campaign with query q.
func CompendiumURL(q url.Values, campaign int64) string {
	return CompendiumBase(campaign) + "?" + q.Encode()
}

type campaignCtxKey struct{}

// WithCampaign marks ctx as rendering inside campaign, so compendium links
// stay in it.
func WithCampaign(ctx context.Context, campaign int64) context.Context {
	return context.WithValue(ctx, campaignCtxKey{}, campaign)
}

// CompendiumPath is rest (e.g. "/entries/7") under the compendium of the
// campaign ctx renders in.
func CompendiumPath(ctx context.Context, rest string) string {
	return CompendiumBase(ctxCampaign(ctx)) + rest
}

// ctxCampaign is the campaign ctx renders in (0: the whole compendium).
func ctxCampaign(ctx context.Context) int64 {
	id, _ := ctx.Value(campaignCtxKey{}).(int64)
	return id
}

// entryHref is an entry's page in the campaign ctx renders in.
func entryHref(ctx context.Context, id int64) string {
	return CompendiumPath(ctx, route.Path(route.CompendiumEntry, id))
}

// kindBase is what every filter chip keeps: the search, or the shared list and
// its other source or only mode. New on each call, since href adds to it.
func (v CompendiumView) kindBase() url.Values {
	q := url.Values{}
	if v.Query != "" {
		q.Set(QueryKey, v.Query)
	}
	if v.Shared != "" {
		q.Set(SharedKey, v.Shared)
	}
	if v.With != "" {
		q.Set(SharedWithKey, v.With)
	}
	if v.Only {
		q.Set(SharedOnlyKey, SharedOnlyOn)
	}
	return q
}

// CompendiumRest is path without its compendium base ("" for the list), so
// the GM's switcher can open the same page in another campaign.
func CompendiumRest(path string) string {
	if _, rest, ok := strings.Cut(path, route.Compendium); ok {
		return rest
	}
	return ""
}

// href is the list with the given kinds and picks, keeping the search, the
// shared list's source, other source and only mode, and the pick-several
// switch. Picks of facets whose kind is no longer selected are dropped, so
// nothing hidden filters the list.
func (v CompendiumView) href(kind string, picks compendium.Picks, multi bool) string {
	q := v.kindBase()
	if kind != "" {
		q.Set(KindKey, kind)
	}
	picks.ForKinds(kind).Encode(q)
	if multi {
		q.Set(MultiKey, MultiOn)
	}
	return CompendiumURL(q, v.Campaign)
}

// facetOption is one chip of a filter facet (the kinds or a Facet).
type facetOption struct {
	// Value is what the chip filters on; Label is shown.
	Value, Label string
	// N counts all the entries with the value; Matched those that also pass
	// the other facets of the kind, shown (Narrowed) only when one is picked.
	N, Matched int64
	Narrowed   bool
	// Facet is the facet's key, "" on a kind chip.
	Facet string
	On    bool
	// Href is the list after a click; ToggleHref is the one after a
	// Ctrl/Cmd-click, which adds or removes the value.
	Href, ToggleHref string
	// Class are extra chip classes; Tint, when set, makes the chip a tinted
	// secondary badge, ringed while On, like the row's size badge.
	Class, Tint string
	// Icon, when set, is the kind whose icon leads the chip.
	Icon enum.CompendiumKind
}

const attrAriaCurrent = "aria-current"

// attrs are the chip's attributes: its kind or facet and value for tests and
// scripts, the current state, and the Ctrl-click address.
func (o facetOption) attrs() templ.Attributes {
	a := templ.Attributes{attrAriaCurrent: fmt.Sprint(o.On)}
	if o.Facet == "" {
		a["data-"+KindKey] = o.Value
	} else {
		a["data-facet"], a["data-value"] = o.Facet, o.Value
	}
	if o.ToggleHref != "" {
		a["data-toggle-href"] = o.ToggleHref
	}
	return a
}

// chipClass is the chip's classes; a selected tinted chip gets a ring.
func (o facetOption) chipClass() string {
	if o.Tint == "" {
		return o.Class
	}
	return strings.TrimSpace(
		o.Class + " capitalize " + o.Tint + utils.IfElse(o.On, " ring-2 ring-current", ""),
	)
}

// facetOptions lists items as chips of one facet: n counts each (items with
// none are the caller's to leave out), current is the facet's selection, order
// its canonical value order, and set is the list's address for a new selection.
func facetOptions[T ~string](
	v CompendiumView,
	items, order []T,
	current string,
	n func(T) int64,
	set func(string) string,
) []facetOption {
	var out []facetOption
	for _, x := range items {
		o := facetOption{
			Value: string(x),
			Label: string(x),
			N:     n(x),
			On:    slices.Contains(kindSet(current), string(x)),
			Href:  set(picked(order, x, current, v.Multi)),
			// Set in multi mode too, so a Ctrl-click toggles there as well.
			ToggleHref: set(toggled(order, x, current)),
		}
		out = append(out, o)
	}
	return out
}

const kindChipClass = "h-7 gap-1.5 px-2.5"

// kindOptions are the kind chips, in the order of the counts, after "All".
func (v CompendiumView) kindOptions() []facetOption {
	kinds := make([]enum.CompendiumKind, len(v.Counts))
	counts := map[enum.CompendiumKind]int64{}
	for i, c := range v.Counts {
		kinds[i], counts[c.Kind] = c.Kind, c.N
	}
	opts := facetOptions(v, kinds, compendium.Kinds, v.Kind,
		func(k enum.CompendiumKind) int64 { return counts[k] },
		func(next string) string { return v.href(next, v.Picks, v.Multi) })
	var total int64
	for i := range opts {
		opts[i].Class, opts[i].Icon = kindChipClass, kinds[i]
		total += opts[i].N
	}
	// "All" has no Ctrl-click toggle: it is no kind.
	all := facetOption{
		Value: "", Label: "All", N: total, On: v.Kind == "",
		Href:  v.href("", nil, v.Multi),
		Class: kindChipClass,
	}
	return append([]facetOption{all}, opts...)
}

// tally is the entries with one facet value: all of them, and those passing
// the kind's other picked facets.
type tally struct{ N, Matched int64 }

// facetTally sums a facet's counted rows by value; a word facet's text counts
// toward each of the facet's words it contains ("Small or Medium" toward both).
func facetTally(f compendium.Facet, rows []sqlc.CountFacetValuesRow) map[string]tally {
	m := map[string]tally{}
	for _, r := range rows {
		vals := []string{r.Value}
		if f.Match == compendium.FacetWord {
			vals = slices.DeleteFunc(slices.Clone(f.Order), func(w string) bool {
				return !strings.Contains(r.Value, w)
			})
		}
		for _, val := range vals {
			t := m[val]
			m[val] = tally{t.N + r.N, t.Matched + r.Matched}
		}
	}
	return m
}

var (
	// facetTints tint a facet's chips by its domain, like the rows' badges.
	facetTints = map[string]map[string]string{
		compendium.DomainSize:  sizeColors,
		compendium.DomainClass: classColors,
	}
	// facetTextColors only colour the chip's text.
	facetTextColors = map[string]map[string]string{compendium.DomainRarity: rarityColors}
)

// facetLabel is a chip's text: the facet's label for the value, flags by the
// facet's name.
func facetLabel(f compendium.Facet, val string) string {
	if f.Flag {
		return f.Name
	}
	if l, ok := f.Labels[val]; ok {
		return l
	}
	return strings.ReplaceAll(val, "-", " ")
}

// facetItems are the values to offer: the known ones with a count, in order,
// then the other counted values by name (never for a word or flag facet).
func facetItems(f compendium.Facet, counts map[string]tally) []string {
	var items []string
	for _, val := range f.Order {
		if counts[val].N > 0 {
			items = append(items, val)
		}
	}
	if f.Match == compendium.FacetWord || f.Flag {
		return items
	}
	for _, val := range slices.Sorted(maps.Keys(counts)) {
		if !slices.Contains(f.Order, val) {
			items = append(items, val)
		}
	}
	return items
}

// facetOpts are the chips of one facet.
func (v CompendiumView) facetOpts(f compendium.Facet) []facetOption {
	counts := facetTally(f, v.FacetCounts[f.Key()])
	items := facetItems(f, counts)
	// A pick no entry has any more still filters: give it a chip, so it can be removed.
	for _, val := range v.Picks[f.Key()] {
		if !slices.Contains(items, val) {
			items = append(items, val)
		}
	}
	narrowed := false
	for _, g := range compendium.KindFacets(f.Kind) {
		narrowed = narrowed || (g.Key() != f.Key() && len(v.Picks[g.Key()]) > 0)
	}
	opts := facetOptions(v, items, items, strings.Join(v.Picks[f.Key()], ","),
		func(val string) int64 { return counts[val].N },
		func(next string) string {
			picks := maps.Clone(v.Picks)
			if picks == nil {
				picks = compendium.Picks{}
			}
			picks[f.Key()] = kindSet(next)
			return v.href(v.Kind, picks, v.Multi)
		})
	for i := range opts {
		val := opts[i].Value
		opts[i].Facet, opts[i].Label = f.Key(), facetLabel(f, val)
		opts[i].Matched, opts[i].Narrowed = counts[val].Matched, narrowed
		opts[i].Class, opts[i].Tint = "gap-1.5", facetTints[f.Domain][val]
		if c := facetTextColors[f.Domain][val]; c != "" {
			opts[i].Class += " " + c
		}
		if opts[i].N == 0 || narrowed && opts[i].Matched == 0 {
			opts[i].Class += " opacity-50"
		}
	}
	return opts
}

// flagsLabel is the row label of a kind's flag facets, which share one row.
const flagsLabel = "Only"

// facetGroup is one row of chips behind a muted label: one facet, or all of a
// kind's flags. Clear is the list without the row's picks, "" when it has none.
type facetGroup struct {
	Label string
	Opts  []facetOption
	Clear string
}

// clearFacets is the list with the picks of the facets keys removed, "" when
// none of them is picked.
func (v CompendiumView) clearFacets(keys ...string) string {
	picks := maps.Clone(v.Picks)
	cleared := false
	for _, k := range keys {
		cleared = cleared || len(picks[k]) > 0
		delete(picks, k)
	}
	if !cleared {
		return ""
	}
	return v.href(v.Kind, picks, v.Multi)
}

// facetLine is the facet rows of one selected kind.
type facetLine struct {
	Kind   enum.CompendiumKind
	Groups []facetGroup
	// NoHabitats notes that no monster has a habitat yet.
	NoHabitats bool
}

// facetLines are the lines of facet chips: one per selected kind that has
// facets; none on the shared list or with no kind selected.
func (v CompendiumView) facetLines() []facetLine {
	var lines []facetLine
	for _, k := range compendium.Kinds {
		if line, ok := v.facetLineOf(k); ok {
			lines = append(lines, line)
		}
	}
	return lines
}

// facetLineOf is the facet line of one kind, when it is selected and has rows to show.
func (v CompendiumView) facetLineOf(k enum.CompendiumKind) (facetLine, bool) {
	if !v.kindOn(k) {
		return facetLine{}, false
	}
	line := facetLine{Kind: k}
	flags := facetGroup{Label: flagsLabel}
	var flagKeys []string
	for _, f := range compendium.KindFacets(k) {
		opts := v.facetOpts(f)
		if len(opts) == 0 {
			line.NoHabitats = line.NoHabitats || f.Match == compendium.FacetHabitat
			continue
		}
		if f.Flag {
			flags.Opts = append(flags.Opts, opts...)
			flagKeys = append(flagKeys, f.Key())
			continue
		}
		line.Groups = append(line.Groups, facetGroup{
			Label: strings.ToUpper(f.Name[:1]) + f.Name[1:],
			Opts:  opts,
			Clear: v.clearFacets(f.Key()),
		})
	}
	// The flags come last, in one row.
	if len(flagKeys) > 0 {
		flags.Clear = v.clearFacets(flagKeys...)
		line.Groups = append(line.Groups, flags)
	}
	return line, len(line.Groups) > 0 || line.NoHabitats
}

// pickKeys are the picked facets' keys, sorted, for the search form's hidden inputs.
func (v CompendiumView) pickKeys() []string {
	return slices.Sorted(maps.Keys(v.Picks))
}

// pickValue is a facet's picks as the comma-separated URL value.
func (v CompendiumView) pickValue(key string) string {
	return strings.Join(v.Picks[key], ",")
}

// anyPicked reports whether a facet of the selected kinds is picked.
func (v CompendiumView) anyPicked() bool {
	return len(v.Picks.ForKinds(v.Kind)) > 0
}

// clearHref is the list with no facet picked.
func (v CompendiumView) clearHref() string {
	return v.href(v.Kind, nil, v.Multi)
}

// clearAllHref is the list back at "All": no kind and no facet picked.
func (v CompendiumView) clearAllHref() string {
	return v.href("", nil, v.Multi)
}

// multiHref is the current list with the pick-several switch flipped.
func (v CompendiumView) multiHref() string {
	return v.href(v.Kind, v.Picks, !v.Multi)
}

// picked is the filter current after a plain click on x: only x, or none when
// x already is the only value. With multi set the click toggles x instead.
func picked[T ~string](order []T, x T, current string, multi bool) string {
	if multi {
		return toggled(order, x, current)
	}
	if set := kindSet(current); len(set) == 1 && set[0] == string(x) {
		return ""
	}
	return string(x)
}

// toggled flips x in the comma-separated filter current, listed in order so
// URLs stay stable however the chips were clicked.
func toggled[T ~string](order []T, x T, current string) string {
	set := kindSet(current)
	var next []string
	for _, v := range order {
		if (v == x) != slices.Contains(set, string(v)) {
			next = append(next, string(v))
		}
	}
	return strings.Join(next, ",")
}

// kindSet splits the comma-separated kind filter; "" is every kind.
func kindSet(kind string) []string {
	return strings.FieldsFunc(kind, func(r rune) bool { return r == ',' })
}

// classColors are literal so Tailwind finds them; other classes stay grey.
var classColors = map[string]string{
	"barbarian": tintRed,
	"bard":      tintPink,
	"cleric":    tintYellow,
	"druid":     tintGreen,
	"fighter":   tintStone,
	"monk":      tintCyan,
	"paladin":   tintAmber,
	"ranger":    tintEmerald,
	"rogue":     tintSlate,
	"sorcerer":  tintOrange,
	"warlock":   tintPurple,
	"wizard":    tintBlue,
}

// sizeColors run cool to hot from tiny to gargantuan.
var sizeColors = map[string]string{
	compendium.SizeTiny:       tintSky,
	compendium.SizeSmall:      tintTeal,
	compendium.SizeMedium:     tintGreen,
	compendium.SizeLarge:      tintAmber,
	compendium.SizeHuge:       tintOrange,
	compendium.SizeGargantuan: tintRed,
}

// The tint badges, literal so Tailwind finds them.
const (
	tintRed     = "bg-red-500/15 text-red-700 dark:text-red-300"
	tintPink    = "bg-pink-500/15 text-pink-700 dark:text-pink-300"
	tintYellow  = "bg-yellow-500/15 text-yellow-700 dark:text-yellow-300"
	tintGreen   = "bg-green-500/15 text-green-700 dark:text-green-300"
	tintStone   = "bg-stone-500/15 text-stone-700 dark:text-stone-300"
	tintCyan    = "bg-cyan-500/15 text-cyan-700 dark:text-cyan-300"
	tintAmber   = "bg-amber-500/15 text-amber-700 dark:text-amber-300"
	tintEmerald = "bg-emerald-500/15 text-emerald-700 dark:text-emerald-300"
	tintSlate   = "bg-slate-500/15 text-slate-700 dark:text-slate-300"
	tintOrange  = "bg-orange-500/15 text-orange-700 dark:text-orange-300"
	tintPurple  = "bg-purple-500/15 text-purple-700 dark:text-purple-300"
	tintBlue    = "bg-blue-500/15 text-blue-700 dark:text-blue-300"
	tintSky     = "bg-sky-500/15 text-sky-700 dark:text-sky-300"
	tintTeal    = "bg-teal-500/15 text-teal-700 dark:text-teal-300"
)

// alignmentColor codes the good/evil axis; unaligned and "any" stay grey.
func alignmentColor(a string) string {
	a = strings.ToLower(a)
	switch {
	case strings.Contains(a, "good"):
		return tintBlue
	case strings.Contains(a, "evil"):
		return tintRed
	case strings.Contains(a, "neutral"):
		return tintAmber
	}
	return ""
}

// kindColors tint each kind's icon; literal so Tailwind finds them.
var kindColors = map[enum.CompendiumKind]string{
	enum.KindMonster:    "text-rose-600 dark:text-rose-400",
	enum.KindSpell:      "text-violet-600 dark:text-violet-400",
	enum.KindItem:       "text-amber-600 dark:text-amber-400",
	enum.KindClass:      "text-blue-600 dark:text-blue-400",
	enum.KindSubclass:   "text-blue-600 dark:text-blue-400",
	enum.KindSpecies:    "text-emerald-600 dark:text-emerald-400",
	enum.KindBackground: "text-stone-600 dark:text-stone-400",
	enum.KindFeat:       "text-yellow-600 dark:text-yellow-400",
	enum.KindCondition:  "text-orange-600 dark:text-orange-400",
	enum.KindRule:       "text-slate-600 dark:text-slate-400",
}

// PickerTarget says what the result buttons of a compendium picker do.
type PickerTarget struct {
	EncounterID int64
	CharacterID int64
	EntityID    int64
}

// pickerLinkAttrs opens entries in a new tab from pickers embedded in
// other pages; the compendium's own dropdown navigates in place.
func pickerLinkAttrs(t PickerTarget) templ.Attributes {
	if t == (PickerTarget{}) {
		return nil
	}
	return templ.Attributes{"target": targetBlank}
}

// EntryView is one compendium entry page.
type EntryView struct {
	// CanEdit is set for homebrew the viewer may change.
	CanEdit bool
	Entry   sqlc.CompendiumEntry
	Source  sqlc.CompendiumSource
	Data    any
	IsGM    bool
	// Habitats are a monster's, seeded from its source and edited by the GM.
	Habitats []enum.Habitat
	// HabitatCopies are the copies the GM may take habitats from while the
	// monster has none.
	HabitatCopies []HabitatCopy
	// Copies are the entry's other sources the viewer may see.
	Copies []sqlc.ListEntryCopiesRow
	// Back links to the compendium list the entry was opened from, filters
	// kept, or that a page import started from.
	Back string
}

// HabitatCopy is another source's copy of a monster and its habitats.
type HabitatCopy struct {
	Copy     sqlc.ListEntryCopiesRow
	Habitats []enum.Habitat
}

// inHabitatOrder joins habitats in [compendium.Habitats] order; every one of
// them reads "Any", as in the Monster Manual.
func inHabitatOrder(habitats []enum.Habitat) string {
	var out []string
	for _, h := range compendium.Habitats {
		if slices.Contains(habitats, h) {
			out = append(out, string(h))
		}
	}
	if len(out) == len(compendium.Habitats) {
		return string(enum.HabitatAny)
	}
	return strings.Join(out, ", ")
}

func signedMap(m map[string]int, order []string) string {
	var parts []string
	for _, k := range order {
		if v, ok := m[k]; ok {
			parts = append(parts, k+" "+dnd5e.Signed(v))
		}
	}
	return strings.Join(parts, ", ")
}

func speeds(m map[string]int) string {
	var parts []string
	for _, k := range slices.Sorted(maps.Keys(m)) {
		parts = append(parts, fmt.Sprintf("%s %d ft.", k, m[k]))
	}
	return strings.Join(parts, ", ")
}

const factsGrid = "grid grid-cols-2 gap-x-4 gap-y-1.5"

func parenthesized(s string) string {
	if s == "" {
		return ""
	}
	return "(" + s + ")"
}

func commaPrefixed(s string) string {
	if s == "" {
		return ""
	}
	return ", " + s
}

// compendiumFindURL opens the entry of kind and slug the viewer would see.
func compendiumFindURL(ctx context.Context, kind enum.CompendiumKind, slug string) string {
	return CompendiumPath(ctx, route.Path(route.CompendiumFind, kind, slug))
}

func levelsText(levels []int) string {
	parts := make([]string, len(levels))
	for i, l := range levels {
		parts[i] = fmt.Sprint(l)
	}
	return strings.Join(parts, ", ")
}

// HomebrewView is the homebrew editor.
type HomebrewView struct {
	ID    int64
	Input compendium.HomebrewInput
	Error string
	IsGM  bool
	// AddToSheet adds the new entry to the player's character on save.
	AddToSheet bool
	// Page is the site page under review (its kind is fixed; ID "" when
	// none); Replaces is the entry an earlier import of it made.
	Page     compendium.Page
	Replaces int64
	// Back is the compendium filter the import started from.
	Back string
}

// masteryItems offer no mastery, then each weapon mastery property, and
// current when it is none of them ("Nick, Vex"), so saving keeps it.
func masteryItems(current string) []selectcomp.ItemData {
	names := compendium.WeaponMasteries
	if current != "" && !slices.Contains(names, current) {
		names = append(slices.Clone(names), current)
	}
	return append(
		[]selectcomp.ItemData{{Value: "", Label: labelNone}},
		selectItems(
			names,
			func(m string) string { return m },
			func(m string) string { return m },
		)...)
}

const homebrewFormID = "homebrew-form"

func homebrewAction(id int64) string {
	if id == 0 {
		return route.CompendiumHomebrew
	}
	return route.Path(route.CompendiumEntry, id)
}

type homeSourcesCtxKey struct{}

// WithHomeSources marks ctx as rendering in the player app, with keys the
// sources added at home (the badges and the table sources' protection read it).
func WithHomeSources(ctx context.Context, keys []string) context.Context {
	set := make(map[string]bool, len(keys))
	for _, k := range keys {
		set[k] = true
	}
	return context.WithValue(ctx, homeSourcesCtxKey{}, set)
}

// homeSource reports whether key was added at home (false when ctx has no set).
func homeSource(ctx context.Context, key string) bool {
	set, _ := ctx.Value(homeSourcesCtxKey{}).(map[string]bool)
	return set[key]
}

// fromTable reports whether key came with the take-home: the set is there,
// the key is not in it, and it is not homebrew.
func fromTable(ctx context.Context, key string) bool {
	set, ok := ctx.Value(homeSourcesCtxKey{}).(map[string]bool)
	return ok && !set[key] && key != compendium.HomebrewSource
}

// homeLabel is label with " (added at home)" for a source added at home, for
// controls that take plain strings.
func homeLabel(ctx context.Context, label, sourceKey string) string {
	if homeSource(ctx, sourceKey) {
		return label + " (added at home)"
	}
	return label
}
