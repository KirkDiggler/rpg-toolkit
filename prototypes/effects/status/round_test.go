package status_test

import (
	"encoding/json"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/prototypes/effects/resolution"
	s "github.com/KirkDiggler/rpg-toolkit/prototypes/effects/status"
)

// Everything four creatures bring to one fight.
const fight = `{
  "bless": {"effects": [
    {"on": ["cast"], "do": [
      {"kind": "apply", "status": "blessed", "to": "targets", "link": "$link"},
      {"kind": "apply", "status": "concentrating", "to": "holder", "link": "$link", "with": {"link": "$link"}}]}
  ]},
  "blessed": {"effects": [
    {"on": ["attack", "save"], "do": [{"kind": "bonus", "dice": "1d4"}]}
  ]},
  "concentrating": {"resources": {"focus": {"max": 1, "start": 1}}, "ends_when_empty": ["focus"], "effects": [
    {"on": ["damaged"], "do": [{"kind": "save", "to": "holder", "ability": "con", "dc": 10, "for": "concentration"}]},
    {"on": ["save_result"], "when": [{"for": ["concentration"], "save": ["failed"]}], "drain": {"focus": "all"}},
    {"on": ["ends"], "do": [{"kind": "end", "link": "$link", "to": "everyone"}]}
  ]},
  "sneak attack": {"resources": {"sneak_attack": {"max": 1, "start": 1}}, "effects": [
    {"on": ["damage"],
     "when": [{"finesse": ["yes"], "mode": ["advantage"]},
              {"finesse": ["yes"], "enemy_beside_target": ["yes"], "mode": ["advantage", "normal"]}],
     "drain": {"sneak_attack": 1},
     "do": [{"kind": "bonus", "dice": "1d6"}]},
    {"on": ["turn_start"], "fill": {"sneak_attack": 1}}
  ]},
  "battle master": {"resources": {"dice": {"max": "$dice", "start": "$dice"}}, "effects": [
    {"on": ["damage"], "when": [{"weapon": ["yes"], "dice": ["some"]}],
     "do": [{"kind": "offer", "to": "holder", "for": "trip attack", "costs": {"dice": 1}}]},
    {"on": ["choice"], "when": [{"for": ["trip attack"], "choice": ["yes"]}], "drain": {"dice": 1},
     "do": [{"kind": "bonus", "dice": "1d8"},
            {"kind": "save", "to": "target", "ability": "str", "dc": "$dc", "for": "trip attack"}]},
    {"on": ["save_result"], "when": [{"for": ["trip attack"], "save": ["failed"]}],
     "do": [{"kind": "apply", "status": "prone", "to": "saver"}]}
  ]},
  "prone": {"effects": [
    {"on": ["attack"], "do": [{"kind": "mode", "toward": "disadvantage"}]},
    {"on": ["attacked"], "when": [{"reach": ["melee"]}], "do": [{"kind": "mode", "toward": "advantage"}]}
  ]}
}`

// A round and a bit: the cleric blesses, the rogue and the fighter attack
// the ogre, the ogre hits the cleric, and the rogue attacks again. Every
// attack is a resolution.Strike.
func Example_round() {
	var b s.Book
	if err := json.Unmarshal([]byte(fight), &b); err != nil {
		panic(err)
	}
	fmt.Println("compile finds:", len(b.Compile()))
	give := func(name string, params map[string]any) s.Status {
		given, err := b.Give(name, params)
		if err != nil {
			panic(err)
		}
		return given
	}
	rolls := []int{14, 15, 6, 17, 16, 4, 3, 12}
	answers := []bool{true}
	var log []string
	t := table{book: b, rolls: &rolls, answers: &answers, log: &log, holds: map[string]s.Held{
		"cleric":  {give("bless", map[string]any{"link": "bless#1"})},
		"rogue":   {give("sneak attack", nil)},
		"fighter": {give("battle master", map[string]any{"dice": 1, "dc": 13})},
		"ogre":    {},
	}}
	t.sheets = map[string]resolution.Sheet{"cleric": {ArmorClass: 15}, "ogre": {ArmorClass: 11}}
	show := func(what string) {
		fmt.Println(what)
		for _, line := range log {
			fmt.Println("  ", line)
		}
		log = log[:0]
	}

	attack := func(attacker, target string, weapon facts, damage int) {
		t.strike(resolution.Strike{Attacker: attacker, Target: target, Facts: weapon, Damage: damage})
	}
	rapier := facts{"weapon": "yes", s.FacetReach: s.Melee, s.FacetFinesse: s.Yes, s.FacetEnemyBesideTarget: s.Yes}
	sword := facts{"weapon": "yes", s.FacetReach: s.Melee}
	club := facts{"weapon": "yes", s.FacetReach: s.Melee}
	holds := func() string {
		return fmt.Sprintf("cleric %v, rogue %v, fighter %v, ogre %v", t.names("cleric")[1:], t.names("rogue")[1:], t.names("fighter")[1:], t.names("ogre"))
	}

	t.fire("cleric", ev("cast", nil), resolution.Parts{"targets": {"rogue", "fighter"}})
	show("the cleric casts bless: " + holds())

	t.fire("rogue", ev(s.TurnStart, nil), nil)
	attack("rogue", "ogre", rapier, 5)
	show("the rogue's turn:")

	t.fire("fighter", ev(s.TurnStart, nil), nil)
	attack("fighter", "ogre", sword, 8)
	show("the fighter's turn:")

	t.fire("ogre", ev(s.TurnStart, nil), nil)
	attack("ogre", "cleric", club, 11)
	show("the ogre's turn:")
	fmt.Println("   now:", holds())

	t.fire("rogue", ev(s.TurnStart, nil), nil)
	attack("rogue", "ogre", rapier, 5)
	show("the rogue's next turn:")
	// Output:
	// compile finds: 0
	// the cleric casts bless: cleric [concentrating], rogue [blessed], fighter [blessed], ogre []
	// the rogue's turn:
	//    rogue rolls for attack, normal: 14 plus [1d4] against 11, passed
	//    rogue deals ogre 5 plus [1d6]
	// the fighter's turn:
	//    fighter rolls for attack, normal: 15 plus [1d4] against 11, passed
	//    fighter is offered trip attack for 1 dice: yes
	//    ogre rolls for trip attack, normal: 6 plus [] against 13, failed
	//    fighter deals ogre 8 plus [1d8]
	// the ogre's turn:
	//    ogre rolls for attack, disadvantage: 16 plus [] against 15, passed
	//    ogre deals cleric 11 plus []
	//    cleric rolls for concentration, normal: 4 plus [] against 10, failed
	//    now: cleric [], rogue [], fighter [], ogre [prone]
	// the rogue's next turn:
	//    rogue rolls for attack, advantage: 12 plus [] against 11, passed
	//    rogue deals ogre 5 plus [1d6]
}
