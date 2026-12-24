// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"testing"

	"github.com/stretchr/testify/suite"

	coreCombat "github.com/KirkDiggler/rpg-toolkit/core/combat"
	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster/monsters"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resources"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// ActivationTwinTestSuite holds the statuses twins of legacy activation
// claims that die with the legacy path (rpg-project#1859, the flip trial's
// groups (b) "Rage StatusApplicationID" and (c) the catalog goblin's driven
// Disengage). Every participant holds statuses and no condition, and a game
// is given, so every call here is on the statuses path.
type ActivationTwinTestSuite struct {
	suite.Suite

	ctx      context.Context
	scenes   *CourierTestSuite
	fixtures *ActivationTestSuite
}

func TestActivationTwinSuite(t *testing.T) {
	suite.Run(t, new(ActivationTwinTestSuite))
}

func (s *ActivationTwinTestSuite) SetupTest() {
	s.ctx = context.Background()
	s.scenes = &CourierTestSuite{}
	s.scenes.SetT(s.T())
	s.scenes.SetupTest()
	s.scenes.game = s.scenes.gameOf(`{}`)
	s.fixtures = &ActivationTestSuite{}
	s.fixtures.SetT(s.T())
	s.fixtures.SetupTest()
}

// resolve resolves machine over cast in world with roller and cost, the
// rulebook's game, through the courier suite's recordability guard.
func (s *ActivationTwinTestSuite) resolve(
	machine Machine, world encounter.EncounterData, roller dice.Roller, cost *Cost, cast ...Participant,
) (*Output, error) {
	return s.scenes.recordable(Resolve(s.ctx, &Input{
		World: world, Participants: cast, Machine: machine, Game: s.scenes.game, Cost: cost,
		Capabilities: encounter.Capabilities{
			Initiative: orderAsGiven{}, Driver: passDriver{}, Participation: everyoneParticipates{},
			Sight: everyoneSeesTheWholeMap{}, Equipment: noHandsAreObserved{}, Conditions: noHandsAreObserved{},
			Sheets: noSheetsAsked{}, Roller: roller, Actors: Actors,
		},
	}))
}

// twinStatusesOnly is a character sheet holding held and no condition.
func twinStatusesOnly(data *character.Data, held ...status.Data) *character.Data {
	data.Conditions = nil
	data.Statuses = held
	return data
}

// twinMonsterStatusesOnly is a monster sheet holding held and no condition.
func twinMonsterStatusesOnly(data *monster.Data, held ...status.Data) *monster.Data {
	data.Conditions = nil
	data.Statuses = held
	return data
}

// twinHeldNames is the status ids a sheet holds, in order.
func twinHeldNames(saved []status.Data) []string {
	got := make([]string, 0, len(saved))
	for _, d := range saved {
		got = append(got, d.ID)
	}
	return got
}

// rage is the hero's own Rage from her sheet, at the door, under rage-1,
// paid with the description's own cost on her first turn, in world.
func (s *ActivationTwinTestSuite) rage(
	hero *character.Data, world encounter.EncounterData, cast ...Participant,
) (*Output, error) {
	definition := s.fixtures.herRageDescription(hero)
	machine, err := NewAction(&ActionInput{Definition: *definition, AttackerID: heroID, StatusApplicationID: "rage-1"})
	s.Require().NoError(err)
	cost := &Cost{PayerID: heroID, Profile: definition.Cost, Turn: &Turn{Number: 1, Speed: 30}}
	return s.resolve(machine, world, dice.NewRoller(), cost, append([]Participant{{Character: hero}}, cast...)...)
}

// TestABarbarianWithNoChargeIsRefusedAtTheDoor twins
// TestABarbarianWithNoChargeIsRefusedAtTheDoor (barbarian_rage_test.go): no
// charge, the door refuses the payment, and nothing changes.
func (s *ActivationTwinTestSuite) TestABarbarianWithNoChargeIsRefusedAtTheDoor() {
	data := twinStatusesOnly(s.fixtures.barbarian(0))

	out, err := s.rage(data, s.scenes.world())

	s.Require().ErrorIs(err, ErrCannotPay)
	s.Contains(err.Error(), "rage_charges: 1 needed, 0 left")
	s.Nil(out, "nothing comes back to save")
	s.Equal(0, data.Resources[resources.RageCharges].Current)
	s.Equal(1, data.ActionEconomy.BonusActionsRemaining, "the bonus action is untouched")
	s.Empty(data.Statuses, "no raging")
	s.Empty(data.Conditions)
}

// TestALevelTwentyBarbarianRagesWithNoChargeSpent twins
// TestALevelTwentyBarbarianRagesWithNoChargeSpent (barbarian_rage_test.go):
// at barbarian 20 no charge exists to spend, and she rages.
func (s *ActivationTwinTestSuite) TestALevelTwentyBarbarianRagesWithNoChargeSpent() {
	data := twinStatusesOnly(s.fixtures.barbarian(0))
	data.Level = 20
	data.Levels = syntheticLevels(classes.Barbarian, 20, 12, 7)
	s.Empty(s.fixtures.herRageDescription(data).Cost.Pools, "her rages are unlimited: the description names no pool")

	out, err := s.rage(data, s.scenes.world())

	s.Require().NoError(err)
	sheet := dirty(out, heroID)
	s.Require().NotNil(sheet)
	s.Equal(0, sheet.Resources[resources.RageCharges].Current, "no charge was there to spend")
	s.Equal(map[string]string{"raging": "rage-1"}, links(statusesOf(out, heroID)), "she rages")
	s.Empty(sheet.Conditions)
	s.Zero(sheet.ActionEconomy.BonusActionsRemaining, "the bonus action is still spent")
}

// wolfWorld is the hero beside a wolf, as actionWorld(2) puts them.
func (s *ActivationTwinTestSuite) wolfWorld() encounter.EncounterData {
	return s.fixtures.world(
		encounter.MemberInput{ID: wolfID, Kind: encounter.KindMonster, Position: spatial.Position{X: 1, Y: 1}},
		encounter.MemberInput{ID: heroID, Kind: encounter.KindPlayer, Position: spatial.Position{X: 2, Y: 1}},
	)
}

// heroTurnEnds is one crossing of the hero's turn end in round.
func (s *ActivationTwinTestSuite) heroTurnEnds(
	round int, prev *Output, wolf *monster.Data,
) *Output {
	machine, err := NewBoundary(&BoundaryInput{Crossed: []encounter.Boundary{
		{Kind: encounter.TurnEnded, Subject: heroID, Round: round},
	}})
	s.Require().NoError(err)
	hero := dirty(prev, heroID)
	s.Require().NotNil(hero, "the hero's sheet as the last call wrote it")
	out, err := s.resolve(machine, s.wolfWorld(), dice.NewRoller(), nil,
		Participant{Character: hero}, Participant{Monster: wolf})
	s.Require().NoError(err)
	if dirty(out, heroID) == nil {
		out.DirtyCharacters = append(out.DirtyCharacters, hero)
	}
	return out
}

// TestNativeDamageSustainsRagingAcrossReload twins
// TestNativeDamageSustainsRagingAcrossReload (raging_composition_test.go):
// after the grace turn, a hit on the raging barbarian is resisted once and
// keeps the rage through her next turn end, each call reloading her from the
// sheet the last one wrote; one hit cannot sustain every later turn.
func (s *ActivationTwinTestSuite) TestNativeDamageSustainsRagingAcrossReload() {
	wolf := twinMonsterStatusesOnly(monsters.NewWolf(wolfID).ToData())
	raged, err := s.rage(twinStatusesOnly(s.fixtures.barbarian(2)), s.wolfWorld(), Participant{Monster: wolf})
	s.Require().NoError(err)

	grace := s.heroTurnEnds(4, raged, wolf)
	s.Contains(twinHeldNames(statusesOf(grace, heroID)), "raging", "the first turn end is the grace")

	roller := &actionRoller{singles: []int{18}, damage: [][]int{{6}}}
	hit, err := s.resolve(NewStrike(&StrikeInput{AttackerID: wolfID, TargetID: heroID, Definition: claw("1d6"),
		Roller: roller}),
		s.wolfWorld(), roller, nil, Participant{Character: dirty(grace, heroID)}, Participant{Monster: wolf})
	s.Require().NoError(err)
	struck, ok := hit.Outcome.(StrikeOutcome)
	s.Require().True(ok)
	s.Require().True(struck.Hit)
	s.Equal(3, struck.Damage, "six physical damage is resisted once")
	damaged := dirty(hit, heroID)
	s.Require().NotNil(damaged)
	s.Equal(12, damaged.HitPoints, "applied once to the original 15 HP")

	sustained := s.heroTurnEnds(5, hit, wolf)
	s.Contains(twinHeldNames(statusesOf(sustained, heroID)), "raging", "damage, not a renewed grace turn, sustains it")
	s.Equal(1, dirty(sustained, heroID).Resources[resources.RageCharges].Current)

	ended := s.heroTurnEnds(6, sustained, wolf)
	s.NotContains(twinHeldNames(statusesOf(ended, heroID)), "raging", "one hit cannot sustain every later turn")
	s.Contains(boundaryEnded(ended), [3]string{heroID, ref("raging"), string(status.ReasonNoCombatActivity)})
}

// drivenCast is the hero as a reactor and the goblin holding held, statuses
// only.
func (s *ActivationTwinTestSuite) drivenCast(goblin *monster.Data) []Participant {
	hero := twinStatusesOnly(reactorSheet(s.T(), heroID), status.FreeReactions()...)
	return []Participant{{Character: hero}, {Monster: goblin}}
}

// disengage is the driven Disengage the session seam sends, paid at the door
// with the bonus action Nimble Escape prices it at.
func (s *ActivationTwinTestSuite) disengage(goblin *monster.Data) (*Output, error) {
	machine, err := NewActivation(drivenDisengage())
	s.Require().NoError(err)
	return s.resolve(machine, s.fixtures.drivenWorld(), dice.NewRoller(),
		&Cost{PayerID: goblinID, Profile: oneSlot(coreCombat.ActionBonus)}, s.drivenCast(goblin)...)
}

// nimbleGoblin is the catalog goblin holding nimble_escape as a status and
// no condition.
func nimbleGoblin() *monster.Data {
	return twinMonsterStatusesOnly(monsters.NewGoblin(goblinID).ToData(), status.Data{ID: "nimble_escape"})
}

// TestADrivenMonsterDisengageLandsDisengagingOnItsSheet twins
// TestADrivenMonsterDisengageLandsDisengagingOnItsSheet
// (driven_activation_test.go): a goblin holding Nimble Escape, driven to
// Disengage as a bonus action, holds disengaging beside Nimble Escape on its
// written sheet, pays the bonus action at the door, and the outcome tells
// one status given. The legacy test's bus source is the legacy path's own
// publication and has no statuses counterpart.
func (s *ActivationTwinTestSuite) TestADrivenMonsterDisengageLandsDisengagingOnItsSheet() {
	out, err := s.disengage(nimbleGoblin())
	s.Require().NoError(err)

	goblin := s.fixtures.dirtyMonster(out)
	s.Equal([]string{"nimble_escape", "disengaging"}, twinHeldNames(goblin.Statuses))
	s.Empty(goblin.Conditions, "no condition")
	s.Equal(0, goblin.SlotsLeft(coreCombat.ActionBonus), "the bonus action was paid at the door")
	s.Equal(1, goblin.SlotsLeft(coreCombat.ActionStandard), "and nothing else")

	got, ok := out.Outcome.(ActivationOutcome)
	s.Require().True(ok, "a driven activation reports an activation outcome")
	s.Equal(drivenDisengage().Ability.String(), got.Ability)
	s.Empty(got.GrantedCapacity, "Disengage banks nothing")
	s.Require().Len(got.Effects, 1)
	s.Equal(EffectConditionApplied, got.Effects[0].Kind)
	s.Equal(goblinID, got.Effects[0].TargetID)
	s.Equal(status.RefOf("disengaging").String(), got.Effects[0].Ref)
}

// TestASecondDrivenDisengageReplacesTheFirst twins
// TestASecondDrivenDisengageReplacesTheFirst (driven_activation_test.go): a
// second Disengage on the sheet the first wrote leaves one disengaging, and
// says a replacement happened. On the statuses path the first disengaging
// is renewed, not ended: no ending is told ([Output.Ended]), since a host
// landing one at the same address would take off the new holding with it;
// the outcome says it started over ([ActivationOutcome.StartedOver]) and
// its effects carry only the giving. The legacy outcome carried both,
// removed then applied.
func (s *ActivationTwinTestSuite) TestASecondDrivenDisengageReplacesTheFirst() {
	first, err := s.disengage(nimbleGoblin())
	s.Require().NoError(err)
	again := s.fixtures.dirtyMonster(first)
	again.Economy = nil // a new turn's economy; the replacement is the claim

	second, err := s.disengage(again)
	s.Require().NoError(err)

	goblin := s.fixtures.dirtyMonster(second)
	s.Equal([]string{"nimble_escape", "disengaging"}, twinHeldNames(goblin.Statuses), "one disengaging, not two")
	s.Empty(endedReasons(second), "the first disengaging started over; no ending is told")
	got, ok := second.Outcome.(ActivationOutcome)
	s.Require().True(ok)
	s.True(got.StartedOver, "the replacement is told: the giving started over")
	s.Require().Len(got.Effects, 1, "the outcome tells the one given; the removal is told as its ending")
	s.Equal(EffectConditionApplied, got.Effects[0].Kind)
	s.Equal(status.RefOf("disengaging").String(), got.Effects[0].Ref)
}
