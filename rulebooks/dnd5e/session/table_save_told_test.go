// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"encoding/json"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// table_save_told_test.go is who is told what a drink was (rpg-project#1647):
// the public `saved` step (seat, move, total), the working told to the saver
// alone (`save_working`; record only for a guard), and a refused status told to
// no one (`status_refused`, record only). Each is read through every channel a
// member can read: the live acts a commit publishes, the acts read back, the
// member's own story, the record read, and the table reads.

// toldSteps is every table step of one kind a member was told, by channel.
type toldSteps struct {
	live, acts, story, record []tableplay.Step
}

func (t toldSteps) all() [][]tableplay.Step {
	return [][]tableplay.Step{t.live, t.acts, t.story, t.record}
}

// channelsOf reads the steps of one kind a member can read, through each channel.
func channelsOf(t *testing.T, s *tableScene, member string, kind tableplay.StepKind) toldSteps {
	t.Helper()
	var out toldSteps
	for _, act := range s.live.of(member) {
		if body, ok := act.Body.(session.TableStepAct); ok && body.Step.Kind == kind {
			out.live = append(out.live, body.Step)
		}
	}
	out.acts = stepsOfKind(tableActs(t, s.mgr, member), kind)
	for _, beat := range storyBeats(t, s.mgr, "sess", member) {
		if beat.Beat != encounter.BeatTableStep {
			continue
		}
		var body struct {
			Data tableplay.Step `json:"data"`
		}
		raw, err := json.Marshal(beat.Fields)
		require.NoError(t, err)
		require.NoError(t, json.Unmarshal(raw, &body))
		if body.Data.Kind == kind {
			out.story = append(out.story, body.Data)
		}
	}
	for _, event := range tableEvents(t, s) {
		if event.kind == kind && slices.Contains(event.event.Audience, member) {
			body, err := session.TableStepOfRecord(event.event.Fields)
			require.NoError(t, err)
			out.record = append(out.record, body.Step)
		}
	}

	return out
}

// everyChannelHolds says each channel of a member's reads holds exactly n steps of a kind.
func everyChannelHolds(t *testing.T, told toldSteps, n int, why string) {
	t.Helper()
	for i, channel := range []string{"live acts", "acts read back", "story", "record"} {
		require.Len(t, told.all()[i], n, "%s: %s", channel, why)
	}
}

func TestTheSavedStepIsPublicWithItsTotalAndNoWorking(t *testing.T) {
	s := newContestScene(t)
	_, err := s.drink("alice", 14)
	require.NoError(t, err)

	mine := channelsOf(t, s, "alice", tableplay.StepSaved)
	everyChannelHolds(t, mine, 1, "positive first: the saver is told her save")
	total := mine.acts[0].Total
	require.Positive(t, total)
	require.Equal(t, "alice", mine.acts[0].Seat)
	require.Equal(t, contestMove, mine.acts[0].Move)

	for _, other := range []string{"bob", "carol"} {
		told := channelsOf(t, s, other, tableplay.StepSaved)
		everyChannelHolds(t, told, 1, other+" (another seat, and a bystander) is told the save")
		for _, channel := range told.all() {
			require.Equal(t, total, channel[0].Total, "the same total the saver was told")
			require.Equal(t, "alice", channel[0].Seat)
			require.Empty(t, channel[0].Roll, "and not the working: a sheet's modifiers are no one else's")
		}
	}
}

func TestTheWorkingIsTheSaversAlone(t *testing.T) {
	s := newContestScene(t)
	_, err := s.drink("alice", 14)
	require.NoError(t, err)

	mine := channelsOf(t, s, "alice", tableplay.StepSaveWorking)
	everyChannelHolds(t, mine, 1, "positive first: the saver is told her working")
	working := string(mine.acts[0].Roll)
	require.NotEmpty(t, working)

	for _, other := range []string{"bob", "carol"} {
		everyChannelHolds(t, channelsOf(t, s, other, tableplay.StepSaveWorking), 0, other+" is told no working")
	}

	// And no read of the table shows it: not another seat's view, not the view
	// of the table, not the sitting the run saved.
	for _, other := range []string{"bob", "carol"} {
		tables, err := s.mgr.Tables(context.Background(), &session.TablesInput{Session: "sess", Member: other})
		require.NoError(t, err)
		raw, err := json.Marshal(tables)
		require.NoError(t, err)
		require.NotContains(t, string(raw), working, other+"'s table read")
		raw, err = json.Marshal(tableActs(t, s.mgr, other))
		require.NoError(t, err)
		require.NotContains(t, string(raw), working, other+"'s acts")
	}
	saved, err := json.Marshal(s.sitting())
	require.NoError(t, err)
	require.NotContains(t, string(saved), working, "the saved sitting holds no working")
}

func TestAGuardsWorkingIsInTheRecordOnly(t *testing.T) {
	s := newContestSceneWith(t, contestSeats{guards: true})
	_, err := s.drink("alice", 14, 3, 20)
	require.NoError(t, err)

	var guardsWorking []tableEvent
	for _, event := range tableEvents(t, s) {
		body, err := session.TableStepOfRecord(event.event.Fields)
		require.NoError(t, err)
		if event.kind == tableplay.StepSaveWorking && body.Step.Seat == "guard-1" {
			guardsWorking = append(guardsWorking, event)
		}
	}
	require.Len(t, guardsWorking, 1, "positive first: guard-1's working is in the record")
	require.Empty(t, guardsWorking[0].event.Audience, "told to no one")
	for _, member := range []string{"alice", "bob", "carol"} {
		for _, step := range channelsOf(t, s, member, tableplay.StepSaveWorking).acts {
			require.NotEqual(t, "guard-1", step.Seat, member+" is told a guard's working")
		}
		for _, step := range channelsOf(t, s, member, tableplay.StepSaveWorking).live {
			require.NotEqual(t, "guard-1", step.Seat, member+" is told a guard's working, live")
		}
	}
	saves := channelsOf(t, s, "carol", tableplay.StepSaved)
	require.NotEmpty(t, saves.acts, "while his save itself is public")
}

func TestAChangeTheHostCouldNotMakeIsTheRecordsAlone(t *testing.T) {
	s := newContestScene(t)
	// carol's sheet is read for the save BEFORE the die and by the give AFTER it: the
	// store blips at the die, so the give is the host's fault, and the table writes
	// status_refused.
	s.dice.onRoll = func() { s.chars.failOn = map[string]int{"carol": s.chars.asked["carol"] + 1} }
	_, err := s.drink("alice", 3)
	require.NoError(t, err, "a fault in a give does not fail the verb: the failed save stands")

	var recorded []tableEvent
	for _, event := range tableEvents(t, s) {
		if event.kind == tableplay.StepStatusRefused {
			recorded = append(recorded, event)
		}
	}
	require.Len(t, recorded, 1, "positive first: the record holds the step")
	require.Empty(t, recorded[0].event.Audience, "told to no one")
	for _, member := range []string{"alice", "bob", "carol"} {
		everyChannelHoldsNothing(t, s, member, tableplay.StepStatusRefused)
	}
}

func TestANothingAppliedStepIsTheRecordsAlone(t *testing.T) {
	s := newContestScene(t)
	_, err := speakAsOffered(context.Background(), s.mgr, &session.SpeakInput{
		Session: "sess", Member: "alice", Target: "guard-1", OptionID: "drink-me",
	})
	require.NoError(t, err)
	_, err = s.drink("alice", 3)
	require.NoError(t, err)

	var recorded []tableEvent
	for _, event := range tableEvents(t, s) {
		if event.kind == tableplay.StepNothingApplied {
			recorded = append(recorded, event)
		}
	}
	require.Len(t, recorded, 1, "positive first: the record holds the step")
	require.Empty(t, recorded[0].event.Audience, "told to no one")
	for _, member := range []string{"alice", "bob", "carol"} {
		everyChannelHoldsNothing(t, s, member, tableplay.StepNothingApplied)
	}
}

// everyChannelHoldsNothing says no read of a member's holds a step of the kind.
func everyChannelHoldsNothing(t *testing.T, s *tableScene, member string, kind tableplay.StepKind) {
	t.Helper()
	everyChannelHolds(t, channelsOf(t, s, member, kind), 0, member+" is told no "+string(kind))
}
