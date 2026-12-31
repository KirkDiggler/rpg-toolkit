// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

// pressedVerbs is every verb whose door selects a compiled offer through
// [selectCompiledOffer]: Attack, Move, Activate, Cast, DeathSave, EndTurn.
// Speak, Interact and the social menu have no compiled offers and answer
// through their own menus.
var pressedVerbs = []Verb{VerbAttack, VerbMove, VerbActivate, VerbCast, VerbDeathSave, VerbEndTurn}

// TestPressingARefusedRowAnswersItsRefusalNeverStale is the guard for every
// door: an offered row the rules refuse, pressed, answers with that refusal,
// and a verb a blocker refuses answers with the blocker's swing refusal of
// every kind. Neither is "declaration is stale", which rpg-api reads as
// re-read and retry: a retry loop on a refusal. A row unavailable for a
// shortfall (the economy or a pool spent since the read) stays stale.
func TestPressingARefusedRowAnswersItsRefusalNeverStale(t *testing.T) {
	for _, verb := range pressedVerbs {
		t.Run(string(verb)+"/a named row the rules refuse", func(t *testing.T) {
			refusal := errors.New("the rules' own refusal")
			offers := []compiledOffer{{
				verb:        verb,
				declaration: Declaration{Verb: verb, ID: "row", Why: &Shortfall{Reason: ShortfallUnavailable, Text: refusal.Error()}},
				unreadable:  refusal,
			}}
			_, err := selectCompiledOffer(offers, verb, "row")
			require.ErrorIs(t, err, refusal)
			require.NotErrorIs(t, err, ErrStaleDeclaration)
		})
		for _, kind := range []SwingRefusal{SwingRefusedConflict, SwingRefusedNoNumber, SwingRefusedCannotAnswer} {
			t.Run(string(verb)+"/a blocker's "+string(kind)+" refusal", func(t *testing.T) {
				refusal := &SwingRefusedError{Kind: kind, Words: "the statuses' words"}
				blocker := blockedCompiledOffer(verb, TargetMember, Shortfall{Reason: ShortfallUnavailable, Text: refusal.Words})
				blocker.unreadable = refusal
				_, err := selectCompiledOffer([]compiledOffer{blocker}, verb, "any-selector")
				require.ErrorIs(t, err, refusal)
				require.NotErrorIs(t, err, ErrStaleDeclaration)
			})
		}
		t.Run(string(verb)+"/a named row short of its price stays stale", func(t *testing.T) {
			offers := []compiledOffer{{
				verb:        verb,
				declaration: Declaration{Verb: verb, ID: "row", Why: &Shortfall{Reason: ShortfallUnavailable, Text: "spent"}},
			}}
			_, err := selectCompiledOffer(offers, verb, "row")
			require.ErrorIs(t, err, ErrStaleDeclaration)
		})
		t.Run(string(verb)+"/another verb's blocker refuses nothing here", func(t *testing.T) {
			other := VerbAttack
			if verb == VerbAttack {
				other = VerbCast
			}
			blocker := blockedCompiledOffer(other, TargetMember, Shortfall{Reason: ShortfallUnavailable, Text: "x"})
			blocker.unreadable = &SwingRefusedError{Kind: SwingRefusedNoNumber, Words: "x"}
			_, err := selectCompiledOffer([]compiledOffer{blocker}, verb, "any-selector")
			require.ErrorIs(t, err, ErrStaleDeclaration)
		})
	}
}
