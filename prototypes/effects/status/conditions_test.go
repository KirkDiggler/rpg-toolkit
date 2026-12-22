package status_test

import (
	"encoding/json"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/prototypes/effects/mechanics"
	s "github.com/KirkDiggler/rpg-toolkit/prototypes/effects/status"
)

// Every condition, feature and spell the examples hold, written as data.
// Each is its resources and rules; each rule reads: on these events, when
// these facts hold, at this cost, do these things.
const conditions = `{
  "paralyzed": {"effects": [
    {"on": ["save"], "when": [{"ability": ["str", "dex"]}], "do": [{"kind": "auto_fail"}]},
    {"on": ["attacked"], "do": [{"kind": "mode", "toward": "advantage"}]}
  ]},
  "blinded": {"effects": [
    {"on": ["attacked"], "do": [{"kind": "mode", "toward": "advantage"}]},
    {"on": ["attack"], "do": [{"kind": "mode", "toward": "disadvantage"}]}
  ]},
  "rage": {"resources": {"continuation": {"max": 1, "start": 0}, "raging": {"max": 1, "start": 1}},
           "ends_when_empty": ["raging"], "effects": [
    {"on": ["check", "save"], "when": [{"ability": ["str"]}], "do": [{"kind": "mode", "toward": "advantage"}]},
    {"on": ["damage"], "when": [{"reach": ["melee"], "ability": ["str"]}], "do": [{"kind": "bonus", "amount": 2}]},
    {"on": ["damaged"], "when": [{"type": ["bludgeoning", "piercing", "slashing"]}], "do": [{"kind": "resistance"}]},
    {"on": ["attack", "damaged"], "fill": {"continuation": 1}},
    {"on": ["turn_end"], "when": [{"continuation": ["some"]}], "drain": {"continuation": "all"}},
    {"on": ["turn_end"], "when": [{"continuation": ["empty"]}], "drain": {"raging": "all"}}
  ]},
  "bless": {"effects": [
    {"on": ["attack", "save"], "do": [{"kind": "bonus", "dice": "1d4"}]}
  ]},
  "giant strength": {"effects": [
    {"on": ["ability_score"], "when": [{"ability": ["str"]}], "do": [{"kind": "bonus", "amount": 2}]}
  ]},
  "ray of frost": {"effects": [
    {"on": ["speed"], "do": [{"kind": "bonus", "amount": -10}]}
  ]},
  "archery": {"effects": [
    {"on": ["attack"], "when": [{"reach": ["ranged"]}], "do": [{"kind": "bonus", "amount": 2}]}
  ]},
  "dueling": {"effects": [
    {"on": ["damage"], "when": [{"reach": ["melee"], "hands": ["one"], "other_hand": ["empty", "shield"]}],
     "do": [{"kind": "bonus", "amount": 2}]}
  ]},
  "sneak attack": {"resources": {"sneak_attack": {"max": 1, "start": 1}}, "effects": [
    {"on": ["damage"],
     "when": [{"finesse": ["yes"], "mode": ["advantage"]},
              {"reach": ["ranged"], "mode": ["advantage"]},
              {"finesse": ["yes"], "enemy_beside_target": ["yes"], "mode": ["advantage", "normal"]},
              {"reach": ["ranged"], "enemy_beside_target": ["yes"], "mode": ["advantage", "normal"]}],
     "drain": {"sneak_attack": 1},
     "do": [{"kind": "bonus", "dice": "1d6"}]},
    {"on": ["turn_start"], "fill": {"sneak_attack": 1}}
  ]}
}`

// holding loads the named conditions: what one creature holds.
func holding(names ...string) s.Held {
	var byName map[string]json.RawMessage
	if err := json.Unmarshal([]byte(conditions), &byName); err != nil {
		panic(err)
	}
	var held s.Held
	for _, name := range names {
		c, err := s.Decode(byName[name])
		if err != nil {
			panic(fmt.Sprintf("%s: %v", name, err))
		}
		held = append(held, c)
	}
	return held
}

// facts is short for an event's facts in these examples.
type facts = mechanics.Facts

// ev is the event: what fired, and its facts.
func ev(subject mechanics.Subject, f facts) mechanics.Event {
	return mechanics.Event{Subject: subject, Facts: f}
}

// ask is what held would do on e, without e having happened: nothing is
// spent.
func ask(held s.Held, e mechanics.Event) []s.Do {
	dos, _ := held.Fire(e)
	return dos
}

// Data that does not say a known thing fails, and says where.
func Example_badData() {
	for _, bad := range []string{
		`{"effects": [{"on": ["attack"], "do": [{"kind": "frightened"}]}]}`,
		`{"effects": [{"on": ["speed"], "do": [{"kind": "bonus", "feet": -10}]}]}`,
		`{"effects": [{"on": ["attack"], "do": [{"amount": 2}]}]}`,
		`{"effects": [{"on": ["attack"], "then": []}]}`,
		`{"effects": [{"on": ["damage"], "drain": {"sneak_atack": 1}}]}`,
		`{"resources": {"uses": {"max": 1}}, "effects": [{"on": ["damage"], "drain": {"uses": 1}, "else": "explode"}]}`,
		`{"again": "strongest"}`,
		`{"effects": [{"on": ["atack"]}]}`,
		`{"effects": [{"on": ["attack"], "when": [{"reech": ["melee"]}]}]}`,
	} {
		_, err := s.Decode([]byte(bad))
		fmt.Println(err)
	}
	// Output:
	// effect 0, do 0: unknown kind "frightened"
	// effect 0, do 0 (bonus): json: unknown field "feet"
	// effect 0, do 0: no kind
	// decode status: json: unknown field "then"
	// effect 0 drains "sneak_atack", which is not a declared resource
	// decode status: json: unknown field "else"
	// unknown again "strongest"
	// effect 0: unknown event "atack"
	// effect 0: unknown fact "reech"
}
