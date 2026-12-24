// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"slices"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// StatusCastOfferSuite is decision Q7 through a cast's saves on the
// statuses path: a bard casts Bane, and a target holding Resistance as a
// status is offered its die on the save. A seated hero is asked; the
// unseated skeleton is answered for, and the cast waits on nobody.
type StatusCastOfferSuite struct {
	suite.Suite
	mgr        *session.Manager
	sessions   *fakeSessions
	encounters *fakeEncounters
	characters *fakeCharacters
}

func TestStatusCastOfferSuite(t *testing.T) { suite.Run(t, new(StatusCastOfferSuite)) }

// scene launches the bard, a seated fighter and the skeleton on the turn
// clock with the bard up, statuses live and every condition stripped. rolls
// are scripted after the initiative dice (the bard's a 20, every other a 1).
func (s *StatusCastOfferSuite) scene(rolls ...int) {
	bard, fighter := castingBardWithSpells("bard", spells.Bane), armedFighter("fighter")
	asked := []string{"bard", "fighter", "skeleton"}
	slices.Sort(asked)
	scripted := make([]int, 0, len(asked)+len(rolls))
	for _, id := range asked {
		face := 1
		if id == "bard" {
			face = 20
		}
		scripted = append(scripted, face)
	}
	scripted = append(scripted, rolls...)

	s.sessions, s.encounters = newFakeSessions(), newFakeEncounters()
	s.characters = newFakeCharacters(bard, fighter)
	mgr, err := session.NewManager(&session.Config{StatusesLive: true,
		Record: session.DiscardRecord{}, Acts: session.Told(session.DiscardActs{}), Seats: newFakeSeats(),
		CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{},
		Dice: &sequenceDice{rolls: scripted}, TurnDriver: session.Pass{},
		Sessions: s.sessions, Encounters: s.encounters, Characters: s.characters,
	})
	s.Require().NoError(err)
	s.mgr = mgr
	launched := launchScene(s.T(), mgr, scene{
		Field: encounter.FieldInput{Canvas: pointyCanvas(),
			Regions: []encounter.RegionInput{rectRegion("hall", 0, 0, 40, 8)}},
		Party:    []sceneSeat{seatAt("bard", 1, 1), seatAt("fighter", 2, 1)},
		Monsters: []dungeonspec.MonsterPlacement{monsterAt("skeleton", refs.Monsters.Skeleton().String(), 5, 1)},
	})
	s.Require().NotEmpty(launched.Formed)

	ctx := context.Background()
	for _, id := range []string{"bard", "fighter"} {
		sheet, err := s.characters.GetCharacter(ctx, id)
		s.Require().NoError(err)
		sheet.Conditions = nil
		s.Require().NoError(s.characters.SaveCharacter(ctx, sheet))
	}
	data, err := s.sessions.GetSession(ctx, "sess")
	s.Require().NoError(err)
	for i := range data.NPCs {
		data.NPCs[i].Conditions = nil
	}
	s.Require().NoError(s.sessions.SaveSession(ctx, data))
}

// holdResistance gives a member Resistance as a status: a character on its
// stored sheet, the skeleton on its spawned one.
func (s *StatusCastOfferSuite) holdResistance(member string) {
	ctx := context.Background()
	held := status.Data{ID: "resistance"}
	if member == "skeleton" {
		data, err := s.sessions.GetSession(ctx, "sess")
		s.Require().NoError(err)
		for i := range data.NPCs {
			if data.NPCs[i].ID == member {
				data.NPCs[i].Statuses = append(data.NPCs[i].Statuses, held)
			}
		}
		s.Require().NoError(s.sessions.SaveSession(ctx, data))
		return
	}
	sheet, err := s.characters.GetCharacter(ctx, member)
	s.Require().NoError(err)
	sheet.Statuses = append(sheet.Statuses, held)
	s.Require().NoError(s.characters.SaveCharacter(ctx, sheet))
}

// holdsResistance reads whether a character still holds Resistance.
func (s *StatusCastOfferSuite) holdsResistance(member string) bool {
	sheet, err := s.characters.GetCharacter(context.Background(), member)
	s.Require().NoError(err)
	return slices.ContainsFunc(sheet.Statuses, func(d status.Data) bool { return d.ID == "resistance" })
}

// bane casts Bane from the bard at targets.
func (s *StatusCastOfferSuite) bane(targets ...string) *session.CastOutput {
	afford, err := s.mgr.Afford(context.Background(), &session.AffordInput{Session: "sess", Member: "bard"})
	s.Require().NoError(err)
	want := refs.Spells.Bane().String()
	id := ""
	for _, row := range afford.Declarations {
		if row.Verb == session.VerbCast && row.Spell != nil && row.Spell.Ref == want {
			id = row.ID
		}
	}
	s.Require().NotEmpty(id, "the bard is offered Bane")
	out, err := s.mgr.Cast(context.Background(), &session.CastInput{
		Session: "sess", Member: "bard", DeclarationID: id, Targets: targets,
	})
	s.Require().NoError(err)
	return out
}

// rows is a member's open REACT rows.
func (s *StatusCastOfferSuite) rows(member string) []session.Declaration {
	rows, err := s.mgr.ReactRowsForTest(context.Background(), "sess", member)
	s.Require().NoError(err)
	return rows
}

// answer answers the fighter's one open window.
func (s *StatusCastOfferSuite) answer(choice session.Answer) {
	rows := s.rows("fighter")
	s.Require().Len(rows, 1, "the fighter is asked")
	_, err := s.mgr.React(context.Background(), &session.ReactInput{
		Session: "sess", Member: "fighter", DeclarationID: rows[0].ID, Answer: choice,
	})
	s.Require().NoError(err)
}

// TestACastsOfferAsksTheSeatedPlayer: Bane's save on the seated fighter
// pauses at Resistance's offer and asks the fighter, not the caster.
func (s *StatusCastOfferSuite) TestACastsOfferAsksTheSeatedPlayer() {
	s.scene(10)
	s.holdResistance("fighter")
	out := s.bane("fighter")
	s.True(out.Posed, "the fighter's save waits on the fighter")
	s.Require().NotNil(out.Roll)
	s.Equal(10, *out.Roll)
	rows := s.rows("fighter")
	s.Require().Len(rows, 1)
	s.Equal(session.SlotNone, rows[0].Slot, "Resistance costs nothing of the turn")
	s.Empty(s.rows("bard"), "the caster is not asked")
}

// TestTakingACastsOfferSpendsTheDie: the fighter's yes joins the die to the
// save and spends it, and the cast finishes.
func (s *StatusCastOfferSuite) TestTakingACastsOfferSpendsTheDie() {
	s.scene(10, 4)
	s.holdResistance("fighter")
	s.True(s.bane("fighter").Posed)
	s.answer(session.Take(""))
	s.Empty(s.rows("fighter"), "the window is closed")
	s.False(s.holdsResistance("fighter"), "the die is spent when it is taken")
}

// TestDecliningACastsOfferKeepsTheDie: the fighter's no finishes the cast
// and keeps the die.
func (s *StatusCastOfferSuite) TestDecliningACastsOfferKeepsTheDie() {
	s.scene(10)
	s.holdResistance("fighter")
	s.True(s.bane("fighter").Posed)
	s.answer(session.Decline())
	s.Empty(s.rows("fighter"), "the window is closed")
	s.True(s.holdsResistance("fighter"), "declining costs nothing")
}

// TestAContestAgainstAnUnseatedMonsterWaitsForNobody: Bane's save on the
// skeleton, which holds Resistance and no player sits at, is answered for:
// the cast finishes in one call and no window opens.
func (s *StatusCastOfferSuite) TestAContestAgainstAnUnseatedMonsterWaitsForNobody() {
	s.scene(10, 4)
	s.holdResistance("skeleton")
	out := s.bane("skeleton")
	s.False(out.Posed, "nobody is asked")
	s.Require().NotNil(out.Saved, "the cast finished")
	s.Empty(s.rows("skeleton"))
}
