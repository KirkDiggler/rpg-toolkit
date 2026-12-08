// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package handplay_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/play/pieces"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay/internal/handplay"
)

const spectator core.EntityID = "spectator"

func seatOf(t *testing.T, v *handplay.HandSight, p core.EntityID) handplay.SeatSight {
	t.Helper()
	for _, s := range v.Seats {
		if s.Seat == p {
			return s
		}
	}
	require.Failf(t, "no seat", "%s is not in the view", p)
	return handplay.SeatSight{}
}

func viewFor(t *testing.T, tb *handplay.Table, viewer core.EntityID) *handplay.HandSight {
	t.Helper()
	v, err := tb.ViewFor(&handplay.ViewForInput{Viewer: viewer})
	require.NoError(t, err)
	return v
}

func TestASeatSeesItsOwnCupAndOnlyACountOfTheOthers(t *testing.T) {
	tb := newTable(t)
	opened(t, tb, 5, alice, bram, cora)
	s := sit(t, tb)
	s.down(alice, 1, 4, 4, 5, 1)

	// positive first: the owner sees the faces of their own cup.
	own := seatOf(t, viewFor(t, tb, alice), alice)
	assert.Equal(t, []int{1, 4, 4, 5, 1}, own.Rolled)
	assert.Equal(t, 0, own.Hidden)

	// another seat, and one who is not seated, see that five dice are down and no face.
	for _, viewer := range []core.EntityID{bram, cora, spectator} {
		v := viewFor(t, tb, viewer)
		other := seatOf(t, v, alice)
		assert.Empty(t, other.Rolled, "%s must not see alice's cup", viewer)
		assert.Equal(t, 5, other.Hidden, "%s sees only that five dice are down", viewer)
	}

	// what is public is public to all: the pot, whose go it is, the dice kept.
	s.now = s.now.Add(3e9)
	_, err := tb.Move(&handplay.MoveInput{Player: alice, Move: "show", At: s.now})
	require.NoError(t, err)
	s.keep(alice, 0, 1)
	for _, viewer := range []core.EntityID{alice, bram, spectator} {
		v := viewFor(t, tb, viewer)
		assert.Equal(t, 15, v.Pot)
		assert.Equal(t, alice, v.Active)
		assert.Equal(t, []int{1, 4}, seatOf(t, v, alice).Kept)
		assert.Equal(t, 5, seatOf(t, v, alice).Total)
	}
	_, err = tb.ViewFor(&handplay.ViewForInput{Viewer: ""})
	assert.ErrorIs(t, err, pieces.ErrBadPlayer)
	_, err = tb.ViewFor(nil)
	assert.ErrorIs(t, err, handplay.ErrNilInput)
	_, err = newTable(t).ViewFor(&handplay.ViewForInput{Viewer: alice})
	assert.ErrorIs(t, err, handplay.ErrNotNow)
}

// TestNoViewIsWiderThanItsPlace is the widening test: for every way a place can
// be seen, every viewer and every seat, a face is shown to exactly the viewers
// the place says, and to no one else. A view that shows more fails it.
func TestNoViewIsWiderThanItsPlace(t *testing.T) {
	type seen struct {
		seen      pieces.Seen
		countOnly bool
	}
	options := []seen{
		{pieces.SeenOwner, false}, {pieces.SeenEveryone, false}, {pieces.SeenNobody, false},
		{pieces.SeenOwner, true}, {pieces.SeenEveryone, true},
	}
	for _, cup := range options {
		for _, kept := range options {
			{
				rules := ladysFavor()
				set := func(id string, o seen) {
					for i := range rules.Pieces.Places {
						if rules.Pieces.Places[i].ID == id {
							rules.Pieces.Places[i].Seen, rules.Pieces.Places[i].CountOnly = o.seen, o.countOnly
						}
					}
				}
				set("cup", cup)
				set("kept", kept)
				tb, err := handplay.New(&handplay.NewInput{Rules: rules})
				require.NoError(t, err)
				opened(t, tb, 5, alice, bram, cora)
				s := sit(t, tb)
				// alice: two kept, three down in the cup. bram: five showing. cora: five in the cup.
				s.roll(alice, 6, 2, 5, 5, 3)
				s.keep(alice, 1, 0)
				s.down(alice, 4, 4, 4)
				// bram and cora cannot roll until it is their go, so the faces under
				// test are alice's: kept (two faces), cup (three faces).
				for _, viewer := range []core.EntityID{alice, bram, cora, spectator} {
					v := viewFor(t, tb, viewer)
					got := seatOf(t, v, alice)
					visible := func(o seen) bool {
						return !o.countOnly && (o.seen == pieces.SeenEveryone || (o.seen == pieces.SeenOwner && viewer == alice))
					}
					wantKept, wantCup, hidden := []int(nil), []int(nil), 0
					if visible(kept) {
						wantKept = []int{2, 6}
					} else {
						hidden += 2
					}
					if visible(cup) {
						wantCup = []int{4, 4, 4}
					} else {
						hidden += 3
					}
					assert.Equal(t, wantKept, got.Kept, "kept %+v viewer %s", kept, viewer)
					assert.Equal(t, wantCup, got.Rolled, "cup %+v viewer %s", cup, viewer)
					assert.Equal(t, hidden, got.Hidden, "hidden: cup %+v kept %+v viewer %s", cup, kept, viewer)
					if !visible(kept) {
						assert.Equal(t, 0, got.Total, "a total of dice the viewer cannot see is a leak: viewer %s", viewer)
					}
					// no other seat has shown a face yet, to anyone.
					for _, other := range []core.EntityID{bram, cora} {
						o := seatOf(t, v, other)
						assert.Empty(t, o.Rolled)
						assert.Empty(t, o.Kept)
					}
				}
			}
		}
	}
}

func TestAShowingPlaceIsSeenAsItsRuleSays(t *testing.T) {
	// cora's showing dice are everyone's to see; her cup is hers.
	tb := newTable(t)
	opened(t, tb, 5, alice, bram, cora)
	s := sit(t, tb)
	s.all(alice, 3, 3, 3, 3, 3)
	s.all(bram, 3, 3, 3, 3, 3)
	s.down(cora, 2, 2, 4, 4, 6)
	for _, viewer := range []core.EntityID{alice, bram, spectator} {
		assert.Empty(t, seatOf(t, viewFor(t, tb, viewer), cora).Rolled, "the cup is cora's")
	}
	assert.Equal(t, []int{2, 2, 4, 4, 6}, seatOf(t, viewFor(t, tb, cora), cora).Rolled)
	s.now = s.now.Add(3e9)
	_, err := tb.Move(&handplay.MoveInput{Player: cora, Move: "show", At: s.now})
	require.NoError(t, err)
	for _, viewer := range []core.EntityID{alice, bram, cora, spectator} {
		got := seatOf(t, viewFor(t, tb, viewer), cora)
		assert.Equal(t, []int{2, 2, 4, 4, 6}, got.Rolled, "showing is everyone's")
		assert.Equal(t, 0, got.Hidden)
	}
}
