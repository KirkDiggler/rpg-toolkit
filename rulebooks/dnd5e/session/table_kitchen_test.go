// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/currency"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/skills"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// table_kitchen_test.go is the kitchen end to end (rpg-project#1605): a written game with
// a group step, played at a table with no stake and no guard, launched from the site the
// encounter module's fixture writes (testdata/help-the-cook.yaml). EVERY NAME AND NUMBER
// IN IT IS A PLACEHOLDER OF OURS. With the target at 11, the athletics, acrobatics and
// perception modifiers of the test party are +3, +2 and +1 (a fighter with STR 16, DEX 14,
// WIS 12), and +5 in athletics for the one proficient in it.

const (
	kitchenTable = "kitchen-stove"
	quickHands   = "Quick hands (placeholder)"
	disaster     = "Kitchen disaster (placeholder)"
)

// kitchenParty is four fighters of 100 copper: alice, bob, carol and dave. The ones named
// are proficient in athletics (+5 instead of +3).
func kitchenParty(strong ...string) []*character.Data {
	out := make([]*character.Data, 0, 4)
	for _, id := range []string{"alice", "bob", "carol", "dave"} {
		sheet := talkingFighter(id)
		sheet.Wallet = currency.FromCopper(100)
		for _, name := range strong {
			if name == id {
				sheet.Skills[skills.Athletics] = shared.Proficient
			}
		}
		out = append(out, sheet)
	}

	return out
}

func kitchenScene(t *testing.T, edit func(*dungeonspec.Compiled), sheets ...*character.Data) (*tableScene, error) {
	t.Helper()
	s := &tableScene{t: t, sess: newFakeSessions(), encs: newFakeEncounters(), dice: &tableDice{}, now: time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)}
	s.chars = newFakeCharacters(sheets...)
	s.manager()
	raw, err := os.ReadFile("testdata/help-the-cook.yaml")
	require.NoError(t, err)
	compiled, err := dungeonspec.Load(raw)
	require.NoError(t, err)
	if edit != nil {
		edit(&compiled)
	}
	party := make([]string, 0, len(sheets))
	for _, sheet := range sheets {
		party = append(party, sheet.ID)
	}
	_, err = s.mgr.Launch(context.Background(), &session.LaunchInput{
		Session: "sess", DungeonKey: "written-game-site", Dungeon: &compiled, Party: party,
	})

	return s, err
}

// kitchenSat is the kitchen launched, with alice, bob and carol sat in that order (dave
// does not sit) and the hand dealt by alice, who holds the button as the first to sit.
func kitchenSat(t *testing.T, strong ...string) *tableScene {
	t.Helper()
	s, err := kitchenScene(t, nil, kitchenParty(strong...)...)
	require.NoError(t, err, "positive first: the kitchen's site launches")
	for _, member := range []string{"alice", "bob", "carol"} {
		_, err := s.kitchenMove(member, session.TableMoveSit, "")
		require.NoError(t, err)
	}
	_, err = s.kitchenMove("alice", session.TableMoveDeal, "")
	require.NoError(t, err)

	return s
}

// round is one task: alice, bob and carol each make the move, rolling the d20 faces given.
func (s *tableScene) round(move string, alice, bob, carol int) {
	s.t.Helper()
	for _, go_ := range []struct {
		member string
		face   int
	}{{"alice", alice}, {"bob", bob}, {"carol", carol}} {
		s.script(go_.face)
		_, err := s.kitchenMove(go_.member, session.TableMovePlay, move)
		require.NoError(s.t, err, "%s's %s", go_.member, move)
	}
}

// resolved is the group_resolved steps the member was told, as the act stream carries them.
func resolved(t *testing.T, s *tableScene, member string) []tableplay.Step {
	t.Helper()

	return stepsOfKind(tableActs(t, s.mgr, member), tableplay.StepGroupResolved)
}

func (s *tableScene) kitchenMove(member string, kind session.TableMoveKind, move string) (*session.TableMoveOutput, error) {
	return s.mgr.TableMove(context.Background(), &session.TableMoveInput{
		Session: "sess", Member: member, Table: kitchenTable, Kind: kind, Move: move, At: s.now,
	})
}

func TestTheKitchenLaunchesATableWithNoStakeAndNoGuard(t *testing.T) {
	s := kitchenSat(t)
	settings := s.sitting().Settings
	require.Zero(t, settings.Stake.Copper, "no stake")
	require.Empty(t, settings.Seats, "no guard")
	require.Equal(t, "alice", string(s.sitting().Button), "the first to sit holds the button")
	view := mustView(t, s.sitting())
	require.NotNil(t, view.Hand, "the hand is dealt")
	for _, member := range []string{"alice", "bob", "carol", "dave"} {
		require.Equal(t, 100, s.coins(member), "nobody was asked to pay: %s", member)
	}
	seen, err := s.mgr.Tables(context.Background(), &session.TablesInput{Session: "sess", Member: "dave"})
	require.NoError(t, err)
	require.Len(t, seen.Tables, 1, "a table with no guard is seen by every player of the run, dave who does not sit too")
}

func TestTwoDishesGiveEveryoneAtTheTableQuickHands(t *testing.T) {
	s := kitchenSat(t)
	require.Zero(t, s.holdsStatus("alice", quickHands), "nobody holds it before the hand ends")

	s.round("lift", 5, 17, 8) // totals 8, 20, 11: bob wins with 20, needed 11
	s.round("dodge", 3, 6, 4) // totals 5, 8, 6: bob's 8 is not enough
	s.round("spot", 14, 2, 5) // totals 15, 3, 6: alice wins with 15

	for _, viewer := range []string{"alice", "dave"} {
		got := resolved(t, s, viewer)
		require.Len(t, got, 3, "%s is told all three results", viewer)
		for i, want := range []struct {
			seat  string
			total int
			met   bool
		}{{"bob", 20, true}, {"bob", 8, false}, {"alice", 15, true}} {
			require.Equal(t, want.seat, got[i].Seat, "%s, task %d: the winner", viewer, i+1)
			require.Equal(t, want.total, got[i].Total, "%s, task %d: the total", viewer, i+1)
			require.Equal(t, "best", got[i].Method)
			require.Equal(t, 11, got[i].Target)
			require.Equal(t, want.met, got[i].Met, "%s, task %d: met", viewer, i+1)
		}
	}
	require.Len(t, recordStepsOf(t, s, tableplay.StepGroupResolved), 3, "the record holds all three")

	for _, member := range []string{"alice", "bob", "carol"} {
		require.Equal(t, 1, s.holdsStatus(member, quickHands), "%s took part", member)
		require.Zero(t, s.holdsStatus(member, disaster), member)
	}
	require.Zero(t, s.holdsStatus("dave", quickHands), "dave did not sit")
	require.Zero(t, s.holdsStatus("dave", disaster), "dave did not sit")
}

func TestOneDishGivesEveryoneAtTheTableAKitchenDisaster(t *testing.T) {
	s := kitchenSat(t)
	s.round("lift", 5, 17, 8) // beaten
	s.round("dodge", 3, 6, 4) // not
	s.round("spot", 2, 2, 5)  // not: totals 3, 3, 6

	for _, member := range []string{"alice", "bob", "carol"} {
		require.Equal(t, 1, s.holdsStatus(member, disaster), "%s took part", member)
		require.Zero(t, s.holdsStatus(member, quickHands), member)
	}
	require.Zero(t, s.holdsStatus("dave", disaster))
}

func TestEqualTotalsAreWonByTheHigherModifierEvenWhenRolledLater(t *testing.T) {
	s := kitchenSat(t, "bob") // bob's athletics is +5, alice's and carol's +3
	// alice rolls first: 12 and +3 is 15. bob rolls after her: 10 and +5 is 15.
	s.round("lift", 12, 10, 1)

	got := resolved(t, s, "alice")
	require.Len(t, got, 1)
	require.Equal(t, 15, got[0].Total, "both made 15")
	saved := stepsOfKind(tableActs(t, s.mgr, "alice"), tableplay.StepSaved)
	require.Equal(t, saved[0].Total, saved[1].Total, "alice and bob rolled equal totals")
	require.Equal(t, 15, saved[0].Total)
	aliceModifier, bobModifier := saved[0].Total-12, saved[1].Total-10
	require.NotEqual(t, aliceModifier, bobModifier, "their modifiers differ")
	require.Greater(t, bobModifier, aliceModifier)
	require.Equal(t, "bob", got[0].Seat, "the higher modifier won, though alice rolled first")
}

func TestKitchenTableWithAStakeIsRefusedByName(t *testing.T) {
	_, err := kitchenScene(t, func(c *dungeonspec.Compiled) {}, kitchenParty()...)
	require.NoError(t, err, "positive first: the table as compiled launches")
	_, err = kitchenScene(t, func(c *dungeonspec.Compiled) { c.GameTables[0].Stake = "2 sp" }, kitchenParty()...)
	require.ErrorIs(t, err, session.ErrInvalidWorld)
	require.Contains(t, err.Error(), "the game names no pot, so no stake is taken")
}

func TestAGameWithAPotStillRefusesNoStakeNoPayoutAndNoSeatsAtLaunch(t *testing.T) {
	_, err := launchTableSceneEdited(t, 100, func(c *dungeonspec.Compiled) {})
	require.NoError(t, err, "positive first: the pot game as compiled launches")

	_, err = launchTableSceneEdited(t, 100, func(c *dungeonspec.Compiled) { c.GameTables[0].Stake = "" })
	require.ErrorIs(t, err, session.ErrUnknownContent)
	require.Contains(t, err.Error(), `table "mess-hall-table" stake ""`)

	_, err = launchTableSceneEdited(t, 100, func(c *dungeonspec.Compiled) { c.GameTables[0].Payout = "" })
	require.ErrorIs(t, err, session.ErrInvalidWorld)
	require.Contains(t, err.Error(), `table "mess-hall-table" pays "", and only the pot is built`)

	_, err = launchTableSceneEdited(t, 100, func(c *dungeonspec.Compiled) { c.GameTables[0].Seats = nil })
	require.ErrorIs(t, err, session.ErrInvalidWorld)
	require.Contains(t, err.Error(), `table "mess-hall-table"`)
}
