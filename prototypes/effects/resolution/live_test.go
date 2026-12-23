package resolution_test

import (
	"encoding/json"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/prototypes/effects/mechanics"
	"github.com/KirkDiggler/rpg-toolkit/prototypes/effects/resolution"
	"github.com/KirkDiggler/rpg-toolkit/prototypes/effects/status"
)

const liveBook = `{
  "unarmored defense": {"effects": [
    {"on": ["armor_class"], "when": [{"armored": ["no"]}], "do": [{"kind": "bonus", "amount_from": "con_mod"}]}]},
  "two weapon fighting": {"effects": [
    {"on": ["damage"], "when": [{"other_hand": ["weapon"]}], "do": [{"kind": "bonus", "amount_from": "ability_mod"}]}]},
  "sneak attack": {"effects": [
    {"on": ["damage"], "once_per": "turn_start", "when": [{"finesse": ["yes"]}],
     "do": [{"kind": "bonus", "by": {"number": "rogue_level", "dice": {"1": "1d6", "3": "2d6", "5": "3d6"}}}]}]},
  "rage": {"effects": [
    {"on": ["damage"], "when": [{"reach": ["melee"]}],
     "do": [{"kind": "bonus", "by": {"number": "barbarian_level", "amount": {"1": 2, "9": 3, "16": 4}}}]}]}
}`

// Amounts read from the holder as an effect fires. A hole is filled once,
// when the status is given; a number named by "amount_from" or stepped by
// "by" is the holder's own, looked up each time. So a rogue who gains a
// level while holding sneak attack rolls more dice without being given it
// again, and a barbarian who puts armor on loses unarmored defense without
// the status changing.
func Example_live() {
	var b status.Book
	if err := json.Unmarshal([]byte(liveBook), &b); err != nil {
		panic(err)
	}
	give := func(names ...string) status.Held {
		var held status.Held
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
	blade := mechanics.Facts{"reach": "melee", "finesse": "yes", "other_hand": "weapon"}
	t := resolution.Table{Book: b, Outside: out,
		Holds: map[string]status.Held{"barbarian": give("unarmored defense", "rage"), "rogue": give("two weapon fighting", "sneak attack"), "dummy": {}},
		Sheets: map[string]resolution.Sheet{
			"barbarian": {ArmorClass: 12, Wearing: mechanics.Facts{"armored": "no"}, Weapon: mechanics.Facts{"reach": "melee"}, Damage: 7,
				Numbers: map[string]int{"con_mod": 3, "barbarian_level": 2}},
			"rogue": {ArmorClass: 14, Weapon: blade, Damage: 4, Numbers: map[string]int{"ability_mod": 3, "rogue_level": 1}},
			"dummy": {ArmorClass: 5, Weapon: mechanics.Facts{"reach": "melee"}, Damage: 1},
		}}
	swing := func(what, attacker, target string, roll int) {
		out.rolls = []int{roll}
		_, happened, err := t.Strike(resolution.Strike{Attacker: attacker, Target: target})
		fmt.Print(what, ":")
		if err != nil {
			fmt.Print(" error: ", err)
		}
		for _, h := range happened {
			switch h := h.(type) {
			case resolution.Tested:
				fmt.Printf(" %d against armor %d.", h.Total, h.Against)
			case resolution.Hurt:
				fmt.Printf(" damage %d, and dice %v.", h.Damage, h.Dice)
			}
		}
		fmt.Println()
	}
	swing("the dummy swings at the barbarian, con +3, no armor", "dummy", "barbarian", 14)
	sheet := t.Sheets["barbarian"]
	sheet.Wearing = mechanics.Facts{"armored": "yes"}
	t.Sheets["barbarian"] = sheet
	swing("the barbarian puts a breastplate on", "dummy", "barbarian", 14)

	for _, row := range t.Preview(resolution.Strike{Attacker: "rogue", Target: "dummy"}) {
		fmt.Printf("   the rogue at level 1: %-20s %-8s %s\n", row.Status, row.State, row.Does)
	}
	swing("the rogue hits the dummy", "rogue", "dummy", 10)
	sheet = t.Sheets["rogue"]
	sheet.Numbers["rogue_level"] = 3
	if _, _, err := t.Fire("rogue", mechanics.Event{Subject: status.TurnStart}); err != nil {
		panic(err)
	}
	for _, row := range t.Preview(resolution.Strike{Attacker: "rogue", Target: "dummy"}) {
		fmt.Printf("   the rogue at level 3: %-20s %-8s %s\n", row.Status, row.State, row.Does)
	}
	swing("the rogue, next turn, holding the same sneak attack", "rogue", "dummy", 10)

	for _, row := range t.Preview(resolution.Strike{Attacker: "barbarian", Target: "dummy"}) {
		fmt.Printf("   the barbarian at level 2: %-6s %-8s %s\n", row.Status, row.State, row.Does)
	}
	delete(t.Sheets["barbarian"].Numbers, "barbarian_level")
	swing("a barbarian whose sheet has no level", "barbarian", "dummy", 10)
	// Output:
	// the dummy swings at the barbarian, con +3, no armor: 14 against armor 15.
	// the barbarian puts a breastplate on: 14 against armor 12. damage 1, and dice [].
	//    the rogue at level 1: two weapon fighting  applies  +3
	//    the rogue at level 1: sneak attack         applies  +1d6
	// the rogue hits the dummy: 10 against armor 5. damage 7, and dice [1d6].
	//    the rogue at level 3: two weapon fighting  applies  +3
	//    the rogue at level 3: sneak attack         applies  +2d6
	// the rogue, next turn, holding the same sneak attack: 10 against armor 5. damage 7, and dice [2d6].
	//    the barbarian at level 2: rage   applies  +2
	// a barbarian whose sheet has no level: error: barbarian, on "damage": no number called "barbarian_level"
}
