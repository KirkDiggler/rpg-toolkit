package resolution_test

import (
	"encoding/json"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/prototypes/effects/mechanics"
	"github.com/KirkDiggler/rpg-toolkit/prototypes/effects/resolution"
	"github.com/KirkDiggler/rpg-toolkit/prototypes/effects/status"
)

// The game you started is the game you play. A game is saved with the
// book it started with. Afterwards the author rebalances: bless becomes
// 1d6, and "blessed" is renamed, so the old name is gone from the library.
// The saved game loads and plays on exactly as it was, including giving a
// status the library no longer has. A game started now gets the new book.
func Example_game() {
	library := func(written string) status.Book {
		var b status.Book
		if err := json.Unmarshal([]byte(written), &b); err != nil {
			panic(err)
		}
		return b
	}
	then := library(`{
	  "bless": {"effects": [{"on": ["cast"], "do": [{"kind": "apply", "status": "blessed", "to": "targets"}]}]},
	  "blessed": {"again": "overlap", "effects": [{"on": ["attack"], "do": [{"kind": "bonus", "dice": "1d4"}]}]}}`)
	now := library(`{
	  "bless": {"effects": [{"on": ["cast"], "do": [{"kind": "apply", "status": "favored", "to": "targets"}]}]},
	  "favored": {"again": "overlap", "effects": [{"on": ["attack"], "do": [{"kind": "bonus", "dice": "1d6"}]}]}}`)

	start := func(b status.Book) resolution.Table {
		bless, err := b.Give("bless", nil)
		if err != nil {
			panic(err)
		}
		return resolution.Table{Book: b, Holds: map[string]status.Held{"cleric": {bless}, "fighter": {}, "rogue": {}}}
	}
	bless := func(t resolution.Table, at string) {
		if _, _, err := t.Cast(resolution.Cast{Caster: "cleric", Spell: "bless", Parts: resolution.Parts{"targets": {at}}}); err != nil {
			panic(err)
		}
	}
	adds := func(t resolution.Table, who string) string {
		rows := status.Rows(who, t.Holds[who].Ask(mechanics.Event{Subject: status.Attack}))
		return fmt.Sprintf("%s has %s, %s", who, rows[0].Status, rows[0].Does)
	}

	mine := start(then)
	bless(mine, "fighter")
	saved, err := mine.Save()
	if err != nil {
		panic(err)
	}
	stored, _ := json.Marshal(saved)
	fmt.Println("my game, saved:", len(stored), "bytes, of which the book is", len(stored)-len(mustJSON(saved.Holds))-len(`{"book":,"holds":}`))

	var back resolution.Saved
	if err := json.Unmarshal(stored, &back); err != nil {
		panic(err)
	}
	mine, err = resolution.Load(back, nil)
	if err != nil {
		panic(err)
	}
	fmt.Println("the library has changed. my game, loaded:", adds(mine, "fighter"))
	bless(mine, "rogue")
	fmt.Println("the cleric blesses the rogue, in my game:", adds(mine, "rogue"))

	yours := start(now)
	bless(yours, "fighter")
	fmt.Println("a game started today:", adds(yours, "fighter"))
	// Output:
	// my game, saved: 309 bytes, of which the book is 194
	// the library has changed. my game, loaded: fighter has blessed, +1d4
	// the cleric blesses the rogue, in my game: rogue has blessed, +1d4
	// a game started today: fighter has favored, +1d6
}

func mustJSON(v any) []byte {
	out, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return out
}
