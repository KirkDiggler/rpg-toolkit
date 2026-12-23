package resolution_test

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/prototypes/effects/mechanics"
	"github.com/KirkDiggler/rpg-toolkit/prototypes/effects/resolution"
	"github.com/KirkDiggler/rpg-toolkit/prototypes/effects/status"
)

const previewBook = `{
  "blessed": {"effects": [{"on": ["attack", "save"], "do": [{"kind": "bonus", "dice": "1d4"}]}]},
  "archery": {"effects": [{"on": ["attack"], "when": [{"reach": ["ranged"]}], "do": [{"kind": "bonus", "amount": 2}]}]},
  "sneak attack": {"effects": [{"on": ["damage"], "once_per": "turn_start",
    "when": [{"finesse": ["yes"], "mode": ["advantage"]}, {"finesse": ["yes"], "enemy_beside_target": ["yes"]}],
    "do": [{"kind": "bonus", "dice": "2d6"}]}]},
  "dodging": {"ends": [{"on": ["turn_start"]}], "effects": [
    {"on": ["attacked"], "when": [{"seen": ["yes"]}], "do": [{"kind": "mode", "toward": "disadvantage"}]}]},
  "prone": {"effects": [
    {"on": ["attacked"], "when": [{"reach": ["melee"]}], "do": [{"kind": "mode", "toward": "advantage"}]},
    {"on": ["attacked"], "when": [{"reach": ["ranged"]}], "do": [{"kind": "mode", "toward": "disadvantage"}]}]}
}`

// Asking without doing. The rogue's player looks at an attack before
// making it. Every status on both sides says whether it would apply, what
// it would do, and why not; a fact the asker does not know comes back as
// "depends". Asking and doing are one walk over the effects, so they
// cannot disagree.
func Example_preview() {
	var b status.Book
	if err := json.Unmarshal([]byte(previewBook), &b); err != nil {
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
	t := resolution.Table{Book: b, Outside: &script{rolls: []int{15, 15}},
		Holds:  map[string]status.Held{"rogue": give("blessed", "archery", "sneak attack"), "ogre": give("dodging", "prone")},
		Sheets: map[string]resolution.Sheet{"ogre": {ArmorClass: 11}}}
	show := func(what string, facts mechanics.Facts) {
		fmt.Println(what)
		for _, row := range t.Preview(resolution.Strike{Attacker: "rogue", Target: "ogre", Facts: facts, Damage: 5}) {
			fmt.Println(strings.TrimRight(fmt.Sprintf("   %-6s %-13s %-15s %-13s %s", row.Who, row.Status, row.State, row.Does, row.Why), " "))
		}
	}
	rapier := mechanics.Facts{"reach": "melee", "finesse": "yes", "seen": "yes", "enemy_beside_target": "no"}
	show("a rapier, in plain sight, nobody else near:", rapier)

	dark := mechanics.Facts{"reach": "melee", "finesse": "yes", "seen": mechanics.Unknown, "enemy_beside_target": "no"}
	show("the same, and the rogue cannot tell whether the ogre sees it:", dark)

	_, _, err := t.Strike(resolution.Strike{Attacker: "rogue", Target: "ogre", Facts: dark, Damage: 5})
	fmt.Println("doing it with that fact unknown:", err)

	flanked := mechanics.Facts{"reach": "melee", "finesse": "yes", "seen": "yes", "enemy_beside_target": "yes"}
	hit, happened, err := t.Strike(resolution.Strike{Attacker: "rogue", Target: "ogre", Facts: flanked, Damage: 5})
	fmt.Println("doing it with everything known, and a friend beside the ogre: hit", hit, err, "-", happened[len(happened)-1])
	show("asking about a second attack, the same turn:", flanked)
	// Output:
	// a rapier, in plain sight, nobody else near:
	//    rogue  blessed       applies         +1d4
	//    rogue  archery       does not apply  +2            reach is "melee", not ranged
	//    ogre   dodging       applies         disadvantage
	//    ogre   prone         applies         advantage
	//    ogre   prone         does not apply  disadvantage  reach is "melee", not ranged
	//    rogue  sneak attack  does not apply  +2d6          mode is "normal", not advantage
	// the same, and the rogue cannot tell whether the ogre sees it:
	//    rogue  blessed       applies         +1d4
	//    rogue  archery       does not apply  +2            reach is "melee", not ranged
	//    ogre   dodging       depends         disadvantage  depends on seen
	//    ogre   prone         applies         advantage
	//    ogre   prone         does not apply  disadvantage  reach is "melee", not ranged
	//    rogue  sneak attack  depends         +2d6          depends on mode
	// doing it with that fact unknown: ogre's dodging cannot answer "attacked": it depends on seen
	// doing it with everything known, and a friend beside the ogre: hit true <nil> - {rogue ogre 5 [2d6]}
	// asking about a second attack, the same turn:
	//    rogue  blessed       applies         +1d4
	//    rogue  archery       does not apply  +2            reach is "melee", not ranged
	//    ogre   dodging       applies         disadvantage
	//    ogre   prone         applies         advantage
	//    ogre   prone         does not apply  disadvantage  reach is "melee", not ranged
	//    rogue  sneak attack  does not apply  +2d6          already done since the last turn_start
}

// A when can ask for at least so many: exhaustion bites from level three.
func Example_atLeast() {
	var b status.Book
	err := json.Unmarshal([]byte(`{"exhaustion": {"resources": {"levels": {"max": 6, "start": "$levels"}}, "effects": [
	  {"on": ["check"], "when": [{"levels": ["1+"]}], "do": [{"kind": "mode", "toward": "disadvantage"}]},
	  {"on": ["attack", "save"], "when": [{"levels": ["3+"]}], "do": [{"kind": "mode", "toward": "disadvantage"}]}]}}`), &b)
	if err != nil {
		panic(err)
	}
	for _, levels := range []int{1, 2, 3, 5} {
		given, err := b.Give("exhaustion", map[string]any{"levels": levels})
		if err != nil {
			panic(err)
		}
		row := status.Rows("fighter", status.Held{given}.Ask(mechanics.Event{Subject: status.Attack}))[0]
		fmt.Println(strings.TrimRight(fmt.Sprintf("level %d, attacking: %s %s", levels, row.State, row.Why), " "))
	}
	// Output:
	// level 1, attacking: does not apply levels is 1, not 3+
	// level 2, attacking: does not apply levels is 2, not 3+
	// level 3, attacking: applies
	// level 5, attacking: applies
}
