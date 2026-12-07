// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

// view_internal_test.go holds S4 of the one-door story (rpg-project#1583,
// "The creature's view"): a creature has ONE view of what he knows and
// notices, and a sender's row means what a driven turn's row means. Before it,
// a row in a landed list could never read his hit points or the threat on him.

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/mind/behavior"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// hurtHall is the landing hall with the guard at the hit points given.
func hurtHall(t *testing.T, row Answer, hit, most int) *Encounter {
	t.Helper()
	in := landSetup(handRoutine(dealtRecipe(t, "dealt", nil), row))
	in.Sheets = sheetFacts{
		"alice": {SpeedFeet: 30}, "bob": {SpeedFeet: 30},
		lGuard: {SpeedFeet: 30, HitPoints: hit, MaxHitPoints: most},
	}
	enc, err := NewEncounter(in)
	require.NoError(t, err)

	return enc
}

func TestAHitPointsRowHoldsOnASendersMoment(t *testing.T) {
	row := cardRow
	row.When = []behavior.When{{HitPoints: &behavior.HitPointsWhen{AtMost: 50, Percent: true}}}

	out, err := hurtHall(t, row, 3, 10).Land(landDealt(""))
	require.NoError(t, err)
	require.True(t, out.Answered, "positive first: 3 of 10 is at most half, so the row holds")

	out, err = hurtHall(t, row, 10, 10).Land(landDealt(""))
	require.NoError(t, err)
	require.False(t, out.Answered, "whole, the row is not eligible")
}

// Threat is who else could reach the cell a row's move would land on, and for
// a row that does not move it is where he stands: meaningful off his turn, so
// a sender's row can read it.
func TestAThreatRowHoldsOnASendersMoment(t *testing.T) {
	row := cardRow
	row.When = []behavior.When{{Threat: behavior.ThreatNone}}
	enc := landHall(t, handRoutine(dealtRecipe(t, "dealt", nil), row))

	out, err := enc.Land(landDealt(""))
	require.NoError(t, err)
	require.True(t, out.Answered, "nobody he holds can reach where he stands, so `threat: none` holds")

	walk := cardRow
	walk.When = []behavior.When{{Threat: behavior.ThreatWalk}}
	enc = landHall(t, handRoutine(dealtRecipe(t, "dealt", nil), walk))
	out, err = enc.Land(landDealt(""))
	require.NoError(t, err)
	require.False(t, out.Answered, "and `threat: walk` does not")
}

// The same creature, the same round: a world opportunity reads the facts a
// landing reads. Compared with Threat (a function) and Numbers cleared.
func TestOneViewForEveryDoor(t *testing.T) {
	enc := hurtHall(t, cardRow, 3, 10)
	m := enc.members[lGuard]
	round := enc.clock.ToData().HighWater
	sheet, err := enc.sheetOf(lGuard)
	require.NoError(t, err)

	world, err := enc.buildMonsterView(m, TurnBudget{MovementFeet: sheet.SpeedFeet}, round, ClockWorld)
	require.NoError(t, err)
	landing, err := enc.viewFacts(m, true)
	require.NoError(t, err)
	want := factsFromView(world)
	want.Threat, landing.Threat = nil, nil
	require.Equal(t, want, landing, "a sender that reads his budget is read as a world opportunity reads him")
	require.Equal(t, 3, landing.HitPoints, "positive first: the view carries what a driven turn sees")

	unbudgeted, err := enc.viewFacts(m, false)
	require.NoError(t, err)
	require.True(t, unbudgeted.CanAttack && unbudgeted.CanMove, "a verdict or a sender's answer is paid out of nothing: something to spend")
	require.False(t, landing.CanAttack, "while the world's clock pays for no swing")
	social, err := enc.factsFor(lGuard)
	require.NoError(t, err)
	social.Threat, unbudgeted.Threat = nil, nil
	require.Equal(t, unbudgeted, social, "every door that reads him unbudgeted reads the same facts")
}

// What a sender hands him is added to his view, and his view is his own: a
// fact only guard B knows holds on B's landing and not on A's.
func TestHisViewIsHisOwn(t *testing.T) {
	row := cardRow
	row.When = []behavior.When{{Fact: behavior.Name{Literal: "vault-code"}}}
	build := func() *Encounter {
		in := landSetup(handRoutine(dealtRecipe(t, "dealt", nil), row))
		in.Members = append(in.Members, MemberInput{ID: "other", Kind: KindMonster, Faction: postedGarrison, Position: spatial.Position{X: 5, Y: 2},
			Behaviors: handRoutine(dealtRecipe(t, "dealt", nil), row)})
		enc, err := NewEncounter(in)
		require.NoError(t, err)
		require.NoError(t, enc.learnFact("other", "vault-code", BeatAnswered, uint64(enc.clock.ToData().HighWater)))

		return enc
	}
	enc := build()
	out, err := enc.Land(&LandInput{Creature: "other", Sender: "cards", Moment: "dealt", Die: &countDie{}})
	require.NoError(t, err)
	require.True(t, out.Answered, "positive first: the one who knows it holds the row")

	out, err = enc.Land(landDealt(""))
	require.NoError(t, err)
	require.False(t, out.Answered, "the other guard does not know it, and his row is not eligible")
}
