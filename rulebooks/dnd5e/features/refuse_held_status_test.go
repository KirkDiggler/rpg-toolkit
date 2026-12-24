// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package features

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/core"
	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
	"github.com/KirkDiggler/rpg-toolkit/rpgerr"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// statusesHolder reports the statuses it holds, as a character or a monster
// does.
type statusesHolder struct {
	held []status.Data
}

func (h *statusesHolder) GetID() string            { return "holder-1" }
func (h *statusesHolder) GetType() core.EntityType { return EntityTypeFeature }
func (h *statusesHolder) Statuses() []status.Data  { return h.held }

// mute holds no way to report its statuses.
type mute struct{}

func (mute) GetID() string            { return "mute-1" }
func (mute) GetType() core.EntityType { return EntityTypeFeature }

// raging is the raging status as a sheet saves it.
func raging() status.Data {
	return status.Data{ID: "raging", With: map[string]any{"damage_bonus": 2}}
}

// RefuseHeldStatusSuite asks whether a description's rulebook status is
// already held, of a live holder and of a stored sheet.
type RefuseHeldStatusSuite struct {
	suite.Suite
}

func TestRefuseHeldStatusSuite(t *testing.T) { suite.Run(t, new(RefuseHeldStatusSuite)) }

func (s *RefuseHeldStatusSuite) rage() *actions.Definition {
	return s.describe(*refs.Features.Rage(), `{"damage_bonus": 2}`, map[coreResources.ResourceKey]int{"ring:charges": 1})
}

func (s *RefuseHeldStatusSuite) heal() *actions.Definition {
	return s.describe(*refs.Features.SecondWind(), `{"level":1}`, nil)
}

func (s *RefuseHeldStatusSuite) describe(ref core.Ref, params string, pools map[coreResources.ResourceKey]int) *actions.Definition {
	d, err := DescribeFromRef(&DescribeFromRefInput{Ref: ref, Parameters: json.RawMessage(params), Giver: rageItemGiver(s.T()), Pools: pools})
	s.Require().NoError(err)
	return d
}

// Which status: a rage gives its user raging by id; a heal, an action surge,
// an attack and a status given to another give the user none.
func (s *RefuseHeldStatusSuite) TestRulebookStatusOnUserNamesWhatADescriptionGivesItsUser() {
	id, ok := s.rage().RulebookStatusOnUser()
	s.True(ok)
	s.Equal("raging", id)

	for name, d := range map[string]*actions.Definition{
		"second wind":  s.heal(),
		"action surge": s.describe(*refs.Features.ActionSurge(), `{}`, map[coreResources.ResourceKey]int{"ring:charges": 1}),
		"an attack": {Ref: core.Ref{Module: "dnd5e", Type: "actions", ID: "strike"}, Name: "Strike",
			Attack: &actions.AttackProfile{}},
		"a status given to another": {Effect: &actions.EffectProfile{To: actions.EffectOther,
			Status: &actions.StatusGiving{ID: "inspired"}}},
	} {
		_, ok := d.RulebookStatusOnUser()
		s.False(ok, name)
	}
}

// The question, live: a holder of raging is refused a rage, in the status's
// own words; a holder of nothing is not; a heal is not refused while she
// rages; a holder that cannot report its statuses is refused.
func (s *RefuseHeldStatusSuite) TestRefuseHeldStatusAsksALiveHolder() {
	holding := &statusesHolder{held: []status.Data{raging()}}

	s.NoError(RefuseHeldStatus(&RefuseHeldStatusInput{Definition: s.rage(), Holder: &statusesHolder{}}))

	err := RefuseHeldStatus(&RefuseHeldStatusInput{Definition: s.rage(), Holder: holding})
	s.Require().Error(err)
	s.Equal("already raging", err.Error())
	s.Equal(rpgerr.CodeConflictingState, rpgerr.GetCode(err))

	s.NoError(RefuseHeldStatus(&RefuseHeldStatusInput{Definition: s.heal(), Holder: holding}),
		"a description that gives its user no status is not refused while she rages")

	err = RefuseHeldStatus(&RefuseHeldStatusInput{Definition: s.rage(), Holder: mute{}})
	s.Require().Error(err, "a holder that cannot report its statuses is refused")
	s.Contains(err.Error(), "owner does not expose its statuses")
}

// The question, stored: raging among the sheet's statuses refuses a rage; a
// sheet holding another status or none does not.
func (s *RefuseHeldStatusSuite) TestRefuseHeldStatusStoredAsksAStoredSheet() {
	err := RefuseHeldStatusStored(&RefuseHeldStatusStoredInput{Definition: s.rage(), Statuses: []status.Data{raging()}})
	s.Require().Error(err)
	s.Equal("already raging", err.Error())
	s.Equal(rpgerr.CodeConflictingState, rpgerr.GetCode(err))

	s.NoError(RefuseHeldStatusStored(&RefuseHeldStatusStoredInput{Definition: s.rage()}))
	s.NoError(RefuseHeldStatusStored(&RefuseHeldStatusStoredInput{
		Definition: s.rage(), Statuses: []status.Data{{ID: "reckless_attack"}},
	}))
}

// The reason is the rulebook status's title; an id the rulebook does not
// have reads by its id.
func (s *RefuseHeldStatusSuite) TestTheReasonIsTheStatusTitle() {
	s.Equal("already raging", heldStatusReason("raging"))
	s.Equal("already reckless attack", heldStatusReason("reckless_attack"))
	s.Equal("already holding no_such_status", heldStatusReason("no_such_status"))
}

// TestRefuseWhileRagingReadsStatuses: Rage itself refuses an owner holding
// raging among its statuses, whatever conditions it carries.
func (s *RefuseHeldStatusSuite) TestRefuseWhileRagingReadsStatuses() {
	err := refuseWhileHolding(&refuseWhileHoldingInput{
		Owner: &statusesHolder{held: []status.Data{raging()}}, ID: ragingStatus, Reason: heldStatusReason(ragingStatus),
	})
	s.Require().Error(err)
	s.Equal("already raging", err.Error())

	s.NoError(refuseWhileHolding(&refuseWhileHoldingInput{
		Owner: &statusesHolder{held: []status.Data{{ID: "dodging"}}}, ID: ragingStatus, Reason: heldStatusReason(ragingStatus),
	}))
}
