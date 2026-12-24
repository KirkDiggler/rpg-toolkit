// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/core"
	coreCombat "github.com/KirkDiggler/rpg-toolkit/core/combat"
	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combatabilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	dndevents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resources"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

func activationSheet(t *testing.T, class classes.Class, feature *core.Ref) *Character {
	t.Helper()
	data := sheetOf(class)
	if feature != nil {
		blob, err := json.Marshal(map[string]string{
			"ref": feature.String(), "id": string(feature.ID), "name": string(feature.ID), "character_id": data.ID,
		})
		require.NoError(t, err)
		data.Features = []json.RawMessage{blob}
	}
	if class == classes.Monk {
		data.Resources = map[coreResources.ResourceKey]RecoverableResourceData{
			resources.Ki: {Current: 2, Maximum: 2, ResetType: coreResources.ResetShortRest},
		}
	}
	c, err := LoadFromData(t.Context(), data, events.NewEventBus())
	require.NoError(t, err)
	_, err = c.StartTurn(t.Context(), &StartTurnInput{TurnNumber: 1, Speed: 30})
	require.NoError(t, err)
	return c
}

func holdCannotActStatuses(t *testing.T, c *Character, names ...string) {
	t.Helper()
	ctx := t.Context()
	member := c.GetID()
	binding, err := conditions.BindApplications(&conditions.BindApplicationsInput{
		Participants: []conditions.ParticipantConditions{{MemberID: member}}, Bus: c.bus,
	})
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, binding.Close(ctx)) })
	origin := dndevents.ConditionOrigin{Ref: *refs.Spells.Sleep(), EntityID: "caster"}
	for _, name := range names {
		id := "hold-" + name
		compiled, err := status.Compile(&status.CompileInput{ID: id, AllowUnreleased: true,
			Status: json.RawMessage(`{"name":"` + name + `","changes":[{"cannot":["act"]}],"maintenance":[{"ends_on":"rest"}],"again":"refused"}`),
		})
		require.NoError(t, err)
		defs, err := conditions.CompileDefinitions(&conditions.CompileDefinitionsInput{Data: compiled.Library})
		require.NoError(t, err)
		bound, err := conditions.BindDefinition(&conditions.BindDefinitionInput{
			Definitions: defs.Definitions, DefinitionID: id, UserID: member, RecipientID: member, ApplicationID: id, Origin: origin,
		})
		require.NoError(t, err)
		prepared, err := conditions.PrepareApplication(&conditions.PrepareApplicationInput{
			ID: id, CoordinatorID: bound.CoordinatorID, Spec: bound.Spec, Origin: origin,
			Existing: []conditions.ParticipantConditions{{MemberID: member, Conditions: c.GetConditions()}},
		})
		require.NoError(t, err)
		owner, err := conditions.CreateApplication(&conditions.CreateApplicationInput{Prepared: prepared})
		require.NoError(t, err)
		recipient, err := conditions.CreateRecipient(&conditions.CreateRecipientInput{Prepared: prepared, SpecIndex: 0})
		require.NoError(t, err)
		for _, condition := range []dndevents.ConditionBehavior{owner.Condition, recipient.Condition} {
			require.NoError(t, dndevents.ConditionAppliedTopic.On(c.bus).Publish(ctx, dndevents.ConditionAppliedEvent{
				Target: c, Condition: condition, ApplicationID: id,
			}))
		}
		_, err = binding.FinalizeRecipient(ctx, &conditions.FinalizeRecipientInput{
			ApplicationID: id, Key: recipient.Candidate.Key, Delivered: true,
		})
		require.NoError(t, err)
	}
	require.NoError(t, binding.CheckComplete())
}

func activationRow(t *testing.T, abilities []AvailableAbility, ref *core.Ref) AvailableAbility {
	t.Helper()
	for _, row := range abilities {
		if row.Ref != nil && *row.Ref == *ref {
			return row
		}
	}
	t.Fatalf("no menu row for %s", ref)
	return AvailableAbility{}
}

func TestCannotActRefusesSheetActivation(t *testing.T) {
	for _, tc := range []struct {
		name    string
		ref     *core.Ref
		slot    coreCombat.ActionType
		feature bool
	}{
		{name: "Dodge", ref: refs.CombatAbilities.Dodge(), slot: coreCombat.ActionStandard},
		{name: "bonus Dash", ref: refs.CombatAbilities.Dash(), slot: coreCombat.ActionBonus},
		{name: "Patient Defense", ref: refs.Features.PatientDefense(), slot: coreCombat.ActionBonus, feature: true},
		{name: "Deflect Missiles", ref: refs.Features.DeflectMissiles(), slot: coreCombat.ActionReaction, feature: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var feature *core.Ref
			if tc.feature {
				feature = tc.ref
			}
			c := activationSheet(t, classes.Monk, feature)
			if tc.name == "bonus Dash" {
				require.NoError(t, c.RemoveCombatAbility(c.GetID()+"-dash"))
				require.NoError(t, c.AddCombatAbility(combatabilities.NewBonusDash(c.GetID()+"-bonus-dash")))
			}
			row := activationRow(t, c.AvailableAbilities(), tc.ref)
			require.Equal(t, tc.slot, row.ActionType)
			require.True(t, row.CanUse, "control: listed without the status")
			input := &ActivateAbilityInput{AbilityRef: tc.ref}
			out, err := c.ActivateAbility(t.Context(), input)
			require.NoError(t, err)
			require.True(t, out.Success, "control: activated without the status: %s", out.Error)
			require.Zero(t, c.SlotsLeft(tc.slot), "control: activation spent the intended slot")
			_, err = c.StartTurn(t.Context(), &StartTurnInput{TurnNumber: 2, Speed: 30})
			require.NoError(t, err)

			holdCannotActStatuses(t, c, "Asleep")
			require.Zero(t, c.SlotsLeft(tc.slot), "the ledger already refuses")
			markSaved(c)
			before := mustToData(t, c).ActionEconomy
			out, err = c.ActivateAbility(t.Context(), input)
			require.NoError(t, err)
			require.False(t, out.Success, "activated %s despite being Asleep", tc.name)
			require.Equal(t, "You are Asleep; you cannot act.", out.Error)
			row = activationRow(t, out.Abilities, tc.ref)
			require.False(t, row.CanUse)
			require.Equal(t, out.Error, row.Reason)
			require.Equal(t, before, mustToData(t, c).ActionEconomy)
			require.False(t, c.IsDirty(), "a refusal is not a write")
		})
	}
}

func TestCannotActReasonNamesTheStatusesBeforeCheckingCombatAbility(t *testing.T) {
	for _, tc := range []struct {
		names []string
		want  string
	}{
		{[]string{"Asleep", "Stunned"}, "You are Asleep and Stunned; you cannot act."},
		{[]string{"Asleep", "Stunned", "Dazed"}, "You are Asleep, Stunned and Dazed; you cannot act."},
	} {
		t.Run(tc.want, func(t *testing.T) {
			c := activationSheet(t, classes.Fighter, nil)
			ref := refs.CombatAbilities.Help()
			input := &ActivateAbilityInput{AbilityRef: ref} // Help's own validation would refuse the missing target.
			out, err := c.ActivateAbility(t.Context(), input)
			require.NoError(t, err)
			require.False(t, out.Success)
			require.Contains(t, out.Error, "target", "control: Help's own check runs without the status")

			holdCannotActStatuses(t, c, tc.names...)
			row := activationRow(t, c.AvailableAbilities(), ref)
			out, err = c.ActivateAbility(t.Context(), input)
			require.NoError(t, err)
			require.False(t, out.Success)
			require.Equal(t, tc.want, out.Error)
			require.False(t, row.CanUse)
			require.Equal(t, tc.want, row.Reason)
		})
	}
}

func TestCannotActLeavesAWornGrantListedButUnavailable(t *testing.T) {
	c := wearer(t, classes.Wizard, map[InventorySlot]string{SlotCloak: "cloak-1"}, newItem(t, "cloak-1", cloakDescription()))
	row := activationRow(t, c.AvailableAbilities(), refs.Features.SecondWind())
	require.NotNil(t, row.Giver)
	require.True(t, row.CanUse, "control: the worn cloak offers Second Wind without the status")

	holdCannotActStatuses(t, c, "Asleep")
	row = activationRow(t, c.AvailableAbilities(), refs.Features.SecondWind())
	require.False(t, row.CanUse, "worn cloak offered Second Wind despite being Asleep")
	require.Equal(t, "You are Asleep; you cannot act.", row.Reason)
	require.Equal(t, 1, row.ResourceCurrent)
}

func TestCannotActLetsFreeAbilitiesActWithoutWritingMaskedSlots(t *testing.T) {
	c := activationSheet(t, classes.Barbarian, refs.Features.RecklessAttack())
	// No built-in combat ability is free. Exercise the raw copy/write-back
	// with a real free base ability as well as the shipped free class feature.
	freeCombat := &core.Ref{Module: "dnd5e", Type: combatabilities.Type, ID: "free-test-ability"}
	require.NoError(t, c.AddCombatAbility(combatabilities.NewBaseCombatAbility(combatabilities.BaseCombatAbilityConfig{
		ID: string(freeCombat.ID), Ref: freeCombat, ActionType: coreCombat.ActionFree,
	})))
	// A non-full budget catches refilling as well as zeroing the unused slots.
	c.SpendSlots(coreCombat.ActionBonus, 1)
	holdCannotActStatuses(t, c, "Asleep")
	for _, ref := range []*core.Ref{refs.Features.RecklessAttack(), freeCombat} {
		row := activationRow(t, c.AvailableAbilities(), ref)
		require.True(t, row.CanUse)
		require.Empty(t, row.Reason)
		out, err := c.ActivateAbility(t.Context(), &ActivateAbilityInput{AbilityRef: ref})
		require.NoError(t, err)
		require.True(t, out.Success, "%s: %s", ref, out.Error)
	}

	require.NoError(t, dndevents.RestTopic.On(c.bus).Publish(t.Context(), dndevents.RestEvent{
		CharacterID: c.GetID(), RestType: coreResources.ResetLongRest,
	}))
	cannot, err := c.CannotAct()
	require.NoError(t, err)
	require.False(t, cannot.CannotAct, "the rest ended the status")
	require.Equal(t, 1, c.SlotsLeft(coreCombat.ActionStandard))
	require.Zero(t, c.SlotsLeft(coreCombat.ActionBonus))
	require.Equal(t, 1, c.SlotsLeft(coreCombat.ActionReaction))
}
