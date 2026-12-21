package status_test

import (
	"encoding/json"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/prototypes/effects/mechanics"
	s "github.com/KirkDiggler/rpg-toolkit/prototypes/effects/status"
)

// Every condition, feature and spell the examples hold, written as data.
// Each is a store and rules; each rule reads: on these events, when these
// facts hold, do these things, set these stored facts.
const conditions = `{
  "paralyzed": {"rules": [
    {"on": ["save"], "when": [{"ability": ["str", "dex"]}], "do": [{"kind": "auto_fail"}]},
    {"on": ["attacked"], "do": [{"kind": "mode", "toward": "advantage"}]}
  ]},
  "blinded": {"rules": [
    {"on": ["attacked"], "do": [{"kind": "mode", "toward": "advantage"}]},
    {"on": ["attack"], "do": [{"kind": "mode", "toward": "disadvantage"}]}
  ]},
  "rage": {"store": {"attacked": "no", "hit": "no"}, "rules": [
    {"on": ["check", "save"], "when": [{"ability": ["str"]}], "do": [{"kind": "mode", "toward": "advantage"}]},
    {"on": ["damage"], "when": [{"reach": ["melee"], "ability": ["str"]}], "do": [{"kind": "bonus", "amount": 2}]},
    {"on": ["damaged"], "when": [{"type": ["bludgeoning", "piercing", "slashing"]}], "do": [{"kind": "resistance"}]},
    {"on": ["attack"], "set": {"attacked": "yes"}},
    {"on": ["damaged"], "set": {"hit": "yes"}},
    {"on": ["turn_end"], "when": [{"attacked": ["no"], "hit": ["no"]}], "end": true},
    {"on": ["turn_end"], "set": {"attacked": "no", "hit": "no"}}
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
  "sneak attack": {"store": {"used": "no"}, "rules": [
    {"on": ["damage"],
     "when": [{"finesse": ["yes"], "mode": ["advantage"], "used": ["no"]},
              {"reach": ["ranged"], "mode": ["advantage"], "used": ["no"]},
              {"finesse": ["yes"], "enemy_beside_target": ["yes"], "mode": ["advantage", "normal"], "used": ["no"]},
              {"reach": ["ranged"], "enemy_beside_target": ["yes"], "mode": ["advantage", "normal"], "used": ["no"]}],
     "do": [{"kind": "bonus", "dice": "1d6"}],
     "set": {"used": "yes"}},
    {"on": ["turn_start"], "set": {"used": "no"}}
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

// ask is what held would do on e, without e having happened: the stores are
// not kept.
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
		`{"store": {"used": "no"}, "rules": [{"on": ["damage"], "set": {"usd": "yes"}}]}`,
	} {
		_, err := s.Decode([]byte(bad))
		fmt.Println(err)
	}
	// Output:
	// rule 0, do 0: unknown kind "frightened"
	// rule 0, do 0 (bonus): json: unknown field "feet"
	// rule 0, do 0: no kind
	// decode condition: json: unknown field "then"
	// rule 0 sets "usd", which the store does not declare
}
