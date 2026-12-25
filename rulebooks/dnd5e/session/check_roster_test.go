// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

// check_roster_test.go is rpg-project#989's rule that a resolution loads
// everyone its outcome can touch and saves every sheet it changes: a die a
// cleric's cast keeps up on a fighter is spent on the fighter's check, and
// the cleric's own sheet, which holds the cast, must follow. The Guidance in
// every test here comes from a REAL cast through the session's Cast door,
// never a condition written onto a stored sheet. One behaviour per test, on
// the small speak hall with a cleric beside the fighter, never the castle.

import (
	"context"
	"encoding/json"
	"slices"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// clericHallScene is the speak hall with alice and the cleric seated and a
// neutral goblin who offers the appeal line.
func clericHallScene() scene {
	goblin := monsterAt("goblin", refs.Monsters.Goblin().String(), 5, 1)
	goblin.Faction = "goblins"
	goblin.Options = []encounter.Option{appealLine()}
	return scene{
		Field: encounter.FieldInput{
			Canvas:   pointyCanvas(),
			Regions:  []encounter.RegionInput{rectRegion("hall", 0, 0, 8, 8)},
			Factions: []encounter.FactionInput{{ID: "goblins"}},
			Dispositions: []encounter.DispositionInput{{
				Between: [2]encounter.FactionID{"goblins", encounter.FactionParty},
				Stance:  encounter.StanceNeutral,
			}},
		},
		Party:    []sceneSeat{seatAt("alice", 2, 1), seatAt("cleric", 2, 2)},
		Monsters: []dungeonspec.MonsterPlacement{goblin},
	}
}

// clericHall opens the speak hall with alice (a fighter who can speak) and a
// cleric who knows Guidance, a neutral goblin, free roam, over the given
// dice, and has the cleric cast Guidance on alice through the Cast door.
func (s *waitingCheckBase) clericHall(rolls []int) {
	s.clericHallOn(rolls, clericHallScene())
}

// clericHallOn is clericHall over a scene of the caller's: the same hall and
// the same cast, with whatever the scene adds (an ending).
func (s *waitingCheckBase) clericHallOn(rolls []int, hall scene) {
	s.characters = newFakeCharacters(talkingFighter("alice"), castingCleric())
	mgr, err := session.NewManager(&session.Config{StatusesLive: true, Record: session.DiscardRecord{}, Acts: session.Told(session.DiscardActs{}),
		Seats: newFakeSeats(), CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{},
		Dice: &sequenceDice{rolls: rolls}, TurnDriver: session.Pass{},
		Sessions: s.sessions, Encounters: s.encounters, Characters: s.characters,
	})
	s.Require().NoError(err)
	s.mgr = mgr

	launchScene(s.T(), mgr, hall)
	s.onStatuses()

	s.clericCastsGuidanceOn("alice")
}

// clericCastsGuidanceOn is a real cast through the Cast door: the cleric's
// own Guidance row, aimed at one member.
func (s *waitingCheckBase) clericCastsGuidanceOn(target string) {
	var cast session.Declaration
	for _, d := range s.castRowsOf("cleric") {
		if d.Spell != nil && d.Spell.Ref == refs.Spells.Guidance().String() {
			cast = d
		}
	}
	s.Require().NotEmpty(cast.ID, "the cleric is offered Guidance")
	_, err := s.mgr.Cast(context.Background(), &session.CastInput{
		Session: "sess", Member: "cleric", DeclarationID: cast.ID, Target: target,
	})
	s.Require().NoError(err, "the cleric casts Guidance on %s", target)
	s.Require().True(s.holds(target, refs.Conditions.Guided()), "precondition: the cast gave %s the die", target)
	s.Require().True(s.keepsTheCast(), "precondition: the cleric's sheet holds the cast")
}

func (s *waitingCheckBase) castRowsOf(member string) []session.Declaration {
	out, err := s.mgr.Afford(context.Background(), &session.AffordInput{Session: "sess", Member: member})
	s.Require().NoError(err)
	var rows []session.Declaration
	for _, d := range out.Declarations {
		if d.Verb == session.VerbCast {
			rows = append(rows, d)
		}
	}
	return rows
}

// keepsTheCast reads the cleric's stored sheet: whether it still holds the
// cast's coordinating record, and whether she is concentrating on it. Both
// must agree, so a half-ended cast fails here.
func (s *waitingCheckBase) keepsTheCast() bool {
	if held := heldOf(s.T(), s.mgr, s.session(), "cleric"); held.Statuses {
		// On statuses the cast's record is the caster's spell_lasting
		// status and her concentration the concentrating status, both under
		// the cast's link.
		lasting := slices.ContainsFunc(held.Saved, func(d status.Data) bool { return d.ID == status.SpellLastingID })
		concentrating := slices.ContainsFunc(held.Saved, func(d status.Data) bool { return d.ID == status.ConcentratingID })
		s.Equal(lasting, concentrating, "the cast record and the concentration stand or fall together")
		return lasting
	}
	stored, err := s.characters.GetCharacter(context.Background(), "cleric")
	s.Require().NoError(err)
	holds := false
	for _, raw := range stored.Conditions {
		var peek struct {
			Ref *core.Ref `json:"ref"`
		}
		if json.Unmarshal(raw, &peek) == nil && peek.Ref != nil && peek.Ref.ID == "linked-effects" {
			holds = true
		}
	}
	loaded, err := character.Load(context.Background(), stored)
	s.Require().NoError(err)
	view, err := loaded.Concentration()
	s.Require().NoError(err)
	s.Equal(holds, view.Held, "the cast record and the concentration stand or fall together")
	return holds
}

// theClericActs is a command that binds the cleric's own sheet.
func (s *waitingCheckBase) theClericActs() {
	s.Require().NoError(s.step("cleric", 3, 2), "the cleric moves")
}

func (s *waitingCheckBase) bothLeave() {
	for _, who := range []string{"alice", "cleric"} {
		_, err := s.mgr.Exit(context.Background(), &session.ExitInput{At: hostTime, Session: "sess", Member: who})
		s.Require().NoError(err, "%s leaves", who)
	}
}

// 1. THE WALK, to its end.
func (s *CastKeptCheckSuite) TestAFighterSpendingAClericsDieLeavesTheRunSound() {
	s.clericHall([]int{6, 1})
	_, err := s.appeal("alice")
	s.Require().NoError(err)
	s.Require().Equal("Guidance", s.asked("alice"))

	s.answerAs("alice", session.Take(""))

	s.theClericActs()
	s.bothLeave()
}

// 2. After the spend both stored sheets are right.
func (s *CastKeptCheckSuite) TestAfterTheSpendTheCastIsOverOnTheClericsStoredSheet() {
	s.clericHall([]int{6, 1})
	_, err := s.appeal("alice")
	s.Require().NoError(err)

	s.answerAs("alice", session.Take(""))

	s.False(s.holds("alice", refs.Conditions.Guided()), "the die is gone from the fighter")
	s.False(s.keepsTheCast(), "the cast is over and the cleric is not concentrating")
}

// 3. Keeping the die leaves the cast and the die standing.
func (s *CastKeptCheckSuite) TestKeepingTheDieLeavesTheCastStandingAndTheDieOffered() {
	s.clericHall([]int{6, 6})
	_, err := s.appeal("alice")
	s.Require().NoError(err)

	s.answerAs("alice", session.Decline())

	s.True(s.holds("alice", refs.Conditions.Guided()))
	s.True(s.keepsTheCast())
	s.theClericActs()
	out, err := s.appeal("alice")
	s.Require().NoError(err)
	s.True(out.Paused, "a later check is asked about the same die again")
	s.Equal("Guidance", s.asked("alice"))
}

// 4. Walking away while asked lands the roll without the die.
func (s *CastKeptCheckSuite) TestWalkingAwayWhileAskedLeavesTheCastStandingAndTheRunSound() {
	s.clericHall([]int{6})
	_, err := s.appeal("alice")
	s.Require().NoError(err)

	s.Require().NoError(s.step("alice", 1, 1), "out of reach: the roll is kept")

	s.Empty(s.asked("alice"))
	s.Equal("declined", s.closedBeats("alice")[0].Fields["answer"])
	s.True(s.holds("alice", refs.Conditions.Guided()))
	s.True(s.keepsTheCast())
	s.theClericActs()
	s.bothLeave()
}

// 5. Two dice in turn: the cleric's Guidance, then Bardic Inspiration.
func (s *CastKeptCheckSuite) TestTwoDiceInTurnLeaveTheRunSound() {
	s.clericHall([]int{6, 1, 1})
	s.holdOffers("alice", "inspired")
	_, err := s.appeal("alice")
	s.Require().NoError(err)
	s.Require().Equal("Guidance", s.asked("alice"))

	s.answerAs("alice", session.Take(""))
	s.Require().Equal("Bardic Inspiration", s.asked("alice"))
	s.answerAs("alice", session.Take(""))

	s.False(s.holds("alice", refs.Conditions.Guided()))
	s.False(s.holds("alice", refs.Conditions.Inspired()))
	s.False(s.keepsTheCast())
	s.theClericActs()
	s.bothLeave()
}

// 6. The cast ends while the question stands: the die is gone from the
// fighter, the question still stands, and answering Spend lands the roll as it
// was rolled, with nothing added, and the run goes on.
func (s *CastKeptCheckSuite) TestTheClericLeavingWhileTheQuestionStandsLetsTheFighterAnswer() {
	s.clericHall([]int{6, 1})
	_, err := s.appeal("alice")
	s.Require().NoError(err)
	_, err = s.mgr.Exit(context.Background(), &session.ExitInput{At: hostTime, Session: "sess", Member: "cleric"})
	s.Require().NoError(err, "the cleric leaves")
	s.Require().Equal("Guidance", s.asked("alice"), "precondition: the question still stands")
	s.Require().False(s.holds("alice", refs.Conditions.Guided()), "precondition: leaving ended the cast and the die")

	s.answerAs("alice", session.Take(""))

	spoke := s.spokeBeats("alice")
	s.Require().Len(spoke, 1, "the roll landed")
	s.Equal(false, spoke[0].Fields["beaten"], "6 + 1: the die that is gone is not added")
	s.Empty(s.asked("alice"))
	_, err = s.mgr.Exit(context.Background(), &session.ExitInput{At: hostTime, Session: "sess", Member: "alice"})
	s.Require().NoError(err, "the run goes on to the last departure")
}

// 7. A check made another way than a said line: an Unlock. It shares
// resolveStagedCheckPoseable with a said or prop line and landCheck with
// every answered check, so one is enough.
func (s *CastKeptCheckSuite) TestAnUnlockSpendingAClericsDieLeavesTheRunSound() {
	s.characters = newFakeCharacters(deftCharacter("alice", 10), castingCleric())
	mgr, err := session.NewManager(&session.Config{StatusesLive: true, Record: session.DiscardRecord{}, Acts: session.Told(session.DiscardActs{}),
		Seats: newFakeSeats(), CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{},
		Dice: &sequenceDice{rolls: []int{6, 1}}, TurnDriver: session.Pass{},
		Sessions: s.sessions, Encounters: s.encounters, Characters: s.characters,
	})
	s.Require().NoError(err)
	s.mgr = mgr
	world := gatedWorld(tombLock())
	world.Party = append(world.Party, seatAt("cleric", 4, 0))
	launchScene(s.T(), mgr, world)
	s.onStatuses()
	s.clericCastsGuidanceOn("alice")
	out, err := mgr.Unlock(context.Background(), &session.UnlockInput{Session: "sess", Member: "alice", Door: "gate"})
	s.Require().NoError(err)
	s.Require().True(out.Paused)

	s.answerAs("alice", session.Take(""))

	s.False(s.holds("alice", refs.Conditions.Guided()))
	s.False(s.keepsTheCast())
	s.Require().NoError(s.step("cleric", 3, 0), "the cleric moves")
	s.bothLeave()
}
