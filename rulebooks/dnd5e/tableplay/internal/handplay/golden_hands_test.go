// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package handplay_test

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay/internal/handplay"
)

// golden_hands_test.go is the last witness that the hand engine plays the game the dice
// table (the old dice-table package, deleted in S24e, rpg-project#1682) played. Until then
// parity_test.go played each of the scripted hands below through both and required every
// event, the pot, the shares, the carry and every seat's view to match after each verb.
// The goldens in testdata/hands.golden.json are handplay's side of that run, recorded
// from main while the parity test still passed (UPDATE_HANDS_GOLDEN=1): so the old
// package's answers, which the engine was proven equal to, outlive it. The tests replay
// the same scripts and match the golden byte for byte.

const handsGolden = "testdata/hands.golden.json"

// ev is an event as the golden says it. The seat's button and the table's own seat events
// are not the hand's.
type ev struct {
	Kind            string
	Seat            core.EntityID
	Faces           []int
	Zone            string
	Index, From, To int
	Amount          int
}

func eventsOf(es []handplay.Event) []ev {
	out := []ev{}
	for _, h := range es {
		e := ev{Kind: string(h.Kind), Seat: h.Seat, Zone: h.Zone, Index: h.Index, From: h.From, To: h.To, Amount: h.Amount}
		if len(h.Faces) > 0 {
			e.Faces = slices.Clone(h.Faces)
		}
		out = append(out, e)
	}

	return out
}

// pair plays one scripted hand through handplay and records what it says after every verb.
type pair struct {
	t     *testing.T
	seats []core.EntityID
	hp    *handplay.Table
	now   time.Time
	stake int
	hands int // hands opened: the button moves one seat on at each
	log   []any
}

func newPair(t *testing.T, stake int) *pair {
	t.Helper()

	return &pair{t: t, seats: []core.EntityID{alice, bram, cora}, hp: newTable(t), now: t0, stake: stake}
}

func (p *pair) record(verb string, parts ...any) {
	p.log = append(p.log, map[string]any{"verb": verb, "said": parts})
}

// open opens a hand for the seats in, in the order the button gives, and returns that order.
func (p *pair) open() []core.EntityID {
	p.t.Helper()
	start := p.hands % len(p.seats)
	p.hands++
	var order []core.EntityID
	for k := range p.seats {
		order = append(order, p.seats[(start+k)%len(p.seats)])
	}
	events := opened(p.t, p.hp, p.stake, order...)
	p.record("open", order, eventsOf(events))

	return order
}

func (p *pair) roll(seat core.EntityID, faces ...int) {
	p.t.Helper()
	out, err := p.hp.Move(&handplay.MoveInput{Player: seat, Move: "roll", Faces: faces, At: p.now})
	require.NoError(p.t, err)
	p.record("roll", seat, faces, eventsOf(out.Events))
}

func (p *pair) keep(seat core.EntityID, picks ...int) {
	p.t.Helper()
	// the cup is lifted once its beat is over; the dice game has no event for it.
	p.now = p.now.Add(3 * time.Second)
	shown, err := p.hp.Move(&handplay.MoveInput{Player: seat, Move: "show", At: p.now})
	require.NoError(p.t, err)
	require.Empty(p.t, shown.Events, "a show is not an event of the dice game")
	out, err := p.hp.Move(&handplay.MoveInput{Player: seat, Move: "keep", Picks: picks, At: p.now})
	require.NoError(p.t, err)
	p.record("keep", seat, picks, eventsOf(out.Events))
}

// palm sets one die of the cup: the game's move.
func (p *pair) palm(seat core.EntityID, index, face int) {
	p.t.Helper()
	out, err := p.hp.Move(&handplay.MoveInput{Player: seat, Move: "palm", Index: index, Face: face, At: p.now})
	require.NoError(p.t, err)
	ans, err := p.hp.Answer(&handplay.AnswerInput{Player: seat, Key: "sleight-of-hand", Total: 12})
	require.NoError(p.t, err)
	require.Empty(p.t, ans.Events, "an answer is not an event of the dice game")
	p.record("palm", seat, index, face, eventsOf(out.Events))
}

func (p *pair) fold(seat core.EntityID) {
	p.t.Helper()
	out, err := p.hp.Fold(&handplay.FoldInput{Player: seat})
	require.NoError(p.t, err)
	p.record("fold", seat, eventsOf(out.Events))
}

// settle settles and records the seats' results, the events, the winners, the shares and the carry.
func (p *pair) settle() {
	p.t.Helper()
	hand, err := p.hp.Hand()
	require.NoError(p.t, err)
	out, err := p.hp.Settle(&handplay.SettleInput{})
	require.NoError(p.t, err)
	p.record("settle", hand.Seats, eventsOf(out.Events), out.Winners, out.Shares, out.Carry)
}

// callOff calls the hand off: the events, the stakes returned and the carry.
func (p *pair) callOff() {
	p.t.Helper()
	out, err := p.hp.CallOff(&handplay.CallOffInput{Stake: p.stake})
	require.NoError(p.t, err)
	p.record("call off", eventsOf(out.Events), out.Carry, out.Returns)
}

// award takes coins out of the pot.
func (p *pair) award(amount int) {
	p.t.Helper()
	out, err := p.hp.TakeFromPot(&handplay.TakeFromPotInput{Amount: amount})
	require.NoError(p.t, err)
	p.record("award", amount, eventsOf(out.Events))
}

// fine puts coins into the pot.
func (p *pair) fine(amount int) {
	p.t.Helper()
	out, err := p.hp.AddToPot(&handplay.AddToPotInput{Amount: amount})
	require.NoError(p.t, err)
	p.record("fine", amount, eventsOf(out.Events))
}

// tooMuch asks for more than the pot holds: refused, and nothing changes.
func (p *pair) tooMuch() {
	p.t.Helper()
	held, err := p.hp.Hand()
	require.NoError(p.t, err)
	before := p.hp.ToData()
	_, err = p.hp.TakeFromPot(&handplay.TakeFromPotInput{Amount: held.Pot + 1})
	require.ErrorIs(p.t, err, handplay.ErrBadAmount)
	require.Equal(p.t, before, p.hp.ToData())
	p.record("too much", held.Pot+1)
}

// watch has a seat watch; the dice game has no such event.
func (p *pair) watch(seat core.EntityID) {
	p.t.Helper()
	out, err := p.hp.Move(&handplay.MoveInput{Player: seat, Move: "watch", At: p.now})
	require.NoError(p.t, err)
	require.Empty(p.t, out.Events)
	ans, err := p.hp.Answer(&handplay.AnswerInput{Player: seat, Key: "perception", Total: 9})
	require.NoError(p.t, err)
	require.Empty(p.t, ans.Events)
	p.record("watch", seat)
}

// reload saves handplay to JSON and loads it again, so the next verb runs on a table
// that has been through its data.
func (p *pair) reload() {
	p.t.Helper()
	raw, err := json.Marshal(p.hp.ToData())
	require.NoError(p.t, err)
	var d handplay.Data
	require.NoError(p.t, json.Unmarshal(raw, &d))
	hp, err := handplay.Load(d, ladysFavor())
	require.NoError(p.t, err)
	p.hp = hp
}

// view records the hand as it shows.
func (p *pair) view() {
	p.t.Helper()
	got, err := p.hp.Hand()
	require.NoError(p.t, err)
	p.record("view", got)
}

// finish checks the recording against the golden for the test, or records it.
func (p *pair) finish() {
	p.t.Helper()
	raw, err := json.MarshalIndent(p.log, "", " ")
	require.NoError(p.t, err)
	all := map[string]json.RawMessage{}
	if held, err := os.ReadFile(handsGolden); err == nil {
		require.NoError(p.t, json.Unmarshal(held, &all))
	}
	if os.Getenv("UPDATE_HANDS_GOLDEN") != "" {
		all[p.t.Name()] = raw
		out, err := json.MarshalIndent(all, "", " ")
		require.NoError(p.t, err)
		require.NoError(p.t, os.WriteFile(handsGolden, append(out, '\n'), 0o644))

		return
	}
	want, ok := all[p.t.Name()]
	require.True(p.t, ok, "positive first: the golden holds this hand; run once with UPDATE_HANDS_GOLDEN=1 on main")
	require.NotEmpty(p.t, p.log)
	var wantIndented, gotIndented any
	require.NoError(p.t, json.Unmarshal(want, &wantIndented))
	require.NoError(p.t, json.Unmarshal(raw, &gotIndented))
	require.Equal(p.t, wantIndented, gotIndented)
}

// handTie is a tie on an odd pot, played with two rolls, a palm and picks out
// of order; the carry is 1.
func handTie(p *pair) {
	p.t.Helper()
	order := p.open()
	require.Equal(p.t, alice, order[0])
	p.view()

	// alice keeps one roll's worth of threes: five of them, in one go.
	p.roll(alice, 3, 3, 3, 3, 3)
	p.view()
	p.keep(alice, 4, 2, 0, 1, 3)

	// bram turns a five into a three in his cup, and keeps them all.
	p.roll(bram, 5, 3, 3, 3, 3)
	p.view()
	p.palm(bram, 0, 3)
	p.view()
	p.keep(bram, 0, 1, 2, 3, 4)

	// cora takes her dice in four goes, picking out of order, and ends high.
	p.roll(cora, 1, 2, 4, 5, 6)
	p.keep(cora, 4, 0) // sixes then ones
	p.roll(cora, 6, 5, 4)
	p.keep(cora, 2)
	p.roll(cora, 3, 1)
	p.view()
	p.keep(cora, 1, 0)
	p.view()
	p.settle()
}

// handCarryAndFold carries the odd coin into the pot, folds the seat whose go
// it is, and has the one who played low take it all.
func handCarryAndFold(p *pair) {
	p.t.Helper()
	order := p.open()
	require.Equal(p.t, bram, order[0], "the button moved")

	p.roll(bram, 3, 3, 3, 3, 3)
	p.keep(bram, 0, 1, 2, 3, 4)
	p.fold(cora) // the active seat folds: the turn passes to alice
	p.view()
	p.roll(alice, 6, 6, 6, 6, 6)
	p.keep(alice, 0, 1, 2, 3, 4)
	p.view()
	p.settle()
}

// handTieAgain is a tie of two against a third on a fresh odd pot, with the
// third seat folding out of turn before it plays.
func handTieAgain(p *pair) {
	p.t.Helper()
	order := p.open()
	require.Equal(p.t, cora, order[0])

	p.roll(cora, 3, 3, 3, 3, 3)
	p.keep(cora, 0, 1, 2, 3, 4)
	p.roll(alice, 3, 3, 3, 3, 3)
	p.keep(alice, 0, 1, 2, 3, 4)
	p.roll(bram, 2, 2, 2, 2, 2)
	p.keep(bram, 0, 1, 2, 3, 4)
	p.view()
	p.settle()
}

func TestGoldenAThreeHandSitting(t *testing.T) {
	p := newPair(t, 5)
	handTie(p)          // 15 split two ways: 7 and 7, carry 1
	handCarryAndFold(p) // 16 to one seat, the carry joined
	handTieAgain(p)     // 15 again, split two ways, carry 1
	p.finish()
}

func TestGoldenOneSeatLeftWinsTheWholePot(t *testing.T) {
	p := newPair(t, 5)
	order := p.open()
	require.Equal(t, alice, order[0])

	p.roll(alice, 1, 2, 4, 5, 6)
	p.keep(alice, 0)
	p.fold(bram) // not the seat to act: nothing starts
	p.view()
	p.fold(alice) // the seat to act folds with a die kept: cora is the one seat left, and she has not played
	p.view()
	p.settle()

	// the hand after it, button moved: the seat to act folds and the next one folds after it.
	order = p.open()
	require.Equal(t, bram, order[0])
	p.fold(bram)
	p.fold(cora)
	p.view()
	p.settle()
	p.finish()
}

func TestGoldenEveryoneFoldsVoidsTheHand(t *testing.T) {
	p := newPair(t, 5)
	p.open()
	p.fold(bram) // not the seat to act
	p.fold(alice)
	p.view()
	p.fold(cora) // the last one: the hand is void and the pot is carried

	// the pot of the void hand joins the next one: 15 carried onto 15.
	order := p.open()
	require.Equal(t, bram, order[0])
	got, err := p.hp.Hand()
	require.NoError(t, err)
	require.Equal(t, 30, got.Pot)
	p.roll(bram, 3, 3, 3, 3, 3)
	p.keep(bram, 0, 1, 2, 3, 4)
	p.roll(cora, 3, 3, 3, 3, 3)
	p.keep(cora, 0, 1, 2, 3, 4)
	p.roll(alice, 3, 3, 3, 3, 3)
	p.keep(alice, 0, 1, 2, 3, 4)
	p.settle() // a three-way tie: 10 each
	p.finish()
}

func TestGoldenAFoldWhenTheHandIsReadyMakesNoSecondReady(t *testing.T) {
	p := newPair(t, 5)
	p.open()
	for _, seat := range []core.EntityID{alice, bram, cora} {
		p.roll(seat, 3, 3, 3, 3, 3)
		p.keep(seat, 0, 1, 2, 3, 4)
	}
	p.view()
	p.fold(bram) // the hand is ready: the fold is only a fold, and a tie is left
	p.view()
	p.settle()
	p.finish()
}

func TestGoldenACalledOffHand(t *testing.T) {
	p := newPair(t, 5)
	p.open()
	p.roll(alice, 1, 2, 3, 4, 5)
	p.keep(alice, 0, 1)
	p.fold(cora) // a folded seat is returned its stake
	p.fine(4)    // 19: three stakes returned, four carried
	p.view()
	p.callOff()

	// the carry joins the next hand, which settles as any other.
	order := p.open()
	require.Equal(t, bram, order[0])
	p.award(6)
	p.fine(1)
	p.tooMuch()
	p.roll(bram, 3, 3, 3, 3, 3)
	p.keep(bram, 0, 1, 2, 3, 4)
	p.roll(cora, 3, 3, 3, 3, 3)
	p.keep(cora, 0, 1, 2, 3, 4)
	p.roll(alice, 6, 6, 6, 6, 6)
	p.keep(alice, 0, 1, 2, 3, 4)
	p.settle()

	// a pot too short for the stakes, and a hand called off when it is ready.
	p.open()
	p.award(12)
	p.view()
	p.callOff()
	for _, seat := range p.open() {
		p.roll(seat, 3, 3, 3, 3, 3)
		p.keep(seat, 0, 1, 2, 3, 4)
	}
	p.callOff()
	p.finish()
}

func TestGoldenFoldsWhileDiceAreDownUntilTheHandIsReady(t *testing.T) {
	p := newPair(t, 5)
	p.open()
	p.roll(alice, 1, 4, 4, 5, 1)
	p.view()
	p.fold(bram)
	p.fold(cora) // one seat is left holding a cup: a ready hand shows nothing rolled
	p.view()
	p.settle()
	p.finish()
}

// finishSeed checks the hash of the seed's whole recording against the golden for the seed.
func (p *pair) finishSeed(seed uint64) {
	p.t.Helper()
	raw, err := json.Marshal(p.log)
	require.NoError(p.t, err)
	sum := fmt.Sprintf("%x", sha256.Sum256(raw))
	key := fmt.Sprintf("seed %03d", seed)
	all := map[string]string{}
	if held, err := os.ReadFile(seedsGolden); err == nil {
		require.NoError(p.t, json.Unmarshal(held, &all))
	}
	if os.Getenv("UPDATE_HANDS_GOLDEN") != "" {
		seedsRecorded[key] = sum

		return
	}
	require.Equal(p.t, all[key], sum, "%s: positive first: the golden holds it, and handplay says what main's did", key)
}

const seedsGolden = "testdata/seeded-hands.golden.json"

// seedsRecorded is what a recording run collects, written once the seeds are played.
var seedsRecorded = map[string]string{}

func TestMain(m *testing.M) {
	code := m.Run()
	if os.Getenv("UPDATE_HANDS_GOLDEN") != "" && len(seedsRecorded) > 0 {
		raw, _ := json.MarshalIndent(seedsRecorded, "", " ")
		_ = os.WriteFile(seedsGolden, append(raw, '\n'), 0o644)
	}
	os.Exit(code)
}
