// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

// door_internal_test.go holds the one door a world moment reaches a creature's
// machine through ([Encounter.landMoment], rpg-project#1583 S1): the machine steps
// and may pick, and the pick comes back unexecuted. White-box because the door
// is internal; nothing a host can observe moves.

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/mind/behavior"
	"github.com/KirkDiggler/rpg-toolkit/mind/machine"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

func TestLandReturnsThePickWithoutExecutingIt(t *testing.T) {
	club := ActionView{Ref: core.Ref{Module: "test", Type: "actions", ID: "club"}, Name: "Club", RangeFeet: 5}
	table := Table{AnswerTime: {{Weight: 1, Attack: &Selector{Word: SelectorEnemy}}}}
	enc, err := NewEncounter(&SetupInput{
		Field: FieldInput{Canvas: openAir(), Regions: []RegionInput{rectRegion("crypt", 0, 0, 12, 12)}},
		Members: []MemberInput{
			{ID: "alice", Kind: KindPlayer, Position: spatial.Position{X: 2, Y: 2}},
			monster("goblin", 3, 2, table),
		},
		Endings: []EndingInput{{Key: "called", Trigger: TriggerExternal{}}},
		Capabilities: Capabilities{
			Sight: everyoneSeesTheWholeMap{}, Equipment: UnobservedEquipment{}, Conditions: UnobservedEquipment{},
			Sheets:        sheetFacts{"alice": {SpeedFeet: 30}, "goblin": {SpeedFeet: 30, Actions: []ActionView{club}}},
			Participation: everyoneStanding{}, Initiative: orderAsGiven{}, Driver: BehaviorDriver{}, Roller: wakeRollsOne{},
			Actors: Actors{Striker: passStriker{}, Mover: quietMover{}, Announcer: quietAnnouncer{}},
		},
	})
	require.NoError(t, err)
	goblin := enc.members["goblin"]
	view, err := enc.buildMonsterView(goblin, TurnBudget{AttacksLeft: 1, MovementFeet: 30}, 0, ClockTurn)
	require.NoError(t, err)
	require.True(t, factsFromView(view).EnemyInReach, "positive first: the enemy is in reach, so the row can be picked")
	cellBefore, err := enc.cellOf(goblin)
	require.NoError(t, err)
	before, err := enc.ReadRecord(&ReadRecordInput{})
	require.NoError(t, err)

	got, err := enc.landMoment(goblin, worldMoment(beatTime, tickEv{Round: 0}, 0, ""), factsFromView(view), view.Temper, enc.roller, true)
	require.NoError(t, err)

	require.NotNil(t, got.pick, "the door hands back what he picked")
	require.NotNil(t, got.pick.Answer.Attack)
	cellAfter, err := enc.cellOf(goblin)
	require.NoError(t, err)
	require.Equal(t, cellBefore, cellAfter, "nothing was carried out")
	after, err := enc.ReadRecord(&ReadRecordInput{})
	require.NoError(t, err)
	require.Len(t, after.Entries, len(before.Entries), "no pick beat, no act, no strike was written: the world carries the pick out, not the door")
	require.Empty(t, enc.CurrentAct())
}

func TestLandOnAnObserveOnlyBeatPicksNothing(t *testing.T) {
	enc, driver := earsHall(t, listener("guard", 4, 1, postedRecipe(t)))
	require.NoError(t, enc.makeSound(noiseAttack, "alice", 0))
	require.Len(t, enc.landed, 1)
	guard := enc.members["guard"]
	ev, err := enc.evFor("guard", guard, enc.landed[0])
	require.NoError(t, err)
	require.Equal(t, "posted", stateOf(enc, "guard"))

	got, err := enc.landMoment(guard, worldMoment(beatHeard, ev, 0, ""), Facts{}, behavior.Temper{}, nil, false)
	require.NoError(t, err)

	require.Equal(t, "alert", stateOf(enc, "guard"), "positive first: the beat stepped his machine")
	require.NotEmpty(t, got.steps)
	require.Nil(t, got.pick, "an observe-only beat never picks")
	require.Empty(t, driver.asked, "and asks no driver")
}

// An observe-only landing whose step would PICK is refused before anything
// commits: the door does not pick for a sender that did not ask to. (Only
// time, turn, seen, barred and approached may pick at all.)
func TestLandOnAnObserveOnlyBeatRefusesAStepThatWouldPick(t *testing.T) {
	picking := recipe(t, "posted", map[string]machine.State{
		"posted": {Transitions: []machine.Transition{
			{On: beatTime, To: "alert", Reason: "time passed", Do: []machine.Act{{Pick: string(AnswerTime)}}},
		}},
		"alert": {},
	})
	enc, driver := earsHall(t, listener("guard", 4, 1, picking))
	guard := enc.members["guard"]

	_, err := enc.landMoment(guard, worldMoment(beatTime, tickEv{Round: 0}, 0, ""), Facts{}, behavior.Temper{}, nil, false)

	require.ErrorIs(t, err, behavior.ErrSelectionRequired)
	require.Equal(t, "posted", stateOf(enc, "guard"), "nothing committed")
	require.Empty(t, driver.asked)
}
