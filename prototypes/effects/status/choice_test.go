package status_test

import (
	"encoding/json"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/prototypes/effects/mechanics"
	s "github.com/KirkDiggler/rpg-toolkit/prototypes/effects/status"
)

// The holder chooses. An effect offers; the answer comes back as an event;
// another effect of the same status spends and does, if the answer was yes.
const choices = `{
  "battle master": {"resources": {"dice": {"max": "$dice", "start": "$dice"}}, "effects": [
    {"on": ["damage"], "when": [{"weapon": ["yes"]}],
     "do": [{"kind": "offer", "to": "holder", "for": "trip attack", "costs": {"dice": 1}}]},
    {"on": ["choice"], "when": [{"for": ["trip attack"], "choice": ["yes"]}], "drain": {"dice": 1},
     "do": [{"kind": "bonus", "dice": "1d8"},
            {"kind": "save", "to": "target", "ability": "str", "dc": "$dc", "for": "trip attack"}]},
    {"on": ["save_result"], "when": [{"for": ["trip attack"], "save": ["failed"]}],
     "do": [{"kind": "apply", "status": "prone", "to": "saver"}]},
    {"on": ["short_rest"], "fill": {"dice": "all"}}
  ]},
  "prone": {"effects": [
    {"on": ["attacked"], "when": [{"reach": ["melee"]}], "do": [{"kind": "mode", "toward": "advantage"}]}
  ]},
  "bardic inspiration": {"resources": {"uses": {"max": "$uses", "start": "$uses"}}, "effects": [
    {"on": ["inspire"], "drain": {"uses": 1},
     "do": [{"kind": "apply", "status": "inspired", "to": "target", "with": {"die": "$die"}}]}
  ]},
  "inspired": {"resources": {"die": {"max": 1, "start": 1}}, "ends_when_empty": ["die"], "effects": [
    {"on": ["attack", "check", "save"], "do": [{"kind": "offer", "to": "holder", "for": "bardic inspiration", "costs": {"die": 1}}]},
    {"on": ["choice"], "when": [{"for": ["bardic inspiration"], "choice": ["yes"]}], "drain": {"die": 1},
     "do": [{"kind": "bonus", "dice": "$die"}]}
  ]}
}`

func Example_choice() {
	var b s.Book
	if err := json.Unmarshal([]byte(choices), &b); err != nil {
		panic(err)
	}
	give := func(name string, params map[string]any) s.Status {
		given, err := b.Give(name, params)
		if err != nil {
			panic(err)
		}
		return given
	}
	rolls := []int{7, 18}
	answers := []bool{true, false, true, true, false, true}
	var log []string
	t := table{book: b, rolls: &rolls, answers: &answers, log: &log, holds: map[string]s.Held{
		"fighter": {give("battle master", map[string]any{"dice": 2, "dc": 13})},
		"bard":    {give("bardic inspiration", map[string]any{"uses": 3, "die": "1d6"})},
		"ogre":    {}, "rogue": {},
	}}
	dice := func() int { return t.holds["fighter"][0].Resources["dice"].Have }
	step := func(what, holder string, e mechanics.Subject, eventFacts facts, target string) {
		dos := t.fire(holder, ev(e, eventFacts), map[string][]string{"target": {target}})
		_, added := s.Sum(s.Of[s.Bonus](dos))
		fmt.Println(what)
		for _, line := range log {
			fmt.Println("  ", line)
		}
		log = log[:0]
		fmt.Printf("   adds %v\n", added)
	}

	step("the fighter hits the ogre:", "fighter", "damage", facts{"weapon": "yes"}, "ogre")
	fmt.Println("   dice left", dice(), "- ogre holds", t.names("ogre"))
	step("hits again, and holds back:", "fighter", "damage", facts{"weapon": "yes"}, "ogre")
	step("hits again:", "fighter", "damage", facts{"weapon": "yes"}, "ogre")
	fmt.Println("   dice left", dice())
	step("hits again, with no dice left:", "fighter", "damage", facts{"weapon": "yes"}, "ogre")
	t.fire("fighter", ev("short_rest", nil), nil)
	fmt.Println("a short rest: dice left", dice())

	t.fire("bard", ev("inspire", nil), map[string][]string{"target": {"rogue"}})
	fmt.Println("the bard inspires the rogue: uses left", t.holds["bard"][0].Resources["uses"].Have, "- rogue holds", t.names("rogue"))
	step("the rogue attacks, and saves it:", "rogue", "attack", nil, "ogre")
	step("the rogue attacks, and uses it:", "rogue", "attack", nil, "ogre")
	fmt.Println("   rogue holds", t.names("rogue"))
	// Output:
	// the fighter hits the ogre:
	//    fighter is offered trip attack for 1 dice: yes
	//    ogre rolls for trip attack, normal: 7 plus [] against 13, failed
	//    adds [1d8]
	//    dice left 1 - ogre holds [prone]
	// hits again, and holds back:
	//    fighter is offered trip attack for 1 dice: no
	//    adds []
	// hits again:
	//    fighter is offered trip attack for 1 dice: yes
	//    ogre rolls for trip attack, normal: 18 plus [] against 13, passed
	//    adds [1d8]
	//    dice left 0
	// hits again, with no dice left:
	//    fighter is offered trip attack for 1 dice: yes
	//    adds []
	// a short rest: dice left 2
	// the bard inspires the rogue: uses left 2 - rogue holds [inspired]
	// the rogue attacks, and saves it:
	//    rogue is offered bardic inspiration for 1 die: no
	//    adds []
	// the rogue attacks, and uses it:
	//    rogue is offered bardic inspiration for 1 die: yes
	//    adds [1d6]
	//    rogue holds []
}
