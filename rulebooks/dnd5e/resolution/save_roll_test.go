// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"reflect"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
)

func TestRollSaveRefusesBothOrNeitherSheet(t *testing.T) {
	roller := &skillRoller{single: 11}
	// Positive first: one sheet rolls, so the refusals below are about the
	// sheets and not about a roll that cannot be made at all.
	_, err := RollSave(context.Background(), &SaveRollInput{Game: rulebookGame(),
		Character: scoreSeeker(t), Ability: abilities.CON, Roller: roller,
	})
	require.NoError(t, err, "one sheet rolls")
	require.Equal(t, 1, roller.calls)

	_, err = RollSave(context.Background(), &SaveRollInput{Game: rulebookGame(),
		Character: scoreSeeker(t), Monster: scoreGuard(t), Ability: abilities.CON, Roller: roller,
	})
	require.ErrorIs(t, err, ErrBadParticipant, "both sheets")

	_, err = RollSave(context.Background(), &SaveRollInput{Game: rulebookGame(), Ability: abilities.CON, Roller: roller})
	require.ErrorIs(t, err, ErrBadParticipant, "neither sheet")
	require.Equal(t, 1, roller.calls, "and no refusal threw a die")
}

func TestRollSaveRefusesAnAbilityItDoesNotKnow(t *testing.T) {
	roller := &skillRoller{single: 11}
	_, err := RollSave(context.Background(), &SaveRollInput{Game: rulebookGame(),
		Character: scoreSeeker(t), Ability: abilities.WIS, Roller: roller,
	})
	require.NoError(t, err, "a known ability rolls")
	require.Equal(t, 1, roller.calls)

	for _, ability := range []abilities.Ability{"luck", ""} {
		_, err = RollSave(context.Background(), &SaveRollInput{Game: rulebookGame(),
			Character: scoreSeeker(t), Ability: ability, Roller: roller,
		})
		require.ErrorIs(t, err, ErrBadCheck, "%q", ability)
		require.ErrorContains(t, err, "is not a rulebook ability", "%q", ability)
	}
	require.Equal(t, 1, roller.calls, "and no refusal threw a die")
}

func TestAConstitutionSaveIsRolledForItsTotal(t *testing.T) {
	roller := &skillRoller{single: 9}
	out, err := RollSave(context.Background(), &SaveRollInput{Game: rulebookGame(),
		Character: scoreSeeker(t), Ability: abilities.CON, Roller: roller,
	})
	require.NoError(t, err)

	require.Equal(t, 9, out.Roll)
	require.Equal(t, 11, out.Total, "9 + CON 2")
	require.False(t, out.IsNat1)
	require.False(t, out.IsNat20)
	require.Equal(t, "1d20", dieOf(t, out.Calculation).Notation)
	require.NoError(t, dnd5eEvents.ValidateRollCalculation(out.Calculation))

	// The ability picks the modifier: the same die on Strength adds STR 3.
	strong, err := RollSave(context.Background(), &SaveRollInput{Game: rulebookGame(),
		Character: scoreSeeker(t), Ability: abilities.STR, Roller: &skillRoller{single: 9},
	})
	require.NoError(t, err)
	require.Equal(t, 12, strong.Total, "9 + STR 3")

	typ := reflect.TypeOf(SaveRollOutput{})
	for _, name := range []string{"Success", "DC"} {
		_, has := typ.FieldByName(name)
		require.False(t, has, "an output with a %s is a save against a DC, not a roll for a score", name)
	}
	_, has := typ.FieldByName("Total")
	require.True(t, has, "the same lookup finds a field that is there")
}

func TestAMonsterRollsAConstitutionSave(t *testing.T) {
	roller := &skillRoller{single: 5}
	out, err := RollSave(context.Background(), &SaveRollInput{Game: rulebookGame(),
		Monster: scoreGuard(t), Ability: abilities.WIS, Roller: roller,
	})
	require.NoError(t, err)
	require.Equal(t, 7, out.Total, "5 + WIS 2: read off the stat block")
	require.Equal(t, 1, roller.calls)

	con, err := RollSave(context.Background(), &SaveRollInput{Game: rulebookGame(),
		Monster: scoreGuard(t), Ability: abilities.CON, Roller: &skillRoller{single: 5},
	})
	require.NoError(t, err)
	require.Equal(t, 5+0, con.Total)
}

func TestASaveProficiencyIsAddedToTheSave(t *testing.T) {
	proficient := func() *character.Data {
		data := scoreSeeker(t)
		data.SavingThrows = map[abilities.Ability]shared.ProficiencyLevel{abilities.CON: shared.Proficient}
		return data
	}
	trained, err := RollSave(context.Background(), &SaveRollInput{Game: rulebookGame(),
		Character: proficient(), Ability: abilities.CON, Roller: &skillRoller{single: 9},
	})
	require.NoError(t, err)
	require.Equal(t, 13, trained.Total, "9 + CON 2 + proficiency 2")

	// The same sheet, an ability it is not proficient in: the bare modifier.
	untrained, err := RollSave(context.Background(), &SaveRollInput{Game: rulebookGame(),
		Character: proficient(), Ability: abilities.DEX, Roller: &skillRoller{single: 9},
	})
	require.NoError(t, err)
	require.Equal(t, 11, untrained.Total, "9 + DEX 2")
}

func TestRollSaveRefusesNoRollerAndNoInput(t *testing.T) {
	_, err := RollSave(context.Background(), &SaveRollInput{Game: rulebookGame(),
		Character: scoreSeeker(t), Ability: abilities.CON, Roller: &skillRoller{single: 9},
	})
	require.NoError(t, err, "with a roller it rolls")

	_, err = RollSave(context.Background(), &SaveRollInput{Game: rulebookGame(), Character: scoreSeeker(t), Ability: abilities.CON})
	require.ErrorIs(t, err, ErrNoRoller)
	require.ErrorContains(t, err, "a saving throw rolls a d20")

	_, err = RollSave(context.Background(), nil)
	require.ErrorIs(t, err, ErrNilInput)
}

func TestRollSaveReportsNatOneAndNatTwentyAndDecidesNothing(t *testing.T) {
	low, err := RollSave(context.Background(), &SaveRollInput{Game: rulebookGame(),
		Character: scoreSeeker(t), Ability: abilities.CON, Roller: &skillRoller{single: 1},
	})
	require.NoError(t, err)
	require.Equal(t, 1, low.Roll)
	require.Equal(t, 3, low.Total, "a 1 is not an automatic failure: 1 + CON 2")
	require.True(t, low.IsNat1)
	require.False(t, low.IsNat20)

	high, err := RollSave(context.Background(), &SaveRollInput{Game: rulebookGame(),
		Character: scoreSeeker(t), Ability: abilities.STR, Roller: &skillRoller{single: 20},
	})
	require.NoError(t, err)
	require.Equal(t, 23, high.Total, "a 20 is not an automatic success: 20 + STR 3")
	require.True(t, high.IsNat20)
	require.False(t, high.IsNat1)
}
