package dnd5e

import (
	"slices"
	"strings"
	"testing"
)

func TestWeaponKindOfSheetWeapon(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		name string
		w    Weapon
		want string
	}{
		{"name says it", Weapon{Name: "Longsword"}, "Longsword"},
		{"bonus stripped", Weapon{Name: "+1 Longsword"}, "Longsword"},
		{"own name without a base", Weapon{Name: "Berserker Battleaxe"}, "Berserker Battleaxe"},
		{"base wins", Weapon{Name: "Berserker Battleaxe", Base: "Battleaxe"}, "Battleaxe"},
		{"base wins over a bonus name", Weapon{Name: "+1 Longsword", Base: "Shortsword"}, "Shortsword"},
	} {
		if got := tt.w.Kind(); got != tt.want {
			t.Errorf("%s: %q, want %q", tt.name, got, tt.want)
		}
	}
}

func TestMastersWithBase(t *testing.T) {
	t.Parallel()
	s := Sheet{Masteries: []string{"Battleaxe"}}
	for _, tt := range []struct {
		name string
		w    Weapon
		want bool
	}{
		{"magic name alone", Weapon{Name: "Berserker Battleaxe"}, false},
		{"magic name with its base", Weapon{Name: "Berserker Battleaxe", Base: "Battleaxe"}, true},
		{"base in another case", Weapon{Name: "Axe", Base: "battleaxe"}, true},
		{"another base", Weapon{Name: "Berserker Battleaxe", Base: "Greataxe"}, false},
	} {
		if got := s.Masters(tt.w.Kind()); got != tt.want {
			t.Errorf("%s: %v, want %v", tt.name, got, tt.want)
		}
	}
}

// TestMagicBonusTotals: the magic bonus adds to hit and to damage, on the
// off-hand attack too, shows as its own part, and a plain weapon has none.
func TestMagicBonusTotals(t *testing.T) {
	t.Parallel()
	s := NewSheet()
	s.Scores[Str] = 16 // +3
	s.Classes = []ClassLevel{{Slug: "fighter", Name: "Fighter", Level: 1, HitDie: 10}}
	base := Weapon{
		Name:       "Handaxe",
		Ability:    Str,
		Dice:       "1d6",
		DamageType: "slashing",
		Proficient: true,
	}
	for _, tt := range []struct {
		name           string
		attack, damage int
		wantHit        int
		wantDamage     string
		wantOffHand    string
	}{
		{name: "none", wantHit: 3 + 2, wantDamage: "1d6+3 slashing", wantOffHand: "1d6 slashing"},
		{name: "both", attack: 1, damage: 1, wantHit: 3 + 2 + 1, wantDamage: "1d6+4 slashing", wantOffHand: "1d6+1 slashing"},
		{name: "attack only", attack: 2, wantHit: 3 + 2 + 2, wantDamage: "1d6+3 slashing", wantOffHand: "1d6 slashing"},
		{name: "damage only", damage: 3, wantHit: 3 + 2, wantDamage: "1d6+6 slashing", wantOffHand: "1d6+3 slashing"},
	} {
		w := base
		w.MagicAttack, w.MagicDamage = tt.attack, tt.damage
		s.Weapons = []Weapon{w}
		if got := s.AttackBonus(w); got != tt.wantHit {
			t.Errorf("%s: to hit %d, want %d", tt.name, got, tt.wantHit)
		}
		if got := s.DamageLabel(w); got != tt.wantDamage {
			t.Errorf("%s: damage %q, want %q", tt.name, got, tt.wantDamage)
		}
		if got := s.OffHandDamage(w); got != tt.wantOffHand {
			t.Errorf("%s: off-hand %q, want %q", tt.name, got, tt.wantOffHand)
		}
	}
	for _, tt := range []struct {
		target string
		want   int // the "Magic bonus" part's value, 0 for none
	}{
		{"attack.Handaxe", 2},
		{"damage.Handaxe", 3},
		{"offhand.Handaxe", 3},
	} {
		w := base
		w.MagicAttack, w.MagicDamage = 2, 3
		s.Weapons = []Weapon{w}
		got := 0
		for _, p := range s.Explain(tt.target) {
			if p.Label == labelMagicBonus {
				got += p.Value
			}
		}
		if got != tt.want {
			t.Errorf("%s: magic bonus part %d, want %d", tt.target, got, tt.want)
		}
	}
}

// TestSaveWeaponMovesHandMadeBonus: a magic bonus new to a weapon replaces
// the hand-made modifier of that value on the weapon; others stay.
func TestSaveWeaponMovesHandMadeBonus(t *testing.T) {
	t.Parallel()
	mod := func(target string, v int) CustomMod {
		return CustomMod{Target: target, Value: v, Note: "magic"}
	}
	for _, tt := range []struct {
		name           string
		had            Weapon // ready on the sheet before; Name "" for none
		stowed         Weapon // only in the inventory before; Name "" for none
		attack, damage int
		mods           []CustomMod
		want           []CustomMod
	}{
		{
			name:   "new bonus moves both",
			had:    Weapon{Name: "Longsword", Ability: Str},
			attack: 1, damage: 1,
			mods: []CustomMod{mod("attack.Longsword", 1), mod("damage.Longsword", 1)},
		},
		{
			name:   "re-added weapon",
			attack: 2, damage: 2,
			mods: []CustomMod{mod("attack.Longsword", 2), mod("damage.Longsword", 2)},
		},
		{
			name:   "other value stays",
			attack: 1,
			mods:   []CustomMod{mod("attack.Longsword", 2)},
			want:   []CustomMod{mod("attack.Longsword", 2)},
		},
		{
			name:   "bonus already on the weapon: the modifier beside it stays",
			had:    Weapon{Name: "Longsword", Ability: Str, MagicAttack: 1},
			attack: 1,
			mods:   []CustomMod{mod("attack.Longsword", 1)},
			want:   []CustomMod{mod("attack.Longsword", 1)},
		},
		{
			name:   "stowed with its bonus: the modifier beside it stays",
			stowed: Weapon{Name: "Longsword", Ability: Str, MagicAttack: 1},
			attack: 1,
			mods:   []CustomMod{mod("attack.Longsword", 1)},
			want:   []CustomMod{mod("attack.Longsword", 1)},
		},
		{
			name: "no bonus: nothing moves",
			mods: []CustomMod{mod("attack.Longsword", 1)},
			want: []CustomMod{mod("attack.Longsword", 1)},
		},
		{
			name:   "a feature's modifier stays",
			attack: 1,
			mods:   []CustomMod{{Target: "attack.Longsword", Value: 1, Note: "x", Source: "Feat"}},
			want:   []CustomMod{{Target: "attack.Longsword", Value: 1, Note: "x", Source: "Feat"}},
		},
		{
			name:   "another weapon's or every attack's stays",
			attack: 1,
			mods:   []CustomMod{mod("attack.Dagger", 1), mod("attack", 1)},
			want:   []CustomMod{mod("attack.Dagger", 1), mod("attack", 1)},
		},
	} {
		c := Character{Name: "Test", Sheet: NewSheet()}
		if tt.had.Name != "" {
			had := tt.had
			c.Sheet.Weapons = []Weapon{had}
			c.Sheet.Inventory = []Item{{Name: had.Name, Qty: 1, Weapon: &had}}
		}
		if tt.stowed.Name != "" {
			c.Sheet.Inventory = []Item{{Name: tt.stowed.Name, Qty: 1, Weapon: &tt.stowed}}
		}
		c.Sheet.Modifiers = tt.mods
		w := Weapon{Name: "Longsword", Ability: Str, MagicAttack: tt.attack, MagicDamage: tt.damage}
		if _, err := SaveWeapon(w).Apply(&c, Env{}); err != nil {
			t.Fatalf("%s: %v", tt.name, err)
		}
		if !slices.Equal(c.Sheet.Modifiers, tt.want) {
			t.Errorf("%s: modifiers %v, want %v", tt.name, c.Sheet.Modifiers, tt.want)
		}
	}
}

// TestWeaponMagicLimits: the sheet refuses a magic bonus outside 0 to 3.
func TestWeaponMagicLimits(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		name    string
		w       Weapon
		wantErr bool
	}{
		{"three", Weapon{Name: "Sword", Ability: Str, MagicAttack: 3, MagicDamage: 3}, false},
		{"four to hit", Weapon{Name: "Sword", Ability: Str, MagicAttack: 4}, true},
		{"four damage", Weapon{Name: "Sword", Ability: Str, MagicDamage: 4}, true},
		{"negative", Weapon{Name: "Sword", Ability: Str, MagicDamage: -1}, true},
		{"long base", Weapon{Name: "Sword", Ability: Str, Base: strings.Repeat("x", 201)}, true},
	} {
		err := validate.Struct(tt.w)
		if (err != nil) != tt.wantErr {
			t.Errorf("%s: %v, want error %v", tt.name, err, tt.wantErr)
		}
	}
}
