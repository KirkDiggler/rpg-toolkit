// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"encoding/json"
	"github.com/KirkDiggler/rpg-toolkit/rpgerr"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/armor"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character/choices"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// draconic_resilience_test.go is rpg-project#2004: a sorcerer chooses its
// Sorcerous Origin at creation, and the Draconic Bloodline's Draconic
// Resilience raises its unarmored armor class and its hit point maximum.
// The sorcerer from levelOneDraftOf has every score 14: Con +2, Dex +2.

// draconicOrigin is the subclass the draconic sorcerer's id is saved with.
const draconicOrigin = "ref:dnd5e:subclasses:draconic-bloodline"

// sorcererWith is a level 1 sorcerer draft whose origin is origin ("" for
// none), whatever the class offers.
func (s *LevelOneRowsSuite) sorcererWith(origin classes.Subclass) *Draft {
	return levelOneDraftAs(s.T(), classes.Sorcerer, func([]classes.Subclass) classes.Subclass { return origin })
}

// draconic is a new level 1 Draconic sorcerer.
func (s *LevelOneRowsSuite) draconic() *Character {
	char, err := s.sorcererWith(classes.DraconicBloodline).ToCharacter(s.ctx, "draconic-1", s.bus)
	s.Require().NoError(err)
	return char
}

// wearing is char saved and loaded wearing the armor ids, each put in the
// slot it is worn in (a shield in the off hand, armor in the armor slot).
func (s *LevelOneRowsSuite) wearing(char *Character, worn ...armor.ArmorID) *Character {
	data := mustToData(s.T(), char)
	if data.EquipmentSlots == nil {
		data.EquipmentSlots = map[InventorySlot]string{}
	}
	for _, id := range worn {
		data.Inventory = append(data.Inventory, InventoryItemData{Type: shared.EquipmentTypeArmor, ID: string(id), Quantity: 1})
		slot := SlotArmor
		if id == armor.Shield {
			slot = SlotOffHand
		}
		data.EquipmentSlots[slot] = string(id)
	}
	loaded, err := Load(s.ctx, data)
	s.Require().NoError(err)
	return loaded
}

// armorClass is the armor class the sheet shows: the statuses' answer over
// the sheet's own.
func (s *LevelOneRowsSuite) armorClass(char *Character) int {
	out, err := char.HeldStatusView(&HeldStatusViewInput{})
	s.Require().NoError(err)
	return out.Sheet.ArmorClass
}

func (s *LevelOneRowsSuite) TestASorcererMustChooseAnOriginAtCreation() {
	none := s.sorcererWith("")
	s.False(none.IsClassComplete(), "no origin: the class step is not done")
	_, err := none.ToCharacter(s.ctx, "sorcerer-none", s.bus)
	s.Require().Error(err, "a sorcerer with no origin is refused")
	s.Contains(err.Error(), "Sorcerous Origin required", "in words the player reads")

	wild := s.sorcererWith(classes.WildMagic)
	s.False(wild.IsClassComplete(), "Wild Magic is not offered")
	_, err = wild.ToCharacter(s.ctx, "sorcerer-wild", s.bus)
	s.Require().Error(err, "Wild Magic is not built")
	s.Contains(err.Error(), "Wild Magic is not offered", "the refusal names the pick in player words")

	draconic := s.sorcererWith(classes.DraconicBloodline)
	s.True(draconic.IsClassComplete())
	_, err = draconic.ToCharacter(s.ctx, "sorcerer-draconic", s.bus)
	s.NoError(err)
}

func (s *LevelOneRowsSuite) TestADraconicSorcererIsCreatedHoldingDraconicResilience() {
	char := s.draconic()

	held, ok := status.Find(char.Statuses(), refs.Statuses.DraconicResilience().ID)
	s.Require().True(ok, "it holds draconic_resilience")
	s.Equal(draconicOrigin, held.With[status.FromHole], "given by the origin, not the class")
	s.Equal(9, char.GetMaxHitPoints(), "6 + Con 2, plus sorcerer level 1")
	s.Equal(9, char.GetHitPoints(), "full: 9 of 9, not 8 of 9")
}

// TestADraconicSorcerersArmorClass: 13 + Dexterity unarmored, a shield
// still adds, and in armor the 2014 rule gives nothing.
func (s *LevelOneRowsSuite) TestADraconicSorcerersArmorClass() {
	char := s.draconic()

	s.Equal(15, s.armorClass(char), "unarmored: 13 + Dex 2")
	s.Equal(17, s.armorClass(s.wearing(char, armor.Shield)), "and a shield adds 2")
	s.Equal(13, s.armorClass(s.wearing(char, armor.Leather)), "leather: 11 + Dex 2, nothing from the scales")
	s.Equal(15, s.armorClass(s.wearing(char, armor.Leather, armor.Shield)), "leather and a shield: 13 + 2")
}

// toLevelTwo advances a level 1 sorcerer to 2 with average hit points,
// answering the one spell the level asks for.
func (s *LevelOneRowsSuite) toLevelTwo(char *Character) (*AdvanceOutput, error) {
	char.experience = ExperienceThresholdForLevel(2)
	spellbook := char.NextLevelRequirements().Spellbook
	s.Require().NotNil(spellbook, "sorcerer level 2 asks for one spell")
	return char.Advance(s.ctx, &AdvanceInput{
		ClassID: classes.Sorcerer, HitPointMethod: HitPointMethodAverage,
		Choices: []choices.ChoiceData{{
			Category: shared.ChoiceSpells, Source: shared.SourceClass, ChoiceID: spellbook.ID,
			SpellSelection: spellbook.Options[:spellbook.Count],
		}},
	})
}

// feasted is a world's status raising the maximum by 2 (the castle
// kitchen's Feasted), the game that has it, and the status as given.
func (s *LevelOneRowsSuite) feasted() (*status.Game, status.Data) {
	doc := `{"name":"Feasted","changes":[{"max_hit_points":2}],"maintenance":[{"ends_on":"rest"}],"again":"refused"}`
	game, err := status.RulebookGame().WithWorld(map[string]json.RawMessage{"feasted": json.RawMessage(doc)})
	s.Require().NoError(err)
	given, err := game.Give(&status.GiveInput{ID: "feasted", With: map[string]any{status.GiverHole: "the kitchen"}})
	s.Require().NoError(err)
	data, err := status.ToData(given.Status)
	s.Require().NoError(err)
	return game, data
}

func (s *LevelOneRowsSuite) TestADraconicSorcererGainsOneMoreHitPointEachLevel() {
	char := s.draconic()

	out, err := s.toLevelTwo(char)

	s.Require().NoError(err)
	s.Equal(4+2, out.Gained.HitPointGain, "the level's own gain: average d6 4, Con 2")
	s.Equal(9+4+2+1, char.GetMaxHitPoints(), "and the scales grow by a level")
	s.Equal(9+4+2+1, char.GetHitPoints(), "current follows the maximum's growth")
}

func (s *LevelOneRowsSuite) TestADamagedSorcererRisesByTheGrowthNotToFull() {
	char := s.draconic()
	char.hitPoints = 3

	_, err := s.toLevelTwo(char)

	s.Require().NoError(err)
	s.Equal(16, char.GetMaxHitPoints())
	s.Equal(3+7, char.GetHitPoints(), "3 plus the maximum's growth of 7; a level is not a rest")
}

func (s *LevelOneRowsSuite) TestALevelIsRefusedWhenTheMaximumCannotBeRead() {
	char := s.draconic()
	_, feasted := s.feasted()
	char.SetStatuses(append(char.Statuses(), feasted))

	_, err := s.toLevelTwo(char)

	s.Require().Error(err, "a world's status with no game: the maximum cannot be read")
	s.Contains(err.Error(), "hit point maximum")
	s.Contains(err.Error(), "feasted")
	s.Equal(rpgerr.CodeInternal, rpgerr.GetCode(err),
		"the host did not give the character its game: a wiring fault, not the player's bad request")
	s.Equal(1, char.GetLevel(), "nothing is committed")
	s.Equal(9, char.GetHitPoints(), "current is not moved by a growth nobody could read")
}

func (s *LevelOneRowsSuite) TestWithItsGameSetALevelCountsEveryRaise() {
	char := s.draconic()
	game, feasted := s.feasted()
	char.ReadStatusesIn(game)
	char.SetStatuses(append(char.Statuses(), feasted))
	s.Require().Equal(11, char.GetMaxHitPoints(), "8 base, 1 scales, 2 feasted")
	s.Require().Equal(9, char.GetHitPoints(), "a raise given in play does not move current")

	_, err := s.toLevelTwo(char)

	s.Require().NoError(err)
	s.Equal(18, char.GetMaxHitPoints())
	s.Equal(16, char.GetHitPoints(), "9 plus the growth of 7, the scales' point counted")
}

func (s *LevelOneRowsSuite) TestADraconicSorcererSurvivesSaveAndLoad() {
	data := s.savedAndLoaded(s.draconic())

	held, ok := status.Find(data.Statuses, refs.Statuses.DraconicResilience().ID)
	s.Require().True(ok)
	s.Equal(draconicOrigin, held.With[status.FromHole])
	s.Equal(9, data.HitPoints, "current is saved full")
	loaded, err := Load(s.ctx, data)
	s.Require().NoError(err)
	s.Equal(9, loaded.GetMaxHitPoints(), "the saved base 8 plus the raise")
}

func (s *LevelOneRowsSuite) TestStatusesAtLevelGivesADraconicSorcererItsResilience() {
	sorcerer, err := StatusesAtLevel(&StatusesAtLevelInput{Class: classes.Sorcerer, Level: 1, Subclass: classes.DraconicBloodline})
	s.Require().NoError(err)
	held, ok := status.Find(sorcerer.Statuses, refs.Statuses.DraconicResilience().ID)
	s.Require().True(ok)
	s.Equal(draconicOrigin, held.With[status.FromHole])

	fighter, err := StatusesAtLevel(&StatusesAtLevelInput{Class: classes.Fighter, Level: 1})
	s.Require().NoError(err)
	_, ok = status.Find(fighter.Statuses, refs.Statuses.DraconicResilience().ID)
	s.False(ok)
}

func (s *LevelOneRowsSuite) TestTheDraconicResilienceRowSaysWhatItDoes() {
	out, err := s.draconic().HeldStatusView(&HeldStatusViewInput{})
	s.Require().NoError(err)

	found := false
	for _, row := range out.Statuses {
		if row.Ref.ID == refs.Statuses.DraconicResilience().ID {
			found = true
			s.Equal("Draconic Resilience", row.Title)
			s.Equal("While you wear no armor, your armor class is 13 + your Dexterity modifier. "+
				"Your hit point maximum rises by 1 for each sorcerer level.", row.Detail)
		}
	}
	s.True(found, "Draconic Resilience is a row on the sheet")
}
