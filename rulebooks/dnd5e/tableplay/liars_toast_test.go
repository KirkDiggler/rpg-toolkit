// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/play/game"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// The second built-in game, as the first is, is a PLACEHOLDER OF OURS: its word,
// its two moves and every number in it.
const (
	toastWord  = "liars-toast" // (placeholder)
	toastDrink = "drink"       // (placeholder)
	toastBluff = "bluff"       // (placeholder)
)

// toastJSON is liar's toast written in keys: the contest, but on his go a seat
// CHOOSES between a drink (a Constitution save) and a bluff (a Charisma save), the
// bluff once a hand. Every name and number is a placeholder of ours.
const toastJSON = `{
  "scores": {
    "kitty": {"shared": true},
    "dc": {"perHand": true, "start": 12},
    "drinks": {"perPlayer": true, "perHand": true}},
  "steps": [
    {"open": {"cost": "stake", "into": "kitty"}},
    {"repeat": {"until": [{"playersLeft": 1}], "raise": {"dc": 1},
      "steps": [{"round": {"moves": ["drink", "bluff"]}}]}},
    {"settle": {"from": "kitty"}}],
  "moves": {
    "drink": {"onYourTurn": true, "asks": {"save": "constitution"}, "sets": "drinks", "outBelow": "dc"},
    "bluff": {"onYourTurn": true, "oncePerHand": true, "asks": {"save": "charisma"}, "sets": "drinks", "outBelow": "dc"}},
  "on": [
    {"moment": "ask_failed", "move": "drink", "to": "the_player", "give": {"status": "tipsy"}},
    {"moment": "ask_failed", "move": "bluff", "to": "the_player", "give": {"status": "tipsy"}}],
  "winner": {"highest": "total"},
  "tie": "split"
}`

func toastGame(t *testing.T) tableplay.Game {
	t.Helper()
	g, err := tableplay.WrittenGame(&tableplay.WrittenGameInput{ID: toastWord, Name: "Liar's toast (placeholder)", Written: json.RawMessage(toastJSON)})
	require.NoError(t, err)

	return g
}

// toastDeal deals a table of alice and two guards that plays the toast, the button alice's.
func toastDeal(t *testing.T, totals map[string][]int) (*guardDeal, tableplay.SittingData) {
	t.Helper()
	return toastDealWith(t, totals, nil)
}

// toastDealWith is toastDeal with a teller of its own (nil keeps the fixture's, which
// answers nothing); d.told is the teller's record when it is a scriptTeller.
func toastDealWith(t *testing.T, totals map[string][]int, teller *scriptTeller) (*guardDeal, tableplay.SittingData) {
	t.Helper()
	data := guardTable(t, "alice", func(s *tableplay.Settings) { s.Game = toastGame(t) })
	d := newGuardDeal(t, data, totals)
	if teller != nil {
		d.told = teller
	}
	dealt, err := d.deal(t)
	require.NoError(t, err)
	return d, dealt.Data
}

func offeredTo(t *testing.T, data tableplay.SittingData, member string) []string {
	t.Helper()
	view, err := tableplay.ViewFor(data, member, allKinds)
	require.NoError(t, err)
	var names []string
	for _, m := range view.Offered {
		if m.Name == toastDrink || m.Name == toastBluff { // the seat's own moves (sit out and leave are the table's)
			names = append(names, m.Name)
		}
	}
	return names
}

func playToast(t *testing.T, d *guardDeal, data tableplay.SittingData, move string) (*tableplay.PlayOutput, error) {
	t.Helper()
	return tableplay.Play(ctx(), &tableplay.PlayInput{
		Data: data, Member: "alice", Move: move, Host: tableplay.HostOf(d.checker, openDoor(), d.statuses), Teller: d.tellerOf(),
	})
}

func TestTheToastIsBuiltFromTheContestsWordsAndTwoMoves(t *testing.T) {
	g := toastGame(t)
	require.NotNil(t, g.Authored)
	assert.Equal(t, toastWord, g.ID)
	var names []string
	for _, m := range g.Authored.Play.Moves {
		names = append(names, m.Name)
	}
	assert.Equal(t, []string{toastDrink, toastBluff}, names)
	assert.Equal(t, []string{toastDrink, toastBluff}, g.Authored.Play.Steps[1].Steps[0].Moves, "the round lists drink first")
	assert.False(t, g.Authored.Play.Moves[0].OncePerHand)
	assert.True(t, g.Authored.Play.Moves[1].OncePerHand, "bluff is once a hand")
	abilityOf := func(m game.Move) string {
		var b struct {
			Ability string `json:"ability"`
		}
		require.NoError(t, json.Unmarshal(m.Ask.Body, &b))
		return b.Ability
	}
	assert.Equal(t, "constitution", abilityOf(g.Authored.Play.Moves[0]))
	assert.Equal(t, "charisma", abilityOf(g.Authored.Play.Moves[1]))

	// no word the contest does not use, other than OncePerHand and the second move.
	c, err := tableplay.WrittenGame(&tableplay.WrittenGameInput{ID: "drinking-contest", Name: "The drinking contest (placeholder)", Written: json.RawMessage(writtenContestJSON)})
	require.NoError(t, err)
	words := func(r *tableplay.GameRules) []any {
		var out []any
		var walk func(steps []game.Step)
		walk = func(steps []game.Step) {
			for _, s := range steps {
				out = append(out, s.Word, s.Cost, s.Into, s.Until, s.Raise, s.From)
				walk(s.Steps)
			}
		}
		walk(r.Play.Steps)
		for _, m := range r.Play.Moves {
			out = append(out, m.OnTurn, m.Ask.Kind, m.OutBelow != "", m.Sets != "")
		}
		return append(out, r.Play.Winner, r.Play.Tie, len(r.Verbs), len(r.Pieces.Sources))
	}
	toast, contest := words(g.Authored), words(c.Authored)
	assert.Equal(t, len(contest)+4, len(toast), "one more move, and nothing else new")
	assert.Equal(t, contest[:len(contest)-4], toast[:len(contest)-4], "the steps and the first move are the contest's, word for word")
	assert.Equal(t, contest[len(contest)-4:], toast[len(toast)-4:], "and so are its winner, tie and no pieces")
	kinds := map[string]string{}
	for _, e := range g.Authored.Play.On {
		kinds[e.Move] = e.Request.Kind
	}
	assert.Equal(t, map[string]string{toastDrink: tableplay.KindGiveStatus, toastBluff: tableplay.KindGiveStatus}, kinds, "a failed save of either move gives the status")
}

func TestOnHisGoASeatIsOfferedDrinkAndBluffByNameInThatOrder(t *testing.T) {
	_, data := toastDeal(t, map[string][]int{})
	assert.Equal(t, []string{toastDrink, toastBluff}, offeredTo(t, data, "alice"))
}

func TestAfterABluffBluffIsNotOfferedAgainThisHandAndIsOfferedNextHand(t *testing.T) {
	d, data := toastDeal(t, map[string][]int{"alice": {14, 15}, "guard-a": {14, 10}, "guard-b": {13, 9}})
	require.Equal(t, []string{toastDrink, toastBluff}, offeredTo(t, data, "alice"), "positive first: both are offered")

	one, err := playToast(t, d, data, toastBluff)
	require.NoError(t, err)
	assert.Equal(t, []string{toastDrink}, offeredTo(t, one.Data, "alice"), "the next round offers only drink")

	// a bluff twice in a hand is refused by its reason, on a fresh request, rolling nothing.
	asked := len(d.checker.asks)
	_, err = playToast(t, d, one.Data, toastBluff)
	require.ErrorIs(t, err, tableplay.ErrNotOffered)
	assert.Contains(t, err.Error(), toastBluff)
	assert.Len(t, d.checker.asks, asked, "a refusal rolls nothing")

	two, err := playToast(t, d, one.Data, toastDrink)
	require.NoError(t, err)
	view, err := tableplay.ViewOf(two.Data, allKinds)
	require.NoError(t, err)
	require.Nil(t, view.Hand, "the hand is over: alice took the kitty")

	next := two.Data
	next.Button = "alice"
	d.checker.totals = map[string][]int{"alice": {14}, "guard-a": {14}, "guard-b": {14}}
	dealt, err := tableplay.Deal(ctx(), &tableplay.DealInput{
		Data: next, Member: "alice", Roller: newRoller(t), Host: tableplay.HostOf(d.checker, doorFor(next, map[string]int{"alice": 100}), d.statuses), Teller: d.teller,
	})
	require.NoError(t, err)
	assert.Equal(t, []string{toastDrink, toastBluff}, offeredTo(t, dealt.Data, "alice"), "the next hand offers bluff again")
}

func TestABluffAsksACharismaSaveAndADrinkAConstitutionOne(t *testing.T) {
	d, data := toastDeal(t, map[string][]int{"alice": {14, 15}, "guard-a": {14}, "guard-b": {13}})
	_, err := playToast(t, d, data, toastBluff)
	require.NoError(t, err)
	assert.Equal(t, []tableplay.SaveAsk{
		{Member: "alice", Ability: "charisma"},
		{Member: "guard-a", Ability: "constitution"}, // a guard makes the first move the game lists
		{Member: "guard-b", Ability: "constitution"},
	}, d.checker.asks, "one save per move, in the order made")
}
