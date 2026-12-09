// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/core/resources"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// DoorSuite is S7a of rpg-project#1605 (rpg-project#1615): the table asks a
// Door for every coin it takes and every use of a cheat, and is told paid or
// refused. Every refusal test sees the positive first.
type DoorSuite struct{ suite.Suite }

func TestDoorSuite(t *testing.T) { suite.Run(t, new(DoorSuite)) }

func (s *DoorSuite) deal(data tableplay.SittingData, door tableplay.Door, member string) (*tableplay.DealOutput, error) {
	return playedDeal(ctx(), &tableplay.DealInput{
		Data: data, Member: member, Host: tableplay.HostOf(nil, door, nil), Roller: threes{},
	})
}

func (s *DoorSuite) TestAStakeIsAskedOfTheDoorForEverySeat() {
	data := newTable(s.T(), messHall(), "ana")
	door := doorFor(data, map[string]int{"ana": 100})

	out, err := s.deal(data, door, "ana")
	s.Require().NoError(err)

	// every seat is asked CanPay in table order, then paid in the pay wait's
	// order (play order from the button), each with the game's own cost key.
	s.Equal([]string{
		"can guard-a stake coin=20",
		"can guard-b stake coin=20",
		"can ana stake coin=20",
		"pay guard-a stake coin=20",
		"pay guard-b stake coin=20",
		"pay ana stake coin=20",
	}, door.asks())
	for _, c := range door.log {
		s.Equal("stake", c.Key)
		s.False(c.Budget, "a stake has no budget of the game's")
	}
	s.Equal(60, mustView(out.Data).Hand.Pot, "three stakes are in the pot")
	s.Empty(out.Wallets, "a stake is the Door's to take, not a wallet change of the table's")
}

func (s *DoorSuite) TestASeatTheDoorCannotChargeIsNotDealtIn() {
	data := newTable(s.T(), messHall(), "ana", "bo")

	// positive first: everyone is dealt in when the Door says yes.
	all := doorFor(data, map[string]int{"ana": 100, "bo": 100})
	out, err := s.deal(data, all, "ana")
	s.Require().NoError(err)
	s.Equal([]string{"guard-a", "guard-b", "ana", "bo"}, handMembers(mustView(out.Data)))

	// one seat's CanPay is false and it is not dealt in; nothing is asked of its Pay.
	some := doorFor(data, map[string]int{"ana": 100, "bo": 100})
	some.cannot = map[string]bool{"bo": true}
	out, err = s.deal(data, some, "ana")
	s.Require().NoError(err)
	s.Equal([]string{"guard-a", "guard-b", "ana"}, handMembers(mustView(out.Data)))
	s.NotContains(some.asks(), "pay bo stake coin=20")
	s.Equal(60, mustView(out.Data).Hand.Pot)

	// a guard the Door cannot charge sits the hand out the same way.
	guard := doorFor(data, map[string]int{"ana": 100, "bo": 100})
	guard.cannot = map[string]bool{"guard-b": true}
	out, err = s.deal(data, guard, "ana")
	s.Require().NoError(err)
	s.Equal([]string{"guard-a", "ana", "bo"}, handMembers(mustView(out.Data)))

	// the dealer the Door cannot charge: ErrCannotCover on a fresh deal.
	dealer := doorFor(data, map[string]int{"ana": 100, "bo": 100})
	dealer.cannot = map[string]bool{"ana": true}
	before := marshal(s.T(), data)
	out, err = s.deal(data, dealer, "ana")
	s.Require().ErrorIs(err, tableplay.ErrCannotCover)
	s.Nil(out)
	s.Equal(before, marshal(s.T(), data))
	for _, c := range dealer.log {
		s.Equal("can", c.Op, "no coin is asked for when the dealer is out")
	}
}

func (s *DoorSuite) TestARefusedPayAfterCanPayChangesNothing() {
	data := newTable(s.T(), messHall(), "ana")
	before := marshal(s.T(), data)

	// positive first: the same seat pays when the Door says paid.
	paid := doorFor(data, map[string]int{"ana": 100})
	_, err := s.deal(data, paid, "ana")
	s.Require().NoError(err)

	// CanPay yes, Pay refused for guard-b, the second in the pay wait.
	door := doorFor(data, map[string]int{"ana": 100})
	door.provisional = true
	door.refuse = map[string]string{"guard-b": "the till is shut"}
	out, err := playedDeal(ctx(), &tableplay.DealInput{
		Data: data, Member: "ana", Host: tableplay.HostOf(nil, door, nil), Roller: newRoller(s.T()), // no die is rolled
	})
	s.Require().ErrorIs(err, tableplay.ErrCannotPay)
	s.Contains(err.Error(), "the till is shut", "the host's reason, in words")
	s.Nil(out)
	s.Equal(before, marshal(s.T(), data), "the sitting is byte-identical")

	// the Pays before the refusal were asked (guard-a was first in the pay wait),
	// ana never was; and a Pay is provisional, so the host drops them with the verb.
	var pays []string
	for _, c := range door.log {
		if c.Op == "pay" {
			pays = append(pays, c.Member)
		}
	}
	s.Equal([]string{"guard-a", "guard-b"}, pays)
	door.discard()
	s.Equal(300, door.purses["guard-a"], "nobody's coin changed")
	s.Equal(300, door.purses["guard-b"])
	s.Equal(100, door.wallets["ana"])
}

type failingTeller struct {
	at  tableplay.Moment
	err error
}

func (f failingTeller) Tell(_ context.Context, in *tableplay.Telling) (*tableplay.Told, error) {
	if in.Moment == f.at {
		return nil, f.err
	}
	return &tableplay.Told{}, nil
}

type failingChecker struct{ err error }

func (f failingChecker) RollSkill(context.Context, *tableplay.SkillAsk) (*tableplay.Score, error) {
	return nil, f.err
}

func (f failingChecker) Worsen(context.Context, *tableplay.WorsenAsk) (*tableplay.Score, error) {
	return nil, f.err
}

func (f failingChecker) Passive(context.Context, string) (int, error) { return 5, nil }

// A verb that fails for ANY reason once the stakes were taken leaves nobody's
// coin changed and the table unchanged: a Pay is provisional until the verb
// returns, and the host drops it with the error.
func (s *DoorSuite) TestAVerbThatFailsAfterItsStakesWerePaidChangesNobodysCoin() {
	boom := errors.New("boom")
	wantBad := tableplay.ErrBadAnswer
	cases := []struct {
		name  string
		input func(data tableplay.SittingData, door *testDoor, fail bool) *tableplay.DealInput
		is    error
	}{
		{"the teller breaks", func(data tableplay.SittingData, door *testDoor, fail bool) *tableplay.DealInput {
			in := &tableplay.DealInput{Data: data, Member: "ana", Host: tableplay.HostOf(newChecker(s.T()), door, nil), Roller: threes{}, Teller: &cannotTeller{}}
			if fail {
				in.Teller = failingTeller{at: tableplay.MomentRolled, err: boom}
			}
			return in
		}, boom},
		{"the dice fall off the table", func(data tableplay.SittingData, door *testDoor, fail bool) *tableplay.DealInput {
			in := &tableplay.DealInput{Data: data, Member: "ana", Host: tableplay.HostOf(nil, door, nil), Roller: threes{}}
			if fail {
				in.Roller = newRoller(s.T(), rollCall{err: boom, count: 5, size: 6})
			}
			return in
		}, boom},
		{"the checker breaks", func(data tableplay.SittingData, door *testDoor, fail bool) *tableplay.DealInput {
			in := &tableplay.DealInput{
				Data: data, Member: "ana", Host: tableplay.HostOf(newChecker(s.T()), door, nil), Roller: threes{},
				Teller: answering("guard-a", tableplay.MomentDealt, `{"watch":true}`),
			}
			c := newChecker(s.T())
			c.totals["guard-a|perception"] = []int{9}
			in.Host = tableplay.HostOf(c, door, nil)
			if fail {
				in.Host = tableplay.HostOf(failingChecker{err: boom}, door, nil)
			}
			return in
		}, boom},
		{"a guard answers with a face the die does not have", func(data tableplay.SittingData, door *testDoor, fail bool) *tableplay.DealInput {
			answer := `{"keep":{"best_scores":1}}`
			if fail {
				answer = `{"keep":{"faces":[9]}}`
			}
			return &tableplay.DealInput{
				Data: data, Member: "ana", Host: tableplay.HostOf(newChecker(s.T()), door, nil), Roller: threes{},
				Teller: answering("guard-a", tableplay.MomentRolled, answer),
			}
		}, wantBad},
	}
	for _, c := range cases {
		s.Run(c.name, func() {
			data := newTable(s.T(), messHall(), "ana")
			before := marshal(s.T(), data)

			// positive first: with no fault the stakes are taken and kept.
			good := doorFor(data, map[string]int{"ana": 100})
			good.provisional = true
			_, err := playedDeal(ctx(), c.input(data, good, false))
			s.Require().NoError(err)
			good.commit()
			s.Equal(280, good.purses["guard-a"])
			s.Equal(80, good.wallets["ana"])

			// the fault comes after every stake was paid.
			door := doorFor(data, map[string]int{"ana": 100})
			door.provisional = true
			out, err := playedDeal(ctx(), c.input(data, door, true))
			s.Require().ErrorIs(err, c.is)
			s.Nil(out)
			paid := 0
			for _, call := range door.log {
				if call.Op == "pay" {
					paid++
				}
			}
			s.Equal(3, paid, "every stake had been paid when the verb failed")
			door.discard()
			s.Equal(300, door.purses["guard-a"], "nobody's coin changed")
			s.Equal(300, door.purses["guard-b"])
			s.Equal(100, door.wallets["ana"])
			s.Equal(before, marshal(s.T(), data), "and the table is unchanged")
		})
	}
}

func (s *DoorSuite) TestADoorErrorEndsTheVerbAndChangesNothing() {
	data := newTable(s.T(), messHall(), "ana")
	before := marshal(s.T(), data)
	boom := errors.New("boom")

	_, err := s.deal(data, doorFor(data, map[string]int{"ana": 100}), "ana")
	s.Require().NoError(err, "positive first")

	for name, door := range map[string]*testDoor{
		"CanPay fails": func() *testDoor { d := doorFor(data, map[string]int{"ana": 100}); d.err = boom; return d }(),
	} {
		s.Run(name, func() {
			out, err := playedDeal(ctx(), &tableplay.DealInput{Data: data, Member: "ana", Host: tableplay.HostOf(nil, door, nil), Roller: newRoller(s.T())})
			s.Require().ErrorIs(err, boom)
			s.Nil(out)
			s.Equal(before, marshal(s.T(), data))
		})
	}

	// a Pay that fails after every CanPay said yes.
	door := &failingPayDoor{testDoor: doorFor(data, map[string]int{"ana": 100}), err: boom}
	out, err := playedDeal(ctx(), &tableplay.DealInput{Data: data, Member: "ana", Host: tableplay.HostOf(nil, door, nil), Roller: newRoller(s.T())})
	s.Require().ErrorIs(err, boom)
	s.Nil(out)
	s.Equal(before, marshal(s.T(), data))
}

// failingPayDoor says yes to every CanPay and fails every Pay.
type failingPayDoor struct {
	*testDoor
	err error
}

func (d *failingPayDoor) Pay(_ context.Context, _ *tableplay.PayAsk) (*tableplay.Paid, error) {
	return nil, d.err
}

// palmScene is a hand with ana's roll [6 2 2 2 2] under her cup, at a table
// whose one cheat, Palm, may be used twice a hand.
func (s *DoorSuite) palmScene(uses int) (tableplay.SittingData, *testDoor, *fakeChecker) {
	settings := messHall()
	settings.Game.Cheats = []tableplay.Cheat{{Name: "Palm", Kind: "turn", UsesPerHand: uses}}
	settings.Cheats = []string{"Palm"}
	data := newTable(s.T(), settings, "ana")
	door := doorFor(data, map[string]int{"ana": 100})
	dealt, err := s.deal(data, door, "ana")
	s.Require().NoError(err)
	rolled, err := tableplay.Roll(ctx(), &tableplay.RollInput{
		Data: dealt.Data, Member: "ana", At: rolledAt, Host: tableplay.HostOf(nil, door, nil), Roller: newRoller(s.T(), rollCall{5, 6, []int{6, 2, 2, 2, 2}, nil}),
	})
	s.Require().NoError(err)
	c := newChecker(s.T())
	c.totals["ana|sleight-of-hand"] = []int{12, 12, 12}
	for _, m := range []string{"guard-a", "guard-b", "ana"} {
		c.passive[m] = 5
	}
	door.log = nil
	return rolled.Data, door, c
}

func (s *DoorSuite) turn(data tableplay.SittingData, door tableplay.Door, c *fakeChecker) (*tableplay.TurnOutput, error) {
	return tableplay.Turn(ctx(), &tableplay.TurnInput{Data: data, Member: "ana", Index: 0, Face: 3, Host: tableplay.HostOf(c, door, nil)})
}

func (s *DoorSuite) TestACheatPaysOneUseFromTheGamesBudget() {
	data, door, c := s.palmScene(2)

	out, err := s.turn(data, door, c)
	s.Require().NoError(err)

	s.Equal([]string{"can ana Palm Palm-uses=1", "pay ana Palm Palm-uses=1"}, door.asks(), "asked first, then paid")
	call := door.log[1]
	s.Equal("pay", call.Op)
	s.Equal("ana", call.Member)
	s.Equal("Palm", call.Key, "the cheat's own name is the key")
	s.Equal(map[resources.ResourceKey]int{"Palm-uses": 1}, call.Pools)
	s.True(call.Budget, "the ask carries the game's budget")
	s.True(call.BudgetHas, "a budget that owns the cheat's uses")
	s.Equal(2, call.Left, "two uses were left")
	s.Equal(1, call.After, "the score went down by exactly one: the Door's spend is the only one")
	s.Equal(1, madeOf(s.T(), out.Data, "ana"))

	// the next turn finds exactly one left, and spends it.
	again, err := s.turn(out.Data, door, c)
	s.Require().NoError(err)
	s.Equal(1, door.log[3].Left)
	s.Equal(0, door.log[3].After)
	s.Equal(2, madeOf(s.T(), again.Data, "ana"))

	// and none is left for a third: the table refuses it before the Door is asked.
	n := len(door.log)
	_, err = s.turn(again.Data, door, c)
	s.Require().ErrorIs(err, tableplay.ErrAlreadyTurned)
	s.Len(door.log, n)
}

func (s *DoorSuite) TestACheatWithNoLimitPaysNothing() {
	data, door, c := s.palmScene(0)
	_, err := s.turn(data, door, c)
	s.Require().NoError(err)
	s.Empty(door.log, "no limit, no payment")
}

func (s *DoorSuite) TestACheatTheDoorRefusesIsRefusedAndChangesNothing() {
	data, door, c := s.palmScene(2)

	// positive first: the same cheat is paid when the Door says paid.
	_, err := s.turn(data, door, c)
	s.Require().NoError(err)

	data, door, c = s.palmScene(2)
	before := marshal(s.T(), data)
	door.refuseKey = "Palm"
	out, err := s.turn(data, door, c)
	s.Require().ErrorIs(err, tableplay.ErrCannotPay)
	s.Contains(err.Error(), "the door is shut for Palm", "the reason, in the host's words")
	s.Nil(out)
	s.Equal(before, marshal(s.T(), data), "the cup and the sitting are unchanged")
	s.Zero(c.calls(), "no skill was rolled")
	for _, call := range door.log {
		s.Equal(2, call.Left, "no use was spent")
	}
}

func (s *DoorSuite) TestPayoutsAreWalletChangesForGuardsToo() {
	data, _ := dealtAna(s.T())
	door := doorFor(data, map[string]int{"ana": 100})

	// a guard who wins is paid a WalletChange, as a player is.
	rolled, err := tableplay.Roll(ctx(), &tableplay.RollInput{
		Data: data, Member: "ana", Host: tableplay.HostOf(nil, door, nil), Roller: newRoller(s.T(), rollCall{5, 6, []int{6, 6, 6, 6, 6}, nil}),
	})
	s.Require().NoError(err)
	shown := showIt(s.T(), rolled.Data, "ana")
	kept, err := playedKeep(ctx(), &tableplay.KeepInput{
		Data: shown, Member: "ana", Picks: []int{0, 1, 2, 3, 4}, Roller: newRoller(s.T()), Host: tableplay.HostOf(nil, door, nil),
	})
	s.Require().NoError(err)
	s.Equal([]tableplay.WalletChange{{Member: "guard-a", Delta: 60}}, kept.Wallets)

	// the same for a call-off and an award: a guard is a WalletChange too.
	called, err := tableplay.CallOff(ctx(), &tableplay.CallOffInput{Data: data, Host: tableplay.HostOf(nil, door, nil)})
	s.Require().NoError(err)
	got := map[string]int{}
	for _, c := range called.Wallets {
		got[c.Member] += c.Delta
	}
	s.Equal(map[string]int{"guard-a": 20, "guard-b": 20, "ana": 20}, got)

	award, err := tableplay.Award(ctx(), &tableplay.AwardInput{Data: data, Member: "guard-b", Amount: 15, Host: tableplay.HostOf(nil, door, nil)})
	s.Require().NoError(err)
	s.Equal([]tableplay.WalletChange{{Member: "guard-b", Delta: 15}}, award.Wallets)
}

func (s *DoorSuite) TestAnOldSittingWithPursesIsRefusedByName() {
	data := newTable(s.T(), messHall(), "ana")
	raw, err := json.Marshal(data)
	s.Require().NoError(err)

	// positive first: the new shape loads.
	_, err = tableplay.ViewOf(data, allKinds)
	s.Require().NoError(err)
	s.NotContains(string(raw), "purses", "the new shape carries no purses")

	var old map[string]json.RawMessage
	s.Require().NoError(json.Unmarshal(raw, &old))
	old["purses"] = json.RawMessage(`{"guard-a":300,"guard-b":300}`)
	oldRaw, err := json.Marshal(old)
	s.Require().NoError(err)
	var oldData tableplay.SittingData
	s.Require().NoError(json.Unmarshal(oldRaw, &oldData))

	_, err = tableplay.ViewOf(oldData, allKinds)
	s.Require().Error(err)
	s.Contains(err.Error(), `"purses"`, "refused by name")
	s.Contains(err.Error(), "old shape")
	_, err = tableplay.Sit(ctx(), &tableplay.SitInput{Data: oldData, Member: "bo", Host: tableplay.HostOf(nil, openDoor(), nil)})
	s.Require().Error(err)
	s.Contains(err.Error(), `"purses"`)
}

func (s *DoorSuite) TestAVerbThatPaysOrPaysOutNeedsADoor() {
	data := newTable(s.T(), messHall(), "ana")
	dealt, _ := dealtAna(s.T())
	r := newRoller(s.T())
	for name, run := range map[string]func() error{
		"Deal": func() error {
			_, err := playedDeal(ctx(), &tableplay.DealInput{Data: data, Member: "ana", Roller: r})
			return err
		},
		"Keep": func() error {
			_, err := playedKeep(ctx(), &tableplay.KeepInput{Data: dealt, Member: "ana", Roller: r})
			return err
		},
		"Turn": func() error {
			_, err := tableplay.Turn(ctx(), &tableplay.TurnInput{Data: dealt, Member: "ana"})
			return err
		},
		"Leave": func() error {
			_, err := playedLeave(ctx(), &tableplay.LeaveInput{Data: dealt, Member: "ana", Roller: r})
			return err
		},
		"FoldSeat": func() error {
			_, err := playedFoldSeat(ctx(), &tableplay.FoldSeatInput{Data: dealt, Member: "ana", Roller: r})
			return err
		},
		"Unseat": func() error {
			_, err := playedUnseat(ctx(), &tableplay.UnseatInput{Data: dealt, Member: "ana", Roller: r})
			return err
		},
		"Award": func() error {
			_, err := tableplay.Award(ctx(), &tableplay.AwardInput{Data: dealt, Member: "ana", Amount: 1})
			return err
		},
		"Fine": func() error {
			_, err := tableplay.Fine(ctx(), &tableplay.FineInput{Data: dealt, Member: "ana", Amount: 1, To: tableplay.ToPot})
			return err
		},
		"CallOff": func() error {
			_, err := tableplay.CallOff(ctx(), &tableplay.CallOffInput{Data: dealt})
			return err
		},
	} {
		s.Run(name, func() { s.ErrorIs(run(), tableplay.ErrNilInput) })
	}
}

// The pay wait's order is play order from the button, not seat order: with the
// button moved by a call-off, the stakes are paid in the order the game waits.
func (s *DoorSuite) TestStakesArePaidInThePayWaitsOrderFromTheButton() {
	data := newTable(s.T(), messHall(), "ana")
	door := doorFor(data, map[string]int{"ana": 100})
	first, err := s.deal(data, door, "ana")
	s.Require().NoError(err)
	called, err := tableplay.CallOff(ctx(), &tableplay.CallOffInput{Data: first.Data, Host: tableplay.HostOf(nil, door, nil)})
	s.Require().NoError(err)
	s.Equal("guard-b", string(called.Data.Button), "the button moved on")

	door.log = nil
	_, err = s.deal(called.Data, door, "ana")
	s.Require().NoError(err)
	s.Equal([]string{
		"can guard-a stake coin=20", "can guard-b stake coin=20", "can ana stake coin=20",
		"pay guard-b stake coin=20", "pay ana stake coin=20", "pay guard-a stake coin=20",
	}, door.asks(), "asked in seat order, paid from the button")
}

// spendingDoor is a Door whose payment of a use spends the budget a number of
// times: the table must find that it was not exactly once.
type spendingDoor struct {
	*testDoor
	times int
}

func (d *spendingDoor) Pay(ctx context.Context, in *tableplay.PayAsk) (*tableplay.Paid, error) {
	if in.Budget == nil {
		return d.testDoor.Pay(ctx, in)
	}
	for key := range in.Profile.Pools {
		for i := 0; i < d.times; i++ {
			in.Budget.SpendPool(key, 1)
		}
	}
	return &tableplay.Paid{}, nil
}

func (s *DoorSuite) TestADoorThatDoesNotSpendTheUseExactlyOnceIsAnError() {
	for name, times := range map[string]int{"never": 0, "twice": 2} {
		s.Run(name, func() {
			data, door, c := s.palmScene(2)
			before := marshal(s.T(), data)
			out, err := s.turn(data, &spendingDoor{testDoor: door, times: times}, c)
			s.Require().Error(err)
			s.Contains(err.Error(), "not one")
			s.Nil(out)
			s.Equal(before, marshal(s.T(), data))
		})
	}
	data, door, c := s.palmScene(2)
	_, err := s.turn(data, &spendingDoor{testDoor: door, times: 1}, c)
	s.Require().NoError(err, "positive first: once is the contract")
}

// The table reads each guard's coin from the Door once at the start of a verb,
// follows it through the verb to fill every step's view, and saves none.
func (s *DoorSuite) TestAStepViewCarriesEachSeatsPurseAtThatStepAndASaveHoldsNone() {
	data := newTable(s.T(), messHall(), "ana")
	door := doorFor(data, map[string]int{"ana": 100})
	out, err := s.deal(data, door, "ana")
	s.Require().NoError(err)
	dealt := out.Steps[0].View
	s.Equal(280, dealt.Seats[0].Purse, "the stake is out of the purse by the dealt step")
	s.Equal(280, dealt.Seats[1].Purse)
	s.Zero(dealt.Seats[2].Purse, "a player's coin is their wallet, not a purse")

	raw := marshal(s.T(), out.Data)
	s.NotContains(raw, `"purses"`)
	s.Equal(300, out.Data.Settings.Seats[0].Purse.Copper, "the launch purse in the settings is never written over")
	again, err := tableplay.ViewOf(out.Data, allKinds)
	s.Require().NoError(err)
	s.Zero(again.Seats[0].Purse, "the table saved none: ViewOf leaves it for the host")
}

func (s *DoorSuite) TestADoorThatCannotSayWhatItHoldsFailsTheVerbAndChangesNothing() {
	data := newTable(s.T(), messHall(), "ana")
	before := marshal(s.T(), data)
	_, err := s.deal(data, doorFor(data, map[string]int{"ana": 100}), "ana")
	s.Require().NoError(err, "positive first")

	boom := errors.New("the till cannot be read")
	door := doorFor(data, map[string]int{"ana": 100})
	door.holdsErr = boom
	out, err := s.deal(data, door, "ana")
	s.Require().ErrorIs(err, boom)
	s.Nil(out)
	s.Equal(before, marshal(s.T(), data))
	for _, call := range door.log {
		s.NotEqual("pay", call.Op, "nothing was paid")
	}
}

// R1: a nil Host is ErrNilInput, with nothing changed, for each verb that tells
// a step and pays nothing; the same call with a Door succeeds.
func (s *DoorSuite) TestAVerbThatTellsAStepNeedsADoorToo() {
	between := newTable(s.T(), messHall(), "ana")
	dealt, _ := dealtAna(s.T())
	rolled, err := tableplay.Roll(ctx(), &tableplay.RollInput{
		Data: dealt, Member: "ana", At: rolledAt, Host: tableplay.HostOf(nil, openDoor(), nil), Roller: newRoller(s.T(), rollCall{5, 6, []int{1, 2, 3, 4, 5}, nil}),
	})
	s.Require().NoError(err)
	checker := newChecker(s.T())
	checker.totals["ana|perception"] = []int{12}

	cases := []struct {
		name string
		data tableplay.SittingData
		run  func(data tableplay.SittingData, door tableplay.Door) error
	}{
		{"Roll", dealt, func(d tableplay.SittingData, door tableplay.Door) error {
			_, err := tableplay.Roll(ctx(), &tableplay.RollInput{Data: d, Member: "ana", At: rolledAt, Host: hostIfDoor(nil, door), Roller: newRoller(s.T(), rollCall{5, 6, []int{1, 2, 3, 4, 5}, nil})})
			return err
		}},
		{"Show", rolled.Data, func(d tableplay.SittingData, door tableplay.Door) error {
			_, err := tableplay.Show(ctx(), &tableplay.ShowInput{Data: d, Member: "ana", Host: hostIfDoor(nil, door)})
			return err
		}},
		{"Watch", dealt, func(d tableplay.SittingData, door tableplay.Door) error {
			_, err := tableplay.Watch(ctx(), &tableplay.WatchInput{Data: d, Member: "ana", Host: hostIfDoor(checker, door)})
			return err
		}},
		{"Sit", between, func(d tableplay.SittingData, door tableplay.Door) error {
			_, err := tableplay.Sit(ctx(), &tableplay.SitInput{Data: d, Member: "bo", Host: hostIfDoor(nil, door)})
			return err
		}},
		{"SitOut", between, func(d tableplay.SittingData, door tableplay.Door) error {
			_, err := tableplay.SitOut(ctx(), &tableplay.SitOutInput{Data: d, Member: "ana", Out: true, Host: hostIfDoor(nil, door)})
			return err
		}},
		{"Bar", between, func(d tableplay.SittingData, door tableplay.Door) error {
			_, err := tableplay.Bar(ctx(), &tableplay.BarInput{Data: d, Member: "cy", Host: hostIfDoor(nil, door)})
			return err
		}},
		{"Unbar", between, func(d tableplay.SittingData, door tableplay.Door) error {
			_, err := tableplay.Unbar(ctx(), &tableplay.BarInput{Data: d, Member: "cy", Host: hostIfDoor(nil, door)})
			return err
		}},
		{"Close", between, func(d tableplay.SittingData, door tableplay.Door) error {
			_, err := tableplay.Close(ctx(), &tableplay.CloseInput{Data: d, Host: hostIfDoor(nil, door)})
			return err
		}},
		{"Reopen", between, func(d tableplay.SittingData, door tableplay.Door) error {
			_, err := tableplay.Reopen(ctx(), &tableplay.CloseInput{Data: d, Host: hostIfDoor(nil, door)})
			return err
		}},
	}
	for _, c := range cases {
		s.Run(c.name, func() {
			before := marshal(s.T(), c.data)
			s.Require().NoError(c.run(c.data, doorFor(c.data, map[string]int{"ana": 100})), "positive first: with a Door")
			var none tableplay.Door
			s.Require().ErrorIs(c.run(c.data, none), tableplay.ErrNilInput)
			s.Equal(before, marshal(s.T(), c.data))
		})
	}
}

// R2: a player's palm the Door says it will not pay for is refused before any
// piece moves, and Pay is never asked.
func (s *DoorSuite) TestAPlayersPalmTheDoorWillNotPayForIsRefusedBeforeAnyPieceMoves() {
	data, door, c := s.palmScene(2)
	_, err := s.turn(data, door, c)
	s.Require().NoError(err, "positive first")

	data, door, c = s.palmScene(2)
	before := marshal(s.T(), data)
	door.cannotKey = map[string]bool{"Palm": true}
	out, err := s.turn(data, door, c)
	s.Require().ErrorIs(err, tableplay.ErrCannotPay)
	s.Nil(out)
	s.Equal(before, marshal(s.T(), data), "no die was turned")
	s.Zero(c.calls(), "no skill roll was drawn")
	s.Equal([]string{"can ana Palm Palm-uses=1"}, door.asks(), "CanPay was asked and Pay never was")
	s.Equal(2, door.log[0].Left, "no use was spent")
}

// A guard payee's purse, in the step's view, moves with the award or fine; a
// guard payer's is debited.
func (s *DoorSuite) TestAnAwardAndAFineCreditAGuardPayeeInTheStepView() {
	data, _, door := dealtAnaDoor(s.T())

	award, err := tableplay.Award(ctx(), &tableplay.AwardInput{Data: data, Member: "guard-b", Amount: 15, Host: tableplay.HostOf(nil, door, nil)})
	s.Require().NoError(err)
	s.Equal([]tableplay.WalletChange{{Member: "guard-b", Delta: 15}}, award.Wallets)
	paid := stepOf(award.Steps, tableplay.StepPaid)
	s.Require().NotNil(paid)
	s.Equal(280, paid.View.Seats[0].Purse)
	s.Equal(295, paid.View.Seats[1].Purse, "guard-b's followed purse moved by the award")

	fine, err := tableplay.Fine(ctx(), &tableplay.FineInput{Data: data, Member: "ana", Amount: 10, To: "guard-a", Host: tableplay.HostOf(nil, door, nil)})
	s.Require().NoError(err)
	s.Equal([]tableplay.WalletChange{{Member: "guard-a", Delta: 10}}, fine.Wallets)
	fined := stepOf(fine.Steps, tableplay.StepFined)
	s.Require().NotNil(fined)
	s.Equal(290, fined.View.Seats[0].Purse, "the guard payee of a fine is credited")

	back, err := tableplay.Fine(ctx(), &tableplay.FineInput{Data: data, Member: "guard-a", Amount: 15, To: "ana", Host: tableplay.HostOf(nil, door, nil)})
	s.Require().NoError(err)
	s.Equal(265, stepOf(back.Steps, tableplay.StepFined).View.Seats[0].Purse, "a guard payer is debited")
}

// nilHoldsDoor answers Holds with nothing at all.
type nilHoldsDoor struct{ *testDoor }

func (nilHoldsDoor) Holds(context.Context, *tableplay.HoldsAsk) (*tableplay.Holdings, error) {
	return nil, nil
}

func (s *DoorSuite) TestADoorThatAnswersHoldsWithNothingIsRefusedByName() {
	data := newTable(s.T(), messHall(), "ana")
	before := marshal(s.T(), data)
	_, err := s.deal(data, doorFor(data, map[string]int{"ana": 100}), "ana")
	s.Require().NoError(err, "positive first")

	out, err := s.deal(data, nilHoldsDoor{doorFor(data, map[string]int{"ana": 100})}, "ana")
	s.Require().Error(err)
	s.Contains(err.Error(), "the Door answered nothing")
	s.Nil(out)
	s.Equal(before, marshal(s.T(), data))
}

// hostIfDoor is a Host over a Door and a Checker, or no Host at all when there is
// no Door: a verb needs a Host, and a test that leaves it out hands none.
func hostIfDoor(c tableplay.Checker, d tableplay.Door) tableplay.Host {
	if d == nil {
		return nil
	}

	return tableplay.HostOf(c, d, nil)
}
