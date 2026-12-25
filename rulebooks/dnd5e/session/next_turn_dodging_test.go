// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// The rulebook's Dodging, rebuilt from parts, beside the site statuses of
// next_turn_test.go. Its ending is not told (nobody gave it by name), so
// these tests read whether the sheet holds it.

// dodge has member take the Dodge action through the session's own door.
func (s *nextTurnScene) dodge(member string) {
	s.t.Helper()
	id := activationSelector(s.t, s.mgr, member, refs.CombatAbilities.Dodge().String())
	_, err := s.mgr.Activate(context.Background(), &session.ActivateInput{Session: s.run, Member: member, DeclarationID: id})
	require.NoError(s.t, err)
}

// dodging reports whether member's saved sheet holds Dodging.
func (s *nextTurnScene) dodging(member string) bool {
	s.t.Helper()
	if held := heldOf(s.t, s.mgr, s.run, member); held.Statuses {
		return rowOf(held.Rows, refs.Conditions.Dodging().ID)
	}
	held, err := conditions.HoldsRef(storedSheet(s.t, s.chars, member).Conditions, refs.Conditions.Dodging())
	require.NoError(s.t, err)
	return held
}

// D1, beside R1: taken outside a fight, Dodging ends at the next world
// round, as a site's next-turn status does. The Dodge action is itself a
// round of the world; the round after it ends Dodging.
func TestNextTurnDodgingD1OutsideAFightEndsAtOneWait(t *testing.T) {
	s := newNextTurnScene(t)
	before := s.highWater()
	s.dodge("alice")
	start := s.highWater()
	require.Equal(t, before+1, start, "the Dodge action is itself a round of the world")
	require.True(t, s.dodging("alice"), "the round the Dodge spent does not end it")
	lapses := s.encs.byID[s.run].Lapses
	require.Len(t, lapses, 1, "one count, for Dodging's wait")
	require.Equal(t, refs.Conditions.Dodging().ID, lapses[0].Status, "its label is the status id")
	require.Equal(t, "activation:sess:dodge:alice", lapses[0].Application, "under the Dodge activation's link")
	require.Equal(t, "next turn", lapses[0].Count, "the status's own count name")
	require.EqualValues(t, start+1, lapses[0].At)
	s.wait("alice")
	require.Equal(t, start+1, s.highWater())
	require.False(t, s.dodging("alice"), "one Wait ends Dodging")
}

// D2, beside R2: walking, Dodging is held on the step before the one that
// raises the world clock, and gone on that step.
func TestNextTurnDodgingD2EndsOnTheStepThatRaisesTheWorld(t *testing.T) {
	s := newNextTurnScene(t)
	s.dodge("alice")
	start := s.highWater()
	ctx := context.Background()
	a, err := s.mgr.Where(ctx, &session.WhereInput{Session: s.run, Member: "alice"})
	require.NoError(t, err)
	b, err := s.mgr.Where(ctx, &session.WhereInput{Session: s.run, Member: "bob"})
	require.NoError(t, err)
	there := spatial.Position{X: a.Position.X - 1, Y: a.Position.Y}
	if there == b.Position {
		there.X += 2
	}
	out, err := s.mgr.Move(ctx, &session.MoveInput{Session: s.run, Member: "alice",
		Path: []spatial.Position{there, a.Position, there, a.Position, there}})
	require.NoError(t, err)
	require.Equal(t, session.MovementCompleted, out.Status)
	require.Equal(t, start, s.highWater())
	require.True(t, s.dodging("alice"), "five steps are not a pace")
	out, err = s.mgr.Move(ctx, &session.MoveInput{Session: s.run, Member: "alice", Path: []spatial.Position{a.Position}})
	require.NoError(t, err)
	require.Equal(t, session.MovementCompleted, out.Status)
	require.Equal(t, start+1, s.highWater())
	require.False(t, s.dodging("alice"), "the sixth step ends Dodging")
}

// D3, beside R3: in a fight Dodging ends at its holder's turn start, and the
// round's wrap, which raises the world clock, does not end it first.
func TestNextTurnDodgingD3InAFightTheWrapDoesNotEndIt(t *testing.T) {
	s := newNextTurnScene(t)
	first := s.fight()
	s.endTurn("alice") // the sparrer plays and passes before Bob.
	require.Equal(t, "bob", s.turn().Active)
	s.dodge("bob")
	require.True(t, s.dodging("bob"))
	start := s.highWater()
	s.endTurn("bob")
	turn := s.turn()
	require.Equal(t, first.Round+1, turn.Round)
	require.Equal(t, start+1, s.highWater(), "the wrap raised the world clock")
	require.True(t, s.dodging("bob"), "the wrap does not end Bob's Dodging")
	s.endTurn("alice")
	require.Equal(t, "bob", s.turn().Active)
	require.False(t, s.dodging("bob"), "Bob's turn start ends it")
}

// D4, beside R4: a fight ends while Dodging is held; the fight's end does not
// end it, and the first world round after does.
func TestNextTurnDodgingD4FightEndsThenOneWait(t *testing.T) {
	s := newNextTurnScene(t)
	s.fight()
	s.endTurn("alice")
	require.Equal(t, "bob", s.turn().Active)
	s.dodge("bob")
	start := s.highWater()
	s.dissolve("bob")
	require.Equal(t, session.ClockWorld, s.turn().Clock)
	require.Equal(t, start, s.highWater(), "dissolving spends no round")
	require.True(t, s.dodging("bob"), "the fight's end itself does not end Dodging")
	s.wait("alice")
	require.Equal(t, start+1, s.highWater())
	require.False(t, s.dodging("bob"), "the first world round after the fight ends it")
}

// D5, beside R5: Dodge taken outside a fight; the fight starts before the
// world rises, and the holder's first turn ends Dodging.
func TestNextTurnDodgingD5FightStartsAndTheFirstTurnEndsIt(t *testing.T) {
	s := newNextTurnScene(t)
	s.dodge("bob")
	require.True(t, s.dodging("bob"))
	start := s.highWater()
	s.fight()
	require.Equal(t, start, s.highWater(), "the fight starts before the world clock rises")
	require.True(t, s.dodging("bob"), "held until Bob's first turn")
	s.endTurn("alice")
	require.Equal(t, "bob", s.turn().Active)
	require.False(t, s.dodging("bob"), "Bob's first turn ends it")
}

// D6, the hazard: as D5, then Bob takes Dodge again on that first turn. The
// count armed by the free-roam Dodge is due at the round's wrap; it is
// cleared when the second Dodging's wait is passed over, so the wrap does not
// end the second Dodging before Bob's next turn.
func TestNextTurnDodgingD6AStaleCountDoesNotEndALaterDodging(t *testing.T) {
	s := newNextTurnScene(t)
	s.dodge("bob")
	start := s.highWater()
	s.fight()
	s.endTurn("alice")
	require.Equal(t, "bob", s.turn().Active)
	require.False(t, s.dodging("bob"), "the first Dodging ended at Bob's turn start")
	s.dodge("bob")
	require.True(t, s.dodging("bob"))
	s.endTurn("bob")
	require.Equal(t, start+1, s.highWater(), "the wrap raised the world clock to the free-roam count's round")
	require.Equal(t, "alice", s.turn().Active)
	require.True(t, s.dodging("bob"), "the stale count does not end the second Dodging")
	s.endTurn("alice")
	require.Equal(t, "bob", s.turn().Active)
	require.False(t, s.dodging("bob"), "Bob's next turn start ends it")
}

// D7, beside R8, as built: Alice takes Dodge outside a fight that is already
// running, then joins it seated before the active slot. The count armed at
// the Dodge is due at the round's wrap, which comes before Alice's first
// turn, so Dodging ends at the wrap, as R8's status does (rpg-project#1803).
func TestNextTurnDodgingD7LateJoinerEndsAtRoundWrapAsBuilt(t *testing.T) {
	s := newNextTurnScene(t, "carol")
	ctx := context.Background()
	_, err := s.mgr.Move(ctx, &session.MoveInput{Session: s.run, Member: "alice", Path: []spatial.Position{
		axial(-5, 11), axial(-5, 10), axial(-4, 9), axial(-4, 8), axial(-5, 8), axial(-6, 8), axial(-7, 9), axial(-8, 9),
	}})
	require.NoError(t, err, "Alice walks behind the yard screen")
	s.wait("bob")
	s.d20.next(2, 19, 10) // Bob, Carol, sparrer.
	s.say("bob", "sparrer", "challenge")
	first := s.turnFor("bob")
	require.Equal(t, []string{"carol", "sparrer", "bob"}, first.Order)
	s.endTurn("carol")
	s.endTurn("bob")
	s.endTurn("carol")
	fight := s.turnFor("bob")
	require.Equal(t, first.Round+1, fight.Round)
	require.Equal(t, "bob", fight.Active)
	require.Equal(t, session.ClockWorld, s.turn().Clock, "Alice is still screened off")
	s.dodge("alice")
	start := s.highWater()
	require.True(t, s.dodging("alice"))
	lapses := s.encs.byID[s.run].Lapses
	require.Len(t, lapses, 1)
	require.EqualValues(t, start+1, lapses[0].At)
	s.d20.next(15)
	moved, err := s.mgr.Move(ctx, &session.MoveInput{Session: s.run, Member: "alice", Path: []spatial.Position{axial(-7, 9), axial(-6, 9)}})
	require.NoError(t, err)
	require.True(t, moved.JoinedCombat)
	joined := s.turn()
	require.Equal(t, []string{"carol", "alice", "sparrer", "bob"}, joined.Order)
	require.Equal(t, "bob", joined.Active)
	require.Equal(t, start, s.highWater(), "no world rise between the Dodge and joining")
	require.True(t, s.dodging("alice"))
	s.endTurn("bob")
	wrapped := s.turn()
	require.Equal(t, fight.Round+1, wrapped.Round)
	require.Equal(t, start+1, s.highWater())
	require.Equal(t, "carol", wrapped.Active, "the round wraps before Alice's first turn")
	require.False(t, s.dodging("alice"), "the count armed at the Dodge ends Dodging at the wrap")
}

// D8: two members take Dodge outside a fight. Each count is armed under the
// member's own Dodge ability id, so the second member's wait clears nothing of
// the first's; each Dodging ends on its own next round.
func TestNextTurnDodgingD8TwoMembersDoNotClearEachOthersCount(t *testing.T) {
	s := newNextTurnScene(t)
	s.dodge("alice")
	s.dodge("bob")
	start := s.highWater()
	byApplication := map[string]int{}
	for _, lapse := range s.encs.byID[s.run].Lapses {
		require.EqualValues(t, start+1, lapse.At)
		byApplication[lapse.Application]++
	}
	require.Equal(t, map[string]int{"activation:sess:dodge:alice": 1, "activation:sess:dodge:bob": 1}, byApplication, "Bob's wait left Alice's count armed")
	s.wait("alice")
	require.Equal(t, start+1, s.highWater())
	require.False(t, s.dodging("alice"), "Alice's own count ends her Dodging")
	require.False(t, s.dodging("bob"), "and Bob's ends his")
}

// D9, as built: a member who takes Dodge again while still Dodging outside a
// fight is refused at delivery, because the new record would land at the
// address the first one holds; nothing changes, and the first Dodging and
// its count stand.
//
// LEGACY SUBJECT (the legacy delivery's address refusal), kept on
// conditions until the flip; live, a second Dodge renews Dodging and its
// count (TestALiveSecondDodgeWhileHeldRenewsItAndItsCount).
func TestNextTurnDodgingD9ASecondDodgeWhileHeldIsRefusedAsBuilt(t *testing.T) {
	s := newNextTurnSceneOnConditions(t)
	s.dodge("alice")
	start := s.highWater()
	before := s.encs.byID[s.run].Lapses
	require.Len(t, before, 1)
	id := activationSelector(t, s.mgr, "alice", refs.CombatAbilities.Dodge().String())
	_, err := s.mgr.Activate(context.Background(), &session.ActivateInput{Session: s.run, Member: "alice", DeclarationID: id})
	require.Error(t, err)
	require.Contains(t, err.Error(), "delivery must remove the exact existing address before replacement")
	require.Equal(t, start, s.highWater(), "the refused Dodge spends no round")
	require.Equal(t, before, s.encs.byID[s.run].Lapses, "the first count stands")
	require.True(t, s.dodging("alice"))
	s.wait("alice")
	require.False(t, s.dodging("alice"), "the first Dodging ends on its own round")
}

// D10: a Dodge taken in a fight arms no count; the holder's turn start ends it.
func TestNextTurnDodgingD10InAFightNoCountIsArmed(t *testing.T) {
	s := newNextTurnScene(t)
	s.fight()
	s.endTurn("alice")
	require.Equal(t, "bob", s.turn().Active)
	s.dodge("bob")
	require.True(t, s.dodging("bob"))
	require.Empty(t, s.encs.byID[s.run].Lapses, "no count is armed for a Dodge taken in a fight")
}

// The site status's own count is still found by the session's first lookup:
// its timer carries the status's id as its label, never a condition ref.
func TestNextTurnControlASiteStatusCountCarriesItsStatusID(t *testing.T) {
	s := newNextTurnScene(t)
	s.givenBy("alice", "gust-me")
	lapses := s.encs.byID[s.run].Lapses
	require.Len(t, lapses, 1)
	require.Equal(t, "gust", lapses[0].Status)
}
