// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package spells_test

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/weapons"
)

// CastGivesStatusesSuite holds each cast's givings against the rulebook: the
// status it names is the rulebook's, and what the description supplies,
// with what the courier fills (the giver, the other party, the chosen
// option, the casting's link), is everything that status asks for.
type CastGivesStatusesSuite struct {
	suite.Suite
	game *status.Game
}

func TestCastGivesStatusesSuite(t *testing.T) { suite.Run(t, new(CastGivesStatusesSuite)) }

func (s *CastGivesStatusesSuite) SetupTest() {
	game, err := status.NewGame(&status.GameInput{Rulebook: status.Rulebook()})
	s.Require().NoError(err)
	s.game = game
}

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
// the other party under CounterpartKey, the option's additions, and the
// giver, which every giving may carry. The casting's link is the courier's to
// set on what it holds, so it is not asked of Give.
func (s *CastGivesStatusesSuite) give(effect actions.CastEffect, option string) status.Data {
	s.Require().NotNil(effect.Status, "the effect gives no status")
	with := map[string]any{status.GiverHole: "cleric-1"}
	for name, value := range effect.Status.With {
		with[name] = value
	}
	if effect.CounterpartKey != "" {
		with[effect.CounterpartKey] = "goblin-1"
	}
	for name, value := range effect.WithByOption[option] {
		with[name] = value
	}
	out, err := s.game.Give(&status.GiveInput{ID: effect.Status.ID, With: with})
	s.Require().NoError(err, "%s", effect.Status.ID)
	data, err := status.ToData(out.Status)
	s.Require().NoError(err)
	return data
}

// concentrates asserts a concentration spell's last giving is concentrating
// on its caster, saved with Constitution. Concentrating is not yet a
// rulebook status, so it is asserted by its giving, not given.
func (s *CastGivesStatusesSuite) concentrates(profile *actions.CastProfile) []actions.CastEffect {
	last := profile.Effects[len(profile.Effects)-1]
	s.Equal(actions.CastRecipientCaster, last.Recipient)
	s.Require().NotNil(last.Status)
	s.Equal(status.ConcentratingID, last.Status.ID)
	s.Equal(map[string]any{status.AbilityHole: string(abilities.CON)}, last.Status.With)
	return profile.Effects[:len(profile.Effects)-1]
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
	givings := s.concentrates(s.cast(spells.Sanctuary))
	ward, immune := givings[0], givings[1]
	data := s.give(ward, "")
	s.Equal("sanctuary", data.ID)
	s.Equal(13, data.With[status.NumberSaveDC], "the caster's DC, which the attacker saves against")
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
	givings := s.concentrates(profile)
	s.Equal(actions.CastRecipientCaster, givings[0].Recipient)
	data := s.give(givings[0], "")
	s.Equal("true_strike", data.ID)
	s.Equal("goblin-1", data.With[spells.TrueStrikeTargetParameter])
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
			givings := s.concentrates(s.cast(spell))
			s.Require().NotEmpty(givings, "the spell's own giving comes before concentrating")
			s.Equal(want.recipient, givings[0].Recipient)
			data := s.give(givings[0], "")
			s.Equal(want.id, data.ID)
		})
	}
}
