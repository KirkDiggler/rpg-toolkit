// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

// table_every_sentinel_internal_test.go is rpg-project#1631 (S8b): EVERY
// refusal a table verb can return reaches a player as a sentence of its own.
// The list of sentinels is read from tableplay's own source, so a sentinel
// added later and given no sentence fails here until it is named and worded.

import (
	"go/ast"
	"go/parser"
	"go/token"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/play/tablegame"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// tableplayErrors is every sentinel tableplay exports, by name: the values the
// source file below declares, written out because Go cannot list a package's
// variables. THE TEST BELOW FAILS when this list and the file disagree.
var tableplayErrors = map[string]error{
	"ErrNilInput": tableplay.ErrNilInput, "ErrBadSettings": tableplay.ErrBadSettings,
	"ErrAlreadySeated": tableplay.ErrAlreadySeated, "ErrNotSeated": tableplay.ErrNotSeated,
	"ErrTableFull": tableplay.ErrTableFull, "ErrGuardSeat": tableplay.ErrGuardSeat,
	"ErrHandOpen": tableplay.ErrHandOpen, "ErrNoHand": tableplay.ErrNoHand,
	"ErrNotEnoughSeats": tableplay.ErrNotEnoughSeats, "ErrCannotCover": tableplay.ErrCannotCover,
	"ErrNotYourTurn": tableplay.ErrNotYourTurn, "ErrNoCup": tableplay.ErrNoCup,
	"ErrBeatNotPassed": tableplay.ErrBeatNotPassed, "ErrNotShown": tableplay.ErrNotShown,
	"ErrAlreadyWatching": tableplay.ErrAlreadyWatching, "ErrAlreadyTurned": tableplay.ErrAlreadyTurned,
	"ErrCheatNotAllowed": tableplay.ErrCheatNotAllowed, "ErrBarred": tableplay.ErrBarred,
	"ErrTableClosed": tableplay.ErrTableClosed, "ErrBadAmount": tableplay.ErrBadAmount,
	"ErrBadAnswer": tableplay.ErrBadAnswer, "ErrCannotPay": tableplay.ErrCannotPay,
	"ErrNotInHand":  tableplay.ErrNotInHand,
	"ErrNotOffered": tableplay.ErrNotOffered, "ErrNotPlayable": tableplay.ErrNotPlayable,
	"ErrRefused": tableplay.ErrRefused,
}

// gameErrors is the leaf's refusals a table verb returns under its own names
// (tableplay's oldName and checkKeep), by name.
var gameErrors = map[string]error{
	"ErrMustRoll": tablegame.ErrMustRoll, "ErrMustKeep": tablegame.ErrMustKeep,
	"ErrBadPick": tablegame.ErrBadPick, "ErrKeepTooFew": tablegame.ErrKeepTooFew,
	"ErrBadFace": tablegame.ErrBadFace, "ErrBadDice": tablegame.ErrBadDice,
	"ErrInvalidData": tablegame.ErrInvalidData,
}

// notAPlayersRefusal is the sentinels that are a fault of the table or the host,
// never a player's refusal: a nil input, a table whose authored settings cannot
// be played, a pot amount the host got wrong, a roll of the wrong number of
// dice, a stored table no verb made. They stay the invalid-session sentence,
// with the cause after it, on purpose.
var notAPlayersRefusal = map[string]bool{
	"ErrNilInput": true, "ErrBadSettings": true, "ErrBadAmount": true,
	"ErrBadDice": true, "ErrInvalidData": true,
}

// tablegameNotReturned is the leaf's sentinels a table verb never returns under
// their own names: tableplay checks a keep and a turn itself and wraps only the
// four of gameErrors above, so these are the leaf's own, never a player's. A
// sentinel added to the leaf is named in gameErrors (and worded) or here, or
// the test below fails.
var tablegameNotReturned = []string{
	"ErrNilInput", "ErrBadRules", "ErrBadSeat", "ErrDuplicateSeat", "ErrNotSeated", "ErrNoSeats", "ErrHandOpen",
	"ErrNoHand", "ErrHandNotReady", "ErrBadStake", "ErrBadSeats", "ErrNotInHand", "ErrNotActive", "ErrBadZone",
	"ErrBadAmount",
}

// engineFaults is the engine's sentinels (tableplay/internal/handplay) that
// reach a verb's caller through oldName's default arm, wrapped as "tableplay:
// %w". None is a player's refusal: tableplay's own checks refuse first. A new
// one is decided here (worded in tableSentences, or named as a fault), or the
// test below fails.
var engineFaults = []string{
	"ErrNilInput", "ErrBadRules", "ErrInvalidData", "ErrKeepTooFew", "ErrBadAmount", "ErrBadScore", "ErrNotNow",
}

const invalidSessionWords = "This table is in a state it cannot be played from"

// declaredErrors is the Err names a source file declares at package level.
func declaredErrors(t *testing.T, path string) []string {
	t.Helper()
	file, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
	require.NoError(t, err)
	var names []string
	for _, decl := range file.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok || gen.Tok != token.VAR {
			continue
		}
		for _, spec := range gen.Specs {
			for _, name := range spec.(*ast.ValueSpec).Names {
				if strings.HasPrefix(name.Name, "Err") && name.IsExported() {
					names = append(names, name.Name)
				}
			}
		}
	}

	return names
}

func TestEverySentinelATableVerbReturnsHasASentenceOfItsOwn(t *testing.T) {
	declared := declaredErrors(t, "../tableplay/errors.go")
	require.NotEmpty(t, declared, "positive first: the source was read and holds sentinels")
	listed := make([]string, 0, len(tableplayErrors))
	for name := range tableplayErrors {
		listed = append(listed, name)
	}
	require.ElementsMatch(t, declared, listed,
		"a sentinel tableplay declares must be listed here, and so given a sentence")

	all := map[string]error{}
	for name, inner := range tableplayErrors {
		all["tableplay."+name] = inner
	}
	for name, inner := range gameErrors {
		all["tablegame."+name] = inner
	}
	sitting := sittingSides(6)
	for name, inner := range all {
		t.Run(name, func(t *testing.T) {
			err := translateTable(innerRefusal(inner), "char_8f3a21", sitting)
			require.Error(t, err)
			short := name[strings.Index(name, ".")+1:]
			if notAPlayersRefusal[short] {
				require.ErrorIs(t, err, ErrInvalidSession)
				require.Contains(t, err.Error(), invalidSessionWords)

				return
			}
			require.NotErrorIs(t, err, ErrInvalidSession, "a player's refusal is not the host's fault")
			require.NotContains(t, err.Error(), invalidSessionWords)
			for _, leak := range []string{"tableplay", "tablegame", "char_"} {
				require.NotContains(t, err.Error(), leak)
			}
		})
	}
}

// TestNoLeafOrEngineSentinelIsLeftUndecided closes the scope of the guard
// above: the sentinels of tablegame and of the engine that oldName passes
// through are read from their source too.
func TestNoLeafOrEngineSentinelIsLeftUndecided(t *testing.T) {
	game := declaredErrors(t, "../../../play/tablegame/errors.go")
	require.NotEmpty(t, game, "positive first: the leaf's source was read")
	known := append([]string{}, tablegameNotReturned...)
	for name := range gameErrors {
		known = append(known, strings.TrimPrefix(name, "tablegame."))
	}
	require.ElementsMatch(t, game, known, "a sentinel tablegame declares is worded (gameErrors) or named as never returned")

	engine := declaredErrors(t, "../tableplay/internal/handplay/errors.go")
	require.NotEmpty(t, engine)
	require.ElementsMatch(t, engine, engineFaults, "a sentinel the engine declares is decided here")
}

// TestAMoveNotOfferedOrNotPlayableIsToldInWordsOfItsOwn is rpg-project#1647's
// two new sentinels (the contest's Play): each is a player's refusal of its own
// sentence, and the two sentences say different things.
func TestAMoveNotOfferedOrNotPlayableIsToldInWordsOfItsOwn(t *testing.T) {
	sitting := sittingSides(6)
	offered := translateTable(innerRefusal(tableplay.ErrNotOffered), "alice", sitting)
	playable := translateTable(innerRefusal(tableplay.ErrNotPlayable), "alice", sitting)
	require.ErrorIs(t, offered, ErrBadTableMove)
	require.ErrorIs(t, playable, ErrBadTableMove)
	require.NotEqual(t, offered.Error(), playable.Error(), "two refusals, two sentences")
	require.Contains(t, offered.Error(), "not a move you can make")
	require.Contains(t, playable.Error(), "cannot be played")
}

// TestAMoveTheHostWouldNotMakeIsToldInWordsOfItsOwn: the table asked the host
// first and was told no, so nothing was rolled or paid (rpg-project#1652). It is
// a player's refusal of its own sentence, which names no package, member, kind or
// status.
func TestAMoveTheHostWouldNotMakeIsToldInWordsOfItsOwn(t *testing.T) {
	err := translateTable(innerRefusal(tableplay.ErrRefused), "alice", sittingSides(6))
	require.ErrorIs(t, err, ErrBadTableMove)
	require.NotErrorIs(t, err, ErrInvalidSession)
	require.Contains(t, err.Error(), "cannot be made")
	for _, leak := range []string{"tableplay", "give_status", "host"} {
		require.NotContains(t, err.Error(), leak)
	}
}
