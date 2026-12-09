// Package sheet5e holds the D&D 5e templ pages (sheet, wizard, builder,
// level-up, sources, compendium); it imports [views], never the reverse.
package sheet5e

import (
	"cmp"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"gm-session-manager/internal/compendium"
	"gm-session-manager/internal/db/sqlc"
	"gm-session-manager/internal/dnd5e"
	"gm-session-manager/internal/enum"
	"gm-session-manager/internal/perm"
	"gm-session-manager/internal/route"
	selectcomp "gm-session-manager/internal/web/components/select"
	"gm-session-manager/internal/web/views"
)

// SheetView is a character as one viewer sees it.
type SheetView struct {
	ID         int64
	CampaignID int64
	C          dnd5e.Character
	Conditions []sqlc.Condition
	// Looks are the character's images the viewer may see ([perm.VisibleLooks]).
	Looks []perm.Look
	// What the viewer may change (see [perm.CanCharacter]).
	CanHP, CanConditions, CanSheet bool
	// CanRevert is set while a level-up can be undone.
	CanRevert bool
	// SpellData are the compendium details of the sheet's spells, by slug.
	SpellData map[string]*compendium.SpellData
	// CanSources lets the viewer switch sources; SourceIssues are only
	// computed then.
	CanSources   bool
	SourceIssues []SourceIssue
	// BooksUsed and CampaignBooks (labels, in priority order) are only filled
	// for a viewer with [SheetView.CanSources].
	BooksUsed     []BookUse
	CampaignBooks []string
	// MasteryLimit is how many weapon kinds the classes let the character
	// master ([dnd5e.Sheet.MasteryLimit]).
	MasteryLimit int
	// EffectMods is how many of the last C.Sheet.Modifiers come from active
	// effects: shown, but never saved or edited with the sheet's own.
	EffectMods int
	// HeldLabels name what holds each effect on the sheet ("Caster: spell"),
	// by condition id.
	HeldLabels map[int64]string
	// CanTakeHome lets the viewer download the character's take-home file;
	// TakenHome is when the newest open one was written (zero: none, or the
	// viewer may not know).
	CanTakeHome bool
	TakenHome   time.Time
	// FallbackFor is the table character this character is the fallback build of
	// (the player app only); FallbackHomeSources are the sources added at home
	// its build still uses.
	FallbackFor         string
	FallbackHomeSources []string
}

// BookUse is one book a sheet takes from, what it takes, and why to check it.
type BookUse struct {
	Key, Label string
	Uses       []string
	// NotAllowed: the campaign does not use the book. AtHome: added in the player app.
	NotAllowed, AtHome bool
}

// booksDialogID is the "Books used" dialog (the line and the menu item open it).
const booksDialogID = "books-used"

// booksLine is the short "Books: XPHB · TCE ⚠" text of the line.
func (s SheetView) booksLine() string {
	labels := make([]string, len(s.BooksUsed))
	for i, b := range s.BooksUsed {
		labels[i] = b.Key
		if b.NotAllowed || b.AtHome {
			labels[i] += " ⚠"
		}
	}
	return "Books: " + strings.Join(labels, " · ")
}

// editableMod is whether modifier i is the sheet's own, not an effect's.
func (s SheetView) editableMod(i int) bool { return i < len(s.C.Sheet.Modifiers)-s.EffectMods }

// hasEffect is whether a condition row is more than a plain condition: it
// has a name, a modifier or something that ends it.
func hasEffect(c sqlc.Condition) bool {
	return c.Slug != dnd5e.Exhaustion &&
		(c.Note != "" || c.EndsOn != enum.EffectEndNone || c.HeldBy.Valid || c.ExpiresRound.Valid || len(views.ModBits(c)) > 0)
}

// effectChip is whether the sheet shows a row as an effect chip, not only
// as a condition toggle.
func effectChip(c sqlc.Condition) bool {
	return c.Slug == dnd5e.TrackConcentration || c.Slug == dnd5e.TrackCustom || hasEffect(c)
}

// chipName is an effect chip's name.
func chipName(c sqlc.Condition) string {
	switch {
	case c.Slug == dnd5e.TrackConcentration:
		return "Concentrating: " + c.Note
	case c.Slug == dnd5e.TrackCustom || c.Note == "":
		return cmp.Or(c.Note, c.Slug)
	}
	return c.Slug + " — " + c.Note
}

// EffectFields is what the add-effect form's fields show: the target's own
// numbers, what a picked spell fills in, and what it may be held by.
type EffectFields struct {
	// ID prefixes the fields' element ids ([views.EffectID]); URL is where they
	// load from ([views.EffectFieldsURL]).
	ID, URL string
	// Sheet is the character's, for the weapons a modifier can name.
	Sheet            dnd5e.Sheet
	Name, Note, Hint string
	Rounds           int
	// SpellLevel (0: no leveled spell picked) and Slot (SpellLevel to 9) are
	// the Slot level select.
	SpellLevel, Slot int
	// Slug (empty: custom), EndsOn and Mods are what a preset fills in.
	Slug   string
	EndsOn enum.EffectEnd
	Mods   []dnd5e.CustomMod
	// InFight offers rounds: they count only in a running fight.
	InFight bool
	HeldBy  []views.Named
	// NeedsHolder is a player's effect on an ally: it must be held, so
	// "nobody" is not offered.
	NeedsHolder bool
	// Targets are who a player may add to from their own sheet (themselves
	// first); Target is the one picked before a swap.
	Targets []views.Named
	Target  int64
}

// modAt is stat-change row i as a preset filled it: target and value text.
func (f EffectFields) modAt(i int) (target, value string) {
	if i >= len(f.Mods) {
		return " ", ""
	}
	return f.Mods[i].Target, strconv.Itoa(f.Mods[i].Value)
}

// slotItems are the slot levels the picked spell can be cast at.
func (f EffectFields) slotItems() []selectcomp.ItemData {
	var items []selectcomp.ItemData
	for l := f.SpellLevel; l <= 9; l++ {
		items = append(items, selectcomp.ItemData{Value: strconv.Itoa(l), Label: strconv.Itoa(l)})
	}
	return items
}

// lastMod is the index of the last prefilled stat-change row (0 when none).
func (f EffectFields) lastMod() int { return max(len(f.Mods), 1) - 1 }

// presetItems are the saved presets a form can be filled from, after a
// blank "choose" entry.
func presetItems(presets []views.Named) []selectcomp.ItemData {
	return append(
		[]selectcomp.ItemData{{Value: " ", Label: "Choose a preset"}},
		views.SelectItems(
			presets,
			func(n views.Named) string { return strconv.FormatInt(n.ID, 10) },
			func(n views.Named) string { return n.Name },
		)...)
}

// rowURL loads stat-change row i, with the button for the next.
func (f EffectFields) rowURL(i int) string { return fmt.Sprintf("%s&row=%d", f.URL, i) }

// targets are the values a modifier can change.
func (f EffectFields) targets() []selectcomp.ItemData {
	return SheetView{C: dnd5e.Character{Sheet: f.Sheet}}.modTargetItems()
}

// effectHeldItems are the concentrations an effect may hang off.
func effectHeldItems(held []views.Named, needsHolder bool) []selectcomp.ItemData {
	items := views.SelectItems(
		held,
		func(n views.Named) string { return fmt.Sprint(n.ID) },
		func(n views.Named) string { return n.Name },
	)
	if needsHolder {
		return items
	}
	return append([]selectcomp.ItemData{{Value: "0", Label: "nobody"}}, items...)
}

// targetItems are the characters a player may add the effect to.
func (f EffectFields) targetItems() []selectcomp.ItemData {
	return views.SelectItems(
		f.Targets,
		func(n views.Named) string { return fmt.Sprint(n.ID) },
		func(n views.Named) string { return n.Name },
	)
}

// effectEnds are the rests that end an effect.
var effectEnds = []struct{ Value, Label string }{
	{string(enum.EffectEndNone), "Neither"},
	{string(enum.EffectEndShortRest), "Short rest"},
	{string(enum.EffectEndLongRest), "Long rest"},
}

func (s SheetView) cmdURL() string { return route.Path(route.CharacterCmd, s.ID) }

// spellClassUI reports whether sp shows its class: a class spell on a multiclass sheet.
func (s SheetView) spellClassUI(sp dnd5e.Spell) bool {
	return len(s.C.Sheet.Classes) > 1 && sp.IsClassSpell()
}

// spellClassName is the name of the sheet class sp is tagged with, empty
// when it is untagged (or tagged with a class the sheet no longer has).
func (s SheetView) spellClassName(sp dnd5e.Spell) string {
	i := slices.IndexFunc(
		s.C.Sheet.Classes,
		func(c dnd5e.ClassLevel) bool { return c.Slug == sp.Class },
	)
	if sp.Class == "" || i < 0 {
		return ""
	}
	return s.C.Sheet.Classes[i].Name
}

// spellClassItems are the class choices of sp's Class select, each the whole
// command that tags it; an untagged spell leads with the blank "class?".
func (s SheetView) spellClassItems(sp dnd5e.Spell) []selectcomp.ItemData {
	var items []selectcomp.ItemData
	if s.spellClassName(sp) == "" {
		items = append(items, selectcomp.ItemData{Value: " ", Label: "class?"})
	}
	for _, c := range s.C.Sheet.Classes {
		items = append(
			items,
			selectcomp.ItemData{Value: "spell class " + sp.Slug + " " + c.Slug, Label: c.Name},
		)
	}
	return items
}

// spellClassValue is the item of [SheetView.spellClassItems] to preselect.
func (s SheetView) spellClassValue(sp dnd5e.Spell) string {
	if s.spellClassName(sp) == "" {
		return " "
	}
	return "spell class " + sp.Slug + " " + sp.Class
}

func (s SheetView) condition(slug string) (sqlc.Condition, bool) {
	i := slices.IndexFunc(s.Conditions, func(c sqlc.Condition) bool { return c.Slug == slug })
	if i < 0 {
		return sqlc.Condition{}, false
	}
	return s.Conditions[i], true
}

// defenses are the sheet's, resisting all damage while Petrified.
func (s SheetView) defenses() dnd5e.Defenses {
	d := s.C.Sheet.Defenses()
	_, d.ResistAll = s.condition(dnd5e.Petrified)
	return d
}

// tapSize lifts small sheet controls to 32px on phones.
const tapSize = "max-sm:h-8 max-sm:px-3"

// CmdField is the form field a sheet command is posted in.
const CmdField = "cmd"

func cmdVals(cmd string) string {
	return views.ToJSON(map[string]string{CmdField: cmd})
}

// subtitlePart is one piece of the line under the name.
type subtitlePart struct {
	text, what string
	to         edit
}

// subtitle is species, background and classes, leaving out empty ones;
// classes change through levelling up.
func (s SheetView) subtitle() []subtitlePart {
	parts := []subtitlePart{
		{s.C.Sheet.Species, "species", edit{verbDetails, OpSetSpecies, ""}},
		{s.C.Sheet.Background, "background", edit{verbDetails, OpSetBackground, ""}},
		{s.C.Sheet.ClassSummary(), "classes", edit{}},
	}
	return slices.DeleteFunc(parts, func(p subtitlePart) bool { return p.text == "" })
}

func hitDice(s dnd5e.Sheet) string {
	total := s.Level()
	if total == 0 {
		return "–"
	}
	dice := s.HitDice()
	sizes := slices.Sorted(maps.Keys(dice))
	slices.Reverse(sizes)
	parts := make([]string, len(sizes))
	for i, d := range sizes {
		if len(sizes) == 1 {
			parts[i] = fmt.Sprintf("d%d", d)
		} else {
			parts[i] = fmt.Sprintf("%dd%d", dice[d], d)
		}
	}
	return fmt.Sprintf("%d/%d %s", total-s.HitDiceUsed, total, strings.Join(parts, " + "))
}

// edit names the builder form a value opens; the zero edit opens none.
type edit struct{ verb, op, subject string }

// canEdit is whether to is a form the viewer can open: editable's button
// and [editName]'s screen-reader label both follow it.
func (s SheetView) canEdit(to edit) bool { return s.CanSheet && to.verb != "" }

// armorDetail is a piece of armor's type and what it makes of AC.
func armorDetail(sh dnd5e.Sheet, a dnd5e.WornArmor) string {
	return a.Type + " · " + dnd5e.ArmorEffect(a, sh.Mod(dnd5e.Dex))
}

// The stats of the sheet's stat row, by the name the row shows.
const (
	statAC              = "AC"
	statInit            = "Init"
	statSpeed           = views.SpeedLabel
	statProf            = "Prof"
	statPassive         = "Passive Perception"
	statHitDice         = "Hit dice"
	statSize            = "Size"
	statVision          = "Vision"
	statResistances     = "Resistances"
	statImmunities      = "Immunities"
	statVulnerabilities = "Vulnerabilities"
)

// statWhy are the stats with a breakdown ([dnd5e.Sheet.Explain] target).
var statWhy = map[string]string{
	statAC:      dnd5e.ModAC,
	statSpeed:   dnd5e.ModSpeed,
	statInit:    dnd5e.ModInit,
	statPassive: dnd5e.ModPassive,
}

// plainTotals are the breakdown targets that are values, not bonuses.
var plainTotals = []string{dnd5e.ModAC, dnd5e.ModSpeed, dnd5e.ModPassive}

// spareArmor is the armor and shields in the inventory not worn.
func (s SheetView) spareArmor() []dnd5e.Item {
	return slices.DeleteFunc(slices.Clone(s.C.Sheet.Inventory), func(it dnd5e.Item) bool {
		return it.Armor == nil && !it.Shield || s.C.Sheet.Worn(it)
	})
}

// spareWeapons are the weapons in the inventory not ready to attack with.
func (s SheetView) spareWeapons() []dnd5e.Item {
	return slices.DeleteFunc(slices.Clone(s.C.Sheet.Inventory), func(it dnd5e.Item) bool {
		return it.Weapon == nil || s.C.Sheet.Ready(it)
	})
}

// statTips explain the stats whose names do not say what they are for.
var statTips = map[string]string{ //nolint:gosec // G101: tooltip text, not a credential
	statPassive:         "10 + your Perception bonus: what you notice without looking. Hidden creatures' Stealth is checked against it.",
	statInit:            "Initiative: add it to a d20 when combat starts.",
	statAC:              "Armor class: an attack hits you if its roll meets or beats this.",
	statSpeed:           "How far you can move on your turn, in feet.",
	statProf:            "Proficiency bonus: added to the attacks, saves and skills you are proficient in.",
	statHitDice:         "Spend these on a short rest to heal; a long rest restores them.",
	statVision:          "What you can see in darkness and dim light without a light source.",
	statResistances:     "Damage of these types is halved.",
	statImmunities:      "Damage of these types is ignored.",
	statVulnerabilities: "Damage of these types is doubled.",
}

// hasMods reports whether any custom modifier is on one of targets.
func (s SheetView) hasMods(targets ...string) bool {
	return slices.ContainsFunc(
		s.C.Sheet.Modifiers,
		func(m dnd5e.CustomMod) bool { return slices.Contains(targets, m.Target) },
	)
}

// commandsID is the palette that explains the commands and fills one in.
const commandsID = "command-help"

// actionKinds are what an action takes, in turn order.
var actionKinds = []struct{ key, title, tip string }{
	{dnd5e.ActionMain, "Action", "One per turn: attack, cast a spell, Dash, Dodge, Help, Hide…"},
	{dnd5e.ActionBonus, "Bonus Action", "One per turn, only for things that say so."},
	{
		dnd5e.ActionReaction,
		"Reaction",
		"One per round, even on others' turns, when its trigger happens.",
	},
	{actionOther, views.LabelOther, "Limited features that take no action of their own."},
}

// actionSections are the Actions card's sections: what each action is.
var actionSections = []struct{ key, title string }{
	{sectionAttacks, "Attacks"}, {sectionSpells, "Spells"}, {sectionFeatures, "Features"},
}

// The Actions card's section keys.
const (
	sectionAttacks  = "attacks"
	sectionSpells   = "spells"
	sectionFeatures = "features"
)

// actionEntry is one thing the character can do, with why they can.
type actionEntry struct {
	Name, Detail, Why string
	// Kind is what it takes (an [actionKinds] key).
	Kind string
	// Weapon, for attacks, breaks down the bonuses to hit and damage.
	Weapon string
	// OffHand marks a weapon's two-weapon fighting bonus attack.
	OffHand bool
	// SpellSlug opens the spell's text; FeatureIdx (with Uses) shows and
	// spends its uses.
	SpellSlug  string
	FeatureIdx int
	Uses       bool
}

var (
	reSpellAttack = regexp.MustCompile(`(?i)make an? (?:ranged|melee) spell attack`)
	reSpellSave   = regexp.MustCompile(
		`(?i)\b(strength|dexterity|constitution|intelligence|wisdom|charisma) saving throw`,
	)
)

// actions sorts what the character can do into sections: ready weapons,
// spells they can cast now and features, each in turn order.
func (s SheetView) actions() map[string][]actionEntry {
	sh := s.C.Sheet
	out := map[string][]actionEntry{}
	for _, w := range sh.Weapons {
		detail := fmt.Sprintf(
			"%s to hit · %s · %s",
			dnd5e.Signed(sh.AttackBonus(w)),
			sh.DamageLabel(w),
			weaponReach(w),
		)
		out[sectionAttacks] = append(
			out[sectionAttacks],
			actionEntry{
				Name:   w.Name,
				Detail: detail,
				Why:    w.Properties,
				Kind:   dnd5e.ActionMain,
				Weapon: w.Name,
			},
		)
	}
	if sh.CanDualWield() {
		for _, w := range sh.LightWeapons() {
			detail := fmt.Sprintf(
				"%s to hit · %s · %s",
				dnd5e.Signed(sh.AttackBonus(w)),
				sh.OffHandDamage(w),
				weaponReach(w),
			)
			out[sectionAttacks] = append(
				out[sectionAttacks],
				actionEntry{
					Name:    "Off-hand: " + w.Name,
					Detail:  detail,
					Why:     offHandRule,
					Kind:    dnd5e.ActionBonus,
					Weapon:  w.Name,
					OffHand: true,
				},
			)
		}
	}
	for _, sp := range sh.Spells {
		d := s.SpellData[sp.Slug]
		if d == nil || sp.Level > 0 && !sp.Prepared {
			continue
		}
		ab := sh.SpellAbilityOf(sp)
		kind := castingKind(d.CastingTime)
		detail := strings.TrimSpace(d.CastingTime + " · " + d.Range)
		if ab != "" {
			if reSpellAttack.MatchString(d.Desc) {
				detail += " · " + dnd5e.Signed(sh.SpellAttack(ab)) + " to hit"
			} else if m := reSpellSave.FindStringSubmatch(d.Desc); m != nil {
				detail += fmt.Sprintf(" · DC %d %s save", sh.SpellDC(ab), strings.ToUpper(m[1][:3]))
			}
		}
		if sp.Level > 0 {
			detail += fmt.Sprintf(" · level %d slot", sp.Level)
		}
		out[sectionSpells] = append(
			out[sectionSpells],
			actionEntry{Name: sp.Name, Detail: detail, SpellSlug: sp.Slug, Kind: kind},
		)
	}
	for i, f := range sh.Features {
		if f.Action == "" {
			f.Action = s.freeCastAction(f.Name)
		}
		kind := f.Action
		if kind == dnd5e.ActionMagic {
			kind = dnd5e.ActionMain
		}
		if kind == "" {
			if !f.Uses.Limited() {
				continue
			}
			kind = actionOther
		}
		detail := strings.TrimSpace(dnd5e.ActionLabels[f.Action] + " · " + f.Source)
		out[sectionFeatures] = append(
			out[sectionFeatures],
			actionEntry{
				Name:       f.Name,
				Detail:     strings.Trim(detail, " ·"),
				Why:        f.Description,
				Kind:       kind,
				FeatureIdx: i,
				Uses:       f.Uses.Limited(),
			},
		)
	}
	for _, entries := range out {
		slices.SortStableFunc(
			entries,
			func(a, b actionEntry) int { return kindOrder(a.Kind) - kindOrder(b.Kind) },
		)
	}
	return out
}

// freeCastAction is what a lineage spell's free cast (see [dnd5e.FreeCast])
// takes: its spell's casting time, or "" when that is longer.
func (s SheetView) freeCastAction(name string) string {
	spell, ok := strings.CutSuffix(name, " (free cast)")
	if !ok {
		return ""
	}
	i := slices.IndexFunc(s.C.Sheet.Spells, func(sp dnd5e.Spell) bool { return sp.Name == spell })
	if i < 0 || s.SpellData[s.C.Sheet.Spells[i].Slug] == nil {
		return ""
	}
	return strings.TrimPrefix(
		castingKind(s.SpellData[s.C.Sheet.Spells[i].Slug].CastingTime),
		actionOther,
	)
}

func kindOrder(kind string) int {
	return slices.IndexFunc(
		actionKinds,
		func(k struct{ key, title, tip string }) bool { return k.key == kind },
	)
}

// offHandRule is the Light property's extra attack, paraphrased from the
// SRD 5.2 (CC-BY 4.0, Wizards of the Coast).
const offHandRule = "Bonus Action, after you take the Attack action with a different Light weapon. No ability modifier to its damage unless it is negative."

// castingKind sorts a casting time ("action", "bonus action", "reaction,
// which you take when…", "1 minute") into an Actions card group.
func castingKind(t string) string {
	t = strings.ToLower(t)
	switch {
	case strings.HasPrefix(t, "bonus"):
		return dnd5e.ActionBonus
	case strings.HasPrefix(t, "reaction"):
		return dnd5e.ActionReaction
	case strings.HasPrefix(t, "action"), strings.HasPrefix(t, "1 action"):
		return dnd5e.ActionMain
	}
	return actionOther
}

// actionOther is the Actions card group for what takes no action.
const actionOther = "other"

// weaponReach is "melee" or "ranged 80/320".
func weaponReach(w dnd5e.Weapon) string {
	if w.Range == "" {
		return "melee"
	}
	if strings.Contains(strings.ToLower(w.Properties), "thrown") {
		return "melee or thrown " + w.Range + " ft"
	}
	return "ranged " + w.Range + " ft"
}

// usesLabel is "2/3 left" for a feature's uses.
func (s SheetView) usesLabel(f dnd5e.Feature) string {
	n := s.C.Sheet.MaxUses(f.Uses)
	return fmt.Sprintf("%d/%d left", max(n-f.Uses.Used, 0), n)
}

// weaponAbility names the ability a weapon attacks with; finesse takes
// the better of STR and DEX, as AttackBonus does.
func (s SheetView) weaponAbility(w dnd5e.Weapon) string {
	if w.Ability != dnd5e.Finesse {
		return strings.ToUpper(w.Ability)
	}
	if s.C.Sheet.Mod(dnd5e.Dex) > s.C.Sheet.Mod(dnd5e.Str) {
		return "DEX (finesse)"
	}
	return "STR (finesse)"
}

// attackTargets are the modifier targets that change a weapon's kind (to
// hit or damage), including those on its ability.
func attackTargets(w dnd5e.Weapon, kind string) []string {
	t := []string{kind, kind + "." + w.Name}
	if w.Ability == dnd5e.Finesse {
		return append(t, dnd5e.Str, dnd5e.Dex)
	}
	return append(t, w.Ability)
}
