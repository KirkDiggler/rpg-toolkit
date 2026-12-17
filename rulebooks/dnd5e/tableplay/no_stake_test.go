// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay_test

import (
	"context"
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/currency"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// A table whose game names no pot (the kitchen, a placeholder of ours) has no stake
// and needs no guard.

func kitchenSettings(t *testing.T) tableplay.Settings {
	t.Helper()
	return tableplay.Settings{ID: "kitchen-table", Name: "The kitchen (placeholder)", Game: kitchenGame(t, kitchenJSON(groupStep("best")))}
}

func seatKitchen(t *testing.T, settings tableplay.Settings, players ...string) tableplay.SittingData {
	t.Helper()
	return newTable(t, settings, players...)
}

func asked(log []string, prefix string) []string {
	var out []string
	for _, line := range log {
		if strings.HasPrefix(line, prefix) {
			out = append(out, line)
		}
	}
	return out
}

func TestAKitchenTableWithNoStakeAndNoGuardPlaysAHandAndDealsTheNext(t *testing.T) {
	data := seatKitchen(t, kitchenSettings(t), "ana", "bo", "cy")
	require.Equal(t, "ana", string(data.Button), "the first to sit holds the button")

	host := newRecordingHost(tableplay.HostOf(nil, openDoor(), nil))
	dealt, err := tableplay.Deal(ctx(), &tableplay.DealInput{Data: data, Member: "ana", Roller: newRoller(t), Host: host})
	require.NoError(t, err)
	require.Empty(t, asked(host.log, "would:"), "nobody is asked whether they can pay")
	require.Empty(t, asked(host.log, "do:"), "and nothing is paid")
	require.Empty(t, dealt.Wallets)
	view, err := tableplay.ViewOf(dealt.Data, allKinds)
	require.NoError(t, err)
	require.Len(t, view.Hand.Seats, 3, "all three are dealt in")
	require.Equal(t, "ana", view.Hand.Active)

	play := newKitchenHost(t, threeTasks(15))
	_, data = playTasks(t, dealt.Data, play, "lift", "dodge", "spot")
	require.Equal(t, 1, data.Hands, "the hand closes")
	require.Equal(t, "bo", string(data.Button), "and the button passes to the second player")

	again, err := tableplay.Deal(ctx(), &tableplay.DealInput{Data: data, Member: "ana", Roller: newRoller(t), Host: tableplay.HostOf(nil, openDoor(), nil)})
	require.NoError(t, err)
	next, err := tableplay.ViewOf(again.Data, allKinds)
	require.NoError(t, err)
	require.Equal(t, "bo", next.Hand.Active, "the second deal starts with them")
}

func TestAStakeOnAGameWithNoPotIsRefused(t *testing.T) {
	_, err := tableplay.NewSitting(ctx(), &tableplay.NewSittingInput{Settings: kitchenSettings(t), Host: anyHost})
	require.NoError(t, err, "positive first: a stake of 0 builds")

	for _, copper := range []int{1, -1} {
		settings := kitchenSettings(t)
		settings.Stake = currency.FromCopper(copper)
		_, err = tableplay.NewSitting(ctx(), &tableplay.NewSittingInput{Settings: settings, Host: anyHost})
		require.ErrorIs(t, err, tableplay.ErrBadSettings)
		require.Contains(t, err.Error(), "the game names no pot, so no stake is taken")
	}
}

func TestAGameWithAPotStillRefusesNoStakeAndNoGuard(t *testing.T) {
	_, err := tableplay.NewSitting(ctx(), &tableplay.NewSittingInput{Settings: contestSettings(), Host: anyHost})
	require.NoError(t, err, "positive first")

	noStake := contestSettings()
	noStake.Stake = currency.Money{}
	_, err = tableplay.NewSitting(ctx(), &tableplay.NewSittingInput{Settings: noStake, Host: anyHost})
	require.ErrorIs(t, err, tableplay.ErrBadSettings)
	require.Contains(t, err.Error(), "stake must be at least 1 copper, got 0")

	noGuard := contestSettings()
	noGuard.Seats = nil
	_, err = tableplay.NewSitting(ctx(), &tableplay.NewSittingInput{Settings: noGuard, Host: anyHost})
	require.ErrorIs(t, err, tableplay.ErrBadSettings)
	require.Contains(t, err.Error(), "no guard seat")
}

func TestOnePlayerAloneCannotBeDealtAtAKitchenTable(t *testing.T) {
	data := seatKitchen(t, kitchenSettings(t), "ana")
	_, err := tableplay.Deal(ctx(), &tableplay.DealInput{Data: data, Member: "ana", Roller: newRoller(t), Host: tableplay.HostOf(nil, openDoor(), nil)})
	require.ErrorIs(t, err, tableplay.ErrNotEnoughSeats)
	require.Contains(t, err.Error(), "1 dealt in")
}

// A guard written at a table with no pot is dealt in without being asked to pay,
// whatever his purse: the old stand-in (a guard with an empty purse, kept out of the
// hand by being unable to pay a stake of 1) no longer keeps him out.
func TestAGuardWithAnEmptyPurseAtAKitchenTableIsDealtInAndPlays(t *testing.T) {
	settings := kitchenSettings(t)
	settings.Seats = []tableplay.GuardSeat{{Member: "guard-a", Purse: currency.Money{}}}
	data := seatKitchen(t, settings, "ana", "bo")
	require.Equal(t, "guard-a", string(data.Button), "with a guard written, the button starts where it does today")
	// the guard holds the button, so he goes first, inside the deal
	host := newKitchenHost(t, map[string][]kitchenRoll{"guard-a": {{9, 0}}, "ana": {{14, 0}}, "bo": {{8, 0}}})
	dealt, err := tableplay.Deal(ctx(), &tableplay.DealInput{Data: data, Member: "ana", Roller: newRoller(t), Host: host})
	require.NoError(t, err)
	view, err := tableplay.ViewOf(dealt.Data, allKinds)
	require.NoError(t, err)
	require.Len(t, view.Hand.Seats, 3, "the guard is dealt in")
	var guardRolled bool
	for _, st := range dealt.Steps {
		guardRolled = guardRolled || (st.Kind == tableplay.StepSaved && st.Seat == "guard-a")
	}
	require.True(t, guardRolled, "and plays")
}

func TestCallingOffAKitchenHandReturnsNoCoinAndTellsNoRefund(t *testing.T) {
	data := seatKitchen(t, kitchenSettings(t), "ana", "bo", "cy")
	dealt, err := tableplay.Deal(ctx(), &tableplay.DealInput{Data: data, Member: "ana", Roller: newRoller(t), Host: tableplay.HostOf(nil, openDoor(), nil)})
	require.NoError(t, err)

	host := newRecordingHost(tableplay.HostOf(nil, openDoor(), nil))
	out, err := tableplay.CallOff(ctx(), &tableplay.CallOffInput{Data: dealt.Data, Host: host})
	require.NoError(t, err)
	require.Contains(t, kinds(out.Steps), tableplay.StepCalledOff)
	require.NotContains(t, kinds(out.Steps), tableplay.StepPaid)
	require.Empty(t, out.Wallets, "no coin moved")
	require.Empty(t, asked(host.log, "do:"), "the host was asked to move none")
	for _, st := range out.Steps {
		if st.Kind == tableplay.StepCalledOff {
			require.Zero(t, st.Amount, "no coins returned")
		}
	}
}

func TestATableWithNoButtonSavesAndLoadsAndSoDoesTheSittingAfterTheFirstSits(t *testing.T) {
	made, err := tableplay.NewSitting(ctx(), &tableplay.NewSittingInput{Settings: kitchenSettings(t), Host: anyHost})
	require.NoError(t, err)
	require.Empty(t, made.Data.Button, "no guard, no button yet")
	roundTrips := func(data tableplay.SittingData) {
		raw, err := json.Marshal(data)
		require.NoError(t, err)
		var back tableplay.SittingData
		require.NoError(t, json.Unmarshal(raw, &back))
		again, err := json.Marshal(back)
		require.NoError(t, err)
		require.JSONEq(t, string(raw), string(again))
		_, err = tableplay.ViewOf(back, allKinds)
		require.NoError(t, err)
	}
	roundTrips(made.Data)
	sat, err := tableplay.Sit(ctx(), &tableplay.SitInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: made.Data, Member: "ana"})
	require.NoError(t, err)
	require.Equal(t, "ana", string(sat.Data.Button))
	roundTrips(sat.Data)
}

func TestAnExistingSavedSittingLoadsAndItsHandAndButtonSaveBackUnchanged(t *testing.T) {
	// the fixture's settings carry a key this version no longer writes, so what is
	// compared is the play, the seats and the button: the state a no-pot rule could move.
	raw, err := os.ReadFile("testdata/saved-contest-builtin-v0.298.1.json")
	require.NoError(t, err)
	var data tableplay.SittingData
	require.NoError(t, json.Unmarshal(raw, &data))
	_, err = tableplay.ViewOf(data, allKinds)
	require.NoError(t, err)
	again, err := json.Marshal(data)
	require.NoError(t, err)
	var before, after map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(raw, &before))
	require.NoError(t, json.Unmarshal(again, &after))
	for _, key := range []string{"play", "seats", "button"} {
		require.JSONEq(t, string(before[key]), string(after[key]), key)
	}
}

// guard-a cannot act: the creature sits the hand out, so too few remain.
type cannotActTeller struct{}

func (cannotActTeller) Tell(_ context.Context, in *tableplay.Telling) (*tableplay.Told, error) {
	return &tableplay.Told{CannotAct: in.Member == "guard-a" && in.Moment == tableplay.MomentDealing}, nil
}

func TestTheNoHandSentenceOfAKitchenTableMentionsNoStake(t *testing.T) {
	settings := kitchenSettings(t)
	settings.Seats = []tableplay.GuardSeat{{Member: "guard-a", Purse: currency.Money{}}}
	data := seatKitchen(t, settings, "ana")
	out, err := tableplay.Deal(ctx(), &tableplay.DealInput{
		Data: data, Member: "ana", Roller: newRoller(t), Teller: cannotActTeller{},
		Host: tableplay.HostOf(newChecker(t), openDoor(), nil),
	})
	require.NoError(t, err)
	require.Contains(t, kinds(out.Steps), tableplay.StepNotDealt, "positive first: the guard sat out")
	var detail []string
	for _, st := range out.Steps {
		if st.Kind == tableplay.StepNoHand {
			detail = st.Detail
		}
	}
	require.Equal(t, []string{"only 1 seat could play the hand, and a hand needs two"}, detail)
}

func TestTheLastSeatLeavingAKitchenTableTellsNoButton(t *testing.T) {
	data := seatKitchen(t, kitchenSettings(t), "ana", "bo", "cy")
	dealt, err := tableplay.Deal(ctx(), &tableplay.DealInput{Data: data, Member: "ana", Roller: newRoller(t), Host: tableplay.HostOf(nil, openDoor(), nil)})
	require.NoError(t, err)
	data = dealt.Data
	var last *tableplay.LeaveOutput
	for _, member := range []string{"ana", "bo", "cy"} {
		last, err = tableplay.Leave(ctx(), &tableplay.LeaveInput{Data: data, Member: member, Roller: newRoller(t), Host: tableplay.HostOf(nil, openDoor(), nil)})
		require.NoError(t, err)
		data = last.Data
	}
	require.Equal(t, []tableplay.StepKind{tableplay.StepFolded, tableplay.StepVoided, tableplay.StepLeft}, kinds(last.Steps),
		"no seat is left to take the button")
	require.Empty(t, data.Seats)
	require.Empty(t, data.Button)
	require.Equal(t, 1, data.Hands)
}

func TestFiningIntoTheNonexistentPotOfAKitchenTableIsRefusedByName(t *testing.T) {
	data := seatKitchen(t, kitchenSettings(t), "ana", "bo", "cy")
	dealt, err := tableplay.Deal(ctx(), &tableplay.DealInput{Data: data, Member: "ana", Roller: newRoller(t), Host: tableplay.HostOf(nil, openDoor(), nil)})
	require.NoError(t, err)

	fined, err := tableplay.Fine(ctx(), &tableplay.FineInput{Data: dealt.Data, Member: "ana", Amount: 5, To: "bo", Host: tableplay.HostOf(nil, openDoor(), nil)})
	require.NoError(t, err, "positive first: a fine to a seat works")
	require.Contains(t, kinds(fined.Steps), tableplay.StepFined)

	host := newRecordingHost(tableplay.HostOf(nil, openDoor(), nil))
	_, err = tableplay.Fine(ctx(), &tableplay.FineInput{Data: dealt.Data, Member: "ana", Amount: 5, To: tableplay.ToPot, Host: host})
	require.ErrorIs(t, err, tableplay.ErrNotOffered)
	require.Contains(t, err.Error(), "the game names no pot, so there is none to fine into")
	require.Empty(t, asked(host.log, "do:"), "refused before any payment")
}
