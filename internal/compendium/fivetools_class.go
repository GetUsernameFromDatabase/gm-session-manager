package compendium

import (
	"cmp"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"gm-session-manager/internal/dnd5e"
	"gm-session-manager/internal/enum"
)

// This file reads the class-<name>.json files of a 5etools book folder:
// classes, subclasses and their features.

type ftClass struct {
	ftNamed
	HD struct {
		Faces int `json:"faces"`
	} `json:"hd"`
	Proficiency           []string        `json:"proficiency"`
	StartingProficiencies ftStartingProfs `json:"startingProficiencies"`
	StartingEquipment     struct {
		Entries []json.RawMessage `json:"entries"`
	} `json:"startingEquipment"`
	CasterProgression string            `json:"casterProgression"`
	ClassFeatures     []json.RawMessage `json:"classFeatures"`
	TableGroups       []ftTableGroup    `json:"classTableGroups"`
}

// ftStartingProfs are a class's starting proficiencies. Armor, weapon and
// tool entries are text or {"proficiency": "shield", "full": "…"}.
type ftStartingProfs struct {
	Armor   []json.RawMessage `json:"armor"`
	Weapons []json.RawMessage `json:"weapons"`
	Tools   []json.RawMessage `json:"tools"`
	Skills  []struct {
		Choose *struct {
			From  []string `json:"from"`
			Count int      `json:"count"`
		} `json:"choose"`
		Any int `json:"any"`
	} `json:"skills"`
}

// ftWeaponWords are the weapon categories 5etools names by key.
var ftWeaponWords = map[string]string{"simple": "Simple weapons", "martial": "Martial weapons"}

// coreTraits are the class's core traits rows, worded as the other sources
// word them so the wizard reads them alike (see [withCoreTraits]).
func (c ftClass) coreTraits() map[string]string {
	p := c.StartingProficiencies
	var armor []string
	for _, t := range ftProfTexts(p.Armor, false) {
		if k := dnd5e.ArmorKindNamed(t); k != "" {
			armor = append(armor, k)
		} else {
			armor = append(armor, dnd5e.ParseArmorTraining(t)...)
		}
	}
	weapons := ftProfTexts(p.Weapons, true)
	for i, w := range weapons {
		weapons[i] = cmp.Or(ftWeaponWords[strings.ToLower(w)], w)
	}
	rows := map[string]string{
		TraitArmorTraining:       dnd5e.ArmorTrainingText(armor),
		TraitWeaponProficiencies: strings.Join(weapons, ", "),
		TraitToolProficiencies:   strings.Join(ftProfTexts(p.Tools, true), ", "),
		TraitStartingEquipment:   strings.Join(ftProfTexts(c.StartingEquipment.Entries, true), " "),
	}
	for _, s := range p.Skills {
		if s.Choose != nil {
			rows[TraitSkillProficiencies] = fmt.Sprintf(
				"Choose %d: %s",
				s.Choose.Count,
				strings.Join(ftSkillNames(s.Choose.From), ", "),
			)
			break
		}
		if s.Any > 0 {
			rows[TraitSkillProficiencies] = fmt.Sprintf("Choose any %d skills", s.Any)
			break
		}
	}
	return rows
}

// ftProfTexts are proficiency entries as plain text: each string, or an
// object's full wording (full) or its key. Other shapes are left out.
func ftProfTexts(raws []json.RawMessage, full bool) []string {
	var out []string
	for _, raw := range raws {
		var s string
		var o struct{ Proficiency, Full string }
		if json.Unmarshal(raw, &s) != nil && json.Unmarshal(raw, &o) == nil {
			s = o.Proficiency
			if full {
				s = cmp.Or(o.Full, o.Proficiency)
			}
		}
		if s = strings.TrimSpace(plainTags(s)); s != "" {
			out = append(out, s)
		}
	}
	return out
}

// ftSkillNames are skill keys ("animal handling") as the sheet names them.
func ftSkillNames(keys []string) []string {
	out := make([]string, len(keys))
	for i, k := range keys {
		out[i] = k
		if j := slices.IndexFunc(
			dnd5e.Skills,
			func(sk dnd5e.Skill) bool { return strings.EqualFold(sk.Name, k) },
		); j >= 0 {
			out[i] = dnd5e.Skills[j].Name
		}
	}
	return out
}

type ftSubclass struct {
	ftNamed
	ShortName         string         `json:"shortName"`
	ClassName         string         `json:"className"`
	ClassSource       string         `json:"classSource"`
	CasterProgression string         `json:"casterProgression"`
	SubclassFeatures  []string       `json:"subclassFeatures"`
	TableGroups       []ftTableGroup `json:"subclassTableGroups"`
}

type ftTableGroup struct {
	ColLabels            []string            `json:"colLabels"`
	Rows                 [][]json.RawMessage `json:"rows"`
	RowsSpellProgression [][]json.RawMessage `json:"rowsSpellProgression"`
}

type ftClassFeature struct {
	ftNamed
	ClassName         string `json:"className"`
	ClassSource       string `json:"classSource"`
	SubclassShortName string `json:"subclassShortName"`
	SubclassSource    string `json:"subclassSource"`
	Level             int    `json:"level"`
}

// ftCasters maps casterProgression to our caster types. Only subclasses
// (Eldritch Knight, Arcane Trickster) are third casters.
var ftCasters = map[string]string{
	"full":      dnd5e.CasterFull,
	"1/2":       dnd5e.CasterHalf,
	"1/3":       dnd5e.CasterThird,
	"artificer": dnd5e.CasterHalf,
	"pact":      dnd5e.CasterPact,
}

// ftClassRefs resolves class and subclass feature references of one file.
type ftClassRefs struct {
	byKey map[string]ftClassFeature // by [ftFeatureKey]
}

// ftFeatureKey normalizes "Name|Class|ClassSource|Level[|Source]" or, for a
// subclass feature, "Name|Class|ClassSource|Short|SubclassSource|Level[|Source]".
// Empty sources are PHB; the feature's source defaults to its (sub)class's.
func ftFeatureKey(ref string, subclass bool) (key string, level int) {
	n := 5
	if subclass {
		n = 7
	}
	parts := strings.Split(ref, "|")
	parts = append(parts, make([]string, max(n-len(parts), 0))...)[:n]
	parts[2] = cmp.Or(parts[2], "PHB")
	if subclass {
		parts[4] = cmp.Or(parts[4], "PHB")
	}
	parts[n-1] = cmp.Or(parts[n-1], parts[n-3])
	level, _ = strconv.Atoi(parts[n-2])
	return strings.ToLower(strings.Join(parts, "|")), level
}

func (f ftClassFeature) key() string {
	parts := []string{
		f.Name,
		f.ClassName,
		cmp.Or(f.ClassSource, "PHB"),
		strconv.Itoa(f.Level),
		f.Source,
	}
	if f.SubclassShortName != "" {
		parts = slices.Insert(parts, 3, f.SubclassShortName, cmp.Or(f.SubclassSource, "PHB"))
	}
	return strings.ToLower(strings.Join(parts, "|"))
}

// text is entries as Markdown with feature references replaced by the
// referenced feature (or its name, when it is not in the file).
func (x ftClassRefs) text(entries []json.RawMessage, depth int) string {
	var v any
	b, _ := json.Marshal(entries)
	_ = json.Unmarshal(b, &v)
	b, _ = json.Marshal(x.expand(v, depth))
	var out []json.RawMessage
	_ = json.Unmarshal(b, &out)
	return ftEntries(out)
}

func (x ftClassRefs) expand(v any, depth int) any {
	switch t := v.(type) {
	case []any:
		for i := range t {
			t[i] = x.expand(t[i], depth)
		}
	case map[string]any:
		var ref string
		var subclass bool
		switch t[keyType] {
		case keyRefClassFeature:
			ref, _ = t[keyClassFeature].(string)
		case keyRefSubclassFeature:
			ref, _ = t[keySubclassFeature].(string)
			subclass = true
		case keyRefOptFeature:
			ref, _ = t[keyOptionalFeature].(string)
		default:
			for k, e := range t {
				if k != keyType {
					t[k] = x.expand(e, depth)
				}
			}
			return t
		}
		key, _ := ftFeatureKey(ref, subclass)
		f, ok := x.byKey[key]
		if t[keyType] == keyRefOptFeature || !ok || depth > 3 {
			return ftCode(ref)
		}
		var entries any
		b, _ := json.Marshal(f.Entries)
		_ = json.Unmarshal(b, &entries)
		return map[string]any{
			keyType:    keyEntries,
			keyName:    f.Name,
			keyEntries: x.expand(entries, depth+1),
		}
	}
	return v
}

// features resolves feature references in order; features of one name
// gained at several levels (Ability Score Improvement) become one.
func (x ftClassRefs) features(
	refs []string,
	subclass bool,
	gainsSubclass map[string]bool,
) []ClassFeature {
	var out []ClassFeature
	at := map[string]int{}
	for _, ref := range refs {
		key, level := ftFeatureKey(ref, subclass)
		f, ok := x.byKey[key]
		name, desc := f.Name, ""
		if ok {
			desc = x.text(f.Entries, 0)
		} else {
			name = ftCode(ref)
		}
		i, seen := at[name]
		if !seen {
			i, at[name] = len(out), len(out)
			out = append(out, ClassFeature{Name: name, Desc: desc})
		}
		out[i].Levels = append(out[i].Levels, level)
		out[i].Subclass = out[i].Subclass || gainsSubclass[ref]
	}
	return out
}

func (p *ftBook) classes() error {
	for _, file := range slices.Sorted(maps.Keys(p.files)) {
		if !strings.HasPrefix(file, "class-") {
			continue
		}
		if err := p.classFile(file); err != nil {
			return err
		}
	}
	return nil
}

func (p *ftBook) classFile(file string) error {
	x := ftClassRefs{byKey: map[string]ftClassFeature{}}
	for _, list := range []string{keyClassFeature, keySubclassFeature} {
		if err := each(p, file, list, func(f ftClassFeature) { x.byKey[f.key()] = f }); err != nil {
			return err
		}
	}
	// The file keeps other books' classes as parents of this book's subclasses.
	if err := each(p, file, keyClass, func(c ftClass) {
		if !strings.EqualFold(c.Source, p.id) {
			return
		}
		var refs []string
		gains := map[string]bool{}
		for _, raw := range c.ClassFeatures {
			var ref string
			var o struct {
				ClassFeature        string `json:"classFeature"`
				GainSubclassFeature bool   `json:"gainSubclassFeature"`
			}
			if json.Unmarshal(raw, &ref) != nil && json.Unmarshal(raw, &o) == nil {
				ref, gains[o.ClassFeature] = o.ClassFeature, o.GainSubclassFeature
			}
			if ref == "" {
				continue
			}
			refs = append(refs, ref)
		}
		d := ClassData{
			HitDie: c.HD.Faces,
			Caster: cmp.Or(ftCasters[c.CasterProgression], dnd5e.CasterNone),
			Saves:  c.Proficiency,
			Features: x.features(
				refs,
				false,
				gains,
			),
			Table: ftClassTable(c.TableGroups),
			Desc:  withCoreTraits("", c.coreTraits()),
		}
		p.add(enum.KindClass, c.Name, d, featuresSearchText(d.Features))
	}); err != nil {
		return err
	}
	// Some books ship a subclass twice, for the 2014 and the 2024 class; the 2024 copy wins.
	twin := func(s ftSubclass) string { return strings.ToLower(s.Name + "|" + s.ShortName + "|" + s.Source) }
	has2024 := map[string]bool{}
	if err := each(p, file, keySubclass, func(s ftSubclass) {
		if strings.EqualFold(s.ClassSource, "XPHB") {
			has2024[twin(s)] = true
		}
	}); err != nil {
		return err
	}
	return each(p, file, keySubclass, func(s ftSubclass) {
		if !strings.EqualFold(s.Source, p.id) ||
			(!strings.EqualFold(s.ClassSource, "XPHB") && has2024[twin(s)]) {
			return
		}
		d := ClassData{
			Caster: cmp.Or(
				ftCasters[s.CasterProgression],
				dnd5e.CasterNone,
			),
			SubclassOf: Slugify(s.ClassName),
			Features:   x.features(s.SubclassFeatures, true, nil),
			Table:      ftClassTable(s.TableGroups),
		}
		p.add(enum.KindSubclass, s.Name, d, featuresSearchText(d.Features))
	})
}

func featuresSearchText(fs []ClassFeature) string {
	var text []string
	for _, f := range fs {
		text = append(text, f.Name+". "+f.Desc)
	}
	return strings.Join(text, "\n")
}

// ftClassTable is a class table by column and class level; spell slot
// columns are "Slots " and the 5etools label ("Slots 1"). Empty cells
// and zero slots are left out.
func ftClassTable(groups []ftTableGroup) map[string]map[int]string {
	out := map[string]map[int]string{}
	for _, g := range groups {
		rows, prefix := g.Rows, ""
		if g.RowsSpellProgression != nil {
			rows, prefix = g.RowsSpellProgression, "Slots "
		}
		for i, row := range rows {
			for j, cell := range row {
				v := ftClassCell(cell)
				if j >= len(g.ColLabels) || v == "" || v == "—" || v == "-" ||
					(prefix != "" && v == "0") {
					continue
				}
				col := prefix + plainTags(g.ColLabels[j])
				if out[col] == nil {
					out[col] = map[int]string{}
				}
				out[col][i+1] = v
			}
		}
	}
	return out
}

// ftClassCell is a class table cell as people read it: 2, "+2", "1d6",
// "+10 ft.".
func ftClassCell(raw json.RawMessage) string {
	var n float64
	if json.Unmarshal(raw, &n) == nil {
		return strconv.FormatFloat(n, 'f', -1, 64)
	}
	var o struct {
		Type   string  `json:"type"`
		Value  float64 `json:"value"`
		ToRoll []struct {
			Number int `json:"number"`
			Faces  int `json:"faces"`
		} `json:"toRoll"`
	}
	_ = json.Unmarshal(raw, &o)
	val := strconv.FormatFloat(o.Value, 'f', -1, 64)
	if o.Value >= 0 {
		val = "+" + val
	}
	switch o.Type {
	case keyBonus:
		return val
	case keyBonusSpeed:
		return val + " ft."
	case keyDice:
		var dice []string
		for _, d := range o.ToRoll {
			dice = append(dice, strconv.Itoa(d.Number)+"d"+strconv.Itoa(d.Faces))
		}
		return strings.Join(dice, " + ")
	}
	return plainText(ftCell(raw))
}
