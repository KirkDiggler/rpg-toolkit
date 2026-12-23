package resolution_test

import (
	"encoding/json"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/prototypes/effects/mechanics"
	"github.com/KirkDiggler/rpg-toolkit/prototypes/effects/resolution"
	"github.com/KirkDiggler/rpg-toolkit/prototypes/effects/status"
)

// The last things the leaf was asked for, and three kinds.
//
//	an ending has a reason    emptied, rule, ended, replaced: reported, and a fact on "ends"
//	the last one leaves       a giving ends when nobody is left holding what it gave
//	immunity, vulnerability   the target is asked what it would say, then told what it takes
//	a DC from the damage      concentration: 10, or half the damage if that is more
//	reroll                    reported for whoever rolls the damage dice
const leftoverBook = `{
  "heroism": {"effects": [
    {"on": ["cast"], "do": [
      {"kind": "apply", "status": "heroic", "to": "targets", "link": "$link"},
      {"kind": "apply", "status": "concentrating", "to": "holder", "link": "$link", "with": {"link": "$link"}}]}
  ]},
  "heroic": {"resources": {"courage": {"max": 5, "start": 5}}, "ends_when_empty": ["courage"], "effects": [
    {"on": ["damaged"], "drain": {"courage": "damage"}}
  ]},
  "concentrating": {"ends": [
      {"on": ["save_result"], "when": [{"for": ["concentration"], "save": ["failed"]}]},
      {"on": ["link_ended"], "when": [{"link": ["$link"], "left": ["0"]}]}],
    "effects": [
      {"on": ["damaged"], "do": [{"kind": "save", "to": "holder", "ability": "con", "dc": 10, "dc_from": "damage", "dc_half": true, "for": "concentration"}]},
      {"on": ["ends"], "when": [{"reason": ["rule"]}], "do": [{"kind": "end", "link": "$link", "to": "everyone"}]}
  ]},
  "fire elemental": {"effects": [
    {"on": ["damaged"], "when": [{"type": ["fire"]}], "do": [{"kind": "immunity"}]},
    {"on": ["damaged"], "when": [{"type": ["cold"]}], "do": [{"kind": "vulnerability"}]},
    {"on": ["damaged"], "when": [{"type": ["slashing"]}], "do": [{"kind": "resistance"}]}
  ]},
  "great weapon fighting": {"effects": [
    {"on": ["damage"], "when": [{"hands": ["two"]}], "do": [{"kind": "reroll", "below": 2}]}
  ]}
}`

func Example_leftover() {
	var b status.Book
	if err := json.Unmarshal([]byte(leftoverBook), &b); err != nil {
		panic(err)
	}
	fmt.Println("compile finds:", len(b.Compile()))
	give := func(names ...string) status.Held {
		held := status.Held{}
		for _, name := range names {
			given, err := b.Give(name, map[string]any{"link": "heroism#1"})
			if err != nil {
				panic(err)
			}
			held = append(held, given)
		}
		return held
	}
	out := &script{}
	t := resolution.Table{Book: b, Outside: out,
		Holds:  map[string]status.Held{"bard": give("heroism"), "fighter": give("great weapon fighting"), "rogue": give(), "elemental": give("fire elemental"), "ogre": give()},
		Sheets: map[string]resolution.Sheet{}}
	names := func(who string) []string {
		names := []string{}
		for _, held := range t.Holds[who] {
			names = append(names, held.Name)
		}
		return names
	}
	hit := func(what, attacker, target string, damage int, facts mechanics.Facts, rolls ...int) {
		out.rolls = rolls
		_, happened, err := t.Strike(resolution.Strike{Attacker: attacker, Target: target, Facts: facts, Damage: damage})
		fmt.Println(what)
		if err != nil {
			fmt.Println("   error:", err)
		}
		for _, h := range happened {
			switch h := h.(type) {
			case resolution.Hurt:
				fmt.Printf("   %s takes %d", h.Target, h.Damage)
				if h.Before != 0 {
					fmt.Printf(", of %d", h.Before)
				}
				if h.Reroll != 0 {
					fmt.Printf("; damage dice of %d or less are rolled again", h.Reroll)
				}
				fmt.Println()
			case resolution.Tested:
				if h.What != "attack" {
					fmt.Printf("   %s saves for %s: %d against %d, passed %v\n", h.Who, h.What, h.Total, h.Against, h.Passed)
				}
			case resolution.Ended:
				fmt.Printf("   %s's %s ends (%s)\n", h.Who, h.Status, h.Why)
			}
		}
	}
	club := mechanics.Facts{"type": "bludgeoning", "hands": "one"}

	if _, _, err := t.Cast(resolution.Cast{Caster: "bard", Spell: "heroism", Parts: resolution.Parts{"targets": {"fighter", "rogue"}}}); err != nil {
		panic(err)
	}
	fmt.Println("the bard casts heroism on two:", names("bard"), names("fighter"), names("rogue"))
	hit("the ogre hits the fighter for 6, more courage than he has:", "ogre", "fighter", 6, club, 15)
	fmt.Println("   bard holds", names("bard"))
	hit("the ogre hits the rogue for 6, the last one holding it:", "ogre", "rogue", 6, club, 15)
	fmt.Println("   bard holds", names("bard"))

	if _, _, err := t.Cast(resolution.Cast{Caster: "bard", Spell: "heroism", Parts: resolution.Parts{"targets": {"fighter"}}}); err != nil {
		panic(err)
	}
	hit("cast again. the ogre hits the BARD for 8: the save is 10, the least it can be:", "ogre", "bard", 8, club, 15, 12)
	hit("the ogre hits the bard for 30: the save is 15, half the damage:", "ogre", "bard", 30, club, 15, 12)
	fmt.Println("   fighter holds", names("fighter"))

	hit("the fighter's greatsword on the elemental, 10 slashing:", "fighter", "elemental", 10, mechanics.Facts{"type": "slashing", "hands": "two"}, 15)
	hit("10 fire:", "ogre", "elemental", 10, mechanics.Facts{"type": "fire", "hands": "one"}, 15)
	hit("10 cold:", "ogre", "elemental", 10, mechanics.Facts{"type": "cold", "hands": "one"}, 15)
	hit("10 with no type stated:", "ogre", "elemental", 10, mechanics.Facts{"hands": "one"}, 15)
	// Output:
	// compile finds: 0
	// the bard casts heroism on two: [heroism concentrating] [great weapon fighting heroic] [heroic]
	// the ogre hits the fighter for 6, more courage than he has:
	//    fighter takes 6
	//    fighter's heroic ends (emptied)
	//    bard holds [heroism concentrating]
	// the ogre hits the rogue for 6, the last one holding it:
	//    rogue takes 6
	//    rogue's heroic ends (emptied)
	//    bard's concentrating ends (rule)
	//    bard holds [heroism]
	// cast again. the ogre hits the BARD for 8: the save is 10, the least it can be:
	//    bard takes 8
	//    bard saves for concentration: 12 against 10, passed true
	// the ogre hits the bard for 30: the save is 15, half the damage:
	//    bard takes 30
	//    bard saves for concentration: 12 against 15, passed false
	//    fighter's heroic ends (ended)
	//    bard's concentrating ends (rule)
	//    fighter holds [great weapon fighting]
	// the fighter's greatsword on the elemental, 10 slashing:
	//    elemental takes 5, of 10; damage dice of 2 or less are rolled again
	// 10 fire:
	//    elemental takes 0, of 10
	// 10 cold:
	//    elemental takes 20, of 10
	// 10 with no type stated:
	//    error: elemental's fire elemental cannot answer "damaged": type is missing
}
