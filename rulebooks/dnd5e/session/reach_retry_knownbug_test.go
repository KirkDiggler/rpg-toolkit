//go:build knownbug

package session_test

// These tests FAIL today, by design: they pin the separate bug recorded in
// reach_dropped_test.go (a write before a refusal, rpg-project#1934). They
// carry the knownbug build tag so the suite stays green until the bug is
// fixed; run them with
//
//	go test -tags knownbug -run Retried .
//
// and drop the tag in the change that fixes it.

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resources"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
)

// TestARestRetriedAfterTheStatBlockReturnsSpendsOneRestsHitDice: alice,
// wounded with three hit dice, asks a short rest spending one while the
// seated ogre has no stat block. The rest writes her sheet (one die spent,
// healed) and then fails at its record step's sight refresh, the run
// unwritten. The stat block returns and she asks the same rest again. One
// rest was asked and one rest is in the run, so one die is spent in all.
// Today the retry spends a second die and heals a second time: the failed
// call's sheet write stands and the run does not know it happened.
func TestARestRetriedAfterTheStatBlockReturnsSpendsOneRestsHitDice(t *testing.T) {
	chars := newFakeCharacters(woundedFighter("alice"))
	sessions := newFakeSessions()
	mgr, err := session.NewManager(&session.Config{Record: session.DiscardRecord{}, Acts: session.Told(session.DiscardActs{}),
		Seats: newFakeSeats(), CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{},
		Dice: testDice{}, TurnDriver: session.Pass{}, Sessions: sessions, Encounters: newFakeEncounters(), Characters: chars,
	})
	require.NoError(t, err)
	sc := hexWorld()
	sc.Monsters = []dungeonspec.MonsterPlacement{monsterAt("ogre", refs.Monsters.Goblin().String(), 3, 2)}
	launchScene(t, mgr, sc)
	chars.byID["alice"].HitPoints = 5
	statBlocks := sessions.byID["sess"].NPCs
	sessions.byID["sess"].NPCs = nil
	rest := &session.RestInput{Session: "sess", Kind: session.RestShort, Resters: []session.Rester{{Member: "alice", HitDice: 1}}}

	_, err = mgr.Rest(context.Background(), rest)
	require.ErrorIs(t, err, session.ErrNoSheet, "the first rest fails at sight")
	sessions.byID["sess"].NPCs = statBlocks
	_, err = mgr.Rest(context.Background(), rest)
	require.NoError(t, err, "the retry lands")

	require.Equal(t, 2, chars.byID["alice"].Resources[resources.HitDice].Current,
		"one rest asked spends one of three dice, not one per attempt")
}

// TestADeathRetriedAfterTheStatBlockReturnsLeavesTheRunAsACleanDeath:
// alice, dying, fails her third save while the seated skeleton has no stat
// block. Her dead sheet is written, then the save fails at the record
// step's sight refresh, the run unwritten. The stat block returns. The
// retry is refused as stale (her sheet is dead), so nothing double-applies,
// but nothing converges either: the run never wrote her death or its
// dissolve, so it still holds her turn: move and end_turn are offered here
// and not after a clean death.
func TestADeathRetriedAfterTheStatBlockReturnsLeavesTheRunAsACleanDeath(t *testing.T) {
	f := newDeathSaveFixture(t, 9)
	mgr, err := session.NewManager(&session.Config{Record: session.DiscardRecord{}, Acts: session.Told(f.stream),
		Seats: newFakeSeats(), CharacterConfig: newFakeCharacterConfig(),
		Dice: literalDeathSaveDice{face: 9, calls: &f.rolls}, TurnDriver: session.Pass{},
		PresentationIDs: testPresentationIDs{value: f.token, calls: &f.ids},
		Sessions:        f.sessions, Encounters: f.encounters, Characters: f.characters,
	})
	require.NoError(t, err)
	f.mgr = mgr
	f.makeDying(0, 2)
	declaration := f.declaration()
	statBlocks := f.sessions.byID["sess"].NPCs
	f.sessions.byID["sess"].NPCs = nil

	_, err = f.execute(declaration.ID)
	require.ErrorIs(t, err, session.ErrNoSheet, "the save fails at sight")
	f.sessions.byID["sess"].NPCs = statBlocks
	_, err = f.execute(declaration.ID)
	require.Error(t, err, "the retry is refused: her sheet is already dead")

	offered, err := mgr.Afford(context.Background(), &session.AffordInput{Session: "sess", Member: "alice"})
	require.NoError(t, err)
	for _, d := range offered.Declarations {
		// A clean death passes the turn on: Afford offers her the four
		// actions blocked as downed (offers.go) and no move or end_turn,
		// which only the member whose turn it is is offered.
		require.NotEqual(t, session.VerbEndTurn, d.Verb, "a dead member holds no turn")
		require.NotEqual(t, session.VerbMove, d.Verb, "a dead member holds no turn to move in")
	}
}
