package session_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// TestALateJoinerStopsOnTheStepThatJoinsTheFight: alice, screened off from
// a running fight, walks back into the sparrer's view. The step that brings
// her into view joins her to the fight (rpg-project#2066), and the step
// names no join; the walk reads her clock after it (JoinedCombat), and the
// next step's turn guard drops the rest of her path: she joined behind the
// active slot, so the turn is not hers. Her first step (-7,9) is the
// joining one and her path runs three cells past it: she stands where she
// joined, not at its end. Mutant: the turn guard letting a walker who is
// not the active member step on.
func TestALateJoinerStopsOnTheStepThatJoinsTheFight(t *testing.T) {
	s := newNextTurnScene(t, "carol")
	ctx := context.Background()
	_, err := s.mgr.Move(ctx, &session.MoveInput{Session: s.run, Member: "alice", Path: []spatial.Position{
		axial(-5, 11), axial(-5, 10), axial(-4, 9), axial(-4, 8), axial(-5, 8), axial(-6, 8), axial(-7, 9), axial(-8, 9),
	}})
	require.NoError(t, err, "Alice walks behind the yard screen")
	s.wait("bob")
	s.d20.next(2, 19, 10) // Bob, Carol, sparrer.
	s.say("bob", "sparrer", "challenge")
	s.endTurn("carol")
	s.endTurn("bob")
	s.endTurn("carol")
	require.Equal(t, session.ClockWorld, s.turn().Clock, "precondition: Alice is still screened off")

	s.d20.next(15)
	moved, err := s.mgr.Move(ctx, &session.MoveInput{Session: s.run, Member: "alice", Path: []spatial.Position{
		axial(-7, 9), axial(-6, 9), axial(-5, 9), axial(-4, 9),
	}})
	require.NoError(t, err)
	require.True(t, moved.JoinedCombat, "the walk joined the running fight")
	where, err := s.mgr.Where(ctx, &session.WhereInput{Session: s.run, Member: "alice"})
	require.NoError(t, err)
	require.Equal(t, axial(-7, 9), where.Position, "she stops on the step that joined her; the rest of her path is dropped")
}
