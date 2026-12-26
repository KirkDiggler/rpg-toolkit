// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// RoundsAndSavesScenesSuite tells, by the scene, how a status's time runs
// out: a status that ends at its holder's next turn start, from a site and
// from the rulebook, in and out of a fight; a status a thing gives for a
// count of rounds; and a status a saving throw ends, by the save's verdict.
// World time is the bench's: a round wrap counts every running count down.
type RoundsAndSavesScenesSuite struct {
	suite.Suite
}

func TestRoundsAndSavesScenesSuite(t *testing.T) { suite.Run(t, new(RoundsAndSavesScenesSuite)) }

// nextTurnStatuses are a site's next-turn status and the rulebook's.
var nextTurnStatuses = []string{"shaken", "dodging", "reckless_attack"}

// bench is a bench with the site's shaken, which ends at its holder's next
// turn start; the rulebook's statuses are there too.
func (s *RoundsAndSavesScenesSuite) bench() *compileStatusBench {
	return newCompileStatusBench(s.Require(), compileStatusAuthored{id: "shaken", doc: shaken})
}

func (s *RoundsAndSavesScenesSuite) TestGivenAfterTheHoldersTurnItSurvivesTheRoundWrap() {
	for _, id := range nextTurnStatuses {
		s.Run(id, func() {
			b := s.bench()
			b.fighting["Alice"] = true
			b.hear("Alice", status.TurnStart, nil, nil)
			b.hear("Alice", status.TurnEnd, nil, nil)
			b.give("Bob", "Alice", id)
			b.roundWraps(1)
			s.Equal([]string{id}, b.names("Alice"), "the round wraps before her next turn, and it holds")
			b.hear("Alice", status.TurnStart, nil, nil)
			s.Empty(b.names("Alice"), "her next turn ends it")
			s.Equal(status.ReasonNextTurn, b.whys("Alice")[id])
		})
	}
}

func (s *RoundsAndSavesScenesSuite) TestOutsideAFightItLapsesAfterARound() {
	for _, id := range nextTurnStatuses {
		s.Run(id, func() {
			b := s.bench()
			b.give("Alice", "Alice", id)
			s.Equal([]string{id}, b.names("Alice"))
			b.roundWraps(1)
			s.Empty(b.names("Alice"), "she takes no turn, so a world round lets it go")
			s.Equal(status.ReasonNextTurn, b.whys("Alice")[id])
		})
	}
}

func (s *RoundsAndSavesScenesSuite) TestHeldWhenItsFightEndsItLapsesAfterARound() {
	for _, id := range nextTurnStatuses {
		s.Run(id, func() {
			b := s.bench()
			b.fighting["Alice"] = true
			b.give("Bob", "Alice", id)
			b.fighting["Alice"] = false
			b.hear("Alice", status.FightEnd, nil, nil)
			s.Equal([]string{id}, b.names("Alice"), "the fight's end does not end it")
			b.roundWraps(1)
			s.Empty(b.names("Alice"), "with no turn to come, a world round lets it go")
			s.Equal(status.ReasonNextTurn, b.whys("Alice")[id])
		})
	}
}

func (s *RoundsAndSavesScenesSuite) TestAThingsThreeRoundsEndIt() {
	b := newCompileStatusBench(s.Require(), compileStatusAuthored{id: "drunk", doc: drunk})
	b.give("Alice", "Alice", "drunk")
	s.Empty(b.counts["Alice"], "with no until, the status starts no count of its own")
	// The thing that gives it for three rounds starts the giving's count,
	// as the courier does.
	b.count("Alice", status.Count{Name: status.CountRounds, Rounds: 3})
	b.roundWraps(2)
	s.Equal([]string{"drunk"}, b.names("Alice"), "two rounds in, it holds")
	b.roundWraps(1)
	s.Empty(b.names("Alice"), "the third round ends it")
	s.Equal(status.ReasonExpired, b.whys("Alice")["drunk"])
}

func (s *RoundsAndSavesScenesSuite) TestASaveTellsItsVerdict() {
	saveWhen := func(endsOn string) string {
		return compileStatusDoc("", `{"save_when":{"on":"turn ends","ability":"wisdom","dc":12,"ends_on":"`+endsOn+`"}}`)
	}
	for name, tc := range map[string]struct {
		authored compileStatusAuthored
		roll     int
		why      effects.Value
	}{
		"a made save ends save_when on success":   {compileStatusAuthored{id: "dazed", doc: saveWhen("success")}, 15, status.ReasonSaved},
		"a failed save ends save_when on failure": {compileStatusAuthored{id: "dazed", doc: saveWhen("failure")}, 3, status.ReasonSaveFailed},
		"a made save throws off the giving's until": {compileStatusAuthored{id: "dazed", doc: drunk,
			until: &status.Until{Save: &status.UntilSave{Ability: "wisdom", DC: 12}}}, 15, status.ReasonSaved},
	} {
		s.Run(name, func() {
			b := newCompileStatusBench(s.Require(), tc.authored)
			b.give("Alice", "Alice", "dazed")
			b.rolls["Alice"] = []int{tc.roll}
			b.hear("Alice", status.TurnEnd, nil, nil)
			s.Empty(b.names("Alice"))
			s.Equal(tc.why, b.whys("Alice")["dazed"])
		})
	}
}
