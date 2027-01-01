// Copyright (C) 2027 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"encoding/json"
	"slices"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"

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

// Door: the cast machine's one idea of targeted, held per RECIPIENT
// ([castTargetMachine.caught]). A recipient a caller named is targeted; one
// derived from an area's footprint ([combatActions.CastTargetArea],
// AreaMembers) is caught. Built casts carry it on each recipient: Bane's
// named, Burning Hands' caught. Catches: targeted read from anything but
// how each recipient arrived.
func (s *CastTwinTestSuite) TestEachRecipientCarriesWhetherItWasNamedOrCaught() {
	named, ok := s.cast(spells.Bane, []string{wolfID}, "", facedRoller{}).(*castMachine)
	s.Require().True(ok)
	s.False(named.targets[0].caught, "Bane's target is named by its caller")
	caught, ok := s.areaCast(spells.BurningHands, []string{wolfID}, facedRoller{}).(*castMachine)
	s.Require().True(ok)
	s.True(caught.targets[0].caught, "Burning Hands' recipient is caught in its area")
}

// Door: a cast on the statuses path, with a named target and a caught one
// in the same cast: the Ice Knife shape (one named target, a burst around
// it), which no shipped profile can express yet
// ([combatActions.CastProfile.Validate] makes a cast wholly named or wholly
// area), so the machine's recipients are marked by hand. Both wolves are
// under Sanctuary and Bane harms both. The named one is targeted and
// warded (the bard's ward save, a 2 against 15); the caught one is not
// warded and makes its own save. A frozen cast keeps each recipient's mark
// across a pause. Catches: named-or-caught answered per cast, which would
// ward both or neither.
func (s *CastTwinTestSuite) TestANamedTargetIsWardedAndACaughtOneBesideItIsNot() {
	const caughtWolf = "wolf-2"
	roller := facedRoller{d20: 2, other: 1}
	machine, ok := s.cast(spells.Bane, []string{wolfID, caughtWolf}, "", roller).(*castMachine)
	s.Require().True(ok)
	machine.targets[1].caught = true

	frozen := machine.statusFrozen(castPhaseTargeted, "", 0)
	s.Equal([]bool{false, true}, frozen.Caught, "a frozen cast keeps each recipient's mark")
	s.Equal(machine.targets, castTargetsOf(frozen), "and a resumed one reads it back")

	named, other := s.fixtures.wolfData(), s.fixtures.wolfData()
	named.Statuses = []status.Data{ward()}
	other.ID, other.Statuses = caughtWolf, []status.Data{ward()}
	world := s.fixtures.worldWith(encounter.MemberInput{ID: caughtWolf, Kind: encounter.KindMonster, Position: spatial.Position{X: 2, Y: 2}})
	out, err := s.resolveIn(world, machine, roller, baneCost(),
		Participant{Monster: named}, Participant{Monster: other}, Participant{Character: baneCaster(1)})
	s.Require().NoError(err)

	targets := s.castOf(out).Targets
	s.Require().Len(targets, 2)
	s.Equal(wolfID, targets[0].TargetID)
	s.NotNil(targets[0].Warded, "the named wolf is targeted, and warded")
	s.Equal(caughtWolf, targets[1].TargetID)
	s.Nil(targets[1].Warded, "the caught wolf is not targeted")
	s.NotNil(targets[1].Save, "it makes its own save")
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

// Door: Resume, of a cast frozen at a target's offer. A frame that does not
// mark each recipient named or caught (Caught dropped, or short) is refused,
// never read as every recipient named: a caught recipient resumed as named
// would hear targeted and be warded. Catches: a frame's missing marks
// defaulted.
func (s *CastStatusTestSuite) TestAFrozenCastWithoutEachRecipientsMarkIsRefused() {
	d := spells.CastDefinition(spells.CastDefinitionInput{Spell: spells.Bane, SpellSaveDC: castStatusDC})
	roller := facedRoller{d20: 1, other: 1}
	party := s.party(nil)
	party[0] = s.scenes.member(heroID, status.Data{ID: "resistance"})
	machine, err := NewAction(&ActionInput{ApplicationID: twinBaneLink, Definition: *d, AttackerID: courierClericID,
		TargetIDs: []string{allyID, heroID}, Roller: roller})
	s.Require().NoError(err)
	paused, err := s.scenes.resolveWith(machine, roller, party...)
	s.Require().NoError(err)
	s.Require().NotNil(paused.Posed)
	header, err := readFrozen(paused.Posed.Frozen)
	s.Require().NoError(err)
	var state frozenCastStatus
	s.Require().NoError(decodeState(header, &state))
	s.Equal([]bool{false, false}, state.Caught, "Bane's two targets are frozen as named")

	for name, caught := range map[string][]bool{"dropped": nil, "short": {false}, "caught on a named cast": {false, true}} {
		s.Run(name, func() {
			state.Caught = caught
			changed := *paused.Posed
			changed.Frozen, err = writeFrozen(header.Machine, header.Kind, state)
			s.Require().NoError(err)
			_, err = Resume(&ResumeInput{Pause: changed, Answer: Decline(), Roller: roller})
			s.Require().ErrorIs(err, ErrBadFrozen)
			s.Contains(err.Error(), "caught")
		})
	}
}

// Door: Resume, of a cast frozen by the build before recipients were marked
// (PauseVersion 8, no "caught"). It is a stale window, reset per ruling E5
// (a deploy mid-fight), never a suspect frame: [ErrStalePause], not
// [ErrBadFrozen]. Catches: the frame's shape changed without its version.
func (s *CastStatusTestSuite) TestACastFrozenBeforeRecipientsWereMarkedIsAStaleWindow() {
	d := spells.CastDefinition(spells.CastDefinitionInput{Spell: spells.Bane, SpellSaveDC: castStatusDC})
	roller := facedRoller{d20: 1, other: 1}
	party := s.party(nil)
	party[0] = s.scenes.member(heroID, status.Data{ID: "resistance"})
	machine, err := NewAction(&ActionInput{ApplicationID: twinBaneLink, Definition: *d, AttackerID: courierClericID,
		TargetIDs: []string{allyID, heroID}, Roller: roller})
	s.Require().NoError(err)
	paused, err := s.scenes.resolveWith(machine, roller, party...)
	s.Require().NoError(err)
	s.Require().NotNil(paused.Posed)
	header, err := readFrozen(paused.Posed.Frozen)
	s.Require().NoError(err)
	var state map[string]json.RawMessage
	s.Require().NoError(json.Unmarshal(header.State, &state))
	delete(state, "caught")
	old := *paused.Posed
	old.Frozen, err = json.Marshal(map[string]any{"v": 8, "machine": header.Machine, "kind": header.Kind, "state": state})
	s.Require().NoError(err)

	_, err = Resume(&ResumeInput{Pause: old, Answer: Decline(), Roller: roller})
	s.Require().ErrorIs(err, ErrStalePause)
	s.NotErrorIs(err, ErrBadFrozen)
}
