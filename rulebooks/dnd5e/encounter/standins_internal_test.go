// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

import (
	"reflect"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestRefusingCapabilitiesLeaveNoInterfaceSlotNil checks only that no
// interface-typed field of RefusingCapabilities (or of its Actors) is left nil,
// except Roller, which is optional and refused loudly at the roll, Disengager,
// whose nil is a defined answer (the ask is skipped and the walk provokes as
// any walk does — see [Disengager]), Dasher, whose nil is one too (a run on
// a turn is refused, told — see [Dasher]), Dodger, whose nil is one as well
// (a cornered Dodge is refused, told — see [Dodger]), and Activator, whose nil makes no
// ability payable (see [Activator]). It cannot
// see whether a stand-in answers what the door actually asks — that invariant
// is held by the behavioural tests in standins_test.go, which construct and
// load from this value (TestNewEncounterConstructsFromRefusingCapabilities,
// TestLoadEncounterLoadsFromRefusingCapabilities), and by the field types,
// which name the wide capability interfaces.
func TestRefusingCapabilitiesLeaveNoInterfaceSlotNil(t *testing.T) {
	var walk func(path string, v reflect.Value)
	walk = func(path string, v reflect.Value) {
		for i := 0; i < v.NumField(); i++ {
			field := v.Type().Field(i)
			name := path + "." + field.Name
			switch {
			case field.Type.Kind() == reflect.Struct:
				walk(name, v.Field(i))
			case field.Type.Kind() != reflect.Interface || field.Name == "Roller" || field.Name == "Disengager" || field.Name == "Dasher" || field.Name == "Dodger" || field.Name == "Activator":
				continue
			default:
				require.False(t, v.Field(i).IsNil(), "%s is nil", name)
			}
		}
	}
	walk("RefusingCapabilities()", reflect.ValueOf(RefusingCapabilities()))
	walk("RefusingActors()", reflect.ValueOf(RefusingActors()))
}

func TestRefusingCapabilitiesStandInAnswers(t *testing.T) {
	asked := []MemberID{"b", "a"}

	t.Run("participation: an empty ask is answered empty", func(t *testing.T) {
		got, err := nobodyDown{}.Assess(nil)
		require.NoError(t, err)
		require.NotNil(t, got)
		require.Empty(t, got.Members)
		require.False(t, got.PartyDefeated)
		require.False(t, got.KeepTurnOrder)
	})
	t.Run("participation: asking about members refuses", func(t *testing.T) {
		got, err := nobodyDown{}.Assess(asked)
		require.ErrorIs(t, err, ErrRefusingParticipation)
		require.Nil(t, got)
	})
	t.Run("sight: zero for every member", func(t *testing.T) {
		got, err := zeroSight{}.Sight(asked)
		require.NoError(t, err)
		require.Equal(t, map[MemberID]int{"a": 0, "b": 0}, got)
	})
	t.Run("initiative refuses", func(t *testing.T) {
		got, err := refusingInitiative{}.RollInitiative(asked)
		require.ErrorIs(t, err, ErrRefusingInitiative)
		require.Nil(t, got)
	})
	t.Run("check resolver refuses", func(t *testing.T) {
		got, err := RefusingCheckResolver{}.ResolveCheck(&ResolveCheckInput{})
		require.ErrorIs(t, err, ErrRefusingCheckResolver)
		require.Nil(t, got)
	})
	t.Run("check resolver refuses the discovery check too", func(t *testing.T) {
		got, err := RefusingCheckResolver{}.ResolveDiscoveryCheck(&ResolveCheckInput{})
		require.ErrorIs(t, err, ErrRefusingCheckResolver)
		require.Nil(t, got)
	})
	t.Run("driver refuses", func(t *testing.T) {
		_, err := RefusingDriver{}.Act(MonsterView{})
		require.ErrorIs(t, err, ErrRefusingDriver)
	})
	t.Run("witness: nobody, as a list", func(t *testing.T) {
		got, err := nobodyPerceives{}.Perceivers(&PerceiversInput{})
		require.NoError(t, err)
		require.NotNil(t, got)
		require.Empty(t, got)
	})
	t.Run("refusing witness refuses every ask", func(t *testing.T) {
		got, err := RefusingWitness{}.Perceivers(&PerceiversInput{})
		require.ErrorIs(t, err, ErrRefusingWitness)
		require.Nil(t, got)
	})
}
