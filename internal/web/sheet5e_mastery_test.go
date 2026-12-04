package web

import (
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"

	"gm-session-manager/internal/compendium"
	"gm-session-manager/internal/db/sqlc"
	"gm-session-manager/internal/dnd5e"
	"gm-session-manager/internal/enum"
	"gm-session-manager/internal/hub"
	"gm-session-manager/internal/perm"
	"gm-session-manager/internal/route"
	"gm-session-manager/internal/web/views"
	views5e "gm-session-manager/internal/web/views/sheet5e"
)

// seedMastery adds a class mastering 2 weapon kinds at level 1 and 3 at
// level 3, three weapons with a mastery and one without, and the Sap rule.
func seedMastery(t *testing.T, e testEnv) {
	t.Helper()
	e.source(t, "test", "2024")
	entry := func(kind enum.CompendiumKind, slug, name, data string) sqlc.UpsertCompendiumEntryParams {
		return sqlc.UpsertCompendiumEntryParams{
			Kind:        kind,
			Slug:        slug,
			Name:        name,
			SourceKey:   "test",
			ContentHash: "x",
			DataJson:    data,
		}
	}
	for _, p := range []sqlc.UpsertCompendiumEntryParams{
		entry("class", "testfighter", "Testfighter", `{"hit_die":10,"caster":"none","table":{"Weapon Mastery":{"1":"2","2":"2","3":"3"}}}`),
		entry("item", "longsword", "Longsword", `{"category":"weapon","damage":"1d8 slashing","mastery":"Sap","desc":""}`),
		entry("item", "dagger", "Dagger", `{"category":"weapon","damage":"1d4 piercing","mastery":"Nick","desc":""}`),
		entry("item", "club", "Club", `{"category":"weapon","damage":"1d4 bludgeoning","mastery":"Slow","desc":""}`),
		entry("item", "torch", "Torch", `{"category":"gear","desc":""}`),
		entry("rule", "sap", "Sap", `{"category":"Weapon Mastery","desc":"The target has Disadvantage."}`),
	} {
		if err := e.upsertEntry(t.Context(), p); err != nil {
			t.Fatal(err)
		}
	}
	e.allowEntrySources(t)
}

// TestWeaponMastery: level 1 and 3 ask for the kinds the class table adds,
// the commands keep to the limit and only the owner runs them, and the sheet
// shows each weapon's mastery and the count.
func TestWeaponMastery(t *testing.T) {
	t.Parallel()
	e := newTestEnv(t)
	seedMastery(t, e)
	player, gm := e.token(t, enum.RolePlayer), e.token(t, enum.RoleAdmin)
	levelUp := route.Path(route.CharacterLevelup, e.characterID)
	for _, step := range []struct {
		form url.Values
		code int
		want []string // masteries after
	}{
		{url.Values{"class": {"testfighter"}, views5e.FieldMastery: {"Longsword"}}, http.StatusUnprocessableEntity, nil},
		{url.Values{"class": {"testfighter"}, views5e.FieldMastery: {"Longsword", "Torch"}}, http.StatusUnprocessableEntity, nil},
		{url.Values{"class": {"testfighter"}, views5e.FieldMastery: {"Longsword", "Dagger"}}, http.StatusSeeOther, []string{"Dagger", "Longsword"}},
		{url.Values{"class": {"testfighter"}}, http.StatusSeeOther, []string{"Dagger", "Longsword"}}, // level 2 adds none
		{url.Values{"class": {"testfighter"}, views5e.FieldMastery: {"Dagger"}}, http.StatusUnprocessableEntity, []string{"Dagger", "Longsword"}},
		{url.Values{"class": {"testfighter"}, views5e.FieldMastery: {"Club"}}, http.StatusSeeOther, []string{"Dagger", "Longsword", "Club"}},
	} {
		if w := e.do(
			t,
			http.MethodPost,
			levelUp,
			player,
			withLevel(t, e, step.form),
			false,
		); w.Code != step.code {
			t.Fatalf("%v: %d, want %d: %s", step.form, w.Code, step.code, w.Body)
		}
		if got := e.sheet(t).Masteries; !slices.Equal(got, step.want) {
			t.Fatalf("%v: masteries %v, want %v", step.form, got, step.want)
		}
	}

	cmdURL := route.Path(route.CharacterCmd, e.characterID)
	for _, tt := range []struct {
		name, cookie, cmd string
		code              int
	}{
		{"over the limit", player, "mastery add Torch", http.StatusUnprocessableEntity},           // no mastery: unknown
		{"the GM may not choose", gm, "mastery remove Longsword", http.StatusUnprocessableEntity}, // the flash says why
		{"remove", player, "mastery remove Club", http.StatusOK},
		{"add", player, "mastery add club", http.StatusOK},
		{"full", player, "mastery remove Dagger", http.StatusOK},
	} {
		if w := e.do(
			t,
			http.MethodPost,
			cmdURL,
			tt.cookie,
			url.Values{"cmd": {tt.cmd}},
			true,
		); w.Code != tt.code {
			t.Errorf("%s: %d, want %d: %s", tt.name, w.Code, tt.code, w.Body)
		}
	}
	if got := e.sheet(t).Masteries; !slices.Equal(got, []string{"Longsword", "Club"}) {
		t.Errorf("masteries %v", got)
	}
	if w := e.do(
		t,
		http.MethodPost,
		cmdURL,
		player,
		url.Values{"cmd": {"mastery add Dagger"}},
		true,
	); w.Code != http.StatusOK {
		t.Fatalf("add a third: %d %s", w.Code, w.Body)
	}
	if w := e.do(
		t,
		http.MethodPost,
		cmdURL,
		player,
		url.Values{"cmd": {"mastery add Torch"}},
		true,
	); w.Code != http.StatusUnprocessableEntity ||
		!strings.Contains(w.Body.String(), "mastery property") {
		t.Errorf("unknown weapon: %d %s", w.Code, w.Body)
	}
	sh := e.sheet(t)
	sh.Masteries = sh.Masteries[:2]
	sh.Weapons = append(
		sh.Weapons,
		dnd5e.Weapon{Name: "+1 Longsword", Ability: "str", Dice: "1d8", Mastery: "Sap"},
		dnd5e.Weapon{Name: "Spear", Ability: "str", Dice: "1d6", Mastery: "Sap"},
	)
	e.setSheet(t, sh)
	page := e.do(
		t,
		http.MethodGet,
		route.Path(route.Character, e.characterID),
		player,
		nil,
		false,
	).Body.String()
	for _, want := range []string{"2/3 chosen", route.Compendium + route.Path(route.CompendiumFind, "rule", "sap"), ">mastered<", "not mastered"} {
		if !strings.Contains(page, want) {
			t.Errorf("sheet lacks %q", want)
		}
	}
	form := e.do(
		t,
		http.MethodGet,
		fmt.Sprintf(
			"%s?verb=weapons&op=%s",
			route.Path(route.CharacterBuilder, e.characterID),
			views5e.OpMastery,
		),
		player,
		nil,
		true,
	).Body.String()
	if !strings.Contains(form, `mastery add \&#34;Dagger`) ||
		!strings.Contains(form, `mastery remove \&#34;Club`) ||
		strings.Contains(form, "Torch") {
		t.Errorf("mastery form: %s", form)
	}
}

// testKnight is a third-caster subclass of [seedMastery]'s Testfighter.
var testKnight = sqlc.UpsertCompendiumEntryParams{
	Kind:        "subclass",
	Slug:        "test-knight",
	Name:        "Test Knight",
	SourceKey:   "test",
	ContentHash: "x",
	DataJson:    `{"caster":"third","subclass_of":"testfighter"}`,
}

// TestLevelUpSubclassCaster: choosing a third-caster subclass gives a class
// without spellcasting its slots, and picking an already mastered kind adds
// it once.
func TestLevelUpSubclassCaster(t *testing.T) {
	t.Parallel()
	e := newTestEnv(t)
	seedMastery(t, e)
	// A subclass is only chosen at the level the class says so.
	withFeature := sqlc.UpsertCompendiumEntryParams{
		Kind:        "class",
		Slug:        "testfighter",
		Name:        "Testfighter",
		SourceKey:   "test",
		ContentHash: "y",
		DataJson:    `{"hit_die":10,"caster":"none","table":{"Weapon Mastery":{"1":"2","2":"2","3":"3"}},"features":[{"name":"Testfighter Subclass","levels":[3],"subclass":true}]}`,
	}
	for _, p := range []sqlc.UpsertCompendiumEntryParams{withFeature, testKnight} {
		if err := e.upsertEntry(t.Context(), p); err != nil {
			t.Fatal(err)
		}
	}
	player := e.token(t, enum.RolePlayer)
	levelUp := route.Path(route.CharacterLevelup, e.characterID)
	for _, form := range []url.Values{
		{"class": {"testfighter"}, views5e.FieldMastery: {"Longsword", "Dagger"}},
		{"class": {"testfighter"}},
		{"class": {"testfighter"}, "subclass": {"Test Knight"}, views5e.FieldMastery: {"Club"}},
	} {
		if w := e.do(
			t,
			http.MethodPost,
			levelUp,
			player,
			withLevel(t, e, form),
			false,
		); w.Code != http.StatusSeeOther {
			t.Fatalf("%v: %d %s", form, w.Code, w.Body)
		}
	}
	sh := e.sheet(t)
	if cl := sh.Classes[0]; cl.Caster != dnd5e.CasterThird || cl.SubclassSlug != "test-knight" ||
		sh.Slots[0].Max != 2 {
		t.Errorf("class %+v, slots %+v", cl, sh.Slots[0])
	}

	ch, err := e.q().GetCharacter(t.Context(), e.characterID)
	if err != nil {
		t.Fatal(err)
	}
	info, _, err := classEntry(t.Context(), e.q(), "testfighter", "")
	if err != nil {
		t.Fatal(err)
	}
	sh.Masteries = []string{"Longsword"}
	groups, err := e.app.masteryGroups(t.Context(), sh, info, 3, ch.CampaignID)
	if err != nil || len(groups) != 1 {
		t.Fatalf("groups %v %v", groups, err)
	}
	groups[0].apply(&sh, []string{"longsword", "Club", "Club"})
	if !slices.Equal(sh.Masteries, []string{"Longsword", "Club"}) {
		t.Errorf("masteries %v", sh.Masteries)
	}
}

// TestMasteryMulticlass: a level in a second class adds its table value to
// the first class's (limits add up across classes).
func TestMasteryMulticlass(t *testing.T) {
	t.Parallel()
	e := newTestEnv(t)
	seedMastery(t, e)
	if err := e.upsertEntry(t.Context(), sqlc.UpsertCompendiumEntryParams{
		Kind: "class", Slug: "testrogue", Name: "Testrogue", SourceKey: "test", ContentHash: "x",
		DataJson: `{"hit_die":8,"caster":"none","table":{"Weapon Mastery":{"1":"1"}}}`,
	}); err != nil {
		t.Fatal(err)
	}
	ch, err := e.q().GetCharacter(t.Context(), e.characterID)
	if err != nil {
		t.Fatal(err)
	}
	info, _, err := classEntry(t.Context(), e.q(), "testfighter", "")
	if err != nil {
		t.Fatal(err)
	}
	sh := dnd5e.Sheet{
		Classes:   []dnd5e.ClassLevel{{Slug: "testrogue", Level: 1}},
		Masteries: []string{"Club"},
	}
	e.allowEntrySources(t)
	groups, err := e.app.masteryGroups(t.Context(), sh, info, 1, ch.CampaignID)
	// Rogue 1 (1) + Fighter 1 (2) = 3, one already chosen: the highest alone would offer 1.
	if err != nil || len(groups) != 1 || groups[0].Count != 2 {
		t.Fatalf("groups %+v %v, want one group of 2", groups, err)
	}
}

// TestCompendiumFind checks a slug link opens the entry, and the item page
// links its mastery that way.
func TestCompendiumFind(t *testing.T) {
	t.Parallel()
	e := newTestEnv(t)
	seedMastery(t, e)
	player := e.token(t, enum.RolePlayer)
	rule, _ := e.q().
		GetCompendiumEntryBySlug(t.Context(), sqlc.GetCompendiumEntryBySlugParams{Kind: "rule", Slug: "sap"})
	base := route.Path(route.CampaignCompendium, e.campaignID)
	find := func(slug string) string { return base + route.Path(route.CompendiumFind, "rule", slug) }
	w := e.do(t, http.MethodGet, find("sap"), player, nil, false)
	if w.Code != http.StatusSeeOther ||
		w.Header().Get("Location") != base+route.Path(route.CompendiumEntry, rule.ID) {
		t.Errorf("find: %d %s", w.Code, w.Header().Get("Location"))
	}
	if w := e.do(
		t,
		http.MethodGet,
		find("vex"),
		player,
		nil,
		false,
	); w.Code != http.StatusNotFound {
		t.Errorf("missing rule: %d", w.Code)
	}
	sword, _ := e.q().
		GetCompendiumEntryBySlug(t.Context(), sqlc.GetCompendiumEntryBySlugParams{Kind: "item", Slug: "longsword"})
	if page := e.do(
		t,
		http.MethodGet,
		base+route.Path(route.CompendiumEntry, sword.ID),
		player,
		nil,
		false,
	).Body.String(); !strings.Contains(
		page,
		`href="`+find("sap")+`"`,
	) {
		t.Error("item page does not link its mastery")
	}
}

// TestLiveMastery checks choosing a mastery refetches the sheet: it is part
// of the sheet's shape, not a bound value.
func TestLiveMastery(t *testing.T) {
	t.Parallel()
	e := newTestEnv(t)
	seedMastery(t, e)
	sh := e.sheet(t)
	sh.Classes = []dnd5e.ClassLevel{
		{Slug: "testfighter", Name: "Testfighter", Level: 1, HitDie: 10, Caster: dnd5e.CasterNone},
	}
	e.setSheet(t, sh)
	view := views.LiveKey(views.LiveCharacter, e.characterID)
	hash := func() any {
		st, ok, err := e.app.State(
			t.Context(),
			hub.NewClient(e.campaignID, perm.Player(e.characterID), 0, "test"),
			view,
		)
		if err != nil || !ok {
			t.Fatal(ok, err)
		}
		return st[hub.HashKey]
	}
	before := hash()
	if w := e.do(
		t,
		http.MethodPost,
		route.Path(route.CharacterCmd, e.characterID),
		e.token(t, enum.RolePlayer),
		url.Values{"cmd": {"mastery add Longsword"}},
		true,
	); w.Code != http.StatusOK {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	if hash() == before {
		t.Error("a new mastery does not change the sheet's hash")
	}
}

// TestFeatMastery: a feat whose text grants a kind's mastery raises the
// limit while the sheet has it, and offers the pick when taken.
func TestFeatMastery(t *testing.T) {
	t.Parallel()
	e := newTestEnv(t)
	seedMastery(t, e)
	if err := e.upsertEntry(t.Context(), sqlc.UpsertCompendiumEntryParams{
		Kind:        "feat",
		Slug:        "weapon-master",
		Name:        "Weapon Master",
		SourceKey:   "test",
		ContentHash: "x",
		DataJson:    `{"desc":"You gain the following benefits.","parts":[{"name":"Mastery Property","desc":"You can use the mastery property of one kind of Simple or Martial weapon of your choice."}]}`,
	}); err != nil {
		t.Fatal(err)
	}
	ch, err := e.q().GetCharacter(t.Context(), e.characterID)
	if err != nil {
		t.Fatal(err)
	}
	sh := dnd5e.Sheet{
		Classes:   []dnd5e.ClassLevel{{Slug: "testfighter", Level: 1}},
		Masteries: []string{"Club"},
	}
	for _, tt := range []struct {
		feats []string
		want  int
	}{{nil, 2}, {[]string{"Weapon Master"}, 3}, {[]string{"Weapon Master", "Unknown Feat"}, 3}} {
		sh.Feats = tt.feats
		if got, err := masteryLimit(t.Context(), e.q(), sh, ""); err != nil || got != tt.want {
			t.Errorf("feats %v: limit %d %v, want %d", tt.feats, got, err, tt.want)
		}
	}
	td, err := e.app.textEntry(t.Context(), "feat", "weapon-master")
	if err != nil {
		t.Fatal(err)
	}
	e.allowEntrySources(t)
	groups, err := e.app.featChoices(
		t.Context(),
		"feat_weapon-master",
		"Weapon Master",
		td,
		"",
		sh,
		ch.CampaignID,
	)
	if err != nil || len(groups) != 1 || groups[0].Count != 1 ||
		slices.ContainsFunc(
			groups[0].Options,
			func(o compendium.NameDesc) bool { return o.Name == "Club" },
		) {
		t.Fatalf("groups %+v %v, want one pick without Club", groups, err)
	}
}
