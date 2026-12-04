package web

import (
	"errors"
	"fmt"
	"maps"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"

	"gm-session-manager/internal/compendium"
	"gm-session-manager/internal/db/sqlc"
	"gm-session-manager/internal/dnd5e"
	"gm-session-manager/internal/enum"
	"gm-session-manager/internal/route"
	"gm-session-manager/internal/web/core"
)

// Allow-list test sources: "on-book" is ticked in the test campaign;
// "off-book" (2024, so it outranks on-book) was imported after and is off.
const (
	onBook  = "on-book"
	offBook = "off-book"
)

// sourcesEnv is a campaign with the srd-mini data and on-book ticked, and
// wizard subclasses only off-book has (Off School), only on-book has (On
// School), both books have (Shared School) and homebrew has (Brew School).
func sourcesEnv(t *testing.T) testEnv {
	t.Helper()
	e := newTestEnv(t)
	ctx := t.Context()
	if _, err := compendium.Import(ctx, e.app.Store, "../compendium/testdata"); err != nil {
		t.Fatal(err)
	}
	e.source(t, onBook, "2014")
	if err := e.q().AllowAllSources(ctx, e.campaignID); err != nil {
		t.Fatal(err)
	}
	e.source(t, offBook, "2024")
	sub := func(source, slug, name string) {
		data := fmt.Sprintf(
			`{"subclass_of":"wizard","features":[{"name":"%s Trick","desc":"from %s","levels":[3]}]}`,
			name,
			source,
		)
		if err := e.upsertEntry(
			ctx,
			sqlc.UpsertCompendiumEntryParams{
				Kind:        "subclass",
				Slug:        slug,
				Name:        name,
				SourceKey:   source,
				DataJson:    data,
				ContentHash: source + slug,
			},
		); err != nil {
			t.Fatal(err)
		}
	}
	sub(offBook, "off-school", "Off School")
	sub(onBook, "on-school", "On School")
	sub(offBook, "shared-school", "Shared School")
	sub(onBook, "shared-school", "Shared School")
	sub(compendium.HomebrewSource, "brew-school", "Brew School")
	return e
}

// wizard3 gives the test character Wizard 3 with the subclass of slug at source.
func (e testEnv) wizard3(t *testing.T, name, slug, source string) {
	t.Helper()
	e.setSheet(t, dnd5e.Sheet{Classes: []dnd5e.ClassLevel{{
		Slug: "wizard", Name: "Wizard", Level: 3, HitDie: 6, Caster: dnd5e.CasterFull,
		Subclass: name, SubclassSlug: slug, SubclassSource: source,
	}}})
}

// TestCampaignSourceVisibility: pickers and lists in a campaign offer only
// ticked sources and homebrew, falling back to a ticked copy of an entry an
// unticked source outranks; the GM without a campaign sees everything.
func TestCampaignSourceVisibility(t *testing.T) {
	t.Parallel()
	e := sourcesEnv(t)
	tests := []struct {
		name     string
		campaign int64
		sub      string
		want     string // the source the picker offers; "" when hidden
	}{
		{"campaign hides an unticked source", e.campaignID, "Off School", ""},
		{"campaign falls back to the ticked copy", e.campaignID, "Shared School", onBook},
		{"campaign keeps homebrew", e.campaignID, "Brew School", compendium.HomebrewSource},
		{"campaign keeps ticked srd data", e.campaignID, "Evoker", "srd-mini"},
		{"all campaigns see the unticked source", 0, "Off School", offBook},
		{"all campaigns see the priority copy", 0, "Shared School", offBook},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			subs, err := e.q().
				ListSubclassesOf(t.Context(), sqlc.ListSubclassesOfParams{ClassSlug: "wizard", CampaignID: tt.campaign})
			if err != nil {
				t.Fatal(err)
			}
			got := ""
			if i := slices.IndexFunc(
				subs,
				func(s sqlc.ListSubclassesOfRow) bool { return s.Name == tt.sub },
			); i >= 0 {
				got = subs[i].SourceKey
			}
			if got != tt.want {
				t.Errorf("%s from %q, want %q", tt.sub, got, tt.want)
			}
		})
	}

	// Search ranks the copies itself (not through campaign_top): same answers, one copy per slug.
	for _, tt := range tests {
		t.Run("search: "+tt.name, func(t *testing.T) {
			names, _, err := compendium.Search(
				t.Context(),
				e.q(),
				tt.sub,
				"subclass",
				"",
				tt.campaign,
				50,
			)
			if err != nil {
				t.Fatal(err)
			}
			var got []string
			for _, n := range names {
				if n.Name == tt.sub {
					got = append(got, n.SourceKey)
				}
			}
			if want := []string{
				tt.want,
			}; tt.want == "" && len(got) > 0 ||
				tt.want != "" && !slices.Equal(got, want) {
				t.Errorf("%s from %q, want %q", tt.sub, got, tt.want)
			}
		})
	}

	// Choosing by name: an unticked-only subclass is refused, not dropped.
	refs := []struct {
		name     string
		campaign int64
		sub      string
		wantSlug string
		wantUser bool
	}{
		{"unticked in the campaign", e.campaignID, "Off School", "", true},
		{"ticked in the campaign", e.campaignID, "Shared School", "shared-school", false},
		{"unticked, no campaign", 0, "Off School", "off-school", false},
		{"unknown name", e.campaignID, "Nowhere School", "", false},
	}
	for _, tt := range refs {
		t.Run(tt.name, func(t *testing.T) {
			slug, _, err := subclassRef(
				t.Context(),
				e.q(),
				"wizard",
				dnd5e.ClassLevel{},
				tt.sub,
				tt.campaign,
			)
			var ue core.UserError
			if slug != tt.wantSlug || errors.As(err, &ue) != tt.wantUser ||
				err != nil && !tt.wantUser {
				t.Errorf(
					"slug %q err %v, want %q (user error %v)",
					slug,
					err,
					tt.wantSlug,
					tt.wantUser,
				)
			}
		})
	}

	// The compendium page: the campaign in the path, or every source.
	gm, player := e.token(t, enum.RoleAdmin), e.token(t, enum.RolePlayer)
	base := route.Path(route.CampaignCompendium, e.campaignID)
	pages := []struct {
		name, cookie, path string
		want, hidden       []string
	}{
		{
			"player compendium",
			player,
			base + "?kind=subclass",
			[]string{"Brew School", "Shared School"},
			[]string{"Off School"},
		},
		{
			"gm compendium in the campaign",
			gm,
			base + "?kind=subclass",
			[]string{"Brew School", "Shared School", base + route.Path(route.CompendiumEntry, "")},
			[]string{"Off School"},
		},
		{
			"gm compendium, every campaign",
			gm,
			route.Compendium + "?kind=subclass",
			[]string{"Off School", "Brew School"},
			nil,
		},
		{
			"player search",
			player,
			base + "?q=school",
			[]string{"Shared School"},
			[]string{"Off School"},
		},
		{
			"gm search in the campaign",
			gm,
			base + "?q=school",
			[]string{"Shared School"},
			[]string{"Off School"},
		},
	}
	for _, tt := range pages {
		t.Run(tt.name, func(t *testing.T) {
			w := e.do(t, http.MethodGet, tt.path, tt.cookie, nil, false)
			if w.Code != http.StatusOK {
				t.Fatalf("status %d", w.Code)
			}
			for _, s := range tt.want {
				if !strings.Contains(w.Body.String(), s) {
					t.Errorf("page lacks %q", s)
				}
			}
			for _, s := range tt.hidden {
				if strings.Contains(w.Body.String(), s) {
					t.Errorf("page shows %q", s)
				}
			}
		})
	}
}

// TestSourceOverlap: the priority card counts entries another allowed source
// also holds, the shared filter lists them, and the comparison sets the
// copies a campaign sees side by side, for the GM only.
func TestSourceOverlap(t *testing.T) {
	t.Parallel()
	e := sourcesEnv(t)
	counts := []struct {
		name     string
		campaign int64
		want     map[string]sqlc.CountSharedBySourceRow
	}{
		{"every source", 0, map[string]sqlc.CountSharedBySourceRow{
			offBook: {SourceKey: offBook, Shared: 1, Shown: 1},
			onBook:  {SourceKey: onBook, Shared: 1, Shown: 0},
		}},
		// on-book's copy is the only one the campaign sees: off-book's shared
		// entry is never shown there, and on-book shares with nothing it allows.
		{
			"campaign counts only copies it allows",
			e.campaignID,
			map[string]sqlc.CountSharedBySourceRow{
				offBook: {SourceKey: offBook, Shared: 1, Shown: 0},
			},
		},
	}
	for _, tt := range counts {
		t.Run(tt.name, func(t *testing.T) {
			_, got, err := e.app.sourcePriority(t.Context(), tt.campaign)
			if err != nil {
				t.Fatal(err)
			}
			if !maps.Equal(got, tt.want) {
				t.Errorf("counts %v, want %v", got, tt.want)
			}
		})
	}

	gm, player := e.token(t, enum.RoleAdmin), e.token(t, enum.RolePlayer)
	base := route.Path(route.CampaignCompendium, e.campaignID)
	compareSubclass := route.Compendium + route.Path(
		route.CompendiumCompare,
		"subclass",
		"shared-school",
	)
	pages := []struct {
		name, cookie, path string
		code               int
		want, hidden       []string
	}{
		{
			"card counts",
			gm,
			route.Compendium + "?tab=import",
			http.StatusOK,
			[]string{
				"1 shared with other sources, 1 of those win.",
				"1 shared with other sources, 0 of those win.",
				"?shared=on-book",
			},
			nil,
		},
		{
			"shared filter opens comparisons",
			gm,
			route.Compendium + "?shared=on-book",
			http.StatusOK,
			[]string{"1 shared, 0 shown", compareSubclass, `title="off-book › on-book"`},
			[]string{"Off School"},
		},
		{
			"kind chips stay in the shared list",
			gm,
			route.Compendium + "?shared=on-book",
			http.StatusOK,
			[]string{"kind=subclass&amp;shared=on-book", "with=off-book"},
			nil,
		},
		{
			"with narrows to one other source",
			gm,
			route.Compendium + "?shared=on-book&with=off-book",
			http.StatusOK,
			[]string{compareSubclass},
			nil,
		},
		{
			"unticked source is never first in its rows",
			gm,
			base + "?shared=off-book",
			http.StatusOK,
			[]string{"1 shared, 0 shown", `title="on-book"`},
			[]string{`title="off-book › on-book"`},
		},
		{
			"with a source sharing nothing",
			gm,
			route.Compendium + "?shared=on-book&with=srd-mini",
			http.StatusOK,
			[]string{"Nothing found"},
			[]string{compareSubclass},
		},
		{
			"player ignores the shared filter",
			player,
			base + "?shared=on-book",
			http.StatusOK,
			[]string{"Brew School"},
			[]string{route.Path(route.CompendiumCompare, "subclass", "shared-school")},
		},
		{
			"only lists the entries no other source holds",
			gm,
			route.Compendium + "?shared=on-book&only=1",
			http.StatusOK,
			[]string{"On School", "1 only here, 1 shown."},
			[]string{"Shared School", compareSubclass},
		},
		{
			"only in the campaign ignores unticked copies",
			gm,
			base + "?shared=on-book&only=1",
			http.StatusOK,
			[]string{"On School", "Shared School", "2 only here, 2 shown."},
			nil,
		},
		{
			"shared list offers the only chip",
			gm,
			route.Compendium + "?shared=on-book",
			http.StatusOK,
			[]string{"only=1&amp;shared=on-book"},
			nil,
		},
		{
			"card links a source sharing nothing to its only list",
			gm,
			route.Compendium + "?tab=import",
			http.StatusOK,
			[]string{"only=1&amp;shared=srd-mini", "Browse the entries only this source holds."},
			nil,
		},
		{
			"player ignores the only filter",
			player,
			base + "?shared=on-book&only=1",
			http.StatusOK,
			[]string{"Brew School"},
			[]string{"only here"},
		},
		{
			"comparison of every source",
			gm,
			compareSubclass,
			http.StatusOK,
			[]string{"2 copies", "off-book, 2024", "on-book, 2014", "Shown"},
			nil,
		},
		{
			"comparison in the campaign",
			gm,
			base + route.Path(route.CompendiumCompare, "subclass", "shared-school"),
			http.StatusOK,
			[]string{"1 copy,", "on-book, 2014"},
			[]string{"off-book, 2024"},
		},
		{
			"unticked-only entry",
			gm,
			base + route.Path(route.CompendiumCompare, "subclass", "off-school"),
			http.StatusNotFound,
			nil,
			nil,
		},
		{
			"unknown kind",
			gm,
			route.Compendium + route.Path(route.CompendiumCompare, "nope", "shared-school"),
			http.StatusNotFound,
			nil,
			nil,
		},
		{
			"player may not compare",
			player,
			base + route.Path(route.CompendiumCompare, "subclass", "shared-school"),
			http.StatusForbidden,
			nil,
			nil,
		},
	}
	for _, tt := range pages {
		t.Run(tt.name, func(t *testing.T) {
			w := e.do(t, http.MethodGet, tt.path, tt.cookie, nil, false)
			if w.Code != tt.code {
				t.Fatalf("status %d, want %d", w.Code, tt.code)
			}
			for _, s := range tt.want {
				if !strings.Contains(w.Body.String(), s) {
					t.Errorf("page lacks %q", s)
				}
			}
			for _, s := range tt.hidden {
				if strings.Contains(w.Body.String(), s) {
					t.Errorf("page shows %q", s)
				}
			}
		})
	}
}

// TestCompendiumAddresses: the campaign is in the compendium's path, so an
// address shows the same view to whoever opens it.
func TestCompendiumAddresses(t *testing.T) {
	t.Parallel()
	e := sourcesEnv(t)
	other, err := e.q().
		CreateCampaign(t.Context(), sqlc.CreateCampaignParams{Name: "Other", System: "dnd5e", Edition: "2024"})
	if err != nil {
		t.Fatal(err)
	}
	gm, player := e.token(t, enum.RoleAdmin), e.token(t, enum.RolePlayer)
	base := route.Path(route.CampaignCompendium, e.campaignID)
	tests := []struct {
		name, cookie, path string
		htmx               bool
		code               int
		location           string
	}{
		{
			"player sent to their campaign",
			player,
			route.Compendium + "?kind=subclass",
			false,
			http.StatusSeeOther,
			base + "?kind=subclass",
		},
		{
			"player entry sent to their campaign",
			player,
			route.Compendium + route.Path(route.CompendiumEntry, 1),
			false,
			http.StatusSeeOther,
			base + route.Path(route.CompendiumEntry, 1),
		},
		{
			"player background request stays",
			player,
			route.Compendium + route.CompendiumLookup + "?kind=spell&slug=nothing",
			true,
			http.StatusOK,
			"",
		},
		{
			"gm old campaign key moves to the path",
			gm,
			route.Compendium + "?q=school&campaign=" + fmt.Sprint(e.campaignID),
			false,
			http.StatusSeeOther,
			base + "?q=school",
		},
		{
			"gm whole compendium stays",
			gm,
			route.Compendium + "?kind=subclass",
			false,
			http.StatusOK,
			"",
		},
		{
			"player in another campaign",
			player,
			route.Path(route.CampaignCompendium, other.ID),
			false,
			http.StatusForbidden,
			"",
		},
		{
			"gm in a missing campaign",
			gm,
			route.Path(route.CampaignCompendium, 999),
			false,
			http.StatusNotFound,
			"",
		},
		{
			"gm in another campaign",
			gm,
			route.Path(route.CampaignCompendium, other.ID),
			false,
			http.StatusOK,
			"",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := e.do(t, http.MethodGet, tt.path, tt.cookie, nil, tt.htmx)
			if w.Code != tt.code || w.Header().Get("Location") != tt.location {
				t.Errorf(
					"got %d %q, want %d %q",
					w.Code,
					w.Header().Get("Location"),
					tt.code,
					tt.location,
				)
			}
		})
	}

	// Links on a campaign's compendium stay in it; the GM's switcher opens
	// the same page elsewhere.
	links := []struct {
		name, cookie, path string
		want, hidden       []string
	}{
		{
			"gm list",
			gm,
			base + "?tab=homebrew",
			[]string{
				`href="` + base + route.Path(
					route.CompendiumEntry,
					"",
				),
				`href="` + base + route.CompendiumHabitats + `"`,
				`href="` + base + route.CompendiumHomebrewNew + `"`,
				`href="` + route.Path(
					route.CampaignCompendium,
					other.ID,
				) + `?tab=homebrew"`,
				`href="` + route.Compendium + `?tab=homebrew"`,
			},
			[]string{`href="` + route.Compendium + route.Path(route.CompendiumEntry, "")},
		},
		{
			"player list has no switcher",
			player,
			base,
			[]string{`href="` + base + route.Path(route.CompendiumEntry, "")},
			[]string{`href="` + route.Compendium + `?`, "campaign-switch"},
		},
		{
			"gm whole compendium",
			gm,
			route.Compendium,
			[]string{
				`href="` + route.Compendium + route.Path(route.CompendiumEntry, ""),
				`href="` + base + `"`,
			},
			nil,
		},
	}
	for _, tt := range links {
		t.Run(tt.name, func(t *testing.T) {
			body := e.do(t, http.MethodGet, tt.path, tt.cookie, nil, false).Body.String()
			for _, s := range tt.want {
				if !strings.Contains(body, s) {
					t.Errorf("page lacks %q", s)
				}
			}
			for _, s := range tt.hidden {
				if strings.Contains(body, s) {
					t.Errorf("page has %q", s)
				}
			}
		})
	}
}

// TestCampaignSourcePicks: the player cannot pick a subclass of an unticked
// source, while a sheet already pinned to one still renders it.
func TestCampaignSourcePicks(t *testing.T) {
	t.Parallel()
	e := sourcesEnv(t)
	player := e.token(t, enum.RolePlayer)
	path := route.Path(route.CharacterSubclass, e.characterID)
	tests := []struct {
		name, sub, wantSource string
		want                  int
	}{
		{"unticked source refused", "Off School", "", http.StatusUnprocessableEntity},
		{"ticked copy used", "Shared School", onBook, http.StatusOK},
		{"homebrew allowed", "Brew School", compendium.HomebrewSource, http.StatusOK},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e.wizard3(t, "Evoker", "", "")
			form := e.do(t, http.MethodGet, path+"?class=wizard", player, nil, true)
			if form.Code != http.StatusOK || strings.Contains(form.Body.String(), "Off School") {
				t.Fatalf(
					"change form %d offers Off School: %v",
					form.Code,
					strings.Contains(form.Body.String(), "Off School"),
				)
			}
			w := e.do(
				t,
				http.MethodPost,
				path,
				player,
				url.Values{"class": {"wizard"}, "subclass": {tt.sub}},
				true,
			)
			if w.Code != tt.want {
				t.Fatalf("status %d, want %d: %s", w.Code, tt.want, w.Body)
			}
			if cl := e.sheet(t).Classes[0]; tt.want == http.StatusOK &&
				(cl.Subclass != tt.sub || cl.SubclassSource != tt.wantSource) {
				t.Errorf("class after change = %+v", cl)
			}
		})
	}

	t.Run("pinned to an unticked source still renders", func(t *testing.T) {
		e.wizard3(t, "Off School", "off-school", offBook)
		w := e.do(t, http.MethodGet, route.Path(route.Character, e.characterID), player, nil, false)
		if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "Off School") {
			t.Fatalf("sheet %d lacks Off School", w.Code)
		}
	})
}

// TestSubclassPickBySlug: two sources' subclasses of one name are separate
// choices, labelled with their source, and the picked slug decides the copy.
func TestSubclassPickBySlug(t *testing.T) {
	t.Parallel()
	e := sourcesEnv(t)
	if err := e.upsertEntry(t.Context(), sqlc.UpsertCompendiumEntryParams{
		Kind:        "subclass",
		Slug:        "shared-school-hb",
		Name:        "Shared School",
		SourceKey:   compendium.HomebrewSource,
		DataJson:    `{"subclass_of":"wizard"}`,
		ContentHash: "hb",
	}); err != nil {
		t.Fatal(err)
	}
	player := e.token(t, enum.RolePlayer)
	path := route.Path(route.CharacterSubclass, e.characterID)
	e.wizard3(t, "Evoker", "", "")
	form := e.do(t, http.MethodGet, path+"?class=wizard", player, nil, true).Body.String()
	for _, label := range []string{"Shared School · " + onBook, "Shared School · " + compendium.HomebrewSource} {
		if !strings.Contains(form, label) {
			t.Errorf("change form lacks %q", label)
		}
	}
	for slug, source := range map[string]string{"shared-school-hb": compendium.HomebrewSource, "shared-school": onBook} {
		e.wizard3(t, "Evoker", "", "")
		if w := e.do(
			t,
			http.MethodPost,
			path,
			player,
			url.Values{"class": {"wizard"}, "subclass": {slug}},
			true,
		); w.Code != http.StatusOK {
			t.Fatalf("%s: status %d: %s", slug, w.Code, w.Body)
		}
		if cl := e.sheet(t).Classes[0]; cl.Subclass != "Shared School" || cl.SubclassSlug != slug ||
			cl.SubclassSource != source {
			t.Errorf("%s: class after change = %+v", slug, cl)
		}
	}
}

// TestCampaignSourcesSet: only the GM changes the list, and never unticks a
// source someone in the campaign uses; a new campaign starts with every
// source.
func TestCampaignSourcesSet(t *testing.T) {
	t.Parallel()
	e := sourcesEnv(t)
	e.wizard3(t, "Shared School", "shared-school", onBook)
	gm, player := e.token(t, enum.RoleAdmin), e.token(t, enum.RolePlayer)
	path := route.Path(route.CampaignSources, e.campaignID)
	tests := []struct {
		name   string
		cookie string
		form   url.Values
		want   int
		on     []string // keys that must be ticked afterwards
		off    []string
	}{
		{
			"player refused",
			player,
			url.Values{"key": {offBook}, "on": {"true"}},
			http.StatusForbidden,
			nil,
			[]string{offBook},
		},
		{"no key", gm, url.Values{"on": {"true"}}, http.StatusUnprocessableEntity, nil, nil},
		{
			"tick",
			gm,
			url.Values{"key": {offBook}, "on": {"true"}},
			http.StatusOK,
			[]string{offBook},
			nil,
		},
		{
			"used source stays",
			gm,
			url.Values{"key": {offBook, onBook}},
			http.StatusConflict,
			[]string{offBook, onBook},
			nil,
		},
		{
			"untick unused",
			gm,
			url.Values{"key": {offBook}},
			http.StatusOK,
			[]string{onBook},
			[]string{offBook},
		},
		{
			"homebrew is never stored",
			gm,
			url.Values{"key": {compendium.HomebrewSource}, "on": {"true"}},
			http.StatusOK,
			nil,
			[]string{compendium.HomebrewSource},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := e.do(t, http.MethodPost, path, tt.cookie, tt.form, false)
			if w.Code != tt.want {
				t.Fatalf("status %d, want %d: %s", w.Code, tt.want, w.Body)
			}
			if tt.want == http.StatusConflict && !strings.Contains(w.Body.String(), "Alice") {
				t.Errorf("refusal does not name the user: %s", w.Body)
			}
			keys, err := e.q().ListCampaignSources(t.Context(), e.campaignID)
			if err != nil {
				t.Fatal(err)
			}
			for _, k := range tt.on {
				if !slices.Contains(keys, k) {
					t.Errorf("%s off", k)
				}
			}
			for _, k := range tt.off {
				if slices.Contains(keys, k) {
					t.Errorf("%s on", k)
				}
			}
		})
	}

	t.Run("card shows the user and locks the box", func(t *testing.T) {
		w := e.do(t, http.MethodGet, route.Path(route.Campaign, e.campaignID), gm, nil, false)
		body := w.Body.String()
		if w.Code != http.StatusOK || !strings.Contains(body, "Used by Alice") ||
			!strings.Contains(body, onBook+" is used by Alice") {
			t.Fatalf("campaign page %d lacks the used source", w.Code)
		}
	})

	t.Run("new campaign gets every source", func(t *testing.T) {
		w := e.post(t, route.Campaigns, loopbackAddr, url.Values{"name": {"Fresh"}}, gm)
		if w.Code != http.StatusSeeOther {
			t.Fatalf("create %d", w.Code)
		}
		var id int64
		if _, err := fmt.Sscanf(
			w.Header().Get("Location"),
			route.Campaigns+"/%d",
			&id,
		); err != nil {
			t.Fatal(err)
		}
		keys, _ := e.q().ListCampaignSources(t.Context(), id)
		all, _ := e.q().ListCompendiumSources(t.Context())
		if len(keys) != len(all)-1 ||
			slices.Contains(keys, compendium.HomebrewSource) { // homebrew implied
			t.Errorf("new campaign sources %v of %d", keys, len(all))
		}
	})
}
