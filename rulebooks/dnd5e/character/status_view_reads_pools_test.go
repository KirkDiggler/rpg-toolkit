// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"context"
	"sort"
	"testing"

	"github.com/stretchr/testify/require"

	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/backgrounds"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character/choices"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/languages"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/races"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resources"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/skills"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
)

// The status view reads the pools the rulebook gives a character from the
// same place that builds them (buildClassResources), so a class needs no
// entry in status_view.go for its pools to show (rpg-toolkit#3151).

// levelOneDraftOf is a complete level-1 draft of class, made through the
// public draft path by answering each question the class's level-1
// requirements ask with the first options it offers. Nothing is seeded.
func levelOneDraftOf(t *testing.T, class classes.Class) *Draft {
	t.Helper()
	return levelOneDraftAs(t, class, func(offered []classes.Subclass) classes.Subclass {
		if len(offered) == 0 {
			return ""
		}
		return offered[0]
	})
}

// levelOneDraftAs is levelOneDraftOf with the subclass named by pick, given
// the options the class's level-1 requirement offers (none when it asks for
// no subclass). pick may name one not offered, or return "" to choose none.
func levelOneDraftAs(t *testing.T, class classes.Class, pick func(offered []classes.Subclass) classes.Subclass) *Draft {
	t.Helper()
	draft, err := NewDraft(&DraftConfig{ID: string(class) + "-draft", PlayerID: "player-1"})
	require.NoError(t, err)
	require.NoError(t, draft.SetName(&SetNameInput{Name: "Pat"}))
	require.NoError(t, draft.SetRace(&SetRaceInput{
		RaceID:  races.Human,
		Choices: RaceChoices{Languages: []languages.Language{languages.Dwarvish}},
	}))
	require.NoError(t, draft.SetBackground(&SetBackgroundInput{BackgroundID: backgrounds.Hermit}))
	require.NoError(t, draft.SetClass(levelOneClassInput(t, class, pick)), "%s takes its first options", class)
	require.NoError(t, draft.SetAbilityScores(&SetAbilityScoresInput{
		Scores: shared.AbilityScores{
			abilities.STR: 14, abilities.DEX: 14, abilities.CON: 14,
			abilities.INT: 14, abilities.WIS: 14, abilities.CHA: 14,
		},
		Method: "standard-array",
	}))
	return draft
}

// levelOneClassInput is the SetClass answer levelOneDraftAs gives: the
// class's first options, with the subclass named by pick.
func levelOneClassInput(t *testing.T, class classes.Class, pick func(offered []classes.Subclass) classes.Subclass) *SetClassInput {
	t.Helper()
	reqs := choices.GetClassRequirements(class)
	require.NotNil(t, reqs, "%s has level-1 requirements", class)

	input := &SetClassInput{ClassID: class}
	var offered []classes.Subclass
	if reqs.Subclass != nil {
		offered = reqs.Subclass.Options
	}
	input.SubclassID = pick(offered)
	if input.SubclassID != "" && reqs.Subclass != nil {
		reqs = choices.GetClassRequirementsWithSubclass(class, 1, input.SubclassID)
	}
	answer := &input.Choices
	answer.Skills = firstSkills(reqs.Skills)
	if reqs.Expertise != nil {
		answer.Expertise = answer.Skills[:reqs.Expertise.Count]
	}
	if reqs.FightingStyle != nil {
		answer.FightingStyle = reqs.FightingStyle.Options[0]
	}
	if reqs.Tools != nil {
		for _, tool := range reqs.Tools.Options[:reqs.Tools.Count] {
			answer.Tools = append(answer.Tools, shared.SelectionID(tool))
		}
	}
	if reqs.Cantrips != nil {
		answer.Cantrips = append([]spells.Spell(nil), reqs.Cantrips.Options[:reqs.Cantrips.Count]...)
	}
	if reqs.Spellbook != nil {
		answer.Spells = append([]spells.Spell(nil), reqs.Spellbook.Options[:reqs.Spellbook.Count]...)
	}
	for _, eq := range reqs.Equipment {
		option := eq.Options[0]
		selection := EquipmentChoiceSelection{ChoiceID: eq.ID, OptionID: shared.SelectionID(option.ID)}
		for _, category := range option.CategoryChoices {
			for _, item := range category.Options[:category.Choose] {
				selection.CategorySelections = append(selection.CategorySelections, item.ID)
			}
		}
		answer.Equipment = append(answer.Equipment, selection)
	}
	return input
}

// firstSkills answers a skill requirement with the first skills it offers.
func firstSkills(req *choices.SkillRequirement) []skills.Skill {
	if req == nil {
		return nil
	}
	return append([]skills.Skill(nil), req.Options[:req.Count]...)
}

// heldPools is every pool the sheet holds, by key, read from the sheet's
// own data rather than from the view.
func heldPools(t *testing.T, c *Character) map[coreResources.ResourceKey]RecoverableResourceData {
	t.Helper()
	data := c.GetResourceData()
	require.NotEmpty(t, data, "a finalized character holds at least its hit dice")
	return data
}

func viewByKey(view *StatusView) map[coreResources.ResourceKey]ResourceView {
	out := make(map[coreResources.ResourceKey]ResourceView, len(view.Resources))
	for _, r := range view.Resources {
		out[r.Key] = r
	}
	return out
}

// TestEveryFreshlyFinalizedClassGetsItsStatusView: a character of every
// class in classes, finalized through the draft, gets a status view, and
// the view's resources are exactly the pools the sheet holds, at the
// sheet's counts. Six classes were refused before (rpg-toolkit#1974).
func TestEveryFreshlyFinalizedClassGetsItsStatusView(t *testing.T) {
	all := make([]classes.Class, 0, len(classes.ClassData))
	for class := range classes.ClassData {
		all = append(all, class)
	}
	sort.Slice(all, func(i, j int) bool { return all[i] < all[j] })
	require.Contains(t, all, classes.Wizard)

	for _, class := range all {
		t.Run(string(class), func(t *testing.T) {
			c, err := levelOneDraftOf(t, class).ToCharacter(context.Background(), string(class)+"-1", events.NewEventBus())
			require.NoError(t, err)

			out, err := c.StatusView(&StatusViewInput{})
			require.NoError(t, err, "%s is given its status view", class)
			require.NotNil(t, out)

			held := heldPools(t, c)
			shown := viewByKey(out.View)
			require.Len(t, shown, len(out.View.Resources), "each pool shows once")
			require.Len(t, shown, len(held), "the view shows exactly the pools the sheet holds")
			for key, pool := range held {
				row, ok := shown[key]
				require.True(t, ok, "%s holds %s and the view shows it", class, key)
				name, named := resources.DisplayName(key)
				require.True(t, named)
				require.Equal(t, name, row.Name)
				require.Equal(t, pool.Current, row.Current, "%s current", key)
				require.Equal(t, pool.Maximum, row.Maximum, "%s maximum", key)
			}
			require.Contains(t, shown, resources.HitDice, "every view names hit dice")
		})
	}
}

// TestALevelTwoMonksViewNamesItsKi: the monk's level 2 row brings ki, two of
// two, and the view names it.
func TestALevelTwoMonksViewNamesItsKi(t *testing.T) {
	c, err := newMonkDraft(t).ToCharacter(context.Background(), "monk-1", events.NewEventBus())
	require.NoError(t, err)
	c.experience = ExperienceThresholdForLevel(2)
	_, err = c.Advance(context.Background(), &AdvanceInput{ClassID: classes.Monk, HitPointMethod: HitPointMethodAverage})
	require.NoError(t, err)
	require.Equal(t, 2, c.ClassLevel(classes.Monk))

	out, err := c.StatusView(&StatusViewInput{})
	require.NoError(t, err)
	shown := viewByKey(out.View)
	require.Equal(t, ResourceView{Key: resources.Ki, Name: "Ki", Current: 2, Maximum: 2}, shown[resources.Ki])
	require.Contains(t, shown, resources.HitDice)
}

// TestABarbariansViewNamesRage: a level 1 barbarian's view names rage.
func TestABarbariansViewNamesRage(t *testing.T) {
	c, err := newBarbarianDraft(t).ToCharacter(context.Background(), "barbarian-1", events.NewEventBus())
	require.NoError(t, err)

	out, err := c.StatusView(&StatusViewInput{})
	require.NoError(t, err)
	shown := viewByKey(out.View)
	require.Equal(t, ResourceView{Key: resources.RageCharges, Name: "Rage", Current: 2, Maximum: 2}, shown[resources.RageCharges])
	require.Contains(t, shown, resources.HitDice)
}

// TestABardsViewNamesInspirationAndItsSlots: a level 1 bard's view names
// Bardic Inspiration and its level 1 slots.
func TestABardsViewNamesInspirationAndItsSlots(t *testing.T) {
	out, err := newLevel1Bard(t).StatusView(&StatusViewInput{})
	require.NoError(t, err)
	shown := viewByKey(out.View)
	require.Equal(t, ResourceView{Key: resources.Inspiration, Name: "Bardic Inspiration", Current: 3, Maximum: 3},
		shown[resources.Inspiration])
	require.Equal(t, ResourceView{Key: resources.SpellSlotLevel1, Name: "1st-level Spell Slots", Current: 2, Maximum: 2},
		shown[resources.SpellSlotLevel1])
	require.Contains(t, shown, resources.HitDice)
}

// TestAWizardsViewNamesItsSlots: a level 1 wizard, one of the six classes
// the hand-written list refused, shows its level 1 slots and hit dice.
func TestAWizardsViewNamesItsSlots(t *testing.T) {
	c, err := levelOneDraftOf(t, classes.Wizard).ToCharacter(context.Background(), "wizard-1", events.NewEventBus())
	require.NoError(t, err)

	out, err := c.StatusView(&StatusViewInput{})
	require.NoError(t, err)
	shown := viewByKey(out.View)
	require.Equal(t, ResourceView{Key: resources.SpellSlotLevel1, Name: "1st-level Spell Slots", Current: 2, Maximum: 2},
		shown[resources.SpellSlotLevel1])
	require.Equal(t, ResourceView{Key: resources.HitDice, Name: "Hit Dice", Current: 1, Maximum: 1},
		shown[resources.HitDice])
}

// TestAFighterCarryingKiIsRefused: the rulebook gives a fighter no ki, so a
// fighter's sheet carrying a ki pool is refused, naming the key and the
// class, with no partial output.
func TestAFighterCarryingKiIsRefused(t *testing.T) {
	c, err := newFighterDraft(t).ToCharacter(context.Background(), "fighter-1", events.NewEventBus())
	require.NoError(t, err)
	c.resources[string(resources.Ki)] = c.resources[string(resources.HitDice)]

	out, err := c.StatusView(&StatusViewInput{})
	require.Error(t, err)
	require.ErrorContains(t, err, string(resources.Ki))
	require.ErrorContains(t, err, string(classes.Fighter))
	require.Nil(t, out, "no partial output")
}

// TestASheetCarryingAnUnknownKeyIsRefused: a key the rulebook gives nobody
// is refused, with no partial output.
func TestASheetCarryingAnUnknownKeyIsRefused(t *testing.T) {
	c, err := levelOneDraftOf(t, classes.Wizard).ToCharacter(context.Background(), "wizard-1", events.NewEventBus())
	require.NoError(t, err)
	c.resources[string(coreResources.ResourceKey("sorcery_points"))] = c.resources[string(resources.HitDice)]

	out, err := c.StatusView(&StatusViewInput{})
	require.Error(t, err)
	require.ErrorContains(t, err, "sorcery_points")
	require.ErrorContains(t, err, string(classes.Wizard))
	require.Nil(t, out, "no partial output")
}

// TestALevelOneMonkCarryingKiIsRefused: the monk's ki row is at level 2, so
// a level 1 monk's sheet carrying ki is refused. The rulebook is asked at
// the class's level, not for every pool the class ever brings.
func TestALevelOneMonkCarryingKiIsRefused(t *testing.T) {
	c, err := newMonkDraft(t).ToCharacter(context.Background(), "monk-1", events.NewEventBus())
	require.NoError(t, err)
	c.resources[string(resources.Ki)] = c.resources[string(resources.HitDice)]

	out, err := c.StatusView(&StatusViewInput{})
	require.ErrorContains(t, err, string(resources.Ki))
	require.Nil(t, out, "no partial output")
}

// TestABardCarryingSecondLevelSlotsAtLevelOneIsRefused: the bard's table
// gives no 2nd-level slots at level 1, so a level 1 bard's sheet carrying
// them is refused: the spell slot pools allowed are the table's at the
// class's level.
func TestABardCarryingSecondLevelSlotsAtLevelOneIsRefused(t *testing.T) {
	c := newLevel1Bard(t)
	c.resources[string(resources.SpellSlotLevel2)] = c.resources[string(resources.SpellSlotLevel1)]

	out, err := c.StatusView(&StatusViewInput{})
	require.ErrorContains(t, err, string(resources.SpellSlotLevel2))
	require.Nil(t, out, "no partial output")
}

// TestEveryClassInTheRecordIsAsked: the rulebook is asked for each class in
// the character's level record, at the character's level in that class.
// Multiclassing is not built (R2.4 refuses it at Load), so the record is
// written here, as TestLoadSizingCountsHitDiceByTheCharacterLevel writes
// one: a fighter made through the draft is given two monk levels, and holds
// the ki a monk 2 is built. Its view shows the fighter's Second Wind and the
// monk's ki.
func TestEveryClassInTheRecordIsAsked(t *testing.T) {
	c, err := newFighterDraft(t).ToCharacter(context.Background(), "fighter-monk", events.NewEventBus())
	require.NoError(t, err)
	monk := syntheticLevels(classes.Monk, 3)[1:]
	monk[0].Level, monk[1].Level = 2, 3
	c.levels = append(c.levels, monk...)
	require.Equal(t, 2, c.ClassLevel(classes.Monk))
	ki, built := buildClassResources(c, classes.Monk, 2, 3)[resources.Ki]
	require.True(t, built, "a monk 2 is built ki")
	c.resources[string(resources.Ki)] = ki

	out, err := c.StatusView(&StatusViewInput{})
	require.NoError(t, err)
	shown := viewByKey(out.View)
	require.Equal(t, ResourceView{Key: resources.Ki, Name: "Ki", Current: 2, Maximum: 2}, shown[resources.Ki])
	require.Contains(t, shown, resources.SecondWind)
}
