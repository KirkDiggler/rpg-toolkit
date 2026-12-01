// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

// address_test.go holds the gate fixtures several tests are cut from (the
// front gate's recipe, a gate guard who carries its claim and speaks a bump
// line) and what a creature's own picks say to the mover (rpg-project#923).

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/mind/machine"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

const (
	hailGate    = InteractionID("front-gate")
	hailLine    = "Hold up there, friend. What brings you to the gate?"
	hailReach   = 3
	hailGuard   = MemberID("gate-1")
	hailGuard2  = MemberID("gate-2")
	hailVisitor = MemberID("billy")
)

// hailRecipe is the front gate: fresh until a claim admits; a warning moves
// it to warned (anchoring it), which still offers the claim.
func hailRecipe() machine.Recipe {
	return machine.Recipe{
		Ref:     core.Ref{Module: "test", Type: "interactions", ID: "front-gate"},
		Initial: "fresh",
		States: map[string]machine.State{
			"fresh": {Transitions: []machine.Transition{
				{On: "admitted", To: "admitted", Reason: "let through"},
				{On: "warned", To: "warned", Do: []machine.Act{{Anchor: true}}, Reason: "warned once"},
			}},
			"warned":   {Transitions: []machine.Transition{{On: "admitted", To: "admitted", Reason: "let through"}}},
			"admitted": {Terminal: true},
		},
	}
}

// hailClaim is the one claim at the gate: offered while it is fresh, and
// admitting on its verdict.
func hailClaim() []Option {
	return []Option{{
		ID: "guest", Say: "We're invited.",
		Requires: []Trigger{TriggerInteraction{Interaction: hailGate, In: []string{"fresh", "warned"}}},
		Advance:  &Advance{Interaction: hailGate, Success: "admitted"},
		Success:  []Answer{{Weight: 1, Say: "In you go."}},
	}}
}

// hailingGuard is a gate post carrying the claim: a bump gets his bump
// line, an approach his hail.
func hailingGuard(t *testing.T, id MemberID, at spatial.Position) MemberInput {
	t.Helper()
	g := listener(id, at.X, at.Y, recipe(t, "posted", map[string]machine.State{
		"posted": {Transitions: []machine.Transition{
			{On: beatBarred, Do: []machine.Act{{Pick: "barred"}}},
			{On: beatApproached, Do: []machine.Act{{Pick: "approached"}}},
			pickTime,
		}},
	}))
	g.Name, g.Faction = "Gate guard", postedGarrison
	g.BlockingStates = []string{"posted"}
	g.Options = hailClaim()
	table := holds()
	table["barred"] = []Answer{{Weight: 1, Say: bumpLine}}
	table["approached"] = []Answer{{Weight: 1, Say: hailLine}}
	g.Behaviors.Instances[0].Instance.Table = table

	return g
}

// hailSetup is the posted hall with the front gate (approach 2), one guard
// at (6,1) and whatever else is given.
func hailSetup(t *testing.T, sight Sight, members ...MemberInput) *SetupInput {
	t.Helper()
	in := postedSetup(sight, append([]MemberInput{hailingGuard(t, hailGuard, spatial.Position{X: 6, Y: 1})}, members...)...)
	in.Field.Interactions = []InteractionInput{{ID: hailGate, Recipe: hailRecipe()}}

	return in
}

// hailHall opens [hailSetup] with everyone seeing everything.
func hailHall(t *testing.T, members ...MemberInput) *Encounter {
	t.Helper()
	enc, err := NewEncounter(hailSetup(t, everyoneSeesTheWholeMap{}, members...))
	require.NoError(t, err)

	return enc
}

// walk steps a member cell by cell, measured at the hail reach, and
// returns each step's output.
func walk(t *testing.T, enc *Encounter, who MemberID, cells ...spatial.Position) []*StepOutput {
	t.Helper()
	out := make([]*StepOutput, 0, len(cells))
	for _, cell := range cells {
		stepped, err := enc.Step(&StepInput{Member: who, To: cell, Reach: hailReach})
		require.NoError(t, err)
		require.Nil(t, stepped.Stopped, "precondition: nothing is in the way at %v", cell)
		out = append(out, stepped)
	}

	return out
}

// beatsNamed is every beat of one kind alice is told, in order.
func beatsNamed(t *testing.T, enc *Encounter, beat string) []map[string]any {
	t.Helper()
	var out []map[string]any
	for _, b := range storyOf(t, enc) {
		if b["beat"] == beat {
			out = append(out, b)
		}
	}

	return out
}

// distanceTo is how far a member stands from the guard.
func distanceTo(t *testing.T, enc *Encounter, who, guard MemberID) float64 {
	t.Helper()
	a, ok := enc.canvas.GetEntityPosition(string(who))
	require.True(t, ok)
	b, ok := enc.canvas.GetEntityPosition(string(guard))
	require.True(t, ok)

	return enc.Distance(a, b)
}

// answeredSaying is alice's speech version of one creature saying line —
// where the words and whom they were said to travel (rpg-project#933) —
// decoded, nil when there is none.
func answeredSaying(t *testing.T, enc *Encounter, creature MemberID, line string) map[string]any {
	t.Helper()
	for _, b := range storyOf(t, enc) {
		if b["beat"] == BeatSpeech && b["speaker"] == string(creature) && b["words"] == line {
			return b
		}
	}
	return nil
}

func TestTheBumpLineIsSpokenToTheMover(t *testing.T) {
	enc := hailHall(t)
	walk(t, enc, "alice", spatial.Position{X: 2, Y: 1}, spatial.Position{X: 3, Y: 1}, spatial.Position{X: 4, Y: 1}, spatial.Position{X: 5, Y: 1})
	bumped(t, enc, spatial.Position{X: 6, Y: 1}, hailGuard)

	line := answeredSaying(t, enc, hailGuard, bumpLine)
	require.NotNil(t, line)
	require.Equal(t, "alice", line["to"], "his bump line is said to the member who bumped")
}

func TestATimeLineIsSpokenToNobody(t *testing.T) {
	const muttered = "Cold night for it."
	crier := listener("crier", 8, 3, recipe(t, "ready", map[string]machine.State{"ready": {Transitions: []machine.Transition{pickTime}}}))
	crier.Faction = postedGarrison
	crier.Behaviors.Instances[0].Instance.Table = Table{AnswerTime: {{Weight: 1, Say: muttered}}}
	enc := hailHall(t, crier)

	require.NoError(t, enc.spendWorldAction("alice"))
	line := answeredSaying(t, enc, "crier", muttered)
	require.NotNil(t, line, "precondition: his time pick said something")
	require.NotContains(t, line, "to", "a line nobody prompted is said to nobody")
}
