// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects/pools"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character/choices"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/features"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/fightingstyles"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resources"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/skills"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

type AdvanceTestSuite struct {
	suite.Suite

	ctx context.Context
	bus events.EventBus
}

func (s *AdvanceTestSuite) SetupTest() {
	s.ctx = context.Background()
	s.bus = events.NewEventBus()
}

func TestAdvanceSuite(t *testing.T) {
	suite.Run(t, new(AdvanceTestSuite))
}

// fighter finalizes the shared level-1 fighter fixture onto this suite's bus,
// with the experience for any level these tests take.
//
// Entitlement is a rule of its own with its own tests (see the experience
// section below); every test here is about what a level DOES, and a fixture
// that had to be topped up before each one would only say that the gate exists
// twenty more times.
func (s *AdvanceTestSuite) fighter() *Character {
	draft := newFighterDraft(s.T())
	char, err := draft.ToCharacter(s.ctx, "advancing-fighter", s.bus)
	s.Require().NoError(err)
	char.experience = ExperienceThresholdForLevel(MaxCharacterLevel)
	return char
}

// featureRef reports whether the sheet carries a feature with this ref.
func (s *AdvanceTestSuite) hasFeature(char *Character, id string) bool {
	for _, feature := range char.GetFeatures() {
		if feature.Ref().ID == id {
			return true
		}
	}
	return false
}

// scriptedD10 returns the same face every time it is asked for one.
type scriptedD10 struct {
	face  int
	sides []int
}

func (r *scriptedD10) Roll(_ context.Context, size int) (int, error) {
	r.sides = append(r.sides, size)
	return r.face, nil
}

func (r *scriptedD10) RollN(ctx context.Context, count, size int) ([]int, error) {
	out := make([]int, 0, count)
	for i := 0; i < count; i++ {
		roll, err := r.Roll(ctx, size)
		if err != nil {
			return nil, err
		}
		out = append(out, roll)
	}
	return out, nil
}

// --- Design §9.4: a level-1 fighter advances and holds Action Surge ---

func (s *AdvanceTestSuite) TestAFighterTakesLevelTwoAndGainsActionSurge() {
	char := s.fighter()
	s.Require().Equal(1, char.GetLevel())
	s.Require().False(s.hasFeature(char, refs.Features.ActionSurge().ID),
		"a level-1 fighter must not already have Action Surge")

	out, err := char.Advance(s.ctx, &AdvanceInput{
		ClassID:        classes.Fighter,
		HitPointMethod: HitPointMethodAverage,
	})

	s.Require().NoError(err)
	s.Require().NotNil(out)
	s.Equal(2, char.GetLevel())
	s.True(s.hasFeature(char, refs.Features.ActionSurge().ID),
		"level 2 grants Action Surge")

	s.Equal(2, out.Entry.Level)
	s.Equal(classes.Fighter, out.Entry.ClassID)
	s.Equal(HitPointMethodAverage, out.Entry.HitPointMethod)
	s.Equal(2, out.Gained.CharacterLevel)
	s.Equal(2, out.Gained.ClassLevel)
	s.Equal([]string{refs.Features.ActionSurge().ID}, refIDs(out.Gained.Features))
	s.Empty(out.Gained.Statuses)
}

func (s *AdvanceTestSuite) TestTheRecordHoldsBothLevelsInOrder() {
	char := s.fighter()
	_, err := char.Advance(s.ctx, &AdvanceInput{
		ClassID:        classes.Fighter,
		HitPointMethod: HitPointMethodAverage,
	})
	s.Require().NoError(err)

	record := char.Levels()
	s.Require().Len(record, 2, "two levels taken")
	s.Equal(1, record[0].Level)
	s.Equal(classes.Fighter, record[0].ClassID)
	s.Equal(HitPointMethodMax, record[0].HitPointMethod,
		"level 1 takes the full hit die")
	s.Equal(2, record[1].Level)
	s.Equal(classes.Fighter, record[1].ClassID)
	s.Equal(HitPointMethodAverage, record[1].HitPointMethod)
}

func (s *AdvanceTestSuite) TestTheRecordedLevelOneCarriesTheDraftsOwnChoices() {
	char := s.fighter()

	record := char.Levels()
	s.Require().NotEmpty(record)

	categories := make([]shared.ChoiceCategory, 0, len(record[0].Choices))
	for _, choice := range record[0].Choices {
		categories = append(categories, choice.Category)
	}
	s.Contains(categories, shared.ChoiceSkills,
		"level 1 recorded the skills the draft chose")
	s.Contains(categories, shared.ChoiceFightingStyle,
		"level 1 recorded the fighting style the draft chose")
}

func (s *AdvanceTestSuite) TestTheLevelsCopyCannotEditHistory() {
	char := s.fighter()

	record := char.Levels()
	s.Require().NotEmpty(record)
	record[0].Level = 99
	record[0].ClassID = classes.Wizard

	s.Equal(1, char.Levels()[0].Level)
	s.Equal(classes.Fighter, char.Levels()[0].ClassID)
}

func (s *AdvanceTestSuite) TestActionSurgeArrivesUsableAndIsSpendable() {
	char := s.fighter()
	_, err := char.Advance(s.ctx, &AdvanceInput{
		ClassID:        classes.Fighter,
		HitPointMethod: HitPointMethodAverage,
	})
	s.Require().NoError(err)

	surge := char.GetFeature(refs.Features.ActionSurge().ID)
	s.Require().NotNil(surge, "the feature is on the sheet by its own id")

	status, err := surge.Status(&features.StatusInput{Owner: char})
	s.Require().NoError(err)
	s.Require().NotNil(status.Status.Resource)
	s.Equal(1, status.Status.Resource.Current, "one use, unspent")
	s.Equal(1, status.Status.Resource.Maximum)

	// Spend it: a turn is seeded, her description is paid at the gate, and the
	// use is gone from the shared pool and the turn has its second action.
	_, err = char.StartTurn(s.ctx, &StartTurnInput{TurnNumber: 1, Speed: 30})
	s.Require().NoError(err)

	s.Require().NoError(useActionSurgeFromItsDescription(s.T(), char))
	s.Equal(2, char.actionEconomy.ActionsRemaining, "Action Surge grants a second action")

	current, _, _ := char.ResourceStatus(resources.ActionSurge)
	s.Equal(0, current, "the use was spent")
}

// --- Design §9.1: the record persists and round-trips ---

func (s *AdvanceTestSuite) TestAnAdvancedFighterSurvivesAJSONRoundTrip() {
	char := s.fighter()
	_, err := char.Advance(s.ctx, &AdvanceInput{
		ClassID:        classes.Fighter,
		HitPointMethod: HitPointMethodRolled,
		Roller:         &scriptedD10{face: 7},
	})
	s.Require().NoError(err)

	raw, err := json.Marshal(mustToData(s.T(), char))
	s.Require().NoError(err)

	var data Data
	s.Require().NoError(json.Unmarshal(raw, &data))
	s.Equal(2, data.Level, "Data.Level is written from the record")
	s.Equal(2, data.ProficiencyBonus, "Data.ProficiencyBonus is written from the record")

	loaded, err := LoadFromData(s.ctx, &data, events.NewEventBus())
	s.Require().NoError(err)

	s.Equal(2, loaded.GetLevel())
	s.Equal(char.Levels(), loaded.Levels(), "the record comes back entry for entry")
	s.True(s.hasFeature(loaded, refs.Features.ActionSurge().ID),
		"Action Surge survives the round trip")
	s.Equal(char.GetMaxHitPoints(), loaded.GetMaxHitPoints())

	before := char.GetResourceData()
	after := loaded.GetResourceData()
	for key, want := range before {
		got, ok := after[key]
		s.Require().True(ok, "resource %s came back", key)
		s.Equal(want, got, "resource %s came back unchanged", key)
	}
}

func (s *AdvanceTestSuite) TestASpentActionSurgeReloadsSpent() {
	char := s.fighter()
	_, err := char.Advance(s.ctx, &AdvanceInput{
		ClassID:        classes.Fighter,
		HitPointMethod: HitPointMethodAverage,
	})
	s.Require().NoError(err)

	_, err = char.StartTurn(s.ctx, &StartTurnInput{TurnNumber: 1, Speed: 30})
	s.Require().NoError(err)
	s.Require().NoError(useActionSurgeFromItsDescription(s.T(), char))

	raw, err := json.Marshal(mustToData(s.T(), char))
	s.Require().NoError(err)
	var data Data
	s.Require().NoError(json.Unmarshal(raw, &data))

	loaded, err := LoadFromData(s.ctx, &data, events.NewEventBus())
	s.Require().NoError(err)

	reloaded := loaded.GetFeature(refs.Features.ActionSurge().ID)
	s.Require().NotNil(reloaded)
	status, err := reloaded.Status(&features.StatusInput{Owner: loaded})
	s.Require().NoError(err)
	s.Equal(0, status.Status.Resource.Current, "the spend persisted")
	s.Equal(1, status.Status.Resource.Maximum)
}

// --- Design §9.4/§4.1 step 7: the numbers a level moves ---

func (s *AdvanceTestSuite) TestTheAverageMethodAddsHalfTheDiePlusOneAndCON() {
	char := s.fighter()
	before := char.GetMaxHitPoints()
	conMod := char.GetAbilityModifier(abilities.CON)

	out, err := char.Advance(s.ctx, &AdvanceInput{
		ClassID:        classes.Fighter,
		HitPointMethod: HitPointMethodAverage,
	})
	s.Require().NoError(err)

	// Fighter hit die is d10: the fixed average is 6.
	s.Equal(6+conMod, out.Entry.HitPointGain)
	s.Equal(before+6+conMod, char.GetMaxHitPoints())
	s.Equal(out.Entry.HitPointGain, out.Gained.HitPointGain)
}

func (s *AdvanceTestSuite) TestTheRolledMethodRollsTheClassHitDie() {
	char := s.fighter()
	conMod := char.GetAbilityModifier(abilities.CON)
	roller := &scriptedD10{face: 9}

	out, err := char.Advance(s.ctx, &AdvanceInput{
		ClassID:        classes.Fighter,
		HitPointMethod: HitPointMethodRolled,
		Roller:         roller,
	})
	s.Require().NoError(err)

	s.Equal([]int{10}, roller.sides, "a fighter rolls a d10, not some other die")
	s.Equal(9+conMod, out.Entry.HitPointGain)
}

// A level is taken at a long rest, never inside an encounter, so the hit
// dice pool meets its new size full, the spent die included.
func (s *AdvanceTestSuite) TestALevelMeetsItsHitDiceFull() {
	char := s.fighter()
	s.Require().NoError(char.UseResource(resources.HitDice, 1))
	s.Require().Equal(0, heldPool(char, resources.HitDice).Have)

	_, err := char.Advance(s.ctx, &AdvanceInput{
		ClassID:        classes.Fighter,
		HitPointMethod: HitPointMethodAverage,
	})
	s.Require().NoError(err)

	hitDice := heldPool(char, resources.HitDice)
	s.Equal(2, hitDice.Max, "the maximum grew with the level")
	s.Equal(2, hitDice.Have, "the pool meets its new size full")
}

func (s *AdvanceTestSuite) TestAdvancingMarksTheSheetForWriteBack() {
	char := s.fighter()
	char.dirty = false

	_, err := char.Advance(s.ctx, &AdvanceInput{
		ClassID:        classes.Fighter,
		HitPointMethod: HitPointMethodAverage,
	})
	s.Require().NoError(err)

	s.True(char.IsDirty(),
		"a level that did not mark the sheet would be discarded by the next write-back")
}

// --- Design §9.5: refusals, and what a refusal leaves behind ---

func (s *AdvanceTestSuite) TestAdvanceRefusesInsideAnEncounter() {
	char := s.fighter()
	_, err := char.StartTurn(s.ctx, &StartTurnInput{TurnNumber: 1, Speed: 30})
	s.Require().NoError(err)
	s.Require().True(char.InCombat())

	out, err := char.Advance(s.ctx, &AdvanceInput{
		ClassID:        classes.Fighter,
		HitPointMethod: HitPointMethodAverage,
	})

	s.Require().Error(err)
	s.Nil(out)
	s.ErrorContains(err, "in combat")
	s.Equal(1, char.GetLevel(), "the refusal left the level alone")
	s.False(s.hasFeature(char, refs.Features.ActionSurge().ID))
}

func (s *AdvanceTestSuite) TestARefusedAdvanceChangesNothing() {
	char := s.fighter()
	// ToData stamps UpdatedAt with the wall clock every time it is called, so
	// the stamp is zeroed on both sides and everything else is compared whole.
	snapshot := func() string {
		data := mustToData(s.T(), char)
		data.UpdatedAt = time.Time{}
		raw, err := json.Marshal(data)
		s.Require().NoError(err)
		return string(raw)
	}
	beforeJSON := snapshot()

	cases := []struct {
		name  string
		input *AdvanceInput
	}{
		{"another class", &AdvanceInput{ClassID: classes.Wizard, HitPointMethod: HitPointMethodAverage}},
		{"no class", &AdvanceInput{HitPointMethod: HitPointMethodAverage}},
		{"max hit points", &AdvanceInput{ClassID: classes.Fighter, HitPointMethod: HitPointMethodMax}},
		{"unknown method", &AdvanceInput{ClassID: classes.Fighter, HitPointMethod: "guess"}},
		{"unasked-for choices", &AdvanceInput{
			ClassID:        classes.Fighter,
			HitPointMethod: HitPointMethodAverage,
			Choices:        []choices.ChoiceData{{Category: shared.ChoiceSkills, ChoiceID: "made-up"}},
		}},
	}

	for _, tc := range cases {
		s.Run(tc.name, func() {
			out, err := char.Advance(s.ctx, tc.input)

			s.Require().Error(err)
			s.Nil(out)
			s.Equal(1, char.GetLevel())
			s.False(s.hasFeature(char, refs.Features.ActionSurge().ID))

			s.JSONEq(beforeJSON, snapshot(),
				"a refused advance leaves the sheet byte-identical")
		})
	}
}

func (s *AdvanceTestSuite) TestAdvanceRefusesANilInput() {
	char := s.fighter()

	out, err := char.Advance(s.ctx, nil)

	s.Require().Error(err)
	s.Nil(out, "never (nil, nil)")
}

// --- rpg-project#1952: a fighter takes level 3 as a Champion ---

// fighterAtTwo is the fighter fixture advanced once, standing at the level
// whose next one asks for a Martial Archetype.
func (s *AdvanceTestSuite) fighterAtTwo() *Character {
	char := s.fighter()
	_, err := char.Advance(s.ctx, &AdvanceInput{
		ClassID:        classes.Fighter,
		HitPointMethod: HitPointMethodAverage,
	})
	s.Require().NoError(err)
	s.Require().Equal(2, char.GetLevel())
	return char
}

// archetype is the level-3 choice naming sub as the fighter's Martial
// Archetype.
// subclassChoice is an answer to the subclass choice id naming sub.
func subclassChoice(id choices.ChoiceID, sub classes.Subclass) choices.ChoiceData {
	return choices.ChoiceData{Category: shared.ChoiceSubclass, Source: shared.SourceClass, ChoiceID: id, SubclassSelection: &sub}
}

func archetype(sub classes.Subclass) choices.ChoiceData {
	return choices.ChoiceData{
		Category:          shared.ChoiceSubclass,
		Source:            shared.SourceClass,
		ChoiceID:          choices.ChoiceID(classes.GetData(classes.Fighter).SubclassChoiceID),
		SubclassSelection: &sub,
	}
}

// championOrigin is the origin a Champion's statuses are saved with: the
// subclass's ref, not the fighter's.
const championOrigin = "ref:dnd5e:subclasses:champion"

// heldImprovedCritical is the improved_critical status the sheet holds, and
// whether it holds one.
func heldImprovedCritical(char *Character) (status.Data, bool) {
	return status.Find(char.Statuses(), refs.Statuses.ImprovedCritical().ID)
}

func (s *AdvanceTestSuite) TestAFighterTakesChampionAtLevelThree() {
	char := s.fighterAtTwo()

	out, err := char.Advance(s.ctx, &AdvanceInput{
		ClassID:        classes.Fighter,
		HitPointMethod: HitPointMethodAverage,
		Choices:        []choices.ChoiceData{archetype(classes.Champion)},
	})

	s.Require().NoError(err)
	s.Require().NotNil(out)
	s.Equal(3, char.GetLevel())
	s.Equal(classes.Champion, mustToData(s.T(), char).SubclassID)
	s.Equal(classes.Champion, char.Subclass())

	held, ok := heldImprovedCritical(char)
	s.Require().True(ok, "a Champion holds improved_critical")
	s.Equal(19, held.With[status.NumberCritFrom])
	s.Equal(championOrigin, held.With[status.FromHole], "the Champion, not the fighter, is what it came from")
	s.Contains(out.Gained.Statuses, refs.Statuses.ImprovedCritical().ID)
}

func (s *AdvanceTestSuite) TestAFighterIsRefusedAnArchetypeThatBringsNothing() {
	char := s.fighterAtTwo()

	out, err := char.Advance(s.ctx, &AdvanceInput{
		ClassID:        classes.Fighter,
		HitPointMethod: HitPointMethodAverage,
		Choices:        []choices.ChoiceData{archetype(classes.BattleMaster)},
	})

	s.Require().Error(err)
	s.Nil(out)
	s.ErrorContains(err, "Battle Master is not available yet")
	s.Equal(2, char.GetLevel(), "the character is still level 2")
	s.Empty(char.Subclass())
}

func (s *AdvanceTestSuite) TestAFighterIsRefusedLevelThreeWithoutAnArchetype() {
	char := s.fighterAtTwo()

	out, err := char.Advance(s.ctx, &AdvanceInput{
		ClassID:        classes.Fighter,
		HitPointMethod: HitPointMethodAverage,
	})

	s.Require().Error(err)
	s.Nil(out)
	s.ErrorContains(err, "Martial Archetype required",
		"the refusal is the validator's: the archetype was asked for and not answered")
	s.Equal(2, char.GetLevel(), "the character is still level 2")
}

func (s *AdvanceTestSuite) TestAFighterIsRefusedASecondArchetype() {
	// rpg-toolkit#3147: one choice takes one answer. Every order is refused
	// the same way, before either answer is read, and nothing is taken.
	for name, answers := range map[string][]classes.Subclass{
		"champion, then battle master": {classes.Champion, classes.BattleMaster},
		"battle master, then champion": {classes.BattleMaster, classes.Champion},
		"champion twice":               {classes.Champion, classes.Champion},
	} {
		char := s.fighterAtTwo()
		supplied := make([]choices.ChoiceData, 0, len(answers))
		for _, sub := range answers {
			supplied = append(supplied, archetype(sub))
		}

		out, err := char.Advance(s.ctx, &AdvanceInput{
			ClassID:        classes.Fighter,
			HitPointMethod: HitPointMethodAverage,
			Choices:        supplied,
		})

		s.Require().Error(err, name)
		s.Nil(out, name)
		s.ErrorContains(err, "fighter-archetype", name)
		s.ErrorContains(err, "more than once", name)
		s.Equal(2, char.GetLevel(), "%s: the character is still level 2", name)
		s.Empty(char.Subclass(), name)
		_, held := heldImprovedCritical(char)
		s.False(held, name)
	}
}

func (s *AdvanceTestSuite) TestAPaladinIsRefusedASecondFightingStyle() {
	// rpg-toolkit#3147: one choice takes one answer, the paladin's style at 2
	// as much as the fighter's archetype at 3. Every order is refused by the
	// duplicate's words, an unoffered answer first or second included, and
	// nothing is taken.
	for name, answers := range map[string][]fightingstyles.FightingStyle{
		"defense, then dueling":               {fightingstyles.Defense, fightingstyles.Dueling},
		"dueling, then defense":               {fightingstyles.Dueling, fightingstyles.Defense},
		"defense twice":                       {fightingstyles.Defense, fightingstyles.Defense},
		"defense, then archery (not offered)": {fightingstyles.Defense, fightingstyles.Archery},
		"archery (not offered), then defense": {fightingstyles.Archery, fightingstyles.Defense},
	} {
		char := s.paladin()
		snapshot := func() *Data {
			data := mustToData(s.T(), char)
			data.UpdatedAt = time.Time{}
			return data
		}
		before := snapshot()

		out, err := char.Advance(s.ctx, &AdvanceInput{
			ClassID:        classes.Paladin,
			HitPointMethod: HitPointMethodAverage,
			Choices:        []choices.ChoiceData{paladinStyle(answers[0]), paladinStyle(answers[1])},
		})

		s.Require().Error(err, name)
		s.Nil(out, name)
		s.ErrorContains(err, string(choices.PaladinFightingStyle), name)
		s.ErrorContains(err, "more than once", name)
		s.Equal(1, char.GetLevel(), "%s: the character is still level 1", name)
		for _, held := range char.Statuses() {
			s.NotContains(held.ID, "fighting_style_", "%s: no style is held", name)
		}
		s.Equal(before, snapshot(), "%s: nothing was saved", name)
	}
}

func (s *AdvanceTestSuite) TestAFighterAtTwoIsOfferedOnlyTheArchetypeThatBringsSomething() {
	char := s.fighterAtTwo()

	reqs := char.NextLevelRequirements()

	s.Require().NotNil(reqs.Subclass, "fighter 3 asks for a Martial Archetype")
	s.Equal([]classes.Subclass{classes.Champion}, reqs.Subclass.Options,
		"only the archetype whose rows give something is offered")
	s.Len(classes.GetData(classes.Fighter).Subclasses, 3, "the class table keeps all three")
}

func (s *AdvanceTestSuite) TestTheReturnedArchetypeCannotEditTheRecord() {
	char := s.fighterAtTwo()
	input := &AdvanceInput{
		ClassID:        classes.Fighter,
		HitPointMethod: HitPointMethodAverage,
		Choices:        []choices.ChoiceData{archetype(classes.Champion)},
	}
	out, err := char.Advance(s.ctx, input)
	s.Require().NoError(err)

	*out.Entry.Choices[0].SubclassSelection = classes.BattleMaster
	*input.Choices[0].SubclassSelection = classes.EldritchKnight

	recorded := char.Levels()[2].Choices[0].SubclassSelection
	s.Require().NotNil(recorded)
	s.Equal(classes.Champion, *recorded, "the sheet's record shares no selection with the caller")

	*recorded = classes.BattleMaster
	s.Equal(classes.Champion, *char.Levels()[2].Choices[0].SubclassSelection,
		"nor with what Levels hands out")
}

func (s *AdvanceTestSuite) TestAChampionSurvivesSaveAndLoad() {
	char := s.fighterAtTwo()
	_, err := char.Advance(s.ctx, &AdvanceInput{
		ClassID:        classes.Fighter,
		HitPointMethod: HitPointMethodAverage,
		Choices:        []choices.ChoiceData{archetype(classes.Champion)},
	})
	s.Require().NoError(err)

	loaded, err := Load(s.ctx, mustToData(s.T(), char))
	s.Require().NoError(err)

	s.Equal(classes.Champion, loaded.Subclass())
	held, ok := heldImprovedCritical(loaded)
	s.Require().True(ok, "improved_critical survives the round trip")
	s.Equal(19, held.With[status.NumberCritFrom])
	s.Equal(championOrigin, held.With[status.FromHole], "its origin survives the round trip")
}

func (s *AdvanceTestSuite) TestStatusesAtLevelGivesAChampionImprovedCritical() {
	out, err := StatusesAtLevel(&StatusesAtLevelInput{
		Class:    classes.Fighter,
		Level:    3,
		Subclass: classes.Champion,
	})
	s.Require().NoError(err)

	held, ok := status.Find(out.Statuses, refs.Statuses.ImprovedCritical().ID)
	s.Require().True(ok, "a level 3 Champion holds improved_critical")
	s.Equal(19, held.With[status.NumberCritFrom])
	s.Equal(championOrigin, held.With[status.FromHole], "the Champion, not the fighter, is what it came from")

	below, err := StatusesAtLevel(&StatusesAtLevelInput{
		Class: classes.Fighter, Level: 2, Subclass: classes.Champion,
	})
	s.Require().NoError(err)
	_, ok = status.Find(below.Statuses, refs.Statuses.ImprovedCritical().ID)
	s.False(ok, "the archetype gives nothing before level 3")
}

// --- Design §9.3a: class level and character level are different numbers ---

// mixedRecordCharacter is the one thing R2.4 will not let Advance build: a
// character whose class level and character level differ. It is built by hand,
// from inside the package, precisely because every number below is equal to
// every other number today — a test written against a real character would
// pass with the two swapped.
func (s *AdvanceTestSuite) mixedRecordCharacter() *Character {
	levels := make([]LevelEntry, 0, 5)
	for i := 1; i <= 5; i++ {
		class := classes.Wizard
		if i <= 2 {
			class = classes.Fighter
		}
		levels = append(levels, LevelEntry{Level: i, ClassID: class, HitPointMethod: HitPointMethodAverage})
	}

	return &Character{
		id:            "two-fighter-levels-and-three-wizard",
		classID:       classes.Fighter,
		levels:        levels,
		experience:    ExperienceThresholdForLevel(MaxCharacterLevel),
		abilityScores: shared.AbilityScores{abilities.CON: 10},
		resources:     pools.Pool{},
	}
}

func (s *AdvanceTestSuite) TestCharacterLevelCountsEveryEntryAndClassLevelCountsItsOwn() {
	char := s.mixedRecordCharacter()

	s.Equal(5, char.GetLevel(), "five levels taken in total")
	s.Equal(2, char.ClassLevel(classes.Fighter), "two of them in fighter")
	s.Equal(3, char.ClassLevel(classes.Wizard), "three of them in wizard")
	s.Equal(0, char.ClassLevel(classes.Bard), "none in a class never taken")
}

func (s *AdvanceTestSuite) TestProficiencyBonusFollowsCharacterLevelNotClassLevel() {
	char := s.mixedRecordCharacter()

	// Character level 5 -> +3. Fighter class level 2 -> +2. The two disagree,
	// which is the whole point: a proficiency bonus derived from the class
	// level would report 2 here.
	s.Equal(3, char.ProficiencyBonus())
	s.NotEqual(proficiencyBonusForLevel(char.ClassLevel(classes.Fighter)), char.ProficiencyBonus())
}

func (s *AdvanceTestSuite) TestGrantsFollowClassLevelNotCharacterLevel() {
	char := s.mixedRecordCharacter()

	byClassLevel := classes.GetGrantsGainedAtLevel(classes.Fighter, char.ClassLevel(classes.Fighter))
	byCharacterLevel := classes.GetGrantsGainedAtLevel(classes.Fighter, char.GetLevel())

	s.Require().Len(byClassLevel, 1, "the second FIGHTER level is the one that grants")
	s.Equal(refs.Features.ActionSurge().String(), byClassLevel[0].Features[0].Ref)
	s.Empty(byCharacterLevel,
		"the fifth CHARACTER level grants this fighter nothing, so the two cannot be swapped")
}

func (s *AdvanceTestSuite) TestClassPoolsFollowClassLevelAndHitDiceFollowCharacterLevel() {
	char := s.mixedRecordCharacter()

	// A monk's Ki is the clearest case: it is sized by monk level, while hit
	// dice count every level whatever class took it.
	built := buildClassResources(char, classes.Monk, 2, 5)

	ki, ok := built[resources.Ki]
	s.Require().True(ok, "two monk levels grant Ki")
	s.Equal(2, ki.Max, "Ki is sized by the CLASS level")

	hitDice, ok := built[resources.HitDice]
	s.Require().True(ok)
	s.Equal(5, hitDice.Max, "hit dice are counted by the CHARACTER level")
}

// --- Design §9.6: the proficiency bonus is derived ---

func (s *AdvanceTestSuite) TestProficiencyBonusIsDerivedFromTheLevel() {
	cases := []struct {
		level int
		want  int
	}{
		{1, 2}, {2, 2}, {3, 2}, {4, 2},
		{5, 3}, {8, 3},
		{9, 4}, {12, 4},
		{13, 5}, {16, 5},
		{17, 6}, {20, 6},
	}

	for _, tc := range cases {
		char := &Character{classID: classes.Fighter, levels: syntheticLevels(classes.Fighter, tc.level)}
		s.Equal(tc.want, char.ProficiencyBonus(), "level %d", tc.level)
	}
}

func (s *AdvanceTestSuite) TestALevelFiveFighterReportsPlusThreeThroughEveryDoorThatUsesIt() {
	char := s.fighter()
	char.levels = syntheticLevels(classes.Fighter, 5)

	s.Equal(3, char.ProficiencyBonus())
	s.Equal(3, mustToData(s.T(), char).ProficiencyBonus, "the projection moved with it")

	// Athletics is one of this fixture's proficient skills, so its modifier
	// carries the bonus.
	strMod := char.GetAbilityModifier(abilities.STR)
	s.Equal(strMod+3, char.GetSkillModifier(skills.Athletics))
}

// --- Design §9.7: nothing changed for a level-1 character ---

func (s *AdvanceTestSuite) TestALevelOneFighterIsUnchangedByTheRecord() {
	char := s.fighter()

	s.Equal(1, char.GetLevel())
	s.Equal(2, char.ProficiencyBonus())
	s.False(s.hasFeature(char, refs.Features.ActionSurge().ID),
		"the new level-2 grant is not reachable at level 1")

	data := mustToData(s.T(), char)
	s.Equal(1, data.Level)
	s.Equal(2, data.ProficiencyBonus)
	s.Equal(1, heldPool(char, resources.HitDice).Max)
}

// refIDs flattens refs to their ids for readable assertions.
func refIDs(list []core.Ref) []string {
	out := make([]string, 0, len(list))
	for _, ref := range list {
		out = append(out, ref.ID)
	}
	return out
}

// --- Design R4.2: a sheet on no bus still advances ---

func (s *AdvanceTestSuite) TestALoadedSheetWithNoBusCanStillAdvance() {
	char := s.fighter()
	data := mustToData(s.T(), char)

	inert, err := Load(s.ctx, data)
	s.Require().NoError(err)

	out, err := inert.Advance(s.ctx, &AdvanceInput{
		ClassID:        classes.Fighter,
		HitPointMethod: HitPointMethodAverage,
	})

	s.Require().NoError(err)
	s.Equal(2, out.Gained.CharacterLevel)
	s.True(s.hasFeature(inert, refs.Features.ActionSurge().ID))

	// And the feature that arrived without a bus goes on the one it is later
	// attached to.
	bus := events.NewEventBus()
	s.Require().NoError(Attach(s.ctx, inert, bus))

	surge := inert.GetFeature(refs.Features.ActionSurge().ID)
	s.Require().NotNil(surge)
	status, err := surge.Status(&features.StatusInput{Owner: inert})
	s.Require().NoError(err)
	s.Equal(1, status.Status.Resource.Current)
}

// --- Design R4.5: a level that grants nothing is still a level ---

// plainClass is a class this test builds: hit dice and saving throws, and
// no grant row, requirement, pool or spell table at any level. In 2014 every
// class gains something at every level, so a real class has no empty level
// to stand on; the property is the engine's, so the test makes its own.
const plainClass classes.Class = "plain-test-class"

// plainAtOne registers plainClass in the rulebook's class registry for the
// test and returns a level-1 character of it. The entry is removed when the
// test ends.
func (s *AdvanceTestSuite) plainAtOne() *Character {
	s.Require().Nil(classes.ClassData[plainClass], "the test class is not a rulebook class")
	classes.ClassData[plainClass] = &classes.Data{
		ID:           plainClass,
		HitDice:      8,
		SavingThrows: []abilities.Ability{abilities.STR, abilities.CON},
	}
	s.T().Cleanup(func() { delete(classes.ClassData, plainClass) })

	char, err := levelOneDraftOf(s.T(), plainClass).ToCharacter(s.ctx, "plain", s.bus)
	s.Require().NoError(err)
	return char
}

func (s *AdvanceTestSuite) TestALevelThatGrantsNothingIsStillALevel() {
	char := s.plainAtOne()
	class := plainClass
	s.Require().Empty(classes.GetGrantsGainedAtLevel(class, 2), "the class built here gains no row at 2")
	s.Require().Empty(choices.GetClassChoiceIDsGainedAtLevel(class, 2), "and is asked nothing")
	char.experience = ExperienceThresholdForLevel(2)
	featuresBefore := len(char.GetFeatures())
	statusesBefore := len(char.statuses)

	out, err := char.Advance(s.ctx, &AdvanceInput{
		ClassID:        class,
		HitPointMethod: HitPointMethodAverage,
	})

	s.Require().NoError(err)
	s.Equal(2, char.GetLevel(), "a level with nothing to grant is still a level")
	s.Empty(out.Gained.Features)
	s.Empty(out.Gained.Statuses)
	s.Len(char.GetFeatures(), featuresBefore)
	s.Len(char.statuses, statusesBefore)
}

func (s *AdvanceTestSuite) TestAdvance_Rogue2GrantsCunningAction() {
	char, err := newRogueDraft(s.T()).ToCharacter(s.ctx, "advancing-rogue", s.bus)
	s.Require().NoError(err)
	char.experience = ExperienceThresholdForLevel(2)

	out, err := char.Advance(s.ctx, &AdvanceInput{ClassID: classes.Rogue, HitPointMethod: HitPointMethodAverage})

	s.Require().NoError(err)
	s.Equal(2, char.GetLevel())
	s.Equal([]core.Ref{*refs.Features.CunningAction()}, out.Gained.Features)
	s.NotNil(char.GetFeature(refs.Features.CunningAction().ID), "she holds cunning_action")
	_, err = char.StartTurn(s.ctx, &StartTurnInput{TurnNumber: 1, Speed: 30})
	s.Require().NoError(err)
	var keys []string
	for _, row := range char.AvailableAbilities() {
		if row.Ref != nil && *row.Ref == *refs.Features.CunningAction() {
			keys = append(keys, row.Option)
		}
	}
	s.Equal([]string{"dash", "disengage", "hide"}, keys, "and her sheet has the three rows")
}

// --- The monk's and the barbarian's level-2 rows ---

// monkAtTwo takes the shared level-1 monk to monk level 2 the way a player
// does, so every feature and pool arrives from the level-2 row.
func (s *AdvanceTestSuite) monkAtTwo() (*Character, *AdvanceOutput) {
	char, err := newMonkDraft(s.T()).ToCharacter(s.ctx, "advancing-monk", s.bus)
	s.Require().NoError(err)
	char.experience = ExperienceThresholdForLevel(2)
	out, err := char.Advance(s.ctx, &AdvanceInput{
		ClassID:        classes.Monk,
		HitPointMethod: HitPointMethodAverage,
	})
	s.Require().NoError(err)
	s.Require().Equal(2, char.GetLevel())
	return char, out
}

// monkKiFeatures are the three features the monk's level-2 row grants.
func monkKiFeatures() []string {
	return []string{
		refs.Features.FlurryOfBlows().ID,
		refs.Features.PatientDefense().ID,
		refs.Features.StepOfTheWind().ID,
	}
}

func (s *AdvanceTestSuite) TestAMonkTakesLevelTwoAndGainsItsKiFeatures() {
	char, err := newMonkDraft(s.T()).ToCharacter(s.ctx, "advancing-monk", s.bus)
	s.Require().NoError(err)
	char.experience = ExperienceThresholdForLevel(2)
	for _, id := range monkKiFeatures() {
		s.Require().False(s.hasFeature(char, id), "a level-1 monk does not hold %s", id)
	}

	out, err := char.Advance(s.ctx, &AdvanceInput{
		ClassID:        classes.Monk,
		HitPointMethod: HitPointMethodAverage,
	})

	s.Require().NoError(err)
	gained := make([]string, 0, len(out.Gained.Features))
	for _, feature := range out.Gained.Features {
		gained = append(gained, feature.ID)
	}
	s.ElementsMatch(monkKiFeatures(), gained,
		"the monk's level-2 row brings exactly its three ki features")
	for _, id := range monkKiFeatures() {
		s.True(s.hasFeature(char, id), "the monk holds %s", id)
	}

	ki := heldPool(char, resources.Ki)
	s.Require().NotNil(ki, "Ki arrives at monk level 2 from the level-2 class row")
	s.Equal(2, ki.Max)
	s.Equal(2, ki.Have)
}

// Flurry of Blows is not in play until its strikes can be made
// (rpg-project#2060): a level-2 monk who took the Attack action presses it
// and is refused in player words, keeping her ki and her bonus action.
func (s *AdvanceTestSuite) TestALevelTwoMonksFlurryOfBlowsIsRefusedWhileNotInPlay() {
	char, _ := s.monkAtTwo()
	_, err := char.StartTurn(s.ctx, &StartTurnInput{TurnNumber: 1, Speed: 30})
	s.Require().NoError(err)
	char.BankCapacity(combat.CapacityMartialArtsBonusAttack, 1)

	out, err := char.ActivateAbility(s.ctx, &ActivateAbilityInput{AbilityRef: refs.Features.FlurryOfBlows()})

	s.Require().NoError(err)
	s.False(out.Success)
	s.Equal("Flurry of Blows is not yet implemented, so using it spends nothing", out.Error)
	current, _, _ := char.ResourceStatus(resources.Ki)
	s.Equal(2, current, "no ki is spent")
	s.Equal(1, char.actionEconomy.BonusActionsRemaining, "the bonus action is not taken")
	s.Zero(char.CapacityLeft(combat.CapacityFlurryStrike), "no strike is banked")
	row := activationRow(s.T(), out.Abilities, refs.Features.FlurryOfBlows())
	s.False(row.CanUse, "its menu row says it cannot be used")
	s.Equal(out.Error, row.Reason)
}

// Flurry strikes are the turn's: banked strikes left at the end of the turn
// are gone, and the next turn starts with none.
func (s *AdvanceTestSuite) TestFlurryStrikesEndWithTheTurn() {
	char, _ := s.monkAtTwo()
	_, err := char.StartTurn(s.ctx, &StartTurnInput{TurnNumber: 1, Speed: 30})
	s.Require().NoError(err)
	char.BankCapacity(combat.CapacityFlurryStrike, 2)
	s.Require().Equal(2, char.CapacityLeft(combat.CapacityFlurryStrike))

	_, err = char.EndTurn(s.ctx, &EndTurnInput{})
	s.Require().NoError(err)
	s.Zero(char.CapacityLeft(combat.CapacityFlurryStrike), "the turn's end takes them")
	_, err = char.StartTurn(s.ctx, &StartTurnInput{TurnNumber: 2, Speed: 30})
	s.Require().NoError(err)
	s.Zero(char.CapacityLeft(combat.CapacityFlurryStrike), "the next turn starts with none")
}

// Monk 3's Deflect Missiles is not in play (toolkit#1992): the reaction is
// refused and kept.
func (s *AdvanceTestSuite) TestAMonksDeflectMissilesIsRefusedWhileNotInPlay() {
	char, _ := s.openHandMonk()
	_, err := char.StartTurn(s.ctx, &StartTurnInput{TurnNumber: 1, Speed: 30})
	s.Require().NoError(err)

	out, err := char.ActivateAbility(s.ctx, &ActivateAbilityInput{AbilityRef: refs.Features.DeflectMissiles()})

	s.Require().NoError(err)
	s.False(out.Success)
	s.Equal("Deflect Missiles is not yet implemented, so using it spends nothing", out.Error)
	s.Equal(1, char.actionEconomy.ReactionsRemaining, "the reaction is not taken")
	row := activationRow(s.T(), out.Abilities, refs.Features.DeflectMissiles())
	s.False(row.CanUse, "its menu row says it cannot be used")
	s.Equal(out.Error, row.Reason)
}

func (s *AdvanceTestSuite) TestALevelTwoMonkSpendsKiOnStepOfTheWindAndDisengages() {
	char, _ := s.monkAtTwo()
	_, err := char.StartTurn(s.ctx, &StartTurnInput{TurnNumber: 1, Speed: 30})
	s.Require().NoError(err)

	out, err := char.AbilityOptionDefinition(&AbilityOptionInput{
		Ref: *refs.Features.StepOfTheWind(), Option: "disengage",
	})
	s.Require().NoError(err)
	s.Require().NoError(combat.Pay(char, out.Definition.Cost), "the held Step of the Wind's Disengage is paid")
	current, _, _ := char.ResourceStatus(resources.Ki)
	s.Equal(1, current, "one ki is spent: 2 to 1")
	given, onUser := out.Definition.StatusOnUser()
	s.True(onUser)
	s.Equal(refs.Statuses.Disengaging().ID, given, "using it gives the disengaging status")
}

func (s *AdvanceTestSuite) TestALevelTwoMonkUsesPatientDefenseAndIsGivenDodging() {
	char, _ := s.monkAtTwo()
	_, err := char.StartTurn(s.ctx, &StartTurnInput{TurnNumber: 1, Speed: 30})
	s.Require().NoError(err)
	s.Require().Equal(1, char.actionEconomy.BonusActionsRemaining)

	out, err := char.ActivateAbility(s.ctx, &ActivateAbilityInput{AbilityRef: refs.Features.PatientDefense()})
	s.Require().NoError(err)
	s.Require().True(out.Success, "the held Patient Defense activates: %s", out.Error)
	current, _, _ := char.ResourceStatus(resources.Ki)
	s.Equal(1, current, "one ki is spent: 2 to 1")
	s.Equal(0, char.actionEconomy.BonusActionsRemaining, "the bonus action is spent")
	s.Require().NotNil(out.Gives, "using it gives a status")
	s.Require().NotNil(out.Gives.Status)
	s.Equal("dodging", out.Gives.Status.ID, "using it gives the dodging status")
	s.Equal(combatActions.EffectSelf, out.Gives.To, "to the monk herself")
	for _, held := range char.Statuses() {
		s.NotEqual("dodging", held.ID, "the feature returns the giving; the holder applies it")
	}
}

func (s *AdvanceTestSuite) TestALevelTwoMonksKiFeaturesSurviveSaveAndLoad() {
	char, _ := s.monkAtTwo()

	raw, err := json.Marshal(mustToData(s.T(), char))
	s.Require().NoError(err)
	var data Data
	s.Require().NoError(json.Unmarshal(raw, &data))
	loaded, err := LoadFromData(s.ctx, &data, events.NewEventBus())
	s.Require().NoError(err)

	for _, id := range monkKiFeatures() {
		s.True(s.hasFeature(loaded, id), "%s survives save and load", id)
	}
}

// barbarianAtTwo takes the shared level-1 barbarian to barbarian level 2 the
// way a player does.
func (s *AdvanceTestSuite) barbarianAtTwo() *Character {
	char, err := newBarbarianDraft(s.T()).ToCharacter(s.ctx, "advancing-barbarian", s.bus)
	s.Require().NoError(err)
	char.experience = ExperienceThresholdForLevel(2)
	_, err = char.Advance(s.ctx, &AdvanceInput{
		ClassID:        classes.Barbarian,
		HitPointMethod: HitPointMethodAverage,
	})
	s.Require().NoError(err)
	s.Require().Equal(2, char.GetLevel())
	return char
}

func (s *AdvanceTestSuite) TestALevelTwoBarbariansRecklessAttackSurvivesSaveAndLoad() {
	char := s.barbarianAtTwo()

	raw, err := json.Marshal(mustToData(s.T(), char))
	s.Require().NoError(err)
	var data Data
	s.Require().NoError(json.Unmarshal(raw, &data))
	loaded, err := LoadFromData(s.ctx, &data, events.NewEventBus())
	s.Require().NoError(err)

	s.True(s.hasFeature(loaded, refs.Features.RecklessAttack().ID), "Reckless Attack survives save and load")
	_, err = loaded.StartTurn(s.ctx, &StartTurnInput{TurnNumber: 1, Speed: 30})
	s.Require().NoError(err)
	used, err := loaded.ActivateAbility(s.ctx, &ActivateAbilityInput{AbilityRef: refs.Features.RecklessAttack()})
	s.Require().NoError(err)
	s.Require().True(used.Success, "the reloaded Reckless Attack activates: %s", used.Error)
	s.Require().NotNil(used.Gives)
	s.Require().NotNil(used.Gives.Status)
	s.Equal(refs.Statuses.RecklessAttack().ID, used.Gives.Status.ID)
}

func (s *AdvanceTestSuite) TestABarbarianTakesLevelTwoAndGainsRecklessAttack() {
	char, err := newBarbarianDraft(s.T()).ToCharacter(s.ctx, "advancing-barbarian", s.bus)
	s.Require().NoError(err)
	char.experience = ExperienceThresholdForLevel(2)
	s.Require().False(s.hasFeature(char, refs.Features.RecklessAttack().ID))

	out, err := char.Advance(s.ctx, &AdvanceInput{
		ClassID:        classes.Barbarian,
		HitPointMethod: HitPointMethodAverage,
	})

	s.Require().NoError(err)
	s.Require().Len(out.Gained.Features, 1, "the barbarian's level-2 row brings one feature")
	s.Equal(refs.Features.RecklessAttack().ID, out.Gained.Features[0].ID)
	s.True(s.hasFeature(char, refs.Features.RecklessAttack().ID), "the barbarian holds Reckless Attack")
	for _, held := range char.Statuses() {
		s.NotEqual(refs.Statuses.RecklessAttack().ID, held.ID,
			"the level gives the feature, not the reckless_attack status")
	}

	// Used, the feature gives the status.
	_, err = char.StartTurn(s.ctx, &StartTurnInput{TurnNumber: 1, Speed: 30})
	s.Require().NoError(err)
	used, err := char.ActivateAbility(s.ctx, &ActivateAbilityInput{AbilityRef: refs.Features.RecklessAttack()})
	s.Require().NoError(err)
	s.Require().True(used.Success, "the held Reckless Attack activates: %s", used.Error)
	s.Require().NotNil(used.Gives)
	s.Require().NotNil(used.Gives.Status)
	s.Equal(refs.Statuses.RecklessAttack().ID, used.Gives.Status.ID,
		"using it gives the reckless_attack status")
}

func (s *AdvanceTestSuite) TestALevelRaisesThePoolWithoutStandingUpADyingCharacter() {
	char := s.fighter()
	char.hitPoints = 0
	before := char.GetMaxHitPoints()

	out, err := char.Advance(s.ctx, &AdvanceInput{
		ClassID:        classes.Fighter,
		HitPointMethod: HitPointMethodAverage,
	})

	s.Require().NoError(err)
	s.Equal(before+out.Entry.HitPointGain, char.GetMaxHitPoints())
	s.Equal(0, char.GetHitPoints(),
		"a dying character is still dying; a level is not healing")
}

func (s *AdvanceTestSuite) TestTheReturnedEntryCannotEditHistory() {
	char := s.fighter()
	out, err := char.Advance(s.ctx, &AdvanceInput{
		ClassID:        classes.Fighter,
		HitPointMethod: HitPointMethodAverage,
		Choices:        nil,
	})
	s.Require().NoError(err)

	out.Entry.Level = 99

	s.Equal(2, char.Levels()[1].Level)
}

// --- Design §9.3a at the CALL SITE, not just in the helpers ---

// oneFighterLevelAmongFive is a character whose class level and character
// level differ by four: one level taken in fighter, then four in wizard.
//
// R2.4 will not let Advance build this, and every Advance-driven test above
// uses a single-class fighter where the two numbers are equal — so those tests
// pass just as happily with the two arguments swapped inside Advance. This
// fixture is the one shape that tells them apart, and it is here so the rule
// Kirk's multiclass remark motivated is not the one rule with no test that
// would catch it breaking.
//
// Its hit dice pool is seeded at five so that resizing it is a visible act:
// a pool sized from the CLASS level would be asked to shrink, and shrinking is
// the one thing resizeClassResources refuses to do.
func (s *AdvanceTestSuite) oneFighterLevelAmongFive() *Character {
	levels := make([]LevelEntry, 0, 5)
	for i := 1; i <= 5; i++ {
		class := classes.Wizard
		if i == 1 {
			class = classes.Fighter
		}
		levels = append(levels, LevelEntry{Level: i, ClassID: class, HitPointMethod: HitPointMethodAverage})
	}

	char := &Character{
		id:            "one-fighter-level-among-five",
		classID:       classes.Fighter,
		levels:        levels,
		experience:    ExperienceThresholdForLevel(MaxCharacterLevel),
		hitDice:       10,
		hitPoints:     30,
		maxHitPoints:  30,
		abilityScores: shared.AbilityScores{abilities.CON: 10},
		resources:     pools.Pool{},
	}
	char.resources[string(resources.HitDice)] = hitDicePool(s.T(), 5)

	s.Require().Equal(5, char.GetLevel())
	s.Require().Equal(1, char.ClassLevel(classes.Fighter))
	return char
}

func (s *AdvanceTestSuite) TestAdvanceIndexesGrantsByClassLevelAndTheEntryByCharacterLevel() {
	char := s.oneFighterLevelAmongFive()

	out, err := char.Advance(s.ctx, &AdvanceInput{
		ClassID:        classes.Fighter,
		HitPointMethod: HitPointMethodAverage,
	})
	s.Require().NoError(err)

	// The grant. This is the second FIGHTER level, so Action Surge arrives —
	// even though it is the sixth CHARACTER level, which grants a fighter
	// nothing at all. Looking the grants up by the character level finds an
	// empty list and this assertion fails.
	s.Equal([]string{refs.Features.ActionSurge().ID}, refIDs(out.Gained.Features),
		"the second FIGHTER level is the one that grants Action Surge")
	s.True(s.hasFeature(char, refs.Features.ActionSurge().ID))

	// The entry. A level record entry is numbered by character level (R2.5):
	// entry n is level n+1, whatever class took it.
	s.Equal(6, out.Entry.Level, "the sixth level taken")
	s.Equal(6, char.Levels()[5].Level)
	s.Equal(6, char.GetLevel())

	// The two numbers, reported separately and not interchangeably.
	s.Equal(6, out.Gained.CharacterLevel)
	s.Equal(2, out.Gained.ClassLevel)

	// Hit dice count every level whatever class took it, so the pool grows
	// from five to six. Sized by the class level it would be asked to shrink
	// to two, which resizeClassResources refuses — leaving it at five.
	s.Equal(6, heldPool(char, resources.HitDice).Max,
		"hit dice are counted by the CHARACTER level")
}

func (s *AdvanceTestSuite) TestAdvanceSizesAClassPoolByTheClassLevel() {
	// The mirror of the assertion above, on a pool that is sized by the class
	// rather than by the character: a monk with two monk levels among six
	// reaches monk level 3, and gets three Ki points rather than seven.
	levels := make([]LevelEntry, 0, 6)
	for i := 1; i <= 6; i++ {
		class := classes.Wizard
		if i <= 2 {
			class = classes.Monk
		}
		levels = append(levels, LevelEntry{Level: i, ClassID: class, HitPointMethod: HitPointMethodAverage})
	}
	char := &Character{
		id:            "two-monk-levels-among-six",
		classID:       classes.Monk,
		levels:        levels,
		experience:    ExperienceThresholdForLevel(MaxCharacterLevel),
		hitDice:       8,
		hitPoints:     30,
		maxHitPoints:  30,
		abilityScores: shared.AbilityScores{abilities.CON: 10},
		resources:     pools.Pool{},
	}

	out, err := char.Advance(s.ctx, &AdvanceInput{
		ClassID:        classes.Monk,
		HitPointMethod: HitPointMethodAverage,
		Choices:        []choices.ChoiceData{monasticTradition(classes.OpenHand)},
	})
	s.Require().NoError(err)

	s.Equal(7, out.Gained.CharacterLevel)
	s.Equal(3, out.Gained.ClassLevel)
	s.Equal(3, heldPool(char, resources.Ki).Max,
		"Ki is sized by the MONK level, not by the seven levels this character holds")
	s.Equal(7, heldPool(char, resources.HitDice).Max,
		"and hit dice by every level it holds")
}

// --- rpg-project#1966: a paladin chooses its fighting style at level 2 ---

// paladin finalizes a level-1 paladin onto this suite's bus, with the
// experience for any level these tests take.
func (s *AdvanceTestSuite) paladin() *Character {
	char, err := newPaladinDraft(s.T()).ToCharacter(s.ctx, "advancing-paladin", s.bus)
	s.Require().NoError(err)
	char.experience = ExperienceThresholdForLevel(MaxCharacterLevel)
	return char
}

// paladinStyle is the level-2 choice naming style as the paladin's fighting
// style.
func paladinStyle(style fightingstyles.FightingStyle) choices.ChoiceData {
	return choices.ChoiceData{
		Category:               shared.ChoiceFightingStyle,
		Source:                 shared.SourceClass,
		ChoiceID:               choices.PaladinFightingStyle,
		FightingStyleSelection: &style,
	}
}

// paladinOrigin is the origin a paladin's style is saved with: a style has no
// ref of its own, so the class that offers it is what it came from.
const paladinOrigin = "ref:dnd5e:classes:paladin"

func (s *AdvanceTestSuite) TestAPaladinTakesAFightingStyleAtLevelTwo() {
	char := s.paladin()
	_, held := status.Find(char.Statuses(), refs.Statuses.FightingStyleDefense().ID)
	s.Require().False(held, "a level 1 paladin holds no style")

	reqs := char.NextLevelRequirements()
	s.Require().NotNil(reqs.FightingStyle, "paladin 2 asks for a fighting style")
	s.Equal(choices.PaladinFightingStyle, reqs.FightingStyle.ID)
	s.ElementsMatch([]fightingstyles.FightingStyle{
		fightingstyles.Defense, fightingstyles.Dueling,
		fightingstyles.GreatWeaponFighting, fightingstyles.Protection,
	}, reqs.FightingStyle.Options)

	out, err := char.Advance(s.ctx, &AdvanceInput{
		ClassID:        classes.Paladin,
		HitPointMethod: HitPointMethodAverage,
		Choices:        []choices.ChoiceData{paladinStyle(fightingstyles.Defense)},
	})

	s.Require().NoError(err)
	s.Equal(2, char.GetLevel())
	style, ok := status.Find(char.Statuses(), "fighting_style_defense")
	s.Require().True(ok, "the paladin holds the style it chose")
	s.Equal(paladinOrigin, style.With[status.FromHole], "the paladin's class is what it came from")
	s.Contains(out.Gained.Statuses, "fighting_style_defense")
}

func (s *AdvanceTestSuite) TestAPaladinIsRefusedLevelTwoWithoutAFightingStyle() {
	char := s.paladin()
	// ToData stamps UpdatedAt with the wall clock; it is zeroed on both sides.
	snapshot := func() *Data {
		data := mustToData(s.T(), char)
		data.UpdatedAt = time.Time{}
		return data
	}
	before := snapshot()

	out, err := char.Advance(s.ctx, &AdvanceInput{
		ClassID:        classes.Paladin,
		HitPointMethod: HitPointMethodAverage,
	})

	s.Require().Error(err)
	s.Nil(out)
	s.ErrorContains(err, "Choose a fighting style",
		"the refusal is the validator's: the style was asked for and not answered")
	s.Equal(1, char.GetLevel(), "the character is still level 1")
	s.Equal(before, snapshot(), "nothing was saved")
}

func (s *AdvanceTestSuite) TestAPaladinIsRefusedAStyleItIsNotOffered() {
	char := s.paladin()

	out, err := char.Advance(s.ctx, &AdvanceInput{
		ClassID:        classes.Paladin,
		HitPointMethod: HitPointMethodAverage,
		Choices:        []choices.ChoiceData{paladinStyle(fightingstyles.Archery)},
	})

	s.Require().Error(err)
	s.Nil(out)
	s.ErrorContains(err, "Archery is not offered")
	s.Equal(1, char.GetLevel(), "the character is still level 1")
	_, held := status.Find(char.Statuses(), "fighting_style_archery")
	s.False(held)
}

func (s *AdvanceTestSuite) TestAPaladinsFightingStyleSurvivesSaveAndLoad() {
	char := s.paladin()
	_, err := char.Advance(s.ctx, &AdvanceInput{
		ClassID:        classes.Paladin,
		HitPointMethod: HitPointMethodAverage,
		Choices:        []choices.ChoiceData{paladinStyle(fightingstyles.Dueling)},
	})
	s.Require().NoError(err)

	loaded, err := Load(s.ctx, mustToData(s.T(), char))
	s.Require().NoError(err)

	style, ok := status.Find(loaded.Statuses(), "fighting_style_dueling")
	s.Require().True(ok, "the style survives the round trip")
	s.Equal(paladinOrigin, style.With[status.FromHole], "its origin survives the round trip")
	recorded := loaded.Levels()[1].Choices
	s.Require().Len(recorded, 1)
	s.Require().NotNil(recorded[0].FightingStyleSelection)
	s.Equal(fightingstyles.Dueling, *recorded[0].FightingStyleSelection, "the record keeps the choice")
}

func (s *AdvanceTestSuite) TestStatusesAtLevelGivesAPaladinItsStyleAtTwo() {
	defense := fightingstyles.Defense
	holds := func(class classes.Class, level int) bool {
		out, err := StatusesAtLevel(&StatusesAtLevelInput{Class: class, Level: level, FightingStyle: &defense})
		s.Require().NoError(err)
		_, ok := status.Find(out.Statuses, "fighting_style_defense")
		return ok
	}

	s.False(holds(classes.Paladin, 1), "a level 1 paladin has not yet chosen its style")
	s.True(holds(classes.Paladin, 2), "a level 2 paladin holds it")
	s.True(holds(classes.Fighter, 1), "a level 1 fighter still holds it")
	s.False(holds(classes.Bard, 2), "a class whose rows never ask for a style is given it at no level")
}

// TestARogueTakesLevelThreeWithNoArchetypeAndTheSheetSaysSo: no Roguish
// Archetype plays yet (rpg-project#2062), so rogue 3 asks none and is
// taken; the sheet says the choice is not available yet, and an answer
// naming one is refused in its words. Before level 3 nothing is said.
func (s *AdvanceTestSuite) TestARogueTakesLevelThreeWithNoArchetypeAndTheSheetSaysSo() {
	char, err := newRogueDraft(s.T()).ToCharacter(s.ctx, "rogue-to-three", s.bus)
	s.Require().NoError(err)
	char.experience = ExperienceThresholdForLevel(MaxCharacterLevel)
	_, err = char.Advance(s.ctx, &AdvanceInput{ClassID: classes.Rogue, HitPointMethod: HitPointMethodAverage})
	s.Require().NoError(err)
	s.Empty(char.SubclassNotAvailable(), "level 2 has not reached the choice")

	_, err = char.Advance(s.ctx, &AdvanceInput{
		ClassID: classes.Rogue, HitPointMethod: HitPointMethodAverage,
		Choices: []choices.ChoiceData{subclassChoice("rogue-archetype", classes.Thief)},
	})
	s.Require().Error(err)
	s.ErrorContains(err, "Thief is not available yet")

	_, err = char.Advance(s.ctx, &AdvanceInput{ClassID: classes.Rogue, HitPointMethod: HitPointMethodAverage})
	s.Require().NoError(err)
	s.Equal(3, char.GetLevel())
	s.Empty(char.Subclass())
	s.Equal("Choosing your Roguish Archetype is not available yet.", char.SubclassNotAvailable())

	champion, err := newFighterDraft(s.T()).ToCharacter(s.ctx, "fighter-sheet", s.bus)
	s.Require().NoError(err)
	s.Empty(champion.SubclassNotAvailable(), "a fighter's class offers an archetype")
}
