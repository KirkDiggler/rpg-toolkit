// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resolution"
)

// TestARestThatTheRunBrokeIsAnInvalidSession: a world with no die, and a hold
// whose effect sits on a member the run does not hold, are the run's fault —
// neither the request nor any one sheet is bad.
func TestARestThatTheRunBrokeIsAnInvalidSession(t *testing.T) {
	for name, cause := range map[string]error{
		"no die":               resolution.ErrNoRoller,
		"a hold on a stranger": resolution.ErrBadParticipant,
	} {
		t.Run(name, func(t *testing.T) {
			err := translateRest("bob", fmt.Errorf("resolution: short rest: %w", cause))
			require.ErrorIs(t, err, ErrInvalidSession)
			require.NotErrorIs(t, err, ErrBadCharacter)
			require.NotErrorIs(t, err, ErrBadRest)
		})
	}
}

// TestADepartureTheRunBrokeIsAnInvalidSession: a hold whose caster the run
// does not hold is the run's fault, not the leaver's sheet.
func TestADepartureTheRunBrokeIsAnInvalidSession(t *testing.T) {
	err := translateDepart("alice", fmt.Errorf("resolution: depart: %w", resolution.ErrBadParticipant))
	require.ErrorIs(t, err, ErrInvalidSession)
	require.NotErrorIs(t, err, ErrBadCharacter)
}

// TestASongWhoseHearersCannotBeToldIsRefusedInWordsAPlayerReads: a song
// whose hearers the run's encounter cannot tell (rpg-toolkit#3314) is still
// the run's fault, ErrInvalidSession to errors.Is, and it reaches the player
// as a sentence found with errors.As, as SavedByOlderVersionError does:
// never "invalid session data", and never the rester's id or the
// resolution's text, which ride in Why for the logs.
func TestASongWhoseHearersCannotBeToldIsRefusedInWordsAPlayerReads(t *testing.T) {
	cause := fmt.Errorf("resolution: short rest: %w: song_of_rest gives to everyone who hears bob", resolution.ErrUnknownHearers)

	err := translateRest("bob", cause)

	require.ErrorIs(t, err, ErrInvalidSession)
	require.NotErrorIs(t, err, ErrBadCharacter)
	var unheard *RestUnheardError
	require.True(t, errors.As(err, &unheard), "the refusal carries its sentence: %v", err)
	require.Equal(t, "Who hears the song cannot be told here, so nobody rests.", unheard.Error())
	require.Equal(t, "bob", unheard.Rester)
	require.Contains(t, unheard.Why, "song_of_rest gives to everyone who hears bob")
}
