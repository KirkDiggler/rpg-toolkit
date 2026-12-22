package status_test

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"

	"github.com/KirkDiggler/rpg-toolkit/prototypes/effects/mechanics"
	"github.com/KirkDiggler/rpg-toolkit/prototypes/effects/resolution"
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

// table is a resolution.Table for the examples: its die and its answers
// are lists the example writes down, and what happened is kept as lines.
type table struct {
	book    s.Book
	holds   map[string]s.Held
	sheets  map[string]resolution.Sheet
	rolls   *[]int    // the d20s to come, in order
	answers *[]bool   // the answers to offers to come, in order
	log     *[]string // what was rolled, offered and dealt
}

// Roll takes the next d20.
func (t table) Roll() int {
	next := (*t.rolls)[0]
	*t.rolls = (*t.rolls)[1:]
	return next
}

// Choose takes the next answer.
func (t table) Choose(string, s.Offer) bool {
	next := (*t.answers)[0]
	*t.answers = (*t.answers)[1:]
	return next
}

// real is the resolution.Table this one stands for.
func (t table) real() resolution.Table {
	return resolution.Table{Book: t.book, Holds: t.holds, Sheets: t.sheets, Outside: t}
}

// fire makes e happen to holder, with who as the other parts, and writes
// down what happened. It returns everything done.
func (t table) fire(holder string, e mechanics.Event, who map[string][]string) []s.Do {
	parts := resolution.Parts{"holder": {holder}}
	maps.Copy(parts, who)
	dos, happened, err := t.real().Happen(resolution.Happening{
		Hears: map[string]mechanics.Subject{"holder": e.Subject}, Parts: parts, Facts: e.Facts, Numbers: e.Numbers})
	if err != nil {
		panic(err)
	}
	t.write(happened)
	return dos
}

// strike resolves one attack and writes down what happened.
func (t table) strike(strike resolution.Strike) {
	_, happened, err := t.real().Strike(strike)
	if err != nil {
		panic(err)
	}
	t.write(happened)
}

// write keeps what happened as lines.
func (t table) write(happened []resolution.Happened) {
	for _, h := range happened {
		line := ""
		switch h := h.(type) {
		case resolution.Dealt:
			line = fmt.Sprintf("%s takes %d %s", h.To, h.Amount, h.Type)
		case resolution.Tested:
			result := "failed"
			if h.Passed {
				result = "passed"
			}
			line = fmt.Sprintf("%s rolls for %s, %s: %d plus %v against %d, %s", h.Who, h.What, h.Mode, h.Total, h.Dice, h.Against, result)
		case resolution.Hurt:
			line = fmt.Sprintf("%s deals %s %d plus %v", h.Attacker, h.Target, h.Damage, h.Dice)
		case resolution.Offered:
			price, answer := "", "no"
			for _, from := range slices.Sorted(maps.Keys(h.Offer.Costs)) {
				for _, name := range slices.Sorted(maps.Keys(h.Offer.Costs[from])) {
					price += fmt.Sprintf(" for %d %s", h.Offer.Costs[from][name], name)
				}
			}
			if h.Yes {
				answer = "yes"
			}
			line = fmt.Sprintf("%s is offered %s%s: %s", h.Chooser, h.Offer.For, price, answer)
		}
		if t.log != nil {
			*t.log = append(*t.log, line)
		}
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

	t.fire("wolf", ev(s.Damage, nil), map[string][]string{"target": {"squire"}})
	fmt.Println("the wolf bites: squire holds", t.names("squire"))
	melee := ev(s.Attacked, facts{s.FacetReach: s.Melee})
	fmt.Println("the wolf attacks the squire again:", s.Cancel(s.Of[s.Mode](ask(t.holds["squire"], melee))))

	t.fire("squire", ev(s.TurnStart, nil), nil)
	fmt.Println("squire's next turn: holds", t.names("squire"), "armor class +", ac())
	t.fire("squire", ev("stood_up", nil), nil)
	fmt.Println("squire stands: holds", t.names("squire"))

	// A status that says it stacks: two cuts bleed twice.
	t.fire("bandit", ev(s.Damage, nil), map[string][]string{"target": {"wolf"}})
	t.fire("bandit", ev(s.Damage, nil), map[string][]string{"target": {"wolf"}})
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

// Burning with holes, and three things that set a creature alight, each in
// its own way. The flame tongue's own hole is filled when the sword is
// given, and passes straight through to the burning it applies.
const fires = `{
  "burning": {"resources": {"turns": {"max": "$turns", "start": "$turns"}}, "ends_when_empty": ["turns"], "effects": [
    {"on": ["turn_start"], "drain": {"turns": 1},
     "do": [{"kind": "damage", "amount": "$damage", "type": "fire", "to": "holder"}]}
  ]},
  "alchemist's fire": {"effects": [
    {"on": ["damage"], "do": [{"kind": "apply", "status": "burning", "to": "target", "with": {"turns": 2, "damage": 1}}]}
  ]},
  "dragon's breath": {"effects": [
    {"on": ["damage"], "do": [{"kind": "apply", "status": "burning", "to": "target", "with": {"turns": 3, "damage": 5}}]}
  ]},
  "flame tongue": {"effects": [
    {"on": ["damage"], "do": [{"kind": "apply", "status": "burning", "to": "target", "with": {"turns": 1, "damage": "$heat"}}]}
  ]},
  "wet match": {"effects": [
    {"on": ["damage"], "do": [{"kind": "apply", "status": "burning", "to": "target", "with": {"turns": 1}}]}
  ]}
}`

func Example_applyWith() {
	var b s.Book
	if err := json.Unmarshal([]byte(fires), &b); err != nil {
		panic(err)
	}
	burn := func(source string, params map[string]any) {
		given, err := b.Give(source, params)
		if err != nil {
			panic(err)
		}
		t := table{book: b, holds: map[string]s.Held{"attacker": {given}}}
		t.fire("attacker", ev(s.Damage, nil), map[string][]string{"target": {"goblin"}})
		turns := 0
		var dealt []s.DealDamage
		for len(t.holds["goblin"]) > 0 {
			dos, after := t.holds["goblin"].Fire(ev(s.TurnStart, nil))
			t.holds["goblin"] = after
			dealt = append(dealt, s.Of[s.DealDamage](dos)...)
			turns++
		}
		fmt.Printf("%s: burns %d turns, %d fire each\n", source, turns, dealt[0].Amount)
	}
	burn("alchemist's fire", nil)
	burn("dragon's breath", nil)
	burn("flame tongue", map[string]any{"heat": 4})

	defer func() { fmt.Println("wet match:", recover()) }()
	burn("wet match", nil)
	// Output:
	// alchemist's fire: burns 2 turns, 1 fire each
	// dragon's breath: burns 3 turns, 5 fire each
	// flame tongue: burns 1 turns, 4 fire each
	// wet match: burning: nothing given for "$damage"
}

// A berserker's frenzy leaves exhaustion behind however it ends: by running
// out, or by someone calming it early.
const endings = `{
  "frenzy": {"resources": {"rounds": {"max": 2, "start": 2}}, "ends_when_empty": ["rounds"], "effects": [
    {"on": ["damage"], "do": [{"kind": "bonus", "amount": 2}]},
    {"on": ["turn_end"], "drain": {"rounds": 1}},
    {"on": ["ends"], "do": [{"kind": "apply", "status": "exhaustion", "to": "holder"}]}
  ]},
  "exhaustion": {"again": "stack", "effects": [
    {"on": ["check"], "do": [{"kind": "mode", "toward": "disadvantage"}]}
  ]},
  "calm emotions": {"effects": [
    {"on": ["cast"], "do": [{"kind": "end", "status": "frenzy", "to": "target"}]}
  ]}
}`

func Example_end() {
	var b s.Book
	if err := json.Unmarshal([]byte(endings), &b); err != nil {
		panic(err)
	}
	give := func(name string) s.Status {
		given, err := b.Give(name, nil)
		if err != nil {
			panic(err)
		}
		return given
	}
	t := table{book: b, holds: map[string]s.Held{"cleric": {give("calm emotions")}}}

	_, t.holds["berserker"] = t.holds["berserker"].Give(give("frenzy"))
	fmt.Println("frenzies: holds", t.names("berserker"))
	t.fire("berserker", ev(s.TurnEnd, nil), nil)
	fmt.Println("turn ends: holds", t.names("berserker"))
	t.fire("berserker", ev(s.TurnEnd, nil), nil)
	fmt.Println("turn ends, frenzy runs out: holds", t.names("berserker"))

	_, t.holds["berserker"] = t.holds["berserker"].Give(give("frenzy"))
	fmt.Println("frenzies again: holds", t.names("berserker"))
	t.fire("cleric", ev("cast", nil), map[string][]string{"target": {"berserker"}})
	fmt.Println("the cleric calms it: holds", t.names("berserker"))
	// Output:
	// frenzies: holds [frenzy]
	// turn ends: holds [frenzy]
	// turn ends, frenzy runs out: holds [exhaustion]
	// frenzies again: holds [exhaustion frenzy]
	// the cleric calms it: holds [exhaustion exhaustion]
}
