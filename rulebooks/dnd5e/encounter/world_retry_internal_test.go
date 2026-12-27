// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

// world_retry_internal_test.go pins the world's retry rule, which is now a
// declaration on each moment ([BeatWord.StepStands]) and no longer a line in the
// composer: a world moment whose list has no open row leaves his state where it
// was, so his step is asked again the next time.

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/mind/behavior"
	"github.com/KirkDiggler/rpg-toolkit/mind/machine"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

func TestEveryWorldMomentDeclaresThatNoRowKeepsHisStep(t *testing.T) {
	words := WorldSender().Moments()
	require.NotEmpty(t, words, "positive first: the world has moments to check")
	picking := 0
	for _, word := range words {
		require.False(t, word.StepStands, "world moment %q must not commit his step with no row", word.Word)
		if word.Picks {
			picking++
		}
	}
	require.Positive(t, picking, "and some of them pick, so the declaration is not vacuous")
}

// retryHall is a goblin whose `time` step moves him from `watch` to `alert`
// and picks from a list holding one row, a hold that is on the table only while
// he holds the status "drunk".
func retryHall(t *testing.T) (*Encounter, *memberRecord) {
	t.Helper()
	step := recipe(t, "watch", map[string]machine.State{
		"watch": {Transitions: []machine.Transition{
			{On: beatTime, To: "alert", Reason: "time passed", Do: []machine.Act{{Pick: string(AnswerTime)}}},
		}},
		"alert": {},
	})
	table := Table{AnswerTime: {{Weight: 1, Hold: true, When: []behavior.When{{Status: "drunk"}}}}}
	enc, err := NewEncounter(&SetupInput{
		Field: FieldInput{Canvas: openAir(), Regions: []RegionInput{rectRegion("crypt", 0, 0, 12, 12)}},
		Members: []MemberInput{
			{ID: "alice", Kind: KindPlayer, Position: spatial.Position{X: 2, Y: 2}},
			{ID: "goblin", Kind: KindMonster, Position: spatial.Position{X: 3, Y: 2}, Behaviors: fixtureBehavior(*step, table)},
		},
		Endings: []EndingInput{{Key: "called", Trigger: TriggerExternal{}}},
		Capabilities: Capabilities{
			Sight: everyoneSeesTheWholeMap{}, Equipment: UnobservedEquipment{}, HeldStatuses: UnobservedEquipment{},
			Sheets:        sheetFacts{"alice": {SpeedFeet: 30}, "goblin": {SpeedFeet: 30}},
			Participation: everyoneStanding{}, Initiative: orderAsGiven{}, Driver: BehaviorDriver{}, Roller: wakeRollsOne{},
			Actors: Actors{Striker: passStriker{}, Mover: quietMover{}, Announcer: quietAnnouncer{}},
		},
	})
	require.NoError(t, err)

	return enc, enc.members["goblin"]
}

func TestAWorldTimeStepWithNoOpenRowLeavesHisStateWhereItWas(t *testing.T) {
	// positive first: with an open row the step commits and his state moves.
	open, goblin := retryHall(t)
	require.Equal(t, "watch", stateOf(open, "goblin"))
	got, err := open.landMoment(goblin, worldMoment(beatTime, tickEv{Round: 0}, 0, ""),
		&landWith{facts: behavior.Facts{Statuses: []string{"drunk"}}, die: open.roller, answer: true})
	require.NoError(t, err)
	require.NotNil(t, got.pick)
	require.Equal(t, 0, got.pick.Entry, "the row was open and picked")
	require.Equal(t, "alert", stateOf(open, "goblin"), "an open row: the step committed")

	// no row is open: he is asked, a hold comes back, and his state stays.
	closed, goblin := retryHall(t)
	got, err = closed.landMoment(goblin, worldMoment(beatTime, tickEv{Round: 0}, 0, ""),
		&landWith{facts: behavior.Facts{}, die: closed.roller, answer: true})
	require.NoError(t, err)
	require.NotNil(t, got.pick, "he still answered")
	require.Equal(t, -1, got.pick.Entry, "no row was open")
	require.Equal(t, "watch", stateOf(closed, "goblin"), "and his step stood, to be asked again")
}
