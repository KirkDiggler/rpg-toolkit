// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	coreCombat "github.com/KirkDiggler/rpg-toolkit/core/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// A compelled walk runs when its compulsion's pace says dash, and answers
// being cornered the way its compulsion says (rpg-project#1949, call 21b).
// Resolution reads both off the compulsion (MoveDirective.Dash, .Cornered);
// session carries them into encounter.Routed, pays a cornered Dodge from the
// sheet, and tells the stayed beat's `dodged` on the StayAct.

// corridor is the bard at one end of a three-cell hall with the skeleton at
// the other: a creature sent away from her has nowhere farther to go.
func (s *CommandTurnSuite) corridor() {
	s.room = [2]int{3, 1}
	s.scene(
		[]*character.Data{commandingBard("bard")},
		map[string]spatial.Position{"bard": hexCell(0, 0)},
		hexCell(2, 0),
	)
}

// turnSkeleton gives the skeleton the rulebook's turned, given by the bard,
// as Turn Undead leaves it.
func (s *CommandTurnSuite) turnSkeleton() {
	s.T().Helper()
	npcs := s.sessions.byID["sess"].NPCs
	for i := range npcs {
		if npcs[i].ID == "skeleton" {
			npcs[i].Statuses = append(npcs[i].Statuses, status.Data{ID: "turned", With: map[string]any{status.GiverHole: "bard"}})
		}
	}
}

// skeletonSheet is the skeleton's stored sheet as the session holds it now.
func (s *CommandTurnSuite) skeletonSheet() *monster.Data {
	s.T().Helper()
	npcs := s.sessions.byID["sess"].NPCs
	for i := range npcs {
		if npcs[i].ID == "skeleton" {
			return &npcs[i]
		}
	}
	s.Require().FailNow("no skeleton in the session")
	return nil
}

// stayedBeats is every stayed beat about member in the bard's story, whole.
func (s *CommandTurnSuite) stayedBeats(member string) []witnessed {
	s.T().Helper()
	var out []witnessed
	for _, beat := range storyBeats(s.T(), s.mgr, "sess", "bard") {
		if beat.Beat == "stayed" && beat.Fields["member"] == member {
			out = append(out, beat)
		}
	}
	return out
}

// staysTold is every StayAct about member the bard's stream was told.
func (s *CommandTurnSuite) staysTold(member string) []session.StayAct {
	s.T().Helper()
	var out []session.StayAct
	for _, a := range s.stream.published {
		if a.Recipient != "bard" {
			continue
		}
		if stay, ok := a.Body.(session.StayAct); ok && stay.Member.ID == member {
			out = append(out, stay)
		}
	}
	return out
}

// TestATurnedUndeadWithRoomRuns: turned's pace is dash, so the skeleton
// spends its action to run and walks past the thirty feet its legs alone
// would carry it, away from the bard.
func (s *CommandTurnSuite) TestATurnedUndeadWithRoomRuns() {
	s.duel()
	before := s.where("skeleton")
	s.turnSkeleton()
	s.Require().Equal(1, s.skeletonSheet().SlotsLeft(coreCombat.ActionStandard), "precondition: an action to run with")

	s.Require().NoError(s.endTurn("bard"))

	after := s.where("skeleton")
	s.Greater(after.X, before.X, "away from the bard at the low end of the hall")
	walked := 0
	for _, beat := range s.story("bard") {
		if beat.Beat == "moved" && beat.Member == "skeleton" {
			walked++
		}
	}
	s.Greater(walked, 6, "a skeleton's thirty feet is six cells; a run walks farther")
	s.Zero(s.skeletonSheet().SlotsLeft(coreCombat.ActionStandard), "the run spent its action")
	s.False(s.holdsRef("skeleton", refs.Statuses.Dodging().String()), "a creature with room runs; it does not dodge")
}

// TestATurnedUndeadTrulyCorneredDodges: at the far end of the hall the
// skeleton cannot get farther from the bard, and turned's cornered answer is
// dodge: its action is spent, it holds dodging, and the stayed beat, and the
// act the bard is told, say it dodged. The next round it is cornered again and
// dodges again, on an encounter the next verb loaded afresh.
func (s *CommandTurnSuite) TestATurnedUndeadTrulyCorneredDodges() {
	s.corridor()
	before := s.where("skeleton")
	s.turnSkeleton()

	s.Require().NoError(s.endTurn("bard"))

	s.Equal(before, s.where("skeleton"), "nowhere farther to go")
	s.Zero(s.skeletonSheet().SlotsLeft(coreCombat.ActionStandard), "the Dodge spent its action")
	s.True(s.holdsRef("skeleton", refs.Statuses.Dodging().String()), "it holds dodging")
	stayed := s.stayedBeats("skeleton")
	s.Require().Len(stayed, 1)
	s.Equal(status.RefOf("turned").String(), stayed[0].Fields["cause"], "the stand names what compelled it")
	s.Equal(true, stayed[0].Fields["dodged"], "the beat says it dodged")
	stays := s.staysTold("skeleton")
	s.Require().Len(stays, 1)
	s.True(stays[0].Dodged, "the act the bard is told says it dodged")
	s.Equal(status.RefOf("turned").String(), stays[0].Cause)

	s.Require().NoError(s.endTurn("bard"))

	dodged := 0
	for _, beat := range s.stayedBeats("skeleton") {
		if beat.Fields["dodged"] == true {
			dodged++
		}
	}
	s.Equal(2, dodged, "a second round, a second Dodge, on the encounter the next verb loaded")
	s.True(s.holdsRef("skeleton", refs.Statuses.Dodging().String()))
}

// TestACommandedApproachAlreadyBesideItsTargetStands: sent toward the bard
// and already beside her, the skeleton has obeyed. It stands, "already where
// it was sent", spends nothing, and dodges nothing: arriving is not being
// cornered.
func (s *CommandTurnSuite) TestACommandedApproachAlreadyBesideItsTargetStands() {
	s.scene(
		[]*character.Data{commandingBard("bard")},
		map[string]spatial.Position{"bard": hexCell(0, 0)},
		hexCell(1, 0),
	)
	before := s.where("skeleton")
	_, err := s.command("skeleton", spells.CommandWordApproach)
	s.Require().NoError(err)
	s.Require().True(s.holdsRef("skeleton", refs.Statuses.Commanded().String()), "precondition: the word landed")

	s.Require().NoError(s.endTurn("bard"))

	s.Equal(before, s.where("skeleton"))
	stayed := s.stayedBeats("skeleton")
	s.Require().Len(stayed, 1)
	s.Equal("already where it was sent", stayed[0].Fields["why"])
	s.Equal(refs.Statuses.Commanded().String(), stayed[0].Fields["cause"])
	s.Nil(stayed[0].Fields["dodged"], "arriving is not a Dodge")
	s.Equal(1, s.skeletonSheet().SlotsLeft(coreCombat.ActionStandard), "it spent nothing")
	s.False(s.holdsRef("skeleton", refs.Statuses.Dodging().String()))
	stays := s.staysTold("skeleton")
	s.Require().Len(stays, 1)
	s.False(stays[0].Dodged)
	s.Equal("already where it was sent", stays[0].Why)
}

// TestACommandedFleeCorneredStands: Command's cornered word is stand, so a
// fleeing skeleton at the end of the hall neither runs nor dodges. It stands
// under the word, with its action unspent.
func (s *CommandTurnSuite) TestACommandedFleeCorneredStands() {
	s.corridor()
	before := s.where("skeleton")
	_, err := s.command("skeleton", spells.CommandWordFlee)
	s.Require().NoError(err)
	s.Require().True(s.holdsRef("skeleton", refs.Statuses.Commanded().String()), "precondition: the word landed")

	s.Require().NoError(s.endTurn("bard"))

	s.Equal(before, s.where("skeleton"))
	stayed := s.stayedBeats("skeleton")
	s.Require().Len(stayed, 1)
	s.Equal(refs.Statuses.Commanded().String(), stayed[0].Fields["cause"])
	s.Nil(stayed[0].Fields["dodged"], "Command's cornered answer is stand")
	s.Equal(1, s.skeletonSheet().SlotsLeft(coreCombat.ActionStandard), "no run and no Dodge was paid")
	s.False(s.holdsRef("skeleton", refs.Statuses.Dodging().String()))
}

// shownTo is every ShowAct one recipient's stream was told.
func (s *CommandTurnSuite) shownTo(recipient string) []session.ShowAct {
	s.T().Helper()
	var out []session.ShowAct
	for _, a := range s.stream.published {
		if show, ok := a.Body.(session.ShowAct); ok && a.Recipient == recipient {
			out = append(out, show)
		}
	}
	return out
}

// TestACompelledPlayerIsToldWhyHerTurnWasTaken is call 21y, ruled: "a
// compelled player's turn is taken for her, told why". The bard Commands the
// fighter to approach; on the fighter's turn the word walks her, and HER
// screen is told, in words, the held status that took the turn, by name, under
// its ref. The bard and the rogue are told nothing on their screens: they see
// the walk their characters could see, as every beat is told.
func (s *CommandTurnSuite) TestACompelledPlayerIsToldWhyHerTurnWasTaken() {
	s.scene(
		[]*character.Data{commandingBard("bard"), armedFighter("fighter"), armedFighter("rogue")},
		map[string]spatial.Position{"bard": hexCell(0, 0), "fighter": hexCell(4, 0), "rogue": hexCell(0, 3)},
		hexCell(8, 0),
	)
	_, err := s.command("fighter", spells.CommandWordApproach)
	s.Require().NoError(err)

	s.Require().NoError(s.endTurn("bard"))
	s.Require().Equal(hexCell(1, 0), s.where("fighter"), "precondition: the word walked her")

	shown := s.shownTo("fighter")
	s.Require().Len(shown, 1, "her screen is told once: %+v", shown)
	s.Equal(session.ShowWords, shown[0].Show)
	s.Equal("You are Commanded; your turn is taken for you.", shown[0].Words)
	s.Equal(refs.Statuses.Commanded().String(), shown[0].Cause)
	s.Empty(s.shownTo("bard"), "the caster's screen is not hers")
	s.Empty(s.shownTo("rogue"), "nor is a bystander's")
	walkedSeen := false
	for _, a := range s.stream.published {
		if a.Recipient == "rogue" && a.Verb != "" {
			walkedSeen = true
		}
	}
	s.True(walkedSeen, "the rogue is told what the rogue could see")
}

// TestACompelledMonsterIsShownNothing: a creature has no screen; the stayed
// and moved beats are its whole telling.
func (s *CommandTurnSuite) TestACompelledMonsterIsShownNothing() {
	s.duel()
	_, err := s.command("skeleton", spells.CommandWordApproach)
	s.Require().NoError(err)

	s.Require().NoError(s.endTurn("bard"))

	for _, a := range s.stream.published {
		_, shown := a.Body.(session.ShowAct)
		s.False(shown, "nobody's screen is shown a monster's compulsion: %+v", a)
	}
}
