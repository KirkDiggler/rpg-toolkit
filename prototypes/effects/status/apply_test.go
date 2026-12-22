package status_test

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"

	"github.com/KirkDiggler/rpg-toolkit/prototypes/effects/mechanics"
	"github.com/KirkDiggler/rpg-toolkit/prototypes/effects/resources"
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
// carrying out of every apply and end a fired event hands back.
type table struct {
	book    s.Book
	holds   map[string]s.Held
	rolls   *[]int    // the d20s to come, in order
	answers *[]bool   // the answers to offers to come, in order
	log     *[]string // what was rolled, offered and dealt
}

// roll takes the next d20.
func (t table) roll() int {
	next := (*t.rolls)[0]
	*t.rolls = (*t.rolls)[1:]
	return next
}

// fire fires e at holder, keeps what it holds afterwards, and carries out
// what came back. who names the other creatures in the event by their part.
// It returns everything done, by e and by the steps e set off.
func (t table) fire(holder string, e mechanics.Event, who map[string][]string) []s.Do {
	dos, after := t.holds[holder].Fire(e)
	t.holds[holder] = after
	return append(dos, t.carry(holder, dos, who)...)
}

// carry carries out the applies and ends among dos, and then whatever the
// ended statuses did on their way out. Nothing stops it going round forever.
func (t table) carry(holder string, dos []s.Do, who map[string][]string) []s.Do {
	var more []s.Do
	part := func(to string) []string {
		switch to {
		case "holder":
			return []string{holder}
		case "everyone":
			return slices.Sorted(maps.Keys(t.holds))
		}
		return who[to]
	}
	for _, apply := range s.Of[s.Apply](dos) {
		for _, to := range part(apply.To) {
			given, err := t.book.Give(apply.Status, apply.With)
			if err != nil {
				panic(err)
			}
			given.Link = apply.Link
			last, after := t.holds[to].Give(given)
			t.holds[to] = after
			t.carry(to, last, who)
		}
	}
	for _, end := range s.Of[s.End](dos) {
		if end.Status == "" && end.Link == "" {
			panic("an end that names neither a status nor a link")
		}
		for _, to := range part(end.To) {
			last, after := t.holds[to].End(func(held s.Status) bool {
				return (end.Status == "" || held.Name == end.Status) && (end.Link == "" || held.Link == end.Link)
			})
			t.holds[to] = after
			t.carry(to, last, who)
		}
	}
	for _, deal := range s.Of[s.DealDamage](dos) {
		for _, to := range part(deal.To) {
			*t.log = append(*t.log, fmt.Sprintf("%s takes %d %s", to, deal.Amount, deal.Type))
		}
	}
	// A save is a step: the saver's own statuses are asked, the die is
	// rolled, and the result goes back to the asker as an event.
	for _, save := range s.Of[s.AskSave](dos) {
		for _, saver := range part(save.To) {
			asked := ask(t.holds[saver], ev(s.Save, facts{s.FacetAbility: save.Ability}))
			mode := s.Cancel(s.Of[s.Mode](asked))
			bonus, _ := s.Sum(s.Of[s.Bonus](asked))
			rolled := t.roll()
			switch mode {
			case s.ModeAdvantage:
				rolled = max(rolled, t.roll())
			case s.ModeDisadvantage:
				rolled = min(rolled, t.roll())
			}
			result := mechanics.Value("failed")
			if len(s.Of[s.AutoFail](asked)) == 0 && rolled+bonus >= save.DC {
				result = "passed"
			}
			*t.log = append(*t.log, fmt.Sprintf("%s saves with %s, %s: %d against %d, %s", saver, save.Ability, mode, rolled+bonus, save.DC, result))
			back := maps.Clone(who)
			if back == nil {
				back = map[string][]string{}
			}
			back["saver"] = []string{saver}
			more = append(more, t.fire(holder, ev("save_result", facts{"for": save.For, "save": result}), back)...)
		}
	}
	// An offer is a step too: someone is asked, and the answer goes back
	// to the status that offered as an event.
	for _, offer := range s.Of[s.Offer](dos) {
		for _, chooser := range part(offer.To) {
			// What an offer costs may sit in another status the chooser
			// holds. If it is not there, the offer is not made.
			if short := t.cannotPay(chooser, offer.Costs); short != "" {
				*t.log = append(*t.log, fmt.Sprintf("%s is not offered %s: no %s", chooser, offer.For, short))
				continue
			}
			answer := mechanics.Value("no")
			if (*t.answers)[0] {
				answer = "yes"
			}
			*t.answers = (*t.answers)[1:]
			price := ""
			for _, name := range slices.Sorted(maps.Keys(offer.Costs)) {
				price += fmt.Sprintf(" for %d %s", offer.Costs[name], name)
			}
			*t.log = append(*t.log, fmt.Sprintf("%s is offered %s%s: %s", chooser, offer.For, price, answer))
			more = append(more, t.fire(holder, ev("choice", facts{"for": offer.For, "choice": answer}), who)...)
		}
	}
	// Spending from another status's pool is a step: the pool is drained
	// by the table, and whether it could be goes back as an event.
	for _, spend := range s.Of[s.Spend](dos) {
		spent := mechanics.Value("no")
		for i, held := range t.holds[holder] {
			if held.Name != spend.From {
				continue
			}
			change := resources.Change{Drain: map[string]resources.Amount{spend.Resource: {N: spend.Amount}}}
			if after, err := held.Resources.Apply(change, nil); err == nil {
				t.holds[holder][i].Resources = after
				spent = "yes"
			}
		}
		*t.log = append(*t.log, fmt.Sprintf("%s spends %d %s for %s: %s", holder, spend.Amount, spend.Resource, spend.For, spent))
		more = append(more, t.fire(holder, ev("spent", facts{"for": spend.For, "spent": spent}), who)...)
	}
	return more
}

// cannotPay names the first resource in costs that who does not have enough
// of, across everything who holds. It is empty when who can pay.
func (t table) cannotPay(who string, costs map[string]int) string {
	for _, name := range slices.Sorted(maps.Keys(costs)) {
		have := 0
		for _, held := range t.holds[who] {
			have += held.Resources[name].Have
		}
		if have < costs[name] {
			return name
		}
	}
	return ""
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
