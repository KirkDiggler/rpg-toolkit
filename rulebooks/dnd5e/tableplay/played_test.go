// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay_test

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"time"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// THE TABLE PLAYED ON. A guard's roll waits under his cup (ruling 33,
// rpg-project#1637), so a verb that passes a guard the turn stops at his cup.
// The old fixtures read "what happened because of this move" with the guards
// done, and the playedX functions give them exactly that: the verb, then the
// nudge at every cup's own NotBefore until nothing is offered, with the steps
// and wallet changes of the verb and of every nudge returned in order as one
// list. No seat acts during a wait. They take and return what the verb does, so
// a call site changes by its name alone.

// nextNudge is who would nudge the table, and when: the first seated player,
// at the end of the wait of a guard's cup that is down (the cup's own stamp
// plus the game's beat), and false when no guard's cup is down.
func nextNudge(data tableplay.SittingData) (member string, at time.Time, ok bool) {
	if data.Cup == nil {
		return "", time.Time{}, false
	}
	guard := slices.ContainsFunc(data.Settings.Seats, func(g tableplay.GuardSeat) bool { return g.Member == data.Cup.Seat })
	if !guard {
		return "", time.Time{}, false
	}
	for _, seat := range data.Seats {
		isGuard := slices.ContainsFunc(data.Settings.Seats, func(g tableplay.GuardSeat) bool { return g.Member == string(seat) })
		if !isGuard {
			return string(seat), data.Cup.RolledAt.Add(time.Duration(data.Settings.Game.RollBeatSeconds) * time.Second), true
		}
	}
	return "", time.Time{}, false
}

// playedOn nudges until nothing is due and merges the steps and wallets.
func playedOn(c context.Context, data tableplay.SittingData, steps []tableplay.Step, wallets []tableplay.WalletChange,
	roller tableplay.Roller, teller tableplay.Teller, checker tableplay.Checker, door tableplay.Door,
) (tableplay.SittingData, []tableplay.Step, []tableplay.WalletChange, error) {
	for i := 0; ; i++ {
		member, at, ok := nextNudge(data)
		if !ok {
			return data, steps, wallets, nil
		}
		if i > 200 {
			return data, steps, wallets, fmt.Errorf("the table was nudged 200 times and is still waiting")
		}
		out, err := tableplay.PlayOn(c, &tableplay.PlayOnInput{
			Data: data, Member: member, At: at, Roller: roller, Teller: teller, Checker: checker, Door: door,
		})
		if err != nil {
			return data, steps, wallets, err
		}
		// every nudge is made on a sitting as a host saved and loaded it.
		raw, err := json.Marshal(out.Data)
		if err != nil {
			return data, steps, wallets, err
		}
		data = tableplay.SittingData{}
		if err := json.Unmarshal(raw, &data); err != nil {
			return data, steps, wallets, err
		}
		steps = append(steps, out.Steps...)
		wallets = append(wallets, out.Wallets...)
	}
}

func playedDeal(c context.Context, in *tableplay.DealInput) (*tableplay.DealOutput, error) {
	out, err := tableplay.Deal(c, in)
	if err != nil {
		return nil, err
	}
	out.Data, out.Steps, out.Wallets, err = playedOn(c, out.Data, out.Steps, out.Wallets, in.Roller, in.Teller, in.Checker, in.Door)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func playedKeep(c context.Context, in *tableplay.KeepInput) (*tableplay.KeepOutput, error) {
	out, err := tableplay.Keep(c, in)
	if err != nil {
		return nil, err
	}
	out.Data, out.Steps, out.Wallets, err = playedOn(c, out.Data, out.Steps, out.Wallets, in.Roller, in.Teller, in.Checker, in.Door)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func playedLeave(c context.Context, in *tableplay.LeaveInput) (*tableplay.LeaveOutput, error) {
	out, err := tableplay.Leave(c, in)
	if err != nil {
		return nil, err
	}
	out.Data, out.Steps, out.Wallets, err = playedOn(c, out.Data, out.Steps, out.Wallets, in.Roller, in.Teller, in.Checker, in.Door)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func playedFoldSeat(c context.Context, in *tableplay.FoldSeatInput) (*tableplay.FoldSeatOutput, error) {
	out, err := tableplay.FoldSeat(c, in)
	if err != nil {
		return nil, err
	}
	out.Data, out.Steps, out.Wallets, err = playedOn(c, out.Data, out.Steps, out.Wallets, in.Roller, in.Teller, in.Checker, in.Door)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func playedUnseat(c context.Context, in *tableplay.UnseatInput) (*tableplay.UnseatOutput, error) {
	out, err := tableplay.Unseat(c, in)
	if err != nil {
		return nil, err
	}
	out.Data, out.Steps, out.Wallets, err = playedOn(c, out.Data, out.Steps, out.Wallets, in.Roller, in.Teller, in.Checker, in.Door)
	if err != nil {
		return nil, err
	}
	return out, nil
}

