// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"slices"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/saves"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// knockdown is the hero's dagger with a wolf's rider: a hit knocks the
// target prone unless it makes a DC 11 Strength save.
func knockdown() combatActions.Definition {
	d := dagger()
	d.Attack.OnHitStatuses = []combatActions.StatusGiving{{ID: "prone"}}
	d.Attack.OnHitSave = saves.NewSaveGate(abilities.STR, 11)
	return d
}

// gives is the dagger with an on-hit status and no save.
func gives(id string, with map[string]any) combatActions.Definition {
	d := dagger()
	d.Attack.OnHitStatuses = []combatActions.StatusGiving{{ID: id, With: with}}
	return d
}

// heldIDs is the ids of what out wrote back for id.
func heldIDs(out *Output, id string) []string {
	var ids []string
	for _, d := range statusesOf(out, id) {
		ids = append(ids, d.ID)
	}
	return ids
}

// sheetFrom is id as out wrote it back, holding what it was given.
func (s *strikeScenes) sheetFrom(out *Output, id string) Participant {
	for _, ch := range out.DirtyCharacters {
		if ch.ID == id {
			return Participant{Character: ch}
		}
	}
	s.FailNow("no sheet written back", id)
	return Participant{}
}

func (s *StrikeCourierTestSuite) TestAHitWithAFailedSaveGivesProne() {
	in := s.strike()
	in.Definition = knockdown()
	s.roll(15, 3, 2)
	o, out := s.strikeAt(in, s.three(nil, nil, nil)...)
	s.True(o.Hit)
	s.Equal(6, o.Damage, "the damage is dealt before the save")
	s.Require().Len(o.Conditions, 1)
	told := o.Conditions[0]
	s.Equal(*status.RefOf("prone"), told.Ref)
	s.True(told.Applied)
	s.Require().NotNil(told.Contest, "the save is told where the rider's contest is")
	s.False(told.Contest.Succeeded)
	s.Equal(11, told.Contest.DC)
	s.Equal(abilities.STR, told.Contest.Ability)
	s.Equal(2, told.Contest.Save.Result.Roll)
	s.Equal(told.Imposed, told.Contest.Imposed)
	s.Require().Len(told.Imposed, 1)
	s.Equal(allyID, told.Imposed[0].RecipientID)
	s.Contains(heldIDs(out, allyID), "prone", "the ally lies prone")
	s.Empty(s.roller.faces, "the attack, the damage and the save rolled")
}

func (s *StrikeCourierTestSuite) TestAHitWithAMadeSaveGivesNothing() {
	in := s.strike()
	in.Definition = knockdown()
	s.roll(15, 3, 19)
	o, out := s.strikeAt(in, s.three(nil, nil, nil)...)
	s.True(o.Hit)
	s.Require().Len(o.Conditions, 1)
	s.False(o.Conditions[0].Applied)
	s.Empty(o.Conditions[0].Imposed)
	s.Require().NotNil(o.Conditions[0].Contest)
	s.True(o.Conditions[0].Contest.Succeeded)
	s.NotContains(heldIDs(out, allyID), "prone")
}

func (s *StrikeCourierTestSuite) TestAMissThrowsNoSave() {
	in := s.strike()
	in.Definition = knockdown()
	s.roll(2, 19)
	o, out := s.strikeAt(in, s.three(nil, nil, nil)...)
	s.False(o.Hit)
	s.Empty(o.Conditions)
	s.Equal([]int{19}, s.roller.faces, "only the attack's die was thrown")
	s.NotContains(heldIDs(out, allyID), "prone")
}

func (s *StrikeCourierTestSuite) TestAnUngatedOnHitStatusIsGivenByTheAttacker() {
	in := s.strike()
	in.Definition = gives("prone", nil)
	s.roll(15, 3)
	o, out := s.strikeAt(in, s.three(nil, nil, nil)...)
	s.Require().Len(o.Conditions, 1)
	s.True(o.Conditions[0].Applied)
	s.Nil(o.Conditions[0].Contest, "no save, no contest")
	i := slices.IndexFunc(statusesOf(out, allyID), func(d status.Data) bool { return d.ID == "prone" })
	s.Require().GreaterOrEqual(i, 0, "the ally lies prone")
	s.Equal(heroID, statusesOf(out, allyID)[i].With[status.GiverHole], "the attacker gave it")
	s.Empty(s.roller.faces)
}

func (s *StrikeCourierTestSuite) TestAGivingTheTargetStopsIsToldAsNotApplied() {
	in := s.strike()
	in.Definition = gives("sanctuary", map[string]any{status.NumberCasterSaveDC: 13})
	immune := []status.Data{{ID: "sanctuary_immune", Have: map[string]int{"turns": 20}}}
	s.roll(15, 3)
	o, out := s.strikeAt(in, s.three(nil, immune, nil)...)
	s.True(o.Hit)
	s.Require().Len(o.Conditions, 1)
	s.False(o.Conditions[0].Applied, "the immunity stopped the giving")
	s.Empty(o.Conditions[0].Imposed)
	s.NotContains(heldIDs(out, allyID), "sanctuary")
}

func (s *StrikeCourierTestSuite) TestAnOnHitSavePausesAtAnOfferAndTheResumeGives() {
	in := s.strike()
	in.Definition = knockdown()
	in.Chooser = nil
	resistance := []status.Data{{ID: "resistance"}}
	s.roll(15, 3, 2)
	out, err := s.run(NewStrike(in), s.three(nil, resistance, nil)...)
	s.Require().NoError(err)
	s.Require().NotNil(out.Posed, "Resistance is offered on the save and nobody answers")
	s.Equal(PauseStatusOffer, out.Posed.Kind)
	s.Equal(allyID, out.Posed.Ask.Audience)
	s.Equal(2, out.Posed.Ask.Roll, "the ask is the save's die")
	s.Require().NotNil(out.Posed.Ask.Calculation)
	s.Equal(out.Posed.Ask.Total, out.Posed.Ask.Calculation.Total)
	wounded := hitPointsOf(out, allyID)

	totals := map[string]int{}
	for name, answer := range map[string]Answer{"declined": Decline(), "taken": Take("")} {
		s.Run(name, func() {
			m, err := Resume(&ResumeInput{Pause: *out.Posed, Answer: answer, Roller: s.roller})
			s.Require().NoError(err)
			s.roll(1)
			again, err := s.run(m, s.member(heroID), s.sheetFrom(out, allyID), s.member(courierClericID))
			s.Require().NoError(err)
			o := s.outcomeOf(again)
			s.Require().Len(o.Conditions, 1)
			s.Require().NotNil(o.Conditions[0].Contest)
			s.False(o.Conditions[0].Contest.Succeeded, "a 2 with a d4 of 1 still fails DC 11")
			s.Equal(6, o.Damage, "the hit told once, on the resume")
			s.Contains(heldIDs(again, allyID), "prone")
			s.Equal(wounded, hitPointsOf(again, allyID), "the damage is not dealt again")
			totals[name] = o.Conditions[0].Contest.Save.Result.Total
		})
	}
	s.Equal(out.Posed.Ask.Total, totals["declined"], "declined, the frozen die stands")
	s.Equal(totals["declined"]+1, totals["taken"], "taken, Resistance's d4 of 1 joins")
}

// TestACastsStrikeGivesNothingOfItsOwn pins who gives on an attack cast:
// the strike runs the spell's attack stripped of its riders, so guiding
// bolt's glow is given once, by the cast.
func (s *StrikeCourierTestSuite) TestACastsStrikeGivesNothingOfItsOwn() {
	d := spells.CastDefinition(spells.CastDefinitionInput{Spell: spells.GuidingBolt, SpellSaveDC: 13, SpellAttackBonus: 5})
	s.Require().NotNil(d)
	s.Require().NotEmpty(d.Cast.Attack.OnHitStatuses, "the spell's attack carries its glow")
	m := &castMachine{profile: *d.Cast, spell: d.Ref, spellName: d.Name}
	stripped := m.statusStrikeDefinition()
	s.Empty(stripped.Cast.Attack.OnHitStatuses)
	s.Nil(stripped.Cast.Attack.OnHitSave)
	s.Empty(stripped.Cast.Attack.OnHit)
}

// TestAnOnHitGivingThePathDoesNotCarryIsRefusedBeforeAnythingIsHeard: a
// giving for a count of rounds needs a link to lapse by, and a strike
// names none, so the strike is refused before its die.
func (s *StrikeCourierTestSuite) TestAnOnHitGivingThePathDoesNotCarryIsRefusedBeforeAnythingIsHeard() {
	in := s.strike()
	in.Definition = dagger()
	in.Definition.Attack.OnHitStatuses = []combatActions.StatusGiving{{ID: "prone", Rounds: 1}}
	s.roll(15, 3)
	_, err := s.run(NewStrike(in), s.three(nil, nil, nil)...)
	s.ErrorIs(err, ErrBadAction)
	s.Equal([]int{15, 3}, s.roller.faces, "nothing was rolled")
}

// TestAnOnHitGivingWithNoGameIsRefusedBeforeItsDie: with no game the
// strike is on the legacy path, which cannot give prone; it is refused by
// name, with ErrNoGame, before its die is thrown, never struck giving
// nothing. A dagger whose hit gives nothing strikes as ever.
func (s *StrikeCourierTestSuite) TestAnOnHitGivingWithNoGameIsRefusedBeforeItsDie() {
	s.game = nil
	in := s.strike()
	in.Definition = gives("prone", nil)
	in.Roller = failingRoller{t: s.T()}
	out, err := s.run(NewStrike(in), s.member(heroID), s.member(allyID), s.member(courierClericID))
	s.Require().ErrorIs(err, ErrNoGame)
	s.ErrorContains(err, "gives prone")
	s.Nil(out)

	s.roll(15, 3)
	_, err = s.run(NewStrike(s.strike()), s.member(heroID), s.member(allyID), s.member(courierClericID))
	s.Require().NoError(err, "a hit that gives nothing strikes on the legacy path")
}
