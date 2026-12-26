// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster/monsters"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// OfferSettlesFirstTestSuite pins that what a hearing does on its own
// settles before an offer on the same hearing stops the call: the
// concentration save a blow's hurt asks is thrown and told at the pause
// Wrath of the Storm poses, whatever order the holder's statuses were
// given in.
type OfferSettlesFirstTestSuite struct{ suite.Suite }

// TestOfferSettlesFirstSuite runs [OfferSettlesFirstTestSuite].
func TestOfferSettlesFirstSuite(t *testing.T) { suite.Run(t, new(OfferSettlesFirstTestSuite)) }

// wrathFirst is a concentrating hero who was given Wrath of the Storm
// before her concentration, so Wrath hears the hurt first.
func (s *OfferSettlesFirstTestSuite) wrathFirst() *character.Data {
	hero := concentratingHero()
	wrath := status.Data{ID: "wrath_of_the_storm", Have: map[string]int{"uses": 2}, With: map[string]any{"uses": 2, "save_dc": 13}}
	hero.Statuses = append([]status.Data{wrath}, hero.Statuses...)
	return hero
}

// TestTheBlowsCheckIsToldAtTheWrathPause: the wolf's claw hits; the
// hero's save against the blow is thrown before Wrath asks her, so the
// pause tells the hit and its check, and the resume tells no check again.
func (s *OfferSettlesFirstTestSuite) TestTheBlowsCheckIsToldAtTheWrathPause() {
	roller := &sequenceRoller{singles: []int{15, 15}, pair: []int{6}}
	paused, err := wolfStrikesHero(s.T(), s.wrathFirst(),
		NewStrike(&StrikeInput{AttackerID: wolfID, TargetID: heroID, Definition: claw("1d6"), Roller: roller}))
	s.Require().NoError(err)
	s.Require().NotNil(paused.Posed, "Wrath asks")
	s.Require().Len(paused.ConcentrationChecks, 1, "the check is told at the pause, before the offer")
	s.Empty(roller.singles, "the save's die was thrown before the pause")
}

// TestABreakOnAPausingSwingIsToldAtThePause: the first claw of
// the wolf's multiattack breaks the hero's concentration (a 1) and Wrath
// asks her; the break rides that swing at the pause and her hold is gone
// from the paused sheet, so what ends with it (its areas, its places) ends
// at the pause, not on the resume.
func (s *OfferSettlesFirstTestSuite) TestABreakOnAPausingSwingIsToldAtThePause() {
	machine, err := NewAction(&ActionInput{
		Definition: twoClawSequence, AttackerID: wolfID, TargetID: heroID,
		Components: []combatActions.Definition{twoClawSequence, claw("1d6")},
		Roller:     &sequenceRoller{singles: []int{15, 1}, pair: []int{6}},
	})
	s.Require().NoError(err)
	paused, err := wolfStrikesHero(s.T(), s.wrathFirst(), machine)
	s.Require().NoError(err)
	s.Require().NotNil(paused.Posed, "Wrath asks")
	seq, ok := paused.Outcome.(SequenceOutcome)
	s.Require().True(ok, "%T", paused.Outcome)
	s.Require().Len(seq.Steps, 1)
	s.Require().Len(seq.Steps[0].ConcentrationBreaks, 1, "the first swing's break is told at the pause, on the first swing")
	s.Equal("damage", seq.Steps[0].ConcentrationBreaks[0].Reason)
	for _, held := range statusesOf(paused, heroID) {
		s.NotEqual(status.ConcentratingID, held.ID, "she no longer concentrates while Wrath waits")
	}
}

// frailWolfStrikesHero is [wolfStrikesHero] against a wolf on one hit
// point.
func (s *OfferSettlesFirstTestSuite) frailWolfStrikesHero(hero *character.Data, machine Machine) (*Output, error) {
	wolf := monsters.NewWolf(wolfID).ToData()
	wolf.HitPoints = 1
	return resolveOn(context.Background(), &Input{Game: rulebookGame(),
		World:        actionWorld(s.T(), 2),
		Participants: []Participant{{Monster: wolf}, {Character: hero}},
		Machine:      machine,
		Capabilities: encounter.Capabilities{Initiative: orderAsGiven{}, Participation: everyoneParticipates{}, Sight: everyoneSeesTheWholeMap{}, Equipment: noHandsAreObserved{}, HeldStatuses: noHandsAreObserved{}, Sheets: noSheetsAsked{}, Driver: passDriver{}, Roller: dice.NewRoller(), Actors: Actors},
	}, newSurface(events.NewEventBus()))
}

// TestARetaliationOnTheResumeLeadsWhatTheResumeTells: the claw hits, the
// hero's check is told at the pause, and she takes Wrath; the wolf on one
// hit point fails its save and falls to the storm. The resume tells the
// retaliation first and no check of the blow again: what the blow made
// was told behind it, so nothing of the swing comes between the
// retaliation and the wolf's fall.
func (s *OfferSettlesFirstTestSuite) TestARetaliationOnTheResumeLeadsWhatTheResumeTells() {
	paused, err := s.frailWolfStrikesHero(s.wrathFirst(),
		NewStrike(&StrikeInput{AttackerID: wolfID, TargetID: heroID, Definition: claw("1d6"),
			Roller: &sequenceRoller{singles: []int{15, 15}, pair: []int{6}}}))
	s.Require().NoError(err)
	s.Require().NotNil(paused.Posed)
	s.Require().Len(paused.ConcentrationChecks, 1, "the blow's check, at the pause")

	hero := s.wrathFirst()
	for _, sheet := range paused.DirtyCharacters {
		if sheet.ID == heroID {
			hero = sheet
		}
	}
	roller := &sequenceRoller{singles: []int{4}, pair: []int{4, 5}}
	m, err := Resume(&ResumeInput{Pause: *paused.Posed, Answer: Take(stormThunder), Roller: roller})
	s.Require().NoError(err)
	resumed, err := s.frailWolfStrikesHero(hero, m)
	s.Require().NoError(err)
	s.Require().Nil(resumed.Posed)
	s.Empty(resumed.ConcentrationChecks, "the blow's check is not told again on the resume")
	o, ok := resumed.Outcome.(StrikeOutcome)
	s.Require().True(ok, "%T", resumed.Outcome)
	s.True(o.Continued)
	s.NotEmpty(o.StatusDamage, "the retaliation is what the resume tells")
	s.Require().Len(resumed.DirtyMonsters, 1)
	s.Zero(resumed.DirtyMonsters[0].HitPoints, "the storm fells the wolf")
}

// TestARetaliationThatFellsTheAttackerStopsItsSequence: the wolf's first
// claw hits and the hero takes Wrath; the wolf, on one hit point, fails
// its save and falls. Its second claw is neither made nor rolled (the
// script's next d20 is left), and the outcome says why it stopped: the
// attacker went down, one swing unswung.
func (s *OfferSettlesFirstTestSuite) TestARetaliationThatFellsTheAttackerStopsItsSequence() {
	multiattack := func(roller *sequenceRoller) Machine {
		machine, err := NewAction(&ActionInput{
			Definition: twoClawSequence, AttackerID: wolfID, TargetID: heroID,
			Components: []combatActions.Definition{twoClawSequence, claw("1d6")}, Roller: roller,
		})
		s.Require().NoError(err)
		return machine
	}
	paused, err := s.frailWolfStrikesHero(s.wrathFirst(), multiattack(&sequenceRoller{singles: []int{15, 15}, pair: []int{6}}))
	s.Require().NoError(err)
	s.Require().NotNil(paused.Posed, "Wrath asks on the first claw")

	hero := s.wrathFirst()
	for _, sheet := range paused.DirtyCharacters {
		if sheet.ID == heroID {
			hero = sheet
		}
	}
	roller := &sequenceRoller{singles: []int{4, 15, 15}, pair: []int{4, 5, 6}}
	m, err := Resume(&ResumeInput{Pause: *paused.Posed, Answer: Take(stormThunder), Roller: roller})
	s.Require().NoError(err)
	resumed, err := s.frailWolfStrikesHero(hero, m)
	s.Require().NoError(err)
	s.Require().Nil(resumed.Posed)
	s.Require().Len(resumed.DirtyMonsters, 1)
	s.Zero(resumed.DirtyMonsters[0].HitPoints, "the storm fells the wolf")

	seq, ok := resumed.Outcome.(SequenceOutcome)
	s.Require().True(ok, "%T", resumed.Outcome)
	s.Require().Len(seq.Steps, 1, "only the continued first claw")
	s.Equal(1, seq.Unswung)
	s.Equal(SequenceAttackerDown, seq.Stopped)
	s.Equal([]int{15, 15}, roller.singles, "the second claw's d20 is never rolled")
}
