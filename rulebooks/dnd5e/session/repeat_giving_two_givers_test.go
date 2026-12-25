// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// repeat_giving_two_givers_test.go: A SECOND GIVER'S GIVING IS ITS OWN, and
// what it does is the status's one word, not its link. Two cooks each say a
// line giving alice the same member-ended world status (not kept by its
// giver), raising her maximum hit points by 5; every sheet is on statuses.
// The link names the giver, so the second cook's giving reaches the rules
// and its again decides: "stacks" holds both and counts both, "one applies"
// holds both and counts one, "starts over" replaces every copy by name,
// "refused" is refused. The same cook giving again is the same holding.

// memberEndedMaxHP is a world status, ended on the member's rest, raising
// maximum hit points by 5, under the again word AGAIN.
const memberEndedMaxHP = `{"name":"Held","changes":[{"max_hit_points":5}],"maintenance":[{"ends_on":"rest"}],"again":"AGAIN"}`

// TwoGiversSuite gives a member-ended status from two cooks, once per again.
type TwoGiversSuite struct {
	suite.Suite
}

func TestTwoGiversSuite(t *testing.T) { suite.Run(t, new(TwoGiversSuite)) }

// run launches the two cooks with the status under again, every sheet on
// statuses, and answers alice's maximum hit points before any giving.
func (s *TwoGiversSuite) run(again string) (keptRun, int) {
	definition := strings.Replace(memberEndedMaxHP, "AGAIN", again, 1)
	r := twoGiversRunOf(s.T(), definition)
	return r, r.playedMaxHP(s.T())
}

// givers is the givers of alice's held copies of the status (the line's
// `held`), in order.
func (s *TwoGiversSuite) givers(r keptRun) []string {
	sheet, err := r.characters.GetCharacter(context.Background(), "alice")
	s.Require().NoError(err)
	var out []string
	for _, held := range sheet.Statuses {
		if held.ID == "held" {
			giver, _ := held.With[status.GiverHole].(string)
			out = append(out, giver)
		}
	}
	return out
}

func (s *TwoGiversSuite) TestStacksHoldsBothAndCountsBoth() {
	r, initial := s.run("stacks")
	s.Require().NoError(r.speak())
	s.Require().Equal(initial+5, r.playedMaxHP(s.T()), "positive first: the first giving counts")

	s.Require().NoError(r.speakTo("other-cook"))

	s.Equal(2, r.held(s.T(), "alice"), "both givings are held")
	s.Equal([]string{"cook", "other-cook"}, s.givers(r), "each under its own giver")
	s.Equal(initial+10, r.playedMaxHP(s.T()), "and both count")
}

func (s *TwoGiversSuite) TestOneAppliesHoldsBothAndCountsOne() {
	r, initial := s.run("one applies")
	s.Require().NoError(r.speak())
	s.Require().Equal(initial+5, r.playedMaxHP(s.T()))

	s.Require().NoError(r.speakTo("other-cook"))

	s.Equal(2, r.held(s.T(), "alice"), "both givings are held")
	s.Equal(initial+5, r.playedMaxHP(s.T()), "one applies")
}

func (s *TwoGiversSuite) TestStartsOverReplacesEveryCopyByName() {
	r, initial := s.run("starts over")
	s.Require().NoError(r.speak())
	s.Require().Equal([]string{"cook"}, s.givers(r))

	s.Require().NoError(r.speakTo("other-cook"))

	s.Equal(1, r.held(s.T(), "alice"), "the second giving replaced the first")
	s.Equal([]string{"other-cook"}, s.givers(r), "and it is the second giver's")
	s.Equal(initial+5, r.playedMaxHP(s.T()))
}

func (s *TwoGiversSuite) TestRefusedIsRefused() {
	r, initial := s.run("refused")
	s.Require().NoError(r.speak())

	s.Require().NoError(r.speakTo("other-cook"), "the second giver's line is said, its giving answered held")

	s.Equal(1, r.held(s.T(), "alice"), "only the first giving is held")
	s.Equal([]string{"cook"}, s.givers(r))
	s.Equal(initial+5, r.playedMaxHP(s.T()), "and it counts once")
}

func (s *TwoGiversSuite) TestTheSameGiverAgainIsTheSameHolding() {
	r, initial := s.run("stacks")
	s.Require().NoError(r.speak())

	s.Require().NoError(r.speak())

	s.Equal(1, r.held(s.T(), "alice"), "one giver's second giving is the holding it gave")
	s.Equal(initial+5, r.playedMaxHP(s.T()))
}

// toldHeld is one condition result about the status alice was told: its
// kind, who gave the copy, and what it was given with.
type toldHeld struct {
	Kind, Giver, Given string
}

// toldOf is alice's told condition results of kind about the status, in
// order.
func (s *TwoGiversSuite) toldOf(r keptRun, kind encounter.ActivationResultKind) []toldHeld {
	var out []toldHeld
	for _, beat := range beatsNamed(storyBeats(s.T(), r.mgr, "sess", "alice"), encounter.BeatActivationResult) {
		var payload struct {
			Result struct{ Name, Kind, Giver, Given string }
		}
		beat.decode(s.T(), &payload)
		if payload.Result.Name == "Held" && payload.Result.Kind == string(kind) {
			out = append(out, toldHeld{Kind: payload.Result.Kind, Giver: payload.Result.Giver, Given: payload.Result.Given})
		}
	}
	return out
}

// restedEnded is the endings of the status alice's rest told her, in order.
func (s *TwoGiversSuite) restedEnded(r keptRun) []toldHeld {
	var out []toldHeld
	for _, beat := range beatsNamed(storyBeats(s.T(), r.mgr, "sess", "alice"), "rested") {
		var payload struct {
			Ended []struct{ Name, Kind, Giver, Given string }
		}
		beat.decode(s.T(), &payload)
		for _, ended := range payload.Ended {
			if ended.Name == "Held" {
				out = append(out, toldHeld{Kind: ended.Kind, Giver: ended.Giver, Given: ended.Given})
			}
		}
	}
	return out
}

// TestEachCopyIsToldWithItsGiverGivenAndEnded: two cooks' copies of a
// stacking status are each told applied naming their own giver and what
// they were given with, and a rest that ends both tells two endings, each
// naming its copy's giver and given, so the two are told apart.
func (s *TwoGiversSuite) TestEachCopyIsToldWithItsGiverGivenAndEnded() {
	r, _ := s.run("stacks")
	s.Require().NoError(r.speak())
	s.Require().NoError(r.speakTo("other-cook"))

	applied := s.toldOf(r, encounter.ResultConditionApplied)
	s.Require().Len(applied, 2, "each giving is told")
	s.Equal([]string{"cook", "other-cook"}, []string{applied[0].Giver, applied[1].Giver}, "each names its giver, not a link")
	s.NotEmpty(applied[0].Given)
	s.NotEqual(applied[0].Given, applied[1].Given, "and what each was given with tells them apart")

	_, err := r.mgr.Rest(context.Background(), &session.RestInput{
		Session: "sess", Kind: session.RestShort, Resters: []session.Rester{{Member: "alice"}},
	})
	s.Require().NoError(err)
	s.Require().Equal(0, r.held(s.T(), "alice"), "positive: the rest ended both copies")

	ended := s.restedEnded(r)
	s.Require().Len(ended, 2, "each copy's end is told")
	s.ElementsMatch(applied, []toldHeld{
		{Kind: string(encounter.ResultConditionApplied), Giver: ended[0].Giver, Given: ended[0].Given},
		{Kind: string(encounter.ResultConditionApplied), Giver: ended[1].Giver, Given: ended[1].Given},
	}, "each ending names the giver and given of the copy it ended")
}

// TestEachCopyEndedByAHitIsToldApart: a stacking status that ends when its
// holder is damaged, given by both cooks; bob's hit ends both copies, and
// each ending's removed result names the giver and given of the copy it
// ended, as each giving's applied result did.
func (s *TwoGiversSuite) TestEachCopyEndedByAHitIsToldApart() {
	definition := strings.Replace(strings.Replace(memberEndedMaxHP, "AGAIN", "stacks", 1), `"rest"`, `"damaged"`, 1)
	r := twoGiversRunOf(s.T(), definition)
	s.Require().NoError(r.speak())
	s.Require().NoError(r.speakTo("other-cook"))
	applied := s.toldOf(r, encounter.ResultConditionApplied)
	s.Require().Len(applied, 2)

	r.characters.byID["bob"].AbilityScores[abilities.STR] = 18
	r.strike(s.T(), "bob", "alice")
	s.Require().Equal(0, r.held(s.T(), "alice"), "positive: the hit ended both copies")

	ended := s.toldOf(r, encounter.ResultConditionRemoved)
	s.Require().Len(ended, 2, "each copy's end is told")
	s.Equal([]string{"cook", "other-cook"}, []string{ended[0].Giver, ended[1].Giver}, "each ending names its copy's giver")
	s.Equal([]string{applied[0].Given, applied[1].Given}, []string{ended[0].Given, ended[1].Given},
		"and its given, so the two endings are told apart")
}
