package status_test

import (
	"encoding/json"
	"fmt"

	s "github.com/KirkDiggler/rpg-toolkit/prototypes/effects/status"
)

// Saves that change things. An effect asks for a save; the result comes
// back as an event; another effect of the same status goes on from it.
const saves = `{
  "wolf's bite": {"effects": [
    {"on": ["damage"], "do": [{"kind": "save", "to": "target", "ability": "str", "dc": 11, "for": "bite"}]},
    {"on": ["save_result"], "when": [{"for": ["bite"], "save": ["failed"]}],
     "do": [{"kind": "apply", "status": "prone", "to": "saver"}]}
  ]},
  "prone": {"effects": [
    {"on": ["attacked"], "when": [{"reach": ["melee"]}], "do": [{"kind": "mode", "toward": "advantage"}]}
  ]},
  "burning hands": {"effects": [
    {"on": ["cast"], "do": [{"kind": "save", "to": "targets", "ability": "dex", "dc": 13, "for": "burning hands"}]},
    {"on": ["save_result"], "when": [{"for": ["burning hands"], "save": ["failed"]}],
     "do": [{"kind": "damage", "amount": "$full", "type": "fire", "to": "saver"}]},
    {"on": ["save_result"], "when": [{"for": ["burning hands"], "save": ["passed"]}],
     "do": [{"kind": "damage", "amount": "$half", "type": "fire", "to": "saver"}]}
  ]},
  "danger sense": {"effects": [
    {"on": ["save"], "when": [{"ability": ["dex"]}], "do": [{"kind": "mode", "toward": "advantage"}]}
  ]},
  "paralyzed": {"effects": [
    {"on": ["save"], "when": [{"ability": ["str", "dex"]}], "do": [{"kind": "auto_fail"}]}
  ]},
  "blessed": {"effects": [
    {"on": ["attack", "save"], "do": [{"kind": "bonus", "dice": "1d4"}]}
  ]},
  "concentrating": {"resources": {"focus": {"max": 1, "start": 1}}, "ends_when_empty": ["focus"], "effects": [
    {"on": ["damaged"], "do": [{"kind": "save", "to": "holder", "ability": "con", "dc": 10, "for": "concentration"}]},
    {"on": ["save_result"], "when": [{"for": ["concentration"], "save": ["failed"]}], "drain": {"focus": "all"}},
    {"on": ["ends"], "do": [{"kind": "end", "link": "$link", "to": "everyone"}]}
  ]}
}`

func Example_saves() {
	var b s.Book
	if err := json.Unmarshal([]byte(saves), &b); err != nil {
		panic(err)
	}
	give := func(name, link string, params map[string]any) s.Status {
		given, err := b.Give(name, params)
		if err != nil {
			panic(err)
		}
		given.Link = link
		return given
	}
	rolls := []int{8, 15, 5, 4, 16, 19, 12, 3}
	var log []string
	t := table{book: b, rolls: &rolls, log: &log, holds: map[string]s.Held{
		"wolf":      {give("wolf's bite", "", nil)},
		"wizard":    {give("burning hands", "", map[string]any{"full": 6, "half": 3})},
		"barbarian": {give("danger sense", "", nil)},
		"ghoul":     {give("paralyzed", "", nil)},
		"cleric":    {give("concentrating", "bless#1", map[string]any{"link": "bless#1"})},
		"fighter":   {give("blessed", "bless#1", nil)},
		"squire":    {}, "knight": {}, "goblin": {},
	}}
	flush := func(what string) {
		fmt.Println(what)
		for _, line := range log {
			fmt.Println("  ", line)
		}
		log = log[:0]
	}

	t.fire("wolf", ev(s.Damage, nil), map[string][]string{"target": {"squire"}})
	t.fire("wolf", ev(s.Damage, nil), map[string][]string{"target": {"knight"}})
	flush("the wolf bites the squire, then the knight:")
	fmt.Println("   squire holds", t.names("squire"), "- knight holds", t.names("knight"))

	t.fire("wizard", ev("cast", nil), map[string][]string{"targets": {"goblin", "barbarian", "ghoul"}})
	flush("burning hands on a goblin, a barbarian and a paralyzed ghoul:")

	t.fire("cleric", ev(s.Damaged, nil), nil)
	flush("the cleric is hit:")
	fmt.Println("   fighter holds", t.names("fighter"))
	t.fire("cleric", ev(s.Damaged, nil), nil)
	flush("the cleric is hit again:")
	fmt.Println("   cleric holds", t.names("cleric"), "- fighter holds", t.names("fighter"))
	// Output:
	// the wolf bites the squire, then the knight:
	//    squire rolls for bite, normal: 8 plus [] against 11, failed
	//    knight rolls for bite, normal: 15 plus [] against 11, passed
	//    squire holds [prone] - knight holds []
	// burning hands on a goblin, a barbarian and a paralyzed ghoul:
	//    goblin rolls for burning hands, normal: 5 plus [] against 13, failed
	//    goblin takes 6 fire
	//    barbarian rolls for burning hands, advantage: 16 plus [] against 13, passed
	//    barbarian takes 3 fire
	//    ghoul rolls for burning hands, normal: 19 plus [] against 13, failed
	//    ghoul takes 6 fire
	// the cleric is hit:
	//    cleric rolls for concentration, normal: 12 plus [] against 10, passed
	//    fighter holds [blessed]
	// the cleric is hit again:
	//    cleric rolls for concentration, normal: 3 plus [] against 10, failed
	//    cleric holds [] - fighter holds []
}
