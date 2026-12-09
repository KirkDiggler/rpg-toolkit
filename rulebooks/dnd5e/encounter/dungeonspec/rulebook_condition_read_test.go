// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package dungeonspec_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
)

// READING IS NOT TELLING (rpg-project#1654, ruling 37): the rulebook
// conditions a member holds reach a guard and a row through their own seam,
// [encounter.SheetFacts.HeldConditions]; the site statuses a member is told
// ([encounter.SheetFacts.Statuses]) are a different list and stay as they
// were. `blessed` is a rulebook condition; `drunk` is OUR placeholder site
// status.

func TestAGuardReadsAHeldRulebookCondition(t *testing.T) {
	enc, sheets, _ := statusPlayWith(t, guardSite("", statusGuard("blessed")), ruleNames, nil, nil)
	passes(t, enc)
	require.Equal(t, "ready", stateOf(t, enc, "goblin-1"), "holding none, it stays")

	sheets.conditions["goblin-1"] = []string{"blessed"}
	passes(t, enc)
	require.Equal(t, "loud", stateOf(t, enc, "goblin-1"), "positive: holding blessed, the next round moves it")
}

func TestAGuardReadsItsOwnConditionAndNotAnotherMembers(t *testing.T) {
	enc, sheets, _ := statusPlayWith(t, guardSite("", statusGuard("blessed")), ruleNames, nil, nil)
	sheets.conditions["hero"] = []string{"blessed"}
	sheets.conditions["goblin-2"] = []string{"blessed"}
	passes(t, enc)
	require.Equal(t, "ready", stateOf(t, enc, "goblin-1"), "another member's blessed does not move this one")
	sheets.conditions["goblin-1"] = []string{"blessed"}
	passes(t, enc)
	require.Equal(t, "loud", stateOf(t, enc, "goblin-1"), "its own does")
}

func TestASiteStatusIsStillReadBesideACondition(t *testing.T) {
	enc, sheets, _ := statusPlayWith(t, guardSite(drunkStatuses, `{ any: [`+statusGuard("drunk")+`, `+statusGuard("blessed")+`] }`), ruleNames, nil, nil)
	sheets.held["goblin-1"] = []string{"drunk"}
	passes(t, enc)
	require.Equal(t, "loud", stateOf(t, enc, "goblin-1"), "a site status is read as before")
}

// The told list is not the read list: a member holding a rulebook condition is
// not told it is a site status. (Told: SheetFacts.Statuses, which a host fills.)
func TestHeldConditionsAreNotInTheToldStatuses(t *testing.T) {
	_, sheets, caps := statusPlayWith(t, guardSite("", statusGuard("blessed")), ruleNames, nil, nil)
	sheets.conditions["goblin-1"] = []string{"blessed"}
	facts, err := caps.Sheets.Sheets([]encounter.MemberID{"goblin-1"})
	require.NoError(t, err)
	require.Empty(t, facts["goblin-1"].Statuses)
	require.Equal(t, []string{"blessed"}, facts["goblin-1"].HeldConditions)
}

func TestARowReadsAHeldRulebookCondition(t *testing.T) {
	const keys = `{ time: [ { when: [{ status: prone }], toward: { at: { q: 0, r: 1 } } }, { hold: {} } ] }`
	source := statusSite("", keys)
	_, err := dungeonspec.LoadWith(&dungeonspec.LoadInput{Raw: []byte(source), Conditions: ruleNames})
	require.NoError(t, err, "positive first: with the names the row compiles")
	var start = positionOf(t, mustPlay(t, source, nil), "goblin-1")

	sober := mustPlay(t, source, nil)
	require.Equal(t, start, positionOf(t, sober, "goblin-1"), "holding none, the goblin took the hold row and stayed")
	prone := mustPlay(t, source, map[encounter.MemberID][]string{"goblin-1": {"prone"}})
	require.NotEqual(t, start, positionOf(t, prone, "goblin-1"), "holding prone, it picked the walking row and moved")
	other := mustPlay(t, source, map[encounter.MemberID][]string{"goblin-2": {"prone"}})
	require.Equal(t, start, positionOf(t, other, "goblin-1"), "another member's prone did not move this one")
}

func mustPlay(t *testing.T, source string, conds map[encounter.MemberID][]string) *encounter.Encounter {
	t.Helper()
	enc, _, _ := statusPlayWith(t, source, ruleNames, nil, conds)

	return enc
}
