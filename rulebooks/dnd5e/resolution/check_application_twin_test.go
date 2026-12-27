// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/skills"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// check_application_twin_test.go is the statuses twin of
// check_application_test.go and equip_application_test.go: a check, and an
// equip, load and save everyone their outcome touches. Every cast is a real
// Guidance cast on the statuses path (the cleric casts, the hero receives),
// so the sheets hold exactly what the courier writes.

// twinGuidanceLink is the link the twins' Guidance is cast under.
const twinGuidanceLink = "guide-1"

// twinGuided is the party after the cleric casts Guidance on target.
func (s *CastStatusTestSuite) twinGuided(target string) []Participant {
	out, err := s.castIn(spells.Guidance, twinGuidanceLink, []string{target}, "", dice.NewRoller(), s.party(nil)...)
	s.Require().NoError(err)
	s.Require().Contains(links(statusesOf(out, courierClericID)), status.ConcentratingID, "the cleric keeps the cast up")
	return s.party(out)
}

// twinFailingCheck is the hero's Perception check against DC 10 on a 3,
// with the cleric handed in, asked of nobody, so an offer pauses it.
func (s *CastStatusTestSuite) twinFailingCheck(hero *character.Data, others ...Participant) *CheckOutput {
	out, err := MakeCheck(s.ctx, &CheckInput{
		Character: hero, Others: others, Game: s.scenes.game,
		Approaches: []encounter.CheckApproach{route(skills.Perception, 10)},
		Roller:     &d20Script{d20s: []int{3}, other: 2},
	})
	s.Require().NoError(err)
	s.Empty(unrecordable(out), "encounter would refuse to record the check's roll")
	return out
}

// twinAnswer resumes paused with a, the same sheets handed in again.
func (s *CastStatusTestSuite) twinAnswer(paused *CheckOutput, a Answer, hero *character.Data, others ...Participant) *CheckOutput {
	out, err := ResumeCheck(s.ctx, &CheckResumeInput{
		Pause: *paused.Posed, Answer: a, Character: hero, Others: others, Game: s.scenes.game,
		Roller: &d20Script{other: 2},
	})
	s.Require().NoError(err)
	s.Empty(unrecordable(out), "encounter would refuse to record the check's roll")
	return out
}

// twinSaved is the sheet out handed back for id, or nil.
func twinSaved(out *CheckOutput, id string) *character.Data {
	for _, sheet := range out.DirtyCharacters {
		if sheet.ID == id {
			return sheet
		}
	}
	return nil
}

// twinAfter is the sheet the host holds once the check is done.
func twinAfter(out *CheckOutput, before *character.Data) *character.Data {
	if saved := twinSaved(out, before.ID); saved != nil {
		return saved
	}
	if out.DirtyCharacter != nil && out.DirtyCharacter.ID == before.ID {
		return out.DirtyCharacter
	}
	return before
}

// twinBindsTogether loads the sheets fresh from the game and attaches them
// together, as the next command that touches either would.
func (s *CastStatusTestSuite) twinBindsTogether(sheets ...*character.Data) {
	surf := newSurface(events.NewEventBus())
	_, err := attachAll(s.ctx, surf, &attachAllInput{
		Participants: participantsOf(sheets), Roller: refusingRoller{}, Game: s.scenes.game,
	})
	s.Require().NoError(err, "the sheets attach together")
	s.Require().NoError(surf.teardown(s.ctx))
}

// TestTwinSpendingACastsDieLeavesBothSheetsBindable twins
// TestSpendingACastsDieLeavesBothSheetsBindable: the hero spends the die the
// cleric's cast keeps up, and afterwards both sheets attach together.
func (s *CastStatusTestSuite) TestTwinSpendingACastsDieLeavesBothSheetsBindable() {
	party := s.twinGuided(heroID)
	hero, cleric := party[0].Character, party[2]
	posed := s.twinFailingCheck(hero, cleric)
	s.Require().NotNil(posed.Posed, "Guidance is offered")

	out := s.twinAnswer(posed, Take(""), hero, cleric)

	s.Require().NotNil(out.Result)
	s.twinBindsTogether(twinAfter(out, hero), twinAfter(out, cleric.Character))
}

// TestTwinSpendingTheDieEndsTheCastAndSavesTheCaster twins
// TestSpendingTheDieEndsTheCastAndSavesTheCaster: the cleric's sheet comes
// back no longer concentrating on the cast, and the hero's with no Guidance.
func (s *CastStatusTestSuite) TestTwinSpendingTheDieEndsTheCastAndSavesTheCaster() {
	party := s.twinGuided(heroID)
	hero, cleric := party[0].Character, party[2]
	posed := s.twinFailingCheck(hero, cleric)
	s.Require().NotNil(posed.Posed)

	out := s.twinAnswer(posed, Take(""), hero, cleric)

	savedCleric := twinSaved(out, courierClericID)
	s.Require().NotNil(savedCleric, "the caster's sheet changed, so it comes back to be saved")
	s.NotContains(links(savedCleric.Statuses), status.ConcentratingID, "the caster is no longer concentrating")
	s.NotContains(links(savedCleric.Statuses), status.SpellLastingID, "the cast has ended")
	s.NotContains(links(twinSaved(out, heroID).Statuses), "guided", "the hero's die is spent")
	s.Equal(out.DirtyCharacter, twinSaved(out, heroID), "DirtyCharacter is still the checker's own sheet")
	s.twinBindsTogether(savedCleric, twinSaved(out, heroID))
}

// TestTwinKeepingTheDieChangesNeitherSheet twins
// TestKeepingTheDieChangesNeitherSheet: nothing is spent, so nothing is saved.
func (s *CastStatusTestSuite) TestTwinKeepingTheDieChangesNeitherSheet() {
	party := s.twinGuided(heroID)
	hero, cleric := party[0].Character, party[2]
	posed := s.twinFailingCheck(hero, cleric)
	s.Require().NotNil(posed.Posed)

	out := s.twinAnswer(posed, Decline(), hero, cleric)

	s.Require().NotNil(out.Result)
	s.Nil(twinSaved(out, courierClericID), "the caster's cast is untouched")
	s.Empty(out.DirtyCharacters)
}

// TestTwinACheckThatPosesNothingTouchesNobodyElse twins
// TestACheckThatPosesNothingTouchesNobodyElse: the cleric keeps Guidance on
// herself, the hero holds nothing, and the hero's check finishes at once.
func (s *CastStatusTestSuite) TestTwinACheckThatPosesNothingTouchesNobodyElse() {
	party := s.twinGuided(courierClericID)
	s.Require().Empty(party[0].Character.Statuses, "the hero holds nothing")

	out := s.twinFailingCheck(party[0].Character, party[2])

	s.Nil(out.Posed)
	s.Require().NotNil(out.Result)
	s.Nil(twinSaved(out, courierClericID))
	s.Empty(out.DirtyCharacters)
}

// TestTwinTwoQuestionsInTurnLeaveBothSheetsRight twins
// TestTwoQuestionsInTurnLeaveBothSheetsRight: the hero holds a bard's
// inspiration beside the cleric's Guidance, so two offers are asked in turn,
// the cleric handed in at both resumes; both are taken, the cast ends with
// its last die, and both sheets attach together.
func (s *CastStatusTestSuite) TestTwinTwoQuestionsInTurnLeaveBothSheetsRight() {
	party := s.twinGuided(heroID)
	hero, cleric := party[0].Character, party[2]
	hero.Statuses = append(hero.Statuses, status.Data{ID: "inspired", With: map[string]any{"die": "1d6"}})
	posed := s.twinFailingCheck(hero, cleric)
	s.Require().NotNil(posed.Posed, "the first offer is asked")
	first := posed.Posed.Ask.Offer.Ref.String()

	one := s.twinAnswer(posed, Take(""), hero, cleric)
	s.Require().NotNil(one.Posed, "3 and a 2 still miss DC 10, so the second is asked")
	s.NotEqual(first, one.Posed.Ask.Offer.Ref.String(), "a different offer the second time")

	savedHero, savedCleric := twinAfter(one, hero), twinAfter(one, cleric.Character)
	two := s.twinAnswer(one, Take(""), savedHero, Participant{Character: savedCleric})

	s.Require().NotNil(two.Result)
	endHero, endCleric := twinAfter(two, savedHero), twinAfter(two, savedCleric)
	s.twinBindsTogether(endHero, endCleric)
	s.NotContains(links(endCleric.Statuses), status.ConcentratingID, "the cast ended with its last die")
	s.NotContains(links(endHero.Statuses), "guided")
	s.NotContains(links(endHero.Statuses), "inspired")
}

// twinClericWithASword is the cleric, after a real Guidance cast on the hero,
// handed a longsword to put in her main hand.
func (s *CastStatusTestSuite) twinClericWithASword() (cleric, hero *character.Data) {
	party := s.twinGuided(heroID)
	cleric, hero = party[2].Character, party[0].Character
	cleric.Inventory = append(cleric.Inventory,
		character.InventoryItemData{Type: shared.EquipmentTypeWeapon, ID: eqLongsword, Quantity: 1})
	return cleric, hero
}

// TestTwinACasterKeepingGuidanceOnAnotherEquips twins
// TestACasterKeepingGuidanceOnAnotherEquips: with the hero handed in, the
// cleric's equip succeeds and both sheets attach together afterwards.
func (s *CastStatusTestSuite) TestTwinACasterKeepingGuidanceOnAnotherEquips() {
	cleric, hero := s.twinClericWithASword()

	out, err := Equip(s.ctx, &EquipInput{
		Character: cleric, Others: participantsOf([]*character.Data{hero}), Game: s.scenes.game,
		Slot: character.SlotMainHand, ItemID: eqLongsword,
	})
	s.Require().NoError(err)

	s.Equal(eqLongsword, out.Character.EquipmentSlots.Get(character.SlotMainHand))
	s.twinBindsTogether(out.Character, hero)
}

// TestTwinEquippingChangesNothingOfTheOthers twins
// TestEquippingChangesNothingOfTheOthers: the hero is attached but untouched,
// so only the equipper comes back to be saved, still keeping her cast.
func (s *CastStatusTestSuite) TestTwinEquippingChangesNothingOfTheOthers() {
	cleric, hero := s.twinClericWithASword()

	out, err := Equip(s.ctx, &EquipInput{
		Character: cleric, Others: participantsOf([]*character.Data{hero}), Game: s.scenes.game,
		Slot: character.SlotMainHand, ItemID: eqLongsword,
	})
	s.Require().NoError(err)

	s.Require().Len(out.DirtyCharacters, 1)
	s.Equal(courierClericID, out.DirtyCharacters[0].ID)
	s.Equal(twinGuidanceLink, links(out.DirtyCharacters[0].Statuses)[status.ConcentratingID],
		"the equipper's cast is still on her sheet")
}

// participantsOf is each sheet as a participant, in order.
func participantsOf(sheets []*character.Data) []Participant {
	var out []Participant
	for _, sheet := range sheets {
		out = append(out, Participant{Character: sheet})
	}

	return out
}
