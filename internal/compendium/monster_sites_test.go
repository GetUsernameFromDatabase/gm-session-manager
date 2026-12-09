package compendium

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"

	"gm-session-manager/internal/enum"
)

// The fixtures copy each site's markup or data shape; the text is placeholder.

func TestParseAidedd(t *testing.T) {
	page := []byte(`<html><body><div class="bloc"><div class="jaune">
<h1>Howler</h1><div class="trad">[ <a href="x">Hurleur</a> ]</div>
<div class="type">Large fiend (demon), chaotic evil</div>
<div class="red"><strong>Armor Class</strong> 16 (natural armor)<br><strong>Hit Points</strong> 90 (12d10 + 24)<br><strong>Speed</strong> 40 ft., climb 20 ft.<br>
<div class="carac"><strong>STR</strong><br>17 (+3)</div><div class="carac"><strong>DEX</strong><br>16 (+3)</div><div class="carac"><strong>CON</strong><br>15 (+2)</div>
<div class="carac"><strong>INT</strong><br>5 (-3)</div><div class="carac"><strong>WIS</strong><br>20 (+5)</div><div class="carac"><strong>CHA</strong><br>6 (-2)</div>
<strong>Saving Throws</strong> Dex +6<br><strong>Skills</strong> Perception +5<br><strong>Damage Vulnerabilities</strong> radiant<br><strong>Damage Resistances</strong> cold, fire<br>
<strong>Condition Immunities</strong> frightened<br><strong>Senses</strong> darkvision 60 ft., passive Perception 15<br>
<strong>Languages</strong> understands Abyssal<br><strong>Challenge</strong> 8 (3,900 XP)<br><strong>Proficiency Bonus</strong> +3</div>
<p><strong><em>Pack Tactics</em></strong>. Trait text.</p>
<div class="rub">Actions</div>
<p><strong><em>Multiattack</em></strong>.</p>
<p><strong><em>Rending Bite</em></strong>. Bite text.<br>More bite text.</p>
<div class="rub">Reactions</div>
<p><strong><em>Snap</em></strong>. Snap text.</p>
</div></div>
<div class="picture"><img src="/dnd/images/howler.jpg" alt="Howler"></div></body></html>`)
	e, image, err := ParseAidedd(page)
	if err != nil {
		t.Fatal(err)
	}
	want := MonsterData{
		Size:       "Large",
		Type:       "fiend (demon)",
		Alignment:  "chaotic evil",
		AC:         16,
		ACDetail:   "natural armor",
		HP:         90,
		HitDice:    "12d10 + 24",
		Initiative: 3,
		Speed:      map[string]int{"walk": 40, "climb": 20},
		Abilities: map[string]int{
			"str": 17,
			"dex": 16,
			"con": 15,
			"int": 5,
			"wis": 20,
			"cha": 6,
		},
		Saves:         map[string]int{"dex": 6},
		Skills:        map[string]int{"perception": 5},
		CR:            "8",
		Senses:        "darkvision 60 ft., passive Perception 15",
		Languages:     "understands Abyssal",
		Resistance:    "cold, fire",
		Immunity:      "frightened",
		Vulnerability: "radiant",
		Traits:        []NameDesc{{Name: "Pack Tactics", Desc: "Trait text."}},
		Actions: []MonsterAction{
			{Name: "Multiattack", Type: "action"},
			{Name: "Rending Bite", Desc: "Bite text.\nMore bite text.", Type: "action"},
			{Name: "Snap", Desc: "Snap text.", Type: "reaction"},
		},
	}
	if e.Name != "Howler" || e.Kind != enum.KindMonster || !reflect.DeepEqual(e.Data, want) {
		t.Errorf("%s\n got %+v\nwant %+v", e.Name, e.Data, want)
	}
	if image != "https://www.aidedd.org/dnd/images/howler.jpg" {
		t.Errorf("image %q", image)
	}
}

func TestParseFiveTools(t *testing.T) {
	file := []byte(`{"monster":[
{"name":"Other","source":"MTF","size":["M"],"type":"beast"},
{"name":"Howler","source":"MTF","page":210,"size":["L"],"type":{"type":"fiend","tags":["demon"]},"alignment":["C","E"],
 "ac":[{"ac":16,"from":["natural armor"]}],"hp":{"average":90,"formula":"12d10 + 24"},"speed":{"walk":40,"fly":{"number":30,"condition":"(hover)"},"canHover":true},
 "str":17,"dex":16,"con":15,"int":5,"wis":20,"cha":6,"save":{"dex":"+6"},"skill":{"perception":"+8","sleight of hand":"+2"},
 "senses":["darkvision 60 ft."],"passive":15,"languages":["understands Abyssal but can't speak"],"cr":{"cr":"8","lair":"9"},
 "resist":["cold","fire",{"resist":["bludgeoning","piercing"],"note":"from nonmagical attacks","cond":true}],"conditionImmune":["frightened"],"vulnerable":["radiant"],
 "trait":[{"name":"Pack Tactics","entries":["Has advantage unless the ally is {@condition incapacitated}."]}],
 "spellcasting":[{"name":"Innate Spellcasting","headerEntries":["Casts:"],"will":["{@spell darkness}"],"daily":{"1e":["{@spell fear}","{@spell sleep|phb}"]}}],
 "action":[{"name":"Rending Bite","entries":["{@atk mw} {@hit 6} to hit, reach 5 ft. {@h}13 ({@damage 2d8 + 4}) piercing damage."]},
  {"name":"Howl {@recharge 4}","entries":["{@actSave wis} {@dc 16}.",{"type":"list","items":["One.","Two."]}]}],
 "legendary":[{"name":"Lunge","entries":["Moves."]}],
 "hasFluffImages":true,"environment":["planar, abyss"]},
{"name":"Copycat","source":"MTF","_copy":{"name":"Howler","source":"MTF"}}
]}`)
	book, image, e, err := ParseFiveTools(file, "howler", nil)
	if err != nil {
		t.Fatal(err)
	}
	want := MonsterData{
		Size:       "Large",
		Type:       "fiend (demon)",
		Alignment:  "chaotic evil",
		AC:         16,
		ACDetail:   "natural armor",
		HP:         90,
		HitDice:    "12d10 + 24",
		Initiative: 3,
		Speed:      map[string]int{"walk": 40, "fly": 30},
		Abilities:  map[string]int{"str": 17, "dex": 16, "con": 15, "int": 5, "wis": 20, "cha": 6},
		Saves: map[string]int{
			"dex": 6,
		},
		Skills:        map[string]int{"perception": 8, "sleight-of-hand": 2},
		CR:            "8",
		Senses:        "darkvision 60 ft., passive Perception 15",
		Languages:     "understands Abyssal but can't speak",
		Resistance:    "cold, fire; bludgeoning, piercing from nonmagical attacks",
		Immunity:      "frightened",
		Vulnerability: "radiant",
		Traits: []NameDesc{
			{
				Name: "Pack Tactics",
				Desc: "Has advantage unless the ally is [[compendium:condition/incapacitated|incapacitated]].",
			},
			{
				Name: "Innate Spellcasting",
				Desc: "Casts:\n\nAt will: [[compendium:spell/darkness|darkness]]\n\n1/day each: [[compendium:spell/fear|fear]], [[compendium:spell/sleep|sleep]]",
			},
		},
		Actions: []MonsterAction{
			{
				Name: "Rending Bite",
				Desc: "Melee Weapon Attack: +6 to hit, reach 5 ft. Hit: 13 (2d8 + 4) piercing damage.",
				Type: "action",
			},
			{
				Name: "Howl (Recharge 4–6)",
				Desc: "Wisdom Saving Throw: DC 16.\n\n- One.\n- Two.",
				Type: "action",
			},
			{Name: "Lunge", Desc: "Moves.", Type: "legendary_action"},
		},
	}
	if book != "MTF p. 210" || e.Name != "Howler" || !reflect.DeepEqual(e.Data, want) {
		t.Errorf("%s %s\n got %+v\nwant %+v", book, e.Name, e.Data, want)
	}
	if image != fiveToolsImages+"MTF/Howler.webp" {
		t.Errorf("image %q", image)
	}
	if in := InputForEntry(e); !reflect.DeepEqual(in.Habitats, []enum.Habitat{enum.HabitatPlanar}) {
		t.Errorf("form habitats %v", in.Habitats)
	}
	if _, _, _, err := ParseFiveTools(file, "nobody", nil); err == nil {
		t.Error("nobody: no error")
	}
	// A copy within the file needs no other book.
	if _, _, e, err := ParseFiveTools(file, "copycat", nil); err != nil || e.Name != "Copycat" ||
		e.Data.(MonsterData).HP != 90 {
		t.Errorf("copycat: %+v, %v", e, err)
	}
}

func TestFetchFiveToolsPage(t *testing.T) {
	serveMirror(t, fakeMirror, false)
	// Dire Wolf copies Wolf in the MM bestiary, which copies Pup there.
	p, err := FetchPage(context.Background(), "https://5e.tools/bestiary/dire-wolf-xphb.html")
	if err != nil || p.Entry.Name != "Dire Wolf" || p.Entry.Data.(MonsterData).Size != "Small" {
		t.Errorf("dire wolf: %+v, %v", p.Entry, err)
	}
	_, err = FetchPage(context.Background(), "https://5e.tools/bestiary/goblin-zzz.html")
	if err == nil || !strings.Contains(err.Error(), "no bestiary") {
		t.Errorf("unknown book: %v", err)
	}
}

func TestParseFiveToolsCopy(t *testing.T) {
	file := []byte(`{"monster":[
{"name":"Wolf","source":"B","page":3,"size":["M"],"type":"beast","hp":{"average":11,"formula":"2d8 + 2"},
 "action":[{"name":"Bite","entries":["Bites."]}],"hasFluffImages":true,"environment":["forest"]},
{"name":"Dire Wolf","source":"B","page":4,"hp":{"average":37,"formula":"5d10 + 10"},
 "_copy":{"name":"Wolf","source":"B","_mod":{"action":{"mode":"appendArr","items":{"name":"Howl","entries":["Howls."]}}}}},
{"name":"Winter Wolf","source":"B","hp":{"average":20,"formula":"3d8 + 7"},"_copy":{"name":"Frost Wolf","source":"MM"}},
{"name":"Lost Wolf","source":"B","_copy":{"name":"Ghost","source":"MM"}},
{"name":"Bad Wolf","source":"B","_copy":{"name":"Wolf","source":"B","_mod":{"action":{"mode":"bogus"}}}},
{"name":"Far Wolf","source":"B","_copy":{"name":"Wolf","source":"NOBOOK"}},
{"name":"Net Wolf","source":"B","_copy":{"name":"Wolf","source":"DOWN"}},
{"name":"Odd Wolf","source":"B","_copy":{"name":"Wolf","source":"BROKEN"}}
]}`)
	// Frost Wolf copies Pup in its own book: a chain across two books.
	mm := `{"monster":[
{"name":"Frost Wolf","source":"MM","hasToken":true,"_copy":{"name":"Pup","source":"MM"}},
{"name":"Pup","source":"MM","size":["S"],"type":"beast","action":[{"name":"Nip","entries":["Nips."]}]}
]}`
	errDown := errors.New("mirror down")
	tests := []struct {
		slug, name, book, size, wantErr string
		hp                              int
		actions                         []string
		habitats                        []enum.Habitat
		asked                           map[string]int
	}{
		{
			slug: "dire-wolf", name: "Dire Wolf", book: "B p. 4", size: "Medium", hp: 37,
			actions:  []string{"Bite", "Howl"},
			habitats: []enum.Habitat{enum.HabitatForest},
			asked:    map[string]int{},
		},
		{
			slug: "winter-wolf", name: "Winter Wolf", book: "B", size: "Small", hp: 20,
			actions: []string{"Nip"},
			asked:   map[string]int{"MM": 1},
		},
		{slug: "lost-wolf", wantErr: "copies another monster", asked: map[string]int{"MM": 1}},
		{slug: "bad-wolf", wantErr: "copies another monster", asked: map[string]int{}},
		{slug: "far-wolf", wantErr: "copies another monster", asked: map[string]int{"NOBOOK": 1}},
		{slug: "net-wolf", wantErr: errDown.Error(), asked: map[string]int{"DOWN": 1}},
		{slug: "odd-wolf", wantErr: "copies another monster", asked: map[string]int{"BROKEN": 1}},
	}
	for _, tt := range tests {
		asked := map[string]int{}
		other := func(src string) (json.RawMessage, error) {
			asked[src]++
			switch src {
			case "MM":
				return json.RawMessage(mm), nil
			case "DOWN":
				return nil, errDown
			case "BROKEN":
				return json.RawMessage(`{"monster":`), nil
			}
			return nil, nil
		}
		book, image, e, err := ParseFiveTools(file, tt.slug, other)
		if !reflect.DeepEqual(asked, tt.asked) {
			t.Errorf("%s: books asked %v, want %v", tt.slug, asked, tt.asked)
		}
		if tt.wantErr != "" {
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("%s: error %v, want %q", tt.slug, err, tt.wantErr)
			}
			continue
		}
		if err != nil {
			t.Errorf("%s: %v", tt.slug, err)
			continue
		}
		d, _ := e.Data.(MonsterData)
		var actions []string
		for _, a := range d.Actions {
			actions = append(actions, a.Name)
		}
		// A copy keeps its own page and picture, never the target's.
		if e.Name != tt.name || book != tt.book || image != "" || d.Size != tt.size ||
			d.HP != tt.hp || !slices.Equal(actions, tt.actions) ||
			!slices.Equal(e.Habitats, tt.habitats) {
			t.Errorf("%s: %q %q %q %+v habitats %v", tt.slug, e.Name, book, image, d, e.Habitats)
		}
	}
}

func TestFiveToolsTypeAndInitiative(t *testing.T) {
	for _, tc := range []struct {
		name, json, typ string
		initiative      int
	}{
		{"no initiative", `"type":"beast","dex":14,"cr":"5"`, "beast", 2},
		{"bonus", `"type":"beast","dex":14,"initiative":7`, "beast", 7},
		{"proficient, fraction", `"type":"beast","dex":14,"cr":"1/4","initiative":{"proficiency":1}`, "beast", 4},
		{"proficient, CR 5", `"type":"beast","dex":14,"cr":"5","initiative":{"proficiency":1}`, "beast", 5},
		{"expertise, CR 17", `"type":"beast","dex":14,"cr":{"cr":"17"},"initiative":{"proficiency":2}`, "beast", 14},
		{"choose", `"type":{"type":{"choose":["celestial","fey","fiend"]}},"dex":10`, "celestial, fey or fiend", 0},
		{"choose with tags", `"type":{"type":{"choose":["fey","fiend"]},"tags":["shapechanger"]},"dex":10`, "fey or fiend (shapechanger)", 0},
	} {
		var m ftMonster
		if err := json.Unmarshal([]byte("{"+tc.json+"}"), &m); err != nil {
			t.Fatal(err)
		}
		if d := m.data(); d.Type != tc.typ || d.Initiative != tc.initiative {
			t.Errorf(
				"%s: type %q initiative %d, want %q %d",
				tc.name,
				d.Type,
				d.Initiative,
				tc.typ,
				tc.initiative,
			)
		}
	}
}
