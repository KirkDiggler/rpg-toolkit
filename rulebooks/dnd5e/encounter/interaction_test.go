// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/core"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
)

// InteractionSuite is the yard the door tests stand in (rpg-project#924):
// alice and billy before the captain, the captain carrying two checked claims
// and two lines that need no check, and the doors every reply to a line comes
// through ([encounter.Encounter.Speak], ChooseOption and Reserve).
type InteractionSuite struct {
	suite.Suite
	ctx context.Context
}

func (s *InteractionSuite) SetupTest() { s.ctx = context.Background() }

func TestInteractionSuite(t *testing.T) { suite.Run(t, new(InteractionSuite)) }

// gateClaims is the two checked claims the captain hears.
func gateClaims() []encounter.Option {
	claim := func(id string) encounter.Option {
		return encounter.Option{
			ID: id, Say: "We're expected.",
			Check:   []encounter.CheckApproach{{Ability: "persuasion", DC: 11}},
			Success: []encounter.Answer{{Weight: 1, Say: "Through you go."}},
			Failure: []encounter.Answer{{Weight: 1, Say: "What's going on here?"}},
		}
	}
	return []encounter.Option{claim("guest"), claim("troupe")}
}

// offeredRevision is the revision a line is offered to a speaker at now —
// what a host's reply carries back — or zero when it is not offered.
func offeredRevision(enc *encounter.Encounter, who, target core.EntityID, option string) uint64 {
	offered, err := enc.OptionsFor(who, target)
	if err != nil {
		return 0
	}
	for _, o := range offered {
		if o.ID == option {
			return o.Revision
		}
	}
	return 0
}
