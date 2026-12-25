// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/races"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/skills"
)

const seekerID = "seeker"

// The authored vocabulary the entry speaks: routes as the composition hands
// them over. DCs are chosen so the arithmetic in each test names itself.
func route(ability string, dc int) encounter.CheckApproach {
	return encounter.CheckApproach{Ability: ability, DC: dc}
}

type CheckTestSuite struct {
	suite.Suite

	ctx    context.Context
	roller *scriptedRoller
}

func (s *CheckTestSuite) SetupTest() {
	s.ctx = context.Background()
	s.roller = &scriptedRoller{single: straightRoll, pair: []int{straightRoll, advantageRoll}}
}

// seeker is the checker every test loads: STR 16 (+3), DEX 14 (+2),
// WIS 12 (+1), proficiency +2, proficient in Athletics (+5) and
// Perception (+3). The spreads are deliberate — every selection test below
// resolves to a different route depending on whether skill arithmetic,
// raw-ability arithmetic, or DC pricing is applied, so a wrong dispatch
// cannot produce a right answer.
func (s *CheckTestSuite) seeker(conds ...json.RawMessage) *character.Data {
	return &character.Data{
		ID:       seekerID,
		PlayerID: "player-1",
		Name:     "Vex",
		Level:    1,
		ClassID:  classes.Barbarian,
		RaceID:   races.Human,
		AbilityScores: shared.AbilityScores{
			abilities.STR: 16,
			abilities.DEX: 14,
			abilities.CON: 14,
			abilities.INT: 10,
			abilities.WIS: 12,
			abilities.CHA: 8,
		},
		HitPoints:        14,
		MaxHitPoints:     14,
		ProficiencyBonus: 2,
		Skills: map[skills.Skill]shared.ProficiencyLevel{
			skills.Athletics:  shared.Proficient,
			skills.Perception: shared.Proficient,
		},
		Conditions: conds,
	}
}

// guided is a Guidance die held by the seeker, so a check poses instead of
// finishing — the only shipped way to reach a posed check.
func (s *CheckTestSuite) guided() json.RawMessage {
	condition, err := conditions.NewGuidedCondition(conditions.NewGuidedConditionInput{
		MemberID: seekerID, SourceID: "cleric-1", SourceRef: refs.Spells.Guidance(),
	})
	s.Require().NoError(err)
	raw, err := condition.ToJSON()
	s.Require().NoError(err)
	return raw
}

func (s *CheckTestSuite) raging() json.RawMessage {
	raw, err := ragingForTest(s.T(), seekerID).ToJSON()
	s.Require().NoError(err)

	return raw
}

func (s *CheckTestSuite) check(data *character.Data, approaches ...encounter.CheckApproach) (*CheckOutput, error) {
	return MakeCheck(s.ctx, &CheckInput{Game: rulebookGame(),
		Character:  data,
		Approaches: approaches,
		Roller:     s.roller,
	})
}

// THE HEADLINE, and the chain's first live production audience. Nobody
// attached anything and nobody computed a modifier at the seam: the caller
// passed a record with a persisted Raging condition and a route list, and
// Raging's own predicate — advantage on Strength-based checks — reached the
// d20 through resolution's bus.
func (s *CheckTestSuite) TestARagingCheckerGetsAdvantageOnAnAthleticsCheck() {
	out, err := s.check(s.seeker(s.raging()), route(skills.Athletics, 12))
	s.Require().NoError(err)

	s.Require().Equal(advantageRoll, out.Result.Roll,
		"only a rolled-twice-take-higher can produce this die")
	s.Require().Equal(advantageRoll+5, out.Result.Total,
		"athletics is STR +3 with proficiency +2")
	s.Require().True(out.Result.Success)

	keep := keepOf(s.T(), out.Calculation)
	s.Require().NotNil(keep)
	s.Equal(dnd5eEvents.KeepAdvantage, keep.Rule)
	s.Require().Len(keep.Granted, 1)
	s.Equal(refs.Conditions.Raging().String(), keep.Granted[0].Ref.String(),
		"and it is Raging that says so, by name, not the wiring")
	s.Equal("Raging", keep.Granted[0].Name)
	s.Equal(seekerID, keep.Granted[0].SourceID, "Raging is the checker's own")
	s.Equal([]int{straightRoll, advantageRoll}, dieOf(s.T(), out.Calculation).FinalRolls,
		"both faces reach the log, not only the kept one")
}

// keepOf reads the keep record off the d20 pool of a calculation. Component 0
// is the d20 by contract.
func keepOf(t *testing.T, calculation *dnd5eEvents.RollCalculation) *dnd5eEvents.DiceKeep {
	t.Helper()
	return dieOf(t, calculation).Keep
}

func dieOf(t *testing.T, calculation *dnd5eEvents.RollCalculation) *dnd5eEvents.DiceTrace {
	t.Helper()
	require.NotNil(t, calculation)
	require.NotEmpty(t, calculation.Components)
	trace := calculation.Components[0].Dice
	require.NotNil(t, trace)
	return trace
}

// The control that makes the headline mean something: the same checker, the
// same route, no condition — a straight roll.
func (s *CheckTestSuite) TestTheSameCheckerWithoutRageRollsStraight() {
	out, err := s.check(s.seeker(), route(skills.Athletics, 12))
	s.Require().NoError(err)

	s.Require().Equal(straightRoll, out.Result.Roll)
	s.Require().Nil(keepOf(s.T(), out.Calculation), "nobody touched the pool")
	s.Require().Nil(out.DirtyCharacter,
		"a plain check leaves the sheet untouched, and nil says so")
}

// Applicability stays the effect's own predicate: Raging is attached for a
// Perception check exactly as for an Athletics one, and declines — WIS is not
// its business.
func (s *CheckTestSuite) TestRagingDeclinesAPerceptionCheckOnItsOwn() {
	out, err := s.check(s.seeker(s.raging()), route(skills.Perception, 12))
	s.Require().NoError(err)

	s.Require().Equal(straightRoll, out.Result.Roll)
	s.Require().Nil(keepOf(s.T(), out.Calculation))
}

// Routes are priced separately (rpg-project#350): best cannot mean best
// modifier alone. STR is the seeker's best number (+3 raw) but its route
// costs DC 15 (net -12); Perception is +3 against DC 10 (net -7) and wins.
func (s *CheckTestSuite) TestBestApproachPricesRoutesSeparately() {
	out, err := s.check(s.seeker(),
		route(string(abilities.STR), 15),
		route(skills.Perception, 10),
	)
	s.Require().NoError(err)

	s.Require().Equal(skills.Perception, out.Applied.Ability)
	s.Require().Equal(10, out.Applied.DC, "the verdict names the DC actually faced")
	s.Require().Equal(straightRoll+3, out.Result.Total, "perception is WIS +1 with proficiency +2")
}

// Two routes at the same net price: the first listed wins, so the answer
// cannot move between calls. DEX +2 against DC 12 and STR +3 against DC 13
// are both net -10.
func (s *CheckTestSuite) TestTiesGoToAuthoredOrder() {
	out, err := s.check(s.seeker(),
		route(string(abilities.DEX), 12),
		route(string(abilities.STR), 13),
	)
	s.Require().NoError(err)

	s.Require().Equal(string(abilities.DEX), out.Applied.Ability)
}

// The lock payload: a bare ability ref rolls the raw ability — STR +3, not
// Athletics +5, even though the seeker is proficient — and the tool ref rides
// the route unread, echoed back on Applied for whoever shelved tool
// proficiency to pick up later.
func (s *CheckTestSuite) TestABareAbilityRouteRollsTheRawAbility() {
	picks := encounter.CheckApproach{
		Ability: string(abilities.STR),
		Tool:    "dnd5e:item:thieves-tools",
		DC:      12,
	}

	out, err := s.check(s.seeker(), picks)
	s.Require().NoError(err)

	s.Require().Equal(straightRoll+3, out.Result.Total,
		"raw STR: proficiency belongs to skills, not to bare abilities")
	s.Require().Equal(picks, out.Applied, "the tool ref survives the trip, unread")
}

// Refusals, by name. Each row is a different author being told a different
// thing: a nil input and a nil roller are wiring, an empty or malformed route
// list is content, a broken sheet is data.
func (s *CheckTestSuite) TestRefusalsByName() {
	valid := []encounter.CheckApproach{route(skills.Perception, 10)}

	s.Run("nil input is refused", func() {
		_, err := MakeCheck(s.ctx, nil)
		s.Require().ErrorIs(err, ErrNilInput)
	})

	s.Run("a check without dice is refused", func() {
		_, err := MakeCheck(s.ctx, &CheckInput{Game: rulebookGame(), Character: s.seeker(), Approaches: valid})
		s.Require().ErrorIs(err, ErrNoRoller)
	})

	s.Run("a check with no routes is refused", func() {
		_, err := s.check(s.seeker())
		s.Require().ErrorIs(err, ErrBadCheck)
	})

	s.Run("a route with no difficulty is refused even when another would win", func() {
		_, err := s.check(s.seeker(), valid[0], route(string(abilities.STR), 0))
		s.Require().ErrorIs(err, ErrBadCheck,
			"broken content is broken today, not on the day it becomes best")
	})

	s.Run("a route naming no rulebook skill or ability is refused", func() {
		_, err := s.check(s.seeker(), valid[0], route("lockpicking", 10))
		s.Require().ErrorIs(err, ErrBadCheck, "never a silent zero from an unknown key")
	})

	s.Run("a checker with no sheet is refused", func() {
		_, err := s.check(nil, valid[0])
		s.Require().ErrorIs(err, ErrBadParticipant)
	})
}

// A check rolled past a condition that could not load is exactly the unaided
// check the ruling forbids, so the record is REFUSED. This used to be a
// contrast with the projection, which dropped and warned; the projection now
// refuses the same record (TestTheProjectionRefusesWhatResolveRefuses), so
// only the check's half is left to pin here.
func (s *CheckTestSuite) TestTheCheckRefusesAConditionNobodyCouldLoad() {
	unreadable := json.RawMessage(`{"ref":"nonsense","x":`)

	_, err := s.check(s.seeker(unreadable), route(skills.Perception, 10))
	s.Require().Error(err,
		"a rules verdict must not be computed past a condition nobody could load")
}

// The teardown half, asserted on the bus rather than on the teardown call so
// the pin survives a change to which mechanism does the work: Raging joins
// the check chain on the way in, and after the entry returns that chain
// answers nobody.
func (s *CheckTestSuite) TestTheCheckLeavesNothingOnTheBus() {
	inner := events.NewEventBus()

	out, err := makeCheckOn(s.ctx, &CheckInput{Game: rulebookGame(),
		Character:  s.seeker(s.raging()),
		Approaches: []encounter.CheckApproach{route(skills.Athletics, 12)},
		Roller:     s.roller,
	}, newSurface(inner))
	s.Require().NoError(err)
	s.Require().Equal(advantageRoll, out.Result.Roll, "it folded before it tore down")

	event := &dnd5eEvents.AbilityCheckChainEvent{
		CheckerID: seekerID,
		Skill:     skills.Athletics,
		DC:        12,
	}
	chain := events.NewStagedChain[*dnd5eEvents.AbilityCheckChainEvent](combat.ModifierStages)

	modified, err := dnd5eEvents.AbilityCheckChain.On(inner).PublishWithChain(s.ctx, event, chain)
	s.Require().NoError(err)

	folded, err := modified.Execute(s.ctx, event)
	s.Require().NoError(err)

	s.Require().Empty(folded.AdvantageSources,
		"Raging attached during the check and does not answer this chain afterwards")
}

func TestCheckSuite(t *testing.T) {
	suite.Run(t, new(CheckTestSuite))
}

// TestRageOverAnUntrainedSkillIsPlainAdvantage pins rpg-project#569 at the
// seam that used to raise two rules. A raging barbarian who never trained
// Athletics rolls with Raging's advantage and nothing against it: missing
// training is no plus, not a disadvantage, so nothing cancels the pair.
func (s *CheckTestSuite) TestRageOverAnUntrainedSkillIsPlainAdvantage() {
	untrainedSeeker := s.seeker(s.raging())
	delete(untrainedSeeker.Skills, skills.Athletics)

	out, err := MakeCheck(s.ctx, &CheckInput{Game: rulebookGame(),
		Character:  untrainedSeeker,
		Approaches: []encounter.CheckApproach{route(skills.Athletics, 12)},
		Roller:     s.roller,
	})
	s.Require().NoError(err)

	s.Require().Equal(advantageRoll, out.Result.Roll, "two dice, the higher kept")

	die := dieOf(s.T(), out.Calculation)
	s.Equal("2d20", die.Notation)
	s.Require().NotNil(die.Keep)
	s.Equal(dnd5eEvents.KeepAdvantage, die.Keep.Rule)
	s.Require().Len(die.Keep.Granted, 1)
	s.Equal("Raging", die.Keep.Granted[0].Name)
	s.Empty(die.Keep.Imposed, "no rule imposes anything for the missing training")
}

// TestAPosedCheckAsksWithTheWholeRoll pins R5's half of the slice. The window
// that asks a player whether to spend a die is where a kept-from-two roll is
// FIRST seen — before the verdict, before any beat about the outcome. Ask
// carried two scalars, so the seam that writes that beat could only show one
// face. It now carries the settled arithmetic the offered die would join.
func (s *CheckTestSuite) TestAPosedCheckAsksWithTheWholeRoll() {
	untrainedSeeker := s.seeker(s.raging(), s.guided())
	delete(untrainedSeeker.Skills, skills.Athletics)

	out, err := MakeCheck(s.ctx, &CheckInput{Game: rulebookGame(),
		Character:  untrainedSeeker,
		Approaches: []encounter.CheckApproach{route(skills.Athletics, 12)},
		Roller:     s.roller,
	})
	s.Require().NoError(err)
	s.Require().NotNil(out.Posed, "Guidance holds a die, so the check stops to ask")

	ask := out.Posed.Ask
	s.Require().NotNil(ask.Calculation, "and it asks with the arithmetic, not two numbers")
	s.Equal(ask.Total, ask.Calculation.Total)
	s.Equal(ask.Roll, ask.Calculation.Components[0].Dice.Subtotal)

	keep := keepOf(s.T(), ask.Calculation)
	s.Require().NotNil(keep, "the rule that kept a face is already visible here")
	s.Equal(dnd5eEvents.KeepAdvantage, keep.Rule)
}

// situation is a source the CALLER brings from the situation, not from a
// condition on the checker. Its ref is a test fixture only.
func situation(name, entity string) dnd5eEvents.CheckModifierSource {
	return dnd5eEvents.CheckModifierSource{
		Name: name, SourceType: "situation",
		SourceRef: &core.Ref{Module: refs.Module, Type: refs.TypeRules, ID: "situation-under-test"},
		EntityID:  entity,
	}
}

func (s *CheckTestSuite) TestMakeCheckCarriesTheSituationsDisadvantage() {
	out, err := MakeCheck(s.ctx, &CheckInput{Game: rulebookGame(),
		Character:  s.seeker(),
		Approaches: []encounter.CheckApproach{route(skills.Perception, 10)},
		Imposed:    []dnd5eEvents.CheckModifierSource{situation("Watching and cheating at once", seekerID)},
		Roller:     s.roller,
	})
	s.Require().NoError(err)

	// Under disadvantage the kept face equals the straight face, so the rule
	// and the notation carry the assertion.
	keep := keepOf(s.T(), out.Calculation)
	s.Require().NotNil(keep)
	s.Equal(dnd5eEvents.KeepDisadvantage, keep.Rule)
	s.Equal("2d20", dieOf(s.T(), out.Calculation).Notation)
	s.Require().Len(keep.Imposed, 1)
	s.Equal("Watching and cheating at once", keep.Imposed[0].Name)
	s.Equal(straightRoll, out.Result.Roll)
}

func (s *CheckTestSuite) TestMakeCheckCarriesTheSituationsAdvantage() {
	out, err := MakeCheck(s.ctx, &CheckInput{Game: rulebookGame(),
		Character:  s.seeker(),
		Approaches: []encounter.CheckApproach{route(skills.Perception, 10)},
		Granted:    []dnd5eEvents.CheckModifierSource{situation("Watched", seekerID)},
		Roller:     s.roller,
	})
	s.Require().NoError(err)

	keep := keepOf(s.T(), out.Calculation)
	s.Require().NotNil(keep)
	s.Equal(dnd5eEvents.KeepAdvantage, keep.Rule)
	s.Equal(advantageRoll, out.Result.Roll)
	s.Require().Len(keep.Granted, 1)
	s.Equal("Watched", keep.Granted[0].Name)
}

func (s *CheckTestSuite) TestASituationalDisadvantageCancelsRage() {
	out, err := MakeCheck(s.ctx, &CheckInput{Game: rulebookGame(),
		Character:  s.seeker(s.raging()),
		Approaches: []encounter.CheckApproach{route(skills.Athletics, 12)},
		Imposed:    []dnd5eEvents.CheckModifierSource{situation("Watching and cheating at once", seekerID)},
		Roller:     s.roller,
	})
	s.Require().NoError(err)

	keep := keepOf(s.T(), out.Calculation)
	s.Require().NotNil(keep)
	s.Equal(dnd5eEvents.KeepCancelled, keep.Rule)
	s.Require().Len(keep.Granted, 1)
	s.Equal("Raging", keep.Granted[0].Name)
	s.Require().Len(keep.Imposed, 1)
	s.Equal("Watching and cheating at once", keep.Imposed[0].Name)
	s.Equal("1d20", dieOf(s.T(), out.Calculation).Notation)
	s.Equal(straightRoll, out.Result.Roll)
}
