package compendium

import (
	"encoding/json"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"gm-session-manager/internal/enum"
)

// FacetMatch says how a facet's picked values are matched in SQL.
type FacetMatch string

const (
	// FacetValue matches a picked value to the value at Path, or to any
	// element when it is an array (lower case).
	FacetValue FacetMatch = "value"
	// FacetWord matches when the text at Path contains the picked word.
	FacetWord FacetMatch = "word"
	// FacetHabitat matches the monster's rows in monster_habitats.
	FacetHabitat FacetMatch = "habitat"
)

// FlagOn is the one value of a flag facet.
const FlagOn = "1"

// Facet is one filter of the Browse page. An entry of Kind must match one
// picked value of every facet of its kind that has picks; entries of other
// kinds are not restricted by it.
type Facet struct {
	Kind enum.CompendiumKind
	// Name is the facet within the kind; the URL key is Key().
	Name string
	// Path is the data_json path; it comes only from this table, never from
	// a request.
	Path  string
	Match FacetMatch
	// Order lists the known values in display order (lower case, habitats as
	// stored); nil lists the counted values by name.
	Order []string
	// Flag facets are one chip, value [FlagOn].
	Flag bool
	// Domain names the values' colour set in the view ("" for none).
	Domain string
	// Labels are chip texts by value, where a value is not its own name.
	Labels map[string]string
}

// Facet domains: facets of one domain share their values' colours.
const (
	DomainSize   = "size"
	DomainClass  = "class"
	DomainRarity = "rarity"
)

// Key is the URL parameter of the facet: kind and name.
func (f Facet) Key() string { return string(f.Kind) + "." + f.Name }

func habitatNames() []string {
	out := make([]string, len(Habitats))
	for i, h := range Habitats {
		out[i] = string(h)
	}
	return out
}

func levelNames() []string {
	out := make([]string, 10)
	for i := range out {
		out[i] = strconv.Itoa(i)
	}
	return out
}

// Facets lists every facet; adding a row is all a new filter needs in Go.
var Facets = []Facet{
	{
		Kind: enum.KindMonster, Name: "size", Path: "$.size", Match: FacetWord, Order: Sizes,
		Domain: DomainSize,
	},
	{Kind: enum.KindMonster, Name: "habitat", Match: FacetHabitat, Order: habitatNames()},
	{
		Kind: enum.KindSpell, Name: "level", Path: "$.level", Match: FacetValue,
		Order: levelNames(), Labels: map[string]string{"0": "Cantrip"},
	},
	{Kind: enum.KindSpell, Name: "school", Path: "$.school", Match: FacetValue},
	{
		Kind: enum.KindSpell, Name: "class", Path: "$.classes", Match: FacetValue,
		Domain: DomainClass,
	},
	{
		Kind: enum.KindSpell, Name: "concentration", Path: "$.concentration",
		Match: FacetValue, Order: []string{FlagOn}, Flag: true,
	},
	{
		Kind: enum.KindSpell, Name: "ritual", Path: "$.ritual",
		Match: FacetValue, Order: []string{FlagOn}, Flag: true,
	},
	{
		Kind: enum.KindItem, Name: "rarity", Path: "$.rarity", Match: FacetValue,
		Order:  []string{"common", "uncommon", "rare", "very rare", "legendary", "artifact"},
		Domain: DomainRarity,
	},
	{Kind: enum.KindItem, Name: "category", Path: "$.category", Match: FacetValue},
	{
		Kind: enum.KindItem, Name: "attunement", Path: "$.attunement",
		Match: FacetValue, Order: []string{FlagOn}, Flag: true,
	},
	{
		Kind: enum.KindSubclass, Name: "class", Path: "$.subclass_of", Match: FacetValue,
		Domain: DomainClass,
	},
}

// KindFacets are the facets of one kind, in order.
func KindFacets(kind enum.CompendiumKind) []Facet {
	var out []Facet
	for _, f := range Facets {
		if f.Kind == kind {
			out = append(out, f)
		}
	}
	return out
}

// FacetDefs is the JSON the count query takes: key, path and match of the
// kind's facets.
func FacetDefs(kind enum.CompendiumKind) string {
	type def struct {
		Key   string     `json:"key"`
		Path  string     `json:"path"`
		Match FacetMatch `json:"match"`
	}
	var defs []def
	for _, f := range KindFacets(kind) {
		defs = append(defs, def{f.Key(), f.Path, f.Match})
	}
	b, _ := json.Marshal(defs)
	return string(b)
}

// Picks are the picked values by facet key.
type Picks map[string][]string

// ReadPicks reads the picks of the facets of the kinds in kindCSV; no kind
// reads none, so a hidden facet never filters.
func ReadPicks(kindCSV string, get func(string) string) Picks {
	kinds := strings.Split(kindCSV, ",")
	p := Picks{}
	for _, f := range Facets {
		if !slices.Contains(kinds, string(f.Kind)) {
			continue
		}
		var vals []string
		for v := range strings.SplitSeq(get(f.Key()), ",") {
			v = strings.TrimSpace(v)
			if v == "" {
				continue
			}
			if f.Match != FacetHabitat {
				v = strings.ToLower(v)
			}
			vals = append(vals, v)
		}
		if len(vals) > 0 {
			p[f.Key()] = vals
		}
	}
	return p
}

// facetCond is one element of Filter's JSON.
type facetCond struct {
	Key    string              `json:"key"`
	Kind   enum.CompendiumKind `json:"kind"`
	Path   string              `json:"path"`
	Match  FacetMatch          `json:"match"`
	Values []string            `json:"values"`
}

// Filter is the JSON the queries take, in [Facets] order; "" when nothing is
// picked.
func (p Picks) Filter() string {
	var conds []facetCond
	for _, f := range Facets {
		if vals := p[f.Key()]; len(vals) > 0 {
			conds = append(conds, facetCond{f.Key(), f.Kind, f.Path, f.Match, vals})
		}
	}
	if len(conds) == 0 {
		return ""
	}
	b, _ := json.Marshal(conds)
	return string(b)
}

// Encode sets each pick in q.
func (p Picks) Encode(q url.Values) {
	for k, vals := range p {
		if len(vals) > 0 {
			q.Set(k, strings.Join(vals, ","))
		}
	}
}

// ForKinds keeps the picks of facets whose kind is in kindCSV.
func (p Picks) ForKinds(kindCSV string) Picks {
	kinds := strings.Split(kindCSV, ",")
	out := Picks{}
	for _, f := range Facets {
		if vals := p[f.Key()]; len(vals) > 0 && slices.Contains(kinds, string(f.Kind)) {
			out[f.Key()] = vals
		}
	}
	return out
}
