// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package dungeonspec

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
)

// thing_take.go is A ROW TAKES AN ITEM OR COINS (rpg-project#1470, story
// #1448), the compiler's half: `take:` on a line's success or failure row, one
// mapping or a list, each entry naming exactly one of `item` and `coins` as a
// give of a thing does and taken from the one who said the line. A line that
// takes REQUIRES what it takes: [requiredByTakes] is the `has` the compiler adds,
// so every door that already refuses a line whose `has` is not met refuses it.

// The sentences a take is refused with.
const (
	errTakeNamesOneKind = "a take names one of `item` and `coins`, not both"
	errTakeNamesAThing  = "a take names an item or coins: write `take: { item: <id> }` or `take: { coins: 5 gp }`"
	errTakeHasNoTo      = "a take has no `to`: it is taken from the speaker and the encounter hands it to its host"
	errTakeFromSpeaker  = "a take is from the speaker and nobody else: write `from: speaker`, or leave it out"
)

// takeNoteWord is the sentence an item or coins taken is refused a note's word
// with: nothing is noted about anyone.
func takeNoteWord(word string) string {
	return fmt.Sprintf("an item or coins taken has no `%s`: it is taken from the speaker and nothing is noted", word)
}

// thingTakingOf judges one entry of a row's `take` and compiles it: exactly one
// of an item this site declares and coins of the shape the encounter checks,
// taken from the speaker, with none of a note's words. fail is told each
// defect at its path under at; a compile passes a function that discards them.
func thingTakingOf(at string, r *GiveSpec, items map[string]bool, itemBlocks map[string]json.RawMessage,
	fail func(at, message string)) encounter.TakeGrant {
	if r.To != "" {
		fail(at+".to", errTakeHasNoTo)
	}
	for _, word := range []struct{ key, value string }{{"topic", r.Topic}, {"as", r.As}, {"about", r.About}, {"heard_by", r.HeardBy}} {
		if word.value != "" {
			fail(at+"."+word.key, takeNoteWord(word.key))
		}
	}
	if r.From != "" && r.From != "speaker" {
		fail(at+".from", errTakeFromSpeaker)
	}
	coins := r.Coins != "" || (r.thingWritten && r.Item == "")
	switch {
	case r.Item != "" && r.Coins != "":
		fail(at, errTakeNamesOneKind)
		return encounter.TakeGrant{}
	case r.Item == "" && !coins:
		fail(at, errTakeNamesAThing)
		return encounter.TakeGrant{}
	case r.Item == "" && r.Coins == "" && coins:
		// An empty amount is a take that names coins and says nothing of them.
		fail(at+".coins", encounter.CoinsRefusal(r.Coins))
		return encounter.TakeGrant{}
	}
	if coins {
		if refusal := encounter.CoinsRefusal(r.Coins); refusal != "" {
			fail(at+".coins", refusal)
		}

		return encounter.TakeGrant{Coins: strings.TrimSpace(r.Coins)}
	}
	if !items[r.Item] {
		fail(at+".item", fmt.Sprintf("take names the item %q, and no custom item in this site has that id (%s)", r.Item, declaredItemList(items)))
	}
	grant := itemGrantOf(r.Item, itemBlocks)

	return encounter.TakeGrant{Item: &grant}
}

// takeKeyOf is the `has` key an entry's take is required as: the item's id, or
// the amount trimmed, the one [HasSpec.Key] gives the same thing. Empty for an
// entry that names neither, which the grammar refuses.
func takeKeyOf(r GiveSpec) encounter.HasKey {
	if r.Item != "" {
		return encounter.HasKey(r.Item)
	}

	return encounter.HasKey(strings.TrimSpace(r.Coins))
}

// requiredByTakes is the `has` requirements a line's rows imply: one for each
// distinct thing any success or failure row takes (the verdict is not known
// when the line is offered), in the order the rows are written, success first,
// and none for a key the author already wrote a top-level `has` of.
func requiredByTakes(o OptionSpec, authored []encounter.Trigger) []encounter.Trigger {
	have := map[encounter.HasKey]bool{}
	for _, r := range authored {
		if h, ok := r.(encounter.TriggerHas); ok {
			have[h.Key] = true
		}
	}
	var out []encounter.Trigger
	for _, rows := range [][]AnswerSpec{o.Success, o.Failure} {
		for _, row := range rows {
			if row.Take == nil {
				continue
			}
			for _, entry := range row.Take.Notes {
				key := takeKeyOf(entry)
				if key == "" || have[key] {
					continue
				}
				have[key] = true
				out = append(out, encounter.TriggerHas{Key: key})
			}
		}
	}

	return out
}

// verdictTakes is what the rows of ONE verdict of a line have taken so far: the
// host answers each key on its own ("has 5 gp": yes; "has 3 sp": yes), so two
// sums taken together could exceed a purse while each key is met. A verdict
// takes coins once, and each item once.
type verdictTakes struct {
	coins bool
	items map[string]bool
}

// rowTake judges a row's `take:` (rpg-project#1470): each entry as
// [thingTakingOf] judges it, at its own index when the row wrote a list; a list
// that names nothing; coins taken twice, or an item twice, in one verdict; and a
// take of what the line requires NOT having, which nobody could ever be offered.
// A table row's take is refused where its row is judged ([grammar.answerEntry]).
func (g *grammar) rowTake(at, verdict string, o OptionSpec, row AnswerSpec, taken *verdictTakes) {
	if row.Take == nil {
		return
	}
	if row.Take.listed && len(row.Take.Notes) == 0 {
		g.fail(at, "a take lists at least one entry: write `take: { item: <id> }` or a list of them")
		return
	}
	notHas := map[encounter.HasKey]bool{}
	for _, r := range o.Requires {
		if r.Form() == predicateNot && r.Not.Form() == predicateHas {
			notHas[r.Not.Has.Key()] = true
		}
	}
	for n, entry := range row.Take.Notes {
		entryAt := at
		if row.Take.listed {
			entryAt = fmt.Sprintf("%s[%d]", at, n)
		}
		thingTakingOf(entryAt, &entry, g.itemIDs, nil, func(path, message string) { g.fail(path, "%s", message) })
		key := takeKeyOf(entry)
		switch {
		case key == "":
			continue
		case entry.Item != "" && taken.items[entry.Item]:
			g.fail(entryAt, "a line's %s takes the item %q once", verdict, entry.Item)
		case entry.Item == "" && taken.coins:
			g.fail(entryAt, "a line's %s takes coins once: write the whole sum in one entry", verdict)
		}
		if entry.Item != "" {
			taken.items[entry.Item] = true
		} else {
			taken.coins = true
		}
		if notHas[key] {
			g.fail(entryAt, "this line takes %q and requires not having it: nobody could ever be offered it", string(key))
		}
	}
}
