// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package refs_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
)

// The untrained rule's ref is a singleton, so a roll source built here and one
// built in resolution compare equal by pointer (the namespace's own contract).
func TestUntrainedRefIsASingleton(t *testing.T) {
	require.NotNil(t, refs.Rules.Untrained())
	assert.Same(t, refs.Rules.Untrained(), refs.Rules.Untrained())
}

// It reads as a rule, not as content somebody carries: nothing equips an
// "untrained", and the type segment is what says so on the wire and in a log.
func TestUntrainedRefIsCanonical(t *testing.T) {
	assert.Equal(t, "dnd5e:rules:untrained", refs.Rules.Untrained().String())
}

// The hit-die floor reads as a rule, the same way.
func TestHitDieFloorRefIsCanonical(t *testing.T) {
	assert.Same(t, refs.Rules.HitDieFloor(), refs.Rules.HitDieFloor())
	assert.Equal(t, "dnd5e:rules:hit_die_floor", refs.Rules.HitDieFloor().String())
}

// The initiative rule reads as a rule, the same way.
func TestInitiativeRefIsCanonical(t *testing.T) {
	assert.Same(t, refs.Rules.Initiative(), refs.Rules.Initiative())
	assert.Equal(t, "dnd5e:rules:initiative", refs.Rules.Initiative().String())
}

// The watching-and-cheating rule is the one the session minted, with the same
// string, so a stored roll's source ref still matches and the pointer is shared.
func TestWatchingAndCheatingIsTheRuleTheSessionMinted(t *testing.T) {
	assert.Same(t, refs.Rules.WatchingAndCheating(), refs.Rules.WatchingAndCheating())
	assert.Equal(t, "dnd5e:rules:watching_and_cheating", refs.Rules.WatchingAndCheating().String())
}
