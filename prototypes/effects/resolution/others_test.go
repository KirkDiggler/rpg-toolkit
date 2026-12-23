package resolution_test

import (
	"encoding/json"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/prototypes/effects/mechanics"
	"github.com/KirkDiggler/rpg-toolkit/prototypes/effects/resolution"
	"github.com/KirkDiggler/rpg-toolkit/prototypes/effects/status"
)

// Hearing about another creature. Two things a status could not hear:
// someone else's turn, and being given something.
//
//	guiding bolt   the glow lasts to the end of the CASTER's next turn
//	poisoned       ends when its holder is given an antidote
//	immune         refuses a second sanctuary as it is given
const othersBook = `{
  "healer": {"effects": [
    {"on": ["cast"], "when": [{"spell": ["guiding bolt"]}], "do": [{"kind": "apply", "status": "lit", "to": "targets"}]},
    {"on": ["cast"], "when": [{"spell": ["antidote"]}], "do": [{"kind": "apply", "status": "antidote", "to": "targets"}]},
    {"on": ["cast"], "when": [{"spell": ["sanctuary"]}], "do": [{"kind": "apply", "status": "sanctuary", "to": "targets"}]}
  ]},
  "lit": {"resources": {"turns": {"max": 2, "start": 2}}, "ends_when_empty": ["turns"], "ends": [{"on": ["attacked"]}], "effects": [
    {"on": ["attacked"], "do": [{"kind": "mode", "toward": "advantage"}]},
    {"on": ["other_turn_end"], "when": [{"whose": ["$giver"]}], "drain": {"turns": 1}}
  ]},
  "poisoned": {"ends": [{"on": ["given"], "when": [{"status": ["antidote"]}]}], "effects": [
    {"on": ["attack", "check"], "do": [{"kind": "mode", "toward": "disadvantage"}]}
  ]},
  "antidote": {"ends": [{"on": ["turn_end"]}]},
  "sanctuary": {},
  "immune": {"effects": [
    {"on": ["given"], "when": [{"status": ["sanctuary"]}], "do": [{"kind": "cancel"}]}
  ]}
}`

func Example_others() {
	var b status.Book
	if err := json.Unmarshal([]byte(othersBook), &b); err != nil {
		panic(err)
	}
	fmt.Println("compile finds:", len(b.Compile()))
	give := func(names ...string) status.Held {
		held := status.Held{}
		for _, name := range names {
			given, err := b.Give(name, nil)
			if err != nil {
				panic(err)
			}
			held = append(held, given)
		}
		return held
	}
	out := &script{}
	t := resolution.Table{Book: b, Outside: out,
		Holds:  map[string]status.Held{"cleric": give("healer"), "ogre": give(), "rogue": give(), "fighter": give("poisoned"), "priest": give("immune")},
		Sheets: map[string]resolution.Sheet{"ogre": {ArmorClass: 11}, "rogue": {Weapon: mechanics.Facts{"reach": "melee"}, Damage: 4}}}
	names := func(who string) []string {
		names := []string{}
		for _, held := range t.Holds[who] {
			names = append(names, held.Name)
		}
		return names
	}
	cast := func(spell mechanics.Value, at string) {
		_, happened, err := t.Cast(resolution.Cast{Caster: "cleric", Spell: spell, Parts: resolution.Parts{"targets": {at}}})
		if err != nil {
			panic(err)
		}
		for _, h := range happened {
			if stopped, ok := h.(resolution.Stopped); ok {
				fmt.Println("   stopped:", stopped.What)
			}
		}
	}
	turn := func(who string, at mechanics.Subject) {
		if _, err := t.Turn(who, at); err != nil {
			panic(err)
		}
		fmt.Printf("   %s's %s: ogre holds %v\n", who, at, names("ogre"))
	}

	fmt.Println("the cleric casts guiding bolt at the ogre, and nobody attacks it:")
	cast("guiding bolt", "ogre")
	turn("cleric", status.TurnEnd)
	turn("ogre", status.TurnEnd)
	turn("rogue", status.TurnEnd)
	turn("cleric", status.TurnEnd)

	fmt.Println("cast again, and the rogue attacks:")
	cast("guiding bolt", "ogre")
	out.rolls = []int{4, 16}
	_, happened, err := t.Strike(resolution.Strike{Attacker: "rogue", Target: "ogre"})
	if err != nil {
		panic(err)
	}
	var rolled resolution.Tested
	for _, h := range happened {
		if tested, ok := h.(resolution.Tested); ok {
			rolled = tested
		}
	}
	fmt.Printf("   the rogue rolls with %s: %d against %d - ogre holds %v\n", rolled.Mode, rolled.Total, rolled.Against, names("ogre"))

	fmt.Println("the fighter is poisoned:", names("fighter"))
	cast("antidote", "fighter")
	fmt.Println("   given an antidote:", names("fighter"))

	fmt.Println("the priest was under sanctuary a moment ago:", names("priest"))
	cast("sanctuary", "priest")
	fmt.Println("   priest holds", names("priest"))
	// Output:
	// compile finds: 0
	// the cleric casts guiding bolt at the ogre, and nobody attacks it:
	//    cleric's turn_end: ogre holds [lit]
	//    ogre's turn_end: ogre holds [lit]
	//    rogue's turn_end: ogre holds [lit]
	//    cleric's turn_end: ogre holds []
	// cast again, and the rogue attacks:
	//    the rogue rolls with advantage: 16 against 11 - ogre holds []
	// the fighter is poisoned: [poisoned]
	//    given an antidote: [antidote]
	// the priest was under sanctuary a moment ago: [immune]
	//    stopped: sanctuary given to priest
	//    priest holds [immune]
}
