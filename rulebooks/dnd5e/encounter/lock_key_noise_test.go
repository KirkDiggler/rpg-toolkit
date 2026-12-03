// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter_test

// lock_key_noise_test.go pins A KEY OPENS A DOOR QUIETLY (rpg-project#1476):
// the door opened with its key is not a door forced, so nobody listening
// beyond it hears a crash; the same door forced by strength still does.

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

var noiseKey = encounter.CheckApproach{Key: "servant-key"}

// keyedHall is the noise hall with door-ab's lock listing a shoulder and a key.
func keyedHall(t *testing.T) *encounter.Encounter {
	t.Helper()

	setup := noiseHallSetup(
		encounter.DoorIsLocked(encounter.Lock{Approaches: []encounter.CheckApproach{noiseShoulder, noiseKey}}),
		encounter.DoorIsOpen(),
		sheetFacts{
			noiseAlice: {SpeedFeet: 30}, noiseThug: {SpeedFeet: 30},
			noiseKeen: {SpeedFeet: 30, PassivePerception: 15},
		},
		passDriver{},
		at(noiseAlice, encounter.KindPlayer, 9, 5), at(noiseThug, encounter.KindMonster, 3, 5),
		at(noiseKeen, encounter.KindMonster, 15, 1),
	)
	// A KEY IS A HOLDABLE PROP (rpg-project#1492), lying beside alice.
	no := false
	setup.Field.Props = append(setup.Field.Props, encounter.PropInput{
		ID: "servant-key", Ref: "dnd5e:props:test:servant-key", At: spatial.Position{X: 8, Y: 5},
		Holdable: true, BlocksMovement: &no, BlocksLineOfSight: &no,
	})
	enc, err := encounter.NewEncounter(setup)
	require.NoError(t, err)

	return enc
}

func TestAKeyOpensADoorWithNoCrash(t *testing.T) {
	enc := keyedHall(t)
	_, err := enc.Hold(&encounter.HoldInput{Member: noiseAlice, Target: "servant-key"})
	require.NoError(t, err)

	_, err = enc.Unlock(&encounter.UnlockInput{Door: noiseDoorAB, Actor: noiseAlice, Beaten: true, Applied: noiseKey})

	require.NoError(t, err)
	require.Empty(t, soundsHeldBy(t, enc, noiseKeen), "a door opened with its key is quiet work")
}

func TestTheSameDoorForcedByStrengthStillCrashes(t *testing.T) {
	enc := keyedHall(t)

	_, err := enc.Unlock(&encounter.UnlockInput{Door: noiseDoorAB, Actor: noiseAlice, Beaten: true, Total: 17, Applied: noiseShoulder})

	require.NoError(t, err)
	require.Contains(t, soundsHeldBy(t, enc, noiseKeen), encounter.SoundCrash)
}
