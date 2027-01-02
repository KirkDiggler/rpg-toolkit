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

// stand_test.go pins Kirk's ruling 26a (rpg-project#1949): one named answer
// the encounter accepts from any creature's turn, "this creature stands, and
// here is why" — a sentence for the table and a diagnostic for the host —
// and a real fault still fails the verb.
//
// One hall, alice at its west end and the goblin three cells east, in a
// fight, the goblin after her, so alice's EndTurn drives the goblin's turn.

type StandSuite struct {
	suite.Suite
}

func TestStandSuite(t *testing.T) { suite.Run(t, new(StandSuite)) }

// standWhy is what the table reads of a turn that could not be worked out.
const standWhy = "it stands, unable to work out what to do"

// standCause is the cause that stand names.
const standCause = "encounter:turn:unworkable"

// untranslatable is the TableDriver handed a table whose entry it cannot
// carry out under `time` — a blob past every door's validation, which is how
// a table that compiles and cannot translate reaches the driver.
type untranslatable struct{ encounter.TableDriver }

func (d untranslatable) Act(view encounter.MonsterView) (encounter.Decision, error) {
	view.Table = encounter.Table{encounter.AnswerTime: {{Weight: 1, Flee: true}}}

	return d.TableDriver.Act(view)
}

// faultyDriver is a driver whose store cannot be read.
type faultyDriver struct{ err error }

func (d faultyDriver) Act(encounter.MonsterView) (encounter.Decision, error) {
	return encounter.Decision{}, d.err
}

func (s *StandSuite) hall(driver encounter.Driver) *encounter.Encounter {
	s.T().Helper()
	enc, err := encounter.NewEncounter(&encounter.SetupInput{
		Field: encounter.FieldInput{
			Canvas:  openAir(),
			Regions: []encounter.RegionInput{rectRegion("hall", 0, 0, 10, 1)},
		},
		Members: []encounter.MemberInput{
			{ID: alice, Kind: encounter.KindPlayer, Position: spatial.Position{X: 0}},
			{ID: goblin, Kind: encounter.KindMonster, Position: spatial.Position{X: 3}},
		},
		Endings: []encounter.EndingInput{{Key: "withdrawn", Trigger: encounter.TriggerExternal{}}},
		Capabilities: encounter.Capabilities{
			Sight:         everyoneSeesTheWholeMap{},
			Equipment:     encounter.UnobservedEquipment{},
			HeldStatuses:  encounter.UnobservedEquipment{},
			Sheets:        sheetFacts{alice: {SpeedFeet: 30}, goblin: goblinSheet()},
			Participation: everyoneStanding{},
			Initiative:    arrivalOrder{},
			Driver:        driver,
			Roller:        rollsLowest{},
			Actors:        plainActors(&swingRecorder{}),
		},
	})
	s.Require().NoError(err)

	return enc
}

// told is every beat of a kind alice's story carries naming the goblin.
func (s *StandSuite) told(enc *encounter.Encounter, kind string) []map[string]any {
	s.T().Helper()
	story, err := enc.Story(&encounter.StoryInput{Audience: alice})
	s.Require().NoError(err)
	var out []map[string]any
	for _, entry := range story {
		var beat map[string]any
		s.Require().NoError(json.Unmarshal(entry.Payload, &beat))
		if beat["beat"] == kind && (beat["member"] == string(goblin) || beat["creature"] == string(goblin) || beat["actor"] == string(goblin)) {
			out = append(out, beat)
		}
	}

	return out
}

// diagnostics is every host diagnostic the record holds, with its audience.
func (s *StandSuite) diagnostics(enc *encounter.Encounter) []map[string]any {
	s.T().Helper()
	read, err := enc.ReadRecord(&encounter.ReadRecordInput{})
	s.Require().NoError(err)
	var out []map[string]any
	for _, entry := range read.Entries {
		if entry.Tags["tag"] != encounter.BeatStandDiagnostic {
			continue
		}
		s.Empty(entry.Audience, "the host's diagnostic is told to nobody at the table")
		var beat map[string]any
		s.Require().NoError(json.Unmarshal(entry.Payload, &beat))
		out = append(out, beat)
	}

	return out
}

// A table that cannot translate its answer stands the creature: the turn
// ends, the table reads a plain sentence, and the host's diagnostic names the
// monster and the table entry. Again next round: no wedge, and not silent.
func (s *StandSuite) TestATableThatCannotTranslateStandsTheCreatureTold() {
	enc := s.hall(untranslatable{encounter.TableDriver{Roller: rollsLowest{}}})

	for round := 1; round <= 2; round++ {
		out, err := enc.EndTurn(&encounter.EndTurnInput{Member: alice})
		s.Require().NoError(err, "round %d: the fight goes on", round)
		s.Equal(alice, out.Next, "round %d: back to alice", round)

		stayed := s.told(enc, encounter.BeatStayed)
		s.Require().Len(stayed, round, "told each turn")
		s.Equal(map[string]any{
			"beat": encounter.BeatStayed, "member": string(goblin), "cause": standCause, "why": standWhy,
		}, stayed[round-1], "a plain sentence: no ids, no field names, no coordinates")
		s.Empty(s.told(enc, encounter.BeatAnswered), "the entry that could not be carried out is not told as answered")

		diags := s.diagnostics(enc)
		s.Require().Len(diags, round, "the host is told each turn")
		s.Equal(encounter.BeatStandDiagnostic, diags[round-1]["beat"])
		s.Equal(string(goblin), diags[round-1]["member"])
		s.Equal(standCause, diags[round-1]["cause"])
		s.Equal(`table driver "goblin": its "time" table, entry 0: "flee" under `+"`time`"+` cannot be carried out`,
			diags[round-1]["diagnostic"], "names the monster and the table entry")
	}
	s.Empty(s.told(enc, encounter.BeatStandDiagnostic), "the table never reads the host's diagnostic")
}

// A REAL FAULT STILL FAILS THE VERB: a store that cannot be read, or a table
// driver with no dice, is not a stand.
func (s *StandSuite) TestAFaultStillFailsTheVerb() {
	s.Run("a store that cannot be read", func() {
		fault := errors.New("the store could not be read")
		enc := s.hall(faultyDriver{err: fault})

		_, err := enc.EndTurn(&encounter.EndTurnInput{Member: alice})

		s.Require().ErrorIs(err, fault)
		s.Empty(s.diagnostics(enc))
	})

	s.Run("a table driver with no dice", func() {
		enc := s.hall(untranslatable{encounter.TableDriver{}})

		_, err := enc.EndTurn(&encounter.EndTurnInput{Member: alice})

		s.Require().Error(err)
		s.Empty(s.diagnostics(enc))
	})
}

// A STAND THE TABLE CANNOT BE TOLD is malformed: a diagnostic with no cause,
// or with no sentence for the table, aborts the verb rather than standing a
// creature in silence.
func (s *StandSuite) TestAStandTheTableCannotBeToldIsMalformed() {
	cause := core.Ref{Module: "test", Type: "turn", ID: "stuck"}
	for name, pass := range map[string]encounter.Pass{
		"no cause":    {Why: standWhy, Diagnostic: "stuck"},
		"no sentence": {Cause: cause, Diagnostic: "stuck"},
	} {
		s.Run(name, func() {
			enc := s.hall(&scriptedDriver{intents: []encounter.TurnIntent{pass}})

			_, err := enc.EndTurn(&encounter.EndTurnInput{Member: alice})

			s.Require().ErrorIs(err, encounter.ErrNoCause)
		})
	}
}

// ANY DRIVER CAN RETURN THE STAND: a Pass that names its cause, its sentence
// and its diagnostic is told to the table and to the host, as the encounter's
// own drivers' stands are.
func (s *StandSuite) TestAnyDriverCanStandItsCreatureWithADiagnostic() {
	cause := core.Ref{Module: "test", Type: "turn", ID: "stuck"}
	enc := s.hall(&scriptedDriver{intents: []encounter.TurnIntent{
		encounter.Pass{Cause: cause, Why: "it stands, held by a compulsion it cannot follow", Diagnostic: "the hole was never filled"},
	}})

	_, err := enc.EndTurn(&encounter.EndTurnInput{Member: alice})

	s.Require().NoError(err)
	stayed := s.told(enc, encounter.BeatStayed)
	s.Require().Len(stayed, 1)
	s.Equal("it stands, held by a compulsion it cannot follow", stayed[0]["why"])
	diags := s.diagnostics(enc)
	s.Require().Len(diags, 1)
	s.Equal(map[string]any{
		"beat": encounter.BeatStandDiagnostic, "member": string(goblin), "cause": cause.String(),
		"diagnostic": "the hole was never filled",
	}, diags[0])
}
