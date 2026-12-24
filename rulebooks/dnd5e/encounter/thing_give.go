// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

import (
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/play/record"
)

// thing_give.go is A ROW GIVES AN ITEM OR COINS (rpg-project#1451, story
// #1448): a line's row, or a prop's, may give its speaker an item an author
// wrote, or an amount of coins, beside the notes it gives.
//
// THE ENCOUNTER LANDS NOTHING ON A SHEET (C1): an item's block and the unit of
// coins are the rules', carried unread. When the row lands the encounter
// returns what was given on the verb's output ([SpeakOutput.Given],
// [InteractOutput.Given]) — "this member was given this" — as it does a status,
// and its host lands it.
//
// ONCE TO EACH CHARACTER IN A RUN (call 19 on rpg-project#1404): the encounter
// remembers that this give (this line, this row, this entry) landed for this
// member, in its own saved state ([EncounterData.Given]). Said again by the
// same member, the row's words and notes happen as ever and the thing is not
// returned again; a different member is given their own.

// GivenThing is a thing a landed row gave: who it was given to, and an item as
// its author wrote it, or an amount of coins as its author wrote it. Exactly
// one of Item and Coins is set.
type GivenThing struct {
	// Member is who was given it: the member who said the line.
	Member MemberID

	// Item is the item given, a deep copy, carried unread. Nil for coins.
	Item *ItemGrant

	// Coins is the amount given, as written: "5 gp". Empty for an item.
	Coins string
}

// The sentences a sum of coins is refused with. The encounter checks the SHAPE
// only: which words are coins is the rules' table, which this module may not
// import (C1), so the host reads the unit, and refuses one it does not know.
const (
	coinsSaysItsUnit  = "coins says its unit: write `coins: 5 gp`"
	coinsWholeAndMore = "coins is a whole number above zero and its unit: write `coins: 5 gp`"
	coinsOneUnit      = "coins is one denomination: write `coins: 5 gp`, not two"
)

// CoinsRefusal is the sentence a sum of coins as an author wrote it is refused
// with, or "" when it has the shape: one whole number above zero, a space, one
// word. It does not know which words are coins: `5 zz` has the shape, and the
// host that reads the unit refuses it.
func CoinsRefusal(coins string) string {
	fields := strings.Fields(coins)
	switch {
	case len(fields) > 2:
		return coinsOneUnit
	case len(fields) < 2:
		return coinsSaysItsUnit
	}
	amount, err := strconv.Atoi(fields[0])
	if err != nil || amount <= 0 {
		return coinsWholeAndMore
	}
	if _, err := strconv.Atoi(fields[1]); err == nil {
		return coinsSaysItsUnit
	}

	return ""
}

// givenOwner names what a line was said to or done to: the prop, or else
// the creature. Its text keys [givenKey], and it is the origin of a status
// the line gives ([GrantedStatus.From]).
func givenOwner(target MemberID, prop PropID) StatusOrigin {
	if prop != "" {
		return StatusOrigin{Kind: StatusOriginProp, ID: string(prop)}
	}

	return StatusOrigin{Kind: StatusOriginMember, ID: string(target)}
}

// givenKey names one give of a line's row, for the once-to-each-character
// rule: the thing it was said to or done to, the verdict, the row and the
// entry.
func givenKey(owner, option string, failure bool, row, entry int) string {
	verdict := AnswerSuccess
	if failure {
		verdict = AnswerFailure
	}

	return fmt.Sprintf("%s/%s/%s/%d/%d", owner, option, verdict, row, entry)
}

// hasBeenGiven reports whether this give already landed for this member in this
// run.
func (e *Encounter) hasBeenGiven(member MemberID, key string) bool {
	return e.given[member][key]
}

// markGiven remembers that this give landed for this member, in the
// encounter's own saved state ([EncounterData.Given]).
func (e *Encounter) markGiven(member MemberID, key string) {
	if e.given == nil {
		e.given = make(map[MemberID]map[string]bool)
	}
	if e.given[member] == nil {
		e.given[member] = make(map[string]bool)
	}
	e.given[member][key] = true
}

// writeGivenBeat records one give that landed, for the run's record only, told
// to the one given it alone, as loot's `taken` beat is.
func (e *Encounter) writeGivenBeat(thing GivenThing, at uint64) error {
	body := map[string]interface{}{"beat": BeatGiven, "member": string(thing.Member)}
	if thing.Item != nil {
		body["item"], body["name"] = thing.Item.ID, thing.Item.Name
	} else {
		body["coins"] = thing.Coins
	}
	payload, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("marshal given beat: %w", err)
	}
	if _, err := e.appendBeat(&record.AppendInput{
		At:       at,
		Audience: []MemberID{thing.Member},
		Tags:     map[string]string{"tag": BeatGiven},
		Payload:  payload,
	}); err != nil {
		return fmt.Errorf("append given beat: %w", err)
	}

	return nil
}

// copyGiven is the persisted record of what was given, copied across the data
// boundary: each member's keys, sorted. Nil when nothing was given.
func copyGiven(in map[MemberID]map[string]bool) map[MemberID][]string {
	if len(in) == 0 {
		return nil
	}
	out := make(map[MemberID][]string, len(in))
	for member, keys := range in {
		sorted := make([]string, 0, len(keys))
		for key := range keys {
			sorted = append(sorted, key)
		}
		sort.Strings(sorted)
		out[member] = sorted
	}

	return out
}

// givenFromData is [copyGiven]'s inverse.
func givenFromData(in map[MemberID][]string) map[MemberID]map[string]bool {
	if len(in) == 0 {
		return nil
	}
	out := make(map[MemberID]map[string]bool, len(in))
	for member, keys := range in {
		out[member] = make(map[string]bool, len(keys))
		for _, key := range keys {
			out[member][key] = true
		}
	}

	return out
}
