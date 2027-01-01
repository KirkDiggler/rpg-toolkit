// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resolution"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// StatusRefReadsSuite holds the session's two reads that tell a status by
// its ref's type to the one word for it: a held status is
// `dnd5e:statuses:<id>` (refs.Statuses, refs.TypeStatuses), and the old
// `dnd5e:conditions:` spelling is no status at all.
type StatusRefReadsSuite struct {
	suite.Suite
}

func TestStatusRefReadsSuite(t *testing.T) { suite.Run(t, new(StatusRefReadsSuite)) }

// TestTheStatusTypeIsTheRefsType: the composition's status ref type and the
// refs namespace name the same type, so every ref the session builds with
// [status.RefOf] reads back under refs.TypeStatuses.
func (s *StatusRefReadsSuite) TestTheStatusTypeIsTheRefsType() {
	s.Equal(refs.TypeStatuses, status.RefType)
	s.Equal(refs.Statuses.Dodging().String(), status.RefOf(refs.Statuses.Dodging().ID).String())
	s.Equal("dnd5e:statuses:dodging", refs.Statuses.Dodging().String())
}

// TestAHeldStatusOfferIsStillReadAsOne: a pause whose offer names a held
// status's ref is a status's offer; one naming a feature's ref, or a
// status id under the old conditions type, is not.
func (s *StatusRefReadsSuite) TestAHeldStatusOfferIsStillReadAsOne() {
	offering := func(ref core.Ref) resolution.Pause {
		return resolution.Pause{Ask: resolution.Ask{Offer: resolution.Offer{Ref: ref}}}
	}

	s.True(statusOffer(offering(*refs.Statuses.OpportunityAttack())), "a held status's offer")
	s.False(statusOffer(offering(*refs.Features.WardingFlare())), "a feature's ref is no status")
	s.False(statusOffer(offering(core.Ref{Module: refs.Module, Type: "conditions", ID: "opportunity_attack"})),
		"the old conditions type is no status")
}
