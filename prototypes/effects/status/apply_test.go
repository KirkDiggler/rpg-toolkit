package status_test

import (
	"encoding/json"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/prototypes/effects/mechanics"
	s "github.com/KirkDiggler/rpg-toolkit/prototypes/effects/status"
)

// Statuses that give statuses.
const book = `{
  "coward's buckler": {"effects": [
    {"on": ["turn_start"], "do": [{"kind": "apply", "status": "guard up", "to": "holder"}]}
  ]},
  "guard up": {"resources": {"guard": {"max": 1, "start": 1}}, "ends_when_empty": ["guard"], "effects": [
    {"on": ["armor_class"], "do": [{"kind": "bonus", "amount": 2}]},
    {"on": ["attack"], "drain": {"guard": 1}}
  ]},
  "rusty blade": {"effects": [
    {"on": ["damage"], "do": [{"kind": "apply", "status": "bleeding", "to": "target"}]}
  ]},
  "bleeding": {"again": "stack", "effects": [
    {"on": ["turn_start"], "do": [{"kind": "damage", "amount": 1, "type": "slashing", "to": "holder"}]}
  ]},
  "wolf's bite": {"effects": [
    {"on": ["damage"], "do": [{"kind": "apply", "status": "prone", "to": "target"}]}
  ]},
  "prone": {"resources": {"down": {"max": 1, "start": 1}}, "ends_when_empty": ["down"], "effects": [
    {"on": ["attack"], "do": [{"kind": "mode", "toward": "disadvantage"}]},
    {"on": ["attacked"], "when": [{"reach": ["melee"]}], "do": [{"kind": "mode", "toward": "advantage"}]},
    {"on": ["attacked"], "when": [{"reach": ["ranged"]}], "do": [{"kind": "mode", "toward": "disadvantage"}]},
    {"on": ["stood_up"], "drain": {"down": "all"}}
  ]}
}`

// table is the missing box, as small as it can be: who holds what, and the
// carrying out of every apply a fired event hands back.
type table struct {
	book  s.Book
	holds map[string]s.Held
}

// fire fires e at holder, keeps what it holds afterwards, and carries out
// the applies. who names the other creatures in the event by their part.
func (t table) fire(holder string, e mechanics.Event, who map[string]string) {
	dos, after := t.holds[holder].Fire(e)
	t.holds[holder] = after
	for _, apply := range s.Of[s.Apply](dos) {
		to := holder
		if apply.To != "holder" {
			to = who[apply.To]
		}
		given, err := t.book.Give(apply.Status, nil)
		if err != nil {
			panic(err)
		}
		t.holds[to] = t.holds[to].Give(given)
	}
}

// names lists what someone holds.
func (t table) names(who string) []string {
	names := []string{}
	for _, held := range t.holds[who] {
		names = append(names, held.Name)
	}
	return names
}

func Example_apply() {
	var b s.Book
	if err := json.Unmarshal([]byte(book), &b); err != nil {
		panic(err)
	}
	t := table{book: b, holds: map[string]s.Held{}}
	for who, name := range map[string]string{"squire": "coward's buckler", "wolf": "wolf's bite", "bandit": "rusty blade"} {
		given, err := b.Give(name, nil)
		if err != nil {
			panic(err)
		}
		t.holds[who] = s.Held{given}
	}
	ac := func() int {
		amount, _ := s.Sum(s.Of[s.Bonus](ask(t.holds["squire"], ev("armor_class", nil))))
		return amount
	}

	t.fire("squire", ev(s.TurnStart, nil), nil)
	fmt.Println("squire's turn starts: holds", t.names("squire"), "armor class +", ac())
	t.fire("squire", ev(s.TurnStart, nil), nil)
	fmt.Println("given again while held: holds", t.names("squire"), "armor class +", ac())
	t.fire("squire", ev(s.Attack, nil), nil)
	fmt.Println("squire attacks: holds", t.names("squire"), "armor class +", ac())

	t.fire("wolf", ev(s.Damage, nil), map[string]string{"target": "squire"})
	fmt.Println("the wolf bites: squire holds", t.names("squire"))
	melee := ev(s.Attacked, facts{s.FacetReach: s.Melee})
	fmt.Println("the wolf attacks the squire again:", s.Cancel(s.Of[s.Mode](ask(t.holds["squire"], melee))))

	t.fire("squire", ev(s.TurnStart, nil), nil)
	fmt.Println("squire's next turn: holds", t.names("squire"), "armor class +", ac())
	t.fire("squire", ev("stood_up", nil), nil)
	fmt.Println("squire stands: holds", t.names("squire"))

	// A status that says it stacks: two cuts bleed twice.
	t.fire("bandit", ev(s.Damage, nil), map[string]string{"target": "wolf"})
	t.fire("bandit", ev(s.Damage, nil), map[string]string{"target": "wolf"})
	dos, _ := t.holds["wolf"].Fire(ev(s.TurnStart, nil))
	fmt.Println("cut twice: wolf holds", t.names("wolf"), "and its turn starts:", s.Of[s.DealDamage](dos))
	// Output:
	// squire's turn starts: holds [coward's buckler guard up] armor class + 2
	// given again while held: holds [coward's buckler guard up] armor class + 2
	// squire attacks: holds [coward's buckler] armor class + 0
	// the wolf bites: squire holds [coward's buckler prone]
	// the wolf attacks the squire again: advantage
	// squire's next turn: holds [coward's buckler prone guard up] armor class + 2
	// squire stands: holds [coward's buckler guard up]
	// cut twice: wolf holds [wolf's bite bleeding bleeding] and its turn starts: [{1 slashing holder} {1 slashing holder}]
}
