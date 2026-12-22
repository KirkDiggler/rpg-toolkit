package status_test

import (
	"encoding/json"
	"fmt"

	s "github.com/KirkDiggler/rpg-toolkit/prototypes/effects/status"
)

// A when that reads the status's own pool: "dice" is some or empty.
//
// "desperate" is here for its surprise. It has two luck. Its second attack
// already has advantage, not its third: the first effect spends the last
// luck, and the second effect, later in the list, reads the pool as the
// first one left it.
const pooled = `{
  "battle master": {"resources": {"dice": {"max": 1, "start": 1}}, "effects": [
    {"on": ["damage"], "when": [{"weapon": ["yes"], "dice": ["some"]}],
     "do": [{"kind": "offer", "to": "holder", "for": "trip attack"}]},
    {"on": ["choice"], "when": [{"for": ["trip attack"], "choice": ["yes"]}], "drain": {"dice": 1},
     "do": [{"kind": "bonus", "dice": "1d8"}]},
    {"on": ["short_rest"], "fill": {"dice": "all"}}
  ]},
  "coward's buckler": {"resources": {"guard": {"max": 1, "start": 1}}, "effects": [
    {"on": ["armor_class"], "when": [{"guard": ["some"]}], "do": [{"kind": "bonus", "amount": 2}]},
    {"on": ["attack"], "drain": {"guard": "all"}},
    {"on": ["turn_start"], "fill": {"guard": "all"}}
  ]},
  "desperate": {"resources": {"luck": {"max": 2, "start": 2}}, "effects": [
    {"on": ["attack"], "when": [{"luck": ["some"]}], "drain": {"luck": 1}},
    {"on": ["attack"], "when": [{"luck": ["empty"]}], "do": [{"kind": "mode", "toward": "advantage"}]}
  ]}
}`

func Example_pool() {
	var b s.Book
	if err := json.Unmarshal([]byte(pooled), &b); err != nil {
		panic(err)
	}
	give := func(name string) s.Status {
		given, err := b.Give(name, nil)
		if err != nil {
			panic(err)
		}
		return given
	}
	answers := []bool{true}
	var log []string
	t := table{book: b, answers: &answers, log: &log, holds: map[string]s.Held{
		"fighter": {give("battle master")}, "squire": {give("coward's buckler")}, "gambler": {give("desperate")},
	}}

	hit := func(what string) {
		dos := t.fire("fighter", ev(s.Damage, facts{"weapon": "yes"}), nil)
		_, added := s.Sum(s.Of[s.Bonus](dos))
		fmt.Println(what, "offers", log, "adds", added)
		log = log[:0]
	}
	hit("the fighter hits with a die:")
	hit("hits with none:")

	ac := func() int {
		amount, _ := s.Sum(s.Of[s.Bonus](ask(t.holds["squire"], ev("armor_class", nil))))
		return amount
	}
	fmt.Println("the squire's armor class: +", ac())
	t.fire("squire", ev(s.Attack, nil), nil)
	fmt.Println("after attacking: +", ac(), "- still holds", t.names("squire"))
	t.fire("squire", ev(s.TurnStart, nil), nil)
	fmt.Println("next turn: +", ac())

	for i := 1; i <= 3; i++ {
		dos := t.fire("gambler", ev(s.Attack, nil), nil)
		fmt.Printf("the gambler's attack %d: %s\n", i, s.Cancel(s.Of[s.Mode](dos)))
	}

	_, err := s.Decode([]byte(`{"resources": {"dice": {"max": 1}}, "effects": [{"on": ["damage"], "when": [{"dise": ["some"]}]}]}`))
	fmt.Println("a typo:", err)
	// Output:
	// the fighter hits with a die: offers [fighter is offered trip attack: yes] adds [1d8]
	// hits with none: offers [] adds []
	// the squire's armor class: + 2
	// after attacking: + 0 - still holds [coward's buckler]
	// next turn: + 2
	// the gambler's attack 1: normal
	// the gambler's attack 2: advantage
	// the gambler's attack 3: advantage
	// a typo: effect 0: unknown fact "dise"
}
