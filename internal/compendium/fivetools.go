package compendium

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"gm-session-manager/internal/dnd5e"
	"gm-session-manager/internal/enum"
)

// 5e.tools refuses server fetches and builds its pages in the browser, so
// a 5e.tools bestiary link is read from the same data on the 5etools
// GitHub mirror, one JSON file per book.

const (
	fiveToolsImages = "https://raw.githubusercontent.com/5etools-mirror-3/5etools-img/main/bestiary/"
	// ftBestiaryDir is the mirror's folder of bestiary files, under [fiveToolsBase].
	ftBestiaryDir = "bestiary/"
)

// 5etools JSON keys, entry types and tags shared by the importers.
const (
	keyName            = "name"
	keyType            = "type"
	keyTable           = "table"
	keyCreature        = "creature"
	keyItem            = "item"
	keyRace            = "race"
	keyBackground      = "background"
	keyClassFeature    = "classFeature"
	keyArmor           = "armor"
	keyWeapon          = "weapon"
	keySpell           = "spell"
	keySubclass        = "subclass"
	keySubclassFeature = "subclassFeature"

	keyEntries         = "entries"
	keySource          = "source"
	keyCondition       = "condition"
	keyFeat            = "feat"
	keyItemMastery     = "itemMastery"
	keyStatus          = "status"
	keyDisease         = "disease"
	keyClass           = "class"
	keyItemGroup       = "itemGroup"
	keyItemProperty    = "itemProperty"
	keyTrap            = "trap"
	keyVariantRule     = "variantrule"
	keySubrace         = "subrace"
	keyMonster         = "monster"
	keyBaseItem        = "baseitem"
	keyMagicVariant    = "magicvariant"
	keyMonsterFluff    = "monsterFluff"
	keySpellFluff      = "spellFluff"
	keyItemFluff       = "itemFluff"
	keyRaceFluff       = "raceFluff"
	keyBackgroundFluff = "backgroundFluff"

	keyList               = "list"
	keyRefClassFeature    = "refClassFeature"
	keyRefSubclassFeature = "refSubclassFeature"
	keyRefOptFeature      = "refOptionalfeature"
	keyOptionalFeature    = "optionalfeature"
	keyBonus              = "bonus"
	keyBonusSpeed         = "bonusSpeed"
	keyDice               = "dice"

	keySpecial = "special"
	keyPreNote = "preNote"
	keyNote    = "note"

	keyWeaponCategory = "weaponCategory"
	keyScfType        = "scfType"
	keyShield         = "shield"
	keyDmg1           = "dmg1"
	keyDmg2           = "dmg2"
	keyDmgType        = "dmgType"
	keyProperty       = "property"
	keyRange          = "range"
	keyAC             = "ac"
	keyStrength       = "strength"
	keyStealth        = "stealth"
	keyWeight         = "weight"
	keyMastery        = "mastery"

	keyHidden           = "hidden"
	keyMax              = "max"
	keyChoose           = "choose"
	keyLevel            = "level"
	keyAbility          = "ability"
	keyProficiency      = "proficiency"
	keyOther            = "other"
	keySpellcasting     = "spellcasting"
	keySpellcasting2020 = "spellcasting2020"
	keySpellcastingFeat = "spellcastingFeature"
	keySpellcastingPrep = "spellcastingPrepared"

	keyCopy            = "_copy"
	keyMod             = "_mod"
	keyVersions        = "_versions"
	keyAbstract        = "_abstract"
	keyImplementations = "_implementations"
	keyVariables       = "_variables"
	keyModAll          = "*"
	keyRemove          = "remove"

	keyPage           = "page"
	keyHasFluff       = "hasFluff"
	keyHasFluffImages = "hasFluffImages"
	keyHasToken       = "hasToken"
	keySrd            = "srd"
	keySrd52          = "srd52"
	keyBasicRules     = "basicRules"
	keyBasicRules2024 = "basicRules2024"
	keyReprintedAs    = "reprintedAs"
	keyOtherSources   = "otherSources"

	keyMartial = "martial"
	keyNone    = "none"

	// _mod operations.
	modReplaceTxt = "replaceTxt"
	modAppendArr  = "appendArr"
	modPrependArr = "prependArr"
	modInsertArr  = "insertArr"
	modRemoveArr  = "removeArr"
	modReplaceArr = "replaceArr"

	// Reference and statblock tags ({@atk mw}), read by [stripTags].
	keyAction               = "action"
	keySense                = "sense"
	keySkill                = "skill"
	keyDeity                = "deity"
	keyHazard               = "hazard"
	keyObject               = "object"
	keyLanguage             = "language"
	keyOptFeature           = "optfeature"
	keyScaleDice            = "scaledice"
	keyScaleDamage          = "scaledamage"
	keyAtk                  = "atk"
	keyAtkr                 = "atkr"
	keyH                    = "h"
	keyHom                  = "hom"
	keyHit                  = "hit"
	keyD20                  = "d20"
	keyDC                   = "dc"
	keyRecharge             = "recharge"
	keyActSave              = "actSave"
	keyActSaveFail          = "actSaveFail"
	keyActSaveSuccess       = "actSaveSuccess"
	keyActSaveSuccessOrFail = "actSaveSuccessOrFail"
	keyActTrigger           = "actTrigger"
	keyActResponse          = "actResponse"
	keyChance               = "chance"

	// Monster fields that name damage and condition lists.
	keyResist          = "resist"
	keyVulnerable      = "vulnerable"
	keyImmune          = "immune"
	keyConditionImmune = "conditionImmune"
)

// 5etools range and duration types, and the distance units and duration
// endings they carry.
const (
	rangeSpecial      = "special"
	rangePoint        = "point"
	distFeet          = "feet"
	distMiles         = "miles"
	durationInstant   = "instant"
	durationTimed     = "timed"
	durationPermanent = "permanent"
	endsDispel        = "dispel"
	endsTrigger       = "trigger"
	endsDischarge     = "discharge"
)

// Alignment words of [ftAlignments].
const (
	alignNeutral   = "neutral"
	alignLawful    = "lawful"
	alignChaotic   = "chaotic"
	alignGood      = "good"
	alignEvil      = "evil"
	alignUnaligned = "unaligned"
	alignAny       = "any alignment"
)

var fiveToolsSite = Site{
	Key:     "5etools",
	Name:    "5e.tools bestiary",
	Home:    "https://5e.tools/bestiary.html",
	Imports: "monsters of every book, with a picture when it has one",
	Note:    "5e.tools blocks the server, so the monster is read from the 5etools GitHub mirror instead.",
	NoteURL: "https://github.com/5etools-mirror-3/5etools-src/tree/main/data/bestiary",
	hosts:   []string{"5e.tools", "www.5e.tools"},
	page:    fiveToolsPage,
	check: func(page string) (enum.CompendiumKind, error) {
		if !reFiveToolsPage.MatchString(page) {
			return "", errors.New(
				"5e.tools blocks the server, so only bestiary (monster) links can be read, like https://5e.tools/bestiary/howler-mtf.html",
			)
		}
		return enum.KindMonster, nil
	},
	link: func(page string) string {
		src, name, _ := strings.Cut(page, "/")
		return "https://5e.tools/bestiary/" + name + "-" + src + ".html"
	},
	load: func(ctx context.Context, page string) (string, string, Entry, error) {
		src, name, _ := strings.Cut(page, "/")
		m := &mirror{ctx: ctx, files: map[string]json.RawMessage{}}
		idx, err := m.index(ftBestiaryDir + "index.json")
		if err != nil {
			return "", "", Entry{}, err
		}
		// book is a book's bestiary file, nil if it has none. Links write
		// the book's code in lower case, the index as the data does.
		book := func(src string) (json.RawMessage, error) {
			for code, file := range idx {
				if strings.EqualFold(code, src) {
					return m.get(ftBestiaryDir + file)
				}
			}
			return nil, nil
		}
		body, err := book(src)
		if err != nil {
			return "", "", Entry{}, err
		}
		if body == nil {
			return "", "", Entry{}, fmt.Errorf("5etools: no bestiary for the book %q", src)
		}
		return ParseFiveTools(body, name, book)
	},
	edition: func(page string) string {
		// The 2024 books' codes start with X (XMM, XPHB).
		if strings.HasPrefix(page, "x") {
			return "2024"
		}
		return "2014"
	},
}

var reFiveToolsPage = regexp.MustCompile(`^[a-z0-9]+/[a-z0-9]+(?:-[a-z0-9]+)*$`)

// fiveToolsPage is "<book>/<name slug>" of /bestiary/<name>-<book>.html or
// /bestiary.html#<name>_<book>.
func fiveToolsPage(u *url.URL) string {
	var name, src string
	if file, ok := strings.CutPrefix(u.Path, "/bestiary/"); ok {
		file = strings.TrimSuffix(file, ".html")
		if i := strings.LastIndex(file, "-"); i > 0 {
			name, src = file[:i], file[i+1:]
		}
	} else if u.Path == "/bestiary.html" {
		frag, _, _ := strings.Cut(u.Fragment, ",")
		if i := strings.LastIndex(frag, "_"); i > 0 {
			name, src = frag[:i], frag[i+1:]
		}
	}
	return strings.ToLower(src) + "/" + Slugify(name)
}

type ftMonster struct {
	Name      string            `json:"name"`
	Source    string            `json:"source"`
	Page      int               `json:"page"`
	Size      []string          `json:"size"`
	Type      json.RawMessage   `json:"type"`
	Alignment []json.RawMessage `json:"alignment"`
	AC        []json.RawMessage `json:"ac"`
	HP        struct {
		Average int    `json:"average"`
		Formula string `json:"formula"`
		Special string `json:"special"`
	} `json:"hp"`
	Speed           map[string]json.RawMessage `json:"speed"`
	Str             int                        `json:"str"`
	Dex             int                        `json:"dex"`
	Con             int                        `json:"con"`
	Int             int                        `json:"int"`
	Wis             int                        `json:"wis"`
	Cha             int                        `json:"cha"`
	Save            map[string]string          `json:"save"`
	Skill           map[string]json.RawMessage `json:"skill"`
	Senses          []string                   `json:"senses"`
	Passive         json.RawMessage            `json:"passive"`
	Languages       []string                   `json:"languages"`
	CR              json.RawMessage            `json:"cr"`
	Resist          []json.RawMessage          `json:"resist"`
	Immune          []json.RawMessage          `json:"immune"`
	ConditionImmune []json.RawMessage          `json:"conditionImmune"`
	Vulnerable      []json.RawMessage          `json:"vulnerable"`
	Trait           []ftEntry                  `json:"trait"`
	Spellcasting    []ftSpellcasting           `json:"spellcasting"`
	Action          []ftEntry                  `json:"action"`
	Bonus           []ftEntry                  `json:"bonus"`
	Reaction        []ftEntry                  `json:"reaction"`
	Legendary       []ftEntry                  `json:"legendary"`
	HasFluffImages  bool                       `json:"hasFluffImages"`
	HasToken        bool                       `json:"hasToken"`
	Initiative      json.RawMessage            `json:"initiative"`
	Environment     []string                   `json:"environment"`
}

// crProficiency is a creature's proficiency bonus by challenge rating;
// fractions and 0 give +2.
func crProficiency(cr string) int {
	n, _ := strconv.Atoi(cr)
	return max(2, (n+7)/4)
}

type ftEntry struct {
	Name    string            `json:"name"`
	Entries []json.RawMessage `json:"entries"`
}

type ftSpellcasting struct {
	Name          string                     `json:"name"`
	HeaderEntries []json.RawMessage          `json:"headerEntries"`
	FooterEntries []json.RawMessage          `json:"footerEntries"`
	Will          []string                   `json:"will"`
	Daily         map[string][]string        `json:"daily"`
	Spells        map[string]json.RawMessage `json:"spells"`
	DisplayAs     string                     `json:"displayAs"`
}

var ftSizes = map[string]string{
	"T": "Tiny",
	"S": "Small",
	"M": "Medium",
	"L": "Large",
	"H": "Huge",
	"G": "Gargantuan",
}

var ftAlignments = map[string]string{
	"L": alignLawful, "N": alignNeutral, "C": alignChaotic, "G": alignGood, "E": alignEvil,
	"U": alignUnaligned, "A": alignAny, "NX": alignNeutral, "NY": alignNeutral,
}

// ParseFiveTools normalizes the monster named like slug in a bestiary
// file into an entry, returning its book and picture link. A monster that
// copies another is resolved as the book import does: against this file,
// then against the bestiary file of another book that other returns (nil
// when there is none).
func ParseFiveTools(
	body []byte,
	slug string,
	other func(src string) (json.RawMessage, error),
) (book, image string, e Entry, err error) {
	var file struct {
		Monster []json.RawMessage `json:"monster"`
	}
	if err := json.Unmarshal(body, &file); err != nil {
		return "", "", Entry{}, fmt.Errorf("5etools: %w", err)
	}
	var raw json.RawMessage
	var name string
	for _, r := range file.Monster {
		var n ftNamed
		if json.Unmarshal(r, &n) == nil && Slugify(n.Name) == slug {
			raw, name = r, n.Name
			break
		}
	}
	if raw == nil {
		return "", "", Entry{}, fmt.Errorf("5etools: no monster %q in that book", slug)
	}
	m, err := ftResolveMonster(body, raw, other)
	if errors.Is(err, errCopy) {
		return "", "", Entry{}, fmt.Errorf(
			"5etools: %s copies another monster that could not be read; import that one instead",
			name,
		)
	}
	if err != nil {
		return "", "", Entry{}, fmt.Errorf("5etools: %w", err)
	}
	d := m.data()
	book = m.Source
	if m.Page > 0 {
		book += fmt.Sprintf(" p. %d", m.Page)
	}
	return book, m.image(), Entry{
		Kind:     enum.KindMonster,
		Slug:     slug,
		Name:     m.Name,
		Data:     d,
		Text:     plainText(d.searchText()),
		Habitats: habitatsFrom(m.Environment),
	}, nil
}

// ftResolveMonster decodes raw, a record of the bestiary file body, with
// its _copy applied ([copyTargets], then [ftResolve]).
func ftResolveMonster(
	body, raw json.RawMessage,
	other func(string) (json.RawMessage, error),
) (ftMonster, error) {
	targets, err := copyTargets(map[string][]json.RawMessage{keyMonster: {raw}}, body, other)
	var syntax *json.SyntaxError
	var typ *json.UnmarshalTypeError
	if errors.As(err, &syntax) || errors.As(err, &typ) {
		return ftMonster{}, errCopy // another book's file is not a bestiary
	}
	if err != nil {
		return ftMonster{}, err
	}
	var rec ftRec
	if err := json.Unmarshal(raw, &rec); err != nil {
		return ftMonster{}, err
	}
	var recs []ftRec
	for _, t := range targets[keyMonster] {
		var r ftRec
		if json.Unmarshal(t, &r) == nil {
			recs = append(recs, r)
		}
	}
	res, err := ftResolve(copyIndex(recs), rec, 0)
	if err != nil {
		return ftMonster{}, errCopy // a malformed _mod too
	}
	return ftDecode[ftMonster](res)
}

// image is the monster's picture link, or "" when 5etools has none.
func (m *ftMonster) image() string {
	switch {
	case m.HasFluffImages:
		return fiveToolsImages + url.PathEscape(m.Source) + "/" + url.PathEscape(m.Name) + ".webp"
	case m.HasToken:
		return fiveToolsImages + "tokens/" + url.PathEscape(m.Source) + "/" +
			url.PathEscape(m.Name) + ".webp"
	}
	return ""
}

// data normalizes the statblock.
func (m *ftMonster) data() MonsterData {
	d := MonsterData{
		Type:    ftType(m.Type),
		HP:      m.HP.Average,
		HitDice: m.HP.Formula,
		Speed:   map[string]int{},
		Saves:   map[string]int{},
		Skills:  map[string]int{},
		Abilities: map[string]int{
			dnd5e.Str: m.Str,
			dnd5e.Dex: m.Dex,
			dnd5e.Con: m.Con,
			dnd5e.Int: m.Int,
			dnd5e.Wis: m.Wis,
			dnd5e.Cha: m.Cha,
		},
		Senses: plainTags(
			strings.Join(m.Senses, ", "),
		),
		Languages:     plainTags(strings.Join(m.Languages, ", ")),
		Resistance:    ftList(m.Resist, keyResist),
		Vulnerability: ftList(m.Vulnerable, keyVulnerable),
		Immunity: joinNonEmpty(
			"; ",
			ftList(m.Immune, keyImmune),
			ftList(m.ConditionImmune, keyConditionImmune),
		),
		Initiative: abilityMod(m.Dex),
	}
	var sizes []string
	for _, s := range m.Size {
		sizes = append(sizes, ftSizes[s])
	}
	d.Size = strings.Join(sizes, " or ")
	var align []string
	for _, raw := range m.Alignment {
		var s string
		if json.Unmarshal(raw, &s) == nil {
			align = append(align, ftAlignments[s])
		}
	}
	d.Alignment = strings.Join(align, " ")
	if len(m.AC) > 0 {
		var ac struct {
			AC   int      `json:"ac"`
			From []string `json:"from"`
		}
		if json.Unmarshal(m.AC[0], &d.AC) != nil && json.Unmarshal(m.AC[0], &ac) == nil {
			d.AC, d.ACDetail = ac.AC, plainTags(strings.Join(ac.From, ", "))
		}
	}
	if m.HP.Special != "" {
		d.HitDice = m.HP.Special
	}
	for mode, raw := range m.Speed {
		var n int
		var o struct {
			Number int `json:"number"`
		}
		if json.Unmarshal(raw, &n) == nil || json.Unmarshal(raw, &o) == nil && o.Number > 0 {
			d.Speed[mode] = max(n, o.Number)
		}
	}
	for k, v := range m.Save {
		d.Saves[k], _ = strconv.Atoi(strings.TrimPrefix(v, "+"))
	}
	for k, raw := range m.Skill {
		var v string
		if json.Unmarshal(raw, &v) == nil {
			d.Skills[Slugify(k)], _ = strconv.Atoi(strings.TrimPrefix(v, "+"))
		}
	}
	var passive any
	if json.Unmarshal(m.Passive, &passive) == nil && passive != nil {
		d.Senses = joinNonEmpty(", ", d.Senses, fmt.Sprintf("passive Perception %v", passive))
	}
	var cr struct {
		CR string `json:"cr"`
	}
	if json.Unmarshal(m.CR, &d.CR) != nil && json.Unmarshal(m.CR, &cr) == nil {
		d.CR = cr.CR
	}
	// 2024 statblocks give a bonus, or proficiency (1) or expertise (2) in initiative.
	var ini struct {
		Proficiency int `json:"proficiency"`
	}
	if json.Unmarshal(m.Initiative, &d.Initiative) != nil &&
		json.Unmarshal(m.Initiative, &ini) == nil {
		d.Initiative += ini.Proficiency * crProficiency(d.CR)
	}
	for _, t := range m.Trait {
		d.Traits = append(d.Traits, NameDesc{Name: plainTags(t.Name), Desc: ftEntries(t.Entries)})
	}
	for _, s := range m.Spellcasting {
		desc := ftSpells(s)
		if s.DisplayAs == monsterAction {
			d.Actions = append(
				d.Actions,
				MonsterAction{Name: s.Name, Desc: desc, Type: monsterAction},
			)
		} else {
			d.Traits = append(d.Traits, NameDesc{Name: s.Name, Desc: desc})
		}
	}
	for i, list := range [][]ftEntry{m.Action, m.Bonus, m.Reaction, m.Legendary} {
		for _, a := range list {
			d.Actions = append(
				d.Actions,
				MonsterAction{
					Name: plainTags(a.Name),
					Desc: ftEntries(a.Entries),
					Type: actionTypes[i],
				},
			)
		}
	}
	return d
}

// ftType is "fiend (demon)" from "fiend" or {"type":"fiend","tags":["demon"]},
// and "celestial, fey or fiend" from {"type":{"choose":[…]}}.
func ftType(raw json.RawMessage) string {
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return s
	}
	var t struct {
		Type json.RawMessage   `json:"type"`
		Tags []json.RawMessage `json:"tags"`
	}
	if json.Unmarshal(raw, &t) != nil {
		return ""
	}
	var choose struct {
		Choose []string `json:"choose"`
	}
	if json.Unmarshal(t.Type, &s) != nil && json.Unmarshal(t.Type, &choose) == nil &&
		len(choose.Choose) > 0 {
		n := len(choose.Choose)
		s = joinNonEmpty(" or ", strings.Join(choose.Choose[:n-1], ", "), choose.Choose[n-1])
	}
	var tags []string
	for _, raw := range t.Tags {
		var tag string
		if json.Unmarshal(raw, &tag) == nil {
			tags = append(tags, tag)
		}
	}
	if len(tags) > 0 {
		s += " (" + strings.Join(tags, ", ") + ")"
	}
	return s
}

// ftList is a damage or condition list: names, or groups with a note
// ({"resist":[…],"note":"from nonmagical attacks"}), or special text.
func ftList(raws []json.RawMessage, key string) string {
	var simple, groups []string
	for _, raw := range raws {
		var s string
		if json.Unmarshal(raw, &s) == nil {
			simple = append(simple, s)
			continue
		}
		var g map[string]json.RawMessage
		if json.Unmarshal(raw, &g) != nil {
			continue
		}
		var special, pre, note string
		_ = json.Unmarshal(g[keySpecial], &special)
		_ = json.Unmarshal(g[keyPreNote], &pre)
		_ = json.Unmarshal(g[keyNote], &note)
		var inner []json.RawMessage
		_ = json.Unmarshal(g[key], &inner)
		groups = append(
			groups,
			strings.Join(
				strings.Fields(strings.Join([]string{pre, special, ftList(inner, key), note}, " ")),
				" ",
			),
		)
	}
	return plainTags(joinNonEmpty("; ", append([]string{strings.Join(simple, ", ")}, groups...)...))
}

// ftEntries is entries as Markdown paragraphs.
func ftEntries(raws []json.RawMessage) string {
	var out []string
	for _, raw := range raws {
		if t := ftEntry1(raw); t != "" {
			out = append(out, t)
		}
	}
	return strings.Join(out, "\n\n")
}

// ftEntry1 is one entry: text, a list, or named entries.
func ftEntry1(raw json.RawMessage) string {
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return stripTags(s)
	}
	var o struct {
		Type    string              `json:"type"`
		Name    string              `json:"name"`
		Entry   json.RawMessage     `json:"entry"`
		Entries []json.RawMessage   `json:"entries"`
		Items   []json.RawMessage   `json:"items"`
		Caption string              `json:"caption"`
		Labels  []string            `json:"colLabels"`
		Rows    [][]json.RawMessage `json:"rows"`
	}
	if json.Unmarshal(raw, &o) != nil {
		return ""
	}
	if o.Type == keyTable {
		return ftTable(o.Caption, o.Labels, o.Rows)
	}
	body := ftEntries(o.Entries)
	if o.Entry != nil {
		body = ftEntry1(o.Entry)
	}
	if o.Type == keyList {
		var items []string
		for _, it := range o.Items {
			items = append(items, "- "+ftEntry1(it))
		}
		body = strings.Join(items, "\n")
	}
	if o.Name != "" {
		return "**" + strings.TrimSuffix(plainTags(o.Name), ".") + ".** " + body
	}
	return body
}

// ftSpells is a spellcasting block as text.
func ftSpells(s ftSpellcasting) string {
	lines := []string{ftEntries(s.HeaderEntries)}
	if len(s.Will) > 0 {
		lines = append(lines, "At will: "+stripTags(strings.Join(s.Will, ", ")))
	}
	for _, k := range slices.Sorted(maps.Keys(s.Daily)) {
		// "1e" is once a day each.
		n, each := strings.CutSuffix(k, "e")
		label := n + "/day"
		if each {
			label += " each"
		}
		lines = append(lines, label+": "+stripTags(strings.Join(s.Daily[k], ", ")))
	}
	for _, k := range slices.Sorted(maps.Keys(s.Spells)) {
		var lvl struct {
			Slots  int      `json:"slots"`
			Spells []string `json:"spells"`
		}
		if json.Unmarshal(s.Spells[k], &lvl) != nil {
			continue
		}
		label := "Level " + k
		if k == "0" {
			label = "Cantrips"
		} else if lvl.Slots > 0 {
			label += fmt.Sprintf(" (%d slots)", lvl.Slots)
		}
		lines = append(lines, label+": "+stripTags(strings.Join(lvl.Spells, ", ")))
	}
	lines = append(lines, ftEntries(s.FooterEntries))
	return strings.TrimSpace(joinNonEmpty("\n\n", lines...))
}

var reTag = regexp.MustCompile(`\{@(\w+)(?: ([^{}]*))?\}`)

var ftAttacks = map[string]string{
	"mw":    "Melee Weapon Attack:",
	"rw":    "Ranged Weapon Attack:",
	"mw,rw": "Melee or Ranged Weapon Attack:",
	"ms":    "Melee Spell Attack:",
	"rs":    "Ranged Spell Attack:",
	"ms,rs": "Melee or Ranged Spell Attack:",
	"m":     "Melee Attack Roll:",
	"r":     "Ranged Attack Roll:",
	"m,r":   "Melee or Ranged Attack Roll:",
}

var ftAbilityNames = map[string]string{
	dnd5e.Str: "Strength",
	dnd5e.Dex: "Dexterity",
	dnd5e.Con: "Constitution",
	dnd5e.Int: "Intelligence",
	dnd5e.Wis: "Wisdom",
	dnd5e.Cha: "Charisma",
}

// ftLinkKinds are the tags that name a compendium entry, by our kind.
var ftLinkKinds = map[string]enum.CompendiumKind{
	keySpell:       enum.KindSpell,
	keyItem:        enum.KindItem,
	keyCreature:    enum.KindMonster,
	keyCondition:   enum.KindCondition,
	keyFeat:        enum.KindFeat,
	keyBackground:  enum.KindBackground,
	keyRace:        enum.KindSpecies,
	keyItemMastery: enum.KindRule,
}

// ftDisplayTags are reference tags whose third argument is the text shown
// ({@variantrule Sphere [Area of Effect]|XPHB|Sphere}); scaledice and
// scaledamage show the per-level step.
var ftDisplayTags = map[string]bool{
	keyVariantRule:  true,
	keyAction:       true,
	keySense:        true,
	keySkill:        true,
	keyStatus:       true,
	keyClass:        true,
	keyDeity:        true,
	keyHazard:       true,
	keyObject:       true,
	keyLanguage:     true,
	keyDisease:      true,
	keyOptFeature:   true,
	keyTrap:         true,
	keyTable:        true,
	keyItemProperty: true,
	keyScaleDice:    true,
	keyScaleDamage:  true,
}

// tokenSep stands in for a token's "|" while tags are still being replaced.
const tokenSep = "\x1f"

// reToken is our compendium link token; its label is group 1.
var reToken = regexp.MustCompile(`\[\[compendium:[a-z]+/[^|\]]*\|([^\]]*)\]\]`)

// plainText replaces compendium link tokens with their labels, for search
// text and short fields shown as plain text.
func plainText(s string) string { return reToken.ReplaceAllString(s, "$1") }

// plainTags is [stripTags] without links.
func plainTags(s string) string { return plainText(stripTags(s)) }

// stripTags turns 5etools tags ({@hit 6}) into plain text, innermost first;
// tags naming an entry ({@spell fireball|xphb|label}) become link tokens
// [[compendium:spell/fireball|label]], linked or not at render time.
func stripTags(s string) string {
	for {
		out := reTag.ReplaceAllStringFunc(s, func(m string) string {
			sub := reTag.FindStringSubmatch(m)
			tag, arg := sub[1], sub[2]
			text, _, _ := strings.Cut(arg, "|")
			display := text
			if parts := strings.Split(
				arg,
				"|",
			); len(parts) > 2 && parts[2] != "" &&
				(ftLinkKinds[tag] != "" || ftDisplayTags[tag]) {
				display = parts[2]
			}
			if kind, ok := ftLinkKinds[tag]; ok {
				// The separator stays out of "|" until the end,
				// so an outer tag's arguments do not split it.
				return "[[compendium:" + string(kind) + "/" + Slugify(text) +
					tokenSep + display + "]]"
			}
			if ftDisplayTags[tag] {
				return display
			}
			switch tag {
			case keyAtk, keyAtkr:
				return ftAttacks[arg]
			case keyH:
				return "Hit: "
			case keyHom:
				return "Hit or Miss: "
			case keyHit, keyD20:
				if strings.HasPrefix(text, "-") {
					return text
				}
				return "+" + text
			case keyDC:
				return "DC " + text
			case keyRecharge:
				if text == "" {
					return "(Recharge 6)"
				}
				return "(Recharge " + text + "–6)"
			case keyActSave:
				return ftAbilityNames[text] + " Saving Throw:"
			case keyActSaveFail:
				return "Failure:"
			case keyActSaveSuccess:
				return "Success:"
			case keyActSaveSuccessOrFail:
				return "Failure or Success:"
			case keyActTrigger:
				return "Trigger:"
			case keyActResponse:
				return "Response:"
			case keyChance:
				return text + " percent"
			}
			return text
		})
		if out == s {
			return strings.ReplaceAll(out, tokenSep, "|")
		}
		s = out
	}
}
