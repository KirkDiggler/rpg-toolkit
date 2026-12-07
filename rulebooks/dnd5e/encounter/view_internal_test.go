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

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/mind/behavior"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// hurtHall is the landing hall with the guard at the hit points given.
func hurtHall(t *testing.T, row Answer, hit int) *Encounter {
	t.Helper()
	in := landSetup(handRoutine(dealtRecipe(t, "dealt", nil), row))
	in.Sheets = sheetFacts{
		"alice": {SpeedFeet: 30}, "bob": {SpeedFeet: 30},
		lGuard: {SpeedFeet: 30, HitPoints: hit, MaxHitPoints: 10},
	}
	enc, err := NewEncounter(in)
	require.NoError(t, err)

	return enc
}

func TestAHitPointsRowHoldsOnASendersMoment(t *testing.T) {
	row := cardRow
	row.When = []behavior.When{{HitPoints: &behavior.HitPointsWhen{AtMost: 50, Percent: true}}}

	out, err := hurtHall(t, row, 3).Land(landDealt(""))
	require.NoError(t, err)
	require.True(t, out.Answered, "positive first: 3 of 10 is at most half, so the row holds")

	out, err = hurtHall(t, row, 10).Land(landDealt(""))
	require.NoError(t, err)
	require.False(t, out.Answered, "whole, the row is not eligible")
}

// foeHall is the landing hall with a wolf of a hostile faction at the cell
// given, beside the guard. Two monsters make no fight (a fight needs a player),
// so the guard stays on the world's clock and can be landed on. Both carry a
// club (reach 5).
func foeHall(t *testing.T, row Answer, wolf SheetFacts, at spatial.Position, guard SheetFacts) *Encounter {
	t.Helper()
	in := landSetup(handRoutine(dealtRecipe(t, "dealt", nil), row))
	in.Field.Factions = append(in.Field.Factions, FactionInput{ID: "wolves"})
	in.Field.Dispositions = []DispositionInput{
		{Between: [2]FactionID{postedGarrison, FactionParty}, Stance: StanceNeutral},
		{Between: [2]FactionID{postedGarrison, "wolves"}, Stance: StanceHostile},
		{Between: [2]FactionID{FactionParty, "wolves"}, Stance: StanceNeutral},
	}
	in.Members = append(in.Members, MemberInput{ID: "wolf", Kind: KindMonster, Faction: "wolves", Position: at})
	club := ActionView{Ref: core.Ref{Module: "test", Type: "actions", ID: "club"}, Name: "Club", RangeFeet: 5}
	guard.Actions = []ActionView{club}
	wolf.Actions = []ActionView{club}
	in.Sheets = sheetFacts{"alice": {SpeedFeet: 30}, "bob": {SpeedFeet: 30}, lGuard: guard, "wolf": wolf}
	enc, err := NewEncounter(in)
	require.NoError(t, err)
	require.Empty(t, enc.bubbles, "monsters alone make no fight: the guard is on the world's clock")

	return enc
}

// Threat is who else could reach the cell a row's move would land on, and for
// a row that does not move it is where he stands: meaningful off his turn, so
// a sender's row can read it. A foe who can reach him is a threat; none is not.
func TestAThreatRowHoldsOnASendersMoment(t *testing.T) {
	landed := func(threat behavior.ThreatWord, wolf SheetFacts, at spatial.Position) bool {
		row := cardRow
		row.When = []behavior.When{{Threat: threat}}
		out, err := foeHall(t, row, wolf, at, SheetFacts{SpeedFeet: 30}).Land(landDealt(""))
		require.NoError(t, err)

		return out.Answered
	}
	near, far := spatial.Position{X: 6, Y: 1}, spatial.Position{X: 9, Y: 1}
	runner, crawler := SheetFacts{SpeedFeet: 30}, SheetFacts{SpeedFeet: 5}

	require.True(t, landed(behavior.ThreatNone, crawler, far), "positive first: a foe too slow and too far is no threat")
	require.False(t, landed(behavior.ThreatWalk, crawler, far))
	require.True(t, landed(behavior.ThreatWalk, runner, near), "a foe who walks to him and swings is a threat")
	require.False(t, landed(behavior.ThreatNone, runner, near), "and then `threat: none` does not hold")
}

// The host's turn is not read on the world's clock, so it cannot gate a
// verdict, an ask or a landing: a host reporting a turn with no action left
// still leaves him a creature with something to spend, and the enemy in reach
// is in reach (the old social door forced both true for that reason).
func TestAHostsTurnWithNoActionLeftDoesNotGateAVerdictOrALanding(t *testing.T) {
	spent := SheetFacts{SpeedFeet: 30, Turn: &TurnFacts{}}
	row := cardRow
	row.When = []behavior.When{{Enemy: behavior.EnemyReach}}
	enc := foeHall(t, row, SheetFacts{SpeedFeet: 30}, spatial.Position{X: 5, Y: 1}, spent)

	facts, err := enc.factsFor(lGuard)
	require.NoError(t, err)
	require.True(t, facts.CanAttack && facts.CanMove && facts.CanDash, "a verdict is paid out of no action")
	require.True(t, facts.EnemyInReach, "and the enemy beside him is in reach")
	require.False(t, facts.EnemySeen, "the bands stay exclusive")

	out, err := enc.Land(landDealt(""))
	require.NoError(t, err)
	require.True(t, out.Answered, "a landing reads the same: `enemy: reach` holds")
}

// Abilities are read on his real clock: the world's pays for none, so a
// verdict or a landing on the world's clock shows none payable, as the world's
// own turn does; off it, where an action pays for one, it shows what he can pay
// for. A verdict's words are not abilities, so nothing is lost.
func TestAbilitiesAreReadOnHisRealClock(t *testing.T) {
	in := landSetup(handRoutine(dealtRecipe(t, "dealt", nil), cardRow))
	in.Activator = quietActivator{}
	in.Sheets = sheetFacts{"alice": {SpeedFeet: 30}, "bob": {SpeedFeet: 30},
		lGuard: {SpeedFeet: 30, Abilities: []AbilityFacts{{Word: "second wind", Name: "Second Wind", Payable: true}}}}
	enc, err := NewEncounter(in)
	require.NoError(t, err)

	facts, err := enc.factsFor(lGuard)
	require.NoError(t, err)
	require.Empty(t, facts.CanActivate, "the world's clock pays for no ability")

	enc.members[lGuard].Clock = "a-fight"
	facts, err = enc.factsFor(lGuard)
	require.NoError(t, err)
	require.Equal(t, []string{"second wind"}, facts.CanActivate, "positive: off the world's clock the ability he can pay for is on the table")
}

// A guard's own read of a creature cannot fail for want of a cell: an unplaced
// creature has no sightings, and everything else he holds is read.
func TestAGuardsReadOfAnUnplacedCreatureStillAnswers(t *testing.T) {
	enc := hurtHall(t, cardRow, 3)
	facts, err := enc.factsFor(lGuard)
	require.NoError(t, err, "positive first: placed")
	require.Equal(t, 3, facts.HitPoints)

	require.NoError(t, enc.canvas.RemoveEntity(string(lGuard)))
	facts, err = enc.factsFor(lGuard)
	require.NoError(t, err, "no cell, no error")
	require.Equal(t, 3, facts.HitPoints, "what he holds is still read")
	require.False(t, facts.EnemySeen || facts.EnemyInReach, "and he sees nobody")
}

// The same creature, the same round: a world opportunity reads the facts a
// verdict and a landing read, but for the budget the world's turn is gated by.
// Compared with Threat (a function) cleared.
func TestOneViewForEveryDoor(t *testing.T) {
	enc := hurtHall(t, cardRow, 3)
	m := enc.members[lGuard]
	sheet, err := enc.sheetOf(lGuard)
	require.NoError(t, err)

	world, err := enc.buildMonsterView(m, TurnBudget{MovementFeet: sheet.SpeedFeet}, enc.clock.ToData().HighWater, ClockWorld)
	require.NoError(t, err)
	turn := factsFromView(world)
	require.False(t, turn.CanAttack, "positive first: the world's turn is gated by its budget, a swing the world does not pay")
	require.Equal(t, 3, turn.HitPoints)

	world.Budget.AttacksLeft, world.Budget.MovementFeet = 1, max(world.Budget.MovementFeet, FeetPerCell)
	ungated := factsFromView(world)
	got, err := enc.viewFacts(m)
	require.NoError(t, err)
	ungated.Threat, got.Threat = nil, nil
	require.Equal(t, ungated, got, "the one view is the world's view with only its budget raised")

	social, err := enc.factsFor(lGuard)
	require.NoError(t, err)
	social.Threat = nil
	require.Equal(t, got, social, "every door reads him the same")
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
