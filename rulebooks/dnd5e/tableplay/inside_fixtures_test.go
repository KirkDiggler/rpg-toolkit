// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/play/tablegame"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/currency"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay/internal/handplay"
)

// These fixtures reach INSIDE a verb: a hand dealt and left where a guard is the
// seat to act, which no saved sitting can hold (a guard plays on in the verb that
// deals him). They let a test ask the one path a guard's move and a player's move
// share, with a Door and a Checker that only write down what they were asked.

// insideDoor pays everything, spends a cheat's use from the budget it is handed,
// and writes down each ask as "<op> <member> <key>".
type insideDoor struct {
	refuseUse bool
	log       []string
}

func (d *insideDoor) CanPay(_ context.Context, in *PayAsk) (bool, error) {
	d.log = append(d.log, fmt.Sprintf("can %s %s", in.Member, in.Key))
	return !d.refuseUse || in.Budget == nil, nil
}

func (d *insideDoor) Pay(_ context.Context, in *PayAsk) (*Paid, error) {
	d.log = append(d.log, fmt.Sprintf("pay %s %s", in.Member, in.Key))
	if in.Budget == nil {
		return &Paid{}, nil
	}
	for key, n := range in.Profile.Pools {
		if !in.Budget.HasPool(key) || in.Budget.PoolLeft(key) < n {
			return &Paid{Refused: "no use left"}, nil
		}
		in.Budget.SpendPool(key, n)
	}
	return &Paid{}, nil
}

func (d *insideDoor) Holds(_ context.Context, in *HoldsAsk) (*Holdings, error) {
	coin := map[string]int{}
	for _, m := range in.Members {
		coin[m] = 300
	}
	return &Holdings{Coin: coin}, nil
}

// insideChecker rolls a total of 10 for every skill, 4 less for a worsened
// roll, and writes down each ask.
type insideChecker struct {
	log     []string
	imposed []int
	worsen  []Score
}

func (c *insideChecker) RollSkill(_ context.Context, in *SkillAsk) (*Score, error) {
	c.log = append(c.log, fmt.Sprintf("skill %s %s", in.Member, in.Skill))
	c.imposed = append(c.imposed, len(in.Imposed))
	return &Score{Total: 10, Roll: json.RawMessage(`{"t":10}`)}, nil
}

func (c *insideChecker) Worsen(_ context.Context, in *WorsenAsk) (*Score, error) {
	c.log = append(c.log, "worsen")
	c.worsen = append(c.worsen, Score{Total: in.Score.Total, Roll: append(json.RawMessage(nil), in.Score.Roll...)})
	return &Score{Total: in.Score.Total - 4, Roll: json.RawMessage(`{"w":1}`)}, nil
}

func (c *insideChecker) Passive(_ context.Context, _ string) (int, error) { return 5, nil }

// insideSettings is Lady's Favor with one cheat, "Palm", allowed.
func insideSettings(usesPerHand int) Settings {
	return Settings{
		ID: "inside", Name: "Inside",
		Game: Game{
			ID: "ladys-favor", Name: "Lady's Favor",
			Rules:  tablegame.Rules{Dice: 5, Sides: 6, KeepAtLeast: 1, FaceScores: []int{1, 2, 0, 4, 5, 6}, Low: true},
			Slots:  []string{"Wish", "Wager", "Leap", "Favor", "Fortune"},
			Cheats: []Cheat{{Name: "Palm", Kind: cheatKindTurn, UsesPerHand: usesPerHand}},
		},
		Stake:  currency.Money{Copper: 20},
		Seats:  []GuardSeat{{Member: "guard-a", Purse: currency.Money{Copper: 300}}, {Member: "guard-b", Purse: currency.Money{Copper: 300}}},
		Cheats: []string{"Palm"},
	}
}

// insideWork is a hand just dealt to ana and both guards, with `first` to act
// and nobody played on, inside the verb that dealt it: the dice are unrolled.
func insideWork(t *testing.T, settings Settings, first string) (*work, *insideDoor) {
	t.Helper()
	out, err := NewSitting(context.Background(), &NewSittingInput{Settings: settings, Host: anyHost})
	require.NoError(t, err)
	door := &insideDoor{}
	data := out.Data
	sat, err := Sit(context.Background(), &SitInput{Data: data, Member: "ana", Host: HostOf(nil, door, nil)})
	require.NoError(t, err)
	data = sat.Data
	data.Button = core.EntityID(first)
	w, err := load(data)
	require.NoError(t, err)
	require.NoError(t, w.begin(context.Background(), HostOf(nil, door, nil), false))
	opened, err := w.openHand(context.Background(), w.data.Seats, settings.Stake.Copper)
	require.NoError(t, err)
	require.NoError(t, w.record(opened, "ana"))
	door.log = nil
	hand, err := w.hand()
	require.NoError(t, err)
	require.Equal(t, first, string(hand.Active), "the hand starts on %s", first)
	w.steps = nil

	return w, door
}

// rollInside puts these faces under member's cup, as a roll does, before any show.
func (w *work) rollInside(t *testing.T, member string, faces []int) {
	t.Helper()
	out, err := w.move(&handplay.MoveInput{Player: core.EntityID(member), Move: moveRoll, Faces: faces, At: engineAt(time.Time{})})
	require.NoError(t, err)
	require.NoError(t, w.record(out.Events, ""))
	w.steps = nil
}
