package compendium

import (
	"database/sql"
	"errors"
	"maps"
	"slices"
	"testing"

	"gm-session-manager/internal/db"
	"gm-session-manager/internal/db/sqlc"
	"gm-session-manager/internal/enum"
)

// facetFixture stores spells, items, monsters (with habitats) and subclasses
// under one source; every name starts with the word "t" so one search finds all.
func facetFixture(t *testing.T) *db.Store {
	t.Helper()
	store := newStore(t)
	ctx := t.Context()
	if err := store.UpsertCompendiumSource(ctx, sqlc.UpsertCompendiumSourceParams{
		SourceKey: "xphb",
		Path:      "xphb",
		Hash:      "h",
		Edition:   "2024",
		Priority:  DefaultRank("xphb", "2024"),
	}); err != nil {
		t.Fatal(err)
	}
	entries := []struct {
		kind  enum.CompendiumKind
		slug  string
		data  string
		habit []enum.Habitat
	}{
		{
			enum.KindSpell,
			"zap",
			`{"level":0,"school":"evocation","classes":["wizard","sorcerer"],"concentration":false,"ritual":false}`,
			nil,
		},
		{
			enum.KindSpell,
			"fire",
			`{"level":3,"school":"evocation","classes":["wizard","sorcerer"],"concentration":false,"ritual":false}`,
			nil,
		},
		{
			enum.KindSpell,
			"bless",
			`{"level":1,"school":"enchantment","classes":["cleric","paladin"],"concentration":true,"ritual":false}`,
			nil,
		},
		{
			enum.KindSpell,
			"detect",
			`{"level":1,"school":"divination","classes":["wizard","cleric"],"concentration":true,"ritual":true}`,
			nil,
		},
		{enum.KindItem, "ring", `{"category":"ring","rarity":"rare","attunement":true}`, nil},
		{enum.KindItem, "club", `{"category":"weapon","rarity":"common","attunement":false}`, nil},
		{enum.KindItem, "wand", `{"category":"wand","rarity":"very rare","attunement":true}`, nil},
		{enum.KindMonster, "mon-a", `{"size":"Large"}`, []enum.Habitat{enum.HabitatHill}},
		{
			enum.KindMonster,
			"mon-b",
			`{"size":"Medium or Large"}`,
			[]enum.Habitat{enum.HabitatForest, enum.HabitatHill},
		},
		{enum.KindMonster, "mon-c", `{"size":"Medium"}`, []enum.Habitat{enum.HabitatForest}},
		{enum.KindSubclass, "lore", `{"subclass_of":"wizard"}`, nil},
		{enum.KindSubclass, "life", `{"subclass_of":"cleric"}`, nil},
	}
	for _, e := range entries {
		if err := store.UpsertCompendiumEntry(ctx, sqlc.UpsertCompendiumEntryParams{
			Kind: e.kind, Slug: e.slug, Name: "t " + e.slug, SourceKey: "xphb",
			DataJson: e.data, BodyText: "t", ContentHash: e.slug,
		}); err != nil {
			t.Fatal(err)
		}
		if len(e.habit) == 0 {
			continue
		}
		row, err := store.GetCompendiumEntryBySlug(ctx, sqlc.GetCompendiumEntryBySlugParams{
			Kind: e.kind, Slug: e.slug,
		})
		if err != nil {
			t.Fatal(err)
		}
		for _, h := range e.habit {
			if _, err := store.AddMonsterHabitat(ctx, sqlc.AddMonsterHabitatParams{
				EntryID: row.ID, Habitat: string(h),
			}); err != nil {
				t.Fatal(err)
			}
		}
	}
	return store
}

func TestFacetFilters(t *testing.T) {
	store := facetFixture(t)
	ctx := t.Context()
	tests := []struct {
		name  string
		kind  string
		picks map[string]string
		want  []string
	}{
		{"value", "spell", map[string]string{"spell.level": "3"}, []string{"t fire"}},
		{
			"value in an array",
			"spell",
			map[string]string{"spell.class": "cleric"},
			[]string{"t bless", "t detect"},
		},
		{
			"flag",
			"spell",
			map[string]string{"spell.concentration": "1"},
			[]string{"t bless", "t detect"},
		},
		{"other flag", "spell", map[string]string{"spell.ritual": "1"}, []string{"t detect"}},
		{
			"two values are OR",
			"spell",
			map[string]string{"spell.level": "0,3"},
			[]string{"t fire", "t zap"},
		},
		{
			"two facets are AND",
			"spell",
			map[string]string{"spell.class": "wizard", "spell.level": "1"},
			[]string{"t detect"},
		},
		{
			"two facets are AND again",
			"spell",
			map[string]string{"spell.class": "wizard", "spell.school": "evocation"},
			[]string{"t fire", "t zap"},
		},
		{"nothing matches", "spell", map[string]string{"spell.level": "9"}, nil},
		{
			"item rarity",
			"item",
			map[string]string{"item.rarity": "rare,common"},
			[]string{"t club", "t ring"},
		},
		{
			"item attunement",
			"item",
			map[string]string{"item.attunement": "1"},
			[]string{"t ring", "t wand"},
		},
		{"item category", "item", map[string]string{"item.category": "weapon"}, []string{"t club"}},
		{
			"word",
			"monster",
			map[string]string{"monster.size": "large"},
			[]string{"t mon-a", "t mon-b"},
		},
		{
			"words are OR",
			"monster",
			map[string]string{"monster.size": "large,medium"},
			[]string{"t mon-a", "t mon-b", "t mon-c"},
		},
		{
			"habitat",
			"monster",
			map[string]string{"monster.habitat": "Hill"},
			[]string{"t mon-a", "t mon-b"},
		},
		{
			"habitat and word",
			"monster",
			map[string]string{"monster.habitat": "Forest", "monster.size": "large"},
			[]string{"t mon-b"},
		},
		{"subclass", "subclass", map[string]string{"subclass.class": "cleric"}, []string{"t life"}},
		{
			"mixed kinds restrict each its own", "monster,spell",
			map[string]string{"spell.level": "3"},
			[]string{"t fire", "t mon-a", "t mon-b", "t mon-c"},
		},
		{
			"mixed kinds, both picked", "monster,spell",
			map[string]string{"spell.level": "3", "monster.size": "large"},
			[]string{"t fire", "t mon-a", "t mon-b"},
		},
		{
			"unselected kind's picks are dropped", "spell",
			map[string]string{"monster.size": "large"},
			[]string{"t bless", "t detect", "t fire", "t zap"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			facets := ReadPicks(tt.kind, func(k string) string { return tt.picks[k] }).Filter()
			rows, err := store.ListCompendiumByKind(ctx, sqlc.ListCompendiumByKindParams{
				Kind: tt.kind, Facets: facets, PageSize: 50,
			})
			if err != nil {
				t.Fatal(err)
			}
			var list []string
			ids := map[int64]bool{}
			for _, r := range rows {
				list = append(list, r.Name)
				ids[r.ID] = true
			}
			if !slices.Equal(list, tt.want) {
				t.Errorf("list: got %v, want %v", list, tt.want)
			}

			names, text, err := Search(ctx, store.Queries, "t", tt.kind, facets, 0, 50)
			if err != nil {
				t.Fatal(err)
			}
			var found []string
			for _, r := range append(names, text...) {
				found = append(found, r.Name)
			}
			slices.Sort(found)
			if !slices.Equal(found, tt.want) {
				t.Errorf("search: got %v, want %v", found, tt.want)
			}

			for range 5 {
				id, err := store.RandomCompendiumEntry(ctx, sqlc.RandomCompendiumEntryParams{
					Kind: tt.kind, Facets: facets,
				})
				if len(tt.want) == 0 {
					if !errors.Is(err, sql.ErrNoRows) {
						t.Fatalf("random of an empty set: %d, %v", id, err)
					}
					continue
				}
				if err != nil || !ids[id] {
					t.Fatalf(
						"random: %d, %v; want one of %v",
						id,
						err,
						slices.Collect(maps.Keys(ids)),
					)
				}
			}
		})
	}
}

func TestCountFacetValues(t *testing.T) {
	store := facetFixture(t)
	count := func(kind enum.CompendiumKind, picks map[string]string) map[string]sqlc.CountFacetValuesRow {
		t.Helper()
		facets := ReadPicks(string(kind), func(k string) string { return picks[k] }).Filter()
		rows, err := store.CountFacetValues(t.Context(), sqlc.CountFacetValuesParams{
			Facets: facets, Defs: FacetDefs(kind), Kind: string(kind),
		})
		if err != nil {
			t.Fatal(err)
		}
		out := map[string]sqlc.CountFacetValuesRow{}
		for _, r := range rows {
			out[r.Facet+"="+r.Value] = r
		}
		return out
	}
	tests := []struct {
		name  string
		kind  enum.CompendiumKind
		picks map[string]string
		want  map[string][2]int64 // key=value -> n, matched
	}{
		{
			"no picks: matched is n", enum.KindSpell, nil,
			map[string][2]int64{
				"spell.level=1": {2, 2}, "spell.class=wizard": {3, 3},
				"spell.concentration=1": {2, 2}, "spell.concentration=0": {2, 2},
			},
		},
		{
			"a facet's own pick does not narrow its counts", enum.KindSpell,
			map[string]string{"spell.class": "wizard"},
			map[string][2]int64{
				"spell.class=wizard": {3, 3}, "spell.class=cleric": {2, 2},
				"spell.level=1": {2, 1}, "spell.level=3": {1, 1},
				"spell.concentration=1": {2, 1}, "spell.concentration=0": {2, 2},
			},
		},
		{
			"two facets narrow each other's counts", enum.KindSpell,
			map[string]string{"spell.class": "wizard", "spell.level": "1"},
			map[string][2]int64{
				"spell.class=cleric": {2, 2}, "spell.class=wizard": {3, 1},
				"spell.level=0": {1, 1}, "spell.level=1": {2, 1},
			},
		},
		{
			"habitats and size texts", enum.KindMonster,
			map[string]string{"monster.size": "large"},
			map[string][2]int64{
				"monster.habitat=Hill": {2, 2}, "monster.habitat=Forest": {2, 1},
				// The size rows are whole texts, and "medium" shows the size pick
				// does not narrow its own facet.
				"monster.size=medium": {1, 1}, "monster.size=large": {1, 1},
				"monster.size=medium or large": {1, 1},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := count(tt.kind, tt.picks)
			for k, w := range tt.want {
				if r, ok := got[k]; !ok || r.N != w[0] || r.Matched != w[1] {
					t.Errorf("%s: got %+v, want n %d matched %d", k, r, w[0], w[1])
				}
			}
		})
	}
}

func TestReadPicks(t *testing.T) {
	all := map[string]string{
		"spell.level":     " 3, 1,,",
		"spell.school":    "Evocation",
		"monster.size":    "Large",
		"monster.habitat": "Hill, forest",
		"habitat":         "Hill",
	}
	get := func(k string) string { return all[k] }
	tests := []struct {
		name, kinds, want string
	}{
		{"no kind reads none", "", ""},
		{"kind without picks", "item", ""},
		{
			"only the selected kinds, in table order",
			"spell",
			`[{"key":"spell.level","kind":"spell","path":"$.level","match":"value","values":["3","1"]},` +
				`{"key":"spell.school","kind":"spell","path":"$.school","match":"value","values":["evocation"]}]`,
		},
		{
			"habitats keep their case",
			"monster",
			`[{"key":"monster.size","kind":"monster","path":"$.size","match":"word","values":["large"]},` +
				`{"key":"monster.habitat","kind":"monster","path":"","match":"habitat","values":["Hill","forest"]}]`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ReadPicks(tt.kinds, get).Filter(); got != tt.want {
				t.Errorf("got %s, want %s", got, tt.want)
			}
		})
	}
}
