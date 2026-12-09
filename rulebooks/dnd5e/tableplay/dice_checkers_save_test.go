// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay_test

import (
	"context"
	"errors"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// The dice table's test Checkers roll no save: Lady's Favor asks none. They
// carry the method only to be a Checker; reaching it is a failure of the test
// that reached it.
var errNoSave = errors.New("the dice table's test Checker rolls no save")

func (c *fakeChecker) RollSave(context.Context, *tableplay.SaveAsk) (*tableplay.Score, error) {
	c.t.Fatalf("%v", errNoSave)
	return nil, errNoSave
}

func (streamChecker) RollSave(context.Context, *tableplay.SaveAsk) (*tableplay.Score, error) {
	return nil, errNoSave
}

func (f failingChecker) RollSave(context.Context, *tableplay.SaveAsk) (*tableplay.Score, error) {
	return nil, f.err
}

func (c *seededChecker) RollSave(context.Context, *tableplay.SaveAsk) (*tableplay.Score, error) {
	return nil, errNoSave
}

func (l loggedChecker) RollSave(ctx context.Context, in *tableplay.SaveAsk) (*tableplay.Score, error) {
	return l.inner.RollSave(ctx, in)
}
