package resolution_test

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/prototypes/effects/mechanics"
	"github.com/KirkDiggler/rpg-toolkit/prototypes/effects/resolution"
	"github.com/KirkDiggler/rpg-toolkit/prototypes/effects/status"
)

// A fighter with a maneuver strikes a wizard with shield: two questions for
// two players inside one attack.
const book = `{
  "turn": {"resources": {"action": {"max": 1, "start": 1}, "reaction": {"max": 1, "start": 1}}, "effects": [
    {"on": ["turn_start"], "fill": {"action": "all", "reaction": "all"}}
  ]},
  "shield": {"effects": [
    {"on": ["hit"], "do": [{"kind": "offer", "to": "holder", "for": "shield", "costs": {"turn": {"reaction": 1}}}]},
    {"on": ["choice"], "when": [{"for": ["shield"], "choice": ["yes"]}],
     "do": [{"kind": "apply", "status": "shielded", "to": "holder"}]}
  ]},
  "shielded": {"ends": [{"on": ["turn_start"]}], "effects": [
    {"on": ["armor_class"], "do": [{"kind": "bonus", "amount": 5}]}
  ]},
  "battle master": {"resources": {"dice": {"max": 1, "start": 1}}, "effects": [
    {"on": ["damage"], "do": [{"kind": "offer", "to": "holder", "for": "trip attack", "costs": {"battle master": {"dice": 1}}}]},
    {"on": ["choice"], "when": [{"for": ["trip attack"], "choice": ["yes"]}],
     "do": [{"kind": "bonus", "dice": "1d8"},
            {"kind": "save", "to": "target", "ability": "str", "dc": 13, "for": "trip attack"}]},
    {"on": ["save_result"], "when": [{"for": ["trip attack"], "save": ["failed"]}],
     "do": [{"kind": "apply", "status": "prone", "to": "saver"}]}
  ]},
  "prone": {"ends": [{"on": ["stood_up"]}], "effects": [
    {"on": ["attack"], "do": [{"kind": "mode", "toward": "disadvantage"}]}
  ]}
}`

// dice rolls what it is given, and has no answers: every offer pauses.
type dice []int

func (d *dice) Roll() int {
	next := (*d)[0]
	*d = (*d)[1:]
	return next
}

func (d *dice) Choose(string, status.Offer) (yes, now bool) { return false, false }

func Example_pause() {
	var b status.Book
	if err := json.Unmarshal([]byte(book), &b); err != nil {
		panic(err)
	}
	give := func(names ...string) status.Held {
		var held status.Held
		for _, name := range names {
			given, err := b.Give(name, nil)
			if err != nil {
				panic(err)
			}
			held = append(held, given)
		}
		return held
	}
	fresh := func(rolls ...int) resolution.Table {
		d := dice(rolls)
		return resolution.Table{Book: b, Outside: &d,
			Holds: map[string]status.Held{
				"fighter": give("turn", "battle master"),
				"wizard":  give("turn", "shield"),
			},
			Sheets: map[string]resolution.Sheet{"fighter": {ArmorClass: 16}, "wizard": {ArmorClass: 12}}}
	}
	state := func(t resolution.Table) string {
		have := func(who string, at int, resource string) int { return t.Holds[who][at].Resources[resource].Have }
		names := []string{}
		for _, held := range t.Holds["wizard"][2:] {
			names = append(names, held.Name)
		}
		return fmt.Sprintf("fighter action %d, dice %d; wizard reaction %d, also holds %v",
			have("fighter", 0, "action"), have("fighter", 1, "dice"), have("wizard", 0, "reaction"), names)
	}
	// pausedAt is the pause in err, sent through JSON as a server would
	// store it between two requests.
	pausedAt := func(err error) resolution.Pause {
		paused := (*resolution.Paused)(nil)
		if !errors.As(err, &paused) {
			panic(fmt.Sprint("not paused: ", err))
		}
		data, _ := json.Marshal(paused.Pause)
		fmt.Printf("   paused: %v, after %d things happened\n   stored: %s\n", err, len(paused.SoFar), data)
		var back resolution.Pause
		if err := json.Unmarshal(data, &back); err != nil {
			panic(err)
		}
		return back
	}
	swing := resolution.Strike{Attacker: "fighter", Target: "wizard", Damage: 8,
		Facts: mechanics.Facts{"weapon": "yes"}, Cost: mechanics.Cost{"turn": {"action": 1}}}

	t := fresh(15, 9)
	fmt.Println("the fighter swings at the wizard:")
	_, _, err := t.Strike(swing)
	first := pausedAt(err)
	fmt.Println("   held:", state(t))

	fmt.Println("the wizard says no to shield:")
	_, _, _, err = t.Resume(first, false)
	second := pausedAt(err)
	fmt.Println("   held:", state(t))

	fmt.Println("the fighter says yes to trip attack:")
	hit, _, happened, err := t.Resume(second, true)
	fmt.Println("   hit", hit, "error", err, "-", len(happened), "things happened")
	fmt.Println("   held:", state(t))

	fmt.Println("the same swing, and the wizard says yes to shield:")
	t = fresh(15)
	_, _, err = t.Strike(swing)
	paused := (*resolution.Paused)(nil)
	errors.As(err, &paused)
	hit, _, _, err = t.Resume(paused.Pause, true)
	fmt.Println("   hit", hit, "error", err)
	fmt.Println("   held:", state(t))
	// Output:
	// the fighter swings at the wizard:
	//    paused: waiting for wizard to answer "shield", after 1 things happened
	//    stored: {"call":{"strike":{"Attacker":"fighter","Target":"wizard","Facts":{"weapon":"yes"},"Damage":8,"Cost":{"turn":{"action":1}}}},"rolls":[15],"chooser":"wizard","offer":{"To":"holder","For":"shield","Costs":{"turn":{"reaction":1}}}}
	//    held: fighter action 1, dice 1; wizard reaction 1, also holds []
	// the wizard says no to shield:
	//    paused: waiting for fighter to answer "trip attack", after 2 things happened
	//    stored: {"call":{"strike":{"Attacker":"fighter","Target":"wizard","Facts":{"weapon":"yes"},"Damage":8,"Cost":{"turn":{"action":1}}}},"rolls":[15],"answers":[false],"chooser":"fighter","offer":{"To":"holder","For":"trip attack","Costs":{"battle master":{"dice":1}}}}
	//    held: fighter action 1, dice 1; wizard reaction 1, also holds []
	// the fighter says yes to trip attack:
	//    hit true error <nil> - 5 things happened
	//    held: fighter action 0, dice 0; wizard reaction 1, also holds [prone]
	// the same swing, and the wizard says yes to shield:
	//    hit false error <nil>
	//    held: fighter action 0, dice 1; wizard reaction 0, also holds [shielded]
}
