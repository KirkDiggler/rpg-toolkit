// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"testing"

	"github.com/stretchr/testify/require"

	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/saves"
)

// One status that says two ways to end, hit once (rpg-project#1740). Written
// with the question before the damage ending, the hit asks the holder the
// question and damage also ends the status. An answer that names an ending for
// a status that has already ended inside the interaction changes nothing and
// refuses nothing: the hit lands, the question is still rolled, and the ending
// is told once. Written with the damage ending first, damage ends the status
// before any question is asked (pinned below).

const (

	// tranceOnTheReceiver is the save form with no keeper: only its holder.
	tranceOnTheReceiver = `{"name":"Trance","changes":[{"disadvantage":"attacks"}],` +
		`"maintenance":[{"save_when":{"on":"damaged","ability":"wisdom","dc":13,"ends_on":"failure"}},{"ends_on":"damaged"}],"again":"refused"}`
)

// songDCForTrance is the difficulty the trance's save writes for itself.
const songDCForTrance = 13

// castsWhisperAt is the bard casting Dissonant Whispers (a save, half the
// damage on a success) at the hero: the spell's save is rolled on spellD20,
// then the status's question on askD20.
func (s *GiveStatusTestSuite) castsWhisperAt(fixtures *ContestDamageTestSuite, held handed, spellD20, askD20 int) *Output {
	machine, err := NewAction(&ActionInput{
		Definition: whisperDefinition(saves.Half), AttackerID: bardID, TargetIDs: []string{heroID},
		Roller: &sequenceRoller{singles: []int{spellD20, askD20}, pair: []int{4, 5, 4}},
	})
	s.Require().NoError(err)
	out, err := fixtures.resolve(held.hero, machine, castCost(), held.bard)
	s.Require().NoError(err)

	return out
}

// The evidence that a status ended here is the removal the interaction recorded,
// not a name: only an address whose removal was recorded has ended, whether or not
// the opening read ever named it (a status installed after the interaction
// opened has no name there). An address never removed has not, and a cast with
// no subscription has no removals recorded.
func TestEndedHereUsesTheRemovalsRecordedDuringTheInteraction(t *testing.T) {
	linked := refs.Conditions.LinkedEffects().String()
	gone := dnd5eEvents.ConditionAddress{MemberID: "bard", ConditionRef: linked, SourceID: "trance:hero"}
	other := dnd5eEvents.ConditionAddress{MemberID: "bard", ConditionRef: linked, SourceID: "other:hero"}
	cast := &Participants{heard: &endingsHeard{
		names: &endedNames{linked: map[dnd5eEvents.ConditionAddress]heldLinked{}},
		removals: []dnd5eEvents.ConditionRemovedEvent{
			{MemberID: gone.MemberID, ConditionRef: gone.ConditionRef, SourceID: gone.SourceID, Reason: "damaged"},
		},
	}}

	require.True(t, endedHere(cast, gone), "a recorded removal is an ending, named or not")
	require.False(t, endedHere(cast, other), "an address never removed has not ended")
	require.False(t, endedHere(&Participants{}, gone), "without a subscription there are no recorded removals")
	require.False(t, endedHere(nil, gone), "and no cast panics")
	notLinked := dnd5eEvents.ConditionAddress{MemberID: "bard", ConditionRef: "dnd5e:conditions:rage", SourceID: "x"}
	cast.heard.removals = append(cast.heard.removals,
		dnd5eEvents.ConditionRemovedEvent{MemberID: "bard", ConditionRef: notLinked.ConditionRef, SourceID: "x"})
	require.False(t, endedHere(cast, notLinked), "only a linked status's ending is told here")
}
