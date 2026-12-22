package status_test

import (
	"encoding/json"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/prototypes/effects/mechanics"
	s "github.com/KirkDiggler/rpg-toolkit/prototypes/effects/status"
)

// Statuses saved half-way through and loaded again.
const stored = `{
  "armor of agathys": {"resources": {"ward": {"max": "$ward", "start": "$ward"}}, "ends_when_empty": ["ward"], "effects": [
    {"on": ["damaged"], "when": [{"reach": ["melee"]}],
     "do": [{"kind": "damage", "amount": "$cold", "type": "cold", "to": "attacker"}]},
    {"on": ["damaged"], "drain": {"ward": "damage"}}
  ]},
  "blessed": {"effects": [
    {"on": ["attack", "save"], "do": [{"kind": "bonus", "dice": "1d4"}]}
  ]},
  "concentrating": {"resources": {"focus": {"max": 1, "start": 1}}, "ends_when_empty": ["focus"], "effects": [
    {"on": ["damaged"], "when": [{"save": ["failed"]}], "drain": {"focus": "all"}},
    {"on": ["ends"], "do": [{"kind": "end", "link": "$link", "to": "everyone"}]}
  ]}
}`

func Example_saved() {
	var b s.Book
	if err := json.Unmarshal([]byte(stored), &b); err != nil {
		panic(err)
	}
	hit := func(held s.Held, damage int) s.Held {
		_, after := held.Fire(mechanics.Event{Subject: s.Damaged,
			Facts: facts{s.FacetReach: s.Melee}, Numbers: map[string]int{"damage": damage}})
		return after
	}
	// store saves everything held to bytes, and restore loads it again:
	// what a game server would keep between requests.
	store := func(held s.Held) []byte {
		var all []s.Data
		for _, st := range held {
			saved, err := s.ToData(st)
			if err != nil {
				panic(err)
			}
			all = append(all, saved)
		}
		out, err := json.Marshal(all)
		if err != nil {
			panic(err)
		}
		return out
	}
	restore := func(data []byte) s.Held {
		var all []s.Data
		if err := json.Unmarshal(data, &all); err != nil {
			panic(err)
		}
		held := s.Held{}
		for _, saved := range all {
			st, err := b.Load(saved)
			if err != nil {
				panic(err)
			}
			held = append(held, st)
		}
		return held
	}

	agathys, _ := b.Give("armor of agathys", map[string]any{"ward": 10, "cold": 10})
	concentrating, _ := b.Give("concentrating", map[string]any{"link": "bless#1"})
	concentrating.Link = "bless#1"
	warlock := hit(s.Held{agathys, concentrating}, 4)

	data := store(warlock)
	fmt.Println("stored:", string(data))
	warlock = restore(data)
	fmt.Println("loaded: ward", warlock[0].Resources["ward"].Have, "of", warlock[0].Resources["ward"].Max)

	clawed := mechanics.Event{Subject: s.Damaged, Facts: facts{s.FacetReach: s.Melee, "save": "failed"}, Numbers: map[string]int{"damage": 9}}
	dos, warlock := warlock.Fire(clawed)
	fmt.Println("hit for 9, save failed: back at the attacker", s.Of[s.DealDamage](dos), "- ends", s.Of[s.End](dos), "- holds", len(warlock))

	_, err := s.ToData(s.Status{})
	fmt.Println("no name:", err)
	_, err = b.Load(s.Data{Name: "armor of agathys", With: map[string]any{"ward": 10, "cold": 10}, Have: map[string]int{"ward": 12}})
	fmt.Println("more than its max:", err)
	_, err = b.Load(s.Data{Name: "mage armor"})
	fmt.Println("gone from the book:", err)
	// Output:
	// stored: [{"name":"armor of agathys","with":{"cold":10,"ward":10},"have":{"ward":6}},{"name":"concentrating","link":"bless#1","with":{"link":"bless#1"},"have":{"focus":1}}]
	// loaded: ward 6 of 10
	// hit for 9, save failed: back at the attacker [{10 cold attacker}] - ends [{ bless#1 everyone}] - holds 0
	// no name: a status with no name cannot be saved
	// more than its max: armor of agathys: resource "ward" starts at 12, outside 0 to 10
	// gone from the book: no status called "mage armor"
}
