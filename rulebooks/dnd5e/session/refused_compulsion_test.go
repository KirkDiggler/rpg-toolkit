// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"encoding/json"
	"errors"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// A compulsion resolution cannot carry out (ObeyOutput.Refused,
// rpg-toolkit#3328) stands the creature, told why in the world's words; the
// rules' own sentence (Diagnostic) rides the stand (encounter.Pass, Kirk's
// ruling 26a) into a record entry told to nobody (stand_diagnostic), which
// the session reads after the verb and logs for the host, once per stand,
// and nowhere a player reads. Before, the refusal failed the verb, and every verb that reached the
// creature's turn failed the same way: the fight wedged.

// stuck is a hand-built compulsion a giving never filled: its direction is
// still the hole "$direction" on the copy the creature holds.
func stuck() map[string]json.RawMessage {
	return map[string]json.RawMessage{"stuck": json.RawMessage(`{"title":"Stuck","again":"replace","effects":[
		{"on":["sheet"],"do":[{"kind":"compelled","by":"$giver","direction":"$direction","pace":"dash","cornered":"dodge"}]}]}`)}
}

// TestACompulsionThatCannotBeCarriedOutStandsToldWhyAndTheFightGoesOn: the
// skeleton holds stuck. Ending the bard's turn reaches the skeleton's and does
// not fail; the skeleton stands under stuck, the table reads the Told sentence
// with no hole in it, and the bard's turn comes round again, twice over. Each
// stand writes one stand_diagnostic entry told to nobody, no player's story
// or acts carry it, and the host's log names it exactly once per turn.
func (s *CommandTurnSuite) TestACompulsionThatCannotBeCarriedOutStandsToldWhyAndTheFightGoesOn() {
	session.WithRuleShapesForTest(s.T(), stuck())
	s.duel()
	before := s.where("skeleton")
	npcs := s.sessions.byID["sess"].NPCs
	for i := range npcs {
		if npcs[i].ID == "skeleton" {
			npcs[i].Statuses = append(npcs[i].Statuses, status.Data{ID: "stuck", With: map[string]any{
				status.GiverHole: "bard", "direction": "$direction",
			}})
		}
	}

	for round := 1; round <= 2; round++ {
		s.Require().NoError(s.endTurn("bard"), "round %d: the verb that reached the skeleton's turn does not fail", round)
		s.Equal("bard", s.turnOf("bard").Active, "round %d: the fight went on to the bard's next turn", round)
		s.Equal(round, strings.Count(s.logged.String(), `"msg":"creature stands"`),
			"round %d: the host is told once per stand, never twice", round)
	}

	s.Equal(before, s.where("skeleton"), "it stands")
	s.Empty(s.viewsOf("skeleton"), "its brain is not asked: the compulsion holds the turn")
	stayed := s.stayedBeats("skeleton")
	s.Require().Len(stayed, 2)
	s.Equal(status.RefOf("stuck").String(), stayed[0].Fields["cause"], "told under what holds it")
	s.Equal("it stands, held by a compulsion it cannot follow", stayed[0].Fields["why"])
	stays := s.staysTold("skeleton")
	s.Require().NotEmpty(stays)
	s.Equal("it stands, held by a compulsion it cannot follow", stays[0].Why)

	log := s.logged.String()
	s.NotContains(log, "compulsion refused", "the host is told once, from the record, not also directly")
	s.Contains(log, `its direction is still the hole \"$direction\"`, "in the rules' own words")
	s.Contains(log, `"member":"skeleton"`)
	s.Contains(log, `"cause":"`+status.RefOf("stuck").String()+`"`)

	record, err := s.mgr.Record(s.T().Context(), &session.RecordReadInput{Session: "sess"})
	s.Require().NoError(err)
	diagnostics := 0
	for _, e := range record.Events {
		if e.Beat == encounter.BeatStandDiagnostic {
			diagnostics++
			s.Empty(e.Audience, "told to nobody")
			s.Contains(string(e.Fields), "$direction", "the host's record holds the rules' sentence")
		}
	}
	s.Equal(2, diagnostics, "one entry per stand")
	for _, member := range []string{"bard", "skeleton"} {
		for _, beat := range storyBeats(s.T(), s.mgr, "sess", member) {
			s.NotContains(string(beat.Payload), "$", "no hole reaches %s's story", member)
			s.NotEqual(encounter.BeatStandDiagnostic, beat.Beat)
		}
	}
	for _, a := range s.stream.published {
		raw, err := json.Marshal(a.Body)
		s.Require().NoError(err)
		s.False(strings.Contains(string(raw), "$direction"), "no act carries the diagnostic: %s", raw)
	}
}

// TestATableThatCannotTranslateIsRefusedAtSessionsDoor pins where the
// encounter's own shape case (rpg-toolkit#3331) meets session: a stored
// canonical behaviour table holding a row no door lets in (flee under
// `time`) is refused when the world LOADS, before any turn is driven, so the
// encounter's stand for it never runs through session. It arrives only from a
// word the dialect gains without a translation, which no stored data can
// reach. A finding, not session's to change.
func (s *CommandTurnSuite) TestATableThatCannotTranslateIsRefusedAtSessionsDoor() {
	s.canonical = true
	s.policy = ordinaryBehavior(encounter.Table{encounter.AnswerTime: {{Weight: 1, Hold: true}}})
	defer func() { s.canonical, s.policy = false, nil }()
	s.duel()
	stored := s.encounters.byID["sess"]
	for i := range stored.Members {
		if stored.Members[i].ID == "skeleton" {
			s.Require().NotNil(stored.Members[i].Behaviors)
			stored.Members[i].Behaviors.Instances[0].Instance.Table = encounter.Table{encounter.AnswerTime: {{Weight: 1, Flee: true}}}
		}
	}

	_, err := s.mgr.Afford(s.T().Context(), &session.AffordInput{Session: "sess", Member: "bard"})

	s.Require().ErrorIs(err, session.ErrInvalidWorld, "the door refuses the row at load")
	s.Contains(err.Error(), "answer table cannot be rolled")
	s.NotContains(s.logged.String(), `"msg":"creature stands"`, "no turn was driven to stand")
}

// untranslatable is a host's brain whose answer cannot cross the seam: an
// attack naming an action string no MonsterView could have handed it. It
// would answer the same way every turn, by its content: the SHAPE case.
type untranslatable struct{}

func (untranslatable) Act(session.MonsterView) (session.TurnIntent, error) {
	return session.Attack{Target: "bard", Action: "not a ref"}, nil
}

// TestABrainWhoseAnswerCannotCrossTheSeamStandsTheMonsterForTwoRounds is the
// stand through session's doors (ruling 26a): the host's brain answers the
// skeleton's turn with an attack the seam cannot translate. Two rounds of the
// bard ending her turn each reach the skeleton's: neither verb fails, the
// skeleton stands told in plain words, the host's log names the bad answer
// once per stand, and no player reads it.
func (s *CommandTurnSuite) TestABrainWhoseAnswerCannotCrossTheSeamStandsTheMonsterForTwoRounds() {
	s.behind = untranslatable{}
	defer func() { s.behind = nil }()
	s.duel()
	before := s.where("skeleton")

	for round := 1; round <= 2; round++ {
		s.Require().NoError(s.endTurn("bard"), "round %d: the fight goes on", round)
		s.Equal("bard", s.turnOf("bard").Active, "round %d: back to the bard", round)
		s.Equal(round, strings.Count(s.logged.String(), `"msg":"creature stands"`), "round %d: told once per stand", round)
	}

	s.Equal(before, s.where("skeleton"), "it stands")
	stayed := s.stayedBeats("skeleton")
	s.Require().Len(stayed, 2)
	s.Equal("session:turn:unworkable", stayed[0].Fields["cause"])
	s.Equal("it stands, unable to work out what to do", stayed[0].Fields["why"])
	log := s.logged.String()
	s.Contains(log, `action \"not a ref\"`, "the host reads what the brain answered")
	s.Contains(log, `"member":"skeleton"`)
	for _, beat := range storyBeats(s.T(), s.mgr, "sess", "bard") {
		s.NotContains(string(beat.Payload), "not a ref", "no player reads the host's words")
	}
	for _, a := range s.stream.published {
		raw, err := json.Marshal(a.Body)
		s.Require().NoError(err)
		s.NotContains(string(raw), "not a ref", "no act carries the diagnostic")
	}
}

// faulty is a host's brain that cannot answer at all: its store is down, or it
// hands back nothing. Infrastructure, not content: the FAULT case.
type faulty struct{ err error }

func (f faulty) Act(session.MonsterView) (session.TurnIntent, error) { return nil, f.err }

// TestABrainThatFailsStillFailsTheVerb: an error from the host's brain, or an
// answer of a kind the seam was never taught (a nil intent lands there), is a
// fault and still fails the verb; nothing stands and nothing is logged as a
// stand.
func (s *CommandTurnSuite) TestABrainThatFailsStillFailsTheVerb() {
	down := errors.New("the brain's store could not be read")
	for name, brain := range map[string]session.TurnDriver{
		"an error":  faulty{err: down},
		"no answer": faulty{},
	} {
		s.Run(name, func() {
			s.behind = brain
			defer func() { s.behind = nil }()
			s.duel()

			err := s.endTurn("bard")

			s.Require().Error(err)
			if name == "an error" {
				s.Require().ErrorIs(err, down)
			} else {
				s.Require().ErrorIs(err, session.ErrBadTurnOutcome)
			}
			s.NotContains(s.logged.String(), `"msg":"creature stands"`)
		})
	}
}

// turnOf is whose turn it is, asked as member.
func (s *CommandTurnSuite) turnOf(member string) *session.TurnOutput {
	s.T().Helper()
	out, err := s.mgr.Turn(s.T().Context(), &session.TurnInput{Session: "sess", Member: member})
	s.Require().NoError(err)
	return out
}
