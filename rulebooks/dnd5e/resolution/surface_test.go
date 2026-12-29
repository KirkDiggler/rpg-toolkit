// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/events"
)

type SurfaceTestSuite struct {
	suite.Suite

	ctx   context.Context
	inner events.EventBus
	surf  *surface
	topic events.Topic
}

func (s *SurfaceTestSuite) SetupTest() {
	s.ctx = context.Background()
	s.inner = events.NewEventBus()
	s.surf = newSurface(s.inner)
	s.topic = events.Topic("test.topic")
}

func (s *SurfaceTestSuite) TestSubscriptionsAreStampedWithTheParticipant() {
	_, err := s.surf.forParticipant("hero").Subscribe(s.ctx, s.topic, func(any) error { return nil })
	s.Require().NoError(err)

	got := s.surf.registrations()
	s.Require().Len(got, 1)
	s.Require().Equal("hero", got[0].Participant)
	s.Require().Equal(s.topic, got[0].Topic)
}

// R5. Teardown revokes what resolution granted, and it does not ask the effects
// whether they would like to clean up after themselves.
func (s *SurfaceTestSuite) TestTeardownRevokesEverythingGranted() {
	fired := 0
	handler := func(any) error {
		fired++
		return nil
	}

	view := s.surf.forParticipant("hero")
	_, err := view.Subscribe(s.ctx, s.topic, handler)
	s.Require().NoError(err)
	_, err = s.surf.forParticipant("ally").Subscribe(s.ctx, s.topic, handler)
	s.Require().NoError(err)

	s.Require().NoError(s.inner.Publish(s.ctx, s.topic, "before"))
	s.Require().Equal(2, fired, "both subscriptions are live before teardown")

	s.Require().NoError(s.surf.teardown(s.ctx))

	s.Require().NoError(s.inner.Publish(s.ctx, s.topic, "after"))
	s.Require().Equal(2, fired, "nothing survived the teardown")
}

// The ledger is the record of what was *granted*, so it keeps an entry an
// effect later revoked itself. Teardown stays safe because revoking twice is a
// no-op, and rewriting history to hide the first revocation would make the
// pre-execution picture a lie.
func (s *SurfaceTestSuite) TestTeardownIsIdempotent() {
	view := s.surf.forParticipant("hero")
	id, err := view.Subscribe(s.ctx, s.topic, func(any) error { return nil })
	s.Require().NoError(err)

	s.Require().NoError(view.Unsubscribe(s.ctx, id))
	s.Require().Len(s.surf.registrations(), 1)

	s.Require().NoError(s.surf.teardown(s.ctx))
	s.Require().NoError(s.surf.teardown(s.ctx))
}

// Every view writes into one ledger, because the registration list is a
// property of the interaction rather than of any one participant.
func (s *SurfaceTestSuite) TestViewsShareOneLedger() {
	_, err := s.surf.forParticipant("a").Subscribe(s.ctx, s.topic, func(any) error { return nil })
	s.Require().NoError(err)
	_, err = s.surf.forParticipant("b").Subscribe(s.ctx, s.topic, func(any) error { return nil })
	s.Require().NoError(err)

	got := s.surf.registrations()
	s.Require().Len(got, 2)
	s.Require().Equal("a", got[0].Participant)
	s.Require().Equal("b", got[1].Participant)
}

// registrations() hands out a copy: a caller reading the list cannot rewrite
// what teardown is about to revoke.
func (s *SurfaceTestSuite) TestRegistrationsAreACopy() {
	_, err := s.surf.forParticipant("a").Subscribe(s.ctx, s.topic, func(any) error { return nil })
	s.Require().NoError(err)

	got := s.surf.registrations()
	got[0].Participant = "tampered"

	s.Require().Equal("a", s.surf.registrations()[0].Participant)
}

func TestSurfaceSuite(t *testing.T) {
	suite.Run(t, new(SurfaceTestSuite))
}
