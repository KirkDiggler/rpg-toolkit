// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rpgerr"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/damage"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/saves"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

func TestMakeDeathSaveReportsAuthoritativeOutcomes(t *testing.T) {
	tests := []struct {
		name            string
		roll            int
		outcome         DeathSaveOutcome
		successesAdded  int
		failuresAdded   int
		successes       int
		failures        int
		successesNeeded int
		failuresLeft    int
		hp              int
		continuation    DeathSaveContinuation
	}{
		{
			name: "natural 1", roll: 1, outcome: DeathSaveOutcomeCriticalFail,
			failuresAdded: 2, failures: 2, successesNeeded: 3, failuresLeft: 1,
			continuation: DeathSaveContinuationEndTurn,
		},
		{
			name: "lower failure boundary", roll: 2, outcome: DeathSaveOutcomeFailure,
			failuresAdded: 1, failures: 1, successesNeeded: 3, failuresLeft: 2,
			continuation: DeathSaveContinuationEndTurn,
		},
		{
			name: "upper failure boundary", roll: 9, outcome: DeathSaveOutcomeFailure,
			failuresAdded: 1, failures: 1, successesNeeded: 3, failuresLeft: 2,
			continuation: DeathSaveContinuationEndTurn,
		},
		{
			name: "lower success boundary", roll: 10, outcome: DeathSaveOutcomeSuccess,
			successesAdded: 1, successes: 1, successesNeeded: 2, failuresLeft: 3,
			continuation: DeathSaveContinuationEndTurn,
		},
		{
			name: "upper success boundary", roll: 19, outcome: DeathSaveOutcomeSuccess,
			successesAdded: 1, successes: 1, successesNeeded: 2, failuresLeft: 3,
			continuation: DeathSaveContinuationEndTurn,
		},
		{
			name: "natural 20", roll: 20, outcome: DeathSaveOutcomeRecovered,
			successesNeeded: 3, failuresLeft: 3, hp: 1,
			continuation: DeathSaveContinuationKeepTurn,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			char := dyingCharacterForTurn(t, &saves.DeathSaveState{})
			markSaved(char)

			out, err := char.MakeDeathSave(context.Background(), &MakeDeathSaveInput{Thrown: bareDeathSave(tc.roll)})
			require.NoError(t, err)
			require.Equal(t, tc.roll, out.Roll)
			require.Equal(t, tc.outcome, out.Outcome)
			require.Equal(t, tc.successesAdded, out.SuccessesAdded)
			require.Equal(t, tc.failuresAdded, out.FailuresAdded)
			require.Equal(t, tc.successes, out.Progress.Successes)
			require.Equal(t, tc.failures, out.Progress.Failures)
			require.Equal(t, tc.successesNeeded, out.Progress.SuccessesNeeded)
			require.Equal(t, tc.failuresLeft, out.Progress.FailuresRemaining)
			require.Equal(t, tc.hp, char.GetHitPoints())
			require.Equal(t, tc.hp, out.HPRestored)
			require.Equal(t, tc.roll == 20, out.RegainedConscious)
			require.Equal(t, tc.continuation, out.Continuation)
			require.True(t, char.IsDirty(), "an accepted roll must be persisted")
			require.Equal(t, 0, char.CapacityLeft(combat.CapacityDeathSave))
		})
	}
}

func TestMakeDeathSaveTerminalOutcomes(t *testing.T) {
	tests := []struct {
		name         string
		state        *saves.DeathSaveState
		roll         int
		outcome      DeathSaveOutcome
		continuation DeathSaveContinuation
		progress     DeathSaveProgress
	}{
		{
			name: "third success stabilizes", state: &saves.DeathSaveState{Successes: 2}, roll: 10,
			outcome: DeathSaveOutcomeStabilized, continuation: DeathSaveContinuationEndTurn,
			progress: DeathSaveProgress{
				Successes: 3, SuccessesNeeded: 0, FailuresRemaining: 3, Stabilized: true,
			},
		},
		{
			name: "third failure dies", state: &saves.DeathSaveState{Failures: 2}, roll: 9,
			outcome: DeathSaveOutcomeDead, continuation: DeathSaveContinuationAlreadyAdvanced,
			progress: DeathSaveProgress{
				Failures: 3, SuccessesNeeded: 3, FailuresRemaining: 0, Dead: true,
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			char := dyingCharacterForTurn(t, tc.state)
			out, err := char.MakeDeathSave(context.Background(), &MakeDeathSaveInput{
				Thrown: bareDeathSave(tc.roll),
			})
			require.NoError(t, err)
			require.Equal(t, tc.outcome, out.Outcome)
			require.Equal(t, tc.continuation, out.Continuation)
			require.Equal(t, tc.progress, out.Progress)
		})
	}
}

func TestDyingTurnBanksExactlyOneDeathSave(t *testing.T) {
	char := bareCharacterAtZero(&saves.DeathSaveState{})
	char.actionEconomy = &ActionEconomyData{
		TurnNumber: 7, ActionsRemaining: 0, BonusActionsRemaining: 0,
		MovementRemaining: 5,
		Granted:           map[GrantedActionKey]int{GrantedDeathSaves: 9},
	}

	refreshed, err := char.RefreshForTurn(context.Background(), &RefreshForTurnInput{
		TurnNumber: 8,
		Speed:      30,
	})
	require.NoError(t, err)
	require.True(t, refreshed.Reseeded)
	require.Equal(t, 1, char.GetActionEconomy().ActionsRemaining)
	require.Equal(t, 1, char.GetActionEconomy().BonusActionsRemaining)
	require.Equal(t, 30, char.GetActionEconomy().MovementRemaining)
	require.Equal(t, 1, char.GetActionEconomy().Granted[GrantedDeathSaves])

	_, err = char.MakeDeathSave(context.Background(), &MakeDeathSaveInput{Thrown: bareDeathSave(10)})
	require.NoError(t, err)
	require.Zero(t, char.CapacityLeft(combat.CapacityDeathSave))

	out, err := char.MakeDeathSave(context.Background(), &MakeDeathSaveInput{Thrown: bareDeathSave(10)})
	require.Error(t, err)
	require.Nil(t, out)
	require.Equal(t, rpgerr.CodeResourceExhausted, rpgerr.GetCode(err))
}

func TestMakeDeathSaveNatural20KeepsTheActiveTurn(t *testing.T) {
	char := dyingCharacterForTurn(t, &saves.DeathSaveState{Successes: 1, Failures: 2})
	before := *char.GetActionEconomy()

	out, err := char.MakeDeathSave(context.Background(), &MakeDeathSaveInput{
		Thrown: bareDeathSave(20),
	})
	require.NoError(t, err)
	require.Equal(t, DeathSaveOutcomeRecovered, out.Outcome)
	require.Equal(t, 1, char.GetHitPoints())
	require.Equal(t, 0, char.GetDeathSaveState().Successes)
	require.Equal(t, 0, char.GetDeathSaveState().Failures)
	require.False(t, char.GetDeathSaveState().Stabilized)
	require.False(t, char.GetDeathSaveState().Dead)
	require.Equal(t, before.ActionsRemaining, char.GetActionEconomy().ActionsRemaining)
	require.Equal(t, before.BonusActionsRemaining, char.GetActionEconomy().BonusActionsRemaining)
	require.Equal(t, before.MovementRemaining, char.GetActionEconomy().MovementRemaining)
}

func TestDeathSaveStateCannotBeMutatedThroughLegacyCharacterDoors(t *testing.T) {
	t.Run("getter returns a defensive copy", func(t *testing.T) {
		char := bareCharacterAtZero(&saves.DeathSaveState{Successes: 1, Failures: 1})
		markSaved(char)

		exposed := char.GetDeathSaveState()
		exposed.Successes = 3
		exposed.Failures = 3
		exposed.Stabilized = true
		exposed.Dead = true

		require.Equal(t, &saves.DeathSaveState{Successes: 1, Failures: 1}, char.GetDeathSaveState())
		require.Equal(t, combat.LifeStateDying, char.LifeState())
		require.False(t, char.IsDirty())
	})

	t.Run("low-level damage rule cannot bypass Character ApplyDamage", func(t *testing.T) {
		char := bareCharacterAtZero(&saves.DeathSaveState{Failures: 1})
		markSaved(char)

		result, err := saves.TakeDamageWhileUnconscious(context.Background(),
			&saves.DamageWhileUnconsciousInput{
				State:      char.GetDeathSaveState(),
				IsCritical: true,
			})
		require.NoError(t, err)
		require.Equal(t, &saves.DeathSaveState{Failures: 3, Dead: true}, result.State)
		require.Equal(t, &saves.DeathSaveState{Failures: 1}, char.GetDeathSaveState())
		require.Equal(t, combat.LifeStateDying, char.LifeState())
		require.False(t, char.IsDirty())
	})

	t.Run("deprecated Character mutation methods refuse to mutate", func(t *testing.T) {
		char := bareCharacterAtZero(&saves.DeathSaveState{Failures: 2})
		markSaved(char)

		result, err := char.TakeDamageWhileUnconscious(context.Background(),
			&TakeDamageWhileUnconsciousInput{IsCritical: true})
		require.Error(t, err)
		require.Equal(t, rpgerr.CodeInvalidState, rpgerr.GetCode(err))
		require.Nil(t, result)
		require.Equal(t, &saves.DeathSaveState{Failures: 2}, char.GetDeathSaveState())
		require.False(t, char.IsDirty())

		dead := bareCharacterAtZero(&saves.DeathSaveState{Failures: 3, Dead: true})
		markSaved(dead)
		err = dead.ResetDeathSaveState()
		require.Error(t, err)
		require.Equal(t, rpgerr.CodeInvalidState, rpgerr.GetCode(err))
		require.Equal(t, &saves.DeathSaveState{Failures: 3, Dead: true}, dead.GetDeathSaveState())
		require.Equal(t, combat.LifeStateDead, dead.LifeState())
		require.False(t, dead.IsDirty())
	})
}

func TestDeathSaveStateDoesNotAliasPersistenceBoundaries(t *testing.T) {
	t.Run("Load clones caller state", func(t *testing.T) {
		input := &Data{RaceID: "human", Level: 1,
			ID: "load-alias", HitPoints: 0, MaxHitPoints: 10,
			DeathSaveState: &saves.DeathSaveState{Failures: 3, Dead: true},
		}
		char, err := Load(context.Background(), input)
		require.NoError(t, err)
		markSaved(char)

		input.DeathSaveState.Failures = 0
		input.DeathSaveState.Dead = false
		input.DeathSaveState.Stabilized = true

		require.Equal(t, combat.LifeStateDead, char.LifeState())
		require.Equal(t, &saves.DeathSaveState{Failures: 3, Dead: true}, char.GetDeathSaveState())
		require.False(t, char.IsDirty())
	})

	t.Run("ToData returns a detached state", func(t *testing.T) {
		char := bareCharacterAtZero(&saves.DeathSaveState{Failures: 3, Dead: true})
		markSaved(char)

		exported := mustToData(t, char)
		require.NotNil(t, exported.DeathSaveState)
		exported.DeathSaveState.Failures = 0
		exported.DeathSaveState.Dead = false
		exported.DeathSaveState.Stabilized = true

		require.Equal(t, combat.LifeStateDead, char.LifeState())
		require.Equal(t, &saves.DeathSaveState{Failures: 3, Dead: true}, char.GetDeathSaveState())
		require.False(t, char.IsDirty())
	})

	t.Run("nil state remains safe and detached", func(t *testing.T) {
		input := &Data{RaceID: "human", Level: 1, ID: "nil-alias", HitPoints: 0, MaxHitPoints: 10}
		char, err := Load(context.Background(), input)
		require.NoError(t, err)
		markSaved(char)

		require.Nil(t, mustToData(t, char).DeathSaveState)
		require.Equal(t, combat.LifeStateDying, char.LifeState())
		require.Equal(t, &saves.DeathSaveState{}, char.GetDeathSaveState())
		require.False(t, char.IsDirty())
	})
}

func TestDeathSaveProgressRoundTripsExactly(t *testing.T) {
	char := dyingCharacterForTurn(t, &saves.DeathSaveState{Successes: 1, Failures: 1})
	_, err := char.MakeDeathSave(context.Background(), &MakeDeathSaveInput{
		Thrown: bareDeathSave(10),
	})
	require.NoError(t, err)
	require.True(t, char.IsDirty())

	data := mustToData(t, char)
	require.Equal(t, &saves.DeathSaveState{Successes: 2, Failures: 1}, data.DeathSaveState)

	loaded, err := Load(context.Background(), data)
	require.NoError(t, err)
	require.Equal(t, &saves.DeathSaveState{Successes: 2, Failures: 1}, loaded.GetDeathSaveState())
}

func TestMakeDeathSaveRefusalsChangeNothing(t *testing.T) {
	tests := []struct {
		name    string
		char    func(*testing.T) *Character
		input   *MakeDeathSaveInput
		code    rpgerr.Code
		message string
	}{
		{
			name: "nil input", char: func(t *testing.T) *Character { return dyingCharacterForTurn(t, nil) },
			input: nil,
			code:  rpgerr.CodeInvalidArgument, message: "death save input is required",
		},
		{
			name: "not thrown", char: func(t *testing.T) *Character { return dyingCharacterForTurn(t, nil) },
			input: &MakeDeathSaveInput{},
			code:  rpgerr.CodeInvalidArgument, message: "a death save comes thrown: nothing here rolls it",
		},
		{
			name: "conscious", char: func(t *testing.T) *Character {
				char := dyingCharacterForTurn(t, nil)
				char.hitPoints = 1
				return char
			},
			input: &MakeDeathSaveInput{Thrown: bareDeathSave(10)},
			code:  rpgerr.CodeInvalidState, message: "character is conscious and cannot make a death save",
		},
		{
			name: "stabilized", char: func(t *testing.T) *Character {
				return dyingCharacterForTurn(t, &saves.DeathSaveState{Successes: 3, Stabilized: true})
			},
			input: &MakeDeathSaveInput{Thrown: bareDeathSave(10)},
			code:  rpgerr.CodeInvalidState, message: "character is stabilized and cannot make a death save",
		},
		{
			name: "dead", char: func(t *testing.T) *Character {
				return dyingCharacterForTurn(t, &saves.DeathSaveState{Failures: 3, Dead: true})
			},
			input: &MakeDeathSaveInput{Thrown: bareDeathSave(10)},
			code:  rpgerr.CodeInvalidState, message: "character is dead and cannot make a death save",
		},
		{
			name: "capacity spent", char: func(t *testing.T) *Character {
				char := dyingCharacterForTurn(t, nil)
				char.SpendCapacity(combat.CapacityDeathSave, 1)
				markSaved(char)
				return char
			},
			input: &MakeDeathSaveInput{Thrown: bareDeathSave(10)},
			code:  rpgerr.CodeResourceExhausted, message: "death save capacity is spent",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			char := tc.char(t)
			markSaved(char)

			out, err := char.MakeDeathSave(context.Background(), tc.input)
			require.Error(t, err)
			require.Nil(t, out)
			require.Equal(t, tc.code, rpgerr.GetCode(err))
			require.Equal(t, tc.message, err.Error())
			require.False(t, char.IsDirty())
		})
	}
}

func TestCostAndEligibilityOfDeathSave(t *testing.T) {
	char := dyingCharacterForTurn(t, nil)
	cost, err := CostOfDeathSave(char)
	require.NoError(t, err)
	require.Equal(t, &combat.SpendProfile{
		Capacity: map[combat.CapacityType]int{combat.CapacityDeathSave: 1},
	}, cost)
	require.True(t, CanMakeDeathSave(char))

	char.SpendCapacity(combat.CapacityDeathSave, 1)
	require.False(t, CanMakeDeathSave(char))

	cost, err = CostOfDeathSave(nil)
	require.Error(t, err)
	require.Nil(t, cost)
	require.Equal(t, rpgerr.CodeNil, rpgerr.GetCode(err))
}

func TestApplyDamageAtZeroOwnsDeathSaveFailures(t *testing.T) {
	tests := []struct {
		name       string
		state      *saves.DeathSaveState
		critical   bool
		want       *saves.DeathSaveState
		wantDamage int
	}{
		{
			name: "normal damage adds one failure", state: &saves.DeathSaveState{Successes: 1},
			want: &saves.DeathSaveState{Successes: 1, Failures: 1}, wantDamage: 4,
		},
		{
			name: "critical damage adds two failures", state: &saves.DeathSaveState{}, critical: true,
			want: &saves.DeathSaveState{Failures: 2}, wantDamage: 4,
		},
		{
			name:  "stabilized character loses stabilization before failure",
			state: &saves.DeathSaveState{Successes: 3, Stabilized: true},
			want:  &saves.DeathSaveState{Successes: 3, Failures: 1}, wantDamage: 4,
		},
		{
			name: "third failure is death", state: &saves.DeathSaveState{Failures: 2},
			want: &saves.DeathSaveState{Failures: 3, Dead: true}, wantDamage: 4,
		},
		{
			name: "dead ignores further failures", state: &saves.DeathSaveState{Failures: 3, Dead: true},
			want: &saves.DeathSaveState{Failures: 3, Dead: true}, wantDamage: 4,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			char := bareCharacterAtZero(tc.state)
			markSaved(char)
			result := char.ApplyDamage(context.Background(), &combat.ApplyDamageInput{
				Instances:  []combat.DamageInstance{{Amount: 4, Type: string(damage.Slashing)}},
				IsCritical: tc.critical,
			})

			require.Equal(t, tc.wantDamage, result.TotalDamage)
			require.Equal(t, tc.want, char.GetDeathSaveState())
			require.Equal(t, tc.want, mustToData(t, char).DeathSaveState)
			if tc.state.Dead {
				require.False(t, char.IsDirty(), "dead damage causes no authoritative transition")
			} else {
				require.True(t, char.IsDirty())
			}
		})
	}
}

func TestZeroAppliedDamageDoesNotChangeDeathSaveProgress(t *testing.T) {
	twelve := 12
	settled, err := combat.SettleDamage(&combat.SettleDamageInput{
		Dealt: []dnd5eEvents.DamageComponent{{DamageType: damage.Fire, Roll: dnd5eEvents.RollComponent{
			Source:   dnd5eEvents.RollSource{Ref: refs.Weapons.Longsword(), Name: "Longsword"},
			Modifier: &twelve,
		}}},
		Multipliers: []dnd5eEvents.DamageMultiplier{{
			Source:     dnd5eEvents.RollSource{Ref: refs.MonsterTraits.Immunity(), Name: "Immunity", SourceID: "defender-1"},
			DamageType: damage.Fire,
			Factor:     dnd5eEvents.DamageFactorImmunity,
		}},
	})
	require.NoError(t, err)
	instances, total := settled.FinalDamage()
	require.Zero(t, total)
	require.Empty(t, instances)

	immuneInput := &combat.ApplyDamageInput{}
	for _, instance := range instances {
		immuneInput.Instances = append(immuneInput.Instances, combat.DamageInstance{
			Amount: instance.Amount,
			Type:   string(instance.Type),
		})
	}
	inputs := []*combat.ApplyDamageInput{
		{},
		immuneInput,
		{Instances: []combat.DamageInstance{{Amount: 0, Type: string(damage.Fire)}}},
	}
	for _, input := range inputs {
		char := bareCharacterAtZero(&saves.DeathSaveState{Successes: 3, Stabilized: true})
		markSaved(char)
		result := char.ApplyDamage(context.Background(), input)
		require.Zero(t, result.TotalDamage)
		require.Equal(t, &saves.DeathSaveState{Successes: 3, Stabilized: true}, char.GetDeathSaveState())
		require.False(t, char.IsDirty())
	}
}

func TestHealingOwnsLifeStateTransitions(t *testing.T) {
	t.Run("dead refuses ordinary healing", func(t *testing.T) {
		char, bus := attachedCharacter(t, &saves.DeathSaveState{Failures: 3, Dead: true})
		markSaved(char)
		err := dnd5eEvents.HealingReceivedTopic.On(bus).Publish(context.Background(), dnd5eEvents.HealingReceivedEvent{
			TargetID: char.GetID(), Amount: 5, Source: "cure_wounds",
		})
		require.Error(t, err)
		require.Equal(t, rpgerr.CodeInvalidState, rpgerr.GetCode(err))
		require.Equal(t, 0, char.GetHitPoints())
		require.Equal(t, &saves.DeathSaveState{Failures: 3, Dead: true}, char.GetDeathSaveState())
		require.False(t, char.IsDirty())
	})

	for _, state := range []*saves.DeathSaveState{
		{Successes: 1, Failures: 1},
		{Successes: 3, Failures: 1, Stabilized: true},
	} {
		char, bus := attachedCharacter(t, state)
		err := dnd5eEvents.HealingReceivedTopic.On(bus).Publish(context.Background(), dnd5eEvents.HealingReceivedEvent{
			TargetID: char.GetID(), Amount: 5, Source: "cure_wounds",
		})
		require.NoError(t, err)
		require.Equal(t, 5, char.GetHitPoints())
		require.Equal(t, &saves.DeathSaveState{}, char.GetDeathSaveState())
		view, viewErr := char.StatusView(&StatusViewInput{})
		require.NoError(t, viewErr)
		require.Equal(t, combat.LifeStateConscious, view.View.LifeState)
		require.Nil(t, view.View.DeathSaves)
	}
}

func dyingCharacterForTurn(t *testing.T, state *saves.DeathSaveState) *Character {
	t.Helper()
	char := bareCharacterAtZero(state)
	char.actionEconomy = &ActionEconomyData{
		TurnNumber: 0, ActionsRemaining: 0, BonusActionsRemaining: 0,
		ReactionsRemaining: 0, MovementRemaining: 0,
		Granted: map[GrantedActionKey]int{GrantedAttacks: 4},
	}
	out, err := char.RefreshForTurn(context.Background(), &RefreshForTurnInput{TurnNumber: 1, Speed: 30})
	require.NoError(t, err)
	require.True(t, out.Reseeded)
	require.Equal(t, 1, char.actionEconomy.ActionsRemaining)
	require.Equal(t, 1, char.actionEconomy.BonusActionsRemaining)
	require.Equal(t, 1, char.actionEconomy.ReactionsRemaining)
	require.Equal(t, 30, char.actionEconomy.MovementRemaining)
	wantDeathSaves := 0
	if combat.ParticipationFor(char.lifeState()).NeedsDeathSave {
		wantDeathSaves = 1
	}
	require.Equal(t, wantDeathSaves, char.actionEconomy.Granted[GrantedDeathSaves])
	return char
}

func bareCharacterAtZero(state *saves.DeathSaveState) *Character {
	if state == nil {
		state = &saves.DeathSaveState{}
	}
	copyState := *state
	return &Character{
		id: "death-save-char", raceID: "human", hitPoints: 0, maxHitPoints: 10,
		classID:        classes.Fighter,
		levels:         syntheticLevels(classes.Fighter, 1),
		deathSaveState: &copyState,
	}
}

func attachedCharacter(t *testing.T, state *saves.DeathSaveState) (*Character, events.EventBus) {
	t.Helper()
	char := bareCharacterAtZero(state)
	bus := events.NewEventBus()
	require.NoError(t, char.SheetKeeper().Apply(context.Background(), bus))
	return char, bus
}

// bareDeathSave is a death save the courier threw: a d20 showing face and
// nothing added.
func bareDeathSave(face int) *dnd5eEvents.RollCalculation {
	return dnd5eEvents.NewRollCalculation([]dnd5eEvents.RollComponent{
		{Source: dnd5eEvents.RollSource{Ref: refs.Actions.DeathSave(), Name: "Death Save", SourceID: "dying"},
			Dice: &dnd5eEvents.DiceTrace{Notation: "1d20", DieSize: 20, OriginalRolls: []int{face}, FinalRolls: []int{face}, Subtotal: face}},
	})
}

// thrownDeathSave is a death save the courier threw: a d20 showing face,
// then a status's minus 3.
func thrownDeathSave(face int) *dnd5eEvents.RollCalculation {
	minus := -3
	return dnd5eEvents.NewRollCalculation([]dnd5eEvents.RollComponent{
		{Source: dnd5eEvents.RollSource{Ref: refs.Actions.DeathSave(), Name: "Death Save", SourceID: "dying"},
			Dice: &dnd5eEvents.DiceTrace{Notation: "1d20", DieSize: 20, OriginalRolls: []int{face}, FinalRolls: []int{face}, Subtotal: face}},
		{Source: dnd5eEvents.RollSource{Ref: refs.Spells.Bane(), Name: "Bane", SourceID: "cultist"}, Modifier: &minus},
	})
}

// A thrown death save is classified here and rolls nothing: a 10 with a
// minus 3 fails at 7, a natural 20 with a minus 3 still brings the
// character back at 1, and a natural 1 is still two failures. The turn's
// one death save is spent either way.
func TestMakeDeathSaveReadsAThrownSave(t *testing.T) {
	for _, tc := range []struct {
		face    int
		outcome DeathSaveOutcome
		total   int
	}{
		{10, DeathSaveOutcomeFailure, 7},
		{20, DeathSaveOutcomeRecovered, 17},
		{1, DeathSaveOutcomeCriticalFail, -2},
	} {
		char := dyingCharacterForTurn(t, nil)
		out, err := char.MakeDeathSave(context.Background(), &MakeDeathSaveInput{Thrown: thrownDeathSave(tc.face)})
		require.NoError(t, err)
		require.Equal(t, tc.outcome, out.Outcome, "face %d", tc.face)
		require.Equal(t, tc.face, out.Roll)
		require.Equal(t, tc.total, out.Calculation.Total)
		require.False(t, CanMakeDeathSave(char), "the turn's death save is spent")
	}
}

// A character holding statuses has its thrown death save read like any
// other: the statuses were heard by the host that threw it.
func TestADeathSaveOfAStatusHolderIsReadThrown(t *testing.T) {
	char := dyingCharacterForTurn(t, nil)
	char.statuses = []status.Data{{ID: "blessed"}}
	markSaved(char)
	out, err := char.MakeDeathSave(context.Background(), &MakeDeathSaveInput{Thrown: thrownDeathSave(10)})
	require.NoError(t, err)
	require.Equal(t, DeathSaveOutcomeFailure, out.Outcome)
}
