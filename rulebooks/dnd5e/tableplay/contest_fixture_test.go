// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/play/game"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/currency"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// THE CONTEST FIXTURE. The table must not learn the contest, so every name and
// number here is a PLACEHOLDER OF OURS, written the way an author would write
// the game: the pot is called "kitty" so nothing reads a name the table knows,
// the first bar is 12, each round raises it by 1, the move is "drink", and the
// status a failed save asks for is "tipsy". None of it is the operator's.
const (
	contestPot    = "kitty"  // (placeholder) the shared score the stakes land in
	contestBar    = "dc"     // (placeholder) the shared score a drink's save is judged against
	contestDrinks = "drinks" // (placeholder) a seat's last save, per hand
	contestMove   = "drink"  // (placeholder)
	contestStatus = "tipsy"  // (placeholder) a status the site would declare
	contestBarAt  = 12       // (placeholder) the bar of the first round
)

// contestAskRequest is the drink's ask as an author writes it: a saving throw of
// a constitution (placeholder), the rulebook's own shape for the body.
func contestAskRequest() *game.Request {
	return &game.Request{Kind: tableplay.KindSavingThrow, Body: []byte(`{"ability":"constitution"}`)}
}

// contestRules is the contest as an author writes it: a stake into the pot,
// rounds of one move that asks a constitution save against the bar, the bar
// rising each round, a failed save putting the seat out, the last one in taking
// the pot. Every call returns a fresh copy.
func contestRules() *tableplay.GameRules {
	return &tableplay.GameRules{
		Play: game.Definition{
			ID:   "drinking-contest",
			Name: "The drinking contest (placeholder)",
			Steps: []game.Step{
				{Word: game.StepOpen, Cost: "stake", Into: contestPot},
				{
					Word:  game.StepRepeat,
					Until: []game.Test{{Kind: game.TestPlayersLeft, N: 1}},
					Raise: []game.Raise{{Score: contestBar, Amount: 1}},
					Steps: []game.Step{{Word: game.StepRound, Moves: []string{contestMove}}},
				},
				{Word: game.StepSettle, From: contestPot},
			},
			Moves: []game.Move{
				{Name: contestMove, OnTurn: true, Ask: contestAskRequest(), Sets: contestDrinks, OutBelow: contestBar},
			},
			Scores: []game.Score{
				{Name: contestPot},
				{Name: contestBar, PerHand: true, Start: contestBarAt},
				{Name: contestDrinks, PerPlayer: true, PerHand: true},
			},
			Winner: game.WinHighest,
			Tie:    game.TieSplit,
		},
	}
}

// contestSettings is a table that plays the contest: a stake of 20 copper
// (placeholder) and two guards with 300 copper purses (placeholder).
func contestSettings() tableplay.Settings {
	return tableplay.Settings{
		ID:   "contest-table",
		Name: "The contest table (placeholder)",
		Game: tableplay.Game{
			ID:       "drinking-contest",
			Name:     "The drinking contest (placeholder)",
			Authored: contestRules(),
		},
		Stake: currency.FromSilver(2),
		Seats: []tableplay.GuardSeat{
			{Member: "guard-a", Purse: currency.FromGold(3)},
			{Member: "guard-b", Purse: currency.FromGold(3)},
		},
	}
}

// contestAlice is a contest table with alice seated and the button hers, so the
// first go in a hand is a player's (the guards' goes are a later step's).
func contestAlice(t *testing.T) tableplay.SittingData {
	t.Helper()
	data := newTable(t, contestSettings(), "alice")
	data.Button = "alice"
	return data
}

// contestPlayers is a contest of two players, alice and bram, with the button
// alice's. The guards' purses are empty (placeholder), so neither is dealt in:
// these tables are played by players alone, and a guard's go is another test's.
func contestPlayers(t *testing.T, mut func(*tableplay.Settings)) (tableplay.SittingData, *testDoor) {
	t.Helper()
	settings := contestSettings()
	for i := range settings.Seats {
		settings.Seats[i].Purse = currency.Money{}
	}
	if mut != nil {
		mut(&settings)
	}
	data := newTable(t, settings, "alice", "bram")
	data.Button = "alice"
	door := doorFor(data, map[string]int{"alice": 100, "bram": 100})
	dealt, err := tableplay.Deal(ctx(), &tableplay.DealInput{Data: data, Member: "alice", Roller: newRoller(t), Host: tableplay.HostOf(nil, door, nil)})
	require.NoError(t, err)
	door.with(dealt.Wallets)
	return dealt.Data, door
}

// workingMarker is in every working a saveChecker writes and nowhere else: a
// sheet's modifier, which no seat but the saver may read.
const workingMarker = "sheet-modifier-secret (placeholder)"

// saveChecker is a Checker that answers a seat's saves from a script, and
// records what it was asked. A skill roll, a worsen or a passive is a failure:
// a contest asks none of them.
type saveChecker struct {
	t      *testing.T
	totals map[string][]int // member -> totals, in order
	asks   []tableplay.SaveAsk
	// working makes every save carry a working (a calculation the Checker wrote,
	// with a marker only a working holds); off, a save is a bare total.
	working bool
	log     *[]string // when set, every save is noted here as "save:<member>"
}

func newSaveChecker(t *testing.T, totals map[string][]int) *saveChecker {
	return &saveChecker{t: t, totals: totals}
}

var _ tableplay.Checker = (*saveChecker)(nil)

func (c *saveChecker) RollSave(_ context.Context, in *tableplay.SaveAsk) (*tableplay.Score, error) {
	c.asks = append(c.asks, *in)
	if c.log != nil {
		*c.log = append(*c.log, "save:"+in.Member)
	}
	if len(c.totals[in.Member]) == 0 {
		c.t.Fatalf("unscripted RollSave for %s", in.Member)
	}
	total := c.totals[in.Member][0]
	c.totals[in.Member] = c.totals[in.Member][1:]
	if !c.working {
		return &tableplay.Score{Total: total}, nil
	}
	raw, _ := json.Marshal(map[string]any{"member": in.Member, "ability": in.Ability, "total": total, "modifier": workingMarker})

	return &tableplay.Score{Total: total, Roll: raw}, nil
}

func (c *saveChecker) RollSkill(context.Context, *tableplay.SkillAsk) (*tableplay.Score, error) {
	c.t.Fatalf("a contest rolls no skill")
	return nil, nil
}

func (c *saveChecker) Worsen(context.Context, *tableplay.WorsenAsk) (*tableplay.Score, error) {
	c.t.Fatalf("a contest worsens no roll")
	return nil, nil
}

func (c *saveChecker) Passive(context.Context, string) (int, error) {
	c.t.Fatalf("a contest reads no passive")
	return 0, nil
}

// drinkBy is a player's Play of the contest's move with the saves scripted.
func drinkBy(t *testing.T, data tableplay.SittingData, member string, totals ...int) (*tableplay.PlayOutput, *saveChecker, error) {
	t.Helper()
	checker := newSaveChecker(t, map[string][]int{member: totals})
	out, err := tableplay.Play(ctx(), &tableplay.PlayInput{
		Data: data, Member: member, Move: contestMove, Host: tableplay.HostOf(checker, openDoor(), nil),
	})
	return out, checker, err
}
