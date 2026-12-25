// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package conditions

import (
	"context"
	"errors"

	"github.com/KirkDiggler/rpg-toolkit/events"
)

// failAfterBus is a real bus that refuses the Nth subscribe, and remembers
// every Unsubscribe it was asked for.
//
// A wrapper rather than a hand-rolled fake so the SUCCESSFUL subscribes are
// the genuine article: the point of the test is what happens to a real, live
// subscription when a later one fails, and a fake that never actually
// registered anything could not tell a rollback from a no-op.
type failAfterBus struct {
	events.EventBus
	allow        int
	seen         int
	unsubscribed []string
}

func (b *failAfterBus) Subscribe(ctx context.Context, topic events.Topic, handler any) (string, error) {
	b.seen++
	if b.seen > b.allow {
		return "", errRefusedSubscribe
	}
	return b.EventBus.Subscribe(ctx, topic, handler)
}

func (b *failAfterBus) Unsubscribe(ctx context.Context, id string) error {
	b.unsubscribed = append(b.unsubscribed, id)
	return b.EventBus.Unsubscribe(ctx, id)
}

var errRefusedSubscribe = errors.New("bus refused the subscription")
