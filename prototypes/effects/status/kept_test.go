package status_test

import (
	"encoding/json"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/prototypes/effects/mechanics"
	s "github.com/KirkDiggler/rpg-toolkit/prototypes/effects/status"
)

// A held status and a book that changes under it. There are two ways to
// save: by name, which is small and follows the book, and kept, which
// stores the status as it was written when it was given. An author then
// edits "well fed" from +1 to +5. The one saved by name is +5 the next
// time it is loaded; the one that was kept is still what the player was
// given.
func Example_kept() {
	book := func(amount int) s.Book {
		var b s.Book
		err := json.Unmarshal(fmt.Appendf(nil, `{"well fed": {"resources": {"meals": {"max": 3, "start": 3}}, "effects": [
		  {"on": ["check"], "once_per": "long_rest", "do": [{"kind": "bonus", "amount": %d}]}]}}`, amount), &b)
		if err != nil {
			panic(err)
		}
		return b
	}
	before := book(1)
	held, err := before.Give("well fed", nil)
	if err != nil {
		panic(err)
	}
	_, held, _ = held.Fire(mechanics.Event{Subject: s.Check}) // used once: something to remember

	byName, _ := s.ToData(held)
	kept, _ := before.Keep(held)
	small, _ := json.Marshal(byName)
	whole, _ := json.Marshal(kept)
	fmt.Println("saved by name:", string(small))
	fmt.Println("saved by name is", len(small), "bytes; kept is", len(whole))

	after := book(5)
	for _, saved := range []struct {
		how  string
		data s.Data
	}{{"by name", byName}, {"kept", kept}} {
		loaded, err := after.Load(saved.data)
		if err != nil {
			panic(err)
		}
		used := s.Held{loaded}.Ask(mechanics.Event{Subject: s.Check})[0]
		fmt.Printf("the book now says +5. loaded %-8s it does %s, and today's use is %s\n", saved.how+":", s.Say(used.Do[0]), used.State)
	}
	// Output:
	// saved by name: {"name":"well fed","have":{"meals":3},"marks":["once 0"]}
	// saved by name is 57 bytes; kept is 193
	// the book now says +5. loaded by name: it does +5, and today's use is does not apply
	// the book now says +5. loaded kept:    it does +1, and today's use is does not apply
}
