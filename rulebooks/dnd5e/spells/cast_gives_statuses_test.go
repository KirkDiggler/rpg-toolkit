// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package spells_test

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/weapons"
)

// CastGivesStatusesSuite holds each cast's givings against the rulebook: the
// status it names beside its condition is the rulebook's, and what the
// description supplies, with what the courier fills (the giver, the other
// party, the chosen option, the casting's link), is everything that status
// asks for.
type CastGivesStatusesSuite struct {
	suite.Suite
}

func TestCastGivesStatusesSuite(t *testing.T) { suite.Run(t, new(CastGivesStatusesSuite)) }

// cast is the cast profile of spell for a DC 13 caster with a club in hand.
func (s *CastGivesStatusesSuite) cast(spell spells.Spell) *actions.CastProfile {
	definition := spells.CastDefinition(spells.CastDefinitionInput{
		Spell: spell, SpellSaveDC: 13, SpellAttackBonus: 5, SpellcastingAbility: abilities.WIS,
		HeldWeapons: []spells.HeldWeapon{{Slot: "main_hand", ItemID: "club-1", WeaponID: weapons.Club, Name: "Club"}},
	})
	s.Require().NotNil(definition, "%s has no cast", spell)
	s.Require().NoError(definition.Validate())
	return definition.Cast
}

// give gives one effect's status the way the courier does: its With, then
// the other party under CounterpartHole, the option's additions, and the
// giver, which every giving may carry. The casting's link is the courier's to
// set on what it holds, so it is not asked of Give.
func (s *CastGivesStatusesSuite) give(effect actions.CastEffect, option string) status.Data {
	s.Require().NotNil(effect.Status, "the effect gives no status")
	with := map[string]any{status.GiverHole: "cleric-1"}
	for name, value := range effect.Status.With {
		with[name] = value
	}
	if effect.CounterpartHole != "" {
		with[effect.CounterpartHole] = "goblin-1"
	}
	for name, value := range effect.WithByOption[option] {
		with[name] = value
	}
	return s.giveWith(effect.Status.ID, with)
}

// giveWith gives the rulebook status id with with from the rulebook game.
func (s *CastGivesStatusesSuite) giveWith(id string, with map[string]any) status.Data {
	out, err := status.RulebookGame().Give(&status.GiveInput{ID: id, With: with})
	s.Require().NoError(err, "%s", id)
	data, err := status.ToData(out.Status)
	s.Require().NoError(err)
	return data
}

// concentrates asserts profile gives its caster concentrating, saved with
// Constitution and saying which spell it keeps up (the spell's ref and
// catalogue name), and that, given under the casting's link, it holds that
// link and the spell reads back ([status.ConcentratingOn]).
func (s *CastGivesStatusesSuite) concentrates(spell spells.Spell, profile *actions.CastProfile) {
	s.Require().NotNil(profile.Concentrating, "a concentration spell gives concentrating")
	s.Equal(status.ConcentratingID, profile.Concentrating.ID)
	ref := refs.Spells.ByID(string(spell))
	s.Require().NotNil(ref)
	s.Equal(map[string]any{status.AbilityHole: string(abilities.CON),
		status.ConcentratingSpellRef: ref.String(), status.ConcentratingSpellName: spells.Name(spell)}, profile.Concentrating.With)
	with := map[string]any{status.LinkHole: "cast-1"}
	for name, value := range profile.Concentrating.With {
		with[name] = value
	}
	data := s.giveWith(profile.Concentrating.ID, with)
	s.Equal(status.ConcentratingID, data.ID)
	s.Equal("cast-1", data.With[status.LinkHole])
	onRef, onName, ok := status.ConcentratingOn(data)
	s.True(ok)
	s.Equal(ref.String(), onRef)
	s.Equal(spells.Name(spell), onName)
}

func (s *CastGivesStatusesSuite) TestBladeWardGivesTwoTurnEnds() {
	profile := s.cast(spells.BladeWard)
	s.Equal(actions.CastRecipientCaster, profile.Effects[0].Recipient)
	data := s.give(profile.Effects[0], "")
	s.Equal("blade_ward", data.ID)
	s.Equal(spells.BladeWardTurnEnds, data.With[status.NumberTurnEnds])
	s.Equal(map[string]int{"turns": spells.BladeWardTurnEnds}, data.Have)
}

func (s *CastGivesStatusesSuite) TestCommandGivesOneTurnEndAndTheWord() {
	profile := s.cast(spells.Command)
	for _, word := range []string{spells.CommandWordApproach, spells.CommandWordFlee, spells.CommandWordGrovel} {
		data := s.give(profile.Effects[0], word)
		s.Equal("commanded", data.ID)
		s.Equal(word, data.With[spells.CommandWordParameter])
		s.Equal(spells.CommandTurnEnds, data.With[status.NumberTurnEnds])
		s.Equal("cleric-1", data.With[status.GiverHole], "the words are measured from whoever gave them")
	}
}

func (s *CastGivesStatusesSuite) TestSanctuaryGivesTheCastersSaveDCThenItsImmunity() {
	profile := s.cast(spells.Sanctuary)
	ward, immune := profile.Effects[0], profile.Effects[1]
	data := s.give(ward, "")
	s.Equal("sanctuary", data.ID)
	s.Equal(13, data.With[status.NumberCasterSaveDC], "the caster's DC, which the attacker saves against")
	s.concentrates(spells.Sanctuary, profile)
	s.Equal("sanctuary_immune", s.give(immune, "").ID, "the immunity is given after the ward it would stop")
	s.True(immune.IndependentDuration, "the immunity keeps its own count, under no link")
}

func (s *CastGivesStatusesSuite) TestShillelaghGivesItsHandItemAndAbility() {
	data := s.give(s.cast(spells.Shillelagh).Effects[0], "")
	s.Equal("shillelagh", data.ID)
	s.Equal("main_hand", data.With["slot"])
	s.Equal("club-1", data.With["item"])
	s.Equal(string(abilities.WIS), data.With["ability"])
}

func (s *CastGivesStatusesSuite) TestShillelaghWithTwoClubsLetsTheOptionNameTheHand() {
	definition := spells.CastDefinition(spells.CastDefinitionInput{
		Spell: spells.Shillelagh, SpellcastingAbility: abilities.WIS,
		HeldWeapons: []spells.HeldWeapon{
			{Slot: "main_hand", ItemID: "club-1", WeaponID: weapons.Club, Name: "Club"},
			{Slot: "off_hand", ItemID: "club-2", WeaponID: weapons.Club, Name: "Club"},
		},
	})
	s.Require().NotNil(definition)
	s.Require().NoError(definition.Validate())
	data := s.give(definition.Cast.Effects[0], "off_hand")
	s.Equal("off_hand", data.With["slot"])
	s.Equal("club-2", data.With["item"])
	s.Equal(string(abilities.WIS), data.With["ability"])
}

func (s *CastGivesStatusesSuite) TestTrueStrikeGivesTheCasterItsTarget() {
	profile := s.cast(spells.TrueStrike)
	s.concentrates(spells.TrueStrike, profile)
	s.Equal(actions.CastRecipientCaster, profile.Effects[0].Recipient)
	data := s.give(profile.Effects[0], "")
	s.Equal("true_strike", data.ID)
	s.Equal("goblin-1", data.With[spells.TrueStrikeTargetHole])
}

func (s *CastGivesStatusesSuite) TestGuidingBoltLightsWhatItHits() {
	hits := s.cast(spells.GuidingBolt).Attack.OnHitStatuses
	s.Require().NotEmpty(hits)
	data := s.give(actions.CastEffect{Status: &hits[0]}, "")
	s.Equal("guiding_bolt", data.ID)
	s.Equal("cleric-1", data.With[status.GiverHole], "its clock is the caster's turns")
}

func (s *CastGivesStatusesSuite) TestViciousMockeryGivesItsStatusAlone() {
	profile := s.cast(spells.ViciousMockery)
	s.Equal(actions.CastRecipientTarget, profile.Effects[0].Recipient)
	s.Equal("vicious_mockery", s.give(profile.Effects[0], "").ID)
}

func (s *CastGivesStatusesSuite) TestConcentrationSpellsGiveTheirsThenConcentrating() {
	for spell, want := range map[spells.Spell]struct {
		id        string
		recipient actions.CastRecipient
	}{
		spells.Bless:         {"blessed", actions.CastRecipientTarget},
		spells.Bane:          {"baned", actions.CastRecipientTarget},
		spells.ShieldOfFaith: {"shield_of_faith", actions.CastRecipientTarget},
		spells.FaerieFire:    {"faerie_fire", actions.CastRecipientTarget},
		spells.DivineFavor:   {"divine_favor", actions.CastRecipientCaster},
		spells.Guidance:      {"guided", actions.CastRecipientTarget},
		spells.Resistance:    {"resistance", actions.CastRecipientTarget},
	} {
		s.Run(string(spell), func() {
			profile := s.cast(spell)
			s.concentrates(spell, profile)
			s.Equal(want.recipient, profile.Effects[0].Recipient)
			data := s.give(profile.Effects[0], "")
			s.Equal(want.id, data.ID)
		})
	}
}

// No cast gives a condition: each effect gives a status and none of a
// condition's words, a hit gives no condition, no recipient is refused by a
// condition it holds, and every concentration spell that gives a status
// gives concentrating too.
func (s *CastGivesStatusesSuite) TestNothingACastGivesIsACondition() {
	for id := range spells.SpellData {
		definition := spells.CastDefinition(spells.CastDefinitionInput{
			Spell: id, SpellSaveDC: 13, SpellAttackBonus: 5, SpellcastingAbility: abilities.WIS,
			HeldWeapons: []spells.HeldWeapon{{Slot: "main_hand", ItemID: "club-1", WeaponID: weapons.Club, Name: "Club"}},
		})
		if definition == nil {
			continue
		}
		profile := definition.Cast
		var gives []status.Data
		for index, effect := range profile.Effects {
			s.NotNil(effect.Status, "%s effect %d gives no status", id, index)
			s.Zero(effect.Ref, "%s effect %d gives a condition", id, index)
			s.Empty(effect.Parameters, "%s effect %d", id, index)
			s.Empty(effect.CounterpartKey, "%s effect %d", id, index)
			s.Empty(effect.OptionKey, "%s effect %d", id, index)
			s.Empty(effect.SaveDCKey, "%s effect %d", id, index)
			if effect.Status != nil {
				gives = append(gives, status.Data{ID: effect.Status.ID})
			}
		}
		for _, giving := range []*actions.StatusGiving{profile.Concentrating, profile.Lasting} {
			if giving != nil {
				gives = append(gives, status.Data{ID: giving.ID})
			}
		}
		if profile.Area != nil && profile.Area.Place != nil {
			gives = append(gives, status.Data{ID: profile.Area.Place.Status.ID})
		}
		// A held id the game does not have loads inert, so a typo here
		// would go quiet: every id a cast gives is the rulebook's.
		s.Nil(status.RulebookGame().Unknown(gives), "%s gives an id the rulebook does not have", id)
		if profile.Attack != nil {
			s.Empty(profile.Attack.OnHit, "%s: a hit gives no condition", id)
		}
	}
}

// Each maintained spell gives its caster spell_lasting with its time in
// rounds, one minute ten, no casting turn added (rpg-project#1932: a count
// on the caster's clock); fog cloud's place lasts its hour. True strike and
// blade ward count their caster's own turn ends on their statuses and give
// none; a spell with no duration gives none.
func (s *CastGivesStatusesSuite) TestMaintainedSpellsGiveTheirCasterOneLasting() {
	for spell, rounds := range map[spells.Spell]int{
		spells.Bless: 10, spells.Bane: spells.BaneRounds, spells.FaerieFire: 10, spells.DivineFavor: 10,
		spells.ShieldOfFaith: 100, spells.Sanctuary: spells.SanctuaryRounds, spells.Guidance: spells.GuidanceRounds,
		spells.Resistance: spells.ResistanceRounds, spells.FogCloud: 600,
	} {
		profile := s.cast(spell)
		s.Require().NotNil(profile.Lasting, "%s", spell)
		s.Equal(status.SpellLastingID, profile.Lasting.ID, "%s", spell)
		s.Equal(map[string]any{status.NumberRounds: rounds}, profile.Lasting.With, "%s", spell)
		data := s.giveWith(profile.Lasting.ID, map[string]any{status.LinkHole: "cast-1", status.NumberRounds: rounds})
		s.Empty(data.Have, "%s: the count is the host's, not a pool", spell)
	}
	s.Equal(10, spells.BaneRounds)
	s.Equal(10, spells.SanctuaryRounds)
	s.Equal(10, spells.GuidanceRounds)
	s.Equal(10, spells.ResistanceRounds)
	s.Nil(s.cast(spells.TrueStrike).Lasting, "true strike counts its own turn ends")
	s.Nil(s.cast(spells.BladeWard).Lasting, "blade ward counts its own turn ends")
	s.Nil(s.cast(spells.ViciousMockery).Lasting)
}

// True strike's status carries its own count of its caster's turn ends,
// TrueStrikeTurnEnds, as blade ward's does.
func (s *CastGivesStatusesSuite) TestTrueStrikeGivesItsTurnEndsOnItsStatus() {
	profile := s.cast(spells.TrueStrike)
	s.Require().Len(profile.Effects, 1)
	s.Equal(map[string]any{status.NumberTurnEnds: spells.TrueStrikeTurnEnds}, profile.Effects[0].Status.With)
	s.Require().NotNil(profile.Concentrating, "still concentration")
}

// A cast refuses where one of its effects' statuses is refused a second
// giving: the courier asks RefusesGiving of each effect's status against
// that effect's recipient, before anything is paid, so no effect needs
// marking as the main one. Over the catalogue, the statuses that can
// refuse are Guidance's and Resistance's dice and Sanctuary's immunity;
// every other effect's status is given again.
func (s *CastGivesStatusesSuite) TestTheStatusesACastCanBeRefusedOn() {
	game := status.RulebookGame()
	refusing := map[string]bool{}
	for id := range spells.SpellData {
		definition := spells.CastDefinition(spells.CastDefinitionInput{
			Spell: id, SpellSaveDC: 13, SpellAttackBonus: 5, SpellcastingAbility: abilities.WIS,
			HeldWeapons: []spells.HeldWeapon{{Slot: "main_hand", ItemID: "club-1", WeaponID: weapons.Club, Name: "Club"}},
		})
		if definition == nil {
			continue
		}
		for _, effect := range definition.Cast.Effects {
			if effect.Status == nil {
				continue
			}
			_, refused, err := game.RefusesGiving([]status.Data{{ID: effect.Status.ID}}, effect.Status.ID)
			s.Require().NoError(err, "%s: %s", id, effect.Status.ID)
			if refused {
				refusing[effect.Status.ID] = true
			}
		}
	}
	s.Equal(map[string]bool{"guided": true, "resistance": true, "sanctuary_immune": true}, refusing)
}

// A sanctuary cast at a creature still under its cooldown is refused
// whole before anything is paid, as RecipientBlockedBy once refused it:
// every giving the cast makes to its target is refused by what the target
// holds ([status.Game.RefusesGiving]), the ward by the cooldown that stops
// it and the cooldown by its own again, in the cooldown's words. A target
// without the cooldown is refused nothing.
func (s *CastGivesStatusesSuite) TestASanctuaryAtAnImmuneTargetIsRefusedBeforePayment() {
	game := status.RulebookGame()
	cooldown, err := game.Give(&status.GiveInput{ID: "sanctuary_immune", With: map[string]any{"giver": "cleric-a"}})
	s.Require().NoError(err)
	saved, err := status.ToData(cooldown.Status)
	s.Require().NoError(err)
	immune := []status.Data{saved}

	definition := spells.CastDefinition(spells.CastDefinitionInput{Spell: spells.Sanctuary, SpellSaveDC: 13})
	s.Require().NotNil(definition)
	var givings []string
	for _, effect := range definition.Cast.Effects {
		if effect.Recipient != actions.CastRecipientTarget || effect.Status == nil {
			continue
		}
		givings = append(givings, effect.Status.ID)
		words, refused, err := game.RefusesGiving(immune, effect.Status.ID)
		s.Require().NoError(err, effect.Status.ID)
		s.True(refused, "%s is refused to an immune target", effect.Status.ID)
		s.Equal("cannot receive another Sanctuary yet", words)

		_, refused, err = game.RefusesGiving(nil, effect.Status.ID)
		s.Require().NoError(err)
		s.False(refused, "%s is not refused to a target without the cooldown", effect.Status.ID)
	}
	s.ElementsMatch([]string{"sanctuary", "sanctuary_immune"}, givings, "the ward and its cooldown")
}
