// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
)

// table_agree_test.go is OFFER AND ACCEPTANCE AGREE (rpg-project#1648): through
// the session, every move a viewer is offered is accepted, and every move named
// that is not offered is refused, for the contest's play-by-name and for the
// table's own moves.

// snapshot copies every store of the scene and answers how to put them back.
func (s *tableScene) snapshot() func() {
	s.t.Helper()
	sess, encs, chars := map[string]*session.SessionData{}, map[string]*encounter.EncounterData{}, map[string]*character.Data{}
	for id, data := range s.sess.byID {
		cp, err := copyOf(data)
		require.NoError(s.t, err)
		sess[id] = cp
	}
	for id, data := range s.encs.byID {
		cp, err := copyOf(data)
		require.NoError(s.t, err)
		encs[id] = cp
	}
	for id, data := range s.chars.byID {
		chars[id] = cloneCharacter(data)
	}

	return func() {
		for id, cp := range sess {
			again, err := copyOf(cp)
			require.NoError(s.t, err)
			s.sess.byID[id] = again
		}
		for id, cp := range encs {
			again, err := copyOf(cp)
			require.NoError(s.t, err)
			s.encs.byID[id] = again
		}
		for id, cp := range chars {
			s.chars.byID[id] = cloneCharacter(cp)
		}
		s.manager() // a restart: no resident copy outlives the restore
	}
}

// movesNamed is every word a client could send: the game's, the table's and one
// that is nobody's.
var movesNamed = []string{
	"drink", "roll", "keep", "show", "watch", "turn", "play_on", "deal", "sit", "leave", "sit_out", "sit_in", "quaff",
}

func TestEveryMoveOfferedAtTheContestIsAcceptedAndEveryOtherRefused(t *testing.T) {
	s := newContestScene(t)
	ctx := context.Background()
	restore := s.snapshot()
	accepted, refused := 0, 0
	for _, member := range []string{"alice", "bob", "carol"} {
		offers := sessionOffers(t, s, member)
		for _, name := range movesNamed {
			sends, offered := offers[name]
			kind, move := session.TableMoveKind(name), ""
			if offered {
				kind = session.TableMoveKind(sends)
			}
			if offered && sends == "play" || !offered {
				kind, move = session.TableMovePlay, name
			}
			s.script(15, 15, 15, 15)
			_, err := s.mgr.TableMove(ctx, &session.TableMoveInput{
				Session: "sess", Member: member, Table: messHall, Kind: kind, Move: move, At: s.now,
			})
			if offered {
				require.NoError(t, err, "%s is offered %q (sent as %q) and it is accepted", member, name, sends)
				accepted++
			} else {
				require.Error(t, err, "%s is not offered %q and it is refused", member, name)
				refused++
			}
			if err == nil {
				restore() // a refused move changes nothing, so only an accepted one is put back
			}
		}
	}
	require.Positive(t, accepted, "positive first: some moves were offered, and accepted")
	require.Positive(t, refused)
}

// sessionOffers is what the session itself says a member may do at the table: the
// Offers of its own Tables read, by name, with the verb each is sent as.
func sessionOffers(t *testing.T, s *tableScene, member string) map[string]string {
	t.Helper()
	read, err := s.mgr.Tables(context.Background(), &session.TablesInput{Session: "sess", Member: member})
	require.NoError(t, err)
	out := map[string]string{}
	for _, move := range read.Offers[messHall].Moves {
		out[move.Name] = move.Sends
	}

	return out
}

// TestEveryMoveOfferedAtTheDiceTableIsAcceptedAndEveryOtherRefused is the same
// agreement at Lady's Favor, mid-hand: alice has rolled and the cup is hers.
func TestEveryMoveOfferedAtTheDiceTableIsAcceptedAndEveryOtherRefused(t *testing.T) {
	s := aHand(t, cheatTable, []int{20, 10, 10, 10})
	ctx := context.Background()
	restore := s.snapshot()
	accepted, refused := 0, 0
	for _, member := range []string{"alice", "bob", "carol"} {
		offers := sessionOffers(t, s, member)
		verbs := map[string]bool{}
		for _, sends := range offers {
			verbs[sends] = true // a cheat is offered as "palm" and sent as "turn"
		}
		for _, name := range append(append([]string(nil), movesNamed...), "palm") {
			sends, offered := offers[name]
			kind := session.TableMoveKind(name)
			if offered {
				kind = session.TableMoveKind(sends)
			}
			in := &session.TableMoveInput{Session: "sess", Member: member, Table: messHall, Kind: kind, At: s.now}
			switch kind {
			case session.TableMoveKeep:
				in.Picks = []int{0, 1, 2, 3, 4}
			case session.TableMoveTurn:
				in.Index, in.Face = 0, 5
			case session.TableMovePlay:
				in.Move = name
			}
			before := asJSON(t, s.sitting())
			_, err := s.mgr.TableMove(ctx, in)
			switch {
			case offered:
				require.NoError(t, err, "%s is offered %q (sent as %q) and it is accepted", member, name, sends)
				accepted++
			case verbs[name]:
				// the verb of a move offered under another name (a cheat is sent as turn)
			case name == "play_on" || name == "sit_in":
				// THE TWO IDEMPOTENT NO-OPS, by design: a nudge with nothing due, and asking
				// for the state already held, answer without error and change NOTHING.
				require.NoError(t, err)
				require.Equal(t, before, asJSON(t, s.sitting()), "%s's unoffered %q changed nothing", member, name)
			default:
				require.Error(t, err, "%s is not offered %q and it is refused", member, name)
				refused++
			}
			if err == nil {
				restore() // a refused move changes nothing, so only an accepted one is put back
			}
		}
	}
	require.Positive(t, accepted, "positive first")
	require.Positive(t, refused)
}
