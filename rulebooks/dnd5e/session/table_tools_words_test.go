// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

// table_tools_words_test.go is the words of the table tools' refusals
// (rpg-project#1528): nothing in play can bar a member or close a table yet, so
// each fixture sets the state through tableplay and writes it to the stored
// sitting, then asks the move a player can make.

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

func TestABarredSitIsToldInWords(t *testing.T) {
	s := newTableScene(t)
	s.move("alice", session.TableMoveSit)
	seated := len(s.sitting().Seats)

	barred, err := tableplay.Bar(context.Background(), &tableplay.BarInput{Data: s.sitting(), Member: "bob", Door: s.expectDoor()})
	require.NoError(t, err)
	s.sess.byID["sess"].Tables[0] = barred.Data

	_, err = s.rawMove("bob", session.TableMoveSit)
	refusedWith(t, err, session.ErrBarred, "table move: member barred: You are barred from this table.")
	require.Len(t, s.sitting().Seats, seated, "the barred member took no seat")
}

func TestAClosedTableIsToldInWords(t *testing.T) {
	s := newTableScene(t)
	s.move("alice", session.TableMoveSit)

	closed, err := tableplay.Close(context.Background(), &tableplay.CloseInput{Data: s.sitting(), Door: s.expectDoor()})
	require.NoError(t, err)
	s.sess.byID["sess"].Tables[0] = closed.Data

	const words = "table move: table closed to play: This table is closed."
	_, err = s.rawMove("bob", session.TableMoveSit)
	refusedWith(t, err, session.ErrTableClosed, words)
	_, err = s.rawMove("alice", session.TableMoveDeal)
	refusedWith(t, err, session.ErrTableClosed, words)
}
