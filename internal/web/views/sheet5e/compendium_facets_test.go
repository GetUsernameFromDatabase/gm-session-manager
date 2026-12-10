package sheet5e

import (
	"maps"
	"net/url"
	"slices"
	"strings"
	"testing"

	"github.com/a-h/templ"

	"gm-session-manager/internal/compendium"
	"gm-session-manager/internal/db/sqlc"
	"gm-session-manager/internal/enum"
	"gm-session-manager/internal/web/views"
)

func TestPicked(t *testing.T) {
	t.Parallel()
	order := compendium.Sizes
	tests := []struct {
		name    string
		x       string
		current string
		multi   bool
		want    string
	}{
		{name: "plain on none", x: "small", want: "small"},
		{name: "plain replaces another", x: "small", current: "large", want: "small"},
		{name: "plain replaces several", x: "small", current: "small,large", want: "small"},
		{name: "plain on the only one clears", x: "small", current: "small", want: ""},
		{name: "multi adds", x: "small", current: "large", multi: true, want: "small,large"},
		{name: "multi removes", x: "small", current: "small,large", multi: true, want: "large"},
		{name: "multi removes the last", x: "small", current: "small", multi: true, want: ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := picked(order, tt.x, tt.current, tt.multi); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func testFacet(t *testing.T, key string) compendium.Facet {
	t.Helper()
	for _, f := range compendium.Facets {
		if f.Key() == key {
			return f
		}
	}
	t.Fatalf("no facet %s", key)
	return compendium.Facet{}
}

// A facet's domain must have colours here, or its chips silently go grey.
func TestFacetDomainsHaveColors(t *testing.T) {
	t.Parallel()
	for _, f := range compendium.Facets {
		if f.Domain == "" {
			continue
		}
		if facetTints[f.Domain] == nil && facetTextColors[f.Domain] == nil {
			t.Errorf("%s: domain %q has no colours", f.Key(), f.Domain)
		}
	}
	if got := facetLabel(testFacet(t, "spell.level"), "0"); got != "Cantrip" {
		t.Errorf("level 0 label = %q, want Cantrip", got)
	}
}

func TestFacetTallyWords(t *testing.T) {
	t.Parallel()
	got := facetTally(testFacet(t, "monster.size"), []sqlc.CountFacetValuesRow{
		{Value: "small or medium", N: 2, Matched: 1},
		{Value: "medium", N: 3, Matched: 3},
		{Value: "gargantuan", N: 1, Matched: 1},
		{Value: "", N: 5, Matched: 5},
	})
	want := map[string]tally{"small": {2, 1}, "medium": {5, 4}, "gargantuan": {1, 1}}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for k, n := range want {
		if got[k] != n {
			t.Errorf("%s: got %v, want %v", k, got[k], n)
		}
	}
}

func TestFacetOptions(t *testing.T) {
	t.Parallel()
	row := func(facet, value string, n, matched int64) sqlc.CountFacetValuesRow {
		return sqlc.CountFacetValuesRow{Facet: facet, Value: value, N: n, Matched: matched}
	}
	v := CompendiumView{
		Kind:  "spell,item",
		Picks: compendium.Picks{"spell.school": {"evocation"}},
		FacetCounts: map[string][]sqlc.CountFacetValuesRow{
			"spell.school": {
				row("spell.school", "evocation", 4, 4),
				row("spell.school", "abjuration", 2, 0),
			},
			"spell.concentration": {
				row("spell.concentration", "0", 5, 3),
				row("spell.concentration", "1", 1, 1),
			},
			"item.rarity": {
				row("item.rarity", "weird", 1, 1), row("item.rarity", "rare", 2, 2),
				row("item.rarity", "common", 3, 3), row("item.rarity", "artifact", 0, 0),
			},
		},
	}
	values := func(opts []facetOption) []string {
		var out []string
		for _, o := range opts {
			out = append(out, o.Value)
		}
		return out
	}
	school := v.facetOpts(testFacet(t, "spell.school"))
	if got := values(school); !slices.Equal(got, []string{"abjuration", "evocation"}) {
		t.Errorf("unordered facet: counted values by name, got %v", got)
	}
	if school[0].Narrowed || !school[1].On {
		t.Errorf("its own pick does not narrow its chips: %+v", school)
	}
	rarity := values(v.facetOpts(testFacet(t, "item.rarity")))
	if !slices.Equal(rarity, []string{"common", "rare", "weird"}) {
		t.Errorf("rarity: known order with a count, then the rest, got %v", rarity)
	}
	flag := v.facetOpts(testFacet(t, "spell.concentration"))
	if len(flag) != 1 || flag[0].Value != compendium.FlagOn || flag[0].Label != "concentration" {
		t.Fatalf("flag: one chip named for the facet, got %+v", flag)
	}
	if !flag[0].Narrowed || flag[0].Matched != 1 || flag[0].N != 1 {
		t.Errorf("flag counts under another pick: %+v", flag[0])
	}
	if !strings.Contains(flag[0].Href, "spell.concentration=1") ||
		!strings.Contains(flag[0].Href, "spell.school=evocation") {
		t.Errorf("flag href keeps the other picks: %s", flag[0].Href)
	}
}

func hrefQuery(t *testing.T, href string) url.Values {
	t.Helper()
	u, err := url.Parse(href)
	if err != nil {
		t.Fatal(err)
	}
	return u.Query()
}

func TestKindOptionsAll(t *testing.T) {
	t.Parallel()
	v := CompendiumView{
		Query: "fire", Multi: true,
		Picks:  compendium.Picks{"spell.school": {"evocation"}},
		Counts: []sqlc.CountCompendiumRow{{Kind: "spell", N: 4}, {Kind: "item", N: 3}},
	}
	all := v.kindOptions()[0]
	if !all.On || all.N != 7 || all.Label != "All" || all.ToggleHref != "" {
		t.Errorf("All is on with no kind, sums the counts, has no toggle: %+v", all)
	}
	q := hrefQuery(t, all.Href)
	if q.Has(views.KindKey) || q.Has("spell.school") || q.Get(views.MultiKey) != views.MultiOn ||
		q.Get(views.QueryKey) != "fire" {
		t.Errorf("All drops kind and facets, keeps search and multi: %v", q)
	}
	v.Kind = "spell"
	if v.kindOptions()[0].On {
		t.Error("All is off while a kind is selected")
	}
}

func TestFacetGroupsClear(t *testing.T) {
	t.Parallel()
	v := CompendiumView{
		Kind: "spell",
		Picks: compendium.Picks{
			"spell.school": {"evocation"}, "spell.level": {"3"},
			"spell.concentration": {"1"},
		},
		FacetCounts: map[string][]sqlc.CountFacetValuesRow{
			"spell.school":        {{Facet: "spell.school", Value: "evocation", N: 1, Matched: 1}},
			"spell.level":         {{Facet: "spell.level", Value: "3", N: 1, Matched: 1}},
			"spell.concentration": {{Facet: "spell.concentration", Value: "1", N: 1, Matched: 1}},
			"spell.ritual":        {{Facet: "spell.ritual", Value: "1", N: 1, Matched: 1}},
		},
	}
	line, ok := v.facetLineOf(enum.KindSpell)
	if !ok {
		t.Fatal("no line for the spell kind")
	}
	groups := line.Groups
	only := groups[len(groups)-1]
	if only.Label != flagsLabel || len(only.Opts) != 2 {
		t.Fatalf("flags form the last row, one chip each: %+v", only)
	}
	for _, g := range groups[:len(groups)-1] {
		if g.Label == flagsLabel {
			t.Errorf("only one flags row: %+v", groups)
		}
	}
	// Each row's clear link drops its own facets and keeps the rest.
	for _, g := range groups {
		q := hrefQuery(t, g.Clear)
		switch g.Label {
		case flagsLabel:
			if q.Has("spell.concentration") || q.Has("spell.ritual") ||
				q.Get("spell.school") == "" {
				t.Errorf("Only clear drops the flags only: %v", q)
			}
		case "School":
			if q.Has("spell.school") || q.Get("spell.level") != "3" ||
				q.Get("spell.concentration") == "" {
				t.Errorf("School clear drops school only: %v", q)
			}
		}
	}
}

// A pick no entry has any more keeps a dimmed chip, so it can be removed.
func TestFacetOptsKeepStalePick(t *testing.T) {
	t.Parallel()
	v := CompendiumView{
		Kind:  "spell",
		Picks: compendium.Picks{"spell.school": {"evocation", "gone"}},
		FacetCounts: map[string][]sqlc.CountFacetValuesRow{
			"spell.school": {{Facet: "spell.school", Value: "evocation", N: 1, Matched: 1}},
		},
	}
	var stale *facetOption
	for _, o := range v.pickedOpts("spell") {
		if o.Value == "gone" {
			stale = &o
		}
	}
	if stale == nil || !stale.On || stale.N != 0 || !strings.Contains(stale.Class, "opacity-50") {
		t.Fatalf("stale pick chip: %+v", stale)
	}
	if q := hrefQuery(t, stale.ToggleHref); q.Get("spell.school") != "evocation" {
		t.Errorf("its toggle removes it only: %v", q)
	}
}

func TestFacetGroupsNoClearWhenNothingPicked(t *testing.T) {
	t.Parallel()
	v := CompendiumView{
		Kind: "spell",
		FacetCounts: map[string][]sqlc.CountFacetValuesRow{
			"spell.school":        {{Facet: "spell.school", Value: "evocation", N: 1, Matched: 1}},
			"spell.concentration": {{Facet: "spell.concentration", Value: "1", N: 1, Matched: 1}},
		},
	}
	line, ok := v.facetLineOf(enum.KindSpell)
	if !ok || len(line.Groups) == 0 {
		t.Fatalf("got %+v", line)
	}
	for _, g := range line.Groups {
		if g.Clear != "" {
			t.Errorf("%s: nothing picked, no clear link, got %q", g.Label, g.Clear)
		}
	}
}

func TestHrefKeepsPicksOfSelectedKinds(t *testing.T) {
	t.Parallel()
	v := CompendiumView{Picks: compendium.Picks{
		"monster.size": {"large"}, "spell.level": {"3"},
	}}
	tests := []struct {
		kind string
		want map[string]string
	}{
		{
			"monster,spell",
			map[string]string{"kind": "monster,spell", "monster.size": "large", "spell.level": "3"},
		},
		{"spell", map[string]string{"kind": "spell", "spell.level": "3"}},
		{"item", map[string]string{"kind": "item"}},
		{"", map[string]string{}},
	}
	for _, tt := range tests {
		u, err := url.Parse(v.href(tt.kind, v.Picks, false))
		if err != nil {
			t.Fatal(err)
		}
		got := map[string]string{}
		for k, vals := range u.Query() {
			got[k] = vals[0]
		}
		if !maps.Equal(got, tt.want) {
			t.Errorf("kind %q: got %v, want %v", tt.kind, got, tt.want)
		}
	}
}

func renderFragment(t *testing.T, c templ.Component) string {
	t.Helper()
	var b strings.Builder
	if err := c.Render(t.Context(), &b); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

func TestCompendiumSearchSlots(t *testing.T) {
	t.Parallel()
	v := CompendiumView{
		Kind:  "spell",
		Picks: compendium.Picks{"spell.school": {"evocation"}},
		FacetCounts: map[string][]sqlc.CountFacetValuesRow{
			"spell.school": {{Facet: "spell.school", Value: "evocation", N: 1, Matched: 1}},
		},
	}
	html := renderFragment(t, CompendiumSearch(v))
	if strings.Contains(html, `data-slot="sheet`) ||
		strings.Contains(html, `data-slot="collapsible`) {
		t.Errorf("a search never swaps the sheet or a panel: %s", html)
	}
	for _, id := range []string{
		compendiumFilterCountID, compendiumSharedID, compendiumSummaryID,
		compendiumKindsID, compendiumQStateID, compendiumClearID,
	} {
		if !strings.Contains(html, `id="`+id+`"`) {
			t.Errorf("missing slot %s", id)
		}
	}
	if !strings.Contains(html, `hx-target="#`+CompendiumResultsID+`"`) ||
		strings.Contains(html, `hx-target="#`+CompendiumBrowseID+`"`) {
		t.Errorf("chip links target the results, not Browse")
	}
	for _, k := range facetKinds() {
		for _, id := range []string{facetPickedID(k), facetBodyID(k)} {
			if !strings.Contains(html, `id="`+id+`"`) {
				t.Errorf("missing slot %s", id)
			}
		}
		marker := strings.Contains(
			html,
			`id="`+facetBodyID(k)+`" hx-swap-oob="true" data-facets-on`,
		)
		if marker != (k == "spell") {
			t.Errorf("%s: facets-on marker = %v", k, marker)
		}
	}
	// The picked value is a chip in its kind's slot, removing it on click.
	i := strings.Index(html, `id="`+facetPickedID("spell")+`"`)
	slot := html[i : i+strings.Index(html[i:], `id="`+facetBodyID("spell")+`"`)]
	if !strings.Contains(slot, `aria-label="Remove evocation"`) ||
		!strings.Contains(slot, `aria-label="Clear spell filters"`) {
		t.Errorf("picked slot: %s", slot)
	}
}

func TestCompendiumBrowseHasShell(t *testing.T) {
	t.Parallel()
	v := CompendiumView{Kind: "spell", Counts: []sqlc.CountCompendiumRow{{Kind: "spell", N: 1}}}
	html := renderFragment(t, CompendiumBrowse(v))
	if !strings.Contains(html, `data-slot="sheet-content"`) ||
		!strings.Contains(html, `id="`+compendiumFiltersID+`"`) {
		t.Error("Browse holds the filter sheet")
	}
	if n := strings.Count(html, `data-slot="collapsible"`); n != len(facetKinds()) {
		t.Errorf("collapsible panels = %d, want one per facet kind (%d)", n, len(facetKinds()))
	}
}

func TestCompendiumSummary(t *testing.T) {
	t.Parallel()
	v := CompendiumView{
		Kind:   "spell",
		Picks:  compendium.Picks{"spell.school": {"evocation"}},
		Counts: []sqlc.CountCompendiumRow{{Kind: "spell", N: 3}, {Kind: "monster", N: 2}},
		FacetCounts: map[string][]sqlc.CountFacetValuesRow{
			"spell.school": {{Facet: "spell.school", Value: "evocation", N: 1, Matched: 1}},
		},
	}
	html := renderFragment(t, compendiumSummary(v))
	kind := v.selectedKinds()
	picks := v.summaryPicks()
	if len(kind) != 1 || len(picks) != 1 {
		t.Fatalf("kinds %v, picks %v", kind, picks)
	}
	for _, want := range []string{
		`aria-label="Remove spell"`, `href="` + kind[0].ToggleHref + `"`,
		`aria-label="Remove evocation"`, `href="` + picks[0].ToggleHref + `"`,
		`href="` + v.clearAllHref() + `"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("summary lacks %s: %s", want, html)
		}
	}
	// With only a kind selected the link must still change the list.
	kindOnly := CompendiumView{
		Kind: "spell", Counts: v.Counts, Query: "fire", Multi: true,
	}
	if q := hrefQuery(
		t,
		kindOnly.clearAllHref(),
	); q.Has(views.KindKey) ||
		q.Get(views.QueryKey) != "fire" ||
		q.Get(views.MultiKey) != views.MultiOn {
		t.Errorf("clear all drops the kind, keeps search and multi: %v", q)
	}
	if kindOnly.clearAllHref() == kindOnly.clearHref() {
		t.Error("clear all differs from clear filters when only a kind is selected")
	}
	empty := renderFragment(t, compendiumSummary(CompendiumView{
		Counts: []sqlc.CountCompendiumRow{{Kind: "spell", N: 3}},
	}))
	if strings.Contains(empty, "<a ") || strings.Contains(empty, "<span") {
		t.Errorf("nothing selected, the summary is empty: %s", empty)
	}
}

func TestFilterCount(t *testing.T) {
	t.Parallel()
	counts := []sqlc.CountCompendiumRow{{Kind: "spell", N: 3}, {Kind: "monster", N: 2}}
	facets := map[string][]sqlc.CountFacetValuesRow{
		"spell.school": {{Facet: "spell.school", Value: "evocation", N: 1, Matched: 1}},
		"monster.size": {{Facet: "monster.size", Value: "large", N: 1, Matched: 1}},
		"spell.level":  {{Facet: "spell.level", Value: "3", N: 1, Matched: 1}},
	}
	tests := []struct {
		name string
		v    CompendiumView
		want int
	}{
		{"nothing", CompendiumView{Counts: counts}, 0},
		{"kinds only", CompendiumView{Counts: counts, Kind: "spell,monster"}, 2},
		{"kinds and picks", CompendiumView{
			Counts: counts, Kind: "spell,monster", FacetCounts: facets,
			Picks: compendium.Picks{"spell.school": {"evocation"}, "monster.size": {"large"}},
		}, 4},
		{"picks of an unselected kind", CompendiumView{
			Counts: counts, Kind: "monster", FacetCounts: facets,
			Picks: compendium.Picks{"spell.level": {"3"}},
		}, 1},
	}
	for _, tt := range tests {
		if got := tt.v.filterCount(); got != tt.want {
			t.Errorf("%s: filterCount = %d, want %d", tt.name, got, tt.want)
		}
	}
}
