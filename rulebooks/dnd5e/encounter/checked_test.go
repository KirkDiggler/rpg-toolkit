// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter_test

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// The checked beat (rpg-project#2028): a check an activation made, told as its
// own beat in the activation's train. Every test here enters at ONE door,
// [encounter.Encounter.RecordActivation], and reads what each member was told
// through [encounter.Encounter.Story] — the read a client's view is built from.
//
// The cast is one hide:
//
//   - checkRin hides. Her sight reaches three cells.
//   - checkWatcherNear stands two cells from her: she sees it, it sees her.
//   - checkWatcherFar stands seven cells off in the open: it sees her, she
//     cannot see it.
//   - checkAlly is her ally at her side.
//
// The watchers are a static neutral faction, so nobody's first light forms a
// fight and every beat lands on the world clock.
const (
	checkRin         encounter.MemberID = "rin"
	checkAlly        encounter.MemberID = "ally"
	checkWatcherNear encounter.MemberID = "watcher-near"
	checkWatcherFar  encounter.MemberID = "watcher-far"

	checkWatch encounter.FactionID = "watch"
)

var checkHide = encounter.ActivationIdentity{Ref: "dnd5e:features:cunning_action_hide", Name: "Cunning Action: Hide"}

type CheckedBeatSuite struct {
	suite.Suite
}

func TestCheckedBeatSuite(t *testing.T) {
	suite.Run(t, new(CheckedBeatSuite))
}

func (s *CheckedBeatSuite) scene() *encounter.Encounter {
	enc, err := encounter.NewEncounter(&encounter.SetupInput{
		Retention: encounter.RetentionUnbounded,
		Field: encounter.FieldInput{
			Canvas:   encounter.CanvasInput{Void: encounter.VoidIsOpaque(), Orientation: encounter.HexesArePointyTop()},
			Regions:  []encounter.RegionInput{rectRegion("checked-yard", 0, 0, 14, 14)},
			Factions: []encounter.FactionInput{{ID: checkWatch, Mind: core.EntityID(checkWatcherNear)}},
			Dispositions: []encounter.DispositionInput{{
				Between: [2]encounter.FactionID{checkWatch, encounter.FactionParty},
				Stance:  encounter.StanceNeutral,
			}},
		},
		Members: []encounter.MemberInput{
			{ID: checkRin, Kind: encounter.KindPlayer, Position: spatial.Position{X: 6, Y: 2}},
			{ID: checkAlly, Kind: encounter.KindPlayer, Position: spatial.Position{X: 5, Y: 2}},
			{ID: checkWatcherNear, Kind: encounter.KindMonster, Faction: checkWatch, Position: spatial.Position{X: 8, Y: 2}},
			{ID: checkWatcherFar, Kind: encounter.KindMonster, Faction: checkWatch, Position: spatial.Position{X: 6, Y: 9}},
		},
		Endings: []encounter.EndingInput{{Key: "withdrawn", Trigger: encounter.TriggerExternal{}}},
		Capabilities: encounter.Capabilities{
			Sight:         sightRanges{checkRin: 3},
			Equipment:     encounter.UnobservedEquipment{},
			HeldStatuses:  encounter.UnobservedEquipment{},
			Sheets:        zeroSheets{},
			Participation: everyoneStanding{},
			Initiative:    orderAsGiven{},
			Driver:        passDriver{},
			Actors: encounter.Actors{
				Striker:   passStriker{},
				Mover:     quietMover{},
				Announcer: quietAnnouncer{},
			},
		},
	})
	s.Require().NoError(err)
	return enc
}

// checkCalculation is a Stealth roll's sourced arithmetic: the d20 as thrown
// plus the rest of the total as one skill modifier.
func checkCalculation(roll, total int) *encounter.RollCalculation {
	modifier := total - roll
	return &encounter.RollCalculation{
		Components: []encounter.RollComponent{
			{
				Source: encounter.RollSource{Ref: checkHide.Ref, Name: checkHide.Name, SourceID: string(checkRin)},
				Dice: &encounter.DiceTrace{Notation: "1d20", DieSize: 20,
					OriginalRolls: []int{roll}, FinalRolls: []int{roll}, Subtotal: roll},
			},
			{
				Source:   encounter.RollSource{Ref: "dnd5e:skills:stealth", Name: "Stealth"},
				Modifier: &modifier,
			},
		},
		Total: total,
	}
}

// hideCheck is Rin's Stealth against both watchers' passive Perception.
func hideCheck(roll, total int, nearBeaten, farBeaten, passed bool) *encounter.ActivationCheck {
	return &encounter.ActivationCheck{
		Checker: checkRin, Skill: "stealth", ToldTo: encounter.CheckToldChecker,
		Roll: roll, Total: total, Calculation: checkCalculation(roll, total),
		Verdicts: []encounter.CheckVerdict{
			{Watcher: checkWatcherNear, DC: 13, Beaten: nearBeaten},
			{Watcher: checkWatcherFar, DC: 12, Beaten: farBeaten},
		},
		Passed: passed,
	}
}

func hiddenGiven() encounter.ActivationResult {
	return encounter.ActivationResult{
		Kind:    encounter.ResultStatusGiven,
		Address: &encounter.StatusAddress{MemberID: checkRin, StatusKey: encounter.StatusKey{StatusRef: "dnd5e:conditions:hidden"}},
		Name:    "Hidden",
	}
}

func passedHide() *encounter.RecordActivationInput {
	return &encounter.RecordActivationInput{
		Actor: checkRin, Ability: checkHide,
		Check:   hideCheck(15, 19, true, true, true),
		Results: []encounter.ActivationResult{hiddenGiven()},
	}
}

func failedHide() *encounter.RecordActivationInput {
	check := hideCheck(5, 9, false, false, false)
	return &encounter.RecordActivationInput{Actor: checkRin, Ability: checkHide, Check: check}
}

// beatsTold reads the beat kind of every entry who was told among seqs, in
// order — a seq they were not told is simply absent.
func (s *CheckedBeatSuite) beatsTold(enc *encounter.Encounter, who encounter.MemberID, seqs []uint64) []string {
	story, err := enc.Story(&encounter.StoryInput{Audience: who})
	s.Require().NoError(err)
	want := make(map[uint64]bool, len(seqs))
	for _, seq := range seqs {
		want[seq] = true
	}
	var out []string
	for _, entry := range story {
		if !want[entry.Seq] {
			continue
		}
		var head struct {
			Beat string `json:"beat"`
		}
		s.Require().NoError(json.Unmarshal(entry.Payload, &head))
		out = append(out, head.Beat)
	}
	return out
}

// checkedPayload is the checked beat as who read it, decoded generically so a
// missing key reads as missing rather than as a zero.
func (s *CheckedBeatSuite) checkedPayload(enc *encounter.Encounter, who encounter.MemberID) map[string]any {
	story, err := enc.Story(&encounter.StoryInput{Audience: who})
	s.Require().NoError(err)
	for _, entry := range story {
		var body map[string]any
		s.Require().NoError(json.Unmarshal(entry.Payload, &body))
		if body["beat"] == encounter.BeatChecked {
			return body
		}
	}
	s.Require().Failf("no checked beat", "%s read no %q beat", who, encounter.BeatChecked)
	return nil
}

func (s *CheckedBeatSuite) storyLengths(enc *encounter.Encounter) map[encounter.MemberID]int {
	out := make(map[encounter.MemberID]int)
	for _, who := range []encounter.MemberID{checkRin, checkAlly, checkWatcherNear, checkWatcherFar} {
		story, err := enc.Story(&encounter.StoryInput{Audience: who})
		s.Require().NoError(err)
		out[who] = len(story)
	}
	return out
}

// TestACheckedBeatFollowsTheActivatedBeat: the hider reads the roll before
// what it caused — activated, checked, then the status it gave.
func (s *CheckedBeatSuite) TestACheckedBeatFollowsTheActivatedBeat() {
	enc := s.scene()

	out, err := enc.RecordActivation(passedHide())
	s.Require().NoError(err)

	s.Equal([]string{encounter.BeatActivated, encounter.BeatChecked, encounter.BeatActivationResult},
		s.beatsTold(enc, checkRin, out.Seqs))
}

// TestTheCheckedBeatIsToldToTheCheckerAlone: an ally and both watchers read
// the activation and the status it gave, never the number.
func (s *CheckedBeatSuite) TestTheCheckedBeatIsToldToTheCheckerAlone() {
	enc := s.scene()

	out, err := enc.RecordActivation(passedHide())
	s.Require().NoError(err)

	for _, who := range []encounter.MemberID{checkAlly, checkWatcherNear, checkWatcherFar} {
		s.Equal([]string{encounter.BeatActivated, encounter.BeatActivationResult}, s.beatsTold(enc, who, out.Seqs),
			"%s reads that she hid, not what she rolled", who)
	}
	body := s.checkedPayload(enc, checkRin)
	s.Equal("rin", body["checker"])
	s.Equal("stealth", body["skill"])
	s.EqualValues(15, body["roll"])
	s.EqualValues(19, body["total"])
	s.Equal(true, body["passed"])
	s.NotContains(body, "dc", "a check against watchers carries their verdicts, not one DC")
}

// TestAWatcherTheCheckerCannotSeeIsNotTold: the far watcher sees Rin, she
// cannot see it. Its verdict is not told to her at all: not its name, not
// its passive Perception (the verdict's DC), not even a bare entry, which
// would tell her how many creatures she cannot see judged her and where each
// falls in the rulebook's order. passed is everything she is owed of them;
// the record keeps the full verdicts for the host.
func (s *CheckedBeatSuite) TestAWatcherTheCheckerCannotSeeIsNotTold() {
	enc := s.scene()

	_, err := enc.RecordActivation(passedHide())
	s.Require().NoError(err)

	verdicts, ok := s.checkedPayload(enc, checkRin)["verdicts"].([]any)
	s.Require().True(ok, "the verdicts of watchers she sees are told")
	s.Equal([]any{map[string]any{"watcher": "watcher-near", "dc": float64(13), "beaten": true}}, verdicts,
		"a watcher she holds live is named with its DC, and one she cannot see is not told")
}

// TestWithNoWatcherSeenNoVerdictIsTold: a check whose only watcher she
// cannot see tells her no verdicts, only whether it passed.
func (s *CheckedBeatSuite) TestWithNoWatcherSeenNoVerdictIsTold() {
	enc := s.scene()
	in := failedHide()
	in.Check.Verdicts = in.Check.Verdicts[1:]

	_, err := enc.RecordActivation(in)
	s.Require().NoError(err)

	body := s.checkedPayload(enc, checkRin)
	s.NotContains(body, "verdicts", "no seen watcher, no verdict")
	s.Equal(false, body["passed"])
}

// TestAFailedCheckIsStillRecorded: a lost hide is still a roll she made.
// passed is false, nothing follows it, and everyone reads that she tried.
func (s *CheckedBeatSuite) TestAFailedCheckIsStillRecorded() {
	enc := s.scene()

	out, err := enc.RecordActivation(failedHide())
	s.Require().NoError(err)

	s.Equal([]string{encounter.BeatActivated, encounter.BeatChecked}, s.beatsTold(enc, checkRin, out.Seqs))
	s.Equal(false, s.checkedPayload(enc, checkRin)["passed"])
	for _, who := range []encounter.MemberID{checkAlly, checkWatcherNear, checkWatcherFar} {
		s.Equal([]string{encounter.BeatActivated}, s.beatsTold(enc, who, out.Seqs),
			"%s reads the attempt, and no hidden follows it", who)
	}
}

// TestPassedIsRecordedNotRecomputed: 14 against a DC of 15, ruled passed by
// the rulebook (a bonus the record carries elsewhere), is told as passed; and
// a verdict ruled beaten below its DC is told as beaten.
func (s *CheckedBeatSuite) TestPassedIsRecordedNotRecomputed() {
	enc := s.scene()
	in := &encounter.RecordActivationInput{
		Actor: checkRin, Ability: checkHide,
		Check: &encounter.ActivationCheck{
			Checker: checkRin, Skill: "stealth", ToldTo: encounter.CheckToldChecker,
			Roll: 10, Total: 14, Calculation: checkCalculation(10, 14),
			Verdicts: []encounter.CheckVerdict{{Watcher: checkWatcherNear, DC: 15, Beaten: true}},
			Passed:   true,
		},
	}

	_, err := enc.RecordActivation(in)
	s.Require().NoError(err)

	body := s.checkedPayload(enc, checkRin)
	s.Equal(true, body["passed"])
	s.Equal([]any{map[string]any{"watcher": "watcher-near", "dc": float64(15), "beaten": true}}, body["verdicts"])
}

// TestATableCheckIsToldToTheTable: a check whose use is open — Medicine at a
// dying ally's side — is told under the default policy, and carries its DC.
func (s *CheckedBeatSuite) TestATableCheckIsToldToTheTable() {
	enc := s.scene()
	in := &encounter.RecordActivationInput{
		Actor: checkRin, Target: checkAlly,
		Ability: encounter.ActivationIdentity{Ref: "dnd5e:actions:stabilize", Name: "Stabilize"},
		Check: &encounter.ActivationCheck{
			Checker: checkRin, Skill: "medicine", ToldTo: encounter.CheckToldTable,
			Roll: 12, Total: 14, Calculation: checkCalculation(12, 14), DC: 10, Passed: true,
		},
	}

	out, err := enc.RecordActivation(in)
	s.Require().NoError(err)

	for _, who := range []encounter.MemberID{checkRin, checkAlly, checkWatcherNear, checkWatcherFar} {
		s.Equal([]string{encounter.BeatActivated, encounter.BeatChecked}, s.beatsTold(enc, who, out.Seqs), "%s", who)
	}
	body := s.checkedPayload(enc, checkWatcherFar)
	s.EqualValues(10, body["dc"])
	s.NotContains(body, "verdicts")
}

// TestACheckThatDisagreesWithItsCalculationIsRefusedBeforeAnyAppend, and every
// other malformed check beside it: refused whole, and no member's story grows.
func (s *CheckedBeatSuite) TestACheckThatDisagreesWithItsCalculationIsRefusedBeforeAnyAppend() {
	cases := []struct {
		name  string
		edit  func(in *encounter.RecordActivationInput)
		cause error
	}{
		{"the total disagrees with its calculation", func(in *encounter.RecordActivationInput) { in.Check.Total = 20 }, encounter.ErrInvalidData},
		{"the roll disagrees with its d20", func(in *encounter.RecordActivationInput) { in.Check.Roll = 14 }, encounter.ErrInvalidData},
		{"no calculation", func(in *encounter.RecordActivationInput) { in.Check.Calculation = nil }, encounter.ErrInvalidData},
		{"no skill", func(in *encounter.RecordActivationInput) { in.Check.Skill = "" }, encounter.ErrInvalidData},
		{"no stated audience", func(in *encounter.RecordActivationInput) { in.Check.ToldTo = "" }, encounter.ErrInvalidData},
		{"an audience the encounter does not know", func(in *encounter.RecordActivationInput) { in.Check.ToldTo = "everyone" }, encounter.ErrInvalidData},
		{"a table check naming watchers", func(in *encounter.RecordActivationInput) { in.Check.ToldTo = encounter.CheckToldTable }, encounter.ErrInvalidData},
		{"both a DC and verdicts", func(in *encounter.RecordActivationInput) { in.Check.DC = 10 }, encounter.ErrInvalidData},
		{"neither a DC nor verdicts", func(in *encounter.RecordActivationInput) { in.Check.Verdicts = nil }, encounter.ErrInvalidData},
		{"a verdict with no DC", func(in *encounter.RecordActivationInput) { in.Check.Verdicts[0].DC = 0 }, encounter.ErrInvalidData},
		{"a watcher twice", func(in *encounter.RecordActivationInput) { in.Check.Verdicts[1].Watcher = checkWatcherNear }, encounter.ErrInvalidData},
		{"the checker as a watcher", func(in *encounter.RecordActivationInput) { in.Check.Verdicts[1].Watcher = checkRin }, encounter.ErrInvalidData},
		{"a checker who is not the actor", func(in *encounter.RecordActivationInput) { in.Check.Checker = checkAlly }, encounter.ErrInvalidData},
		{"no checker", func(in *encounter.RecordActivationInput) { in.Check.Checker = "" }, encounter.ErrNoMember},
		{"no watcher", func(in *encounter.RecordActivationInput) { in.Check.Verdicts[0].Watcher = "" }, encounter.ErrNoMember},
		{"a watcher who is not here", func(in *encounter.RecordActivationInput) { in.Check.Verdicts[0].Watcher = "nobody" }, encounter.ErrNotMember},
		{"a checker who is not here", func(in *encounter.RecordActivationInput) { in.Check.Checker = "nobody" }, encounter.ErrNotMember},
	}
	for _, tc := range cases {
		s.Run(tc.name, func() {
			enc := s.scene()
			before := s.storyLengths(enc)
			in := passedHide()
			tc.edit(in)

			_, err := enc.RecordActivation(in)

			s.Require().Error(err)
			s.True(errors.Is(err, tc.cause), "want %v, got %v", tc.cause, err)
			s.Equal(before, s.storyLengths(enc), "nothing was appended")
		})
	}
}
