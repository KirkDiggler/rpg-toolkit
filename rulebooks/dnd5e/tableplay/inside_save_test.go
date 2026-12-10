// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay

import (
	"context"
	"errors"
)

// RollSave makes insideChecker a Checker. Lady's Favor asks no save.
func (c *insideChecker) RollSave(context.Context, *SaveAsk) (*Score, error) {
	return nil, errors.New("the dice table's test Checker rolls no save")
}

// with makes the work roll through this Checker: the test's host over the old seam.
func (w *work) with(c Checker) *work {
	l := w.host.(*legacyHost)
	l.checker = c

	return w
}

// palm makes the table's cheat named "Palm" by its name, as a verb that names its
// move does: the test's one way to make a turn on a work.
func (w *work) palm(member string, index, face int) error {
	cheat, err := w.cheatNamed("Palm")
	if err != nil {
		return err
	}

	return w.cheatMade(context.Background(), member, cheat, index, face)
}

// kindsOnly answers every kind there is and does nothing about any: for a call
// that only reads what a host lists.
type kindsOnly struct{}

func (kindsOnly) Kinds() []KindInfo {
	return []KindInfo{
		{Kind: KindSkillCheck}, {Kind: KindSavingThrow}, {Kind: KindPassive}, {Kind: KindRemake}, {Kind: KindCoinHeld},
		{Kind: KindPay, Changes: true}, {Kind: KindGiveStatus, Changes: true},
	}
}

func (kindsOnly) Read(context.Context, *Request) (*Reading, error) {
	return nil, errors.New("kinds only")
}
func (kindsOnly) Would(context.Context, *Request) (*Verdict, error) {
	return nil, errors.New("kinds only")
}
func (kindsOnly) Do(context.Context, *Request) (*Done, error) { return nil, errors.New("kinds only") }

var anyHost Host = kindsOnly{}
