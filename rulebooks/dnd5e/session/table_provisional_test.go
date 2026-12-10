// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
)

// table_provisional_test.go is A PAYMENT IS PROVISIONAL (rpg-project#1616,
// S8a): the table's Door takes coin as a verb goes, and the host applies what
// it took only when the verb returns nil. For every cause that ends a verb in
// an error, nobody's coin changes, no guard's sheet changes, nothing is saved.

// held is everything a refused verb must leave alone.
type frozen struct {
	wallets map[string]int
	purses  map[string]int
	sheets  string
	sitting string
	saves   int
	chars   int
}

func (s *tableScene) frozen() frozen {
	return frozen{
		wallets: s.heldWallets(), purses: s.purses(),
		sheets:  asJSON(s.t, s.sess.byID["sess"].NPCs),
		sitting: asJSON(s.t, s.sitting()),
		saves:   s.sess.saves, chars: s.chars.saves,
	}
}

// heldWallets is every character's coin as the store holds it, read without
// asking the store (a test that took it down would otherwise read nothing).
func (s *tableScene) heldWallets() map[string]int {
	out := map[string]int{}
	for id, record := range s.chars.byID {
		out[id] = record.Wallet.Copper
	}

	return out
}

// requireHeld says a refused verb changed none of it, and saved nothing.
func (s *tableScene) requireHeld(before frozen, why string) {
	s.t.Helper()
	after := s.frozen()
	require.Equal(s.t, before.wallets, after.wallets, "nobody's coin changed: %s", why)
	require.Equal(s.t, before.purses, after.purses, "no guard's purse changed: %s", why)
	require.Equal(s.t, before.sheets, after.sheets, "no guard's sheet changed: %s", why)
	require.Equal(s.t, before.sitting, after.sitting, "the stored sitting is as it was: %s", why)
	require.Equal(s.t, before.saves, after.saves, "the run saved nothing: %s", why)
	require.Equal(s.t, before.chars, after.chars, "no character was saved: %s", why)
}

// seatedPair sits alice and bob and returns the scene, ready for a deal.
func seatedPair(t *testing.T) *tableScene {
	t.Helper()
	s := newTableScene(t)
	s.move("alice", session.TableMoveSit)
	s.move("bob", session.TableMoveSit)

	return s
}

// dealPays is what a deal takes, which each cause's positive case asserts.
func (s *tableScene) requireDealtAndPaid() {
	s.t.Helper()
	require.Equal(s.t, 80, s.coins("alice"), "alice's stake was taken")
	require.Equal(s.t, 80, s.coins("bob"), "bob's stake was taken")
	require.Equal(s.t, 280, s.purse("guard-1"), "so was the guard's, from his sheet")
}

func TestAPayIsDroppedWhenTheVerbFails(t *testing.T) {
	// The dice: the stakes are paid, then the first guard's roll fails.
	s := seatedPair(t)
	before := s.frozen()
	s.dice.broken = errDiceFailed
	_, err := s.rawMove("alice", session.TableMoveDeal)
	require.ErrorContains(t, err, "the dice failed")
	s.requireHeld(before, "the dice failed after the stakes")

	s.dice.broken = nil
	_, err = s.rawMove("alice", session.TableMoveDeal)
	require.NoError(t, err, "positive first: the same deal, with working dice, goes through")
	s.requireDealtAndPaid()
}

func TestAPayIsDroppedWhenTheDoorFailsPartway(t *testing.T) {
	// The door: every seat's stake but bob's is paid, then the store goes down
	// for his. The first die of the hand is rolled after the last stake is
	// paid, so a dry run of the same deal says how many times bob's sheet has
	// been asked for by then: the last of those asks is his Pay.
	dry := seatedPair(t)
	base, asks := dry.chars.asked["bob"], 0
	dry.dice.onRoll = func() { asks = dry.chars.asked["bob"] - base }
	_, err := dry.rawMove("alice", session.TableMoveDeal)
	require.NoError(t, err)
	require.Positive(t, asks, "positive first: the dry run asked for bob's sheet before the first die")

	s := seatedPair(t)
	before := s.frozen()
	s.chars.failFrom = map[string]int{"bob": s.chars.asked["bob"] + asks}
	_, err = s.rawMove("alice", session.TableMoveDeal)
	require.ErrorContains(t, err, "the character store is down")
	require.Empty(t, s.dice.log, "no die was rolled: it was his Pay that failed")
	s.requireHeld(before, "the door failed on the last seat, after the others had paid")

	s.chars.failFrom = nil
	_, err = s.rawMove("alice", session.TableMoveDeal)
	require.NoError(t, err, "positive first: the same deal, with the store up, goes through")
	s.requireDealtAndPaid()
}

func TestAPayIsDroppedWhenAGuardsMachineFails(t *testing.T) {
	// The teller: the stakes are paid, then the pick die of a guard's landing fails.
	s := machineScene(t, sendersGambler("          - { keep: { faces: [3] } }\n"), "gambler", "")
	for _, who := range []string{"alice", "bob"} {
		s.move(who, session.TableMoveSit)
	}
	s.script(3, 3, 5, 1, 6, 1)
	s.dice.mark()
	s.dice.failAt = 6 // the pick's die, drawn by the nudge: the guard's roll waits under his cup
	_, err := s.rawMove("alice", session.TableMoveDeal)
	require.NoError(t, err, "positive first: the deal pays and puts his roll under the cup")
	before := s.frozen()
	_, err = s.rawMove("alice", session.TableMovePlayOn)
	require.ErrorContains(t, err, "the dice failed")
	require.ErrorContains(t, err, "guard guard-1 is told rolled", "it was the teller that failed")
	s.requireHeld(before, "the teller failed in the nudge, after the stakes were paid")

	s.dice.failAt = 0
	s.script(1)
	_, err = s.rawMove("alice", session.TableMovePlayOn)
	require.NoError(t, err, "positive first: the same nudge, the dice working, goes through")
	require.Equal(t, 980, s.coins("alice"))
	require.Equal(t, 980, s.coins("bob"))
	require.Equal(t, 280, s.purse("guard-1"))
}

func TestAPayIsDroppedWhenTheChecksFail(t *testing.T) {
	// The checker: a turn rolls a skill the table's game does not know.
	s := aHand(t, cheatTable, []int{20})
	before := s.frozen()
	good := s.sitting()
	broken := good
	rules := good.Settings.Game.Authored.Clone()
	turned := 0
	for i := range rules.Play.Moves {
		if ask := rules.Play.Moves[i].Ask; ask != nil && strings.Contains(string(ask.Body), "sleight-of-hand") {
			ask.Body = []byte(`{"skill":"no-such-skill"}`)
			turned++
		}
	}
	require.Equal(t, 1, turned, "positive first: the palm's skill was the one changed")
	broken.Settings.Game.Authored = &rules
	s.sess.byID["sess"].Tables[0] = broken
	brokenBefore := s.frozen()
	_, err := s.turn("alice", 0, 5)
	require.Error(t, err)
	s.requireHeld(brokenBefore, "the check was refused")

	s.sess.byID["sess"].Tables[0] = good
	require.Equal(t, before, s.frozen())
	_, err = s.turn("alice", 0, 5)
	require.NoError(t, err, "positive first: the same turn, on the real table, goes through")
}

func TestAPayIsDroppedWhenAFaceIsBad(t *testing.T) {
	// A bad face: a turn to a face the dice do not have.
	s := aHand(t, cheatTable, []int{20, 20})
	before := s.frozen()
	_, err := s.turn("alice", 0, 9)
	require.Error(t, err)
	s.requireHeld(before, "a face no die has")

	_, err = s.turn("alice", 0, 5)
	require.NoError(t, err, "positive first: the same turn to a real face goes through")
}

func TestAPayIsDroppedWhenACheatIsRefused(t *testing.T) {
	// A refused cheat: the third turn at a limit of two.
	s := aHand(t, cheatTable, []int{20, 20, 20}, withLimit(2)...)
	for index := range 2 {
		_, err := s.turn("alice", index, 5)
		require.NoError(t, err, "positive first: the turns under the limit are made")
	}
	before := s.frozen()
	_, err := s.turn("alice", 2, 5)
	refusedWith(t, err, session.ErrAlreadyTurned,
		"table move: already turned a die this hand: You have turned 2 dice this hand, the most this table's game allows.")
	s.requireHeld(before, "a cheat the table refused")
}
