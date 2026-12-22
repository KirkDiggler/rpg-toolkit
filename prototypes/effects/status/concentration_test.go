package status_test

import (
	"encoding/json"
	"fmt"

	s "github.com/KirkDiggler/rpg-toolkit/prototypes/effects/status"
)

// Concentration. A spell gives its statuses and "concentrating" under one
// link. When concentrating ends, for any reason, it ends everything on
// everyone that carries its link.
const spells = `{
  "bless": {"effects": [
    {"on": ["cast"], "do": [
      {"kind": "apply", "status": "blessed", "to": "targets", "link": "$link"},
      {"kind": "apply", "status": "concentrating", "to": "holder", "link": "$link", "with": {"link": "$link"}}]}
  ]},
  "hex": {"effects": [
    {"on": ["cast"], "do": [
      {"kind": "apply", "status": "hexed", "to": "targets", "link": "$link"},
      {"kind": "apply", "status": "concentrating", "to": "holder", "link": "$link", "with": {"link": "$link"}}]}
  ]},
  "blessed": {"effects": [
    {"on": ["attack", "save"], "do": [{"kind": "bonus", "dice": "1d4"}]}
  ]},
  "hexed": {"effects": [
    {"on": ["check"], "do": [{"kind": "mode", "toward": "disadvantage"}]}
  ]},
  "concentrating": {"resources": {"focus": {"max": 1, "start": 1}}, "ends_when_empty": ["focus"], "effects": [
    {"on": ["damaged"], "when": [{"save": ["failed"]}], "drain": {"focus": "all"}},
    {"on": ["ends"], "do": [{"kind": "end", "link": "$link", "to": "everyone"}]}
  ]}
}`

func Example_concentration() {
	var b s.Book
	if err := json.Unmarshal([]byte(spells), &b); err != nil {
		panic(err)
	}
	t := table{book: b, holds: map[string]s.Held{"cleric": {}, "fighter": {}, "rogue": {}, "ogre": {}}}
	// cast gives the caster the spell for one casting, fires it, and takes
	// it away again. The link is made up here: nothing mints one.
	cast := func(spell, link string, targets ...string) {
		given, err := b.Give(spell, map[string]any{"link": link})
		if err != nil {
			panic(err)
		}
		_, t.holds["cleric"] = t.holds["cleric"].Give(given)
		t.fire("cleric", ev("cast", nil), map[string][]string{"targets": targets})
		_, t.holds["cleric"] = t.holds["cleric"].End(func(held s.Status) bool { return held.Name == spell })
	}
	show := func(what string) {
		fmt.Printf("%s: cleric %v, fighter %v, rogue %v, ogre %v\n", what,
			t.names("cleric"), t.names("fighter"), t.names("rogue"), t.names("ogre"))
	}

	cast("bless", "bless#1", "fighter", "rogue")
	show("bless is cast")
	_, dice := s.Sum(s.Of[s.Bonus](ask(t.holds["fighter"], ev(s.Attack, nil))))
	fmt.Println("the fighter attacks: adds", dice)

	t.fire("cleric", ev(s.Damaged, facts{"save": "passed"}), nil)
	show("the cleric is hit, and holds on")
	t.fire("cleric", ev(s.Damaged, facts{"save": "failed"}), nil)
	show("the cleric is hit, and loses it")

	cast("bless", "bless#2", "fighter", "rogue")
	cast("hex", "hex#1", "ogre")
	show("bless again, then hex")
	// Output:
	// bless is cast: cleric [concentrating], fighter [blessed], rogue [blessed], ogre []
	// the fighter attacks: adds [1d4]
	// the cleric is hit, and holds on: cleric [concentrating], fighter [blessed], rogue [blessed], ogre []
	// the cleric is hit, and loses it: cleric [], fighter [], rogue [], ogre []
	// bless again, then hex: cleric [concentrating], fighter [], rogue [], ogre [hexed]
}
