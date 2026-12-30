// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"

	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/backgrounds"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character/choices"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/languages"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/races"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resources"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/skills"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
)

// EveryPoolFromARowTestSuite holds every class pool on the sheet coming from
// a row: rage, Second Wind, Action Surge, Bardic Inspiration, ki and hit
// dice are built, met at a new level and sized on load from the row's rule,
// never from a per-class case or a saved maximum.
type EveryPoolFromARowTestSuite struct {
	suite.Suite

	ctx context.Context
	bus events.EventBus
}

func (s *EveryPoolFromARowTestSuite) SetupTest() {
	s.ctx = context.Background()
	s.bus = events.NewEventBus()
}

func TestEveryPoolFromARowSuite(t *testing.T) {
	suite.Run(t, new(EveryPoolFromARowTestSuite))
}

// newBardDraft is a level 1 bard draft with the given Charisma, through the
// public path.
func newBardDraft(t *testing.T, charisma int) *Draft {
	t.Helper()
	draft, err := NewDraft(&DraftConfig{ID: "bard-draft", PlayerID: "player-1"})
	require.NoError(t, err)

	require.NoError(t, draft.SetName(&SetNameInput{Name: "Scanlan"}))
	require.NoError(t, draft.SetRace(&SetRaceInput{
		RaceID:  races.Human,
		Choices: RaceChoices{Languages: []languages.Language{languages.Dwarvish}},
	}))
	require.NoError(t, draft.SetClass(&SetClassInput{
		ClassID: classes.Bard,
		Choices: ClassChoices{
			Skills:   []skills.Skill{skills.Performance, skills.Persuasion, skills.Deception},
			Tools:    []shared.SelectionID{"lute", "flute", "drum"},
			Cantrips: []shared.SelectionID{spells.TrueStrike, spells.ViciousMockery},
			Spells: []spells.Spell{
				spells.Bane, spells.Thunderwave, spells.DissonantWhispers, spells.Command,
			},
			Equipment: []EquipmentChoiceSelection{
				{ChoiceID: choices.BardWeaponsPrimary, OptionID: choices.BardWeaponRapier},
				{ChoiceID: choices.BardPack, OptionID: choices.BardPackDiplomat},
				{ChoiceID: choices.BardInstrument, OptionID: choices.BardInstrumentLute},
			},
		},
	}))
	require.NoError(t, draft.SetBackground(&SetBackgroundInput{BackgroundID: backgrounds.Hermit}))
	require.NoError(t, draft.SetAbilityScores(&SetAbilityScoresInput{
		Scores: shared.AbilityScores{
			abilities.STR: 8, abilities.DEX: 14, abilities.CON: 13,
			abilities.INT: 10, abilities.WIS: 12, abilities.CHA: charisma,
		},
		Method: "standard-array",
	}))
	return draft
}

// holds reports whether the character's sheet holds the pool. GetResource
// never answers nil, so existence is read from the sheet's resource data.
func holds(char *Character, key coreResources.ResourceKey) bool {
	_, ok := char.GetResourceData()[key]
	return ok
}

// hitDicePool is the hit dice pool a character of characterLevel holds,
// built from the row every class brings, full.
func hitDicePool(t *testing.T, characterID string, characterLevel int) *combat.RecoverableResource {
	t.Helper()
	for _, pool := range classes.GetPoolsForLevel(classes.Fighter, 1) {
		if pool.Key == resources.HitDice {
			return newRowPool(characterID, pool, classes.PoolSizeInput{ClassLevel: 1, CharacterLevel: characterLevel})
		}
	}
	require.FailNow(t, "no hit dice row")
	return nil
}

func (s *EveryPoolFromARowTestSuite) bard(charisma int) *Character {
	char, err := newBardDraft(s.T(), charisma).ToCharacter(s.ctx, "row-bard", s.bus)
	s.Require().NoError(err)
	return char
}

// advanceTo takes the character's next levels in class up to level, with no
// choices asked.
func (s *EveryPoolFromARowTestSuite) advanceTo(char *Character, class classes.Class, level int) {
	char.experience = ExperienceThresholdForLevel(level)
	for char.GetLevel() < level {
		_, err := char.Advance(s.ctx, &AdvanceInput{ClassID: class, HitPointMethod: HitPointMethodAverage})
		s.Require().NoError(err, "level %d", char.GetLevel()+1)
	}
}

func (s *EveryPoolFromARowTestSuite) TestEverySpelledKeyIsItsResourceKey() {
	spelled := make(map[coreResources.ResourceKey]bool)
	for class := range classes.ClassData {
		for level := 1; level <= MaxCharacterLevel; level++ {
			for _, pool := range classes.GetPoolsForLevel(class, level) {
				spelled[pool.Key] = true
			}
		}
	}

	s.Equal(map[coreResources.ResourceKey]bool{
		resources.RageCharges: true,
		resources.SecondWind:  true,
		resources.ActionSurge: true,
		resources.Inspiration: true,
		resources.Ki:          true,
		resources.HitDice:     true,
	}, spelled, "classes spells each key because it cannot import resources; each is the resources key")
}

func (s *EveryPoolFromARowTestSuite) TestBardicInspirationIsTheCharismaModifierAtLeastOne() {
	lowBard := s.bard(8)
	s.Require().True(holds(lowBard, resources.Inspiration), "a bard with Charisma 8 holds inspiration")
	low := lowBard.GetResource(resources.Inspiration)
	s.Equal(1, low.Maximum(), "Charisma 8 is -1, and the floor is one")
	s.Equal(1, low.Current())

	highBard := s.bard(16)
	s.Require().True(holds(highBard, resources.Inspiration), "a bard with Charisma 16 holds inspiration")
	high := highBard.GetResource(resources.Inspiration)
	s.Equal(3, high.Maximum(), "Charisma 16 is +3")
	s.Equal(3, high.Current())
}

func (s *EveryPoolFromARowTestSuite) TestASavedInspirationIsSizedFromCharisma() {
	data := mustToData(s.T(), s.bard(16))
	saved := data.Resources[resources.Inspiration]
	saved.Current, saved.Maximum = 5, 5
	data.Resources[resources.Inspiration] = saved

	loaded, err := Load(s.ctx, data)
	s.Require().NoError(err)
	s.Equal(3, loaded.GetResource(resources.Inspiration).Maximum(), "a size is never trusted from a save")
	s.Equal(3, loaded.GetResource(resources.Inspiration).Current())

	lenient, err := LoadFromData(s.ctx, data, events.NewEventBus())
	s.Require().NoError(err)
	s.Equal(3, lenient.GetResource(resources.Inspiration).Maximum())
	s.Equal(3, lenient.GetResource(resources.Inspiration).Current())
}

// lifecycle spends one of each named pool, takes a short rest (which fills
// the short-rest pools only), then a long rest (which fills the rest), then
// spends one of each again and saves: both loaders read the same counts.
func (s *EveryPoolFromARowTestSuite) lifecycle(
	char *Character, shortRest, longRest []coreResources.ResourceKey,
) {
	all := append(append([]coreResources.ResourceKey{}, shortRest...), longRest...)
	full := make(map[coreResources.ResourceKey]int)
	for _, key := range all {
		s.Require().Truef(holds(char, key), "%s holds %s", char.GetID(), key)
		pool := char.GetResource(key)
		s.Require().Equalf(pool.Maximum(), pool.Current(), "%s starts full", key)
		full[key] = pool.Maximum()
		s.Require().NoError(char.UseResource(key, 1), "spend one %s", key)
	}

	_, err := char.ShortRest(s.ctx, &ShortRestInput{})
	s.Require().NoError(err)
	for _, key := range shortRest {
		s.Equalf(full[key], char.GetResource(key).Current(), "a short rest fills %s", key)
	}
	for _, key := range longRest {
		s.Equalf(full[key]-1, char.GetResource(key).Current(), "a short rest leaves %s", key)
	}

	s.Require().NoError(restErr(char.LongRest(s.ctx)))
	for _, key := range all {
		s.Equalf(full[key], char.GetResource(key).Current(), "a long rest fills %s", key)
	}

	for _, key := range all {
		s.Require().NoError(char.UseResource(key, 1))
	}
	data := mustToData(s.T(), char)

	strict, err := Load(s.ctx, data)
	s.Require().NoError(err)
	lenient, err := LoadFromData(s.ctx, data, events.NewEventBus())
	s.Require().NoError(err)
	for _, key := range all {
		for name, loaded := range map[string]*Character{"Load": strict, "LoadFromData": lenient} {
			s.Require().Truef(holds(loaded, key), "%s keeps %s", name, key)
			pool := loaded.GetResource(key)
			s.Equalf(full[key], pool.Maximum(), "%s: %s maximum", name, key)
			s.Equalf(full[key]-1, pool.Current(), "%s: %s current", name, key)
		}
	}
}

func (s *EveryPoolFromARowTestSuite) TestABarbariansPools() {
	char, err := newBarbarianDraft(s.T()).ToCharacter(s.ctx, "row-barbarian", s.bus)
	s.Require().NoError(err)
	s.lifecycle(char, nil, []coreResources.ResourceKey{resources.RageCharges, resources.HitDice})
}

func (s *EveryPoolFromARowTestSuite) TestAFightersPools() {
	char, err := newFighterDraft(s.T()).ToCharacter(s.ctx, "row-fighter", s.bus)
	s.Require().NoError(err)
	s.advanceTo(char, classes.Fighter, 2)
	s.lifecycle(char,
		[]coreResources.ResourceKey{resources.SecondWind, resources.ActionSurge},
		[]coreResources.ResourceKey{resources.HitDice})
}

func (s *EveryPoolFromARowTestSuite) TestABardsPools() {
	s.lifecycle(s.bard(16), nil, []coreResources.ResourceKey{resources.Inspiration, resources.HitDice})
}

func (s *EveryPoolFromARowTestSuite) TestAMonksPools() {
	char, err := newMonkDraft(s.T()).ToCharacter(s.ctx, "row-monk", s.bus)
	s.Require().NoError(err)
	s.advanceTo(char, classes.Monk, 2)
	s.lifecycle(char,
		[]coreResources.ResourceKey{resources.Ki},
		[]coreResources.ResourceKey{resources.HitDice})
}

func (s *EveryPoolFromARowTestSuite) TestAFighterMeetsLevelTwoFull() {
	char, err := newFighterDraft(s.T()).ToCharacter(s.ctx, "row-fighter", s.bus)
	s.Require().NoError(err)
	_, hasSurge := char.GetResourceData()[resources.ActionSurge]
	s.Require().False(hasSurge, "a level 1 fighter has no Action Surge")
	s.Require().NoError(char.UseResource(resources.SecondWind, 1))
	s.Require().NoError(char.UseResource(resources.HitDice, 1))

	s.advanceTo(char, classes.Fighter, 2)

	secondWind := char.GetResource(resources.SecondWind)
	s.Equal(1, secondWind.Maximum())
	s.Equal(1, secondWind.Current(), "a level is taken at a long rest, so Second Wind meets it full")
	s.Require().True(holds(char, resources.ActionSurge), "a level 2 fighter holds action_surge")
	surge := char.GetResource(resources.ActionSurge)
	s.Equal(1, surge.Maximum())
	s.Equal(1, surge.Current())
	hitDice := char.GetResource(resources.HitDice)
	s.Equal(2, hitDice.Maximum())
	s.Equal(2, hitDice.Current(), "hit dice meet the new level full")
}

func (s *EveryPoolFromARowTestSuite) TestASavedHitDiceMaximumIsNotTrusted() {
	char, err := newFighterDraft(s.T()).ToCharacter(s.ctx, "row-fighter", s.bus)
	s.Require().NoError(err)
	s.advanceTo(char, classes.Fighter, 2)

	data := mustToData(s.T(), char)
	saved := data.Resources[resources.HitDice]
	saved.Current, saved.Maximum = 1, 9
	data.Resources[resources.HitDice] = saved

	strict, err := Load(s.ctx, data)
	s.Require().NoError(err)
	lenient, err := LoadFromData(s.ctx, data, events.NewEventBus())
	s.Require().NoError(err)
	for name, loaded := range map[string]*Character{"Load": strict, "LoadFromData": lenient} {
		hitDice := loaded.GetResource(resources.HitDice)
		s.Equalf(2, hitDice.Maximum(), "%s: hit dice are the character level, not the save's", name)
		s.Equalf(1, hitDice.Current(), "%s: what was saved as left is kept", name)
	}
}

// Rage is unlimited at barbarian 20: its row says rage with a size of zero,
// and the character holds no rage pool. Barbarian 3 asks a subclass the
// barbarian has no rows for, so the level's resize is called directly.
func (s *EveryPoolFromARowTestSuite) TestALevelTwentyBarbarianHoldsNoRagePool() {
	char, err := newBarbarianDraft(s.T()).ToCharacter(s.ctx, "row-barbarian", s.bus)
	s.Require().NoError(err)
	s.Require().True(holds(char, resources.RageCharges), "a level 1 barbarian holds rage_charges")

	changes := char.resizeClassResources(classes.Barbarian, 20, 20)
	_, hasRage := char.GetResourceData()[resources.RageCharges]
	s.False(hasRage, "unlimited rage holds no pool")
	s.Contains(changes, ResourceChange{Key: resources.RageCharges, From: 2, To: 0})

	data := mustToData(s.T(), char)
	data.Levels = syntheticLevels(classes.Barbarian, 20)
	data.Level = 20
	data.Resources[resources.RageCharges] = RecoverableResourceData{
		Current: 6, Maximum: 6, ResetType: coreResources.ResetLongRest,
	}
	loaded, err := Load(s.ctx, data)
	s.Require().NoError(err)
	_, hasRage = loaded.GetResourceData()[resources.RageCharges]
	s.False(hasRage, "a saved rage pool is not held at barbarian 20")
}

// Hit dice count every level whatever class took it. A load refuses a record
// in two classes (R2.4), so the load's sizing is asked directly of a
// character whose record holds one fighter level among five.
func (s *EveryPoolFromARowTestSuite) TestLoadSizingCountsHitDiceByTheCharacterLevel() {
	levels := syntheticLevels(classes.Wizard, 5)
	levels[0].ClassID = classes.Fighter
	char := &Character{
		id:        "one-fighter-level-among-five",
		classID:   classes.Fighter,
		levels:    levels,
		resources: make(map[coreResources.ResourceKey]*combat.RecoverableResource),
	}
	s.Require().Equal(1, char.ClassLevel(classes.Fighter))
	s.Require().Equal(4, char.ClassLevel(classes.Wizard))

	sizeRowPools(char)

	s.Require().True(holds(char, resources.HitDice), "the character holds hit_dice")
	hitDice := char.GetResource(resources.HitDice)
	s.Equal(5, hitDice.Maximum(), "five levels, five hit dice")
}
