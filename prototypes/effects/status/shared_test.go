package status_test

import (
	"encoding/json"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/prototypes/effects/mechanics"
	s "github.com/KirkDiggler/rpg-toolkit/prototypes/effects/status"
)

// A pool two statuses share. The slots are a status of their own; divine
// smite and a spell each ask to spend from it, and go on if they could.
const shared = `{
  "spell slots": {"resources": {"slots": {"max": "$slots", "start": "$slots"}}, "effects": [
    {"on": ["long_rest"], "fill": {"slots": "all"}}
  ]},
  "divine smite": {"effects": [
    {"on": ["damage"], "when": [{"weapon": ["yes"]}],
     "do": [{"kind": "offer", "to": "holder", "for": "divine smite", "costs": {"slots": 1}}]},
    {"on": ["choice"], "when": [{"for": ["divine smite"], "choice": ["yes"]}],
     "do": [{"kind": "spend", "from": "spell slots", "resource": "slots", "amount": 1, "for": "divine smite"}]},
    {"on": ["spent"], "when": [{"for": ["divine smite"], "spent": ["yes"]}],
     "do": [{"kind": "bonus", "dice": "2d8"}]}
  ]},
  "shield of faith": {"effects": [
    {"on": ["cast"],
     "do": [{"kind": "spend", "from": "spell slots", "resource": "slots", "amount": 1, "for": "shield of faith"}]},
    {"on": ["spent"], "when": [{"for": ["shield of faith"], "spent": ["yes"]}],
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
	slots := func() int { return t.holds["paladin"][0].Resources["slots"].Have }
	step := func(what string, e mechanics.Subject, eventFacts facts) {
		dos := t.fire("paladin", ev(e, eventFacts), nil)
		_, added := s.Sum(s.Of[s.Bonus](dos))
		fmt.Println(what)
		for _, line := range log {
			fmt.Println("  ", line)
		}
		log = log[:0]
		fmt.Printf("   adds %v, slots left %d, holds %v\n", added, slots(), t.names("paladin"))
	}
	step("the paladin hits:", "damage", facts{"weapon": "yes"})
	step("casts shield of faith:", "cast", nil)
	step("hits again:", "damage", facts{"weapon": "yes"})
	step("casts shield of faith again:", "cast", nil)
	step("a long rest:", "long_rest", nil)
	// Output:
	// the paladin hits:
	//    paladin is offered divine smite for 1 slots: yes
	//    paladin spends 1 slots for divine smite: yes
	//    adds [2d8], slots left 1, holds [spell slots divine smite shield of faith]
	// casts shield of faith:
	//    paladin spends 1 slots for shield of faith: yes
	//    adds [], slots left 0, holds [spell slots divine smite shield of faith shielded]
	// hits again:
	//    paladin is not offered divine smite: no slots
	//    adds [], slots left 0, holds [spell slots divine smite shield of faith shielded]
	// casts shield of faith again:
	//    paladin spends 1 slots for shield of faith: no
	//    adds [], slots left 0, holds [spell slots divine smite shield of faith shielded]
	// a long rest:
	//    adds [], slots left 2, holds [spell slots divine smite shield of faith shielded]
}
