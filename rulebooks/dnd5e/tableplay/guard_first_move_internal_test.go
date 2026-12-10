// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
)

// stubPlayable makes the moves it is given and refuses the rest by a reason of
// its own, so the reason a refusal carries is the reason the test asked for.
func stubPlayable(makes ...string) func(string) (string, error) {
	return func(move string) (string, error) {
		for _, m := range makes {
			if m == move {
				return "", nil
			}
		}
		return move + " cannot be made (placeholder reason)", nil
	}
}

// The authored games a table builds today cannot hold a move Play cannot make (a
// move that moves a piece is refused at build), so these cases are proven on the
// choice itself.
func TestFirstPlayableIsTheFirstListedThatCanBeMade(t *testing.T) {
	move, whys, _ := firstPlayable([]string{"a", "b", "c"}, stubPlayable("a", "b", "c"))
	assert.Equal(t, "a", move, "positive first: the first listed is made")
	assert.Empty(t, whys)

	move, whys, _ = firstPlayable([]string{"c", "b", "a"}, stubPlayable("a", "b", "c"))
	assert.Equal(t, "c", move, "listed the other way round, the other: the order is the rule")
	assert.Empty(t, whys)

	move, whys, _ = firstPlayable([]string{"a", "b"}, stubPlayable("b"))
	assert.Equal(t, "b", move, "when the first cannot be made, he makes the second")
	assert.Empty(t, whys, "and nothing is folded, so no reason is carried")
}

func TestFirstPlayableWhenNoneCanBeMadeGivesEachReason(t *testing.T) {
	move, whys, _ := firstPlayable([]string{"a", "b"}, stubPlayable())
	assert.Empty(t, move)
	assert.Equal(t, []string{"a cannot be made (placeholder reason)", "b cannot be made (placeholder reason)"}, whys,
		"each refusal is named by its own reason")

	move, whys, _ = firstPlayable(nil, stubPlayable("a"))
	assert.Empty(t, move)
	assert.Empty(t, whys)
}

func TestFirstPlayableEndsOnAFaultAndTriesNoMore(t *testing.T) {
	tried := 0
	boom := errors.New("host fault (placeholder)")
	move, whys, err := firstPlayable([]string{"a", "b"}, func(string) (string, error) {
		tried++
		return "", boom
	})
	assert.ErrorIs(t, err, boom)
	assert.Empty(t, move)
	assert.Empty(t, whys)
	assert.Equal(t, 1, tried, "a fault is not a reason to try the next move")
}
