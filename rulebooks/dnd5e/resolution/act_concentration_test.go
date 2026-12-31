// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// stormedBlessing is the blessed party with the hero holding Wrath of the
// Storm and a reaction to spend on it.
func (s *CastStatusTestSuite) stormedBlessing() []Participant {
	party := s.blessed()
	wrath := status.Data{ID: "wrath_of_the_storm", With: map[string]any{"save_dc": 13}}
	for i := range party {
		if ch := party[i].Character; ch != nil && ch.ID == heroID {
			ch.Statuses = append(ch.Statuses, wrath)
			withPool(ch, stormUses, 1)
			ch.ActionEconomy = &character.ActionEconomyData{
				TurnNumber: 1, ActionsRemaining: 1, BonusActionsRemaining: 1, ReactionsRemaining: 1, MovementRemaining: 30,
			}
		}
	}
	return party
}

// clericStrikesTheStorm is the cleric's dagger at the hero, who takes the
// storm's lightning at once, on faces.
func (s *CastStatusTestSuite) clericStrikesTheStorm(faces ...int) *Output {
	roller := &facesRoller{faces: faces}
	out, err := s.scenes.resolveWith(NewStrike(&StrikeInput{
		AttackerID: courierClericID, TargetID: heroID, Definition: dagger(), Roller: roller,
		Chooser: answersOnly{audience: heroID, option: stormLightning},
	}), roller, s.stormedBlessing()...)
	s.Require().NoError(err)
	s.Require().Nil(out.Posed)
	s.Empty(roller.faces, "the script is spent")
	return out
}

// stormDamageAct is the storm's damage act among out's acts.
func (s *CastStatusTestSuite) stormDamageAct(out *Output) StatusAct {
	var found []StatusAct
	for _, act := range out.Acts {
		if act.Damage != nil && act.Status == "wrath_of_the_storm" {
			found = append(found, act)
		}
	}
	s.Require().Len(found, 1)
	return found[0]
}

// TestAStormThatBreaksTheAttackersConcentrationCarriesTheBreak: the
// cleric, concentrating on Bless, stabs the hero, who answers with the
// storm's lightning; the cleric fails the storm's save, takes the 2d8 and
// fails the concentration save it asks. The break is the storm's damage's
// own, told with that act after its damage, and not on the output's
// breaks, so a teller puts it after the storm and not after the swing.
// Made, the check rides the act the same way.
func (s *CastStatusTestSuite) TestAStormThatBreaksTheAttackersConcentrationCarriesTheBreak() {
	s.Run("the check fails: the break rides the storm", func() {
		out := s.clericStrikesTheStorm(18, 2, 3, 2, 4, 1)
		act := s.stormDamageAct(out)
		s.Empty(out.ConcentrationBreaks, "not told apart from the storm")
		s.Empty(out.ConcentrationChecks)
		s.Empty(act.ConcentrationChecks)
		s.Require().Len(act.ConcentrationBreaks, 1)
		s.Equal(string(status.ReasonDamaged), act.ConcentrationBreaks[0].Reason)
		s.Equal(blessIdentity(), act.ConcentrationBreaks[0].Spell)
		s.Require().NotNil(act.ConcentrationBreaks[0].Save)
		s.False(act.ConcentrationBreaks[0].Save.Succeeded)
	})
	s.Run("the check is made: the check rides the storm", func() {
		out := s.clericStrikesTheStorm(18, 2, 3, 2, 4, 6)
		act := s.stormDamageAct(out)
		s.Empty(out.ConcentrationChecks, "not told apart from the storm")
		s.Empty(act.ConcentrationBreaks)
		s.Require().Len(act.ConcentrationChecks, 1)
		s.True(act.ConcentrationChecks[0].Save.Succeeded)
		s.Contains(links(statusesOf(out, courierClericID)), status.ConcentratingID)
	})
}
