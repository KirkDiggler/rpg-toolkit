package status_test

import (
	"encoding/json"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/prototypes/effects/mechanics"
	"github.com/KirkDiggler/rpg-toolkit/prototypes/effects/resolution"
	s "github.com/KirkDiggler/rpg-toolkit/prototypes/effects/status"
)

// Reactions. A creature has one, back at the start of its turn. Shield
// spends it when its holder is hit, and may turn that hit into a miss. An
// opportunity attack spends it when someone leaves the holder's reach.
const reactions = `{
  "reactions": {"resources": {"reaction": {"max": 1, "start": 1}}, "effects": [
    {"on": ["turn_start"], "fill": {"reaction": "all"}}
  ]},
  "shield": {"effects": [
    {"on": ["hit"], "from": "reactions", "when": [{"reaction": ["some"]}],
     "do": [{"kind": "offer", "to": "holder", "for": "shield", "costs": {"reaction": 1}}]},
    {"on": ["choice"], "from": "reactions", "when": [{"for": ["shield"], "choice": ["yes"]}], "drain": {"reaction": 1},
     "do": [{"kind": "apply", "status": "shielded", "to": "holder"}]}
  ]},
  "shielded": {"resources": {"until": {"max": 1, "start": 1}}, "ends_when_empty": ["until"], "effects": [
    {"on": ["armor_class"], "do": [{"kind": "bonus", "amount": 5}]},
    {"on": ["turn_start"], "drain": {"until": 1}}
  ]},
  "opportunity attack": {"effects": [
    {"on": ["left_reach"], "from": "reactions", "when": [{"reaction": ["some"]}],
     "do": [{"kind": "offer", "to": "holder", "for": "opportunity attack", "costs": {"reaction": 1}}]},
    {"on": ["choice"], "from": "reactions", "when": [{"for": ["opportunity attack"], "choice": ["yes"]}], "drain": {"reaction": 1},
     "do": [{"kind": "strike", "to": "mover"}]}
  ]}
}`

func Example_reactions() {
	var b s.Book
	if err := json.Unmarshal([]byte(reactions), &b); err != nil {
		panic(err)
	}
	fmt.Println("compile finds:", len(b.Compile()))
	give := func(names ...string) s.Held {
		var held s.Held
		for _, name := range names {
			given, err := b.Give(name, nil)
			if err != nil {
				panic(err)
			}
			held = append(held, given)
		}
		return held
	}
	rolls := []int{15, 15, 17, 14, 9}
	answers := []bool{true, true, true}
	var log []string
	sword := facts{"weapon": "yes", s.FacetReach: s.Melee}
	t := table{book: b, rolls: &rolls, answers: &answers, log: &log,
		holds: map[string]s.Held{
			"wizard":  give("reactions", "shield"),
			"fighter": give("reactions", "opportunity attack"),
			"goblin":  {},
		},
		sheets: map[string]resolution.Sheet{
			"wizard":  {ArmorClass: 12},
			"fighter": {ArmorClass: 16, Weapon: sword, Damage: 8},
			"goblin":  {ArmorClass: 13, Weapon: sword, Damage: 5},
		}}
	show := func(what string) {
		fmt.Println(what)
		for _, line := range log {
			fmt.Println("  ", line)
		}
		log = log[:0]
	}
	goblinAttacks := func(what string) {
		t.strike(resolution.Strike{Attacker: "goblin", Target: "wizard"})
		show(what)
	}

	goblinAttacks("the goblin attacks the wizard:")
	goblinAttacks("and again, the same turn:")
	goblinAttacks("and again, with a better roll:")

	t.fire("wizard", ev(s.TurnStart, nil), nil)
	fmt.Println("the wizard's turn starts: holds", t.names("wizard"))

	leaves := func(what string) {
		_, happened, err := t.real().Happen(resolution.Happening{Hears: map[string]mechanics.Subject{"beside": "left_reach"},
			Parts: resolution.Parts{"mover": {"goblin"}, "beside": {"fighter"}}})
		if err != nil {
			panic(err)
		}
		t.write(happened)
		show(what)
	}
	leaves("the goblin walks away from the fighter:")
	leaves("and away again, the same turn:")
	// Output:
	// compile finds: 0
	// the goblin attacks the wizard:
	//    goblin rolls for attack, normal: 15 plus [] against 12, passed
	//    wizard is offered shield for 1 reaction: yes
	//    goblin rolls for attack, after the reaction, normal: 15 plus [] against 17, failed
	// and again, the same turn:
	//    goblin rolls for attack, normal: 15 plus [] against 17, failed
	// and again, with a better roll:
	//    goblin rolls for attack, normal: 17 plus [] against 17, passed
	//    goblin deals wizard 5 plus []
	// the wizard's turn starts: holds [reactions shield]
	// the goblin walks away from the fighter:
	//    fighter is offered opportunity attack for 1 reaction: yes
	//    fighter rolls for attack, normal: 14 plus [] against 13, passed
	//    fighter deals goblin 8 plus []
	// and away again, the same turn:
}
