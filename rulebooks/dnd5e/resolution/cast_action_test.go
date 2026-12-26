// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"

	coreCombat "github.com/KirkDiggler/rpg-toolkit/core/combat"
	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/damage"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resources"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// CastActionTestSuite drives the cast door end to end: content compiles to a
// definition, NewAction reads the profile's arms, and the machine that runs is
// one that already existed.
//
// The two cantrips are the two halves of every cantrip — roll to see whether
// you deliver it, and just deliver it — so between them they are the whole
// branch.
type CastActionTestSuite struct {
	suite.Suite

	ctx context.Context
}

func TestCastActionSuite(t *testing.T) {
	suite.Run(t, new(CastActionTestSuite))
}

func (s *CastActionTestSuite) SetupTest() {
	s.ctx = context.Background()
}

// castDamage reuses the damage suite's world, sheets and roller: the cast door
// is a second way into the same interaction, and a second set of fixtures would
// be a second thing to keep true.
func (s *CastActionTestSuite) fixtures() *ContestDamageTestSuite {
	fixtures := &ContestDamageTestSuite{}
	fixtures.SetT(s.T())
	fixtures.ctx = s.ctx

	return fixtures
}

// oneAction is a cantrip's whole price.
func oneAction() *combat.SpendProfile {
	return &combat.SpendProfile{Slots: map[coreCombat.ActionType]int{coreCombat.ActionStandard: 1}}
}

func castCost() *Cost {
	return &Cost{SpellTurn: "scene/round-1/bard",
		PayerID: bardID,
		Profile: oneAction(),
		Turn:    &Turn{Number: mockeryTurn, Speed: mockerySpeed},
	}
}

// castOutcome is what every scene here reads: ONE outcome type for both halves
// of the door, which is what the session switches on.
func (s *CastActionTestSuite) castOutcome(out *Output) CastOutcome {
	outcome, ok := out.Outcome.(CastOutcome)
	s.Require().True(ok, "a cast produces a CastOutcome, gated or not")

	return outcome
}

// THE HEADLINE FOR THE GATED HALF. Vicious Mockery, compiled from content,
// entered through the door at a price: the save fails, 1d4 psychic lands, and
// the rider goes on the target carrying the bard who imposed it.
type countingCastRoller struct {
	calls int
	facedRoller
}

func (r *countingCastRoller) Roll(ctx context.Context, size int) (int, error) {
	r.calls++
	return r.facedRoller.Roll(ctx, size)
}

func (r *countingCastRoller) RollN(ctx context.Context, count, size int) ([]int, error) {
	r.calls++
	return r.facedRoller.RollN(ctx, count, size)
}

func baneDefinition() *combatActions.Definition {
	return spells.CastDefinition(spells.CastDefinitionInput{Spell: spells.Bane, SpellSaveDC: spellSaveDC})
}

func baneCost() *Cost {
	return &Cost{SpellTurn: "scene/round-1/bard",
		PayerID: bardID,
		Profile: baneDefinition().Cost,
		Turn:    &Turn{Number: mockeryTurn, Speed: mockerySpeed},
	}
}

func baneCaster(actions int) *character.Data {
	caster := (&ContestDamageTestSuite{}).bard(actions)
	caster.Resources = map[coreResources.ResourceKey]character.RecoverableResourceData{
		resources.SpellSlotLevel1: {
			Current: 2, Maximum: 2, ResetType: coreResources.ResetLongRest,
		},
	}
	return caster
}

func (s *CastActionTestSuite) TestBaneRefusesMalformedWholeTargetListsBeforeRNG() {
	for _, tc := range []struct {
		name    string
		targets []string
	}{
		{name: "empty list", targets: nil},
		{name: "empty id", targets: []string{""}},
		{name: "duplicate", targets: []string{heroID, heroID}},
		{name: "fourth target", targets: []string{heroID, wolfID, bardID, "fourth"}},
	} {
		s.Run(tc.name, func() {
			roller := &countingCastRoller{facedRoller: facedRoller{d20: 1, other: 4}}
			caster := baneCaster(1)
			caster.Statuses = heldBaneConcentration()
			before, err := json.Marshal(caster)
			s.Require().NoError(err)
			machine, err := NewAction(&ActionInput{
				Definition: *baneDefinition(), AttackerID: bardID, TargetIDs: tc.targets, Roller: roller,
			})
			s.Error(err)
			s.Nil(machine)
			s.Zero(roller.calls)
			after, marshalErr := json.Marshal(caster)
			s.Require().NoError(marshalErr)
			s.JSONEq(string(before), string(after), "action, slot pool, and old concentration are unchanged")
		})
	}
}

func (s *CastActionTestSuite) TestBaneRejectsAnInvalidLaterTargetBeforeRNGOrMutation() {
	fixtures := s.fixtures()
	roller := &countingCastRoller{facedRoller: facedRoller{d20: 1, other: 4}}
	machine, err := NewAction(&ActionInput{
		ApplicationID: testApplicationID(s.T()),
		Definition:    *baneDefinition(), AttackerID: bardID,
		TargetIDs: []string{heroID, wolfID, "absent"}, Roller: roller,
	})
	s.Require().NoError(err)
	caster := baneCaster(1)
	caster.Statuses = heldBaneConcentration()
	before, err := json.Marshal(caster)
	s.Require().NoError(err)

	out, err := fixtures.resolve(fixtures.saver(14), machine, baneCost(), caster)
	s.Require().Error(err)
	s.Nil(out)
	s.Zero(roller.calls)
	after, marshalErr := json.Marshal(caster)
	s.Require().NoError(marshalErr)
	s.JSONEq(string(before), string(after))
}

func baneWorld(t *testing.T, targetX float64) encounter.EncounterData {
	t.Helper()
	enc, err := encounter.NewEncounter(&encounter.SetupInput{
		Field: encounter.FieldInput{Canvas: hexCanvas(), Regions: []encounter.RegionInput{
			rectRegion("room", 0, 20, 10),
		}},
		Members: []encounter.MemberInput{
			{ID: bardID, Kind: encounter.KindPlayer, Position: spatial.Position{X: 1, Y: 1}},
			{ID: heroID, Kind: encounter.KindPlayer, Position: spatial.Position{X: targetX, Y: 1}},
		},
		Endings: []encounter.EndingInput{{Key: "done", Trigger: encounter.TriggerExternal{}}},
		Capabilities: encounter.Capabilities{
			Initiative:    orderAsGiven{},
			Driver:        passDriver{},
			Participation: everyoneParticipates{},
			Sight:         everyoneSeesTheWholeMap{},
			Equipment:     noHandsAreObserved{},
			HeldStatuses:  noHandsAreObserved{},
			Sheets:        noSheetsAsked{},
			Actors: encounter.Actors{
				Striker:   noAttacksExpected{},
				Mover:     encounter.RefusingMover{},
				Announcer: quietAnnouncer{},
			},
		},
	})
	require.NoError(t, err)
	return enc.ToData()
}

// NewAction reads the arm, and nothing below it reads a spell id. Two profiles
// from the same content table pick two different machines.
func (s *CastActionTestSuite) TestTheProfileArmPicksTheMachine() {
	gated, err := NewAction(&ActionInput{
		Definition: *spells.CastDefinition(spells.CastDefinitionInput{Spell: spells.ViciousMockery, SpellSaveDC: spellSaveDC}),
		AttackerID: bardID, TargetIDs: []string{heroID}, Roller: facedRoller{d20: straightRoll, other: psychicFace},
	})
	s.Require().NoError(err)
	s.Require().IsType(&castMachine{}, gated)
	s.Require().IsType(&contestMachine{}, gated.(*castMachine).targets[0].inner,
		"a gate is a save, and a save is a contest")

	gateless, err := NewAction(&ActionInput{
		ApplicationID: testApplicationID(s.T()),
		Definition:    *spells.CastDefinition(spells.CastDefinitionInput{Spell: spells.TrueStrike, SpellSaveDC: spellSaveDC}),
		AttackerID:    bardID, TargetIDs: []string{heroID},
	})
	s.Require().NoError(err)
	s.Require().IsType(&castMachine{}, gateless)
	s.Require().IsType(&activationMachine{}, gateless.(*castMachine).targets[0].inner, "no gate is a delivery")
}

// Every refusal the cast branch makes, and each says what content got wrong.
func (s *CastActionTestSuite) TestTheCastBranchRefusesWhatItCannotDeliver() {
	trueStrike := func() combatActions.Definition {
		return *spells.CastDefinition(spells.CastDefinitionInput{Spell: spells.TrueStrike, SpellSaveDC: spellSaveDC})
	}

	s.Run("no caster", func() {
		_, err := NewAction(&ActionInput{Definition: trueStrike(), TargetIDs: []string{heroID}})
		s.Require().ErrorIs(err, ErrBadAction)
		s.Require().Contains(err.Error(), "cast by nobody")
	})

	s.Run("a one-creature cast with no creature", func() {
		_, err := NewAction(&ActionInput{Definition: trueStrike(), AttackerID: bardID})
		s.Require().ErrorIs(err, ErrBadAction)
		s.Require().Contains(err.Error(), "requires 1..1 targets")
	})

	s.Run("a self-targeted cast handed a target", func() {
		definition := trueStrike()
		definition.Cast.Target = combatActions.CastTargetSelf
		definition.Cast.MinTargets = 0
		definition.Cast.MaxTargets = 0
		definition.Cast.Effects[0].CounterpartHole = ""

		_, err := NewAction(&ActionInput{Definition: definition, AttackerID: bardID, TargetIDs: []string{heroID}})
		s.Require().ErrorIs(err, ErrBadAction)
		s.Require().Contains(err.Error(), "requires 0..0 targets")
	})

	s.Run("a gated cast delivering to its caster", func() {
		definition := *spells.CastDefinition(spells.CastDefinitionInput{Spell: spells.ViciousMockery, SpellSaveDC: spellSaveDC})
		definition.Cast.Effects[0].Recipient = combatActions.CastRecipientCaster

		_, err := NewAction(&ActionInput{Definition: definition, AttackerID: bardID, TargetIDs: []string{heroID}})
		s.Require().ErrorIs(err, ErrBadAction)
		s.Require().Contains(err.Error(), "delivers to its caster")
	})

	s.Run("a gated cast with two effects", func() {
		definition := *spells.CastDefinition(spells.CastDefinitionInput{Spell: spells.ViciousMockery, SpellSaveDC: spellSaveDC})
		definition.Cast.Effects = append(definition.Cast.Effects, definition.Cast.Effects[0])

		_, err := NewAction(&ActionInput{Definition: definition, AttackerID: bardID, TargetIDs: []string{heroID}})
		s.Require().ErrorIs(err, ErrBadAction)
		s.Require().Contains(err.Error(), "a contest delivers one")
	})

	s.Run("a gated cast whose effect gives no status", func() {
		definition := *spells.CastDefinition(spells.CastDefinitionInput{Spell: spells.ViciousMockery, SpellSaveDC: spellSaveDC})
		definition.Cast.Effects = []combatActions.CastEffect{{Recipient: combatActions.CastRecipientTarget}}

		_, err := NewAction(&ActionInput{Definition: definition, AttackerID: bardID, TargetIDs: []string{heroID}})
		s.Require().ErrorIs(err, ErrBadAction)
	})

	s.Run("undefended damage", func() {
		definition := trueStrike()
		definition.Cast.Damage = []damage.Damage{{Dice: "1d4", Type: damage.Psychic}}

		_, err := NewAction(&ActionInput{Definition: definition, AttackerID: bardID, TargetIDs: []string{heroID}})
		s.Require().ErrorIs(err, ErrBadAction)
		s.Require().Contains(err.Error(), "deals damage with no save")
	})

}

// gatedGiving is the status a gated cast of definition at the hero gives on
// a failed save, as its contest holds it ([newGatedCast]).
func (s *CastActionTestSuite) gatedGiving(definition *combatActions.Definition, option string) combatActions.StatusGiving {
	machine, err := NewAction(&ActionInput{
		ApplicationID: testApplicationID(s.T()), Definition: *definition, AttackerID: bardID,
		TargetIDs: []string{heroID}, Option: option, Roller: facedRoller{d20: 1, other: psychicFace},
	})
	s.Require().NoError(err)
	contest, ok := machine.(*castMachine).targets[0].inner.(*contestMachine)
	s.Require().True(ok, "a gate is a contest")
	s.Require().Len(contest.in.Statuses, 1, "the one effect is the contest's one giving")
	return contest.in.Statuses[0]
}

// TestAGatedCastsEffectIsAStatusGivingWithTheChosenWord: Command's one
// effect is given on a failed save as the commanded status, its With the
// effect's own with the chosen word's added (WithByOption), each word its
// own. Catches: the option's With dropped, or one word's written for
// another.
func (s *CastActionTestSuite) TestAGatedCastsEffectIsAStatusGivingWithTheChosenWord() {
	effect := commandDefinition().Cast.Effects[0]
	for _, word := range []string{spells.CommandWordFlee, spells.CommandWordGrovel} {
		giving := s.gatedGiving(commandDefinition(), word)
		s.Equal(effect.Status.ID, giving.ID, word)
		for k, v := range effect.WithByOption[word] {
			s.Equal(v, giving.With[k], "%s writes its own %s", word, k)
		}
		for k, v := range effect.Status.With {
			s.Equal(v, giving.With[k], "%s keeps the effect's own %s", word, k)
		}
	}
}

// TestAGatedCastsCounterpartHoleNamesTheCaster: an effect that names a
// CounterpartHole has the caster written there on the contest's giving,
// the caster being the saver's other party. Catches: the hole left empty.
func (s *CastActionTestSuite) TestAGatedCastsCounterpartHoleNamesTheCaster() {
	definition := commandDefinition()
	definition.Cast.Effects[0].CounterpartHole = "caster"
	giving := s.gatedGiving(definition, spells.CommandWordFlee)
	s.Equal(bardID, giving.With["caster"])
}

// commandDefinition is Command as content compiles it: a WIS gate, a menu of
// three words, and one effect that reads both the caster and the word.
func commandDefinition() *combatActions.Definition {
	return spells.CastDefinition(spells.CastDefinitionInput{Spell: spells.Command, SpellSaveDC: spellSaveDC})
}

func commandCost() *Cost {
	return &Cost{SpellTurn: "scene/round-1/bard",
		PayerID: bardID,
		Profile: commandDefinition().Cost,
		Turn:    &Turn{Number: mockeryTurn, Speed: mockerySpeed},
	}
}

// The menu is re-checked HERE even though the host checked it against the offer
// it drew, and each of these is a different way for the choice to go missing.
func (s *CastActionTestSuite) TestACastIsRefusedForAChoiceItsProfileDoesNotOffer() {
	for _, tc := range []struct {
		name       string
		definition *combatActions.Definition
		option     string
		contains   string
	}{
		{
			name: "a menu and no choice", definition: commandDefinition(), option: "",
			contains: "chose none",
		},
		{
			name: "a word the spell does not know", definition: commandDefinition(), option: "halt",
			contains: `does not offer the option "halt"`,
		},
		{
			name: "a choice for a spell with no menu", definition: baneDefinition(),
			option: spells.CommandWordFlee, contains: `does not offer the option "flee"`,
		},
	} {
		s.Run(tc.name, func() {
			roller := &countingCastRoller{facedRoller: facedRoller{d20: 1, other: psychicFace}}
			machine, err := NewAction(&ActionInput{
				ApplicationID: testApplicationID(s.T()),
				Definition:    *tc.definition, AttackerID: bardID,
				TargetIDs: []string{heroID}, Option: tc.option, Roller: roller,
			})
			s.Require().ErrorIs(err, ErrBadAction)
			s.Require().Contains(err.Error(), tc.contains)
			s.Nil(machine)
			s.Zero(roller.calls, "a choice the profile cannot answer for is refused before any die")
		})
	}
}
