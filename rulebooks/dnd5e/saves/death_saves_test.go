package saves

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/suite"
	"go.uber.org/mock/gomock"

	mock_dice "github.com/KirkDiggler/rpg-toolkit/dice/mock"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
)

type DeathSaveTestSuite struct {
	suite.Suite
	ctrl       *gomock.Controller
	ctx        context.Context
	mockRoller *mock_dice.MockRoller
}

func TestDeathSaveSuite(t *testing.T) {
	suite.Run(t, new(DeathSaveTestSuite))
}

func (s *DeathSaveTestSuite) SetupTest() {
	s.ctrl = gomock.NewController(s.T())
	s.ctx = context.Background()
	s.mockRoller = mock_dice.NewMockRoller(s.ctrl)
}

func (s *DeathSaveTestSuite) TearDownTest() {
	s.ctrl.Finish()
}

// TestDeathSaveStateInitialValues tests that a new DeathSaveState starts with zero successes/failures
func (s *DeathSaveTestSuite) TestDeathSaveStateInitialValues() {
	state := &DeathSaveState{}

	s.Equal(0, state.Successes, "initial successes should be 0")
	s.Equal(0, state.Failures, "initial failures should be 0")
	s.False(state.Stabilized, "should not be stabilized initially")
	s.False(state.Dead, "should not be dead initially")
}

// TestRoll1AddsTwoFailures tests that rolling a 1 adds 2 failures (critical fail)
func (s *DeathSaveTestSuite) TestRoll1AddsTwoFailures() {
	s.mockRoller.EXPECT().Roll(s.ctx, 20).Return(1, nil)

	state := &DeathSaveState{}
	input := &DeathSaveInput{
		Roller:    s.mockRoller,
		State:     state,
		SaverID:   "hero",
		D20Source: dnd5eEvents.RollSource{Ref: refs.Actions.DeathSave(), Name: "Death Save"},
	}

	result, err := MakeDeathSave(s.ctx, input)
	s.Require().NoError(err)
	s.Require().NotNil(result)

	s.Equal(1, result.Roll, "roll should be 1")
	s.Equal(2, result.State.Failures, "rolling 1 should add 2 failures")
	s.Equal(0, result.State.Successes, "successes should remain 0")
	s.True(result.IsCriticalFail, "should be marked as critical fail")
}

// TestRoll2To9AddsOneFailure tests that rolling 2-9 adds 1 failure
func (s *DeathSaveTestSuite) TestRoll2To9AddsOneFailure() {
	testCases := []int{2, 5, 9}

	for _, roll := range testCases {
		s.Run(fmt.Sprintf("roll_%d", roll), func() {
			s.SetupTest() // Reset mock for each subtest
			s.mockRoller.EXPECT().Roll(s.ctx, 20).Return(roll, nil)

			state := &DeathSaveState{}
			input := &DeathSaveInput{
				Roller:    s.mockRoller,
				State:     state,
				SaverID:   "hero",
				D20Source: dnd5eEvents.RollSource{Ref: refs.Actions.DeathSave(), Name: "Death Save"},
			}

			result, err := MakeDeathSave(s.ctx, input)
			s.Require().NoError(err)
			s.Require().NotNil(result)

			s.Equal(roll, result.Roll, "roll should match")
			s.Equal(1, result.State.Failures, "rolling %d should add 1 failure", roll)
			s.Equal(0, result.State.Successes, "successes should remain 0")
			s.False(result.IsCriticalFail, "should not be critical fail")
			s.False(result.IsCriticalSuccess, "should not be critical success")
		})
	}
}

// TestRoll10To19AddsOneSuccess tests that rolling 10-19 adds 1 success
func (s *DeathSaveTestSuite) TestRoll10To19AddsOneSuccess() {
	testCases := []int{10, 15, 19}

	for _, roll := range testCases {
		s.Run(fmt.Sprintf("roll_%d", roll), func() {
			s.SetupTest() // Reset mock for each subtest
			s.mockRoller.EXPECT().Roll(s.ctx, 20).Return(roll, nil)

			state := &DeathSaveState{}
			input := &DeathSaveInput{
				Roller:    s.mockRoller,
				State:     state,
				SaverID:   "hero",
				D20Source: dnd5eEvents.RollSource{Ref: refs.Actions.DeathSave(), Name: "Death Save"},
			}

			result, err := MakeDeathSave(s.ctx, input)
			s.Require().NoError(err)
			s.Require().NotNil(result)

			s.Equal(roll, result.Roll, "roll should match")
			s.Equal(0, result.State.Failures, "failures should remain 0")
			s.Equal(1, result.State.Successes, "rolling %d should add 1 success", roll)
			s.False(result.IsCriticalFail, "should not be critical fail")
			s.False(result.IsCriticalSuccess, "should not be critical success")
		})
	}
}

// TestRoll20RegainsConsciousness tests that rolling 20 regains consciousness at 1 HP
func (s *DeathSaveTestSuite) TestRoll20RegainsConsciousness() {
	s.mockRoller.EXPECT().Roll(s.ctx, 20).Return(20, nil)

	state := &DeathSaveState{Failures: 2} // Even with 2 failures, nat 20 saves you
	input := &DeathSaveInput{
		Roller:    s.mockRoller,
		State:     state,
		SaverID:   "hero",
		D20Source: dnd5eEvents.RollSource{Ref: refs.Actions.DeathSave(), Name: "Death Save"},
	}

	result, err := MakeDeathSave(s.ctx, input)
	s.Require().NoError(err)
	s.Require().NotNil(result)

	s.Equal(20, result.Roll, "roll should be 20")
	s.True(result.IsCriticalSuccess, "should be marked as critical success")
	s.True(result.RegainedConsciousness, "should regain consciousness")
	s.Equal(1, result.HPRestored, "should restore 1 HP")
	// Failures are reset when regaining consciousness
	s.Equal(0, result.State.Failures, "failures should reset on nat 20")
	s.Equal(0, result.State.Successes, "successes should reset on nat 20")
}

// TestThreeFailuresCausesDeath tests that 3 failures results in death
func (s *DeathSaveTestSuite) TestThreeFailuresCausesDeath() {
	s.mockRoller.EXPECT().Roll(s.ctx, 20).Return(5, nil)

	state := &DeathSaveState{Failures: 2} // One more failure = death
	input := &DeathSaveInput{
		Roller:    s.mockRoller,
		State:     state,
		SaverID:   "hero",
		D20Source: dnd5eEvents.RollSource{Ref: refs.Actions.DeathSave(), Name: "Death Save"},
	}

	result, err := MakeDeathSave(s.ctx, input)
	s.Require().NoError(err)
	s.Require().NotNil(result)

	s.Equal(3, result.State.Failures, "should have 3 failures")
	s.True(result.State.Dead, "should be dead with 3 failures")
	s.False(result.State.Stabilized, "dead is not stabilized")
}

// TestThreeSuccessesStabilizes tests that 3 successes results in stabilization
func (s *DeathSaveTestSuite) TestThreeSuccessesStabilizes() {
	s.mockRoller.EXPECT().Roll(s.ctx, 20).Return(15, nil)

	state := &DeathSaveState{Successes: 2} // One more success = stabilized
	input := &DeathSaveInput{
		Roller:    s.mockRoller,
		State:     state,
		SaverID:   "hero",
		D20Source: dnd5eEvents.RollSource{Ref: refs.Actions.DeathSave(), Name: "Death Save"},
	}

	result, err := MakeDeathSave(s.ctx, input)
	s.Require().NoError(err)
	s.Require().NotNil(result)

	s.Equal(3, result.State.Successes, "should have 3 successes")
	s.True(result.State.Stabilized, "should be stabilized with 3 successes")
	s.False(result.State.Dead, "stabilized is not dead")
}

// TestRoll1WithTwoFailuresCausesDeath tests that rolling 1 with 2 existing failures causes death (2 more failures)
func (s *DeathSaveTestSuite) TestRoll1WithTwoFailuresCausesDeath() {
	s.mockRoller.EXPECT().Roll(s.ctx, 20).Return(1, nil)

	state := &DeathSaveState{Failures: 2} // Rolling 1 adds 2, total = 4, capped at 3 = death
	input := &DeathSaveInput{
		Roller:    s.mockRoller,
		State:     state,
		SaverID:   "hero",
		D20Source: dnd5eEvents.RollSource{Ref: refs.Actions.DeathSave(), Name: "Death Save"},
	}

	result, err := MakeDeathSave(s.ctx, input)
	s.Require().NoError(err)
	s.Require().NotNil(result)

	s.True(result.State.Dead, "should be dead")
	s.GreaterOrEqual(result.State.Failures, 3, "should have at least 3 failures")
}

func (s *DeathSaveTestSuite) TestBaneAdjustedTotalClassifiesFacesTwoThroughNineteen() {
	s.mockRoller.EXPECT().Roll(s.ctx, 20).Return(10, nil)
	s.mockRoller.EXPECT().RollN(s.ctx, 1, 4).Return([]int{1}, nil)

	result, err := MakeDeathSave(s.ctx, &DeathSaveInput{
		Roller: s.mockRoller, State: &DeathSaveState{},
		SaverID:   "hero",
		D20Source: dnd5eEvents.RollSource{Ref: refs.Actions.DeathSave(), Name: "Death Save"},
		Contributions: []dnd5eEvents.DiceContribution{{
			Source: dnd5eEvents.RollSource{Ref: refs.Spells.Bane(), Name: "Bane", SourceID: "bard-a"},
			Dice:   "1d4", Subtract: true,
		}},
	})
	s.Require().NoError(err)
	s.Equal(9, result.Calculation.Total)
	s.Equal(1, result.FailuresAdded)
	s.Zero(result.SuccessesAdded)
	s.Require().NoError(dnd5eEvents.ValidateRollCalculation(result.Calculation))
}

func (s *DeathSaveTestSuite) TestNaturalOnePolicyOverridesBaneAdjustedTotal() {
	s.mockRoller.EXPECT().Roll(s.ctx, 20).Return(1, nil)
	s.mockRoller.EXPECT().RollN(s.ctx, 1, 4).Return([]int{4}, nil)

	result, err := MakeDeathSave(s.ctx, &DeathSaveInput{
		Roller: s.mockRoller, State: &DeathSaveState{},
		SaverID:   "hero",
		D20Source: dnd5eEvents.RollSource{Ref: refs.Actions.DeathSave(), Name: "Death Save"},
		Contributions: []dnd5eEvents.DiceContribution{{
			Source: dnd5eEvents.RollSource{Ref: refs.Spells.Bane(), Name: "Bane", SourceID: "bard-a"},
			Dice:   "1d4", Subtract: true,
		}},
	})
	s.Require().NoError(err)
	s.Equal(-3, result.Calculation.Total)
	s.True(result.IsCriticalFail)
	s.Equal(2, result.FailuresAdded)
}

func (s *DeathSaveTestSuite) TestNaturalTwentyPolicyOverridesBaneAdjustedTotal() {
	s.mockRoller.EXPECT().Roll(s.ctx, 20).Return(20, nil)
	s.mockRoller.EXPECT().RollN(s.ctx, 1, 4).Return([]int{4}, nil)

	result, err := MakeDeathSave(s.ctx, &DeathSaveInput{
		Roller: s.mockRoller, State: &DeathSaveState{Failures: 2},
		SaverID:   "hero",
		D20Source: dnd5eEvents.RollSource{Ref: refs.Actions.DeathSave(), Name: "Death Save"},
		Contributions: []dnd5eEvents.DiceContribution{{
			Source: dnd5eEvents.RollSource{Ref: refs.Spells.Bane(), Name: "Bane", SourceID: "bard-a"},
			Dice:   "1d4", Subtract: true,
		}},
	})
	s.Require().NoError(err)
	s.Equal(16, result.Calculation.Total)
	s.True(result.IsCriticalSuccess)
	s.True(result.RegainedConsciousness)
}

// TestDamageWhileUnconsciousAddsOneFailure tests normal damage adds 1 failure
func (s *DeathSaveTestSuite) TestDamageWhileUnconsciousAddsOneFailure() {
	state := &DeathSaveState{}
	input := &DamageWhileUnconsciousInput{
		State:      state,
		IsCritical: false,
	}

	result, err := TakeDamageWhileUnconscious(s.ctx, input)
	s.Require().NoError(err)
	s.Require().NotNil(result)

	s.Equal(1, result.State.Failures, "normal damage should add 1 failure")
	s.False(result.State.Dead, "should not be dead with 1 failure")
}

// TestCriticalDamageWhileUnconsciousAddsTwoFailures tests critical damage adds 2 failures
func (s *DeathSaveTestSuite) TestCriticalDamageWhileUnconsciousAddsTwoFailures() {
	state := &DeathSaveState{}
	input := &DamageWhileUnconsciousInput{
		State:      state,
		IsCritical: true,
	}

	result, err := TakeDamageWhileUnconscious(s.ctx, input)
	s.Require().NoError(err)
	s.Require().NotNil(result)

	s.Equal(2, result.State.Failures, "critical damage should add 2 failures")
	s.False(result.State.Dead, "should not be dead with 2 failures")
}

// TestDamageWhileUnconsciousCausesDeath tests that damage can cause death
func (s *DeathSaveTestSuite) TestDamageWhileUnconsciousCausesDeath() {
	state := &DeathSaveState{Failures: 2}
	input := &DamageWhileUnconsciousInput{
		State:      state,
		IsCritical: false,
	}

	result, err := TakeDamageWhileUnconscious(s.ctx, input)
	s.Require().NoError(err)
	s.Require().NotNil(result)

	s.Equal(3, result.State.Failures, "should have 3 failures")
	s.True(result.State.Dead, "should be dead with 3 failures")
}

// TestNilInputReturnsError tests that nil input returns an error
func (s *DeathSaveTestSuite) TestNilInputReturnsError() {
	result, err := MakeDeathSave(s.ctx, nil)
	s.Require().Error(err)
	s.Nil(result)
	s.Contains(err.Error(), "input cannot be nil")
}

// TestNilStateReturnsError tests that nil state in input returns an error
func (s *DeathSaveTestSuite) TestNilStateReturnsError() {
	input := &DeathSaveInput{
		Roller: s.mockRoller,
		State:  nil,
	}

	result, err := MakeDeathSave(s.ctx, input)
	s.Require().Error(err)
	s.Nil(result)
	s.Contains(err.Error(), "state cannot be nil")
}

func (s *DeathSaveTestSuite) TestResultAuthorsExactProgressDeltas() {
	tests := []struct {
		roll         int
		successes    int
		failures     int
		criticalFail bool
		criticalSave bool
	}{
		{roll: 1, failures: 2, criticalFail: true},
		{roll: 2, failures: 1},
		{roll: 9, failures: 1},
		{roll: 10, successes: 1},
		{roll: 19, successes: 1},
		{roll: 20, criticalSave: true},
	}

	for _, tc := range tests {
		s.Run(fmt.Sprintf("roll_%d", tc.roll), func() {
			s.SetupTest()
			s.mockRoller.EXPECT().Roll(s.ctx, 20).Return(tc.roll, nil)
			result, err := MakeDeathSave(s.ctx, &DeathSaveInput{
				Roller:    s.mockRoller,
				State:     &DeathSaveState{},
				SaverID:   "hero",
				D20Source: dnd5eEvents.RollSource{Ref: refs.Actions.DeathSave(), Name: "Death Save"},
			})
			s.Require().NoError(err)
			s.Equal(tc.successes, result.SuccessesAdded)
			s.Equal(tc.failures, result.FailuresAdded)
			s.Equal(tc.criticalFail, result.IsCriticalFail)
			s.Equal(tc.criticalSave, result.IsCriticalSuccess)
		})
	}
}

// thrown is a death save thrown elsewhere: a d20 showing face, then a
// status's minus 3.
func thrown(face int) *dnd5eEvents.RollCalculation {
	minus := -3
	return dnd5eEvents.NewRollCalculation([]dnd5eEvents.RollComponent{
		{Source: dnd5eEvents.RollSource{Ref: refs.Actions.DeathSave(), Name: "Death Save", SourceID: "dying"},
			Dice: &dnd5eEvents.DiceTrace{Notation: "1d20", DieSize: 20, OriginalRolls: []int{face}, FinalRolls: []int{face}, Subtotal: face}},
		{Source: dnd5eEvents.RollSource{Ref: refs.Spells.Bane(), Name: "Bane", SourceID: "cultist"}, Modifier: &minus},
	})
}

// A thrown death save rolls nothing: a 10 with a minus 3 is a failure at
// 7; a natural 20 and a natural 1 keep their own results whatever is added.
func (s *DeathSaveTestSuite) TestAThrownDeathSaveReadsItsFaceAndTotal() {
	for _, tc := range []struct {
		face                int
		total               int
		successes, failures int
		recovered           bool
	}{
		{face: 10, total: 7, failures: 1},
		{face: 20, total: 17, recovered: true},
		{face: 1, total: -2, failures: 2},
		{face: 13, total: 10, successes: 1},
	} {
		result, err := MakeDeathSave(s.ctx, &DeathSaveInput{
			State: &DeathSaveState{}, SaverID: "dying",
			D20Source: dnd5eEvents.RollSource{Ref: refs.Actions.DeathSave(), Name: "Death Save"},
			Thrown:    thrown(tc.face),
		})
		s.Require().NoError(err)
		s.Equal(tc.face, result.Roll)
		s.Equal(tc.total, result.Calculation.Total)
		s.Equal(tc.successes, result.SuccessesAdded, "face %d", tc.face)
		s.Equal(tc.failures, result.FailuresAdded, "face %d", tc.face)
		s.Equal(tc.recovered, result.RegainedConsciousness, "face %d", tc.face)
	}
}

// A thrown save with a roller or contributions beside it, or with no d20,
// is refused.
func (s *DeathSaveTestSuite) TestAThrownDeathSaveRefusesARollerAndNoD20() {
	in := func() *DeathSaveInput {
		return &DeathSaveInput{State: &DeathSaveState{}, SaverID: "dying",
			D20Source: dnd5eEvents.RollSource{Ref: refs.Actions.DeathSave(), Name: "Death Save"}, Thrown: thrown(10)}
	}
	withRoller := in()
	withRoller.Roller = s.mockRoller
	_, err := MakeDeathSave(s.ctx, withRoller)
	s.ErrorContains(err, "rolls nothing")

	noD20 := in()
	noD20.Thrown = dnd5eEvents.NewRollCalculation(noD20.Thrown.Components[1:])
	_, err = MakeDeathSave(s.ctx, noD20)
	s.ErrorContains(err, "no d20")
}
