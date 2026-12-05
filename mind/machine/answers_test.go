// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package machine_test

import (
	"encoding/json/v2"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/mind/machine"
)

// answers_test.go is State.Answers: which list a host's ask is answered from,
// while the machine is in a state. The machine carries it and decides nothing.

func answering(a map[string]string) machine.Recipe {
	return states("s", map[string]machine.State{
		"s": {Answers: a, Transitions: []machine.Transition{{On: beatBell, To: "t"}}},
		"t": {},
	})
}

func TestAnswers_ACompleteStateCompilesAndCarriesThem(t *testing.T) {
	_, err := answering(map[string]string{"table": "wild"}).Compile(testVocabulary())
	require.NoError(t, err, "positive first: a key with its list compiles")

	r := answering(map[string]string{"table": "wild", "voice": "loud"})
	data, err := json.Marshal(&r, json.Deterministic(true))
	require.NoError(t, err)
	assert.Contains(t, string(data), `"answers":{"table":"wild","voice":"loud"}`)
	var back machine.Recipe
	require.NoError(t, json.Unmarshal(data, &back))
	assert.Equal(t, r, back, "answers survive the round trip")
}

func TestAnswers_AreOmittedWhenEmptyAndDoNotMoveARecipe(t *testing.T) {
	plain := answering(nil)
	data, err := json.Marshal(&plain, json.Deterministic(true))
	require.NoError(t, err)
	assert.NotContains(t, string(data), "answers", "a state with none writes no key: every old recipe's bytes are what they were")

	empty := answering(map[string]string{})
	data, err = json.Marshal(&empty, json.Deterministic(true))
	require.NoError(t, err)
	assert.NotContains(t, string(data), "answers", "an empty map writes none either")
}

func TestAnswers_ACopyOfARecipeByJSONSharesNoMap(t *testing.T) {
	r := answering(map[string]string{"table": "wild"})
	data, err := json.Marshal(&r, json.Deterministic(true))
	require.NoError(t, err)
	var copyOf machine.Recipe
	require.NoError(t, json.Unmarshal(data, &copyOf))

	copyOf.States["s"].Answers["table"] = "changed"
	assert.Equal(t, "wild", r.States["s"].Answers["table"], "the copy's map is its own")
}

func TestAnswers_ARefusalSaysWhatIsMissingAndWhere(t *testing.T) {
	for name, tc := range map[string]struct {
		answers map[string]string
		says    string
	}{
		"no key":  {map[string]string{"": "wild"}, "answers name a key to answer and this names none"},
		"no list": {map[string]string{"table": ""}, `answers name the list that answers "table" and this names none`},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := answering(tc.answers).Compile(testVocabulary())
			require.ErrorIs(t, err, machine.ErrBadState)
			assert.Contains(t, err.Error(), tc.says)
			assert.Contains(t, err.Error(), "states.s", "an error names where it is")
		})
	}
}

func TestAnswers_DoNotChangeWhatAStepDoes(t *testing.T) {
	with, err := answering(map[string]string{"table": "wild"}).Compile(testVocabulary())
	require.NoError(t, err)
	without, err := answering(nil).Compile(testVocabulary())
	require.NoError(t, err)

	a, b := with.NewBlob(), without.NewBlob()
	got, err := with.Step(&a, beatBell, nil, nil, 1)
	require.NoError(t, err)
	want, err := without.Step(&b, beatBell, nil, nil, 1)
	require.NoError(t, err)
	assert.Equal(t, want, got, "the machine decides nothing with an answer")
	assert.Equal(t, b, a)
}
