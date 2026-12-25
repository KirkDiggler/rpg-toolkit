// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"context"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/events"
)

// unattributed is the key subscriptions land under when they were made through
// the bus itself rather than through an effect's scoped view — the character's
// own machinery, for instance.
var unattributed = core.Ref{}

// scopeRecord is the registration list an attach site would keep: which effect
// subscribed to what. Shared by the root bus and every scoped view it hands out.
type scopeRecord struct {
	asked []core.Ref
	byRef map[core.Ref][]events.Topic
}

// recordingBus delegates every call to a real bus and notes, per subscription,
// which effect was mid-Apply when it was made. It is the shape of the
// instrumented surface resolution will own, reduced to what this test needs.
type recordingBus struct {
	inner  events.EventBus
	ref    core.Ref
	record *scopeRecord
}

func newRecordingBus() *recordingBus {
	return &recordingBus{
		inner:  events.NewEventBus(),
		ref:    unattributed,
		record: &scopeRecord{byRef: make(map[core.Ref][]events.Topic)},
	}
}

func (b *recordingBus) Subscribe(ctx context.Context, topic events.Topic, handler any) (string, error) {
	id, err := b.inner.Subscribe(ctx, topic, handler)
	if err != nil {
		return "", err
	}

	b.record.byRef[b.ref] = append(b.record.byRef[b.ref], topic)

	return id, nil
}

func (b *recordingBus) Unsubscribe(ctx context.Context, id string) error {
	return b.inner.Unsubscribe(ctx, id)
}

func (b *recordingBus) Publish(ctx context.Context, topic events.Topic, event any) error {
	return b.inner.Publish(ctx, topic, event)
}

// ScopeToEffect implements dnd5eEvents.EffectScoper.
func (b *recordingBus) ScopeToEffect(ref core.Ref) events.EventBus {
	b.record.asked = append(b.record.asked, ref)

	return &recordingBus{inner: b.inner, ref: ref, record: b.record}
}
