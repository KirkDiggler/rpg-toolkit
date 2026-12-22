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
  "paralyzed": {"rules": [
    {"on": ["save"], "when": [{"ability": ["str", "dex"]}], "do": [{"kind": "auto_fail"}]},
    {"on": ["attacked"], "do": [{"kind": "mode", "toward": "advantage"}]}
  ]},
  "blinded": {"rules": [
    {"on": ["attacked"], "do": [{"kind": "mode", "toward": "advantage"}]},
    {"on": ["attack"], "do": [{"kind": "mode", "toward": "disadvantage"}]}
  ]},
  "rage": {"resources": {"continuation": {"max": 1, "start": 0}}, "rules": [
    {"on": ["check", "save"], "when": [{"ability": ["str"]}], "do": [{"kind": "mode", "toward": "advantage"}]},
    {"on": ["damage"], "when": [{"reach": ["melee"], "ability": ["str"]}], "do": [{"kind": "bonus", "amount": 2}]},
    {"on": ["damaged"], "when": [{"type": ["bludgeoning", "piercing", "slashing"]}], "do": [{"kind": "resistance"}]},
    {"on": ["attack", "damaged"], "gain": {"continuation": 1}},
    {"on": ["turn_end"], "cost": {"continuation": 1}, "else": "end"}
  ]},
  "bless": {"rules": [
    {"on": ["attack", "save"], "do": [{"kind": "bonus", "dice": "1d4"}]}
  ]},
  "giant strength": {"rules": [
    {"on": ["ability_score"], "when": [{"ability": ["str"]}], "do": [{"kind": "bonus", "amount": 2}]}
  ]},
  "ray of frost": {"rules": [
    {"on": ["speed"], "do": [{"kind": "bonus", "amount": -10}]}
  ]},
  "archery": {"rules": [
    {"on": ["attack"], "when": [{"reach": ["ranged"]}], "do": [{"kind": "bonus", "amount": 2}]}
  ]},
  "dueling": {"rules": [
    {"on": ["damage"], "when": [{"reach": ["melee"], "hands": ["one"], "other_hand": ["empty", "shield"]}],
     "do": [{"kind": "bonus", "amount": 2}]}
  ]},
  "sneak attack": {"resources": {"sneak_attack": {"max": 1, "start": 1}}, "rules": [
    {"on": ["damage"],
     "when": [{"finesse": ["yes"], "mode": ["advantage"]},
              {"reach": ["ranged"], "mode": ["advantage"]},
              {"finesse": ["yes"], "enemy_beside_target": ["yes"], "mode": ["advantage", "normal"]},
              {"reach": ["ranged"], "enemy_beside_target": ["yes"], "mode": ["advantage", "normal"]}],
     "cost": {"sneak_attack": 1},
     "do": [{"kind": "bonus", "dice": "1d6"}]},
    {"on": ["turn_start"], "gain": {"sneak_attack": 1}}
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
		`{"rules": [{"on": ["attack"], "do": [{"kind": "frightened"}]}]}`,
		`{"rules": [{"on": ["speed"], "do": [{"kind": "bonus", "feet": -10}]}]}`,
		`{"rules": [{"on": ["attack"], "do": [{"amount": 2}]}]}`,
		`{"rules": [{"on": ["attack"], "then": []}]}`,
		`{"rules": [{"on": ["damage"], "cost": {"sneak_atack": 1}}]}`,
		`{"resources": {"uses": {"max": 1}}, "rules": [{"on": ["damage"], "cost": {"uses": 1}, "else": "explode"}]}`,
	} {
		_, err := s.Decode([]byte(bad))
		fmt.Println(err)
	}
	// Output:
	// rule 0, do 0: unknown kind "frightened"
	// rule 0, do 0 (bonus): json: unknown field "feet"
	// rule 0, do 0: no kind
	// decode condition: json: unknown field "then"
	// rule 0 pays "sneak_atack", which is not a declared resource
	// rule 0: unknown else "explode"
}
