// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combatabilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// TestASiteStatusAtItsAddressIsFoundBeforeARuleRecord: a sheet that holds a
// site status's giving record at the application's address AND a rulebook
// record that belongs to the same application is answered by the first look,
// the site status's id. Were the fallback asked first, the rulebook record
// would answer with its condition ref.
func TestASiteStatusAtItsAddressIsFoundBeforeARuleRecord(t *testing.T) {
	const (
		member      = "goblin"
		application = "one-giving"
	)
	compiled, err := status.Compile(&status.CompileInput{ID: "held",
		Status: json.RawMessage(`{"name":"Held","changes":[{"cannot":["move"]}],"maintenance":[{"ends_on":"rest"}],"again":"refused"}`)})
	require.NoError(t, err)
	defs, err := conditions.CompileDefinitions(&conditions.CompileDefinitionsInput{Data: compiled.Library})
	require.NoError(t, err)
	origin := statusOriginForTest(member)
	bound, err := conditions.BindDefinition(&conditions.BindDefinitionInput{Definitions: defs.Definitions, DefinitionID: compiled.DefinitionID,
		UserID: member, RecipientID: member, ApplicationID: application, Origin: origin})
	require.NoError(t, err)
	prepared, err := conditions.PrepareApplication(&conditions.PrepareApplicationInput{ID: application, CoordinatorID: bound.CoordinatorID,
		Spec: bound.Spec, Origin: origin, Existing: []conditions.ParticipantConditions{{MemberID: member}}})
	require.NoError(t, err)
	giving, err := conditions.CreateApplication(&conditions.CreateApplicationInput{Prepared: prepared})
	require.NoError(t, err)
	site, err := giving.Condition.ToJSON()
	require.NoError(t, err)
	made, err := conditions.CreateFromRef(combatabilities.DodgingIdentity(member, application))
	require.NoError(t, err)
	rule, err := made.Condition.ToJSON()
	require.NoError(t, err)

	scope := &writeScope{data: &SessionData{NPCs: []monster.Data{{ID: member, Conditions: []json.RawMessage{rule, site}}}}}
	m := &Manager{}
	ref, found, err := ruleRecordAtApplication([]json.RawMessage{rule, site}, application)
	require.NoError(t, err)
	require.True(t, found, "the rulebook record does answer that application")
	require.Equal(t, refs.Conditions.Dodging().String(), ref)

	label, err := m.statusIDAtApplication(context.Background(), scope, member, application)
	require.NoError(t, err)
	require.Equal(t, "held", label, "the site status at the application's address is found first")
	rules, err := m.ruleWaitAt(context.Background(), scope, member, application)
	require.NoError(t, err)
	require.False(t, rules, "a wait the first look finds is a site status's, and clears nothing")
}

// statusOriginForTest is a site status's origin, as a given status names it.
func statusOriginForTest(member string) dnd5eEvents.ConditionOrigin {
	return dnd5eEvents.ConditionOrigin{Ref: statusSourceRef("held"), EntityID: member}
}

// givingRecordsForTest are the two records of one ordinary giving of a
// status to member under application, from the given origin: the giving's
// record (not its holder's own) and the receiver's (its holder's own).
func givingRecordsForTest(t *testing.T, member, application string, origin dnd5eEvents.ConditionOrigin) (giving, receiver json.RawMessage) {
	t.Helper()
	compiled, err := status.Compile(&status.CompileInput{ID: "held",
		Status: json.RawMessage(`{"name":"Held","changes":[{"cannot":["move"]}],"maintenance":[{"ends_on":"rest"}],"again":"refused"}`)})
	require.NoError(t, err)
	defs, err := conditions.CompileDefinitions(&conditions.CompileDefinitionsInput{Data: compiled.Library})
	require.NoError(t, err)
	bound, err := conditions.BindDefinition(&conditions.BindDefinitionInput{Definitions: defs.Definitions, DefinitionID: compiled.DefinitionID,
		UserID: member, RecipientID: member, ApplicationID: application, Origin: origin})
	require.NoError(t, err)
	prepared, err := conditions.PrepareApplication(&conditions.PrepareApplicationInput{ID: application, CoordinatorID: bound.CoordinatorID,
		Spec: bound.Spec, Origin: origin, Existing: []conditions.ParticipantConditions{{MemberID: member}}})
	require.NoError(t, err)
	made, err := conditions.CreateApplication(&conditions.CreateApplicationInput{Prepared: prepared})
	require.NoError(t, err)
	giving, err = made.Condition.ToJSON()
	require.NoError(t, err)
	recipient, err := conditions.CreateRecipient(&conditions.CreateRecipientInput{Prepared: prepared, SpecIndex: 0})
	require.NoError(t, err)
	receiver, err = recipient.Condition.ToJSON()
	require.NoError(t, err)
	return giving, receiver
}

// TestARuleRecordAnswersAllThreeQuestions: the fallback finds a record only
// when its holder holds it, it belongs to the application, and its origin is
// not a site status. Each record below answers two of the three.
func TestARuleRecordAnswersAllThreeQuestions(t *testing.T) {
	const (
		member      = "goblin"
		application = "one-giving"
	)
	dodging := func(app string) json.RawMessage {
		made, err := conditions.CreateFromRef(combatabilities.DodgingIdentity(member, app))
		require.NoError(t, err)
		raw, err := made.Condition.ToJSON()
		require.NoError(t, err)
		return raw
	}
	_, found, err := ruleRecordAtApplication([]json.RawMessage{dodging(application)}, application)
	require.NoError(t, err)
	require.True(t, found, "a record that answers all three is found")

	_, siteReceiver := givingRecordsForTest(t, member, application, statusOriginForTest(member))
	spellGiving, _ := givingRecordsForTest(t, member, application,
		dnd5eEvents.ConditionOrigin{Ref: *refs.Spells.Bless(), EntityID: member})
	for name, blob := range map[string]json.RawMessage{
		"held, this application, a site status's origin":    siteReceiver,
		"not its holder's own, this application, a spell's": spellGiving,
		"held, another application, not a site status's":    dodging("another-giving"),
	} {
		_, found, err := ruleRecordAtApplication([]json.RawMessage{blob}, application)
		require.NoError(t, err, name)
		require.False(t, found, name)
	}
}
