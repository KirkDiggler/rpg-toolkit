// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
)

// THE CONTEST WRITTEN IN KEYS PLAYS AS THE BUILT-IN CONTEST DID, through the real
// session (Manager.TableMove, S24d): the same whole contest (three rounds, a
// blessed seat, two guards, a status given each time a save fails) is played on
// the built-in and on the written game, and what every member is returned, the
// record, the coin and the stored sitting are equal. The saved game differs, and
// only it: the built-in's own shape against the written one's.
func TestTheWrittenContestPlaysAsTheBuiltInDidThroughTheSession(t *testing.T) {
	transcript := func(written bool) map[string]string {
		s := newContestSceneWith(t, contestSeats{bob: true, guards: true, stopAtOne: false, blessed: "bob", written: written})
		for _, round := range [][]struct {
			member string
			faces  []int
		}{
			{{"alice", []int{15}}, {"bob", []int{8, 4, 12, 5}}},
			{{"alice", []int{15}}, {"bob", []int{8, 4, 12}}},
			{{"alice", []int{15}}, {"bob", []int{1, 1}}},
		} {
			for _, turn := range round {
				_, err := s.play(turn.member, contestMove, turn.faces...)
				require.NoError(t, err)
			}
		}
		out := map[string]string{
			"coins":  asJSON(t, s.coinsOf()),
			"purses": asJSON(t, s.purses()),
			"pot":    asJSON(t, []int{s.tableCoins(), s.tablePot()}),
		}
		for _, who := range []string{"alice", "bob", "carol"} {
			out["acts "+who] = orderingKey.ReplaceAllString(asJSON(t, tableActs(t, s.mgr, who)), "ID")
			read, err := s.mgr.Tables(context.Background(), &session.TablesInput{Session: "sess", Member: who})
			require.NoError(t, err)
			out["tables "+who] = asJSON(t, read.Tables[0].Hand)
		}

		return out
	}
	builtin, written := transcript(false), transcript(true)
	require.Contains(t, builtin["acts alice"], "saved", "positive first: the contest was played and told")
	require.Equal(t, builtin, written)
}
