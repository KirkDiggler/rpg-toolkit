// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"encoding/json"
	"maps"

	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// ownHoldWords are statuses a holder keeps up by concentrating: bracing,
// its own, which Dodge's giving ends; guarded, kept by its giver, which a
// giving of hush ends on its receiver; and hush.
var ownHoldWords = map[string]string{
	"bracing": `{"name":"Bracing","maintenance":[{"concentration":"constitution"},{"ends_when_given":"dodging"}],"again":"refused"}`,
	"guarded": `{"name":"Guarded","kept_by":"giver","maintenance":[{"concentration":"constitution"},{"ends_when_given":"hush"}],"again":"refused"}`,
	"hush":    `{"name":"Hush","maintenance":[{"ends_on":"rest"}],"again":"refused"}`,
}

// ownHoldGame is the cast site with ownHoldWords compiled into it.
func (s *GiveStatusStatusesTestSuite) ownHoldGame() {
	var site map[string]json.RawMessage
	s.Require().NoError(json.Unmarshal([]byte(castStatusSite), &site))
	for id, words := range ownHoldWords {
		maps.Copy(site, s.compiled(id, words))
	}
	game, err := shapesGame(site, nil)
	s.Require().NoError(err)
	s.scenes.game = game
}

// TestAStatusKeepingItselfUpTellsItsBreakWithItsOwnReason: the hero keeps
// Bracing up by concentrating, and her Dodge gives dodging, which ends
// Bracing. Her hold then ends members_empty, because Bracing was its only
// member; the break is told with the reason Bracing ended, given_dodging,
// in its words, and so is Bracing's removal under it. The break names
// Bracing as its spell and the row tells it again: told twice on an
// ordinary break, a known wart, because the row is the only place
// Bracing's ending reaches a member on a departure, an End and a rest
// (rpg-project#2071: one break, one beat starts in encounter). A kept giving the keeper's record
// ends (the cleric keeping Guarded on the hero, her record ended by a
// giving of hush to her) ends its link: the cleric's hold is told
// given_hush, as the record is, and the hero's Guarded under it let_go,
// its own reason (the record's lets-go), not the break's word.
func (s *GiveStatusStatusesTestSuite) TestAStatusKeepingItselfUpTellsItsBreakWithItsOwnReason() {
	s.ownHoldGame()
	braced, err := s.give(GiveStatusInput{Member: heroID, SourceID: heroID, StatusID: "bracing", ApplicationID: "b-1"}, s.party(nil)...)
	s.Require().NoError(err)
	party := s.party(braced.Resolved)
	party[0].Character.ActionEconomy = &character.ActionEconomyData{
		TurnNumber: 1, ActionsRemaining: 1, BonusActionsRemaining: 1, ReactionsRemaining: 1, MovementRemaining: 30,
	}
	dodge, err := NewActivation(&ActivationInput{MemberID: heroID, Ability: refs.CombatAbilities.Dodge(), Roller: dice.NewRoller(), ApplicationID: "dodge-1"})
	s.Require().NoError(err)
	out, err := s.scenes.resolve(dodge, party...)
	s.Require().NoError(err)
	s.Require().Len(out.ConcentrationBreaks, 1)
	broke := out.ConcentrationBreaks[0]
	s.Equal("Bracing", broke.Spell.Name)
	s.Equal("given_dodging", broke.Reason, "the hold ended because Bracing did, and is told why Bracing did")
	s.Equal("Dodging was given to its holder", broke.Description)
	s.Require().Len(broke.Removed, 1, "Bracing's own row is kept: it is what a departure, an End and a rest tell")
	s.Equal("given_dodging", broke.Removed[0].Reason)
	s.Equal("Dodging was given to its holder", broke.Removed[0].Description)
	s.False(endedHas(out, heroID, status.RefOf("bracing").String()), "told under the break, not again on Ended")

	guarded, err := s.give(GiveStatusInput{Member: heroID, StatusID: "guarded", ApplicationID: "g-1"}, s.party(nil)...)
	s.Require().NoError(err)
	hushed, err := s.give(GiveStatusInput{Member: courierClericID, SourceID: courierClericID, StatusID: "hush", ApplicationID: "h-1"}, s.party(guarded.Resolved)...)
	s.Require().NoError(err)
	s.Require().Len(hushed.Resolved.ConcentrationBreaks, 1)
	s.Equal(courierClericID, string(hushed.Resolved.ConcentrationBreaks[0].Caster))
	s.Equal("given_hush", hushed.Resolved.ConcentrationBreaks[0].Reason,
		"the hold was ended by its keeper's record, which hush ended, and is told why")
	s.Contains(breakRemoved(hushed.Resolved), [3]string{heroID, status.RefOf("guarded").String(), string(status.ReasonLetGo)},
		"the receiver's Guarded, let go by the record, is told under the break with its own reason")
	s.False(endedHas(hushed.Resolved, heroID, status.RefOf("guarded").String()), "and nowhere else")
}

// TestAKeptHoldsBreakRemovesNoBookkeepingRecord: the cleric keeps Guarded
// on the hero by concentrating, and a giving of hush to her ends her
// keeper's record and so her hold. The break's removals are what a sheet
// shows coming off, the hero's Guarded alone: the cleric's record is
// bookkeeping ([status.Game.QuietHeld]) and is in no list of removals.
func (s *GiveStatusStatusesTestSuite) TestAKeptHoldsBreakRemovesNoBookkeepingRecord() {
	s.ownHoldGame()
	guarded, err := s.give(GiveStatusInput{Member: heroID, StatusID: "guarded", ApplicationID: "g-1"}, s.party(nil)...)
	s.Require().NoError(err)
	hushed, err := s.give(GiveStatusInput{Member: courierClericID, SourceID: courierClericID, StatusID: "hush", ApplicationID: "h-1"}, s.party(guarded.Resolved)...)
	s.Require().NoError(err)

	s.Require().Len(hushed.Resolved.ConcentrationBreaks, 1)
	var removed [][2]string
	for _, r := range hushed.Resolved.ConcentrationBreaks[0].Removed {
		removed = append(removed, [2]string{string(r.Address.MemberID), r.Address.StatusRef})
	}
	s.Equal([][2]string{{heroID, status.RefOf("guarded").String()}}, removed,
		"the receiver's Guarded comes off; the keeper's record is not a removal")
}

// TestAKeptGivingIsAppliedWithoutItsKeepersRecord: the cleric gives
// Guarded to the hero and keeps its record. The giving's effects name the
// hero's Guarded (and the cleric's concentrating, her hold, which is no
// bookkeeping); the cleric's record is bookkeeping and is never told as a
// status given.
func (s *GiveStatusStatusesTestSuite) TestAKeptGivingIsAppliedWithoutItsKeepersRecord() {
	s.ownHoldGame()
	guarded, err := s.give(GiveStatusInput{Member: heroID, StatusID: "guarded", ApplicationID: "g-1"}, s.party(nil)...)
	s.Require().NoError(err)

	var applied [][2]string
	for _, e := range guarded.Effects {
		applied = append(applied, [2]string{e.RecipientID, e.Ref.String()})
	}
	s.Contains(applied, [2]string{heroID, status.RefOf("guarded").String()}, "the hero's Guarded is given")
	s.NotContains(applied, [2]string{courierClericID, status.RefOf("guarded" + status.KeptSuffix).String()},
		"the keeper's record is not told as given")
}

// TestAStatusKeepingItselfUpIsToldAsRemovedWhenItsKeeperDeparts: the hero
// keeps Bracing up by concentrating and leaves the run. The break names
// Bracing as its spell, and Bracing's own row under it is kept, worded:
// a departure's Ended is built from the break's Removed, and the break
// carries no channel of its own there, so without the row no member would
// be told Bracing ended (rpg-toolkit#3254's review, blocker).
func (s *GiveStatusStatusesTestSuite) TestAStatusKeepingItselfUpIsToldAsRemovedWhenItsKeeperDeparts() {
	s.ownHoldGame()
	braced, err := s.give(GiveStatusInput{Member: heroID, SourceID: heroID, StatusID: "bracing", ApplicationID: "b-1"}, s.party(nil)...)
	s.Require().NoError(err)
	party := s.party(braced.Resolved)

	out, err := Depart(s.ctx, &DepartInput{Character: party[0].Character, Others: party[1:], Game: s.scenes.game})
	s.Require().NoError(err)
	s.Require().Len(out.ConcentrationBreaks, 1)
	broke := out.ConcentrationBreaks[0]
	s.Equal("Bracing", broke.Spell.Name)
	s.Require().Len(broke.Removed, 1, "Bracing's ending is told as a removal")
	s.Equal("Bracing", broke.Removed[0].Name)
	s.Equal(DepartedReason, broke.Removed[0].Reason)
	s.Equal("the one holding or keeping it left the run", broke.Removed[0].Description)
}
