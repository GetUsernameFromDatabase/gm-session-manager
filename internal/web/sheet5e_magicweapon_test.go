package web

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"gm-session-manager/internal/db/sqlc"
	"gm-session-manager/internal/dnd5e"
	"gm-session-manager/internal/enum"
	"gm-session-manager/internal/route"
	views5e "gm-session-manager/internal/web/views/sheet5e"
)

func TestVariantWeaponName(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct{ variant, base, want string }{
		{"+1 Weapon", "Longsword", "+1 Longsword"},
		{"Weapon of Warning", "Longsword", "Longsword of Warning"},
		{"Flame Tongue", "Longsword", "Flame Tongue Longsword"},
		{"Weaponsmith's Gift", "Dagger", "Weaponsmith's Gift Dagger"}, // only the whole word
		{"+2 Weapon", "Light Hammer $1", "+2 Light Hammer $1"},        // the base is literal text
	} {
		if got := variantWeaponName(tt.variant, tt.base); got != tt.want {
			t.Errorf("%q + %q = %q, want %q", tt.variant, tt.base, got, tt.want)
		}
	}
}

// seedMagicWeapons adds a Longsword, a "+1 Weapon" variant, an armor variant and
// a Torch, and returns their entry ids by slug.
func seedMagicWeapons(t *testing.T, e testEnv) map[string]int64 {
	t.Helper()
	e.source(t, "test", "2024")
	slugs := map[string][2]string{
		"longsword": {
			"Longsword",
			`{"category":"weapon","damage":"1d8 slashing","properties":"Versatile","mastery":"Sap","desc":""}`,
		},
		"1-weapon": {
			"+1 Weapon",
			`{"category":"other","rarity":"Uncommon","magic_attack":1,"magic_damage":1,"weapon_variant":"weapon","desc":""}`,
		},
		"1-armor": {"+1 Armor", `{"category":"other","rarity":"Rare","desc":""}`},
		"torch":   {"Torch", `{"category":"gear","desc":""}`},
	}
	ids := map[string]int64{}
	for slug, v := range slugs {
		if err := e.upsertEntry(t.Context(), sqlc.UpsertCompendiumEntryParams{
			Kind:        "item",
			Slug:        slug,
			Name:        v[0],
			SourceKey:   "test",
			ContentHash: "x",
			BodyText:    strings.ToLower(v[0]),
			DataJson:    v[1],
		}); err != nil {
			t.Fatal(err)
		}
		row, err := e.q().GetCompendiumEntryBySlug(
			t.Context(),
			sqlc.GetCompendiumEntryBySlugParams{Kind: "item", Slug: slug},
		)
		if err != nil {
			t.Fatal(err)
		}
		ids[slug] = row.ID
	}
	e.allowEntrySources(t)
	return ids
}

// TestBuilderVariantFlow: a magic variant asks for its base weapon, and the
// base then fills the form with the variant's name and bonuses; a variant id
// that means nothing changes nothing.
func TestBuilderVariantFlow(t *testing.T) {
	t.Parallel()
	e := newTestEnv(t)
	ids := seedMagicWeapons(t, e)
	player := e.token(t, enum.RolePlayer)
	builder := route.Path(route.CharacterBuilder, e.characterID) + "?verb=weapons&op=weapon-add"
	picks := route.Path(route.CharacterPicks, e.characterID) + "?pick=weapon"
	variant := ids["1-weapon"]
	variantQuery := fmt.Sprintf("%s=%d", views5e.QueryVariant, variant)
	for _, tt := range []struct {
		name, path string
		want, not  []string
	}{
		{
			"variant asks for the base",
			fmt.Sprintf("%s&entry=%d", builder, variant),
			[]string{"+1 Weapon: pick the base weapon", "applies to: weapon", "pick=weapon&amp;" + variantQuery},
			[]string{`name="dice"`},
		},
		{
			"base with the variant",
			fmt.Sprintf("%s&entry=%d&%s", builder, ids["longsword"], variantQuery),
			[]string{`value="+1 Longsword"`, `name="base"`, `value="Longsword"`, `id="builder-magic-attack"`, `value="1"`, `value="1d8"`},
			[]string{"pick the base weapon"},
		},
		{
			"base alone",
			fmt.Sprintf("%s&entry=%d", builder, ids["longsword"]),
			[]string{`value="Longsword"`},
			[]string{`value="+1 Longsword"`},
		},
		{
			"a variant listed while no variant is chosen",
			picks + "&q=weapon",
			[]string{"Magic variant · applies to weapon"},
			nil,
		},
		{
			"left out when picking its base",
			picks + "&q=weapon&" + variantQuery,
			nil,
			[]string{"+1 Weapon", "Magic variant"},
		},
		{
			"a base pick carries the variant",
			picks + "&q=longsword&" + variantQuery,
			[]string{"entry=" + fmt.Sprint(ids["longsword"]), "&amp;" + variantQuery},
			nil,
		},
		{
			"armor variant is no weapon variant",
			fmt.Sprintf("%s&entry=%d&%s", builder, ids["longsword"], "variant="+fmt.Sprint(ids["1-armor"])),
			[]string{`value="Longsword"`},
			[]string{`value="+1 Longsword"`},
		},
		{
			"an ordinary item is no variant",
			fmt.Sprintf("%s&entry=%d&variant=%d", builder, ids["longsword"], ids["torch"]),
			[]string{`value="Longsword"`},
			[]string{`value="+1 Longsword"`},
		},
		{
			"an unknown variant",
			fmt.Sprintf("%s&entry=%d&variant=999999", builder, ids["longsword"]),
			[]string{`value="Longsword"`},
			[]string{`value="+1 Longsword"`},
		},
		{
			"a variant that is no number",
			fmt.Sprintf("%s&entry=%d&variant=abc", builder, ids["longsword"]),
			[]string{`value="Longsword"`},
			[]string{`value="+1 Longsword"`},
		},
		{
			"a variant on something that is no weapon",
			fmt.Sprintf("%s&entry=%d&%s", builder, ids["torch"], variantQuery),
			nil,
			[]string{`value="+1 Torch"`},
		},
	} {
		w := e.do(t, http.MethodGet, tt.path, player, nil, true)
		if w.Code != http.StatusOK {
			t.Errorf("%s: status %d: %s", tt.name, w.Code, w.Body)
			continue
		}
		body := w.Body.String()
		for _, s := range tt.want {
			if !strings.Contains(body, s) {
				t.Errorf("%s: %q missing in %s", tt.name, s, body)
			}
		}
		for _, s := range tt.not {
			if strings.Contains(body, s) {
				t.Errorf("%s: %q should not be in %s", tt.name, s, body)
			}
		}
	}
}

// TestWeaponCommandMagic: the builder's bonuses reach the weapon, empty
// means none and anything outside 0 to 3 is refused.
func TestWeaponCommandMagic(t *testing.T) {
	t.Parallel()
	post := func(form url.Values) (dnd5e.Command, error) {
		c, _ := gin.CreateTestContext(httptest.NewRecorder())
		c.Request = httptest.NewRequestWithContext(
			t.Context(), http.MethodPost, "/", strings.NewReader(form.Encode()),
		)
		c.Request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		return weaponCommand(c)
	}
	form := func(attack, damage string) url.Values {
		return url.Values{
			"subject": {"Berserker Battleaxe"}, "ability": {"str"}, "dice": {"1d8"},
			"base": {" Battleaxe "}, "magic_attack": {attack}, "magic_damage": {damage},
		}
	}
	for _, tt := range []struct {
		name, attack, damage string
		wantErr              bool
	}{
		{name: "both", attack: "1", damage: "2"},
		{name: "empty is none", attack: "", damage: ""},
		{name: "three", attack: "3", damage: "3"},
		{name: "four to hit", attack: "4", wantErr: true},
		{name: "four damage", damage: "4", wantErr: true},
		{name: "negative", attack: "-1", wantErr: true},
		{name: "not a number", damage: "x", wantErr: true},
	} {
		_, err := post(form(tt.attack, tt.damage))
		if (err != nil) != tt.wantErr {
			t.Errorf("%s: err %v, want error %v", tt.name, err, tt.wantErr)
		}
	}
}

// TestMasteryByMagicName: "mastery add" with the name of a sheet weapon that
// has a base chooses the base.
func TestMasteryByMagicName(t *testing.T) {
	t.Parallel()
	e := newTestEnv(t)
	seedMastery(t, e)
	player := e.token(t, enum.RolePlayer)
	s := dnd5e.NewSheet()
	s.Classes = []dnd5e.ClassLevel{
		{Slug: "testfighter", Name: "Testfighter", Level: 1, HitDie: 10, Caster: dnd5e.CasterNone},
	}
	s.Weapons = []dnd5e.Weapon{
		{Name: "Berserker Longsword", Base: "Longsword", Ability: dnd5e.Str, Dice: "1d8"},
		{Name: "Berserker Hammer", Ability: dnd5e.Str, Dice: "1d8"},
	}
	e.setSheet(t, s)
	cmdURL := route.Path(route.CharacterCmd, e.characterID)
	for _, tt := range []struct {
		cmd  string
		code int
		want []string
	}{
		{"mastery add Berserker Hammer", http.StatusUnprocessableEntity, nil}, // no base: no compendium weapon
		{"mastery add berserker longsword", http.StatusOK, []string{"Longsword"}},
		{"mastery add Berserker Longsword", http.StatusOK, []string{"Longsword"}}, // already chosen
	} {
		w := e.do(t, http.MethodPost, cmdURL, player, url.Values{"cmd": {tt.cmd}}, true)
		if w.Code != tt.code {
			t.Fatalf("%s: %d, want %d: %s", tt.cmd, w.Code, tt.code, w.Body)
		}
		if got := e.sheet(t).Masteries; !slices.Equal(got, tt.want) {
			t.Fatalf("%s: masteries %v, want %v", tt.cmd, got, tt.want)
		}
	}
}
