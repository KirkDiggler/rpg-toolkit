package status_test

import (
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/prototypes/effects/mechanics"
	s "github.com/KirkDiggler/rpg-toolkit/prototypes/effects/status"
)

// Armor of Agathys with holes. Whoever casts it works out the numbers and
// gives them; the status holds no arithmetic.
const armorOfAgathysTemplate = `{
  "resources": {"ward": {"max": "$ward", "start": "$ward"}},
  "ends_when_empty": ["ward"],
  "effects": [
    {"on": ["damaged"], "when": [{"reach": ["melee"]}],
     "do": [{"kind": "damage", "amount": "$cold", "type": "cold", "to": "attacker"}]},
    {"on": ["damaged"], "drain": {"ward": "damage"}}
  ]
}`

// Rage and sneak attack, with the one number that grows by level as a hole.
const rageDamageTemplate = `{"effects": [
  {"on": ["damage"], "when": [{"reach": ["melee"], "ability": ["str"]}],
   "do": [{"kind": "bonus", "amount": "$rage_damage"}]}
]}`

const sneakAttackTemplate = `{"effects": [
  {"on": ["damage"], "when": [{"finesse": ["yes"], "mode": ["advantage"]}],
   "do": [{"kind": "bonus", "dice": "$dice"}]}
]}`

func Example_give() {
	clawed := mechanics.Event{Subject: s.Damaged, Facts: facts{s.FacetReach: s.Melee}, Numbers: map[string]int{"damage": 1}}
	for slot := 1; slot <= 3; slot++ {
		spell, err := s.Give([]byte(armorOfAgathysTemplate), map[string]any{"ward": 5 * slot, "cold": 5 * slot})
		if err != nil {
			panic(err)
		}
		fmt.Printf("slot %d: ward %d, clawed: back at the attacker %v\n",
			slot, spell.Resources["ward"].Have, s.Of[s.DealDamage](ask(s.Held{spell}, clawed)))
	}

	swing := ev(s.Damage, facts{s.FacetReach: s.Melee, s.FacetAbility: "str"})
	for _, bonus := range []int{2, 3, 4} {
		rage, _ := s.Give([]byte(rageDamageTemplate), map[string]any{"rage_damage": bonus})
		amount, _ := s.Sum(s.Of[s.Bonus](ask(s.Held{rage}, swing)))
		fmt.Printf("rage given +%d: melee damage +%d\n", bonus, amount)
	}

	stab := ev(s.Damage, facts{s.FacetFinesse: s.Yes, s.FacetMode: s.ModeAdvantage})
	sneak, _ := s.Give([]byte(sneakAttackTemplate), map[string]any{"dice": "2d6"})
	_, dice := s.Sum(s.Of[s.Bonus](ask(s.Held{sneak}, stab)))
	fmt.Println("sneak attack given 2d6:", dice)

	_, err := s.Give([]byte(armorOfAgathysTemplate), map[string]any{"ward": 5})
	fmt.Println("given no cold:", err)
	_, err = s.Give([]byte(armorOfAgathysTemplate), map[string]any{"ward": "lots", "cold": 5})
	fmt.Println("given a word for a number:", err)
	// Output:
	// slot 1: ward 5, clawed: back at the attacker [{5 cold attacker}]
	// slot 2: ward 10, clawed: back at the attacker [{10 cold attacker}]
	// slot 3: ward 15, clawed: back at the attacker [{15 cold attacker}]
	// rage given +2: melee damage +2
	// rage given +3: melee damage +3
	// rage given +4: melee damage +4
	// sneak attack given 2d6: [2d6]
	// given no cold: nothing given for "$cold"
	// given a word for a number: decode status: json: cannot unmarshal string into Go struct field statusData.resources.ward.max of type int
}
