// Copyright (C) 2027 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"slices"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// AN AREA TARGETS NOBODY (rpg-project#1949, call 25a, Kirk 2027-01-01: "area
// affects are on the area, no targeting"). A creature is TARGETED when a
// cast or an attack names it; an area cast's recipients are CAUGHT. So a
// caught creature's statuses do not hear [status.Targeted], and Sanctuary's
// "ward against spells" (the one shipped status on Targeted) does not ward
// it. A named target is warded exactly as before.

// areaCast is the machine for an area spell by the bard over the caught
// members, rolled with roller.
func (s *CastTwinTestSuite) areaCast(spell spells.Spell, caught []string, roller facedRoller) Machine {
	d := spells.CastDefinition(spells.CastDefinitionInput{Spell: spell, SpellSaveDC: spellSaveDC})
	s.Require().NotNil(d)
	machine, err := NewAction(&ActionInput{ApplicationID: testApplicationID(s.T()),
		Definition: *d, AttackerID: bardID, AreaMembers: caught, Roller: roller})
	s.Require().NoError(err)
	return machine
}

// Door: a cast on the statuses path (Resolve), Burning Hands (a damaging
// area, a Dexterity save for half: the shape Fireball takes) catching a
// wolf under Sanctuary. The wolf is caught, not targeted: no ward save is
// asked of the bard, the wolf makes its own save (a 2: failed) and takes
// the fire. Beside it, the same wolf NAMED by Bane is still warded (the
// bard's ward save, a 2 against 15: the spell is lost). Catches: Sanctuary
// warding a creature merely caught in an area, or a named target no longer
// warded.
func (s *CastTwinTestSuite) TestAWardedCreatureCaughtInAnAreaSavesAndBurnsAndANamedOneIsStillWarded() {
	wolf := s.fixtures.wolfData()
	wolf.Statuses = []status.Data{ward()}
	roller := facedRoller{d20: 2, other: 1}
	cost := baneCost()
	cost.Profile = spells.CastDefinition(spells.CastDefinitionInput{Spell: spells.BurningHands, SpellSaveDC: spellSaveDC}).Cost
	out, err := s.resolveIn(s.fixtures.world(), s.areaCast(spells.BurningHands, []string{wolfID}, roller), roller, cost,
		Participant{Monster: wolf}, Participant{Character: baneCaster(1)})
	s.Require().NoError(err)

	caught := s.castOf(out).Targets
	s.Require().Len(caught, 1)
	s.Nil(caught[0].Warded, "an area targets nobody: no ward is asked")
	s.Require().NotNil(caught[0].Save, "the wolf makes its own save")
	s.False(caught[0].Save.Succeeded)
	s.True(slices.ContainsFunc(caught[0].Applied, func(e ImposedEffect) bool { return e.Kind == ImposedDamage && e.Amount > 0 }),
		"and takes the fire")

	wolf = s.fixtures.wolfData()
	wolf.Statuses = []status.Data{ward()}
	named, err := s.resolveIn(s.fixtures.world(), s.cast(spells.Bane, []string{wolfID}, "", roller), roller, baneCost(),
		Participant{Monster: wolf}, Participant{Character: baneCaster(1)})
	s.Require().NoError(err)
	s.Require().NotNil(s.castOf(named).Targets[0].Warded, "a creature a cast names is targeted, and warded as before")
}

// Door: the cast machine's one idea of targeted ([castMachine.names]). A
// cast names its targets when its caller named them (Bane's TargetIDs); an
// area cast's recipients are derived from its footprint
// ([combatActions.CastTargetArea], AreaMembers), so it names none of them.
// No shipped profile both names a target and has an area:
// [combatActions.CastProfile.Validate] binds Area to the area rule, so a
// cast is one or the other whole. Catches: targeted read from anything but
// how the recipients arrived.
func (s *CastTwinTestSuite) TestACastNamesItsTargetsOnlyWhenTheCallerNamedThem() {
	named, ok := s.cast(spells.Bane, []string{wolfID}, "", facedRoller{}).(*castMachine)
	s.Require().True(ok)
	s.True(named.names(), "Bane's targets are named by its caller")
	caught, ok := s.areaCast(spells.BurningHands, []string{wolfID}, facedRoller{}).(*castMachine)
	s.Require().True(ok)
	s.False(caught.names(), "Burning Hands' recipients are caught in its area")
}

// Door: a cast on the statuses path, the Turn Undead shape (an affects
// area cast, [turning]) catching a hidden undead under Sanctuary that hears
// the bard. It is caught, not targeted: no ward, it saves (a 2: failed) and
// is turned, and it is Unperceived. So Warded and Unperceived can no longer
// meet on an area recipient: the pair the encounter refuses
// (rpg-toolkit#3320) is unreachable from an area. Catches: the ward asked
// of an area recipient, which failed the whole cast once session tells
// Untold.
func (s *CastActionTestSuite) TestAHiddenWardedUndeadCaughtByTheTurningIsTurnedNotWarded() {
	world := &perceivingWorld{
		sees:  map[[2]string]bool{{bardID, heroID}: true, {heroID, bardID}: true},
		hears: map[string]bool{wolfID: true, heroID: true},
	}
	wolf := s.undeadWolf()
	wolf.Statuses = []status.Data{ward()}
	out, err := s.turn(world, wolf, wolfID)
	s.Require().NoError(err)

	target := s.targetOf(s.castOutcomeOf(out), wolfID)
	s.Nil(target.Warded, "an area targets nobody: Sanctuary does not ward it")
	s.True(target.Unperceived, "she does not perceive it")
	s.Require().NotNil(target.Save, "it made its own save")
	s.True(turnedOn(out), "and is turned")
}
