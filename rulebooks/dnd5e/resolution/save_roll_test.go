// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
)

func TestRollSaveRefusesBothOrNeitherSheet(t *testing.T) {
	roller := &skillRoller{single: 11}
	// Positive first: one sheet rolls, so the refusals below are about the
	// sheets and not about a roll that cannot be made at all.
	_, err := RollSave(context.Background(), &SaveRollInput{
		Character: scoreSeeker(t), Ability: abilities.CON, Roller: roller,
	})
	require.NoError(t, err, "one sheet rolls")
	require.Equal(t, 1, roller.calls)

	_, err = RollSave(context.Background(), &SaveRollInput{
		Character: scoreSeeker(t), Monster: scoreGuard(t), Ability: abilities.CON, Roller: roller,
	})
	require.ErrorIs(t, err, ErrBadParticipant, "both sheets")

	_, err = RollSave(context.Background(), &SaveRollInput{Ability: abilities.CON, Roller: roller})
	require.ErrorIs(t, err, ErrBadParticipant, "neither sheet")
	require.Equal(t, 1, roller.calls, "and no refusal threw a die")
}

func TestRollSaveRefusesAnAbilityItDoesNotKnow(t *testing.T) {
	roller := &skillRoller{single: 11}
	_, err := RollSave(context.Background(), &SaveRollInput{
		Character: scoreSeeker(t), Ability: abilities.WIS, Roller: roller,
	})
	require.NoError(t, err, "a known ability rolls")
	require.Equal(t, 1, roller.calls)

	for _, ability := range []abilities.Ability{"luck", ""} {
		_, err = RollSave(context.Background(), &SaveRollInput{
			Character: scoreSeeker(t), Ability: ability, Roller: roller,
		})
		require.ErrorIs(t, err, ErrBadCheck, "%q", ability)
		require.ErrorContains(t, err, "is not a rulebook ability", "%q", ability)
	}
	require.Equal(t, 1, roller.calls, "and no refusal threw a die")
}
