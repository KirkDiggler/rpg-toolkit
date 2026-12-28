// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/events"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resources"
)

// errRefused is what the stub bus answers with. Any error would do; a named one
// keeps the failure legible when a test reports it.
var errRefused = errors.New("bus refused the subscription")

// failingBus is a real bus that refuses the nth Subscribe and behaves normally
// otherwise. Counting rather than matching on topic is deliberate: it lets one
// stub reach every stage of an attach — a keeper handler, a resource, an
// effect — by number, including the stages a test would otherwise have no way
// to make fail.
type failingBus struct {
	inner  events.EventBus
	failOn int // 1-based; 0 never fails
	calls  int
}

func newFailingBus(failOn int) *failingBus {
	return &failingBus{inner: events.NewEventBus(), failOn: failOn}
}

func (b *failingBus) Subscribe(ctx context.Context, topic events.Topic, handler any) (string, error) {
	b.calls++
	if b.calls == b.failOn {
		return "", errRefused
	}

	return b.inner.Subscribe(ctx, topic, handler)
}

func (b *failingBus) Unsubscribe(ctx context.Context, id string) error {
	return b.inner.Unsubscribe(ctx, id)
}

func (b *failingBus) Publish(ctx context.Context, topic events.Topic, event any) error {
	return b.inner.Publish(ctx, topic, event)
}

// AttachRollbackTestSuite holds one contract to three sites: a failed attach is
// a no-op. The sheet's data is untouched, the bus carries nothing the failed
// call put there, and the attach can simply be tried again.
//
// The three assertions are the same every time — same data out, nothing
// listening, retry works — because a rollback that satisfies two of them is
// still a bug, just a quieter one.
type AttachRollbackTestSuite struct {
	suite.Suite

	ctx context.Context
}

func (s *AttachRollbackTestSuite) SetupTest() {
	s.ctx = context.Background()
}

// assertNothingListening publishes on the bus the failed attach was given and
// checks that none of it lands: no healing.
func (s *AttachRollbackTestSuite) assertNothingListening(char *Character, bus events.EventBus) {
	hitPoints := char.GetHitPoints()

	s.Require().NoError(dnd5eEvents.HealingReceivedTopic.On(bus).Publish(s.ctx, dnd5eEvents.HealingReceivedEvent{
		TargetID: char.GetID(),
		Amount:   5,
	}))
	s.Require().Equal(hitPoints, char.GetHitPoints(), "the sheet is not listening for healing")
	s.Require().False(char.IsDirty(), "and nothing has changed on it")
}

// assertRetryWorks attaches to a working bus and checks the sheet came through
// whole: keeper listening, and the Character rest verb
// still owning its resources.
func (s *AttachRollbackTestSuite) assertRetryWorks(char *Character) {
	bus := events.NewEventBus()

	s.Require().NoError(Attach(s.ctx, char, bus))
	s.Require().False(char.GetResource(resources.RageCharges).IsApplied(),
		"a successful Attach still does not own character resources")

	s.Require().NoError(dnd5eEvents.HealingReceivedTopic.On(bus).Publish(s.ctx, dnd5eEvents.HealingReceivedEvent{
		TargetID: char.GetID(),
		Amount:   5,
	}))
	s.Require().Equal(27, char.GetHitPoints(), "the keeper attached on the retry")

	s.Require().NoError(restErr(char.LongRest(s.ctx)))
	s.Require().Equal(3, char.GetResource(resources.RageCharges).Current(),
		"the Character rest verb still owns resources on the retry")
}

// The second of the keeper's two handlers is refused. The one that landed comes
// back off, and the sheet is not left reacting to half of the world.
func (s *AttachRollbackTestSuite) TestKeeperRollsBackAPartialSubscribe() {
	char, err := Load(s.ctx, fullSheet(&s.Suite))
	s.Require().NoError(err)
	before := marshalData(&s.Suite, mustToData(s.T(), char))
	resource := char.GetResource(resources.RageCharges)
	s.Require().False(resource.IsApplied())

	bus := newFailingBus(2)
	err = Attach(s.ctx, char, bus)

	s.Require().Error(err)
	s.Require().ErrorIs(err, errRefused)
	s.Require().Equal(before, marshalData(&s.Suite, mustToData(s.T(), char)))
	s.Require().Empty(char.subscriptionIDs, "the sheet claims no subscriptions")
	s.Require().Nil(char.bus, "and holds the bus it held before, which was none")
	s.Require().False(resource.IsApplied(), "failed Attach does not change resource lifecycle")
	s.assertNothingListening(char, bus)
	s.assertRetryWorks(char)
}

func TestAttachRollbackSuite(t *testing.T) {
	suite.Run(t, new(AttachRollbackTestSuite))
}
