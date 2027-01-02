// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/core"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resolution"
)

// Kirk's ruling 26a, session's drivers: each error a driver can return from
// Act is a SHAPE (it would repeat every turn by its content: the creature
// stands, told, and the host reads why) or a FAULT (infrastructure, or a
// contract nobody could keep: the verb still fails). These pin the
// classification; the runs through a real fight are in
// refused_compulsion_test.go.

var held = core.Ref{Module: "dnd5e", Type: "statuses", ID: "turned"}

func moveOf(policy string) resolution.ImposedEffect {
	return resolution.ImposedEffect{Kind: resolution.ImposedMove, Move: &resolution.MoveDirective{Policy: combatActions.MovePolicy(policy), AnchorID: "bard"}}
}

// TestACompelledTurnThatCannotBeTranslatedStandsByItsContent: a word that
// imposed an effect this seam was never taught, two moves, or a policy the
// composition does not walk, are the compulsion's CONTENT and would be met
// again next turn: each stands the creature under the compulsion, in the
// same words a refused compulsion is told, with the seam's sentence for the
// host.
func TestACompelledTurnThatCannotBeTranslatedStandsByItsContent(t *testing.T) {
	for name, effects := range map[string][]resolution.ImposedEffect{
		"an effect this seam was never taught": {{Kind: resolution.ImposedEffectKind("teleported")}},
		"two moves":                            {moveOf("away"), moveOf("away")},
		"a policy nobody walks":                {moveOf("sideways")},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := compelledIntent("skeleton", held, effects)
			require.ErrorIs(t, err, ErrBadTurnOutcome)

			stand, turnErr := compelledTurn("skeleton", held, effects)

			require.NoError(t, turnErr, "a shape stands")
			assert.Equal(t, encounter.Pass{Cause: held, Why: compelledStandWhy, Diagnostic: err.Error()}, stand)
		})
	}
}

// TestAnImposedMoveWithNoDirectiveIsAFault: resolution handing back a move
// with nothing in it is a broken contract between two packages, not content
// an author wrote, so it still fails the verb.
func TestAnImposedMoveWithNoDirectiveIsAFault(t *testing.T) {
	_, err := compelledTurn("skeleton", held, []resolution.ImposedEffect{{Kind: resolution.ImposedMove}})

	require.ErrorIs(t, err, ErrBadTurnOutcome, "a fault still fails")
}

// TestAHostsAnswerThatCannotCrossTheSeamStandsByItsContent: an attack whose
// action string, or a walk whose cause, will not parse is what the host's
// brain answered and would answer again: it stands, told in the encounter's
// own words for a turn nobody could work out. An error of the brain's own, or
// an answer of a kind the seam was never taught, is a fault.
func TestAHostsAnswerThatCannotCrossTheSeamStandsByItsContent(t *testing.T) {
	for name, intent := range map[string]TurnIntent{
		"an action that will not parse": Attack{Target: "bard", Action: "not a ref"},
		"a cause that will not parse":   Routed{Policy: MovePolicy("toward"), Anchor: "bard", Cause: "not a ref"},
	} {
		t.Run(name, func(t *testing.T) {
			decision, err := turnDriverSeam{driver: answers{intent: intent}}.Act(encounter.MonsterView{Self: "skeleton"})

			require.NoError(t, err, "a shape is not an error")
			stand, ok := decision.Intent.(encounter.Pass)
			require.True(t, ok)
			assert.Equal(t, turnUnworkable, stand.Cause)
			assert.Equal(t, turnUnworkableWhy, stand.Why)
			assert.Contains(t, stand.Diagnostic, `"not a ref"`)
			assert.Contains(t, stand.Diagnostic, `"skeleton"`)
		})
	}

	down := errors.New("the brain's store could not be read")
	for name, brain := range map[string]TurnDriver{
		"the brain's own error": answers{err: down},
		"no answer":             answers{},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := turnDriverSeam{driver: brain}.Act(encounter.MonsterView{Self: "skeleton"})

			require.Error(t, err, "a fault still fails")
		})
	}
}

// answers is a host brain that answers one way.
type answers struct {
	intent TurnIntent
	err    error
}

func (a answers) Act(MonsterView) (TurnIntent, error) { return a.intent, a.err }
