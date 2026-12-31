// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
)

// TestARefusedSwingSaysWhyAndIsNeverDescribed: an Attack offer whose
// statuses refuse its swing ([compiledOffer.wieldRefused]) carries the
// refusal's own words as its information and no effect rows: it is never
// described as the attack it cannot be. Unreachable through the doors at
// levels 1 to 5 (a refused main hand is blocked by the projection before an
// offer exists, and no granted attack is refused), so it is pinned here.
func TestARefusedSwingSaysWhyAndIsNeverDescribed(t *testing.T) {
	refused := errors.New("Martial Arts reads a monk level its holder does not have")
	offers := []compiledOffer{{
		declaration:  Declaration{Verb: VerbAttack},
		attack:       &combatActions.Definition{Attack: &combatActions.AttackProfile{}},
		wieldRefused: refused,
	}}

	_, informed := informedAttackOf(&offers[0])
	require.False(t, informed, "a refused swing is asked nothing by its rows")
	require.NoError(t, attachInformation(&attachInformationInput{Offers: offers}))
	require.Equal(t, &ActionInformation{Description: refused.Error()}, offers[0].declaration.Information)
}

// TestARefusedSwingIsUnavailableAndPressingItAnswersItsRefusal: an Attack row
// whose statuses refuse its swing is never offered as available, and its
// selector, pressed, answers with that refusal: never the unwielded strike,
// never stale.
func TestARefusedSwingIsUnavailableAndPressingItAnswersItsRefusal(t *testing.T) {
	refused := &SwingRefusedError{Kind: SwingRefusedNoNumber, Words: "Martial Arts reads a monk level its holder does not have"}
	offers := []compiledOffer{{
		verb:        VerbAttack,
		declaration: Declaration{Verb: VerbAttack, ID: "row", Available: true},
		attack:      &combatActions.Definition{Attack: &combatActions.AttackProfile{}},
	}}

	refuseSwing(&offers[0], refused)

	require.False(t, offers[0].declaration.Available, "a refused swing is not offered")
	require.NotNil(t, offers[0].declaration.Why)
	require.Equal(t, ShortfallUnavailable, offers[0].declaration.Why.Reason)
	require.Equal(t, refused.Words, offers[0].declaration.Why.Text)
	_, err := selectCompiledOffer(offers, VerbAttack, "row")
	require.ErrorIs(t, err, refused, "pressed, it answers its own refusal")
	require.NotErrorIs(t, err, ErrStaleDeclaration)
}
