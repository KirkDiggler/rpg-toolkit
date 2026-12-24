// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/saves"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
)

// sheetOf is the sheet out wrote back for id.
func (s *CastStatusTestSuite) sheetOf(out *Output, id string) *character.Data {
	for _, ch := range out.DirtyCharacters {
		if ch.ID == id {
			return ch
		}
	}
	s.Require().Failf("no sheet written back", "for %s", id)
	return nil
}

// area is one area cast of spell by the cleric over members.
func (s *CastStatusTestSuite) area(spell spells.Spell, members []string, roller dice.Roller, cast ...Participant) (*Output, error) {
	d := spells.CastDefinition(spells.CastDefinitionInput{Spell: spell, SpellSaveDC: castStatusDC})
	machine, err := NewAction(&ActionInput{Definition: *d, AttackerID: courierClericID, AreaMembers: members, Roller: roller})
	s.Require().NoError(err)
	return s.scenes.resolveWith(machine, roller, cast...)
}

func (s *CastStatusTestSuite) TestTollTheDeadDealsItsDamageOnAFailedSave() {
	party := s.party(nil)
	before := party[0].Character.HitPoints
	out, err := s.castIn(spells.TollTheDead, "", []string{heroID}, "", facedRoller{d20: 2, other: 3}, party...)
	s.Require().NoError(err)

	target := s.castOf(out).Targets[0]
	s.Require().NotNil(target.Save)
	s.False(target.Save.Succeeded)
	s.Equal([]ImposedEffectKind{ImposedDamage}, kinds(target.Applied))
	s.Equal(3, target.Applied[0].Amount, "one d8 at 3")
	s.Equal(before-3, s.sheetOf(out, heroID).HitPoints, "the sheet took it")
	s.Equal(target.Applied, target.Save.Imposed)
}

func (s *CastStatusTestSuite) TestTollTheDeadRingsLouderForTheInjured() {
	party := s.party(nil)
	party[0].Character.HitPoints = party[0].Character.MaxHitPoints - 1
	out, err := s.castIn(spells.TollTheDead, "", []string{heroID}, "", facedRoller{d20: 2, other: 5}, party...)
	s.Require().NoError(err)
	target := s.castOf(out).Targets[0]
	s.Equal("1d12 necrotic damage", target.Applied[0].Description, "the injured take the bigger die")
}

func (s *CastStatusTestSuite) TestAMadeSaveAgainstTollTheDeadDealsNothing() {
	party := s.party(nil)
	before := party[0].Character.HitPoints
	out, err := s.castIn(spells.TollTheDead, "", []string{heroID}, "", facedRoller{d20: 20, other: 3}, party...)
	s.Require().NoError(err)
	target := s.castOf(out).Targets[0]
	s.True(target.Save.Succeeded)
	s.Empty(target.Applied)
	for _, ch := range out.DirtyCharacters {
		if ch.ID == heroID {
			s.Equal(before, ch.HitPoints)
		}
	}
}

func (s *CastStatusTestSuite) TestThunderwaveHalvesOnAMadeSaveAndPushesOnAFailedOne() {
	out, err := s.area(spells.Thunderwave, []string{heroID}, facedRoller{d20: 20, other: 3}, s.party(nil)...)
	s.Require().NoError(err)
	made := s.castOf(out).Targets[0]
	s.True(made.Save.Succeeded)
	s.Equal([]ImposedEffectKind{ImposedDamage}, kinds(made.Applied), "half the damage and no push")
	s.Equal(3, made.Applied[0].Amount, "two d8 at 3 is 6, halved")

	out, err = s.area(spells.Thunderwave, []string{heroID}, facedRoller{d20: 2, other: 3}, s.party(nil)...)
	s.Require().NoError(err)
	failed := s.castOf(out).Targets[0]
	s.False(failed.Save.Succeeded)
	s.Equal([]ImposedEffectKind{ImposedDamage, ImposedMove}, kinds(failed.Applied), "the damage, then the push")
	s.Equal(6, failed.Applied[0].Amount)
	s.Equal(courierClericID, failed.Applied[1].Move.AnchorID)
}

func (s *CastStatusTestSuite) TestDissonantWhispersChargesTheFleeingTargetsReaction() {
	party := s.party(nil)
	party[0].Character.ActionEconomy = &character.ActionEconomyData{TurnNumber: 1, ReactionsRemaining: 1}
	out, err := s.castIn(spells.DissonantWhispers, "", []string{heroID}, "", facedRoller{d20: 2, other: 1}, party...)
	s.Require().NoError(err)
	target := s.castOf(out).Targets[0]
	s.Equal([]ImposedEffectKind{ImposedDamage, ImposedMove}, kinds(target.Applied))
	s.Equal(combatActions.PaysReaction, target.Applied[1].Move.Pays)
	s.Empty(target.Applied[1].NotTaken, "the hero had a reaction to pay with")
	s.Equal(0, s.sheetOf(out, heroID).ActionEconomy.ReactionsRemaining, "and paid it through the sheet")
}

func (s *CastStatusTestSuite) TestDissonantWhispersWithNoReactionToSpendIsDescribedNotTaken() {
	out, err := s.castIn(spells.DissonantWhispers, "", []string{heroID}, "", facedRoller{d20: 2, other: 1}, s.party(nil)...)
	s.Require().NoError(err)
	target := s.castOf(out).Targets[0]
	s.Require().Equal([]ImposedEffectKind{ImposedDamage, ImposedMove}, kinds(target.Applied))
	s.Equal(noReactionToSpend, target.Applied[1].NotTaken)
}

func (s *CastStatusTestSuite) TestHealingWordHealsTheWoundedAndReadsTheSheetBack() {
	party := s.party(nil)
	hero := party[0].Character
	hero.HitPoints = hero.MaxHitPoints - 10
	out, err := s.castIn(spells.HealingWord, "", []string{heroID}, "", facedRoller{d20: 10, other: 3}, party...)
	s.Require().NoError(err)
	target := s.castOf(out).Targets[0]
	s.Require().Equal([]ImposedEffectKind{ImposedHealing}, kinds(target.Applied))
	healed := target.Applied[0]
	s.Equal(hero.MaxHitPoints-10, healed.Before)
	s.Equal(healed.Before+healed.Amount, healed.After)
	s.Positive(healed.Amount)
	s.Equal(healed.After, s.sheetOf(out, heroID).HitPoints)
}

func (s *CastStatusTestSuite) TestSpareTheDyingStabilizesTheDying() {
	party := s.party(nil)
	hero := party[0].Character
	hero.HitPoints = 0
	hero.DeathSaveState = &saves.DeathSaveState{Failures: 1}
	out, err := s.castIn(spells.SpareTheDying, "", []string{heroID}, "", dice.NewRoller(), party...)
	s.Require().NoError(err)
	target := s.castOf(out).Targets[0]
	s.Equal([]ImposedEffectKind{ImposedStabilized}, kinds(target.Applied))
	s.True(s.sheetOf(out, heroID).DeathSaveState.Stabilized)
}

func (s *CastStatusTestSuite) TestSpareTheDyingIsRefusedForTheStandingBeforeAnythingIsCharged() {
	_, err := s.castIn(spells.SpareTheDying, "", []string{heroID}, "", dice.NewRoller(), s.party(nil)...)
	s.Require().ErrorIs(err, ErrBadAction)
}
