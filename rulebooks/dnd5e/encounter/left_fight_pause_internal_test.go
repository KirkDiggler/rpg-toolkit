// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// pausesAtLeaving pauses the one announcement holding a left_fight about
// member, once.
type pausesAtLeaving struct {
	member MemberID
	paused bool
}

func (a *pausesAtLeaving) Announce(_ context.Context, _ *Encounter, crossed []Boundary) error {
	for _, b := range crossed {
		if b.Kind == LeftFight && b.Subject == a.member && !a.paused {
			a.paused = true
			return fmt.Errorf("a window is open: %w", ErrAnnouncePaused)
		}
	}
	return nil
}

// Catches the participation pass's leaving left stalled: a fallen member is
// dropped out by the pass ([Encounter.transfer] with no drive of its own,
// the pass drives after), while it held the turn; its leaving asks
// somebody, so the pass's drive is held back by the pause; resumed, the
// fight it left is driven on: the goblin and the wolf pass, and the turn
// comes back to alice in the next round.
func TestADroppedOutMembersLeavingThatAsksDrivesTheFightOnAtTheResume(t *testing.T) {
	ann := &pausesAtLeaving{member: "bob"}
	enc, err := NewEncounter(&SetupInput{
		Field: FieldInput{Canvas: CanvasInput{Void: VoidIsOpaque(), Orientation: HexesArePointyTop()}, Regions: []RegionInput{rectRegion("r1", 0, 0, 12, 12)}},
		Members: []MemberInput{
			{ID: "alice", Kind: KindPlayer, Position: spatial.Position{X: 1, Y: 1}},
			{ID: "bob", Kind: KindPlayer, Position: spatial.Position{X: 2, Y: 1}},
			{ID: "goblin", Kind: KindMonster, Position: spatial.Position{X: 1, Y: 6}},
			{ID: "wolf", Kind: KindMonster, Position: spatial.Position{X: 2, Y: 6}},
		},
		Endings: []EndingInput{{Key: "called", Trigger: TriggerExternal{}}},
		Capabilities: Capabilities{
			Sight: everyoneSeesTheWholeMap{}, Equipment: UnobservedEquipment{}, HeldStatuses: UnobservedEquipment{},
			Sheets: zeroSheets{}, Participation: everyoneStanding{}, Initiative: orderAsGiven{}, Driver: passDriver{},
			Actors: Actors{Striker: passStriker{}, Mover: quietMover{}, Announcer: ann},
		},
	})
	require.NoError(t, err)
	_, err = enc.EndTurn(&EndTurnInput{Member: "alice"})
	require.NoError(t, err)
	at, err := enc.ClockOf(&ClockOfInput{Member: "bob"})
	require.NoError(t, err)
	require.Equal(t, MemberID("bob"), at.Active, "precondition: it is bob's turn")
	require.Equal(t, []MemberID{"alice", "bob", "goblin", "wolf"}, at.Order, "precondition: the order")

	_, err = enc.transfer(&TransferInput{Member: "bob", To: ClockWorld}, false, ByDefeat())
	require.NoError(t, err)
	require.True(t, enc.Paused(), "the leaving asked somebody")

	out, err := enc.Resume(context.Background())
	require.NoError(t, err)
	require.False(t, out.Paused)
	now, err := enc.ClockOf(&ClockOfInput{Member: "alice"})
	require.NoError(t, err)
	require.Equal(t, MemberID("alice"), now.Active, "the fight came back to alice")
	require.Equal(t, at.Round+1, now.Round)
}
