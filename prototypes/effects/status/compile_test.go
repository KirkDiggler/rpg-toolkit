package status_test

import (
	"encoding/json"
	"fmt"

	s "github.com/KirkDiggler/rpg-toolkit/prototypes/effects/status"
)

// A book with one of each thing Compile finds.
const broken = `{
  "spell slots": {"resources": {"slots": {"max": 2, "start": 2}}},
  "divine smite": {"effects": [
    {"on": ["damage"], "from": "spell slot", "drain": {"slots": 1}},
    {"on": ["damage"], "from": "spell slots", "when": [{"slot": ["some"]}], "drain": {"slits": 1}}
  ]},
  "bless": {"effects": [{"on": ["cast"], "do": [
    {"kind": "apply", "status": "blesed"},
    {"kind": "apply", "status": "concentrating", "with": {"lnik": "bless#1"}},
    {"kind": "end", "status": "bane"}
  ]}]},
  "concentrating": {"effects": [
    {"on": ["damaged"], "do": [{"kind": "save", "to": "holder", "ability": "con", "dc": 10, "for": "concentration"}]},
    {"on": ["save_result"], "when": [{"for": ["concentraton"], "save": ["failed"]}]},
    {"on": ["ends"], "do": [{"kind": "end", "link": "$link"}]}
  ]},
  "battle master": {"resources": {"dice": {"max": 2, "start": 2}}, "effects": [
    {"on": ["damage"], "do": [{"kind": "offer", "to": "holder", "for": "trip attack", "costs": {"battle mastr": {"dice": 1}, "battle master": {"dise": 1}}},
                              {"kind": "offer", "to": "holder", "for": "riposte"}]},
    {"on": ["choice"], "when": [{"for": ["trip attack"], "choice": ["yes"]}], "drain": {"dice": 2}}
  ]}
}`

func Example_compile() {
	var b s.Book
	if err := json.Unmarshal([]byte(broken), &b); err != nil {
		panic(err)
	}
	for _, problem := range b.Compile() {
		fmt.Println(problem)
	}

	// Every book the other examples use.
	books := map[string]string{"book": book, "fires": fires, "endings": endings, "choices": choices,
		"spells": spells, "pooled": pooled, "stored": stored, "saves": saves, "shared": shared}
	for _, name := range []string{"book", "fires", "endings", "choices", "spells", "pooled", "stored", "saves", "shared"} {
		var b s.Book
		if err := json.Unmarshal([]byte(books[name]), &b); err != nil {
			panic(err)
		}
		for _, problem := range b.Compile() {
			fmt.Printf("in %q: %v\n", name, problem)
		}
	}
	// Output:
	// battle master: effect 0 offers "trip attack" for "dise", which "battle master" does not have
	// battle master: effect 0 offers "trip attack" at a cost from "battle mastr", which is not in the book
	// battle master: effect 0 offers "riposte", and nothing here listens for a yes
	// bless: effect 0 applies "blesed", which is not in the book
	// bless: effect 0 applies "concentrating" and leaves its $link empty
	// bless: effect 0 applies "concentrating" with "lnik", which it has no hole for
	// bless: effect 0 ends "bane", which is not in the book
	// concentrating: effect 0 asks for a save for "concentration", and nothing here listens for the result
	// divine smite: effect 0 works from "spell slot", which is not in the book
	// divine smite: effect 1: unknown fact "slot"
	// divine smite: effect 1 uses "slits", which "spell slots" does not have
	// in "fires": wet match: effect 0 applies "burning" and leaves its $damage empty
}
