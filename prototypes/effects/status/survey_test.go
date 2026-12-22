package status_test

import (
	"encoding/json"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/prototypes/effects/mechanics"
	s "github.com/KirkDiggler/rpg-toolkit/prototypes/effects/status"
)

// A survey: more features from levels 1 to 3, and some made-up items, written
// in today's shape with nothing added to either package. Each one here loads
// and runs. The words they use that status does not name (armor_class,
// armored, seen, target_marked, target_hurt, weapon, ally_beside_target) are plain strings: the
// leaf matches them all the same.
const survey = `{
  "defense": {"effects": [
    {"on": ["armor_class"], "when": [{"armored": ["yes"]}], "do": [{"kind": "bonus", "amount": 1}]}
  ]},
  "shield of faith": {"effects": [
    {"on": ["armor_class"], "do": [{"kind": "bonus", "amount": 2}]}
  ]},
  "danger sense": {"effects": [
    {"on": ["save"], "when": [{"ability": ["dex"], "seen": ["yes"]}], "do": [{"kind": "mode", "toward": "advantage"}]}
  ]},
  "hunter's mark": {"effects": [
    {"on": ["damage"], "when": [{"target_marked": ["yes"]}], "do": [{"kind": "bonus", "dice": "1d6"}]}
  ]},
  "colossus slayer": {"resources": {"use": {"max": 1, "start": 1}}, "effects": [
    {"on": ["damage"], "when": [{"weapon": ["yes"], "target_hurt": ["yes"]}],
     "drain": {"use": 1}, "do": [{"kind": "bonus", "dice": "1d8"}]},
    {"on": ["turn_start"], "fill": {"use": 1}}
  ]},
  "divine favor": {"effects": [
    {"on": ["damage"], "when": [{"weapon": ["yes"]}], "do": [{"kind": "bonus", "dice": "1d4"}]}
  ]},
  "dodging": {"resources": {"until": {"max": 1, "start": 1}}, "ends_when_empty": ["until"], "effects": [
    {"on": ["attacked"], "when": [{"seen": ["yes"]}], "do": [{"kind": "mode", "toward": "disadvantage"}]},
    {"on": ["save"], "when": [{"ability": ["dex"]}], "do": [{"kind": "mode", "toward": "advantage"}]},
    {"on": ["turn_start"], "drain": {"until": 1}}
  ]},
  "guiding bolt's mark": {"resources": {"mark": {"max": 1, "start": 1}}, "ends_when_empty": ["mark"], "effects": [
    {"on": ["attacked"], "drain": {"mark": 1}, "do": [{"kind": "mode", "toward": "advantage"}]}
  ]},
  "stormcaller's ring": {"resources": {"charge": {"max": 1, "start": 0}}, "effects": [
    {"on": ["damaged"], "when": [{"type": ["lightning"]}], "do": [{"kind": "resistance"}], "fill": {"charge": 1}},
    {"on": ["damage"], "drain": {"charge": 1}, "do": [{"kind": "bonus", "dice": "1d8"}]}
  ]},
  "pack tactics": {"effects": [
    {"on": ["attack"], "when": [{"ally_beside_target": ["yes"]}], "do": [{"kind": "mode", "toward": "advantage"}]}
  ]},
  "coward's buckler": {"resources": {"guard": {"max": 1, "start": 1}}, "ends_when_empty": ["guard"], "effects": [
    {"on": ["armor_class"], "do": [{"kind": "bonus", "amount": 2}]},
    {"on": ["attack"], "drain": {"guard": 1}}
  ]}
}`

// surveyed loads the named entries of survey.
func surveyed(names ...string) s.Held {
	var byName map[string]json.RawMessage
	if err := json.Unmarshal([]byte(survey), &byName); err != nil {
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

// What fits today, run.
func Example_survey() {
	plus := func(held s.Held, e mechanics.Event) string {
		amount, dice := s.Sum(s.Of[s.Bonus](ask(held, e)))
		return fmt.Sprintf("+%d %v", amount, dice)
	}

	// A number on armor class is a new event name and nothing else.
	fighter := surveyed("defense", "shield of faith")
	fmt.Println("ac in armor:", plus(fighter, ev("armor_class", facts{"armored": "yes"})))
	fmt.Println("ac out of armor:", plus(fighter, ev("armor_class", facts{"armored": "no"})))

	// A fact about the target is one more fact, if somebody supplies it.
	ranger := surveyed("hunter's mark", "colossus slayer")
	fmt.Println("marked and hurt:", plus(ranger, ev(s.Damage, facts{"weapon": "yes", "target_marked": "yes", "target_hurt": "yes"})))
	fmt.Println("neither:", plus(ranger, ev(s.Damage, facts{"weapon": "yes", "target_marked": "no", "target_hurt": "no"})))

	// A monster's trait: the wolf's pack tactics is sneak attack's fact, seen
	// from the other side.
	wolf := surveyed("pack tactics")
	fmt.Println("wolf, packmate beside the target:", s.Cancel(s.Of[s.Mode](ask(wolf, ev(s.Attack, facts{"ally_beside_target": "yes"})))))
	fmt.Println("wolf, alone:", s.Cancel(s.Of[s.Mode](ask(wolf, ev(s.Attack, facts{"ally_beside_target": "no"})))))

	// An item that charges when its holder is hit by lightning.
	ring := surveyed("stormcaller's ring")
	fmt.Println("ring, before:", plus(ring, ev(s.Damage, nil)))
	dos, ring := ring.Fire(ev(s.Damaged, facts{s.FacetType: "lightning"}))
	fmt.Println("ring, struck by lightning: resists", len(s.Of[s.Resistance](dos)) > 0)
	dos, ring = ring.Fire(ev(s.Damage, nil))
	_, dice := s.Sum(s.Of[s.Bonus](dos))
	fmt.Println("ring, next damage:", dice)
	fmt.Println("ring, the one after:", plus(ring, ev(s.Damage, nil)))

	// Used once, then gone: the mark's resource ends it when empty.
	marked := surveyed("guiding bolt's mark")
	dos, marked = marked.Fire(ev(s.Attacked, nil))
	fmt.Println("mark, first attack:", s.Cancel(s.Of[s.Mode](dos)), "- still held:", len(marked) == 1)

	// Ends at turn start: it spends its one turn, and empty ends it.
	dodger := surveyed("dodging")
	fmt.Println("dodging, attacked:", s.Cancel(s.Of[s.Mode](ask(dodger, ev(s.Attacked, facts{"seen": "yes"})))))
	_, dodger = dodger.Fire(ev(s.TurnStart, nil))
	fmt.Println("dodging, after turn start: held", len(dodger) == 1)

	// +2 armor class until you attack: attacking empties the guard, and the
	// status ends. It does not come back next turn by itself: the buckler
	// would have to give it again, and a status cannot give a status.
	buckler := surveyed("coward's buckler")
	fmt.Println("buckler:", plus(buckler, ev("armor_class", nil)), "and asked again:", plus(buckler, ev("armor_class", nil)))
	_, buckler = buckler.Fire(ev(s.Attack, nil))
	fmt.Println("buckler, after attacking:", plus(buckler, ev("armor_class", nil)), "- held:", len(buckler) == 1)
	_, buckler = buckler.Fire(ev(s.TurnStart, nil))
	fmt.Println("buckler, next turn:", plus(buckler, ev("armor_class", nil)), "- held:", len(buckler) == 1)
	// Output:
	// ac in armor: +3 []
	// ac out of armor: +2 []
	// marked and hurt: +0 [1d6 1d8]
	// neither: +0 []
	// wolf, packmate beside the target: advantage
	// wolf, alone: normal
	// ring, before: +0 []
	// ring, struck by lightning: resists true
	// ring, next damage: [1d8]
	// ring, the one after: +0 []
	// mark, first attack: advantage - still held: false
	// dodging, attacked: disadvantage
	// dodging, after turn start: held false
	// buckler: +2 [] and asked again: +2 []
	// buckler, after attacking: +0 [] - held: false
	// buckler, next turn: +0 [] - held: false
}
