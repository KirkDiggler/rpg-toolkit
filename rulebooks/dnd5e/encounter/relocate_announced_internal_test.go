// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

// relocate_announced_internal_test.go is the custody move's half of
// rpg-project#1336: the jail moves the taken through the engine's own
// relocate, and the host hears it for each one jailed.

type jailRecorder struct{ crossed []Boundary }

func (r *jailRecorder) Announce(_ context.Context, _ *Encounter, crossed []Boundary) error {
	r.crossed = append(r.crossed, crossed...)

	return nil
}

// TestAJailAnnouncesEachOneJailed: heldIn's world, the recorder in the quiet
// announcer's place.
func TestAJailAnnouncesEachOneJailed(t *testing.T) {
	enc, r := heldIn(t, CustodyHeld)
	rec := &jailRecorder{}
	enc.announcer = rec

	require.NoError(t, enc.applyJail(r, Jail{Words: "Off you go."}, recognitionLine{}))

	var got []Boundary
	for _, b := range rec.crossed {
		if b.Kind == MemberRelocated {
			got = append(got, b)
		}
	}
	require.Equal(t, []Boundary{{Kind: MemberRelocated, Subject: doorwayWest}}, got)
}
