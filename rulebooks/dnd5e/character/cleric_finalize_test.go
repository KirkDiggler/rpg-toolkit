package character

import (
	"context"
	"encoding/json"
	"slices"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/core"
	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/armor"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/backgrounds"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character/choices"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/languages"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/proficiencies"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/races"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resources"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/saves"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/skills"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/weapons"
)

// ClericFinalizeSuite exercises the creation-only contribution to rpg-project#406.
// It does not attest spellcasting, preparation, or domain healing support.
type ClericFinalizeSuite struct{ suite.Suite }

func (s *ClericFinalizeSuite) classInput() *SetClassInput {
	return &SetClassInput{
		ClassID: classes.Cleric, SubclassID: classes.LifeDomain,
		Choices: ClassChoices{
			Skills:   []skills.Skill{skills.Insight, skills.Persuasion},
			Cantrips: []spells.Spell{spells.SacredFlame, spells.Guidance, spells.Light},
			Spells: []spells.Spell{
				spells.Bane, spells.Command, spells.HealingWord, spells.Sanctuary,
			},
			Equipment: []EquipmentChoiceSelection{
				{ChoiceID: choices.ClericWeapons, OptionID: choices.ClericWeaponMace},
				{ChoiceID: choices.ClericArmor, OptionID: choices.ClericArmorChainMail},
				{ChoiceID: choices.ClericSecondaryWeapon, OptionID: choices.ClericSecondaryShortbow},
				{ChoiceID: choices.ClericPack, OptionID: choices.ClericPackExplorer},
				{ChoiceID: choices.ClericHolySymbol, OptionID: choices.ClericHolyAmulet},
			},
		},
	}
}

func (s *ClericFinalizeSuite) draft(input *SetClassInput) *Draft {
	draft, err := NewDraft(&DraftConfig{ID: "cleric-draft", PlayerID: "player-1"})
	s.Require().NoError(err)
	s.Require().NoError(draft.SetName(&SetNameInput{Name: "Mercy"}))
	s.Require().NoError(draft.SetRace(&SetRaceInput{
		RaceID: races.Human, Choices: RaceChoices{Languages: []languages.Language{languages.Dwarvish}},
	}))
	s.Require().NoError(draft.SetClass(input))
	s.Require().NoError(draft.SetBackground(&SetBackgroundInput{BackgroundID: backgrounds.Hermit}))
	s.Require().NoError(draft.SetAbilityScores(&SetAbilityScoresInput{
		Scores: shared.AbilityScores{
			abilities.STR: 14, abilities.DEX: 10, abilities.CON: 13,
			abilities.INT: 8, abilities.WIS: 15, abilities.CHA: 12,
		}, Method: "standard-array",
	}))
	return draft
}

func (s *ClericFinalizeSuite) TestTempestWrathUsesFinalWisdomAndPersists() {
	input := s.classInput()
	input.SubclassID = classes.TempestDomain
	draft := s.draft(input)
	char, err := draft.ToCharacter(context.Background(), "tempest-wrath", events.NewEventBus())
	s.Require().NoError(err)
	s.assertOneCount(char, "wrath_of_the_storm", resources.WrathOfTheStorm, "Wrath of the Storm")
}

// assertOneCount is a cleric domain reaction's uses kept in one place: the
// pool the domain's row brings the sheet, sized by final Wisdom (3), with
// no count in the status it holds. A use spent from the sheet's pool (as
// the courier pays a pool cost) is what the sheet's row shows, and it
// persists through a save and a load.
func (s *ClericFinalizeSuite) assertOneCount(char *Character, id string, key coreResources.ResourceKey, name string) {
	held := char.Statuses()
	at := slices.IndexFunc(held, func(d status.Data) bool { return d.ID == id })
	s.Require().GreaterOrEqual(at, 0, "the cleric holds %s", id)
	s.Empty(held[at].Have, "the status holds no count beside the sheet's pool")
	s.Equal(3, heldPool(char, key).Max, "uses final Wisdom including ancestry")
	s.Equal(3, heldPool(char, key).Have)

	s.Require().NoError(char.UseResource(key, 1))
	data := mustToData(s.T(), char)
	encoded, err := json.Marshal(data)
	s.Require().NoError(err)
	var stored Data
	s.Require().NoError(json.Unmarshal(encoded, &stored))
	loaded, err := LoadFromData(context.Background(), &stored, events.NewEventBus())
	s.Require().NoError(err)
	view, err := loaded.StatusView(&StatusViewInput{})
	s.Require().NoError(err)
	var row *ResourceView
	for i := range view.View.Resources {
		if view.View.Resources[i].Key == key {
			row = &view.View.Resources[i]
		}
	}
	s.Require().NotNil(row)
	s.Equal(name, row.Name)
	s.Equal(2, row.Current, "the row is the sheet's pool after a use")
	s.Equal(3, row.Maximum)
}

func (s *ClericFinalizeSuite) TestCreationAndPersistence() {
	draft := s.draft(s.classInput())
	s.True(draft.IsClassComplete(), "the selected domain must reach validation")
	encoded, err := json.Marshal(draft.ToData())
	s.Require().NoError(err)
	var saved DraftData
	s.Require().NoError(json.Unmarshal(encoded, &saved))
	char, err := LoadDraftFromData(&saved).ToCharacter(context.Background(), "cleric-1", events.NewEventBus())
	s.Require().NoError(err)
	s.Equal(2, heldPool(char, resources.SpellSlotLevel1).Have)
	s.Equal(2, heldPool(char, resources.SpellSlotLevel1).Max)
	s.Require().NoError(char.UseResource(resources.SpellSlotLevel1, 1))
	data := mustToData(s.T(), char)
	s.Equal(classes.LifeDomain, data.SubclassID)
	s.ElementsMatch([]proficiencies.Armor{
		proficiencies.ArmorLight, proficiencies.ArmorMedium, proficiencies.ArmorShields, proficiencies.ArmorHeavy,
	}, data.ArmorProficiencies)
	s.ElementsMatch([]proficiencies.Weapon{proficiencies.WeaponSimple}, data.WeaponProficiencies)
	s.Equal(10, data.MaxHitPoints, "d8 plus the Human-adjusted Constitution modifier")
	s.Contains(data.ToolProficiencies, proficiencies.ToolHerbalism, "background grants coexist")
	carried := map[string]int{}
	for _, item := range data.Inventory {
		carried[item.ID] += item.Quantity
	}
	s.Equal(1, carried[string(armor.Shield)], "fixed class grant")
	s.Equal(1, carried[string(armor.ChainMail)])
	s.Equal(1, carried[string(weapons.Mace)])
	s.Equal(1, carried[string(weapons.LightCrossbow)])
	s.Equal(1, carried["bolts-20"], "one bundle of twenty bolts")
	s.Equal(1, carried["holy-symbol"])
	s.Equal(10, carried["torch"], "the chosen explorer pack is materialized once")
	s.Equal(1, carried["herbalism-kit"], "background equipment survives")
	s.Empty(data.EquipmentSlots, "carrying armor does not equip it")
	s.ElementsMatch([]string{
		refs.Spells.SacredFlame().String(), refs.Spells.Guidance().String(), refs.Spells.Light().String(),
	}, data.KnownCantrips)
	s.ElementsMatch([]string{
		refs.Spells.Bane().String(), refs.Spells.Bless().String(), refs.Spells.Command().String(),
		refs.Spells.CureWounds().String(), refs.Spells.HealingWord().String(), refs.Spells.Sanctuary().String(),
	}, data.KnownSpells)
	encoded, err = json.Marshal(data)
	s.Require().NoError(err)
	var stored Data
	s.Require().NoError(json.Unmarshal(encoded, &stored))
	stored.HitPoints = 4
	loaded, err := LoadFromData(context.Background(), &stored, events.NewEventBus())
	s.Require().NoError(err)
	back := mustToData(s.T(), loaded)
	s.Equal(data.SubclassID, back.SubclassID)
	s.Equal(data.ArmorProficiencies, back.ArmorProficiencies)
	s.Equal(data.WeaponProficiencies, back.WeaponProficiencies)
	s.Equal(data.Inventory, back.Inventory)
	s.Equal(data.KnownCantrips, back.KnownCantrips)
	s.Equal(data.KnownSpells, back.KnownSpells)
	for _, spell := range loaded.KnownSpells() {
		definition := loaded.CastDefinition(spells.Spell(spell.ID))
		s.Require().NotNil(definition)
		s.Require().NoError(definition.Validate())
	}
	s.Equal(data.Resources, back.Resources)
	s.Equal(4, back.HitPoints, "loading is not a rest")
	s.Equal(1, heldPool(loaded, resources.SpellSlotLevel1).Have)
	s.Require().NoError(restErr(loaded.LongRest(context.Background())))
	s.Equal(2, heldPool(loaded, resources.SpellSlotLevel1).Have)
	s.Equal(data.KnownSpells, mustToData(s.T(), loaded).KnownSpells, "rest restores slots without choosing spells")
}

func (s *ClericFinalizeSuite) TestStatusProjectionAfterFinalizationAndReload() {
	char, err := s.draft(s.classInput()).ToCharacter(context.Background(), "cleric-status", events.NewEventBus())
	s.Require().NoError(err)
	out, err := char.StatusView(&StatusViewInput{})
	s.Require().NoError(err)
	s.Equal([]ResourceView{
		{Key: resources.HitDice, Name: "Hit Dice", Current: 1, Maximum: 1},
		{Key: resources.SpellSlotLevel1, Name: "1st-level Spell Slots", Current: 2, Maximum: 2},
	}, out.View.Resources)

	s.Require().NoError(char.UseResource(resources.SpellSlotLevel1, 1))
	encoded, err := json.Marshal(mustToData(s.T(), char))
	s.Require().NoError(err)
	var stored Data
	s.Require().NoError(json.Unmarshal(encoded, &stored))
	loaded, err := LoadFromData(context.Background(), &stored, events.NewEventBus())
	s.Require().NoError(err)
	out, err = loaded.StatusView(&StatusViewInput{})
	s.Require().NoError(err)
	s.Equal(1, out.View.Resources[1].Current, "projection preserves spent slots")
	s.Require().NoError(restErr(loaded.LongRest(context.Background())))
	rested, err := loaded.StatusView(&StatusViewInput{})
	s.Require().NoError(err)
	s.Equal(2, rested.View.Resources[1].Current)
	_, held := status.Find(loaded.Statuses(), refs.Statuses.OpportunityAttack().ID)
	s.True(held, "the reaction, a status from creation, stays")
	s.Equal(1, out.View.Resources[1].Current, "prior projection is detached")
}

func (s *ClericFinalizeSuite) TestStatusProjectionStillRejectsCrossClassResources() {
	char, err := s.draft(s.classInput()).ToCharacter(context.Background(), "cleric-invalid-resource", events.NewEventBus())
	s.Require().NoError(err)
	char.resources[string(resources.Inspiration)] = char.resources[string(resources.HitDice)]
	out, err := char.StatusView(&StatusViewInput{})
	s.Require().ErrorContains(err, "resource inspiration is not a pool the rulebook gives this cleric")
	s.Nil(out, "invalid resources must not produce a partial sheet")
}

func (s *ClericFinalizeSuite) TestStabilizationPersistsWithoutHealingAndAllowsLaterDamageAndHealing() {
	ctx := context.Background()
	char, err := s.draft(s.classInput()).ToCharacter(ctx, "stabilize-cleric", events.NewEventBus())
	s.Require().NoError(err)
	char.ApplyDamage(ctx, &combat.ApplyDamageInput{
		Instances: []combat.DamageInstance{{Amount: char.GetMaxHitPoints(), Type: "slashing"}},
	})
	char.deathSaveState = &saves.DeathSaveState{Successes: 1, Failures: 2}
	markSaved(char)
	resourcesBefore := mustToData(s.T(), char).Resources
	s.True(char.CanStabilize())
	result, err := char.Stabilize()
	s.Require().NoError(err)
	s.Equal(combat.LifeStateDying, result.Before)
	s.Equal(combat.LifeStateStabilized, result.After)
	s.Zero(result.HitPoints)
	s.Zero(result.Progress.Successes)
	s.Zero(result.Progress.Failures)
	s.True(result.Progress.Stabilized)
	s.True(char.IsDirty())
	s.Equal(resourcesBefore, mustToData(s.T(), char).Resources)
	s.False(CanMakeDeathSave(char))
	s.True(combat.ParticipationFor(char.ParticipationView().LifeState).AutoPassesTurn)

	encoded, err := json.Marshal(mustToData(s.T(), char))
	s.Require().NoError(err)
	var stored Data
	s.Require().NoError(json.Unmarshal(encoded, &stored))
	bus := events.NewEventBus()
	loaded, err := LoadFromData(ctx, &stored, bus)
	s.Require().NoError(err)
	view, err := loaded.StatusView(&StatusViewInput{})
	s.Require().NoError(err)
	s.Equal(combat.LifeStateStabilized, view.View.LifeState)
	s.Zero(view.View.HitPoints.Current)
	s.True(loaded.CanStabilize(), "already stable remains eligible")
	repeated, err := loaded.Stabilize()
	s.Require().NoError(err)
	s.Equal(combat.LifeStateStabilized, repeated.Before)
	s.Equal(result.Progress, repeated.Progress)
	loaded.ApplyDamage(ctx, &combat.ApplyDamageInput{
		Instances: []combat.DamageInstance{{Amount: 1, Type: "slashing"}},
	})
	s.Equal(combat.LifeStateDying, loaded.ParticipationView().LifeState)
	s.Equal(1, loaded.GetDeathSaveState().Failures)
	s.Zero(loaded.GetDeathSaveState().Successes)
	s.True(result.Progress.Stabilized, "returned progress is detached")
	_, err = loaded.Stabilize()
	s.Require().NoError(err)
	s.Require().NoError(dnd5eEvents.HealingReceivedTopic.On(bus).Publish(ctx, dnd5eEvents.HealingReceivedEvent{
		TargetID: loaded.GetID(), Amount: 1, Source: "test-healing",
	}))
	s.Equal(combat.LifeStateConscious, loaded.ParticipationView().LifeState)
	s.False(loaded.CanStabilize())
}

func (s *ClericFinalizeSuite) TestStabilizationRejectsIneligibleRecipientsWithoutMutation() {
	for _, state := range []string{"conscious", "dead"} {
		s.Run(state, func() {
			char, err := s.draft(s.classInput()).ToCharacter(context.Background(), "invalid-stabilize", events.NewEventBus())
			s.Require().NoError(err)
			if state == "dead" {
				char.hitPoints = 0
				char.deathSaveState = &saves.DeathSaveState{Failures: 3, Dead: true}
			}
			markSaved(char)
			before := mustToData(s.T(), char)
			s.False(char.CanStabilize())
			out, err := char.Stabilize()
			s.Require().Error(err)
			s.Nil(out)
			after := mustToData(s.T(), char)
			// ToData stamps serialization time even when no game state changed.
			after.UpdatedAt = before.UpdatedAt
			s.Equal(before, after)
			s.False(char.IsDirty())
		})
	}
	var absent *Character
	s.False(absent.CanStabilize())
	out, err := absent.Stabilize()
	s.Require().Error(err)
	s.Nil(out)
}

func (s *ClericFinalizeSuite) TestExistingSheetDoesNotReceiveImplicitSpellGrantsOnLoad() {
	char, err := s.draft(s.classInput()).ToCharacter(context.Background(), "older-cleric", events.NewEventBus())
	s.Require().NoError(err)
	data := mustToData(s.T(), char)
	data.KnownSpells = nil
	delete(data.Resources, resources.SpellSlotLevel1)
	loaded, err := Load(context.Background(), data)
	s.Require().NoError(err)
	s.Empty(loaded.KnownSpells())
	s.NotContains(mustToData(s.T(), loaded).Resources, resources.SpellSlotLevel1)
}

func (s *ClericFinalizeSuite) TestChosenSpareTheDyingCompilesAfterDraftAndCharacterReload() {
	input := s.classInput()
	input.Choices.Cantrips = []spells.Spell{spells.SacredFlame, spells.SpareTheDying, spells.Guidance}
	draft := s.draft(input)
	raw, err := json.Marshal(draft.ToData())
	s.Require().NoError(err)
	var storedDraft DraftData
	s.Require().NoError(json.Unmarshal(raw, &storedDraft))
	char, err := LoadDraftFromData(&storedDraft).ToCharacter(context.Background(), "stabilizing-cleric", events.NewEventBus())
	s.Require().NoError(err)
	raw, err = json.Marshal(mustToData(s.T(), char))
	s.Require().NoError(err)
	var stored Data
	s.Require().NoError(json.Unmarshal(raw, &stored))
	loaded, err := Load(context.Background(), &stored)
	s.Require().NoError(err)
	s.Len(loaded.KnownCantrips(), 3)
	s.Contains(stored.KnownCantrips, refs.Spells.SpareTheDying().String())
	definition := loaded.CastDefinition(spells.SpareTheDying)
	s.Require().NotNil(definition)
	s.Require().NoError(definition.Validate())
	s.True(definition.Cast.Stabilize)
	s.Empty(definition.Cost.Pools)
	s.Equal(2, heldPool(loaded, resources.SpellSlotLevel1).Have)
	_, err = loaded.StatusView(&StatusViewInput{})
	s.NoError(err, "private-sheet projection accepts the normally finalized cleric")
}

func (s *ClericFinalizeSuite) TestChosenResistanceCompilesAfterDraftAndCharacterReload() {
	input := s.classInput()
	input.Choices.Cantrips = []spells.Spell{spells.SacredFlame, spells.Guidance, spells.Resistance}
	draft := s.draft(input)
	raw, err := json.Marshal(draft.ToData())
	s.Require().NoError(err)
	var storedDraft DraftData
	s.Require().NoError(json.Unmarshal(raw, &storedDraft))
	char, err := LoadDraftFromData(&storedDraft).ToCharacter(context.Background(), "resistant-cleric", events.NewEventBus())
	s.Require().NoError(err)
	raw, err = json.Marshal(mustToData(s.T(), char))
	s.Require().NoError(err)
	var stored Data
	s.Require().NoError(json.Unmarshal(raw, &stored))
	loaded, err := Load(context.Background(), &stored)
	s.Require().NoError(err)
	s.Len(loaded.KnownCantrips(), 3)
	s.Contains(stored.KnownCantrips, refs.Spells.Resistance().String())
	definition := loaded.CastDefinition(spells.Resistance)
	s.Require().NotNil(definition)
	s.Require().NoError(definition.Validate())
	s.Nil(definition.Cast.Save, "the saving throw the die joins is the saver's own, not this cast's gate")
	s.NotNil(definition.Cast.Concentrating, "resistance is held by concentration")
	s.Empty(definition.Cost.Pools)
	_, err = loaded.StatusView(&StatusViewInput{})
	s.NoError(err, "private-sheet projection accepts the normally finalized cleric")
}

func (s *ClericFinalizeSuite) TestChosenTollTheDeadCompilesAfterDraftAndCharacterReload() {
	input := s.classInput()
	input.Choices.Cantrips = []spells.Spell{spells.SacredFlame, spells.Guidance, spells.TollTheDead}
	draft := s.draft(input)
	raw, err := json.Marshal(draft.ToData())
	s.Require().NoError(err)
	var storedDraft DraftData
	s.Require().NoError(json.Unmarshal(raw, &storedDraft))
	char, err := LoadDraftFromData(&storedDraft).ToCharacter(context.Background(), "tolling-cleric", events.NewEventBus())
	s.Require().NoError(err)
	raw, err = json.Marshal(mustToData(s.T(), char))
	s.Require().NoError(err)
	var stored Data
	s.Require().NoError(json.Unmarshal(raw, &stored))
	loaded, err := Load(context.Background(), &stored)
	s.Require().NoError(err)
	s.Len(loaded.KnownCantrips(), 3)
	s.Contains(stored.KnownCantrips, refs.Spells.TollTheDead().String())
	definition := loaded.CastDefinition(spells.TollTheDead)
	s.Require().NotNil(definition)
	s.Require().NoError(definition.Validate())
	s.Require().NotNil(definition.Cast.Save)
	s.Equal([]abilities.Ability{abilities.WIS}, definition.Cast.Save.Abilities)
	s.Require().Len(definition.Cast.Damage, 1)
	s.Equal("1d8", definition.Cast.Damage[0].Dice)
	s.Require().Len(definition.Cast.DamageIfInjured, 1)
	s.Equal("1d12", definition.Cast.DamageIfInjured[0].Dice)
	s.Empty(definition.Cost.Pools)
	_, err = loaded.StatusView(&StatusViewInput{})
	s.NoError(err, "private-sheet projection accepts the normally finalized cleric")
}

func (s *ClericFinalizeSuite) TestChosenWordOfRadianceCompilesAfterDraftAndCharacterReload() {
	input := s.classInput()
	input.Choices.Cantrips = []spells.Spell{spells.SacredFlame, spells.Guidance, spells.WordOfRadiance}
	draft := s.draft(input)
	raw, err := json.Marshal(draft.ToData())
	s.Require().NoError(err)
	var storedDraft DraftData
	s.Require().NoError(json.Unmarshal(raw, &storedDraft))
	char, err := LoadDraftFromData(&storedDraft).ToCharacter(context.Background(), "radiant-cleric", events.NewEventBus())
	s.Require().NoError(err)
	raw, err = json.Marshal(mustToData(s.T(), char))
	s.Require().NoError(err)
	var stored Data
	s.Require().NoError(json.Unmarshal(raw, &stored))
	loaded, err := Load(context.Background(), &stored)
	s.Require().NoError(err)
	s.Len(loaded.KnownCantrips(), 3)
	s.Contains(stored.KnownCantrips, refs.Spells.WordOfRadiance().String())
	definition := loaded.CastDefinition(spells.WordOfRadiance)
	s.Require().NotNil(definition)
	s.Require().NoError(definition.Validate())
	s.Require().NotNil(definition.Cast.Save)
	s.Equal([]abilities.Ability{abilities.CON}, definition.Cast.Save.Abilities)
	s.Require().Len(definition.Cast.Damage, 1)
	s.Equal("1d6", definition.Cast.Damage[0].Dice)
	s.Equal(1, definition.Cast.MinTargets)
	s.Equal(32, definition.Cast.MaxTargets)
	s.Empty(definition.Cost.Pools)
	_, err = loaded.StatusView(&StatusViewInput{})
	s.NoError(err, "private-sheet projection accepts the normally finalized cleric")
}

func (s *ClericFinalizeSuite) TestKnownSacredFlameUsesTheClericsWisdomAfterReload() {
	draft := s.draft(s.classInput())
	char, err := draft.ToCharacter(context.Background(), "sacred-flame-cleric", events.NewEventBus())
	s.Require().NoError(err)
	loaded, err := LoadFromData(context.Background(), mustToData(s.T(), char), events.NewEventBus())
	s.Require().NoError(err)
	s.Equal(13, loaded.SpellSaveDC(), "8 + level-one proficiency 2 + Wisdom 16 modifier 3")

	var supported []string
	for _, known := range loaded.KnownCantrips() {
		definition := spells.CastDefinition(spells.CastDefinitionInput{Spell: spells.Spell(known.ID), SpellSaveDC: loaded.SpellSaveDC()})
		if definition == nil {
			continue
		}
		supported = append(supported, definition.Ref.String())
		s.Require().NoError(definition.Validate())
		s.Require().NotNil(definition.Cast)
		if definition.Cast.Save == nil {
			// Guidance is supported content now too, and carries no save DC —
			// this loop's DC assertion below is Sacred Flame's own check.
			continue
		}
		s.Equal(13, definition.Cast.Save.DC.DC(saves.DCInput{}))
	}
	s.ElementsMatch([]string{refs.Spells.SacredFlame().String(), refs.Spells.Guidance().String()}, supported,
		"Light remains an unsupported choice; Sacred Flame and Guidance are executable content")
	s.Len(loaded.KnownCantrips(), 3, "unsupported choices remain known")
}

func (s *ClericFinalizeSuite) TestInvalidChoicesCannotFinalize() {
	for _, tc := range []struct {
		name   string
		change func(*SetClassInput)
	}{
		{"missing domain", func(in *SetClassInput) { in.SubclassID = "" }},
		{"wrong class domain", func(in *SetClassInput) { in.SubclassID = classes.Subclass("champion") }},
		{"missing cantrip", func(in *SetClassInput) { in.Choices.Cantrips = in.Choices.Cantrips[:2] }},
		{"missing spells", func(in *SetClassInput) { in.Choices.Spells = nil }},
		{"missing spell", func(in *SetClassInput) { in.Choices.Spells = in.Choices.Spells[:2] }},
		{"unsupported spell", func(in *SetClassInput) { in.Choices.Spells[0] = spells.DetectMagic }},
		{"wrong class spell", func(in *SetClassInput) { in.Choices.Spells[0] = spells.Thunderwave }},
		{"duplicate spell", func(in *SetClassInput) { in.Choices.Spells[1] = in.Choices.Spells[0] }},
		{"wrong class cantrip", func(in *SetClassInput) { in.Choices.Cantrips[0] = spells.FireBolt }},
		{"invalid skill", func(in *SetClassInput) { in.Choices.Skills[0] = skills.Athletics }},
		{"duplicate skill", func(in *SetClassInput) { in.Choices.Skills[1] = in.Choices.Skills[0] }},
		{"duplicate cantrip", func(in *SetClassInput) { in.Choices.Cantrips[1] = in.Choices.Cantrips[0] }},
		{"missing equipment", func(in *SetClassInput) { in.Choices.Equipment = in.Choices.Equipment[:4] }},
		{"untrained warhammer", func(in *SetClassInput) { in.Choices.Equipment[0].OptionID = choices.ClericWeaponWarhammer }},
	} {
		s.Run(tc.name, func() {
			input := s.classInput()
			tc.change(input)
			draft := s.draft(input)
			s.False(draft.IsClassComplete())
			_, err := draft.ToCharacter(context.Background(), "invalid-cleric", events.NewEventBus())
			s.Require().Error(err)
		})
	}
}

func (s *ClericFinalizeSuite) TestEquipmentAlternativesAndLegacyLifeChoice() {
	input := s.classInput()
	input.Choices.Equipment[1].OptionID = "cleric-armor-life"
	input.Choices.Equipment[2].OptionID = choices.ClericSecondarySimple
	input.Choices.Equipment[2].CategorySelections = []shared.EquipmentID{weapons.Dagger}
	input.Choices.Equipment[3].OptionID = choices.ClericPackPriest
	draft := s.draft(input)
	s.True(draft.IsClassComplete())
	char, err := draft.ToCharacter(context.Background(), "legacy-cleric", events.NewEventBus())
	s.Require().NoError(err)
	carried := map[string]int{}
	for _, item := range mustToData(s.T(), char).Inventory {
		carried[item.ID] += item.Quantity
	}
	s.Equal(1, carried[string(armor.ChainMail)])
	s.Equal(1, carried[string(armor.Shield)])
	s.Equal(1, carried[string(weapons.Dagger)])
	s.Zero(carried[string(weapons.LightCrossbow)])
	s.Zero(carried["bolts-20"])
}

func (s *ClericFinalizeSuite) TestReplacingClassAndDomainReplacesTheirGrants() {
	draft := s.draft(s.classInput())
	light := s.classInput()
	light.SubclassID = classes.LightDomain
	light.Choices.Cantrips = []spells.Spell{spells.SacredFlame, spells.Guidance, spells.Resistance}
	light.Choices.Equipment[1].OptionID = choices.ClericArmorScale
	s.Require().NoError(draft.SetClass(light))
	char, err := draft.ToCharacter(context.Background(), "light-cleric", events.NewEventBus())
	s.Require().NoError(err)
	s.NotContains(mustToData(s.T(), char).ArmorProficiencies, proficiencies.ArmorHeavy)
	s.Equal(classes.LightDomain, mustToData(s.T(), char).SubclassID)

	fighter := &SetClassInput{ClassID: classes.Fighter, Choices: ClassChoices{
		Skills: []skills.Skill{skills.Athletics, skills.Perception},
	}}
	s.Require().NoError(draft.SetClass(fighter))
	s.Empty(draft.Subclass())
	for _, choice := range draft.ToData().Choices {
		if choice.Source == shared.SourceClass {
			s.Empty(choice.SpellSelection, "cleric cantrips must not survive a class change")
			s.NotContains(string(choice.ChoiceID), "cleric")
		}
	}
	s.Require().NoError(draft.SetClass(s.classInput()))
	char, err = draft.ToCharacter(context.Background(), "cleric-again", events.NewEventBus())
	s.Require().NoError(err)
	s.Len(mustToData(s.T(), char).ArmorProficiencies, 4)
	s.Len(mustToData(s.T(), char).KnownCantrips, 3)
}

func TestClericFinalizeSuite(t *testing.T) { suite.Run(t, new(ClericFinalizeSuite)) }

func (s *ClericFinalizeSuite) TestGuidingBoltCompilesFromNativeClericAfterReload() {
	c, err := s.draft(s.classInput()).ToCharacter(context.Background(), "cleric-bolt", events.NewEventBus())
	s.Require().NoError(err)
	c, err = Load(context.Background(), mustToData(s.T(), c))
	s.Require().NoError(err)
	d := c.CastDefinition(spells.GuidingBolt)
	s.Require().NotNil(d)
	s.Require().NoError(d.Validate())
	s.Equal(5, d.Cast.Attack.AttackBonus, "Wisdom 16 plus proficiency 2")
	s.Nil(d.Cast.Attack.Ability, "spellcasting modifier must not be added to radiant damage")
	s.Equal("4d6", d.Cast.Attack.Damage[0].Dice)
	_, err = c.StatusView(&StatusViewInput{})
	s.NoError(err)
}

func (s *ClericFinalizeSuite) TestInflictWoundsCompilesFromNativeClericAfterReload() {
	c, err := s.draft(s.classInput()).ToCharacter(context.Background(), "cleric-bolt", events.NewEventBus())
	s.Require().NoError(err)
	c, err = Load(context.Background(), mustToData(s.T(), c))
	s.Require().NoError(err)
	d := c.CastDefinition(spells.InflictWounds)
	s.Require().NotNil(d)
	s.Require().NoError(d.Validate())
	s.Equal(5, d.Cast.Attack.AttackBonus, "Wisdom 16 plus proficiency 2")
	s.Nil(d.Cast.Attack.Ability, "spellcasting modifier must not be added to necrotic damage")
	s.Equal("3d10", d.Cast.Attack.Damage[0].Dice)
	_, err = c.StatusView(&StatusViewInput{})
	s.NoError(err)
}

func (s *ClericFinalizeSuite) TestShieldOfFaithCompilesFromNativeClericAfterReload() {
	c, err := s.draft(s.classInput()).ToCharacter(context.Background(), "cleric-faith", events.NewEventBus())
	s.Require().NoError(err)
	c, err = Load(context.Background(), mustToData(s.T(), c))
	s.Require().NoError(err)
	d := c.CastDefinition(spells.ShieldOfFaith)
	s.Require().NotNil(d)
	s.Require().NoError(d.Validate())
	s.Equal(combat.SpellCastingBonusAction, d.Cast.Casting.Time)
	_, err = c.StatusView(&StatusViewInput{})
	s.NoError(err)
}

func (s *ClericFinalizeSuite) TestFourPreparationsPlusLifeDomainGrantsSurviveReload() {
	input := s.classInput()
	input.Choices.Spells = []spells.Spell{spells.GuidingBolt, spells.InflictWounds, spells.ShieldOfFaith, spells.HealingWord}
	c, err := s.draft(input).ToCharacter(context.Background(), "prepared-cleric", events.NewEventBus())
	s.Require().NoError(err)
	loaded, err := Load(context.Background(), mustToData(s.T(), c))
	s.Require().NoError(err)
	s.Len(loaded.KnownSpells(), 6)
	s.ElementsMatch([]string{
		refs.Spells.GuidingBolt().String(), refs.Spells.InflictWounds().String(),
		refs.Spells.ShieldOfFaith().String(), refs.Spells.HealingWord().String(),
		refs.Spells.Bless().String(), refs.Spells.CureWounds().String(),
	}, mustToData(s.T(), loaded).KnownSpells)
	for _, choice := range mustToData(s.T(), loaded).Levels[0].Choices {
		if choice.Category == shared.ChoiceSpells {
			s.ElementsMatch(input.Choices.Spells, choice.SpellSelection)
			s.Len(choice.SpellSelection, 4, "domain spells never become preparation choices")
		}
	}
	_, err = loaded.StatusView(&StatusViewInput{})
	s.NoError(err)
}

func (s *ClericFinalizeSuite) TestPreparationCountAndAutomaticGrantCannotBeSpentAsChoices() {
	for _, prepared := range [][]spells.Spell{
		{spells.Bane, spells.Command, spells.HealingWord},
		{spells.Bane, spells.Command, spells.HealingWord, spells.Sanctuary, spells.GuidingBolt},
		{spells.Bless, spells.Command, spells.HealingWord, spells.Sanctuary},
		{spells.Bane, spells.Bane, spells.HealingWord, spells.Sanctuary},
	} {
		draft := s.draft(s.classInput())
		invalid := s.classInput()
		invalid.Choices.Spells = prepared
		err := draft.SetClass(invalid)
		if err == nil {
			_, err = draft.ToCharacter(context.Background(), "invalid-preparation", events.NewEventBus())
		}
		s.Error(err)
	}
}

func (s *ClericFinalizeSuite) TestLightDomainAddsDeferredLightBeyondThreeCantrips() {
	input := s.classInput()
	input.SubclassID = classes.LightDomain
	input.Choices.Equipment[1].OptionID = choices.ClericArmorScale
	input.Choices.Cantrips = []spells.Spell{spells.Guidance, spells.SacredFlame, spells.Resistance}
	c, err := s.draft(input).ToCharacter(context.Background(), "light-domain", events.NewEventBus())
	s.Require().NoError(err)
	loaded, err := Load(context.Background(), mustToData(s.T(), c))
	s.Require().NoError(err)
	s.Len(loaded.KnownCantrips(), 4)
	s.Contains(mustToData(s.T(), loaded).KnownCantrips, refs.Spells.Light().String())
	s.Nil(loaded.CastDefinition(spells.Light), "Light awaits object targeting, not a no-op cast")
	s.Len(loaded.KnownSpells(), 6)
	s.Contains(mustToData(s.T(), loaded).KnownSpells, refs.Spells.BurningHands().String())
	s.Contains(mustToData(s.T(), loaded).KnownSpells, refs.Spells.FaerieFire().String())
	s.NotContains(mustToData(s.T(), loaded).KnownSpells, refs.Spells.CureWounds().String())
}

func (s *ClericFinalizeSuite) TestWarProficienciesSurviveCreationReloadAndDriveAttacks() {
	input := s.classInput()
	input.SubclassID = classes.WarDomain
	draft := s.draft(input)
	encoded, err := json.Marshal(draft.ToData())
	s.Require().NoError(err)
	var saved DraftData
	s.Require().NoError(json.Unmarshal(encoded, &saved))
	char, err := LoadDraftFromData(&saved).ToCharacter(context.Background(), "war-cleric", events.NewEventBus())
	s.Require().NoError(err)
	encoded, err = json.Marshal(mustToData(s.T(), char))
	s.Require().NoError(err)
	var stored Data
	s.Require().NoError(json.Unmarshal(encoded, &stored))
	loaded, err := LoadFromData(context.Background(), &stored, events.NewEventBus())
	s.Require().NoError(err)
	loadedData := mustToData(s.T(), loaded)
	s.ElementsMatch([]proficiencies.Armor{
		proficiencies.ArmorLight, proficiencies.ArmorMedium, proficiencies.ArmorShields, proficiencies.ArmorHeavy,
	}, loadedData.ArmorProficiencies)
	s.ElementsMatch([]proficiencies.Weapon{proficiencies.WeaponSimple, proficiencies.WeaponMartial},
		loadedData.WeaponProficiencies)
	for _, id := range []shared.EquipmentID{weapons.Longsword, weapons.Longbow, weapons.Mace} {
		weapon, err := weapons.GetByID(id)
		s.Require().NoError(err)
		s.True(loaded.IsProficientWith(&weapon), string(id))
	}
	// Exercise the attack compiler with a martial melee weapon, then a ranged
	// one; the persisted proficiency must contribute +2 to accuracy only.
	for _, id := range []shared.EquipmentID{weapons.Longsword, weapons.Longbow} {
		attackData := mustToData(s.T(), loaded)
		attackData.Inventory = append(attackData.Inventory, InventoryItemData{Type: shared.EquipmentTypeWeapon, ID: string(id), Quantity: 1})
		attackData.EquipmentSlots = EquipmentSlots{SlotMainHand: string(id)}
		loaded, err = LoadFromData(context.Background(), attackData, events.NewEventBus())
		s.Require().NoError(err)
		trained, err := AssembleAttack(loaded, &AssembleAttackInput{Slot: SlotMainHand})
		s.Require().NoError(err)
		loaded.weaponProficiencies = []proficiencies.Weapon{proficiencies.WeaponSimple}
		untrained, err := AssembleAttack(loaded, &AssembleAttackInput{Slot: SlotMainHand})
		s.Require().NoError(err)
		s.Equal(2, trained.Attack.AttackBonus-untrained.Attack.AttackBonus)
		s.Equal(trained.Attack.Damage, untrained.Attack.Damage)
		loaded.weaponProficiencies = stored.WeaponProficiencies
	}
	// Switching away before finalization must not leak War's proficiencies.
	life := s.classInput()
	s.Require().NoError(draft.SetClass(life))
	char, err = draft.ToCharacter(context.Background(), "life-cleric", events.NewEventBus())
	s.Require().NoError(err)
	s.NotContains(mustToData(s.T(), char).WeaponProficiencies, proficiencies.WeaponMartial)
}

func (s *ClericFinalizeSuite) TestNYIDomainGrantsSurviveCreationAndReloadWithoutCasts() {
	for _, tc := range []struct {
		domain classes.Subclass
		grants []spells.Spell
	}{
		{classes.LightDomain, []spells.Spell{spells.Light}},
		{classes.TrickeryDomain, []spells.Spell{spells.CharmPerson, spells.DisguiseSelf}},
		{classes.KnowledgeDomain, []spells.Spell{spells.Identify}},
	} {
		s.Run(string(tc.domain), func() {
			in := s.classInput()
			in.SubclassID = tc.domain
			in.Choices.Cantrips = []spells.Spell{spells.SacredFlame, spells.Guidance, spells.Resistance}
			in.Choices.Spells = []spells.Spell{spells.Bane, spells.HealingWord, spells.Sanctuary, spells.GuidingBolt}
			if tc.domain == classes.KnowledgeDomain {
				in.Choices.SubclassChoices = knowledgeChoices()
			}
			draft := s.draft(in)
			c, err := draft.ToCharacter(context.Background(), "nyi-cleric", events.NewEventBus())
			s.Require().NoError(err)
			c, err = Load(context.Background(), mustToData(s.T(), c))
			s.Require().NoError(err)
			data := mustToData(s.T(), c)
			all := slices.Concat(data.KnownCantrips, data.KnownSpells)
			for _, id := range tc.grants {
				s.Contains(all, refs.Spells.ByID(id).String())
				s.Nil(c.CastDefinition(id))
			}
		})
	}
}

func knowledgeChoices() []choices.Submission {
	return []choices.Submission{
		{Category: shared.ChoiceSkills, ChoiceID: "cleric-knowledge-skills", Values: []shared.SelectionID{skills.Arcana, skills.History}},
		{Category: shared.ChoiceLanguages, ChoiceID: "cleric-knowledge-languages", Values: []shared.SelectionID{languages.Elvish, languages.Gnomish}},
	}
}

func (s *ClericFinalizeSuite) TestKnowledgeGrantsPersistAndOnlyChosenSkillsDouble() {
	in := s.classInput()
	in.SubclassID = classes.KnowledgeDomain
	in.Choices.Spells = []spells.Spell{spells.Bane, spells.HealingWord, spells.Sanctuary, spells.GuidingBolt}
	in.Choices.SubclassChoices = knowledgeChoices()
	draft := s.draft(in)
	s.True(draft.IsClassComplete())
	encoded, err := json.Marshal(draft.ToData())
	s.Require().NoError(err)
	var stored DraftData
	s.Require().NoError(json.Unmarshal(encoded, &stored))
	c, err := LoadDraftFromData(&stored).ToCharacter(context.Background(), "knowledge", events.NewEventBus())
	s.Require().NoError(err)
	c, err = Load(context.Background(), mustToData(s.T(), c))
	s.Require().NoError(err)
	for _, skill := range []skills.Skill{skills.Arcana, skills.History} {
		s.Equal(shared.Expert, mustToData(s.T(), c).Skills[skill])
		s.Equal(c.GetAbilityModifier(abilities.INT)+2*c.ProficiencyBonus(), c.GetSkillModifier(skill))
	}
	s.Equal(shared.Proficient, mustToData(s.T(), c).Skills[skills.Religion])
	s.Equal(c.GetAbilityModifier(abilities.INT)+c.ProficiencyBonus(), c.GetSkillModifier(skills.Religion))
	s.ElementsMatch([]languages.Language{
		languages.Common, languages.Dwarvish, languages.Elvish, languages.Gnomish,
	}, mustToData(s.T(), c).Languages)
	s.Contains(mustToData(s.T(), c).KnownSpells, refs.Spells.Command().String())
	s.Contains(mustToData(s.T(), c).KnownSpells, refs.Spells.Identify().String())
	s.Require().NoError(draft.SetClass(s.classInput()))
	c, err = draft.ToCharacter(context.Background(), "life", events.NewEventBus())
	s.Require().NoError(err)
	s.NotContains(mustToData(s.T(), c).Skills, skills.Arcana)
	s.NotContains(mustToData(s.T(), c).Languages, languages.Elvish)
}

func (s *ClericFinalizeSuite) TestKnowledgeInvalidChoicesCannotFinalize() {
	for _, kind := range []string{"duplicate skills", "foreign skill", "duplicate languages", "unknown language", "secret language", "missing languages"} {
		s.Run(kind, func() {
			in := s.classInput()
			in.SubclassID = classes.KnowledgeDomain
			in.Choices.Spells = []spells.Spell{spells.Bane, spells.HealingWord, spells.Sanctuary, spells.GuidingBolt}
			in.Choices.SubclassChoices = knowledgeChoices()
			switch kind {
			case "duplicate skills":
				in.Choices.SubclassChoices[0].Values = []shared.SelectionID{skills.Arcana, skills.Arcana}
			case "foreign skill":
				in.Choices.SubclassChoices[0].Values[0] = skills.Athletics
			case "duplicate languages":
				in.Choices.SubclassChoices[1].Values = []shared.SelectionID{languages.Elvish, languages.Elvish}
			case "unknown language":
				in.Choices.SubclassChoices[1].Values[0] = "fake"
			case "secret language":
				in.Choices.SubclassChoices[1].Values[0] = languages.ThievesCant
			case "missing languages":
				in.Choices.SubclassChoices = in.Choices.SubclassChoices[:1]
			}
			draft := s.draft(in)
			s.False(draft.IsClassComplete())
			_, err := draft.ToCharacter(context.Background(), "invalid", events.NewEventBus())
			s.Error(err)
		})
	}
}

func (s *ClericFinalizeSuite) TestKnowledgeRejectsAlreadyKnownLanguageAndForeignChoice() {
	in := s.classInput()
	in.SubclassID = classes.KnowledgeDomain
	in.Choices.Spells = []spells.Spell{spells.Bane, spells.HealingWord, spells.Sanctuary, spells.GuidingBolt}
	in.Choices.SubclassChoices = knowledgeChoices()
	in.Choices.SubclassChoices[1].Values[0] = languages.Dwarvish // human's existing choice
	draft := s.draft(in)
	_, err := draft.ToCharacter(context.Background(), "duplicate-language", events.NewEventBus())
	s.EqualError(err, "Dwarvish is chosen twice (Human and Knowledge Domain); choose another",
		"one judge names both sources (rpg-project#2077)")
	in.Choices.SubclassChoices[0].ChoiceID = "cleric-skills"
	s.Error(draft.SetClass(in))
	in = s.classInput()
	in.Choices.SubclassChoices = knowledgeChoices()
	s.Error(draft.SetClass(in), "Life cannot submit Knowledge's choices")
}

func (s *ClericFinalizeSuite) TestLightWardingFlareLifecycle() {
	input := s.classInput()
	input.SubclassID = classes.LightDomain
	input.Choices.Cantrips = []spells.Spell{spells.Guidance, spells.SacredFlame, spells.Resistance}
	input.Choices.Equipment[1].OptionID = choices.ClericArmorScale
	char, err := s.draft(input).ToCharacter(context.Background(), "light-flare", events.NewEventBus())
	s.Require().NoError(err)
	s.assertOneCount(char, "warding_flare", resources.WardingFlare, "Warding Flare")
	data := mustToData(s.T(), char)
	loaded, err := LoadFromData(context.Background(), data, events.NewEventBus())
	s.Require().NoError(err)
	s.Require().NoError(restErr(loaded.LongRest(context.Background())))
	s.Equal(2, heldPool(loaded, resources.SpellSlotLevel1).Have)
	s.NotContains(data.ArmorProficiencies, proficiencies.ArmorHeavy)
	s.NotContains(data.WeaponProficiencies, proficiencies.WeaponMartial)
}

func (s *ClericFinalizeSuite) natureInput(cantrip spells.Spell) *SetClassInput {
	in := s.classInput()
	in.SubclassID = classes.NatureDomain
	in.Choices.SubclassChoices = []choices.Submission{
		{Category: shared.ChoiceSkills, ChoiceID: choices.ClericNatureSkill, Values: []shared.SelectionID{skills.Survival}},
		{Category: shared.ChoiceCantrips, ChoiceID: choices.ClericNatureCantrip, Values: []shared.SelectionID{cantrip}},
	}
	return in
}

func (s *ClericFinalizeSuite) TestNatureCreationGrantsPersistAndProject() {
	for _, spell := range []spells.Spell{spells.Shillelagh, spells.PoisonSpray, spells.Thornwhip, spells.Druidcraft, spells.Mending, spells.Resistance, spells.Guidance} {
		s.Run(string(spell), func() {
			in := s.natureInput(spell)
			in.Choices.Cantrips = []spells.Spell{spells.SacredFlame, spells.Light, spells.Thaumaturgy}
			draft := s.draft(in)
			s.True(draft.IsClassComplete())
			blob, err := json.Marshal(draft.ToData())
			s.Require().NoError(err)
			var saved DraftData
			s.Require().NoError(json.Unmarshal(blob, &saved))
			c, err := LoadDraftFromData(&saved).ToCharacter(context.Background(), "nature", events.NewEventBus())
			s.Require().NoError(err)
			blob, err = json.Marshal(mustToData(s.T(), c))
			s.Require().NoError(err)
			var stored Data
			s.Require().NoError(json.Unmarshal(blob, &stored))
			c, err = LoadFromData(context.Background(), &stored, events.NewEventBus())
			s.Require().NoError(err)
			data := mustToData(s.T(), c)
			s.Contains(data.ArmorProficiencies, proficiencies.ArmorHeavy)
			s.NotContains(data.WeaponProficiencies, proficiencies.WeaponMartial)
			s.Equal(shared.Proficient, data.Skills[skills.Survival])
			s.Equal(c.GetAbilityModifier(abilities.WIS)+c.ProficiencyBonus(), c.GetSkillModifier(skills.Survival))
			s.Len(data.KnownCantrips, 4)
			s.Contains(data.KnownCantrips, refs.Spells.ByID(string(spell)).String())
			s.Contains(data.KnownSpells, refs.Spells.AnimalFriendship().String())
			s.Contains(data.KnownSpells, refs.Spells.SpeakWithAnimals().String())
			s.Len(data.KnownSpells, 6, "four preparations plus two domain spells")
			_, err = c.StatusView(&StatusViewInput{})
			s.Require().NoError(err)
			s.Equal(2, heldPool(c, resources.SpellSlotLevel1).Max)
			s.Require().NoError(restErr(c.LongRest(context.Background())))
			_, err = c.StatusView(&StatusViewInput{})
			s.Require().NoError(err)
			s.Require().NoError(draft.SetClass(s.classInput()))
			changed, err := draft.ToCharacter(context.Background(), "life", events.NewEventBus())
			s.Require().NoError(err)
			s.NotContains(mustToData(s.T(), changed).Skills, skills.Survival)
			s.Len(mustToData(s.T(), changed).KnownCantrips, 3)
		})
	}
}

func (s *ClericFinalizeSuite) TestNatureRejectsMissingForeignAndDuplicateBonusPicks() {
	for _, kind := range []string{"missing cantrip", "missing skill", "foreign cantrip", "foreign skill", "duplicate cantrip", "two druid cantrips", "four cleric cantrips"} {
		s.Run(kind, func() {
			in := s.natureInput(spells.Thornwhip)
			switch kind {
			case "missing cantrip":
				in.Choices.SubclassChoices = in.Choices.SubclassChoices[:1]
			case "missing skill":
				in.Choices.SubclassChoices = in.Choices.SubclassChoices[1:]
			case "foreign cantrip":
				in.Choices.SubclassChoices[1].Values = []shared.SelectionID{spells.SacredFlame}
			case "foreign skill":
				in.Choices.SubclassChoices[0].Values = []shared.SelectionID{skills.Athletics}
			case "duplicate cantrip":
				in.Choices.SubclassChoices[1].Values = []shared.SelectionID{spells.Guidance}
			case "two druid cantrips":
				in.Choices.SubclassChoices[1].Values = []shared.SelectionID{spells.Thornwhip, spells.Shillelagh}
			case "four cleric cantrips":
				in.Choices.Cantrips = append(in.Choices.Cantrips, spells.Resistance)
			}
			draft := s.draft(in)
			s.False(draft.IsClassComplete())
			_, err := draft.ToCharacter(context.Background(), "invalid", events.NewEventBus())
			s.Error(err)
		})
	}
}

// The Tempest Domain's row is on the sheet, pinned here rather than only
// by the regenerable creation golden (rpg-project#2083): heavy armour,
// martial weapons, Wrath of the Storm, and its status recording that
// feature as its origin.
func (s *ClericFinalizeSuite) TestTheTempestDomainsRowIsOnTheSheet() {
	input := s.classInput()
	input.SubclassID = classes.TempestDomain
	c, err := s.draft(input).ToCharacter(context.Background(), "tempest-cleric", events.NewEventBus())
	s.Require().NoError(err)
	data := mustToData(s.T(), c)
	s.Contains(data.ArmorProficiencies, proficiencies.ArmorHeavy)
	s.Contains(data.WeaponProficiencies, proficiencies.WeaponMartial)
	s.domainReactionHeld(c, refs.Features.WrathOfTheStorm())
}

// The Light Domain's feature is on the sheet, and its status records it.
func (s *ClericFinalizeSuite) TestTheLightDomainsFeatureIsOnTheSheet() {
	input := s.classInput()
	input.SubclassID = classes.LightDomain
	input.Choices.Equipment[1].OptionID = choices.ClericArmorScale
	input.Choices.Cantrips = []spells.Spell{spells.Guidance, spells.SacredFlame, spells.Resistance}
	c, err := s.draft(input).ToCharacter(context.Background(), "light-cleric", events.NewEventBus())
	s.Require().NoError(err)
	data := mustToData(s.T(), c)
	s.NotContains(data.ArmorProficiencies, proficiencies.ArmorHeavy, "Light gives no heavy armour")
	s.NotContains(data.WeaponProficiencies, proficiencies.WeaponMartial, "nor martial weapons")
	s.domainReactionHeld(c, refs.Features.WardingFlare())
}

// domainReactionHeld is feature held by c, and its status held recording
// the feature as where it came from.
func (s *ClericFinalizeSuite) domainReactionHeld(c *Character, feature *core.Ref) {
	s.Contains(featureRefs(c), feature.String())
	from := status.OriginOfRef(feature).String()
	held := slices.ContainsFunc(c.Statuses(), func(st status.Data) bool {
		recorded, _ := st.With[status.FromHole].(string)
		return st.ID == feature.ID && recorded == from
	})
	s.True(held, "%s is held from %s", feature.ID, from)
}
