package resolution_test

import (
	"encoding/json"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/prototypes/effects/mechanics"
	"github.com/KirkDiggler/rpg-toolkit/prototypes/effects/resolution"
	"github.com/KirkDiggler/rpg-toolkit/prototypes/effects/status"
)

// Five spells picked to break the shape. Each wanted something that was
// not there.
//
//	counterspell   stop someone else's spell as it is cast     kind "cancel", and a cast with a point to react at
//	sanctuary      the attacker saves or loses the attack      "cancel" before the die
//	mirror image   a bare d20 decides if an image is hit       kind "roll", and a when on how many are left
//	warding bond   whoever gave it takes the same damage       "$giver", and an amount from the event
//	wild shape     another creature's armor, attack and hide   kind "become"
const wild = `{
  "turn": {"resources": {"reaction": {"max": 1, "start": 1}}, "effects": [
    {"on": ["turn_start"], "fill": {"reaction": "all"}}
  ]},
  "spell slots": {"resources": {"slots": {"max": "$slots", "start": "$slots"}}},
  "bless": {"effects": [
    {"on": ["cast"], "when": [{"spell": ["bless"]}], "do": [{"kind": "apply", "status": "blessed", "to": "targets"}]}
  ]},
  "blessed": {"effects": [
    {"on": ["attack", "save"], "do": [{"kind": "bonus", "dice": "1d4"}]}
  ]},
  "counterspell": {"effects": [
    {"on": ["cast_seen"], "do": [{"kind": "offer", "to": "holder", "for": "counterspell",
      "costs": {"turn": {"reaction": 1}, "spell slots": {"slots": 1}}}]},
    {"on": ["choice"], "when": [{"for": ["counterspell"], "choice": ["yes"]}], "do": [{"kind": "cancel"}]}
  ]},
  "sanctuary": {"ends": [{"on": ["attack"]}], "effects": [
    {"on": ["attacked"], "do": [{"kind": "save", "to": "attacker", "ability": "wis", "dc": 13, "for": "sanctuary"}]},
    {"on": ["save_result"], "when": [{"for": ["sanctuary"], "save": ["failed"]}], "do": [{"kind": "cancel"}]}
  ]},
  "mirror image": {"resources": {"images": {"max": 3, "start": 3}}, "ends_when_empty": ["images"], "effects": [
    {"on": ["hit"], "when": [{"images": ["3"]}], "do": [{"kind": "roll", "to": "holder", "against": 6, "for": "mirror image"}]},
    {"on": ["hit"], "when": [{"images": ["2"]}], "do": [{"kind": "roll", "to": "holder", "against": 8, "for": "mirror image"}]},
    {"on": ["hit"], "when": [{"images": ["1"]}], "do": [{"kind": "roll", "to": "holder", "against": 11, "for": "mirror image"}]},
    {"on": ["roll_result"], "when": [{"for": ["mirror image"], "roll": ["passed"]}], "drain": {"images": 1},
     "do": [{"kind": "cancel"}]}
  ]},
  "warding bond": {"effects": [
    {"on": ["cast"], "when": [{"spell": ["warding bond"]}], "do": [{"kind": "apply", "status": "bonded", "to": "targets"}]}
  ]},
  "bonded": {"effects": [
    {"on": ["armor_class"], "do": [{"kind": "bonus", "amount": 1}]},
    {"on": ["damaged"], "do": [{"kind": "resistance"},
                               {"kind": "damage", "amount_from": "damage", "type": "shared", "to": "$giver"}]}
  ]},
  "wolf form": {"resources": {"hide": {"max": 11, "start": 11}}, "ends_when_empty": ["hide"], "effects": [
    {"on": ["sheet"], "do": [{"kind": "become", "armor_class": 13, "damage": 7, "weapon": {"weapon": "yes", "reach": "melee"}}]},
    {"on": ["damaged"], "drain": {"hide": "damage"}}
  ]}
}`

// script is a die and a player whose rolls and answers are written down.
type script struct {
	rolls   []int
	answers []bool
}

func (s *script) Roll() int {
	next := s.rolls[0]
	s.rolls = s.rolls[1:]
	return next
}

func (s *script) Choose(string, status.Offer) (yes, now bool) {
	next := s.answers[0]
	s.answers = s.answers[1:]
	return next, true
}

func Example_wild() {
	var b status.Book
	if err := json.Unmarshal([]byte(wild), &b); err != nil {
		panic(err)
	}
	fmt.Println("compile finds:", len(b.Compile()))
	give := func(names ...string) status.Held {
		var held status.Held
		for _, name := range names {
			given, err := b.Give(name, map[string]any{"slots": 3})
			if err != nil {
				panic(err)
			}
			held = append(held, given)
		}
		return held
	}
	out := &script{}
	club := mechanics.Facts{"weapon": "yes", "reach": "melee"}
	t := resolution.Table{Book: b, Outside: out,
		Holds: map[string]status.Held{
			"cleric": give("spell slots", "bless", "warding bond"), "mage": give("turn", "spell slots", "counterspell"),
			"priest": give("sanctuary"), "illusionist": give("mirror image"), "druid": give("wolf form"),
			"fighter": {}, "squire": {}, "goblin": {},
		},
		Sheets: map[string]resolution.Sheet{
			"priest": {ArmorClass: 12, Weapon: club, Damage: 4}, "illusionist": {ArmorClass: 12},
			"druid": {ArmorClass: 11, Weapon: club, Damage: 3}, "squire": {ArmorClass: 14},
			"goblin": {ArmorClass: 13, Weapon: club, Damage: 6},
		}}
	names := func(who string) []string {
		names := []string{}
		for _, held := range t.Holds[who] {
			names = append(names, held.Name)
		}
		return names
	}
	tell := func(what string, happened []resolution.Happened, err error) {
		fmt.Println(what)
		if err != nil {
			fmt.Println("   error:", err)
		}
		for _, h := range happened {
			switch h := h.(type) {
			case resolution.Tested:
				fmt.Printf("   %s rolls for %s: %d against %d, passed %v\n", h.Who, h.What, h.Total, h.Against, h.Passed)
			case resolution.Stopped:
				fmt.Printf("   stopped: %s\n", h.What)
			case resolution.Offered:
				fmt.Printf("   %s is offered %s: %v\n", h.Chooser, h.Offer.For, h.Yes)
			case resolution.Hurt:
				fmt.Printf("   %s deals %s %d\n", h.Attacker, h.Target, h.Damage)
			case resolution.Dealt:
				fmt.Printf("   %s takes %d %s\n", h.To, h.Amount, h.Type)
			}
		}
	}
	strike := func(what, attacker, target string, rolls ...int) {
		out.rolls = rolls
		_, happened, err := t.Strike(resolution.Strike{Attacker: attacker, Target: target})
		tell(what, happened, err)
	}
	cast := func(what string, spell mechanics.Value, target string, answers ...bool) {
		out.answers = answers
		_, happened, err := t.Cast(resolution.Cast{Caster: "cleric", Spell: spell, Parts: resolution.Parts{"targets": {target}},
			Witnesses: []string{"mage"}, Cost: mechanics.Cost{"spell slots": {"slots": 1}}})
		tell(what, happened, err)
	}
	slots := func(who string, at int) int { return t.Holds[who][at].Resources["slots"].Have }

	cast("COUNTERSPELL. The cleric casts bless on the fighter; the mage sees it:", "bless", "fighter", true)
	fmt.Println("   fighter holds", names("fighter"), "- cleric slots", slots("cleric", 0), "- mage slots", slots("mage", 1))
	cast("the cleric casts it again; the mage has no reaction:", "bless", "fighter")
	fmt.Println("   fighter holds", names("fighter"), "- cleric slots", slots("cleric", 0))

	strike("SANCTUARY. The goblin attacks the priest:", "goblin", "priest", 5)
	strike("again:", "goblin", "priest", 15, 14)
	strike("the priest hits back:", "priest", "goblin", 16)
	fmt.Println("   priest holds", names("priest"))

	strike("MIRROR IMAGE. The goblin attacks the illusionist:", "goblin", "illusionist", 15, 9)
	fmt.Println("   images left", t.Holds["illusionist"][0].Resources["images"].Have)
	strike("again, with two images left and the same 7 that three would have beaten:", "goblin", "illusionist", 15, 7)

	cast("WARDING BOND. The cleric bonds the squire:", "warding bond", "squire")
	fmt.Println("   squire holds", names("squire"))
	strike("the goblin attacks the squire, armor 15 not 14:", "goblin", "squire", 14)
	strike("again:", "goblin", "squire", 16)

	strike("WILD SHAPE. The goblin attacks the druid, a wolf, armor 13 not 11:", "goblin", "druid", 12)
	strike("the wolf bites:", "druid", "goblin", 14)
	strike("the goblin hits the wolf for 6:", "goblin", "druid", 17)
	strike("and again, for 6 more than its hide has left:", "goblin", "druid", 17)
	fmt.Println("   druid holds", names("druid"))
	strike("the druid, itself again, armor 11:", "goblin", "druid", 12)
	// Output:
	// compile finds: 0
	// COUNTERSPELL. The cleric casts bless on the fighter; the mage sees it:
	//    mage is offered counterspell: true
	//    stopped: cleric's bless
	//    fighter holds [] - cleric slots 2 - mage slots 2
	// the cleric casts it again; the mage has no reaction:
	//    fighter holds [blessed] - cleric slots 1
	// SANCTUARY. The goblin attacks the priest:
	//    goblin rolls for sanctuary: 5 against 13, passed false
	//    stopped: goblin's attack on priest
	// again:
	//    goblin rolls for sanctuary: 15 against 13, passed true
	//    goblin rolls for attack: 14 against 12, passed true
	//    goblin deals priest 6
	// the priest hits back:
	//    priest rolls for attack: 16 against 13, passed true
	//    priest deals goblin 4
	//    priest holds []
	// MIRROR IMAGE. The goblin attacks the illusionist:
	//    goblin rolls for attack: 15 against 12, passed true
	//    illusionist rolls for mirror image: 9 against 6, passed true
	//    stopped: goblin's hit on illusionist
	//    images left 2
	// again, with two images left and the same 7 that three would have beaten:
	//    goblin rolls for attack: 15 against 12, passed true
	//    illusionist rolls for mirror image: 7 against 8, passed false
	//    goblin deals illusionist 6
	// WARDING BOND. The cleric bonds the squire:
	//    squire holds [bonded]
	// the goblin attacks the squire, armor 15 not 14:
	//    goblin rolls for attack: 14 against 15, passed false
	// again:
	//    goblin rolls for attack: 16 against 15, passed true
	//    goblin deals squire 3
	//    cleric takes 3 shared
	// WILD SHAPE. The goblin attacks the druid, a wolf, armor 13 not 11:
	//    goblin rolls for attack: 12 against 13, passed false
	// the wolf bites:
	//    druid rolls for attack: 14 against 13, passed true
	//    druid deals goblin 7
	// the goblin hits the wolf for 6:
	//    goblin rolls for attack: 17 against 13, passed true
	//    goblin deals druid 6
	// and again, for 6 more than its hide has left:
	//    goblin rolls for attack: 17 against 13, passed true
	//    goblin deals druid 6
	//    druid holds []
	// the druid, itself again, armor 11:
	//    goblin rolls for attack: 12 against 11, passed true
	//    goblin deals druid 6
}
