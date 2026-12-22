package status_test

import (
	"encoding/json"
	"fmt"
	"maps"

	"github.com/KirkDiggler/rpg-toolkit/prototypes/effects/mechanics"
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
// event goes through the Table. The attack itself, four events in order, is
// written here, in the example: nothing in the packages knows what an
// attack is.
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
	armor := map[string]int{"cleric": 15, "ogre": 11}
	show := func(what string) {
		fmt.Println(what)
		for _, line := range log {
			fmt.Println("  ", line)
		}
		log = log[:0]
	}

	// attack is the 5e attack: both sides hear it, the die is rolled, and
	// on a hit both sides hear the damage, which carries the attack's mode.
	attack := func(attacker, target string, weapon facts, damage int) {
		a := t.fire(attacker, ev(s.Attack, weapon), s.Parts{"target": {target}})
		d := t.fire(target, ev(s.Attacked, weapon), s.Parts{"attacker": {attacker}})
		mode := s.Cancel(s.Of[s.Mode](append(a, d...)))
		_, toHit := s.Sum(s.Of[s.Bonus](a))
		rolled := t.Roll()
		switch mode {
		case s.ModeAdvantage:
			rolled = max(rolled, t.Roll())
		case s.ModeDisadvantage:
			rolled = min(rolled, t.Roll())
		}
		hit := rolled >= armor[target]
		log = append(log, fmt.Sprintf("%s attacks %s, %s: %d plus %v against %d, hit %v", attacker, target, mode, rolled, toHit, armor[target], hit))
		if !hit {
			return
		}
		landed := maps.Clone(weapon)
		landed[s.FacetMode] = mode
		dealt := t.fire(attacker, ev(s.Damage, landed), s.Parts{"target": {target}})
		_, extra := s.Sum(s.Of[s.Bonus](dealt))
		log = append(log, fmt.Sprintf("%s deals %d plus %v", attacker, damage, extra))
		t.fire(target, mechanics.Event{Subject: s.Damaged, Facts: landed, Numbers: map[string]int{"damage": damage}},
			s.Parts{"attacker": {attacker}})
	}
	rapier := facts{"weapon": "yes", s.FacetReach: s.Melee, s.FacetFinesse: s.Yes, s.FacetEnemyBesideTarget: s.Yes}
	sword := facts{"weapon": "yes", s.FacetReach: s.Melee}
	club := facts{"weapon": "yes", s.FacetReach: s.Melee}
	holds := func() string {
		return fmt.Sprintf("cleric %v, rogue %v, fighter %v, ogre %v", t.names("cleric")[1:], t.names("rogue")[1:], t.names("fighter")[1:], t.names("ogre"))
	}

	t.fire("cleric", ev("cast", nil), s.Parts{"targets": {"rogue", "fighter"}})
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
	//    rogue attacks ogre, normal: 14 plus [1d4] against 11, hit true
	//    rogue deals 5 plus [1d6]
	// the fighter's turn:
	//    fighter attacks ogre, normal: 15 plus [1d4] against 11, hit true
	//    fighter is offered trip attack for 1 dice: yes
	//    ogre saves with str, normal: 6 against 13, failed
	//    fighter deals 8 plus [1d8]
	// the ogre's turn:
	//    ogre attacks cleric, disadvantage: 16 plus [] against 15, hit true
	//    ogre deals 11 plus []
	//    cleric saves with con, normal: 4 against 10, failed
	//    now: cleric [], rogue [], fighter [], ogre [prone]
	// the rogue's next turn:
	//    rogue attacks ogre, advantage: 12 plus [] against 11, hit true
	//    rogue deals 5 plus [1d6]
}
