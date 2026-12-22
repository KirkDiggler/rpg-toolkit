package status_test

import (
	"encoding/json"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/prototypes/effects/resolution"
	s "github.com/KirkDiggler/rpg-toolkit/prototypes/effects/status"
)

// Three things a Table refuses. Compile passes all of this book: none of
// it can be seen from the data.
const refusals = `{
  "hiccups": {"effects": [
    {"on": ["ends"], "do": [{"kind": "apply", "status": "hiccups", "to": "holder"}]}
  ]},
  "fright": {"effects": [
    {"on": ["damaged"], "do": [{"kind": "apply", "status": "hiccups", "to": "holder"}]}
  ]},
  "poison": {"effects": [
    {"on": ["turn_start"], "do": [{"kind": "save", "to": "holder", "ability": "con", "dc": 12, "for": "poison"}]},
    {"on": ["save_result"], "when": [{"for": ["poison"], "save": ["failed"]}],
     "do": [{"kind": "damage", "amount": 3, "type": "poison", "to": "holder"}]}
  ]},
  "shove": {"effects": [
    {"on": ["damage"], "do": [{"kind": "apply", "status": "poison", "to": "target"}]}
  ]}
}`

func Example_table() {
	var b s.Book
	if err := json.Unmarshal([]byte(refusals), &b); err != nil {
		panic(err)
	}
	fmt.Println("compile finds:", len(b.Compile()))
	give := func(name string) s.Status {
		given, err := b.Give(name, nil)
		if err != nil {
			panic(err)
		}
		return given
	}
	t := resolution.Table{Book: b, Holds: map[string]s.Held{"goblin": {give("poison"), give("hiccups")}, "ogre": {give("shove")}}}

	_, _, err := t.Fire("goblin", ev(s.TurnStart, nil))
	fmt.Println("a save with nobody to roll:", err)

	// Hiccups given again is replaced; being replaced is an ending; its
	// last word is to give hiccups again.
	t.Holds["goblin"] = s.Held{give("hiccups"), give("fright")}
	_, _, err = t.Fire("goblin", ev(s.Damaged, nil))
	fmt.Println("a status that gives itself as it ends:", err)

	_, _, err = t.Fire("ogre", ev(s.Damage, nil))
	fmt.Println("a target nobody named:", err)
	// Output:
	// compile finds: 0
	// a save with nobody to roll: a roll for "poison" needs a die, and there is no outside
	// a status that gives itself as it ends: more than 100 steps followed from one happening
	// a target nobody named: the happening has no "target"
}
