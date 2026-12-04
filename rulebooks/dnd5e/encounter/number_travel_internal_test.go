// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

// number_travel_internal_test.go: a row's `number` condition travels wherever
// a `When` is copied, saved, loaded or said (rpg-project#1569), as `status`
// does (status_row_persist_internal_test.go). Every name is a fixture.

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/mind/behavior"
)

func nInt(n int) *int { return &n }

func nWhen(atLeast, atMost *int) When {
	return When{Number: &behavior.NumberWhen{Name: "pot", AtLeast: atLeast, AtMost: atMost}}
}

func TestANumberConditionRoundTripsThroughWhenData(t *testing.T) {
	for name, w := range map[string]When{
		"at least":                          nWhen(nInt(200), nil),
		"at most":                           nWhen(nil, nInt(50)),
		"between":                           nWhen(nInt(10), nInt(50)),
		"a zero bound is not an absent one": nWhen(nInt(0), nil),
	} {
		t.Run(name, func(t *testing.T) { require.Equal(t, w, whenFromData(whenDataFrom(w))) })
	}
	inner := nWhen(nInt(200), nil)
	back := whenFromData(whenDataFrom(When{Not: &inner}))
	require.NotNil(t, back.Not)
	require.Equal(t, "pot", back.Not.Number.Name)
	require.Equal(t, 200, *back.Not.Number.AtLeast)
}

func TestASaveWithNoNumberRowWritesNoNumberKey(t *testing.T) {
	written, err := json.Marshal(whenDataFrom(nWhen(nInt(200), nil)))
	require.NoError(t, err)
	require.JSONEq(t, `{"number":{"name":"pot","at_least":200}}`, string(written), "a number row writes the key, and only its bounds")

	plain, err := json.Marshal(whenDataFrom(When{Enemy: EnemyReach}))
	require.NoError(t, err)
	require.JSONEq(t, `{"enemy":"reach"}`, string(plain), "every other condition is the bytes it always was")
}

func TestAClonedNumberConditionIsItsOwn(t *testing.T) {
	original := nWhen(nInt(200), nInt(300))
	clone := cloneWhen(original)
	require.Equal(t, original, clone)

	*clone.Number.AtLeast = 1
	*clone.Number.AtMost = 2
	clone.Number.Name = "changed"
	require.Equal(t, 200, *original.Number.AtLeast, "the original's lower bound is its own")
	require.Equal(t, 300, *original.Number.AtMost, "and its upper bound")
	require.Equal(t, "pot", original.Number.Name)

	inner := nWhen(nInt(5), nil)
	notClone := cloneWhen(When{Not: &inner})
	*notClone.Not.Number.AtLeast = 6
	require.Equal(t, 5, *inner.Number.AtLeast, "inside a not too")
}

func TestANumberConditionIsSaidBesideItsRow(t *testing.T) {
	w := nWhen(nInt(200), nil)
	require.Equal(t, "pot at least 200", whenShorthand(&w))
	atMost := nWhen(nil, nInt(50))
	require.Equal(t, "pot at most 50", whenShorthand(&atMost))
	between := nWhen(nInt(10), nInt(50))
	require.Equal(t, "pot at least 10 and at most 50", whenShorthand(&between))
	not := When{Not: &w}
	require.Equal(t, "not pot at least 200", whenShorthand(&not))
}

func TestANumberConditionIsAcceptedAtTheTableDoor(t *testing.T) {
	w := nWhen(nInt(200), nil)
	require.NoError(t, validateWhenWords(&w))

	unknown := When{Deed: "tickled", Within: 3}
	require.ErrorIs(t, validateWhenWords(&unknown), ErrBadAnswer, "an unknown deed is still refused")
}

// A `time` pick hands no numbers: a number row there is false, however the
// number would read if it were handed. Positive first: handed, it is a candidate.
func TestANumberRowIsFalseOnAPickThatHandsNoNumbers(t *testing.T) {
	enc, _ := ssYard(t)
	w := nWhen(nil, nInt(1000))
	facts := ssFacts(t, enc, ssTipsy)
	require.Nil(t, facts.Numbers, "a time pick's facts carry no numbers")
	require.Equal(t, 1, ssPick(t, facts, w), "no numbers: the number row is off the table, the hold is picked")

	facts.Numbers = map[string]int{"pot": 5}
	require.Equal(t, 0, ssPick(t, facts, w), "the control: handed, the same row is picked")
}
