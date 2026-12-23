package status_test

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/prototypes/effects/mechanics"
	s "github.com/KirkDiggler/rpg-toolkit/prototypes/effects/status"
)

// Two clerics bless the same fighter. Both blessings are held, each tied
// to its own caster's concentration, and only the one given first adds its
// die. When that caster's concentration breaks, the other takes over.
// "again": "overlap" is the third answer to "what if it is given again?",
// beside replace and stack.
func Example_overlap() {
	var b s.Book
	err := json.Unmarshal([]byte(`{"blessed": {"again": "overlap", "effects": [
	  {"on": ["attack", "save"], "do": [{"kind": "bonus", "dice": "1d4"}]}]}}`), &b)
	if err != nil {
		panic(err)
	}
	var fighter s.Held
	for _, link := range []string{"bless#1", "bless#2"} {
		given, err := b.Give("blessed", nil)
		if err != nil {
			panic(err)
		}
		given.Link = link
		_, fighter = fighter.Give(given)
	}
	attack := func(what string) {
		fmt.Println(what)
		for _, a := range fighter.Ask(mechanics.Event{Subject: s.Attack}) {
			row := s.Rows("fighter", []mechanics.Answer[s.Do]{a})[0]
			fmt.Println(strings.TrimRight(fmt.Sprintf("   %-8s %-15s %-5s %s", row.Status, row.State, row.Does, row.Why), " "))
		}
		dos, _ := fighter.Fire(mechanics.Event{Subject: s.Attack})
		_, dice := s.Sum(s.Of[s.Bonus](dos))
		fmt.Println("   adds", dice)
	}
	attack("blessed by two clerics, the fighter attacks:")
	_, fighter = fighter.End(func(held s.Status) bool { return held.Link == "bless#1" })
	attack("the first cleric loses concentration:")
	// Output:
	// blessed by two clerics, the fighter attacks:
	//    blessed  applies         +1d4
	//    blessed  does not apply  +1d4  an earlier blessed already counts
	//    adds [1d4]
	// the first cleric loses concentration:
	//    blessed  applies         +1d4
	//    adds [1d4]
}
