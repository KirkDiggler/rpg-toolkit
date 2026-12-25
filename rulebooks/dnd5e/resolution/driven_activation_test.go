// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"encoding/json"

	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster/monsters"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// goblinID is the driven monster in these scenes: the creature rpg-toolkit#2032
// is about, whose Nimble Escape lets its driver spend a bonus action to
// Disengage. It sorts after the hero so the world's first turn is the hero's
// and loading it asks no monster sheets.
const goblinID = "nimble-goblin"

// drivenWorld puts a hero beside a goblin — adjacent, so the goblin's walk
// away is the step that provokes.
func (s *ActivationTestSuite) drivenWorld() encounter.EncounterData {
	return s.world(
		encounter.MemberInput{ID: heroID, Kind: encounter.KindPlayer, Position: spatial.Position{X: 1, Y: 1}},
		encounter.MemberInput{ID: goblinID, Kind: encounter.KindMonster, Position: spatial.Position{X: 2, Y: 1}},
	)
}

// drivenCast is the hero as a reactor (a reaction on the meter and the free
// opportunity attack on the sheet) and the goblin as the given sheet.
func (s *ActivationTestSuite) drivenCast(goblin *monster.Data) []Participant {
	return []Participant{{Character: reactorSheet(s.T(), heroID)}, {Monster: goblin}}
}

// drivenDisengage is the exact input the session seam sends once encounter
// has spent the goblin's bonus action.
func drivenDisengage() *ActivationInput {
	return &ActivationInput{
		MemberID: goblinID, Ability: refs.CombatAbilities.Disengage(),
		Driven: true, Roller: dice.NewRoller(),
	}
}

// monsterConditionRefs reads the condition refs off a monster sheet as it
// would be WRITTEN — the blob a reload rebuilds from — for conditionRefs'
// reason.
func monsterConditionRefs(data *monster.Data) []string {
	out := make([]string, 0, len(data.Conditions))
	for _, raw := range data.Conditions {
		var envelope struct {
			Ref string `json:"ref"`
		}
		if err := json.Unmarshal(raw, &envelope); err != nil {
			continue
		}
		out = append(out, envelope.Ref)
	}
	return out
}

// dirtyMonster finds one monster's sheet among the sheets an output handed
// back, failing the test when it came back clean.
func (s *ActivationTestSuite) dirtyMonster(out *Output) *monster.Data {
	for _, sheet := range out.DirtyMonsters {
		if sheet.ID == goblinID {
			return sheet
		}
	}
	s.FailNow("monster sheet came back clean", "%q is not among the dirty monsters", goblinID)
	return nil
}

// The undriven door is unchanged: a monster that DECLARES is refused with the
// sentence it always was.
func (s *ActivationTestSuite) TestAnUndrivenMonsterDisengageIsStillRefused() {
	in := drivenDisengage()
	in.Driven = false

	_, err := s.run(in, s.drivenWorld(), s.drivenCast(monsters.NewGoblin(goblinID).ToData()))

	s.Require().ErrorIs(err, ErrBadActivation)
	s.Contains(err.Error(), "driven, not declared")
}

// Fail closed: an ability with no driven arm yet is refused BY NAME, not run
// through the player arm and not silently skipped.
func (s *ActivationTestSuite) TestADrivenMonsterAbilityWithNoArmIsRefusedByName() {
	in := drivenDisengage()
	in.Ability = refs.CombatAbilities.Hide()

	out, err := s.run(in, s.drivenWorld(), s.drivenCast(monsters.NewGoblin(goblinID).ToData()))

	s.Require().ErrorIs(err, ErrBadActivation)
	s.Contains(err.Error(), refs.CombatAbilities.Hide().String())
	s.Contains(err.Error(), "not yet driven")
	s.Nil(out)
}

// A character declares. Driven is a monster's door, and a character sent
// through it would skip the economy its own sheet charges.
func (s *ActivationTestSuite) TestADrivenCharacterActivationIsRefused() {
	in := drivenDisengage()
	in.MemberID = heroID

	_, err := s.run(in, s.drivenWorld(), s.drivenCast(monsters.NewGoblin(goblinID).ToData()))

	s.Require().ErrorIs(err, ErrBadActivation)
	s.Contains(err.Error(), "characters declare")
}

// A driven Disengage names nobody, as the player's does: a target is a caller
// defect, refused rather than ignored.
func (s *ActivationTestSuite) TestADrivenDisengageWithATargetIsRefused() {
	in := drivenDisengage()
	in.TargetID = heroID

	_, err := s.run(in, s.drivenWorld(), s.drivenCast(monsters.NewGoblin(goblinID).ToData()))

	s.Require().ErrorIs(err, ErrBadActivation)
	s.Contains(err.Error(), "takes no target")
}

// THE GUARANTEE THE PLAYER GETS: a goblin that Disengaged through the driven
// arm walks away from an adjacent hero holding a reaction, and no opportunity
// attack swings. The control half is the same walk without the activation,
// which DOES swing — so the silence is the condition's, not the scene's.
func (s *ActivationTestSuite) TestADrivenDisengagePreventsTheOpportunityAttack() {
	world := s.drivenWorld()
	walk := func(goblin *monster.Data) MovementOutcome {
		machine, err := NewMovement(&MovementInput{
			Mover: goblinID, MoverKind: "monster",
			From: spatial.Position{X: 2, Y: 1}, To: spatial.Position{X: 5, Y: 1},
			Reactions: &everyoneSwings{}, Roller: dice.NewRoller(),
		})
		s.Require().NoError(err)
		out, err := s.resolveMachine(machine, world, s.drivenCast(goblin))
		s.Require().NoError(err)
		moved, ok := out.Outcome.(MovementOutcome)
		s.Require().True(ok)
		return moved
	}

	control := walk(monsters.NewGoblin(goblinID).ToData())
	s.Require().Len(control.Reactions, 1, "precondition: the undisengaged walk provokes")

	activated, err := s.run(drivenDisengage(), world, s.drivenCast(monsters.NewGoblin(goblinID).ToData()))
	s.Require().NoError(err)

	moved := walk(s.dirtyMonster(activated))
	s.Empty(moved.Reactions, "a Disengaging goblin provokes nothing")
	s.True(moved.OAPrevented, "the fold names the prevention")
}
