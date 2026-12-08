// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package handplay_test

import (
	"encoding/json"
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/play/tablegame"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay/internal/handplay"
)

// ev is an event as both engines can say it, so they can be compared. The
// seat's button and the table's own seat events are not the hand's.
type ev struct {
	Kind            string
	Seat            core.EntityID
	Faces           []int
	Zone            string
	Index, From, To int
	Amount          int
}

func fromTablegame(ms []tablegame.Milestone) []ev {
	var out []ev
	for _, m := range ms {
		switch m.Kind {
		case tablegame.ButtonMoved, tablegame.SeatTaken, tablegame.SeatLeft:
			continue
		}
		e := ev{Kind: string(m.Kind), Seat: m.Seat, Zone: string(m.Zone), Index: m.Index, From: m.From, To: m.To, Amount: m.Amount}
		if len(m.Faces) > 0 {
			e.Faces = slices.Clone(m.Faces)
		}
		if e.Zone == string(tablegame.ZoneRolled) {
			e.Zone = "cup" // the faces showing from a roll are the cup's
		}
		out = append(out, e)
	}
	return out
}

func fromHandplay(es []handplay.Event) []ev {
	var out []ev
	for _, h := range es {
		e := ev{Kind: string(h.Kind), Seat: h.Seat, Zone: h.Zone, Index: h.Index, From: h.From, To: h.To, Amount: h.Amount}
		if len(h.Faces) > 0 {
			e.Faces = slices.Clone(h.Faces)
		}
		out = append(out, e)
	}
	return out
}

// pair plays one scripted hand through play/tablegame and through handplay and
// requires the two to say the same thing after every verb.
type pair struct {
	t     *testing.T
	seats []core.EntityID
	tg    *tablegame.Table
	hp    *handplay.Table
	now   time.Time
	stake int
}

func newPair(t *testing.T, stake int) *pair {
	t.Helper()
	tg, err := tablegame.New(&tablegame.NewInput{Rules: tablegame.Rules{
		Dice: 5, Sides: 6, KeepAtLeast: 1, FaceScores: []int{1, 2, 0, 4, 5, 6}, Low: true,
	}})
	require.NoError(t, err)
	p := &pair{t: t, seats: []core.EntityID{alice, bram, cora}, tg: tg, hp: newTable(t), now: t0, stake: stake}
	for _, s := range p.seats {
		_, err := tg.Sit(&tablegame.SitInput{Seat: s})
		require.NoError(t, err)
	}
	return p
}

func (p *pair) same(want []tablegame.Milestone, got []handplay.Event) []ev {
	p.t.Helper()
	w, g := fromTablegame(want), fromHandplay(got)
	require.Equal(p.t, w, g)
	return g
}

// open opens a hand for the seats in, in the order the button gives, and
// returns that order.
func (p *pair) open() []core.EntityID {
	p.t.Helper()
	button, err := p.tg.Button()
	require.NoError(p.t, err)
	start := slices.Index(p.seats, button)
	var order []core.EntityID
	for k := range p.seats {
		order = append(order, p.seats[(start+k)%len(p.seats)])
	}
	res, err := p.tg.OpenHand(&tablegame.OpenHandInput{Stake: p.stake, In: p.seats})
	require.NoError(p.t, err)
	require.Equal(p.t, order[0], res.First)

	p.same(res.Milestones, opened(p.t, p.hp, p.stake, order...))
	return order
}

func (p *pair) roll(seat core.EntityID, faces ...int) {
	p.t.Helper()
	want, err := p.tg.Roll(&tablegame.RollInput{Seat: seat, Faces: faces})
	require.NoError(p.t, err)
	out, err := p.hp.Move(&handplay.MoveInput{Player: seat, Move: "roll", Faces: faces, At: p.now})
	require.NoError(p.t, err)
	p.same(want.Milestones, out.Events)
}

func (p *pair) keep(seat core.EntityID, picks ...int) {
	p.t.Helper()
	want, err := p.tg.Keep(&tablegame.KeepInput{Seat: seat, Picks: picks})
	require.NoError(p.t, err)
	// the cup is lifted once its beat is over; the dice game has no event for it.
	p.now = p.now.Add(3 * time.Second)
	shown, err := p.hp.Move(&handplay.MoveInput{Player: seat, Move: "show", At: p.now})
	require.NoError(p.t, err)
	require.Empty(p.t, shown.Events, "a show is not an event of the dice game")
	out, err := p.hp.Move(&handplay.MoveInput{Player: seat, Move: "keep", Picks: picks, At: p.now})
	require.NoError(p.t, err)
	p.same(want.Milestones, out.Events)
}

// palm sets one die of the cup in both: the table's SetFace and the game's move.
func (p *pair) palm(seat core.EntityID, index, face int) {
	p.t.Helper()
	want, err := p.tg.SetFace(&tablegame.SetFaceInput{Seat: seat, Zone: tablegame.ZoneRolled, Index: index, Face: face})
	require.NoError(p.t, err)
	out, err := p.hp.Move(&handplay.MoveInput{Player: seat, Move: "palm", Index: index, Face: face, At: p.now})
	require.NoError(p.t, err)
	ans, err := p.hp.Answer(&handplay.AnswerInput{Player: seat, Key: "sleight-of-hand", Total: 12})
	require.NoError(p.t, err)
	require.Empty(p.t, ans.Events, "an answer is not an event of the dice game")
	p.same(want.Milestones, out.Events)
}

func (p *pair) fold(seat core.EntityID) {
	p.t.Helper()
	want, err := p.tg.Fold(&tablegame.FoldInput{Seat: seat})
	require.NoError(p.t, err)
	out, err := p.hp.Fold(&handplay.FoldInput{Player: seat})
	require.NoError(p.t, err)
	p.same(want.Milestones, out.Events)
}

// settle settles both and requires the same winners, the same shares, the same
// carry and the same result for each seat: what it kept, whether it was done and
// its total.
func (p *pair) settle() {
	p.t.Helper()
	hand, err := p.hp.Hand()
	require.NoError(p.t, err)
	want, err := p.tg.Settle(&tablegame.SettleInput{})
	require.NoError(p.t, err)
	require.Len(p.t, hand.Seats, len(want.Results))
	for i, r := range want.Results {
		got := hand.Seats[i]
		require.Equal(p.t, r.Seat, got.Seat)
		require.Equal(p.t, r.Kept, got.Kept)
		require.Equal(p.t, r.Done, got.Done)
		require.Equal(p.t, r.Total, got.Total)
	}
	out, err := p.hp.Settle(&handplay.SettleInput{})
	require.NoError(p.t, err)
	p.same(want.Milestones, out.Events)
	require.Equal(p.t, want.Winners, out.Winners)
	require.Equal(p.t, want.Carry, out.Carry)
	require.Len(p.t, out.Shares, len(want.Payouts))
	for i, pay := range want.Payouts {
		require.Equal(p.t, pay.Seat, out.Shares[i].Player)
		require.Equal(p.t, pay.Amount, out.Shares[i].Amount)
	}
}

// callOff calls the hand off in both: the same events, the same stakes returned
// to the same seats and the same carry.
func (p *pair) callOff() {
	p.t.Helper()
	want, err := p.tg.CallOff(&tablegame.CallOffInput{})
	require.NoError(p.t, err)
	out, err := p.hp.CallOff(&handplay.CallOffInput{Stake: p.stake})
	require.NoError(p.t, err)
	p.same(want.Milestones, out.Events)
	require.Equal(p.t, want.Carry, out.Carry)
	require.Len(p.t, out.Returns, len(want.Returns))
	for i, r := range want.Returns {
		require.Equal(p.t, r.Seat, out.Returns[i].Seat)
		require.Equal(p.t, r.Amount, out.Returns[i].Amount)
	}
}

// award takes coins out of the pot in both.
func (p *pair) award(amount int) {
	p.t.Helper()
	want, err := p.tg.TakeFromPot(&tablegame.TakeFromPotInput{Amount: amount})
	require.NoError(p.t, err)
	out, err := p.hp.TakeFromPot(&handplay.TakeFromPotInput{Amount: amount})
	require.NoError(p.t, err)
	p.same(want.Milestones, out.Events)
}

// fine puts coins into the pot in both.
func (p *pair) fine(amount int) {
	p.t.Helper()
	want, err := p.tg.AddToPot(&tablegame.AddToPotInput{Amount: amount})
	require.NoError(p.t, err)
	out, err := p.hp.AddToPot(&handplay.AddToPotInput{Amount: amount})
	require.NoError(p.t, err)
	p.same(want.Milestones, out.Events)
}

// tooMuch asks both for more than the pot holds: both refuse, and handplay
// changes nothing.
func (p *pair) tooMuch() {
	p.t.Helper()
	held, err := p.tg.Hand()
	require.NoError(p.t, err)
	before := p.hp.ToData()
	_, err = p.tg.TakeFromPot(&tablegame.TakeFromPotInput{Amount: held.Pot + 1})
	require.ErrorIs(p.t, err, tablegame.ErrBadAmount)
	_, err = p.hp.TakeFromPot(&handplay.TakeFromPotInput{Amount: held.Pot + 1})
	require.ErrorIs(p.t, err, handplay.ErrBadAmount)
	require.Equal(p.t, before, p.hp.ToData())
}

// watch has a seat watch in handplay; the dice game has no such event.
func (p *pair) watch(seat core.EntityID) {
	p.t.Helper()
	out, err := p.hp.Move(&handplay.MoveInput{Player: seat, Move: "watch", At: p.now})
	require.NoError(p.t, err)
	require.Empty(p.t, out.Events)
	ans, err := p.hp.Answer(&handplay.AnswerInput{Player: seat, Key: "perception", Total: 9})
	require.NoError(p.t, err)
	require.Empty(p.t, ans.Events)
}

// reload saves handplay to JSON and loads it again, so the next verb runs on a
// table that has been through its data.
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

// view requires the two to show the same hand.
func (p *pair) view() {
	p.t.Helper()
	want, err := p.tg.Hand()
	require.NoError(p.t, err)
	got, err := p.hp.Hand()
	require.NoError(p.t, err)
	require.Equal(p.t, want.Pot, got.Pot)
	require.Equal(p.t, want.Active, got.Active)
	require.Equal(p.t, want.Ready, got.Ready)
	require.Len(p.t, got.Seats, len(want.Seats))
	for i, s := range want.Seats {
		g := got.Seats[i]
		require.Equal(p.t, s.Seat, g.Seat)
		require.Equal(p.t, s.Kept, g.Kept)
		require.Equal(p.t, s.Done, g.Done)
		require.Equal(p.t, s.Total, g.Total)
		if len(s.Rolled) == 0 {
			require.Empty(p.t, g.Rolled)
		} else {
			require.Equal(p.t, s.Rolled, g.Rolled)
		}
	}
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

func TestEventsMatchTablegameForTheSameHand(t *testing.T) {
	p := newPair(t, 5)
	handTie(p)          // 15 split two ways: 7 and 7, carry 1
	handCarryAndFold(p) // 16 to one seat, the carry joined
	handTieAgain(p)     // 15 again, split two ways, carry 1
}

func TestOneSeatLeftWinsTheWholePot(t *testing.T) {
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
}

func TestEveryoneFoldsVoidsTheHand(t *testing.T) {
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
}

func TestAFoldWhenTheHandIsReadyMakesNoSecondReady(t *testing.T) {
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
}

func TestACalledOffHandMatchesTablegame(t *testing.T) {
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
}

func TestFoldsWhileDiceAreDownMatchTablegameUntilTheHandIsReady(t *testing.T) {
	p := newPair(t, 5)
	p.open()
	p.roll(alice, 1, 4, 4, 5, 1)
	p.view()
	p.fold(bram)
	p.fold(cora) // one seat is left holding a cup: a ready hand shows nothing rolled
	p.view()
	p.settle()
}
