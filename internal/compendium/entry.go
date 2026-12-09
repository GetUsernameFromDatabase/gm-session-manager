// Package compendium imports rules content into compendium_entries and
// searches it. Every source is normalized into the shapes in this file, so
// no data source's own layout reaches the rest of the app.
package compendium

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"gm-session-manager/internal/dnd5e"
	"gm-session-manager/internal/enum"
)

// Kinds lists every kind in display order.
var Kinds = []enum.CompendiumKind{
	enum.KindMonster,
	enum.KindSpell,
	enum.KindItem,
	enum.KindClass,
	enum.KindSubclass,
	enum.KindSpecies,
	enum.KindBackground,
	enum.KindFeat,
	enum.KindCondition,
	enum.KindRule,
}

// PlayerKinds are the homebrew kinds players may write.
var PlayerKinds = []enum.CompendiumKind{enum.KindSpell, enum.KindItem}

// ValidKind reports whether k is a known kind.
func ValidKind(k enum.CompendiumKind) bool { return slices.Contains(Kinds, k) }

// HomebrewSource is the source_key of homebrew entries.
const HomebrewSource = "homebrew"

// MonsterImagePrefix + slug + ".png" is the first guess at the picture of a
// data folder's (open5e-api) monster: a link only, never downloaded; misses
// are hidden by the page.
// https://github.com/5e-bits/5e-srd-api/blob/main/apps/api/src/controllers/api/imageController.ts
const MonsterImagePrefix = "https://dnd-5e-api-images.s3.us-west-1.amazonaws.com/monsters/"

// Habitats are the 2024 Monster Manual habitats, in display order, without
// "Any", which filters nothing; the monster_habitats CHECK still allows it.
var Habitats = []enum.Habitat{
	enum.HabitatArctic, enum.HabitatCoastal, enum.HabitatDesert, enum.HabitatForest,
	enum.HabitatGrassland, enum.HabitatHill, enum.HabitatMountain, enum.HabitatPlanar,
	enum.HabitatSwamp, enum.HabitatUnderdark, enum.HabitatUnderwater, enum.HabitatUrban,
}

// The monster sizes, smallest first. A monster's size is free text ("Small or
// Medium"), so a size filter matches the words the text contains.
const (
	SizeTiny       = "tiny"
	SizeSmall      = "small"
	SizeMedium     = "medium"
	SizeLarge      = "large"
	SizeHuge       = "huge"
	SizeGargantuan = "gargantuan"
)

// Sizes lists the sizes in order.
var Sizes = []string{SizeTiny, SizeSmall, SizeMedium, SizeLarge, SizeHuge, SizeGargantuan}

// Entry is one normalized compendium entry ready to store.
type Entry struct {
	Kind enum.CompendiumKind
	Slug string
	Name string
	// Data is one of the *Data types below, matching Kind.
	Data any
	// Text is the plain text indexed for search.
	Text string
	// Habitats are a monster's source habitats; they seed monster_habitats
	// only while it has none (SeedMonsterHabitats).
	Habitats []enum.Habitat
}

// habitatsFrom maps source habitat names ("forest", "planar, feywild",
// "any") onto [Habitats], in display order; unknown names are dropped.
func habitatsFrom(names []string) []enum.Habitat {
	var out []enum.Habitat
	for _, h := range Habitats {
		for _, n := range names {
			n, _, _ = strings.Cut(strings.TrimSpace(n), ",")
			if strings.EqualFold(n, "any") || strings.EqualFold(n, string(h)) {
				out = append(out, h)
				break
			}
		}
	}
	return out
}

// Source describes where a set of entries came from.
type Source struct {
	Key         string
	Edition     string
	License     string
	Attribution string
	// Published is the publication date (YYYY-MM-DD), "" when unknown.
	Published string
}

// NameDesc is a named block of rules text (traits, actions, benefits).
type NameDesc struct {
	Name string `json:"name"`
	Desc string `json:"desc"`
	// Type tags a species trait (size, speed) or background benefit
	// (ability_score, skill_proficiency, tool_proficiency, equipment, feat).
	Type string `json:"type,omitempty"`
}

// MonsterAction is one statblock action.
type MonsterAction struct {
	Name string `json:"name"`
	Desc string `json:"desc"`
	// Type is action, bonus_action, reaction or legendary_action.
	Type string `json:"type"`
}

// MonsterData is a creature statblock.
type MonsterData struct {
	Size          string          `json:"size,omitempty"`
	Type          string          `json:"type,omitempty"`
	Alignment     string          `json:"alignment,omitempty"`
	AC            int             `json:"ac"`
	ACDetail      string          `json:"ac_detail,omitempty"`
	HP            int             `json:"hp"`
	HitDice       string          `json:"hit_dice,omitempty"`
	Initiative    int             `json:"initiative"`
	Speed         map[string]int  `json:"speed,omitempty"`
	Abilities     map[string]int  `json:"abilities,omitempty"`
	Saves         map[string]int  `json:"saves,omitempty"`
	Skills        map[string]int  `json:"skills,omitempty"`
	CR            string          `json:"cr,omitempty"`
	Senses        string          `json:"senses,omitempty"`
	Languages     string          `json:"languages,omitempty"`
	Resistance    string          `json:"resistances,omitempty"`
	Immunity      string          `json:"immunities,omitempty"`
	Vulnerability string          `json:"vulnerabilities,omitempty"`
	Traits        []NameDesc      `json:"traits,omitempty"`
	Actions       []MonsterAction `json:"actions,omitempty"`
	Desc          string          `json:"desc,omitempty"`
}

// SpellData is a spell.
type SpellData struct {
	Level         int      `json:"level"`
	School        string   `json:"school,omitempty"`
	CastingTime   string   `json:"casting_time,omitempty"`
	Range         string   `json:"range,omitempty"`
	Components    string   `json:"components,omitempty"`
	Duration      string   `json:"duration,omitempty"`
	Concentration bool     `json:"concentration"`
	Ritual        bool     `json:"ritual"`
	Classes       []string `json:"classes,omitempty"`
	Desc          string   `json:"desc"`
	HigherLevel   string   `json:"higher_level,omitempty"`
}

// ItemData is mundane or magic equipment, weapons and armor included.
type ItemData struct {
	Category   string `json:"category,omitempty"`
	Rarity     string `json:"rarity,omitempty"`
	Attunement bool   `json:"attunement"`
	Cost       string `json:"cost,omitempty"`
	Weight     string `json:"weight,omitempty"`
	Damage     string `json:"damage,omitempty"`
	Properties string `json:"properties,omitempty"`
	// Range is a ranged or thrown weapon's normal/long range in feet.
	Range   string `json:"range,omitempty"`
	Martial bool   `json:"martial,omitempty"`
	// Mastery is a weapon's mastery property ("Sap"), the rule entry of
	// that slug in [masteryCategory].
	Mastery string `json:"mastery,omitempty"`
	// Base is the base weapon's name for a magic item built on one ("Battleaxe").
	Base string `json:"base,omitempty"`
	// MagicAttack and MagicDamage are a magic weapon's bonuses to hit and to damage.
	MagicAttack int `json:"magic_attack,omitempty"`
	MagicDamage int `json:"magic_damage,omitempty"`
	// WeaponVariant is, for a generic magic variant that applies to weapons, what it applies
	// to in words ("weapon", "sword"); empty for every other item.
	WeaponVariant string `json:"weapon_variant,omitempty"`
	// ArmorClass is the AC as people read it; Armor is the same as numbers.
	ArmorClass string     `json:"armor_class,omitempty"`
	Armor      *ArmorData `json:"armor,omitempty"`
	Desc       string     `json:"desc"`
}

// masteryCategory is the rule category of weapon mastery properties.
const masteryCategory = "Weapon Mastery"

// WeaponMasteries are the 2024 mastery properties, as [ItemData.Mastery] names
// them; each is the rule entry of its slug.
var WeaponMasteries = []string{"Cleave", "Graze", "Nick", "Push", "Sap", "Slow", "Topple", "Vex"}

// Armor types, as the sheet's armor training names them.
const (
	ArmorLight  = dnd5e.ArmorLight
	ArmorMedium = dnd5e.ArmorMedium
	ArmorHeavy  = dnd5e.ArmorHeavy
	ArmorShield = dnd5e.ArmorShield
)

// ArmorData is a piece of armor's AC rule: Base plus the Dexterity
// modifier when AddDex, at most DexCap (0: no cap). A shield's Base adds.
type ArmorData struct {
	Type    string `json:"type"`
	Base    int    `json:"base"`
	AddDex  bool   `json:"add_dex,omitempty"`
	DexCap  int    `json:"dex_cap,omitempty"`
	StrReq  int    `json:"str_req,omitempty"`
	Stealth bool   `json:"stealth_disadvantage,omitempty"`
}

// ClassFeature is a class feature and the class levels it is gained at.
type ClassFeature struct {
	Name   string `json:"name"`
	Desc   string `json:"desc"`
	Levels []int  `json:"levels"`
	// Subclass marks the feature where the subclass is chosen.
	Subclass bool `json:"subclass,omitempty"`
}

// ClassData is a class or subclass.
type ClassData struct {
	HitDie int `json:"hit_die,omitempty"`
	// Caster is full, half, pact or none.
	Caster     string         `json:"caster"`
	Saves      []string       `json:"saves,omitempty"`
	SubclassOf string         `json:"subclass_of,omitempty"`
	Features   []ClassFeature `json:"features,omitempty"`
	// Table maps class table columns to values by class level.
	Table map[string]map[int]string `json:"table,omitempty"`
	Desc  string                    `json:"desc,omitempty"`
}

// TextData covers species, backgrounds, feats, conditions and rules: a
// description and optional named parts.
type TextData struct {
	Desc         string     `json:"desc"`
	Parts        []NameDesc `json:"parts,omitempty"`
	Prerequisite string     `json:"prerequisite,omitempty"`
	Category     string     `json:"category,omitempty"`
	// VersionOf names the species a version (a lineage filled in) copies;
	// pickers offer only the base, whose lineage choice grants more.
	VersionOf string `json:"version_of,omitempty"`
	// SubraceOf is the slug of the species a subrace (a complete entry of
	// its own) belongs to; the wizard offers it as a variant of that base.
	SubraceOf string `json:"subrace_of,omitempty"`
}

// dataFor returns an empty Data value of the right type for kind.
func dataFor(kind enum.CompendiumKind) any {
	switch kind {
	case enum.KindMonster:
		return &MonsterData{}
	case enum.KindSpell:
		return &SpellData{}
	case enum.KindItem:
		return &ItemData{}
	case enum.KindClass, enum.KindSubclass:
		return &ClassData{}
	}
	return &TextData{}
}

// DecodeData parses data_json into the type for kind.
func DecodeData(kind enum.CompendiumKind, raw string) (any, error) {
	d := dataFor(kind)
	// Link tokens become their labels; the entry page resolves its links first.
	if err := json.Unmarshal([]byte(plainText(raw)), d); err != nil {
		return nil, fmt.Errorf("compendium %s data: %w", kind, err)
	}
	return d, nil
}

// Decode is [DecodeData] for a caller that knows kind's type: an error when
// kind's type is not T.
func Decode[T any](kind enum.CompendiumKind, raw string) (*T, error) {
	d, err := DecodeData(kind, raw)
	if err != nil {
		return nil, err
	}
	t, ok := d.(*T)
	if !ok {
		return nil, fmt.Errorf("compendium %s data is %T, not %T", kind, d, t)
	}
	return t, nil
}

// encode returns data_json and the content hash covering everything stored.
func (e Entry) encode(src Source) (data, hash string, err error) {
	b, err := json.Marshal(e.Data)
	if err != nil {
		return "", "", fmt.Errorf("encode %s %s: %w", e.Kind, e.Slug, err)
	}
	h := sha256.New()
	for _, part := range []string{string(e.Kind), e.Slug, e.Name, string(b), e.Text, src.Edition, src.License, src.Attribution} {
		h.Write([]byte(part))
		h.Write([]byte{0})
	}
	return string(b), hex.EncodeToString(h.Sum(nil)), nil
}

// Slugify makes a URL-safe slug from a name.
func Slugify(name string) string {
	var b strings.Builder
	dash := false
	for _, r := range strings.ToLower(name) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
			dash = false
		case !dash && b.Len() > 0:
			b.WriteByte('-')
			dash = true
		}
	}
	return strings.TrimSuffix(b.String(), "-")
}
