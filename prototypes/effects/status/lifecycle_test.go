package status_test

import (
	"encoding/json"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/prototypes/effects/mechanics"
	s "github.com/KirkDiggler/rpg-toolkit/prototypes/effects/status"
)

// Four statuses that used a resource only to remember something, written
// with lifecycle rules: nothing is paid, and none of them has a pool.
//
//	sneak attack    was a pool of 1, drained by the bonus, filled at turn start
//	rage            was two pools: "continuation", and "raging" to run out
//	dodging         was a pool of 1, drained at turn start so it would end
//	concentrating   was a pool of 1, drained by a failed save so it would end
const lifecycle = `{
  "sneak attack": {"effects": [
    {"on": ["damage"], "when": [{"finesse": ["yes"]}], "once_per": "turn_start",
     "do": [{"kind": "bonus", "dice": "1d6"}]}
  ]},
  "rage": {"ends": [{"on": ["turn_end"], "unless": ["attack", "damaged"]}], "effects": [
    {"on": ["damage"], "when": [{"reach": ["melee"]}], "do": [{"kind": "bonus", "amount": 2}]}
  ]},
  "dodging": {"ends": [{"on": ["turn_start"]}], "effects": [
    {"on": ["attacked"], "do": [{"kind": "mode", "toward": "disadvantage"}]}
  ]},
  "concentrating": {"ends": [{"on": ["save_result"], "when": [{"for": ["concentration"], "save": ["failed"]}]}], "effects": [
    {"on": ["damaged"], "do": [{"kind": "save", "to": "holder", "ability": "con", "dc": 10, "for": "concentration"}]},
    {"on": ["ends"], "do": [{"kind": "end", "link": "$link", "to": "everyone"}]}
  ]}
}`

func Example_lifecycle() {
	var b s.Book
	if err := json.Unmarshal([]byte(lifecycle), &b); err != nil {
		panic(err)
	}
	fmt.Println("compile finds:", len(b.Compile()))
	hold := func(name string) s.Held {
		given, err := b.Give(name, map[string]any{"link": "bless#1"})
		if err != nil {
			panic(err)
		}
		return s.Held{given}
	}
	held := func(h s.Held) string {
		if len(h) == 0 {
			return "ended"
		}
		return "held"
	}

	rogue := hold("sneak attack")
	hit := func() []string {
		dos, after := rogue.Fire(ev(s.Damage, facts{s.FacetFinesse: s.Yes}))
		rogue = after
		_, dice := s.Sum(s.Of[s.Bonus](dos))
		return dice
	}
	fmt.Println("sneak attack: first hit", hit(), "second hit", hit())
	saved, _ := s.ToData(rogue[0])
	data, _ := json.Marshal(saved)
	fmt.Println("   saved:", string(data))
	loaded, err := b.Load(saved)
	if err != nil {
		panic(err)
	}
	rogue = s.Held{loaded}
	fmt.Println("   loaded, a third hit", hit())
	_, rogue = rogue.Fire(ev(s.TurnStart, nil))
	fmt.Println("   next turn", hit())

	barbarian := hold("rage")
	turn := func(what string, during ...string) {
		for _, subject := range during {
			_, barbarian = barbarian.Fire(ev(mechanics.Subject(subject), nil))
		}
		_, barbarian = barbarian.Fire(ev(s.TurnEnd, nil))
		fmt.Println("rage:", what+":", held(barbarian))
	}
	turn("a turn with an attack", "attack")
	turn("a turn where it was only hit", "damaged")
	turn("a turn of nothing")

	dodger := hold("dodging")
	dos, dodger := dodger.Fire(ev(s.Attacked, nil))
	fmt.Println("dodging: attacked", s.Cancel(s.Of[s.Mode](dos))+",", held(dodger))
	_, dodger = dodger.Fire(ev(s.TurnStart, nil))
	fmt.Println("   its turn starts:", held(dodger))

	cleric := hold("concentrating")
	_, cleric = cleric.Fire(ev("save_result", facts{"for": "concentration", "save": "passed"}))
	fmt.Println("concentrating: save passed:", held(cleric))
	dos, cleric = cleric.Fire(ev("save_result", facts{"for": "concentration", "save": "failed"}))
	fmt.Println("   save failed:", held(cleric), "- its last word", s.Of[s.End](dos))
	// Output:
	// compile finds: 0
	// sneak attack: first hit [1d6] second hit []
	//    saved: {"name":"sneak attack","with":{"link":"bless#1"},"marks":["once 0"]}
	//    loaded, a third hit []
	//    next turn [1d6]
	// rage: a turn with an attack: held
	// rage: a turn where it was only hit: held
	// rage: a turn of nothing: ended
	// dodging: attacked disadvantage, held
	//    its turn starts: ended
	// concentrating: save passed: held
	//    save failed: ended - its last word [{ bless#1 everyone}]
}
