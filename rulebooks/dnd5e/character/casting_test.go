// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"context"
	"testing"

	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
	"github.com/stretchr/testify/require"
)

// Door: CastDefinition's healing. A healing spell adds the caster's
// spellcasting modifier, and Disciple of Life's 2 + the spell's level when
// the sheet holds the disciple_of_life mark the Life Domain's row gives: the
// cast reads the mark, never the subclass id, so a Life cleric's sheet
// without it adds nothing more.
func TestHealingSpellsUseLoadedClassAbilityAndLifeDomain(t *testing.T) {
	disciple := []status.Data{{ID: refs.Statuses.DiscipleOfLife().ID}}
	for _, spell := range []spells.Spell{spells.CureWounds, spells.HealingWord} {
		for _, tc := range []struct {
			class    classes.Class
			subclass classes.Subclass
			held     []status.Data
			amounts  []int
		}{
			{classes.Cleric, "", nil, []int{3}},
			{classes.Cleric, classes.LifeDomain, disciple, []int{3, 3}},
			{classes.Cleric, classes.LifeDomain, nil, []int{3}},
			{classes.Bard, "", nil, []int{-1}},
		} {
			data := &Data{RaceID: "human", ID: "caster", Name: "Caster", Level: 1, ClassID: tc.class, SubclassID: tc.subclass,
				AbilityScores: shared.AbilityScores{abilities.WIS: 16, abilities.CHA: 8}, HitPoints: 10, MaxHitPoints: 10,
				Statuses: tc.held}
			ch, err := Load(context.Background(), data)
			require.NoError(t, err)
			definition := ch.CastDefinition(spell)
			require.NotNil(t, definition)
			require.NoError(t, definition.Validate())
			var amounts []int
			for _, modifier := range definition.Cast.Healing.Modifiers {
				amounts = append(amounts, modifier.Amount)
			}
			require.Equal(t, tc.amounts, amounts)
			require.Nil(t, definition.Cast.Save)
			require.Nil(t, definition.Cast.Concentrating)
			require.Nil(t, definition.Cast.Lasting)
			clone := definition.Clone()
			clone.Cast.Healing.Modifiers[0].Source.Ref.ID = "changed"
			clone.Cast.HealingExcludes[0] = "changed"
			require.NotEqual(t, "changed", definition.Cast.Healing.Modifiers[0].Source.Ref.ID)
			require.Equal(t, "undead", definition.Cast.HealingExcludes[0])
		}
	}
}

func TestNegativeHealingDoesNotMutateCharacter(t *testing.T) {
	for _, traced := range []bool{false, true} {
		ch := &Character{id: "hero", hitPoints: 5, maxHitPoints: 20}
		event := dnd5eEvents.HealingReceivedEvent{TargetID: "hero", Amount: -2}
		if traced {
			amount := -2
			event.Calculation = &dnd5eEvents.RollCalculation{Total: -2, Components: []dnd5eEvents.RollComponent{{Source: dnd5eEvents.RollSource{Ref: refs.Spells.CureWounds(), Name: "Cure Wounds"}, Modifier: &amount}}}
		}
		require.Error(t, ch.onHealingReceived(context.Background(), events.NewEventBus(), event))
		require.Equal(t, 5, ch.hitPoints)
		require.False(t, ch.dirty)
	}
}
