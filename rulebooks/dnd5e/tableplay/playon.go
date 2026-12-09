// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay

import (
	"context"
	"fmt"
	"time"
)

// PlayOnInput is the input to PlayOn.
type PlayOnInput struct {
	Data   SittingData
	Member string
	Roller Roller

	// At is the nudge's time on the host's own clock.
	At time.Time

	// Teller tells each guard what a player in his seat would be told.
	Teller Teller

	// Checker rolls a guard's Perception and a guard's turn.
	Checker Checker

	// Door takes every coin and every use the verb pays.
	Door Door
}

// PlayOnOutput is the result of PlayOn.
type PlayOnOutput struct {
	Data    SittingData
	Steps   []Step
	Wallets []WalletChange
}

// PlayOn is the nudge any seated member may send once a guard's wait has
// passed. THIS IS A STUB for the commit that moves the fixtures onto it: no
// guard's cup is ever down yet, so nothing is due, and it returns the sitting
// as it was with no step and no error. It returns ErrNilInput for a nil input.
func PlayOn(_ context.Context, in *PlayOnInput) (*PlayOnOutput, error) {
	if in == nil || in.Member == "" || in.Roller == nil || in.Door == nil {
		return nil, fmt.Errorf("%w: PlayOn", ErrNilInput)
	}

	return &PlayOnOutput{Data: cloneData(in.Data)}, nil
}
