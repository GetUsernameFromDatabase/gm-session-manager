package web

import (
	"cmp"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"gm-session-manager/internal/compendium"
	"gm-session-manager/internal/db/sqlc"
	"gm-session-manager/internal/dnd5e"
	"gm-session-manager/internal/enum"
	"gm-session-manager/internal/perm"
	"gm-session-manager/internal/web/core"
	views5e "gm-session-manager/internal/web/views/sheet5e"
)

// maxPicks caps the builder's look-up results and the compendium picker's suggestion lists.
const maxPicks = 15

// builderExtra is what a builder form takes from the compendium: a weapon
// or feature to prefill (?entry=, plus ?feature= for a class feature) and
// the names a details field suggests.
func (a *App) builderExtra(c *gin.Context, campaignID int64) (views5e.BuilderExtra, error) {
	ctx := c.Request.Context()
	var x views5e.BuilderExtra
	switch c.Query("op") {
	case views5e.OpSetSpecies, views5e.OpSetBackground:
		kind := enum.CompendiumKind(strings.TrimPrefix(c.Query("op"), "set-"))
		rows, err := a.Store.ListCompendiumNames(
			ctx,
			sqlc.ListCompendiumNamesParams{Kind: kind, CampaignID: campaignID},
		)
		for _, r := range rows {
			x.Suggestions = append(x.Suggestions, r.Name)
		}
		return x, err
	case views5e.OpMastery:
		var err error
		x.Masteries, err = a.masteryWeapons(ctx, campaignID)
		return x, err
	}
	id, err := strconv.ParseInt(c.Query("entry"), 10, 64)
	if err != nil {
		return x, nil
	}
	e, err := a.Store.GetCompendiumEntry(ctx, id)
	if err != nil {
		return x, err
	}
	if visible, err := a.EntryVisible(ctx, e, campaignID); err != nil || !visible {
		return x, err
	}
	data, err := compendium.DecodeData(e.Kind, e.DataJson)
	if err != nil {
		return x, err
	}
	switch d := data.(type) {
	case *compendium.ItemData:
		if d.WeaponVariant != "" { // asks for its base weapon first
			x.Variant = builderVariant(e, d)
			return x, nil
		}
		w := compendiumWeapon(e.Name, d)
		v, err := a.pickedVariant(ctx, c.Query(views5e.QueryVariant), campaignID)
		if err != nil {
			return x, err
		}
		if v != nil && d.Damage != "" {
			w.Name = variantWeaponName(v.Name, e.Name)
			w.Base = cmp.Or(d.Base, e.Name)
			w.MagicAttack = max(d.MagicAttack, v.MagicAttack)
			w.MagicDamage = max(d.MagicDamage, v.MagicDamage)
		}
		x.Weapon = &w
	case *compendium.ClassData:
		if i := slices.IndexFunc(
			d.Features,
			func(f compendium.ClassFeature) bool { return f.Name == c.Query("feature") },
		); i >= 0 {
			cf := d.Features[i]
			f := dnd5e.Feature{Name: cf.Name, Description: cf.Desc, Source: e.Name}
			x.FeatureMods = dnd5e.ParseEffects(cf.Name, cf.Desc, d.Table, e.Name).Apply(&f)
			x.Feature = &f
		}
	case *compendium.TextData:
		f := dnd5e.Feature{Name: e.Name, Description: textMarkdown(d), Source: kindSources[e.Kind]}
		x.FeatureMods = dnd5e.ParseEffects(e.Name, f.Description, nil, "").Apply(&f)
		x.Feature = &f
		if e.Kind == enum.KindFeat {
			x.FeatSource = e.SourceKey
		}
	}
	return x, nil
}

// reWeaponWord is the word a magic variant's name stands the base weapon in for.
var reWeaponWord = regexp.MustCompile(`\bWeapon\b`)

// variantWeaponName names a base weapon built from a magic variant: "+1
// Weapon" and "Longsword" are "+1 Longsword", "Weapon of Warning" is
// "Longsword of Warning", and a name without the word ("Flame Tongue") gets
// the base appended.
func variantWeaponName(variant, base string) string {
	if reWeaponWord.MatchString(variant) {
		return reWeaponWord.ReplaceAllLiteralString(variant, base)
	}
	return variant + " " + base
}

// pickedVariant is the weapon variant a builder address names (raw is its
// entry id); nil when there is none, a player may not see it, or it is no
// weapon variant, so a stale or made-up id changes nothing.
func (a *App) pickedVariant(
	ctx context.Context,
	raw string,
	campaignID int64,
) (*views5e.BuilderVariant, error) {
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return nil, nil //nolint:nilnil // no variant named
	}
	e, err := a.Store.GetCompendiumEntry(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil //nolint:nilnil // no such entry
	}
	if err != nil {
		return nil, err
	}
	if e.Kind != enum.KindItem {
		return nil, nil //nolint:nilnil // not an item
	}
	if visible, err := a.EntryVisible(ctx, e, campaignID); err != nil || !visible {
		return nil, err
	}
	d, err := compendium.Decode[compendium.ItemData](e.Kind, e.DataJson)
	if err != nil {
		return nil, err
	}
	if d.WeaponVariant == "" {
		return nil, nil //nolint:nilnil // an ordinary item
	}
	return builderVariant(e, d), nil
}

// builderVariant is the magic weapon variant e (with its item data d) as
// the builder asks for its base weapon.
func builderVariant(e sqlc.CompendiumEntry, d *compendium.ItemData) *views5e.BuilderVariant {
	return &views5e.BuilderVariant{
		EntryID:     e.ID,
		Name:        e.Name,
		AppliesTo:   d.WeaponVariant,
		MagicAttack: d.MagicAttack,
		MagicDamage: d.MagicDamage,
	}
}

// kindSources name where a feature looked up in the compendium comes from.
var kindSources = map[enum.CompendiumKind]string{
	enum.KindFeat:       dnd5e.SourceFeat,
	enum.KindSpecies:    "Species",
	enum.KindBackground: "Background",
}

// compendiumWeapon fills a sheet weapon from a compendium item: damage
// "1d8 slashing", finesse weapons use the better of STR and DEX, and
// ammunition (ranged) weapons DEX.
func compendiumWeapon(name string, d *compendium.ItemData) dnd5e.Weapon {
	w := dnd5e.Weapon{
		Name:        name,
		Ability:     dnd5e.Str,
		Proficient:  true,
		Range:       d.Range,
		Properties:  d.Properties,
		Mastery:     d.Mastery,
		Base:        d.Base,
		MagicAttack: d.MagicAttack,
		MagicDamage: d.MagicDamage,
	}
	w.Dice, w.DamageType, _ = strings.Cut(strings.TrimSpace(d.Damage), " ")
	props := strings.ToLower(d.Properties)
	switch {
	case strings.Contains(props, "finesse"):
		w.Ability = dnd5e.Finesse
	case strings.Contains(props, "ammunition"):
		w.Ability = dnd5e.Dex
	}
	return w
}

// textMarkdown is a feat's (or trait's) description with its named parts.
func textMarkdown(d *compendium.TextData) string {
	parts := []string{d.Desc}
	if d.Prerequisite != "" {
		parts = append([]string{"*Prerequisite: " + d.Prerequisite + "*"}, parts...)
	}
	for _, p := range d.Parts {
		if p.Name == "" {
			parts = append(parts, p.Desc)
		} else {
			parts = append(parts, "**"+p.Name+".** "+p.Desc)
		}
	}
	return strings.TrimSpace(strings.Join(parts, "\n\n"))
}

// builderPicks is the builder's compendium look-up: weapons for an attack,
// armor to wear, or (as featurePicker's options) feats and class features.
// Each weapon or feature pick reloads the form filled in from it.
func (a *App) builderPicks(c *gin.Context) error {
	w, ch, ok := a.characterAccess(c)
	if !ok {
		return nil
	}
	if !perm.CanCharacter(w.Viewer, ch.ID, perm.ScopeSheet) {
		a.Fail(c, http.StatusForbidden, "Only the player changes their character.")
		return nil
	}
	q := strings.TrimSpace(c.Query("q"))
	if q == "" {
		c.Status(http.StatusOK)
		return nil
	}
	var picks []views5e.BuilderPick
	var err error
	variant, _ := strconv.ParseInt(c.Query(views5e.QueryVariant), 10, 64) // 0 when absent or bad
	switch c.Query("pick") {
	case views5e.PickWeapon, views5e.PickArmor:
		picks, err = a.itemPicks(
			c.Request.Context(),
			q,
			ch.CampaignID,
			c.Query("pick") == views5e.PickArmor,
			variant,
		)
	default:
		picks, err = a.featurePicks(c.Request.Context(), q, ch.CampaignID)
	}
	if err != nil {
		return err
	}
	if c.Query("format") == "combobox" {
		a.Render(c, http.StatusOK, views5e.BuilderPickItems(ch.ID, picks))
		return nil
	}
	a.Render(c, http.StatusOK, views5e.BuilderPicks(ch.ID, c.Query("pick"), picks))
	return nil
}

// itemPicks are compendium weapons, or armor and shields. Magic weapon
// variants are listed too, unless variant names one already: then the
// weapons are its base weapon candidates.
func (a *App) itemPicks(
	ctx context.Context,
	q string,
	campaignID int64,
	armor bool,
	variant int64,
) ([]views5e.BuilderPick, error) {
	rows, err := a.searchRows(ctx, q, string(enum.KindItem), campaignID)
	if err != nil {
		return nil, err
	}
	var picks []views5e.BuilderPick
	for _, r := range rows {
		if len(picks) == maxPicks {
			break
		}
		d, err := a.entryData(ctx, r.ID)
		if err != nil {
			return nil, err
		}
		it := d.(*compendium.ItemData)
		switch {
		case armor && it.Armor != nil:
			detail := it.Armor.Type + " · AC " + it.ArmorClass
			if it.Armor.StrReq > 0 {
				detail += fmt.Sprintf(" · Str %d", it.Armor.StrReq)
			}
			picks = append(
				picks,
				views5e.BuilderPick{
					EntryID: r.ID,
					Slug:    r.Slug,
					Name:    r.Name,
					Detail:  detail,
					Source:  r.SourceKey,
				},
			)
		case !armor && it.WeaponVariant != "" && variant == 0:
			picks = append(
				picks,
				views5e.BuilderPick{
					EntryID: r.ID,
					Slug:    r.Slug,
					Name:    r.Name,
					Detail:  "Magic variant · applies to " + it.WeaponVariant,
					Source:  r.SourceKey,
				},
			)
		case !armor && it.Damage != "":
			picks = append(
				picks,
				views5e.BuilderPick{
					EntryID: r.ID,
					Slug:    r.Slug,
					Name:    r.Name,
					Detail:  strings.Trim(it.Damage+" · "+it.Properties, " ·"),
					Source:  r.SourceKey,
					Variant: variant,
				},
			)
		}
	}
	return picks, nil
}

// entryData is a compendium entry's decoded data.
func (a *App) entryData(ctx context.Context, id int64) (any, error) {
	e, err := a.Store.GetCompendiumEntry(ctx, id)
	if err != nil {
		return nil, err
	}
	return compendium.DecodeData(e.Kind, e.DataJson)
}

// featurePicks are feats and class features named like q. Class features
// live inside their class, so classes whose text matches are opened up.
func (a *App) featurePicks(
	ctx context.Context,
	q string,
	campaignID int64,
) ([]views5e.BuilderPick, error) {
	feats, err := a.searchRows(ctx, q, string(enum.KindFeat), campaignID)
	if err != nil {
		return nil, err
	}
	var picks []views5e.BuilderPick
	for _, r := range feats {
		picks = append(
			picks,
			views5e.BuilderPick{EntryID: r.ID, Name: r.Name, Detail: "Feat", Source: r.SourceKey},
		)
	}
	classes, err := a.searchRows(ctx, q, string(enum.KindClass), campaignID)
	if err != nil {
		return nil, err
	}
	words := strings.Fields(strings.ToLower(q))
	for _, r := range classes {
		data, err := a.entryData(ctx, r.ID)
		if err != nil {
			return nil, err
		}
		for _, f := range data.(*compendium.ClassData).Features {
			name := strings.ToLower(f.Name)
			if !slices.ContainsFunc(
				words,
				func(w string) bool { return !strings.Contains(name, w) },
			) &&
				len(f.Levels) > 0 {
				picks = append(
					picks,
					views5e.BuilderPick{
						EntryID: r.ID,
						Feature: f.Name,
						Name:    f.Name,
						Detail:  r.Name + " " + strconv.Itoa(f.Levels[0]),
						Source:  r.SourceKey,
					},
				)
			}
		}
	}
	return picks[:min(len(picks), maxPicks)], nil
}

// commandCompletions lists what the command bar's Tab offers for a
// placeholder: names from the sheet, or spell slugs from the compendium.
func (a *App) commandCompletions(c *gin.Context) error {
	_, ch, ok := a.characterAccess(c)
	if !ok {
		return nil
	}
	words := strings.Fields(c.Query("words"))
	q := strings.ToLower(c.Query("q"))
	out := []string{}
	if len(words) >= 2 && strings.EqualFold(words[0], "spell") &&
		strings.EqualFold(words[1], "add") {
		if q != "" {
			rows, err := a.searchRows(c.Request.Context(), q, string(enum.KindSpell), ch.CampaignID)
			if err != nil {
				return err
			}
			for _, r := range rows {
				out = append(out, r.Slug)
			}
		}
	} else {
		sheet, err := dnd5e.ParseSheet(ch.SheetJson)
		if err != nil {
			return err
		}
		for _, v := range dnd5e.Completions(sheet, words, c.Query("slot")) {
			if strings.HasPrefix(strings.ToLower(v), q) {
				out = append(out, v)
			}
		}
	}
	c.JSON(http.StatusOK, out[:min(len(out), maxPicks)])
	return nil
}

// searchRows is a compendium search of one kind, name matches first.
func (a *App) searchRows(
	ctx context.Context,
	q, kind string,
	campaignID int64,
) ([]sqlc.SearchCompendiumRow, error) {
	names, text, err := compendium.Search(
		ctx,
		a.Store.Queries,
		q,
		kind,
		"",
		campaignID,
		maxPicks,
	)
	return append(names, text...), err
}

// featureCommand saves a feature from the builder with what the sheet
// tracks for it: action, uses, unarmored AC and stat change rows.
func featureCommand(c *gin.Context) (dnd5e.Command, error) {
	f := dnd5e.Feature{
		Name: strings.TrimSpace(
			c.PostForm(argSubject),
		),
		Source:      c.PostForm("source"),
		Description: c.PostForm(argText),
		Action: strings.TrimSpace(
			c.PostForm("action"),
		),
		Unarmored: strings.TrimSpace(c.PostForm("unarmored")),
		NoShield:  c.PostForm("no_shield") != "",
	}
	if f.Name == "" {
		return dnd5e.Command{}, errors.New("name the feature")
	}
	f.Uses.Reset = c.PostForm("reset")
	switch u := strings.TrimSpace(c.PostForm("uses")); u {
	case "":
		f.Uses.Reset = ""
	case "n":
		n, err := strconv.Atoi(strings.TrimSpace(c.PostForm("uses_n")))
		if err != nil || n < 1 {
			return dnd5e.Command{}, core.NewUserError(
				errors.New("uses must be a whole number, at least 1"))

		}
		f.Uses.Fixed = n
	case "prof":
		f.Uses.Prof = true
	case "table":
		if err := json.Unmarshal([]byte(c.PostForm("uses_table")), &f.Uses.ByLevel); err != nil {
			return dnd5e.Command{}, err
		}
		f.Uses.Class = c.PostForm("uses_class")
	default:
		f.Uses.Ability = u
	}
	mods, err := modRows(
		c.PostFormArray("mod_target"),
		c.PostFormArray("mod_value"),
		c.PostFormArray("mod_when"),
	)
	if err != nil {
		return dnd5e.Command{}, err
	}
	// A feat picked in the look-up becomes one of the sheet's feats, pinned.
	var key, source string
	if source = c.PostForm("feat_source"); source != "" {
		key = featKey(f.Name)
	}
	return dnd5e.SaveFeature(f, mods, key, source), nil
}

// weaponCommand saves a weapon from the builder, range and properties too.
func weaponCommand(c *gin.Context) (dnd5e.Command, error) {
	name := strings.TrimSpace(c.PostForm(argSubject))
	if name == "" {
		return dnd5e.Command{}, errors.New("name the weapon")
	}
	attack, err := magicBonus(c, "magic_attack", "hit")
	if err != nil {
		return dnd5e.Command{}, err
	}
	damage, err := magicBonus(c, "magic_damage", "damage")
	if err != nil {
		return dnd5e.Command{}, err
	}
	return dnd5e.SaveWeapon(dnd5e.Weapon{
		Name:    name,
		Ability: strings.ToLower(c.PostForm(argAbility)),
		Dice:    strings.ToLower(strings.TrimSpace(c.PostForm(argDice))),
		DamageType: strings.TrimSpace(
			c.PostForm(argDamageType),
		),
		Proficient: c.PostForm(argProf) != "",
		Range: strings.TrimSpace(
			c.PostForm("range"),
		),
		Properties:  strings.TrimSpace(c.PostForm("properties")),
		Mastery:     strings.TrimSpace(c.PostForm("mastery")),
		Base:        strings.TrimSpace(c.PostForm("base")),
		MagicAttack: attack,
		MagicDamage: damage,
	}), nil
}

// magicBonus reads a posted magic bonus: empty is 0, anything but 0 to 3 is refused.
func magicBonus(c *gin.Context, field, label string) (int, error) {
	raw := strings.TrimSpace(c.PostForm(field))
	if raw == "" {
		return 0, nil
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 0 || n > 3 {
		return 0, core.NewUserError(fmt.Errorf("the magic bonus to %s is 0 to 3", label))
	}
	return n, nil
}
