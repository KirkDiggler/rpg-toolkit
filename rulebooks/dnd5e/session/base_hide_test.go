// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// base_hide_test.go is the base Hide through the session's doors
// (rpg-project#2029, #2030; rulebook v0.337.26 with resolution v0.117.16):
// the row goes down the described path, spends the action, makes a Stealth
// check against the passive Perception of every hostile that sees the hider
// (worked out in resolution), and gives `hidden` only on a pass. The check is
// returned on [session.ActivateOutput.Check] and recorded as a `checked`
// beat the hider alone reads, folded into her activation.

// settableDice rolls face on every die, clamped to the die: the scene launches
// on 10s (the fixtures' initiative), and a test sets face before the roll it
// is about.
type settableDice struct{ face *int }

func (d settableDice) Roll(_ context.Context, size int) (int, error) {
	return onTheDie(*d.face, size), nil
}

// hideScene is alice, a level-1 fighter, beside the skeleton on her turn,
// and the face her next die rolls.
func hideScene(t *testing.T) (*activationEventScene, *int) {
	t.Helper()
	face := 10
	scene := dicedActivationEventScene(t, armedFighter("alice"), armedFighter("bob"), session.Pass{}, settableDice{&face})
	return scene, &face
}

// hide presses alice's Hide row.
func hide(t *testing.T, scene *activationEventScene) *session.ActivateOutput {
	t.Helper()
	out, err := scene.mgr.Activate(context.Background(), &session.ActivateInput{
		Session: "sess", Member: "alice",
		DeclarationID: activationSelector(t, scene.mgr, "alice", refs.CombatAbilities.Hide().String()),
	})
	require.NoError(t, err)
	return out
}

// holdsHidden is whether alice's stored sheet holds hidden.
func holdsHidden(t *testing.T, scene *activationEventScene) bool {
	t.Helper()
	_, ok := status.Find(storedSheet(t, scene.characters, "alice").Statuses, string(refs.Statuses.Hidden().ID))
	return ok
}

// checkedTold is how many checked beats member was told since the scene.
func checkedTold(t *testing.T, scene *activationEventScene, member string) int {
	t.Helper()
	return len(beatsNamed(scene.since(t, member), encounter.BeatChecked))
}

// TestBaseHideSpendsTheActionAndMakesTheCheck: a 10 beats the skeleton's
// passive Perception; she is hidden, her action is spent and her bonus
// action is not, and the check comes back and is told to her.
func TestBaseHideSpendsTheActionAndMakesTheCheck(t *testing.T) {
	scene, _ := hideScene(t)
	out := hide(t, scene)

	economy := storedSheet(t, scene.characters, "alice").ActionEconomy
	require.Zero(t, economy.ActionsRemaining, "Hide spends the action")
	require.Equal(t, 1, economy.BonusActionsRemaining, "and not the bonus action")
	require.True(t, holdsHidden(t, scene))

	require.NotNil(t, out.Check, "the check comes back on the output")
	require.Equal(t, "alice", out.Check.Checker)
	require.Equal(t, "stealth", out.Check.Skill)
	require.Equal(t, 10, out.Check.Roll)
	require.NotNil(t, out.Check.Calculation)
	require.Equal(t, out.Check.Total, out.Check.Calculation.Total)
	require.Zero(t, out.Check.DC, "against watchers, not a DC")
	require.Len(t, out.Check.Verdicts, 1, "one watcher sees her: the skeleton")
	verdict := out.Check.Verdicts[0]
	require.Equal(t, "skeleton", verdict.Watcher.ID)
	require.Positive(t, verdict.DC)
	require.True(t, verdict.Beaten)
	require.True(t, out.Check.Passed)

	require.Equal(t, 1, checkedTold(t, scene, "alice"), "the check is told to her")
	// THE FOLD, read off the act stream as a client reads it: one activation
	// for her, the Hide row's, carrying the check (absorbed, never a second
	// activation of its own), told exactly as the beat told it.
	var activations []session.ActivateAct
	for _, act := range scene.stream.acts {
		if body, ok := act.Body.(session.ActivateAct); ok && act.Recipient == "alice" {
			activations = append(activations, body)
		}
	}
	require.Len(t, activations, 1, "the check folds into her activation, not one of its own")
	folded := activations[0]
	require.Equal(t, refs.CombatAbilities.Hide().String(), folded.Ability.Ref, "the Hide row's activation")
	require.NotNil(t, folded.Check, "and carries the check")
	require.Equal(t, "alice", folded.Check.By.ID)
	require.Equal(t, "stealth", folded.Check.Skill)
	require.NotNil(t, folded.Check.Roll)
	require.Equal(t, out.Check.Total, folded.Check.Roll.Total)
	require.Len(t, folded.Check.Verdicts, 1, "the watcher she was told of")
	require.Equal(t, "skeleton", folded.Check.Verdicts[0].Watcher.ID)
	require.Equal(t, verdict.DC, folded.Check.Verdicts[0].DC)
	require.True(t, folded.Check.Verdicts[0].Beaten)
	require.True(t, folded.Check.Passed)
}

// TestBaseHideThatFailsGivesNothingAndSpendsTheAction: a 1 does not beat the
// skeleton's passive Perception: no hidden, the action is still gone, and
// the failed check is told.
func TestBaseHideThatFailsGivesNothingAndSpendsTheAction(t *testing.T) {
	scene, face := hideScene(t)
	*face = 1
	out := hide(t, scene)

	require.False(t, holdsHidden(t, scene), "a failed check gives nothing")
	require.Zero(t, storedSheet(t, scene.characters, "alice").ActionEconomy.ActionsRemaining, "the action is gone")
	require.NotNil(t, out.Check)
	require.Equal(t, 1, out.Check.Roll)
	require.False(t, out.Check.Passed)
	require.Len(t, out.Check.Verdicts, 1)
	require.False(t, out.Check.Verdicts[0].Beaten)
	require.Equal(t, 1, checkedTold(t, scene, "alice"))
}

// TestTheCheckedBeatIsTheHidersAlone: everyone who sees her reads the
// activation; only she reads the check (rpg-project#2028's checker
// audience).
func TestTheCheckedBeatIsTheHidersAlone(t *testing.T) {
	scene, _ := hideScene(t)
	hide(t, scene)

	for _, member := range []string{"alice", "bob", "skeleton"} {
		activated := slices.ContainsFunc(scene.since(t, member), func(w witnessed) bool { return w.Beat == encounter.BeatActivated })
		require.True(t, activated, "%s reads the activation", member)
	}
	require.Equal(t, 1, checkedTold(t, scene, "alice"))
	require.Zero(t, checkedTold(t, scene, "bob"), "her ally does not read her roll")
	require.Zero(t, checkedTold(t, scene, "skeleton"), "nor does the watcher")
}
