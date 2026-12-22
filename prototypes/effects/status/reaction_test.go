package status_test

import (
	"encoding/json"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/prototypes/effects/mechanics"
	"github.com/KirkDiggler/rpg-toolkit/prototypes/effects/resolution"
	s "github.com/KirkDiggler/rpg-toolkit/prototypes/effects/status"
)

// What a turn gives a creature: an action and a reaction, back at the start
// of its turn. An attack costs the action, at the door. Shield costs the
// reaction and a spell slot, from two statuses, when its holder is hit, and
// may turn that hit into a miss. An opportunity attack costs the reaction,
// when someone leaves the holder's reach.
const reactions = `{
  "turn": {"resources": {"action": {"max": 1, "start": 1}, "reaction": {"max": 1, "start": 1}}, "effects": [
    {"on": ["turn_start"], "fill": {"action": "all", "reaction": "all"}}
  ]},
  "spell slots": {"resources": {"slots": {"max": "$slots", "start": "$slots"}}},
  "shield": {"effects": [
    {"on": ["hit"],
     "do": [{"kind": "offer", "to": "holder", "for": "shield", "costs": {"turn": {"reaction": 1}, "spell slots": {"slots": 1}}}]},
    {"on": ["choice"], "when": [{"for": ["shield"], "choice": ["yes"]}],
     "do": [{"kind": "apply", "status": "shielded", "to": "holder"}]}
  ]},
  "shielded": {"resources": {"until": {"max": 1, "start": 1}}, "ends_when_empty": ["until"], "effects": [
    {"on": ["armor_class"], "do": [{"kind": "bonus", "amount": 5}]},
    {"on": ["turn_start"], "drain": {"until": 1}}
  ]},
  "opportunity attack": {"effects": [
    {"on": ["left_reach"],
     "do": [{"kind": "offer", "to": "holder", "for": "opportunity attack", "costs": {"turn": {"reaction": 1}}}]},
    {"on": ["choice"], "when": [{"for": ["opportunity attack"], "choice": ["yes"]}],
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
			given, err := b.Give(name, map[string]any{"slots": 1})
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
			"wizard":  give("turn", "spell slots", "shield"),
			"fighter": give("turn", "opportunity attack"),
			"goblin":  give("turn"),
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
	action := mechanics.Cost{"turn": {"action": 1}}
	goblinAttacks := func(what string) {
		_, happened, err := t.real().Strike(resolution.Strike{Attacker: "goblin", Target: "wizard", Cost: action})
		t.write(happened)
		show(what)
		if err != nil {
			fmt.Println("   refused:", err)
		}
		t.fire("goblin", ev(s.TurnStart, nil), nil)
	}

	goblinAttacks("the goblin attacks the wizard:")
	t.holds["goblin"], _ = t.holds["goblin"].Pay(action)
	goblinAttacks("the goblin, its action already spent, attacks:")
	goblinAttacks("next turn it attacks, and rolls 15 again:")
	t.fire("wizard", ev(s.TurnStart, nil), nil)
	fmt.Println("the wizard's turn starts: holds", t.names("wizard"))
	goblinAttacks("the goblin attacks, rolling 17: the wizard has a reaction and no slot:")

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
	//    wizard is offered shield for 1 slots for 1 reaction: yes
	//    goblin rolls for attack, after the reaction, normal: 15 plus [] against 17, failed
	// the goblin, its action already spent, attacks:
	//    refused: goblin cannot pay: turn: "action" has 0, and 1 was wanted
	// next turn it attacks, and rolls 15 again:
	//    goblin rolls for attack, normal: 15 plus [] against 17, failed
	// the wizard's turn starts: holds [turn spell slots shield]
	// the goblin attacks, rolling 17: the wizard has a reaction and no slot:
	//    goblin rolls for attack, normal: 17 plus [] against 12, passed
	//    goblin deals wizard 5 plus []
	// the goblin walks away from the fighter:
	//    fighter is offered opportunity attack for 1 reaction: yes
	//    fighter rolls for attack, normal: 14 plus [] against 13, passed
	//    fighter deals goblin 8 plus []
	// and away again, the same turn:
}
