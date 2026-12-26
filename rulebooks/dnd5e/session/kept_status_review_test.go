// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/mind/machine"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/saves"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

const keptWithHealAndWords = `{"name":"Held","kept_by":"giver","changes":[{"advantage":"saves"}],"maintenance":[{"ends_on":"damaged"}],` +
	`"when_given":[{"heal":2},"fade_out",{"words":"Take heart."},"fade_in"],"again":"refused"}`

func (s keptRun) writes() [3]int {
	return [3]int{s.characters.saves, s.sessions.saves, s.encounters.saves}
}

func (s keptRun) words(t *testing.T, who string) []string {
	t.Helper()
	var words []string
	for _, b := range beatsNamed(storyBeats(t, s.mgr, "sess", who), encounter.BeatShown) {
		if text, ok := b.Fields["words"].(string); ok && text != "" {
			words = append(words, text)
		}
	}
	return words
}

func deadKeptReceiver(s keptRun) {
	s.characters.byID["bob"].HitPoints = 0
	s.characters.byID["bob"].DeathSaveState = &saves.DeathSaveState{Dead: true, Failures: 3}
}

func TestKeptReviewLineRefusalKeepsNothing(t *testing.T) {
	withHound := func(sc *scene) { sc.Monsters = append(sc.Monsters, partyKitchen().Monsters[1]) }
	t.Run("complete cast control", func(t *testing.T) {
		s := launchKeptRun(t, keptWithHealAndWords, "party_in_sight", 2, withHound)
		require.NoError(t, s.speak())
		s.readers(t, []string{"alice", "bob"}, []string{"alice", "bob"}, nil)
		require.Len(t, s.encounters.byID["sess"].Lapses, 1)
		require.Equal(t, []string{"Take heart."}, s.words(t, "alice"))
	})
	for _, tc := range []struct {
		name   string
		setup  func(keptRun)
		reason string
	}{
		{"sheetless receiver", func(s keptRun) { dropNPCSheet(t, s.sessions.byID["sess"], "zz-hound") }, `"zz-hound": member has no stored sheet`},
		{"sheetless giver", func(s keptRun) { dropNPCSheet(t, s.sessions.byID["sess"], "cook") }, `"cook": member has no stored sheet`},
		{"unhealable Bob", deadKeptReceiver, `to "bob": resolution: invalid action definition: target cannot receive healing`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := launchKeptRun(t, keptWithHealAndWords, "party_in_sight", 2, withHound)
			tc.setup(s)
			before := s.writes()
			seq := s.encounters.byID["sess"].Log.NextSeq
			err := s.speak()
			require.ErrorContains(t, err, tc.reason)
			if tc.name == "unhealable Bob" {
				require.NotContains(t, err.Error(), `status "held" for "alice"`, "a refused party giving does not blame the first receiver")
			}
			require.Equal(t, before, s.writes())
			require.Equal(t, seq, s.encounters.byID["sess"].Log.NextSeq, "not even the line was saved")
			require.Empty(t, s.encounters.byID["sess"].Lapses)
			require.Zero(t, s.held(t, "alice"))
			require.Zero(t, s.held(t, "bob"))
		})
	}
}

func TestKeptReviewDueRefusalLetsTheLineLand(t *testing.T) {
	play := func(unhealable bool) keptRun {
		s := launchKeptRun(t, keptWithHealAndWords, "party_in_sight", 2, func(sc *scene) {
			cook := &sc.Monsters[0]
			party := cook.Options[0].Grants[0].Consequence.ApplyStatus
			cook.Options[0].Grants[0].Consequence = encounter.Consequence{Recognize: &encounter.Recognition{
				Topic: "ready", Holder: encounter.RecognitionSpokenTo, About: encounter.RecognitionSpeaker,
			}}
			cook.Behaviors = ordinaryBehavior(fixtureCombatTable())
			cook.Behaviors.Instances[0].Instance.Recipe.States = map[string]machine.State{
				"ready": {Transitions: []machine.Transition{{On: "topic:ready", To: "giving"}}}, "giving": {},
			}
			cook.Outcomes = map[string][]encounter.Consequence{"giving": {{ApplyStatus: party}}}
		})
		if unhealable {
			deadKeptReceiver(s)
		}
		require.NoError(t, s.speak(), "a state's refusal does not refuse the verb")
		require.Equal(t, "giving", keeperCookState(t, s), "the cook did enter the state")
		require.NotEmpty(t, beatsNamed(storyBeats(t, s.mgr, "sess", "alice"), encounter.BeatSpeech))
		return s
	}
	t.Run("healable control", func(t *testing.T) {
		s := play(false)
		s.readers(t, []string{"alice", "bob"}, []string{"alice", "bob"}, nil)
		require.Len(t, s.encounters.byID["sess"].Lapses, 1)
	})
	s := play(true)
	s.readers(t, nil, nil, nil)
	s.endedReaders(t, nil, nil, nil)
	for _, who := range []string{"alice", "bob", "carol"} {
		require.Empty(t, s.words(t, who), who)
	}
	require.Empty(t, s.encounters.byID["sess"].Lapses)
	require.Empty(t, s.keeperLinks(t, "cook"))
}

func TestKeptReviewIgnoredPeopleDoNotNeedRoomOrRepeatPieces(t *testing.T) {
	block := strings.Replace(keptWithHealAndWords, `"fade_in"`, `"relocate","fade_in"`, 1)
	s := launchKeptRun(t, block, "party_in_sight", 0, repeatHall, func(sc *scene) {
		// The place is the giving's (rpg-project#1932): the pocket.
		sc.Monsters[0].Options[0].Grants[0].Consequence.ApplyStatus.With = map[string]any{"place": "pocket"}
		sc.Field.Regions[0].Cells = slices.DeleteFunc(sc.Field.Regions[0].Cells, func(cell spatial.Position) bool {
			return cell.X == 0 && cell.Y < 2
		})
		sc.Field.Regions = append(sc.Field.Regions, rectRegion("pocket", 0, 0, 1, 2))
	})
	for _, who := range []string{"alice", "bob", "carol"} {
		s.characters.byID[who].HitPoints = 12
	}
	require.NoError(t, s.speak())
	s.readers(t, []string{"alice", "bob"}, []string{"alice", "bob"}, []string{"bob"})
	world, err := s.mgr.LoadWorldForTest(context.Background(), "sess")
	require.NoError(t, err)
	_, err = world.FreeCellsIn("pocket", 1)
	require.Error(t, err, "the first giving filled the destination")
	for _, who := range []string{"alice", "bob"} {
		require.Equal(t, 14, s.characters.byID[who].HitPoints)
		require.Equal(t, []string{"Take heart."}, s.words(t, who))
	}
	require.NoError(t, s.speak(), "AlreadyHeld does not count against the full room")
	s.move(t, "carol", hexCell(5, 3), hexCell(5, 2), hexCell(5, 1))
	before := lastSeq(storyBeats(t, s.mgr, "sess", "alice"))
	require.NoError(t, s.speak(), "NotGivenGivingStands does not count against the full room")
	require.NotEmpty(t, beatsNamed(storyBeatsAfter(t, s.mgr, "sess", "alice", before), encounter.BeatSpeech))
	s.readers(t, []string{"alice", "bob"}, []string{"alice", "bob"}, []string{"bob"})
	for _, who := range []string{"alice", "bob"} {
		require.Equal(t, 14, s.characters.byID[who].HitPoints)
		require.Equal(t, []string{"Take heart."}, s.words(t, who))
	}
	require.Equal(t, 12, s.characters.byID["carol"].HitPoints)
	require.Empty(t, s.words(t, "carol"))
	s.endedReaders(t, nil, nil, nil)
}

func TestKeptReviewUncountedRestartClearsTheTimer(t *testing.T) {
	s := launchKeptRun(t, strings.Replace(keptDamaged, "refused", "starts over", 1), "party_in_sight", 2, func(sc *scene) {
		cook := &sc.Monsters[0]
		line := cook.Options[0]
		grant := *line.Grants[0].Consequence.ApplyStatus
		grant.Until = nil
		line.ID, line.Grants = "hold-long", []encounter.RowGrant{{Row: 0, Consequence: encounter.Consequence{ApplyStatus: &grant}}}
		cook.Options = append(cook.Options, line)
	})
	require.NoError(t, s.speak())
	require.Len(t, s.encounters.byID["sess"].Lapses, 1)
	require.NoError(t, s.wait())
	_, err := s.mgr.Speak(context.Background(), &session.SpeakInput{Session: "sess", Member: "alice", Target: "cook", OptionID: "hold-long"})
	require.NoError(t, err)
	require.Empty(t, s.encounters.byID["sess"].Lapses)
	for range 2 {
		require.NoError(t, s.wait())
	}
	want := []string{"alice", "bob", "alice: starts over", "bob: starts over"}
	s.readers(t, want, want, nil)
	s.endedReaders(t, nil, nil, nil)
	require.Equal(t, 1, s.held(t, "alice"))
	require.Equal(t, 1, s.held(t, "bob"))
}

func TestKeptReviewUsedThingKeepsMemberIDAndExpires(t *testing.T) {
	s := newStatusScene(t, session.Pass{}, []string{"    name: Bull's strength\n", "    name: Bull's strength\n    kept_by: giver\n"}, fighter("alice", 40))
	s.givenBy("alice", "give-quick-tonic")
	require.Zero(t, s.holds("alice", bullsName))
	rows := s.rowsNamed("alice", quickTonicRow)
	require.Len(t, rows, 1)
	s.activate("alice", rows[0].ID)
	require.Equal(t, 1, s.holds("alice", bullsName))
	timers := s.encs.byID["sess"].Lapses
	require.Len(t, timers, 1)
	require.Equal(t, "status:sess:bulls-strength:alice:alice", timers[0].Application, "the link names its giver (the giver-named link ruling)")
	require.Equal(t, encounter.MemberID("alice"), timers[0].Member)
	require.Equal(t, []given{{Holder: "alice", Name: bullsName}}, s.toldGiven("alice"))
	s.wait("alice")
	require.Equal(t, 1, s.holds("alice", bullsName))
	s.wait("alice")
	require.Zero(t, s.holds("alice", bullsName))
	require.Empty(t, s.encs.byID["sess"].Lapses)
	require.Len(t, s.lifted("alice", "alice", bullsName), 1)
}
