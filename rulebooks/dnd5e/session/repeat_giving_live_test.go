// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// repeat_giving_live_test.go: what a second giving of a status does is the
// status's one word ("refused", "starts over", "stacks", "one applies"),
// read by the rules on the statuses path. Two cooks each give alice the
// same kept status raising her maximum hit points by 5: "stacks" counts
// both, "one applies" holds both and counts one. A thing whose status is
// "refused" is refused before its charge is spent.

// twoGiversRun launches the kitchen with a second cook, the kept status
// raising maximum hit points by 5 under again, every sheet on statuses.
func twoGiversRun(t *testing.T, again string) keptRun {
	t.Helper()
	definition := strings.Replace(keptDamaged, `"cannot":["move"]`, `"max_hit_points":5`, 1)
	definition = strings.Replace(definition, `"again":"refused"`, `"again":"`+again+`"`, 1)
	return twoGiversRunOf(t, definition)
}

// twoGiversRunOf launches the kitchen with a second cook whose line gives
// alice the status definition, every sheet on statuses.
func twoGiversRunOf(t *testing.T, definition string) keptRun {
	t.Helper()
	s := launchKeptRunWith(t, true, session.Pass{}, definition, "speaker", 0, func(sc *scene) {
		other := sc.Monsters[0]
		other.ID, other.MemberID, other.At = "other-cook", "other-cook", spatial.Position{X: 2}
		sc.Monsters = append(sc.Monsters, other)
	})
	for _, id := range []string{"alice", "bob", "carol"} {
		sheet, err := s.characters.GetCharacter(context.Background(), id)
		require.NoError(t, err)
		toStatuses(sheet)
		require.NoError(t, s.characters.SaveCharacter(context.Background(), sheet))
	}
	require.NoError(t, npcsToStatuses(s.sessions))
	return s
}

// playedMaxHP is alice's maximum hit points as the session plays her sheet:
// loaded, reading her statuses over the session's game.
func (s keptRun) playedMaxHP(t *testing.T) int {
	t.Helper()
	sheet, err := s.characters.GetCharacter(context.Background(), "alice")
	require.NoError(t, err)
	loaded, err := character.Load(context.Background(), sheet)
	require.NoError(t, err)
	game, err := s.mgr.StatusGameForTest(context.Background(), "sess")
	require.NoError(t, err)
	loaded.ReadStatusesIn(game)
	return loaded.GetMaxHitPoints()
}

// TestTwoGiversOfAStackingStatusBothCountOnStatuses: under "stacks" each
// cook's giving is held and counts: 28, then 33, then 38.
func TestTwoGiversOfAStackingStatusBothCountOnStatuses(t *testing.T) {
	s := twoGiversRun(t, "stacks")
	initial := s.playedMaxHP(t)
	require.NoError(t, s.speak())
	require.Equal(t, initial+5, s.playedMaxHP(t))
	require.NoError(t, s.speakTo("other-cook"))
	require.Equal(t, 2, s.held(t, "alice"), "both givings are held")
	require.Equal(t, initial+10, s.playedMaxHP(t), "and both count")
}

// TestTwoGiversOfAOneAppliesStatusCountOnceOnStatuses: under "one applies"
// both cooks' givings are held, and one counts: 28, then 33, and 33.
func TestTwoGiversOfAOneAppliesStatusCountOnceOnStatuses(t *testing.T) {
	s := twoGiversRun(t, "one applies")
	initial := s.playedMaxHP(t)
	require.NoError(t, s.speak())
	require.Equal(t, initial+5, s.playedMaxHP(t))
	require.NoError(t, s.speakTo("other-cook"))
	require.Equal(t, 2, s.held(t, "alice"), "both givings are held")
	require.Equal(t, initial+5, s.playedMaxHP(t), "one applies")
}

// TestARefusedThingIsRefusedBeforeItsChargeOnStatuses: alice drinks a
// tonic whose status is "refused" and, holding it, tries the second: the
// use is refused in the rules' words before anything is paid, and the
// second tonic keeps its charge.
func TestARefusedThingIsRefusedBeforeItsChargeOnStatuses(t *testing.T) {
	s := launchStatusScene(t, true, session.Pass{}, nil, fighter("alice", 40), fighter("bob", 40))
	holdNoConditions(s.chars, s.sess, s.run)
	s.givenBy("alice", "give-tonic", "give-second-tonic")
	require.True(t, heldOf(t, s.mgr, s.run, "alice").Statuses, "precondition: alice is read from her statuses")
	first := s.rowsNamed("alice", tonicRow)
	require.Len(t, first, 2)
	s.activate("alice", first[0].ID)
	require.Equal(t, 1, s.holds("alice", bullsName))
	left := held(s.stored("alice"), "bulls-tonic")
	require.Len(t, left, 1)

	fresh := s.rowsNamed("alice", tonicRow)
	require.Len(t, fresh, 1)
	_, err := s.tryActivate("alice", fresh[0].ID)
	require.ErrorIs(t, err, session.ErrCannotActivate)
	require.Equal(t, s.alreadyHoldingBulls("alice"), err.Error(), "the rules' words, as one sentence")
	require.Equal(t, 1, s.holds("alice", bullsName), "still held once")
	require.Equal(t, 1, itemLeft(s.stored("alice"), left[0].ID), "the second tonic keeps its charge")
}

// TestASecondGiverOfARefusedStatusIsAnsweredHeldOnStatuses: under "refused"
// the first cook's giving is held; the second cook's line is said, and its
// giving is answered already held and skipped silently: the Speak succeeds,
// alice holds one giving, and it counts once: 28, then 33, and 33.
func TestASecondGiverOfARefusedStatusIsAnsweredHeldOnStatuses(t *testing.T) {
	s := twoGiversRun(t, "refused")
	initial := s.playedMaxHP(t)
	require.NoError(t, s.speak())
	require.Equal(t, initial+5, s.playedMaxHP(t))
	require.NoError(t, s.speakTo("other-cook"), "the second giver's line is said, not refused")
	require.Equal(t, 1, s.held(t, "alice"), "only the first giving is held")
	require.Equal(t, initial+5, s.playedMaxHP(t), "and it counts once")
}
