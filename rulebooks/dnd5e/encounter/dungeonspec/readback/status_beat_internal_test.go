// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package readback

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/mind/machine"
)

// A step on a status given or ended is said in words (rpg-project#1656), from
// the machine-words table like every beat: "when Bob is given the status
// `drunk`, Bob changes to `loud`". "drunk" is our placeholder. (Green first:
// its mutant is the table's Long for the beat emptied, which fails it.)
// stateTold is what the read-back adds to every state change: it is told to the
// whole run (rpg-project#948).
const stateTold = "; the change reach every member of the run, wherever they are, whether or not they saw or heard what caused it"

func TestTheReadBackSaysAStepOnAGivenStatus(t *testing.T) {
	b := &builder{}
	given, _ := b.wakeWords(machine.Transition{On: "status_given:drunk", To: "loud"}, "Bob (bob)")
	require.Equal(t, "when Bob (bob) is given the status `drunk`, in the very verb that gave it, Bob (bob) moves to the state `loud`"+stateTold, given)

	ended, _ := b.wakeWords(machine.Transition{On: "status_ended:drunk", To: "playing"}, "Bob (bob)")
	require.Equal(t, "when Bob (bob) loses the status `drunk`, in the very verb that ended it, Bob (bob) moves to the state `playing`"+stateTold, ended)
}
