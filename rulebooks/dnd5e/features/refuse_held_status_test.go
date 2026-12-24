// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package features

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/core"
	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
	"github.com/KirkDiggler/rpg-toolkit/rpgerr"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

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

// ragingStatus is raging as a holder saves it, given by the rulebook.
func ragingHeld(t *testing.T) status.Data {
	t.Helper()
	out, err := status.RulebookGame().Give(&status.GiveInput{ID: "raging", With: map[string]any{"damage_bonus": 2}})
	require.NoError(t, err)
	data, err := status.ToData(out.Status)
	require.NoError(t, err)
	return data
}

func rageDescription(t *testing.T) *actions.Definition {
	t.Helper()
	d, err := describeRageFor(t, `{"damage_bonus": 2}`, map[coreResources.ResourceKey]int{"ring:charges": 1})
	require.NoError(t, err)
	return d
}

func describeFor(t *testing.T, ref core.Ref, params string, pools map[coreResources.ResourceKey]int) *actions.Definition {
	t.Helper()
	d, err := DescribeFromRef(&DescribeFromRefInput{Ref: ref, Parameters: json.RawMessage(params), Giver: rageItemGiver(t), Pools: pools})
	require.NoError(t, err)
	return d
}

// Test 1: which status. A description that gives its user a rulebook status
// names it; one that gives none, or gives it to another, does not.
func TestStatusOnUserNamesTheStatusADescriptionPutsOnItsUser(t *testing.T) {
	rage := rageDescription(t)
	id, ok := rage.RulebookStatusOnUser()
	assert.True(t, ok)
	assert.Equal(t, "raging", id)

	for name, d := range map[string]*actions.Definition{
		"second wind":  describeFor(t, *refs.Features.SecondWind(), `{"level":1}`, nil),
		"action surge": describeFor(t, *refs.Features.ActionSurge(), `{}`, map[coreResources.ResourceKey]int{"ring:charges": 1}),
		"an attack": {Ref: core.Ref{Module: "dnd5e", Type: "actions", ID: "strike"}, Name: "Strike",
			Attack: &actions.AttackProfile{}},
		"a status put on another": {Effect: &actions.EffectProfile{To: actions.EffectTarget("another"),
			Status: &actions.StatusGiving{ID: "raging"}}},
	} {
		_, ok := d.RulebookStatusOnUser()
		assert.False(t, ok, name)
	}
}

// Test 2: the question, live.
func TestRefuseHeldStatusAsksALiveHolder(t *testing.T) {
	rage := rageDescription(t)
	heal := describeFor(t, *refs.Features.SecondWind(), `{"level":1}`, nil)
	raging := &statusesHolder{held: []status.Data{ragingHeld(t)}}

	assert.NoError(t, RefuseHeldStatus(&RefuseHeldStatusInput{Definition: rage, Holder: &statusesHolder{}}))

	err := RefuseHeldStatus(&RefuseHeldStatusInput{Definition: rage, Holder: raging})
	require.Error(t, err)
	assert.Equal(t, "already raging", err.Error())
	assert.Equal(t, rpgerr.CodeConflictingState, rpgerr.GetCode(err))

	assert.NoError(t, RefuseHeldStatus(&RefuseHeldStatusInput{Definition: heal, Holder: raging}),
		"a description that puts no status on its user is not refused while she rages")
	assert.Error(t, RefuseHeldStatus(&RefuseHeldStatusInput{Definition: rage, Holder: mute{}}),
		"a holder that cannot report its statuses is refused")
}

// Test 3: the question, stored.
func TestRefuseHeldStatusStoredAsksAStoredSheet(t *testing.T) {
	rage := rageDescription(t)

	err := RefuseHeldStatusStored(&RefuseHeldStatusStoredInput{Definition: rage, Statuses: []status.Data{ragingHeld(t)}})
	require.Error(t, err)
	assert.Equal(t, "already raging", err.Error())
	assert.Equal(t, rpgerr.CodeConflictingState, rpgerr.GetCode(err))

	assert.NoError(t, RefuseHeldStatusStored(&RefuseHeldStatusStoredInput{Definition: rage}))
}

// A status whose title cannot be read reads by its id.
func TestAHeldStatusWithNoDisplayReadsByItsRef(t *testing.T) {
	assert.Equal(t, "already holding no_such_status", heldStatusReason(nil, "no_such_status"))
}
