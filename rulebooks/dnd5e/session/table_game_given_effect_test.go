// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
)

// rpg-project#1676: a status WITH changes that a game gives is the same status a
// dialogue line gives: its changes apply, its detail reads its changes, and a
// table's save rolled while it is held is at disadvantage. The status id and
// name are placeholders of ours; the changes are the operator's words
// ("getting drunk would mean your saving throws ... are at disadvantage").

// tipsyChanges is the status of the issue: disadvantage on saves.
const tipsyChanges = "statuses:\n  tipsy:\n    name: Tipsy\n    changes:\n      - disadvantage: saves\n    again: ignored\n    maintenance: [ { ends_on: rest } ]\n"

// heldDetail is the detail the sheet shows for the status of that name.
func heldDetail(t *testing.T, s *tableScene, member, name string) string {
	t.Helper()
	if held := heldOf(t, s.mgr, "sess", member); held.Statuses {
		for _, row := range held.Rows {
			if row.Title == name {
				return row.Detail
			}
		}
		t.Fatalf("%s does not hold %q", member, name)
	}
	stored, err := s.chars.GetCharacter(context.Background(), member)
	require.NoError(t, err)
	loaded, err := character.Load(context.Background(), stored)
	require.NoError(t, err)
	view, err := loaded.StatusView(&character.StatusViewInput{})
	require.NoError(t, err)
	for _, c := range view.View.Conditions {
		if c.Name == name {
			return c.Detail
		}
	}
	t.Fatalf("%s does not hold %q", member, name)

	return ""
}

// nextSaveRolls is how many d20s alice's drink rolls now: one is a plain save, two
// is a save at disadvantage.
func nextSaveRolls(t *testing.T, s *tableScene) int {
	t.Helper()
	s.dice.mark()
	_, err := s.play("alice", contestMove, 15, 15)
	require.NoError(t, err)

	return len(s.dice.log)
}

func TestAStatusAGameGivesWithChangesIsHeldWithItsChangesNotAsAMark(t *testing.T) {
	s := contestScene(t, contestSite("tipsy", tipsyChanges))
	_, err := s.play("alice", contestMove, 1)
	require.NoError(t, err)
	require.Equal(t, 1, s.holdsStatus("alice", "Tipsy"), "positive first: a failed drink gave the status")
	require.NotEqual(t, conditions.MarkDetail, heldDetail(t, s, "alice", "Tipsy"), "a status with changes is not a mark")
}

func TestAStatusAGameGivesRollsTheNextTableSaveAtDisadvantage(t *testing.T) {
	s := contestScene(t, contestSite("tipsy", tipsyChanges))
	_, err := s.play("alice", contestMove, 1)
	require.NoError(t, err)
	require.Equal(t, 1, s.holdsStatus("alice", "Tipsy"), "positive first: she holds it")
	s.reload() // a restart of the host between the giving and the save
	// bob drinks, the hand ends, the next is dealt and alice is up again.
	_, err = s.play("bob", contestMove, 15)
	require.NoError(t, err)
	_, err = s.rawMove("alice", session.TableMoveDeal)
	require.NoError(t, err)
	for mustView(t, s.sitting()).Hand.Active != "alice" {
		_, err = s.play(mustView(t, s.sitting()).Hand.Active, contestMove, 15)
		require.NoError(t, err)
	}
	require.Equal(t, 2, nextSaveRolls(t, s), "a table save while tipsy is rolled at disadvantage: two d20s")
}

func TestTheSameStatusAGivenLineGivesRollsATableSaveAtDisadvantage(t *testing.T) {
	// the dialogue path on the same site: is it the game's path or the save path?
	s := contestScene(t, contestSite("tipsy", tipsyChanges, tipsyLine...))
	_, err := speakAsOffered(context.Background(), s.mgr, &session.SpeakInput{
		Session: "sess", Member: "alice", Target: "guard-1", OptionID: "drink-me",
	})
	require.NoError(t, err)
	require.Equal(t, 1, s.holdsStatus("alice", "Tipsy"), "positive first: the line gave it")
	require.NotEqual(t, conditions.MarkDetail, heldDetail(t, s, "alice", "Tipsy"))
	require.Equal(t, 2, nextSaveRolls(t, s), "the same status given by a line bites on a table save")
}

// tipsyLine is the dialogue line of the site that gives the status.
var tipsyLine = []string{"      - id: hand-key\n", `      - id: drink-me
        say: Pour me a drink.
        success:
          - say: There you go.
            apply_status: { status: tipsy, to: speaker }
      - id: hand-key
`}
