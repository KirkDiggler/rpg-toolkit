// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// The author's real example (rpg-project#1717): a guard at liar's toast whose machine goes
// steady, then drunk when tipsy is given to him; drunk, a `when: number` row makes the bluff
// from a bar on, and the next row drinks. Pinned through Manager.TableMove. EVERY NAME AND
// NUMBER IS A PLACEHOLDER OF OURS (the lists, the bar of 14).
//
// THE ROWS OF A LIST ARE A WEIGHTED PICK AMONG THE ROWS WHOSE `when` HOLDS, NOT AN ORDER
// OF FIRST MATCH: a later row with no `when` is always eligible, so beside a bluff row that
// holds it is picked as often as its weight says (rpg-api's server, with its own dice, drank at
// the bar of 14 for exactly that reason). An author who wants one move at a bar writes the
// other row's condition to exclude it, as these rows do.

// statusDrivenRoutines is a guard who is steady until tipsy is given to him; drunk, his first
// row is the one given and his second row drinks.
func statusDrivenRoutines(drunkRow, otherRow string) string {
	return `  drinker:
    recipe:
      ref: site:behaviors:drinker
      initial: steady
      states:
        steady:
          transitions:
            - on: status_given:tipsy
              to: drunk
              reason: he is tipsy (placeholder)
            - on: table-turn
              do:
                - pick: steady-go
        drunk:
          transitions:
            - on: table-turn
              do:
                - pick: drunk-go
    table:
      steady-go:
        from: table
        rows:
          - { make: { drink: {} } }
      drunk-go:
        from: table
        rows:
          - ` + drunkRow + `
          - ` + otherRow + `
`
}

func (s *tableScene) activeSeat() string {
	hand := mustView(s.t, s.sitting()).Hand
	if hand == nil {
		return ""
	}

	return hand.Active
}

// finishHand has every player drink with the same face until the hand ends.
func (s *tableScene) finishHand(face int) {
	s.t.Helper()
	faces := make([]int, 80)
	for i := range faces {
		faces[i] = face
	}
	for i := 0; i < 40; i++ {
		who := s.activeSeat()
		if who == "" {
			return
		}
		_, err := s.play(who, contestMove, faces...)
		require.NoError(s.t, err)
	}
	s.t.Fatalf("the hand did not end")
}

// guardGo is one save of a guard: the move, and the bar the table showed when it was made.
type guardGo struct {
	Move string
	DC   int
}

func guardGoes(t *testing.T, s *tableScene, guard string) []guardGo {
	t.Helper()
	var out []guardGo
	for _, st := range recordStepsOf(t, s, tableplay.StepSaved) {
		if st.Seat != guard {
			continue
		}
		dc := -1
		for _, sc := range st.View.Scores {
			if sc.Name == "dc" {
				dc = sc.Value
			}
		}
		out = append(out, guardGo{Move: st.Move, DC: dc})
	}

	return out
}

// statusDrivenScene deals hand one with everyone failing (so tipsy is given to guard-1 and his
// machine goes drunk), and returns the scene ready for hand two.
func statusDrivenScene(t *testing.T, drunkRow, otherRow string) (*tableScene, int) {
	t.Helper()
	s := machinedScene(t, machinedPairs(writtenToastBody, statusDrivenRoutines(drunkRow, otherRow), "drinker"))
	failing := make([]int, 80)
	for i := range failing {
		failing[i] = 1
	}
	s.script(failing...)
	for _, who := range []string{"alice", "bob"} {
		_, err := s.rawMove(who, session.TableMoveSit)
		require.NoError(t, err)
	}
	_, err := s.rawMove("alice", session.TableMoveDeal)
	require.NoError(t, err, "positive first: the toast is dealt")
	s.playTheTableOn()
	s.finishHand(1)
	first := guardGoes(t, s, "guard-1")
	require.NotEmpty(t, first, "positive first: guard-1 made a save in hand one")
	for _, g := range first {
		require.Equal(t, contestMove, g.Move, "steady, he drinks")
	}
	require.True(t, s.guardHolds("guard-1", markStatus), "hand one's failed drink gave him tipsy")

	return s, len(first)
}

func TestAGuardsWhenNumberRowChoosesHisMoveOnceHisMachineIsDrunk(t *testing.T) {
	s, before := statusDrivenScene(t,
		"{ when: [{ number: { name: dc, at_least: 14 } }], make: { bluff: {} } }",
		"{ when: [{ number: { name: dc, at_most: 13 } }], make: { drink: {} } }")
	passing := make([]int, 120)
	for i := range passing {
		passing[i] = 15
	}
	s.script(passing...)
	require.NoError(t, s.mustDeal("alice"))
	s.playTheTableOn()
	for i := 0; i < 12 && s.activeSeat() != ""; i++ {
		who := s.activeSeat()
		_, err := s.play(who, contestMove, passing...)
		require.NoError(t, err)
	}
	second := guardGoes(t, s, "guard-1")[before:]
	require.NotEmpty(t, second)
	var seen []string
	for _, g := range second {
		seen = append(seen, fmt.Sprintf("%s@%d", g.Move, g.DC))
	}
	for _, g := range second {
		if g.DC < 14 {
			assert.Equal(t, contestMove, g.Move, "below the bar he drinks: %v", seen)
		}
	}
	bluffs := 0
	for _, g := range second {
		if g.Move == "bluff" {
			bluffs++
			assert.GreaterOrEqual(t, g.DC, 14, "he bluffs only from the bar: %v", seen)
		}
	}
	assert.Equal(t, 1, bluffs, "he bluffs once he reaches the bar (once a hand): %v", seen)
}

// THE CONTROL: a row whose number always holds (the stake is never below 0) is chosen at
// his first drunk go, so a `when: number` row is read at all.
func TestAWhenNumberRowThatAlwaysHoldsIsChosen(t *testing.T) {
	s, before := statusDrivenScene(t,
		"{ when: [{ number: { name: stake, at_least: 0 } }], make: { bluff: {} } }",
		"{ when: [{ number: { name: stake, at_most: 0 } }], make: { drink: {} } }")
	passing := make([]int, 120)
	for i := range passing {
		passing[i] = 15
	}
	s.script(passing...)
	require.NoError(t, s.mustDeal("alice"))
	s.playTheTableOn()
	for i := 0; i < 12 && s.activeSeat() != ""; i++ {
		_, err := s.play(s.activeSeat(), contestMove, passing...)
		require.NoError(t, err)
	}
	second := guardGoes(t, s, "guard-1")[before:]
	require.NotEmpty(t, second)
	assert.Equal(t, "bluff", second[0].Move, "the row that always holds is the first he makes")
}

func (s *tableScene) mustDeal(member string) error {
	_, err := s.rawMove(member, session.TableMoveDeal)

	return err
}
