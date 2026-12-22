package status_test

import (
	"encoding/json"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/prototypes/effects/mechanics"
	s "github.com/KirkDiggler/rpg-toolkit/prototypes/effects/status"
)

// A pool two statuses share. The slots are a status of their own. Divine
// smite and a spell each have effects that work "from" it: they drain it,
// and their whens read it, as if it were their own.
const shared = `{
  "spell slots": {"resources": {"slots": {"max": "$slots", "start": "$slots"}}, "effects": [
    {"on": ["long_rest"], "fill": {"slots": "all"}}
  ]},
  "divine smite": {"effects": [
    {"on": ["damage"], "from": "spell slots", "when": [{"weapon": ["yes"], "slots": ["some"]}],
     "do": [{"kind": "offer", "to": "holder", "for": "divine smite", "costs": {"slots": 1}}]},
    {"on": ["choice"], "from": "spell slots", "when": [{"for": ["divine smite"], "choice": ["yes"]}],
     "drain": {"slots": 1}, "do": [{"kind": "bonus", "dice": "2d8"}]}
  ]},
  "shield of faith": {"effects": [
    {"on": ["cast"], "from": "spell slots", "drain": {"slots": 1},
     "do": [{"kind": "apply", "status": "shielded", "to": "holder"}]}
  ]},
  "shielded": {"effects": [
    {"on": ["armor_class"], "do": [{"kind": "bonus", "amount": 2}]}
  ]}
}`

func Example_sharedPool() {
	var b s.Book
	if err := json.Unmarshal([]byte(shared), &b); err != nil {
		panic(err)
	}
	give := func(name string, params map[string]any) s.Status {
		given, err := b.Give(name, params)
		if err != nil {
			panic(err)
		}
		return given
	}
	answers := []bool{true}
	var log []string
	t := table{book: b, answers: &answers, log: &log, holds: map[string]s.Held{
		"paladin": {give("spell slots", map[string]any{"slots": 2}), give("divine smite", nil), give("shield of faith", nil)},
	}}
	slots := func() any {
		for _, held := range t.holds["paladin"] {
			if held.Name == "spell slots" {
				return held.Resources["slots"].Have
			}
		}
		return "none"
	}
	step := func(what string, e mechanics.Subject, eventFacts facts) {
		dos := t.fire("paladin", ev(e, eventFacts), nil)
		_, added := s.Sum(s.Of[s.Bonus](dos))
		fmt.Println(what)
		for _, line := range log {
			fmt.Println("  ", line)
		}
		log = log[:0]
		fmt.Printf("   adds %v, slots left %v, holds %v\n", added, slots(), t.names("paladin"))
	}
	step("the paladin hits:", "damage", facts{"weapon": "yes"})
	step("casts shield of faith:", "cast", nil)
	step("hits again:", "damage", facts{"weapon": "yes"})
	step("casts shield of faith again:", "cast", nil)
	step("a long rest:", "long_rest", nil)
	t.holds["paladin"] = t.holds["paladin"][1:]
	step("with the slots taken away, casts:", "cast", nil)
	// Output:
	// the paladin hits:
	//    paladin is offered divine smite for 1 slots: yes
	//    adds [2d8], slots left 1, holds [spell slots divine smite shield of faith]
	// casts shield of faith:
	//    adds [], slots left 0, holds [spell slots divine smite shield of faith shielded]
	// hits again:
	//    adds [], slots left 0, holds [spell slots divine smite shield of faith shielded]
	// casts shield of faith again:
	//    adds [], slots left 0, holds [spell slots divine smite shield of faith shielded]
	// a long rest:
	//    adds [], slots left 2, holds [spell slots divine smite shield of faith shielded]
	// with the slots taken away, casts:
	//    adds [], slots left none, holds [divine smite shield of faith shielded]
}
