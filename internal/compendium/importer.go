package compendium

import (
	"cmp"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"gm-session-manager/internal/db"
	"gm-session-manager/internal/db/sqlc"
	"gm-session-manager/internal/dnd5e"
	"gm-session-manager/internal/enum"
)

// Report describes the import of one source directory.
type Report struct {
	Source  string
	Entries int
	Removed int
	// Unchanged is true when the files' hash matched the last import.
	Unchanged bool
	Err       error
}

// Import reads every source directory under dir (one per document, e.g.
// DATA_DIR/compendium/srd-2024) and imports those whose files changed since
// the last import. A missing dir is not an error: the compendium is
// optional. One bad source does not stop the others.
func Import(ctx context.Context, store *db.Store, dir string) ([]Report, error) {
	return ImportProgress(ctx, store, dir, nil, nil)
}

// ImportProgress is [Import] telling progress, if set, of each source as it
// starts: done of total sources so far; and finished, if set, each source's
// report as soon as it is imported.
func ImportProgress(
	ctx context.Context,
	store *db.Store,
	dir string,
	progress func(done, total int, source string),
	finished func(Report),
) ([]Report, error) {
	all, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("compendium: %w", err)
	}
	// Dot folders are caches and downloads in progress (.5etools).
	dirs := slices.DeleteFunc(
		all,
		func(d fs.DirEntry) bool { return !d.IsDir() || strings.HasPrefix(d.Name(), ".") },
	)
	// Read once: this run's new sources go below everything ordered so far, by group rank.
	base, err := store.MaxSourcePriority(ctx)
	if err != nil {
		return nil, fmt.Errorf("compendium: %w", err)
	}
	var reports []Report
	for i, d := range dirs {
		if progress != nil {
			progress(i, len(dirs), d.Name())
		}
		r := importSource(ctx, store, base, d.Name(), filepath.Join(dir, d.Name()))
		reports = append(reports, r)
		if finished != nil {
			finished(r)
		}
		// Only data folders get the guessed picture, also when unchanged;
		// 5etools books name their own pictures.
		if r.Err != nil || !formatOf(d.Name()).guessImages {
			continue
		}
		if err := store.BindMonsterImages(
			ctx,
			sqlc.BindMonsterImagesParams{Prefix: MonsterImagePrefix, SourceKey: d.Name()},
		); err != nil {
			return reports, fmt.Errorf("compendium: bind monster images: %w", err)
		}
	}
	return reports, nil
}

// sourceFormat is how one kind of data folder is parsed and finished.
type sourceFormat struct {
	parse func(key string, files map[string][]byte) (Source, []Entry, error)
	// afterSave runs inside a changed import's transaction (5etools books bind their own pictures).
	afterSave func(ctx context.Context, q *sqlc.Queries, key string, files map[string][]byte) error
	// guessImages gives the folder the guessed monster picture on every run, also when unchanged.
	guessImages bool
}

var (
	open5eFormat    = sourceFormat{parse: parseOpen5e, guessImages: true}
	fiveToolsFormat = sourceFormat{parse: parseFiveToolsBook, afterSave: bindFiveToolsImages}
)

// formatOf picks a data folder's format by its name.
func formatOf(key string) sourceFormat {
	if strings.HasPrefix(key, FiveToolsPrefix) {
		return fiveToolsFormat
	}
	return open5eFormat
}

func importSource(ctx context.Context, store *db.Store, base int64, key, path string) Report {
	r := Report{Source: key}
	if key == HomebrewSource {
		r.Err = fmt.Errorf("%q is reserved for homebrew entries", key)
		return r
	}
	files, hash, err := readSource(path)
	if err != nil {
		r.Err = err
		return r
	}
	prev, err := store.GetCompendiumSource(ctx, key)
	if err == nil && prev.Hash == hash {
		r.Unchanged = true
		return r
	}
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		r.Err = err
		return r
	}

	f := formatOf(key)
	src, entries, err := f.parse(key, files)
	if err != nil {
		r.Err = fmt.Errorf("%s: %w", key, err)
		return r
	}
	var after func(q *sqlc.Queries) error
	if f.afterSave != nil {
		after = func(q *sqlc.Queries) error { return f.afterSave(ctx, q, key, files) }
	}
	r.Removed, r.Err = storeSource(ctx, store, base, src, path, hash, entries, after)
	if r.Err == nil {
		r.Entries = len(entries)
	}
	return r
}

func bindFiveToolsImages(
	ctx context.Context,
	q *sqlc.Queries,
	key string,
	files map[string][]byte,
) error {
	for slug, link := range FiveToolsImages(files) {
		if err := q.BindMonsterImage(
			ctx,
			sqlc.BindMonsterImageParams{
				ImageUrl:  sql.NullString{String: link, Valid: true},
				SourceKey: key,
				Slug:      slug,
			},
		); err != nil {
			return fmt.Errorf("%s: bind image of %s: %w", key, slug, err)
		}
	}
	return nil
}

// storeSource records the source, writes its entries and removes those it
// no longer has; it returns how many were removed. afterSave (may be nil)
// runs in the same transaction, so a failure rolls back the stored hash too
// and leaves the source to be imported again. A new source gets base plus its
// default rank as priority; an existing one keeps its priority.
func storeSource(
	ctx context.Context,
	store *db.Store,
	base int64,
	src Source,
	path, hash string,
	entries []Entry,
	afterSave func(q *sqlc.Queries) error,
) (int, error) {
	removed := 0
	err := store.InTx(ctx, func(q *sqlc.Queries) error {
		// First: entries reference their source row.
		if err := q.UpsertCompendiumSource(ctx, sqlc.UpsertCompendiumSourceParams{
			SourceKey: src.Key, Path: path, Hash: hash,
			Edition: src.Edition, License: src.License, Attribution: src.Attribution,
			Published: src.Published, Priority: base + DefaultRank(src.Key, src.Edition),
		}); err != nil {
			return err
		}
		seen := map[string]*Entry{}
		for i, e := range entries {
			if err := upsert(ctx, q, src, e); err != nil {
				return err
			}
			seen[string(e.Kind)+"/"+e.Slug] = &entries[i]
		}
		existing, err := q.ListCompendiumKeysBySource(ctx, src.Key)
		if err != nil {
			return err
		}
		for _, row := range existing {
			if e := seen[string(row.Kind)+"/"+row.Slug]; e != nil {
				if err := SeedHabitats(ctx, q, row.ID, e.Habitats); err != nil {
					return fmt.Errorf("habitats of %s: %w", e.Slug, err)
				}
			} else {
				if err := q.DeleteCompendiumEntry(ctx, row.ID); err != nil {
					return err
				}
				removed++
			}
		}
		if afterSave != nil {
			return afterSave(q)
		}
		return nil
	})
	return removed, err
}

// SeedHabitats gives monster id the habitats unless it already has some.
func SeedHabitats(ctx context.Context, q *sqlc.Queries, id int64, habitats []enum.Habitat) error {
	if len(habitats) == 0 {
		return nil
	}
	b, err := json.Marshal(habitats)
	if err != nil {
		return err
	}
	return q.SeedMonsterHabitats(
		ctx,
		sqlc.SeedMonsterHabitatsParams{EntryID: id, Habitats: string(b)},
	)
}

func upsert(ctx context.Context, q *sqlc.Queries, src Source, e Entry) error {
	data, hash, err := e.encode(src)
	if err != nil {
		return err
	}
	err = q.UpsertCompendiumEntry(ctx, sqlc.UpsertCompendiumEntryParams{
		Kind: e.Kind, Slug: e.Slug, Name: e.Name, SourceKey: src.Key,
		DataJson: data, BodyText: e.Text, ContentHash: hash,
	})
	if err != nil {
		return fmt.Errorf("store %s %s: %w", e.Kind, e.Slug, err)
	}
	return nil
}

// normalizeVersion salts the source hash. Bump it only when the parser
// changes (the normalized shape gains data), so unchanged source files are
// imported again once. Edits to the files are caught by the hash itself.
const normalizeVersion = "16"

// readSource reads the .json files of a source directory and hashes their
// names and contents, so re-importing unchanged files is a no-op.
func readSource(dir string) (map[string][]byte, string, error) {
	paths, err := filepath.Glob(filepath.Join(dir, "*.json"))
	if err != nil {
		return nil, "", err
	}
	slices.Sort(paths)
	files := map[string][]byte{}
	h := sha256.New()
	h.Write([]byte(normalizeVersion))
	for _, p := range paths {
		//nolint:gosec // p comes from globbing the operator's data directory
		body, err := os.ReadFile(p)
		if err != nil {
			return nil, "", err
		}
		name := filepath.Base(p)
		files[name] = body
		h.Write([]byte(name))
		h.Write([]byte{0})
		h.Write(body)
	}
	if len(files) == 0 {
		return nil, "", fmt.Errorf("%s: no .json files", dir)
	}
	return files, hex.EncodeToString(h.Sum(nil)), nil
}

// ftsQuery turns user input into an FTS5 query: every word must match as a
// prefix. Quoting each word keeps FTS5 syntax characters from the input
// from being interpreted.
func ftsQuery(input string) string {
	words := strings.FieldsFunc(input, func(r rune) bool {
		return r != '\'' && !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
	terms := make([]string, 0, len(words))
	for _, w := range words {
		terms = append(terms, `"`+strings.ReplaceAll(w, `"`, `""`)+`"*`)
	}
	return strings.Join(terms, " ")
}

// Search finds entries matching every word of query, best match first:
// every entry whose name matches, then up to limit others whose text does.
// kind "" searches every kind; facets is [Picks.Filter]'s JSON ("" filters
// nothing).
func Search(
	ctx context.Context,
	q *sqlc.Queries,
	query, kind, facets string,
	campaignID int64,
	limit int,
) (names, text []sqlc.SearchCompendiumRow, err error) {
	fq := ftsQuery(query)
	if fq == "" {
		return nil, nil, nil
	}
	byName := "name : (" + fq + ")"
	// LIMIT -1 is no limit in SQLite.
	if names, err = q.SearchCompendium(
		ctx,
		sqlc.SearchCompendiumParams{
			Query:      byName,
			Kind:       kind,
			Facets:     facets,
			CampaignID: campaignID,
			MaxResults: -1,
		},
	); err != nil {
		return nil, nil, err
	}
	text, err = q.SearchCompendium(
		ctx,
		sqlc.SearchCompendiumParams{
			Query:      "(" + fq + ") NOT " + byName,
			Kind:       kind,
			Facets:     facets,
			CampaignID: campaignID,
			MaxResults: int64(limit),
		},
	)
	return names, text, err
}

// HomebrewInput is the homebrew editor form. Each kind uses its own
// fields: monsters the statblock; spells the spell fields; items the item,
// weapon and armor fields.
type HomebrewInput struct {
	Kind  enum.CompendiumKind `form:"kind"  validate:"required"`
	Name  string              `form:"name"  validate:"required,max=200"`
	Desc  string              `form:"desc"  validate:"max=50000"`
	AC    int                 `form:"ac"    validate:"min=0,max=50"`
	HP    int                 `form:"hp"    validate:"min=0,max=10000"`
	CR    string              `form:"cr"    validate:"max=10"`
	Level int                 `form:"level" validate:"min=0,max=9"`

	// Monsters; Speed, Saves and Skills use the text of [speedText] and
	// [bonusText], the action sections that of [ParseTraits]. Size, Languages
	// and Traits are shared with species.
	MonsterType   string `form:"monster_type"      validate:"max=100"`
	Alignment     string `form:"alignment"         validate:"max=100"`
	ACDetail      string `form:"ac_detail"         validate:"max=200"`
	HitDice       string `form:"hit_dice"          validate:"max=50"`
	Initiative    int    `form:"initiative"        validate:"min=-10,max=30"`
	MonsterSpeed  string `form:"monster_speed"     validate:"max=200"`
	Str           int    `form:"str"               validate:"min=0,max=30"`
	Dex           int    `form:"dex"               validate:"min=0,max=30"`
	Con           int    `form:"con"               validate:"min=0,max=30"`
	Int           int    `form:"int"               validate:"min=0,max=30"`
	Wis           int    `form:"wis"               validate:"min=0,max=30"`
	Cha           int    `form:"cha"               validate:"min=0,max=30"`
	MonsterSaves  string `form:"monster_saves"     validate:"max=300"`
	MonsterSkills string `form:"monster_skills"    validate:"max=500"`
	Senses        string `form:"senses"            validate:"max=300"`
	Resistances   string `form:"resistances"       validate:"max=500"`
	Immunities    string `form:"immunities"        validate:"max=500"`
	Vulnerable    string `form:"vulnerabilities"   validate:"max=500"`
	Actions       string `form:"actions"           validate:"max=100000"`
	BonusActions  string `form:"bonus_actions"     validate:"max=50000"`
	Reactions     string `form:"reactions"         validate:"max=50000"`
	Legendary     string `form:"legendary_actions" validate:"max=50000"`
	// Habitats come from a link import and seed a new monster's habitats.
	Habitats []enum.Habitat `form:"habitats" validate:"dive,oneof=Arctic Coastal Desert Forest Grassland Hill Mountain Planar Swamp Underdark Underwater Urban"`

	School        string `form:"school"        validate:"max=50"`
	CastingTime   string `form:"casting_time"  validate:"max=100"`
	Range         string `form:"range"         validate:"max=100"`
	Components    string `form:"components"    validate:"max=300"`
	Duration      string `form:"duration"      validate:"max=100"`
	Concentration bool   `form:"concentration"`
	Ritual        bool   `form:"ritual"`
	HigherLevel   string `form:"higher_level"  validate:"max=5000"`
	Classes       string `form:"classes"       validate:"max=300"`

	Category     string `form:"category"      validate:"max=50"`
	Damage       string `form:"damage"        validate:"max=100"`
	Properties   string `form:"properties"    validate:"max=300"`
	WeaponRange  string `form:"weapon_range"  validate:"max=20"`
	Martial      bool   `form:"martial"`
	Mastery      string `form:"mastery"       validate:"omitempty,oneof=Cleave Graze Nick Push Sap Slow Topple Vex"`
	ArmorType    string `form:"armor_type"    validate:"omitempty,oneof=light medium heavy shield"`
	ArmorBase    int    `form:"armor_base"    validate:"min=0,max=30"`
	ArmorAddDex  bool   `form:"armor_add_dex"`
	ArmorDexCap  int    `form:"armor_dex_cap" validate:"min=0,max=10"`
	ArmorStrReq  int    `form:"armor_str_req" validate:"min=0,max=30"`
	ArmorStealth bool   `form:"armor_stealth"`

	// Classes and subclasses; Features and Table use the text of
	// [ParseFeatures] and [ParseTable].
	HitDie     int      `form:"hit_die"     validate:"omitempty,oneof=6 8 10 12"`
	Caster     string   `form:"caster"      validate:"omitempty,oneof=full half third pact none"`
	Saves      []string `form:"saves"       validate:"dive,oneof=str dex con int wis cha"`
	SubclassOf string   `form:"subclass_of" validate:"max=200"`
	Features   string   `form:"features"    validate:"max=200000"`
	Table      string   `form:"table"       validate:"max=20000"`
	Armor      string   `form:"armor"       validate:"max=300"`
	Weapons    string   `form:"weapons"     validate:"max=300"`

	// Species, backgrounds and feats; Traits uses the text of [ParseTraits].
	// Skills and Tools are shared with classes.
	Speed        int    `form:"speed"        validate:"min=0,max=200"`
	Size         string `form:"size"         validate:"max=100"`
	Traits       string `form:"traits"       validate:"max=100000"`
	Abilities    string `form:"abilities"    validate:"max=200"`
	Skills       string `form:"skills"       validate:"max=300"`
	Tools        string `form:"tools"        validate:"max=300"`
	Languages    string `form:"languages"    validate:"max=300"`
	Feat         string `form:"feat"         validate:"max=200"`
	Prerequisite string `form:"prerequisite" validate:"max=300"`
}

// abilityFields maps each ability key to its score field.
func (in *HomebrewInput) abilityFields() map[string]*int {
	return map[string]*int{
		dnd5e.Str: &in.Str, dnd5e.Dex: &in.Dex, dnd5e.Con: &in.Con,
		dnd5e.Int: &in.Int, dnd5e.Wis: &in.Wis, dnd5e.Cha: &in.Cha,
	}
}

// HomebrewInputFor fills the editor from a stored entry.
func HomebrewInputFor(kind enum.CompendiumKind, name, desc string, data any) HomebrewInput {
	in := HomebrewInput{Kind: kind, Name: name, Desc: desc}
	switch d := data.(type) {
	case *MonsterData:
		in.AC, in.HP, in.CR, in.Desc = d.AC, d.HP, d.CR, d.Desc
		in.Size, in.MonsterType, in.Alignment = d.Size, d.Type, d.Alignment
		in.ACDetail, in.HitDice, in.Initiative = d.ACDetail, d.HitDice, d.Initiative
		in.MonsterSpeed = speedText(d.Speed)
		in.MonsterSaves = bonusText(d.Saves)
		in.MonsterSkills = bonusText(d.Skills)
		for k, f := range in.abilityFields() {
			*f = d.Abilities[k]
		}
		in.Senses, in.Languages, in.Resistances = d.Senses, d.Languages, d.Resistance
		in.Immunities, in.Vulnerable = d.Immunity, d.Vulnerability
		in.Traits = TraitsText(d.Traits)
		in.Actions = actionsText(d.Actions, actionTypes[0])
		in.BonusActions = actionsText(d.Actions, actionTypes[1])
		in.Reactions = actionsText(d.Actions, actionTypes[2])
		in.Legendary = actionsText(d.Actions, actionTypes[3])
	case *SpellData:
		in.Level, in.School, in.CastingTime = d.Level, d.School, d.CastingTime
		in.Range, in.Components, in.Duration = d.Range, d.Components, d.Duration
		in.Concentration, in.Ritual, in.HigherLevel = d.Concentration, d.Ritual, d.HigherLevel
		in.Classes = strings.Join(d.Classes, ", ")
		in.Desc = d.Desc
	case *ItemData:
		in.Category, in.Damage, in.Properties = d.Category, d.Damage, d.Properties
		in.WeaponRange, in.Martial, in.Mastery, in.Desc = d.Range, d.Martial, d.Mastery, d.Desc
		if a := d.Armor; a != nil {
			in.ArmorType, in.ArmorBase, in.ArmorAddDex = a.Type, a.Base, a.AddDex
			in.ArmorDexCap, in.ArmorStrReq, in.ArmorStealth = a.DexCap, a.StrReq, a.Stealth
		}
	case *ClassData:
		in.HitDie, in.Caster, in.Saves, in.SubclassOf = d.HitDie, d.Caster, d.Saves, d.SubclassOf
		in.Desc = withoutTable(d.Desc)
		in.Features, in.Table = FeaturesText(d.Features), TableText(d.Table)
		traits := CoreTraits(d.Desc)
		in.Skills, in.Armor = traits[classTraits[0]], traits[classTraits[1]]
		in.Weapons, in.Tools = traits[classTraits[2]], traits[classTraits[3]]
	case *TextData:
		in.Desc, in.Prerequisite, in.Traits = d.Desc, d.Prerequisite, TraitsText(d.Parts)
		for _, p := range d.Parts {
			switch p.Type {
			case PartSize:
				in.Size = p.Desc
			case PartSpeed:
				in.Speed = firstInt(p.Desc)
			case PartAbilities:
				in.Abilities = p.Desc
			case PartSkills:
				in.Skills = p.Desc
			case PartTools:
				in.Tools = p.Desc
			case PartLanguages:
				in.Languages = p.Desc
			case PartFeat:
				in.Feat = p.Desc
			}
		}
	}
	return in
}

// InputForEntry is the homebrew form for a parsed entry, so it can be
// reviewed and edited before it is saved.
func InputForEntry(e Entry) HomebrewInput {
	// The round trip gives the form pointer data without link tokens; these
	// plain structs always marshal.
	b, _ := json.Marshal(e.Data)
	data, err := DecodeData(e.Kind, string(b))
	if err != nil {
		data = e.Data
	}
	in := HomebrewInputFor(e.Kind, e.Name, e.Text, data)
	in.Habitats = e.Habitats
	return in
}

// Typed part names ([NameDesc.Type]) the character wizard applies.
const (
	PartSize      = "size"
	PartSpeed     = "speed"
	PartAbilities = "ability_score"
	PartSkills    = "skill_proficiency"
	PartTools     = "tool_proficiency"
	PartLanguages = "languages"
	PartFeat      = "feat"
	PartEquipment = "equipment"
)

// Background part labels ([NameDesc.Name]) the wizard reads; Languages and
// Speed are the statblock labels.
const (
	LabelSize              = "Size"
	LabelAbilityScores     = "Ability Scores"
	LabelFeat              = "Feat"
	LabelSkillProficiency  = "Skill Proficiencies"
	LabelToolProficiency   = "Tool Proficiency"
	LabelToolProficiencies = "Tool Proficiencies"
	LabelEquipment         = "Equipment"
)

var reFirstInt = regexp.MustCompile(`\d+`)

func firstInt(s string) int {
	n, _ := strconv.Atoi(reFirstInt.FindString(s))
	return n
}

// typedParts are the typed parts the form fills, then the traits.
func (in HomebrewInput) typedParts() []NameDesc {
	var out []NameDesc
	add := func(typ, name, desc string) {
		if desc = strings.TrimSpace(desc); desc != "" {
			out = append(out, NameDesc{Name: name, Desc: desc, Type: typ})
		}
	}
	add(PartSize, LabelSize, in.Size)
	if in.Speed > 0 {
		add(PartSpeed, LabelSpeed, fmt.Sprintf("%d feet", in.Speed))
	}
	add(PartAbilities, LabelAbilityScores, in.Abilities)
	add(PartSkills, LabelSkillProficiency, in.Skills)
	add(PartTools, LabelToolProficiencies, in.Tools)
	add(PartLanguages, LabelLanguages, in.Languages)
	add(PartFeat, LabelFeat, in.Feat)
	return append(out, ParseTraits(in.Traits)...)
}

// homebrewSource attributes homebrew to the table that wrote it; its
// compendium_sources row is created in 0001_schema.sql.
var homebrewSource = Source{
	Key:         HomebrewSource,
	License:     "Homebrew",
	Attribution: "Homebrew content written for this table.",
}

// Entry converts the form into a normalized entry of its kind.
func (in HomebrewInput) Entry() (Entry, error) {
	if !ValidKind(in.Kind) {
		return Entry{}, fmt.Errorf("unknown kind %q", in.Kind)
	}
	e := Entry{
		Kind: in.Kind,
		Slug: Slugify(in.Name),
		Name: strings.TrimSpace(in.Name),
		Text: in.Desc,
	}
	if e.Slug == "" {
		return Entry{}, errors.New("name needs at least one letter or digit")
	}
	switch e.Kind {
	case enum.KindMonster:
		d := MonsterData{
			Size:          strings.TrimSpace(in.Size),
			Type:          strings.TrimSpace(in.MonsterType),
			Alignment:     strings.TrimSpace(in.Alignment),
			AC:            in.AC,
			ACDetail:      strings.TrimSpace(in.ACDetail),
			HP:            in.HP,
			HitDice:       strings.TrimSpace(in.HitDice),
			Initiative:    in.Initiative,
			Speed:         parseSpeed(in.MonsterSpeed),
			Abilities:     map[string]int{},
			Saves:         parseBonuses(in.MonsterSaves, true),
			Skills:        parseBonuses(in.MonsterSkills, false),
			CR:            in.CR,
			Senses:        in.Senses,
			Languages:     in.Languages,
			Resistance:    in.Resistances,
			Immunity:      in.Immunities,
			Vulnerability: in.Vulnerable,
			Traits:        ParseTraits(in.Traits),
			Actions:       parseActions(in.Actions, in.BonusActions, in.Reactions, in.Legendary),
			Desc:          in.Desc,
		}
		for k, f := range in.abilityFields() {
			if *f > 0 {
				d.Abilities[k] = *f
			}
		}
		e.Data = d
		e.Text = joinText(in.Desc, d.searchText())
	case enum.KindSpell:
		var classes []string
		for c := range strings.SplitSeq(in.Classes, ",") {
			if c = Slugify(c); c != "" {
				classes = append(classes, c)
			}
		}
		e.Data = SpellData{
			Level:         in.Level,
			School:        strings.ToLower(strings.TrimSpace(in.School)),
			CastingTime:   in.CastingTime,
			Range:         in.Range,
			Components:    in.Components,
			Duration:      in.Duration,
			Concentration: in.Concentration,
			Ritual:        in.Ritual,
			Classes:       classes,
			Desc:          in.Desc,
			HigherLevel:   in.HigherLevel,
		}
	case enum.KindItem:
		d := ItemData{
			Category:   in.Category,
			Damage:     in.Damage,
			Properties: in.Properties,
			Range:      in.WeaponRange,
			Martial:    in.Martial,
			Mastery:    in.Mastery,
			Desc:       in.Desc,
		}
		if in.ArmorType != "" {
			d.Armor = &ArmorData{
				Type:    in.ArmorType,
				Base:    in.ArmorBase,
				AddDex:  in.ArmorAddDex,
				DexCap:  in.ArmorDexCap,
				StrReq:  in.ArmorStrReq,
				Stealth: in.ArmorStealth,
			}
			d.ArmorClass = armorText(*d.Armor)
		}
		e.Data = d
	case enum.KindClass, enum.KindSubclass:
		d := ClassData{
			HitDie:   in.HitDie,
			Caster:   cmp.Or(in.Caster, dnd5e.CasterNone),
			Saves:    in.Saves,
			Features: ParseFeatures(in.Features),
			Table:    ParseTable(in.Table),
			Desc: withCoreTraits(
				in.Desc,
				map[string]string{
					classTraits[0]: in.Skills,
					classTraits[1]: in.Armor,
					classTraits[2]: in.Weapons,
					classTraits[3]: in.Tools,
				},
			),
		}
		if e.Kind == enum.KindSubclass {
			d.SubclassOf = Slugify(in.SubclassOf)
		}
		e.Data = d
		e.Text = joinText(in.Desc, FeaturesText(d.Features))
	default:
		d := TextData{
			Desc:         in.Desc,
			Prerequisite: strings.TrimSpace(in.Prerequisite),
			Parts:        in.typedParts(),
		}
		e.Data = d
		e.Text = joinText(in.Desc, partsText(d.Parts))
	}
	return e, nil
}

// HomebrewOwner is who writes a new homebrew entry: the GM (zero value,
// global) or a player's character, whose entries belong to its campaign.
type HomebrewOwner struct {
	CharacterID, CampaignID int64
}

// SaveHomebrew creates (id 0) or updates a homebrew entry. A player's new
// entry is linked to their campaign and gets a slug of its own, so it never
// collides with another player's entry of the same name.
func SaveHomebrew(
	ctx context.Context,
	q *sqlc.Queries,
	id int64,
	in HomebrewInput,
	owner HomebrewOwner,
) (int64, error) {
	e, err := in.Entry()
	if err != nil {
		return 0, err
	}
	if owner.CharacterID != 0 {
		e.Slug = fmt.Sprintf("%s-%d", e.Slug, owner.CharacterID)
	}
	data, hash, err := e.encode(homebrewSource)
	if err != nil {
		return 0, err
	}
	if id != 0 {
		return id, q.UpdateHomebrew(
			ctx,
			sqlc.UpdateHomebrewParams{
				ID:          id,
				Name:        e.Name,
				DataJson:    data,
				BodyText:    e.Text,
				ContentHash: hash,
			},
		)
	}
	row, err := q.CreateHomebrew(ctx, sqlc.CreateHomebrewParams{
		Kind:        e.Kind,
		Slug:        e.Slug,
		Name:        e.Name,
		DataJson:    data,
		BodyText:    e.Text,
		ContentHash: hash,
		OwnerCharacterID: sql.NullInt64{
			Int64: owner.CharacterID,
			Valid: owner.CharacterID != 0,
		},
		Scoped: owner.CharacterID != 0,
	})
	if err != nil {
		return 0, fmt.Errorf(
			"a homebrew %s named like %q may already exist: %w",
			e.Kind,
			e.Name,
			err,
		)
	}
	if owner.CampaignID != 0 {
		if err := q.LinkEntryCampaign(
			ctx,
			sqlc.LinkEntryCampaignParams{EntryID: row.ID, CampaignID: owner.CampaignID},
		); err != nil {
			return row.ID, err
		}
	}
	return row.ID, SeedHabitats(ctx, q, row.ID, in.Habitats)
}

// RemoveSourceDir deletes the data folder dir/key, so the next import does
// not bring the source back. A key that is not one plain folder name (a web
// page source like wikidot:lineage:giff has none; Windows rejects the colons)
// removes nothing.
func RemoveSourceDir(dir, key string) error {
	if key == "" || key == "." || key == ".." || key != filepath.Base(key) ||
		strings.ContainsAny(key, `/\:`) {
		return nil
	}
	return os.RemoveAll(filepath.Join(dir, key))
}
