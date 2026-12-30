package character

import (
	"context"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character/choices"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/weaponattack"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/skills"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/weapons"
)

// level_one_rows_test.go is rpg-project#1990 at creation: the six classes
// that had no level 1 row are created holding the proficiencies and the fixed
// kit their row now gives, through the Draft a player uses, and keep them
// across a save and a load.

// LevelOneRowsSuite builds characters through the Draft: the paladin from its
// fixture with a greatsword picked, the six from levelOneDraftOf.
type LevelOneRowsSuite struct {
	suite.Suite
	ctx context.Context
	bus events.EventBus
}

func (s *LevelOneRowsSuite) SetupTest() {
	s.ctx = context.Background()
	s.bus = events.NewEventBus()
}

func TestLevelOneRowsSuite(t *testing.T) {
	suite.Run(t, new(LevelOneRowsSuite))
}

// savedAndLoaded is the character's data after it has been saved, loaded and
// saved again, so an assertion on it is an assertion on what persists.
func (s *LevelOneRowsSuite) savedAndLoaded(char *Character) *Data {
	first, err := char.ToData()
	s.Require().NoError(err)
	loaded, err := Load(s.ctx, first)
	s.Require().NoError(err)
	again, err := loaded.ToData()
	s.Require().NoError(err)
	return again
}

// inventoryCounts is how many of each item id a saved inventory holds.
func inventoryCounts(data *Data) map[string]int {
	out := map[string]int{}
	for _, item := range data.Inventory {
		out[item.ID] += item.Quantity
	}
	return out
}

// TestAPaladinIsCreatedProficientWithItsGreatsword is the playtest finding: a
// paladin who chooses a martial weapon must add its proficiency bonus when it
// swings it.
func (s *LevelOneRowsSuite) TestAPaladinIsCreatedProficientWithItsGreatsword() {
	draft := newPaladinDraft(s.T())
	s.Require().NoError(draft.SetClass(&SetClassInput{
		ClassID: classes.Paladin,
		Choices: ClassChoices{
			Skills: []skills.Skill{skills.Athletics, skills.Religion},
			Equipment: []EquipmentChoiceSelection{
				{
					ChoiceID:           choices.PaladinWeaponsPrimary,
					OptionID:           choices.PaladinWeaponMartialShield,
					CategorySelections: []shared.EquipmentID{weapons.Greatsword},
				},
				{ChoiceID: choices.PaladinWeaponsSecondary, OptionID: choices.PaladinSecondaryJavelins},
				{ChoiceID: choices.PaladinPack, OptionID: choices.PaladinPackPriest},
				{
					ChoiceID:           choices.PaladinHolySymbol,
					OptionID:           choices.PaladinHolySymbolOption,
					CategorySelections: []shared.EquipmentID{"holy-symbol"},
				},
			},
		},
	}), "the player picks a greatsword as the martial weapon")
	char, err := draft.ToCharacter(s.ctx, "paladin-1", s.bus)
	s.Require().NoError(err)

	greatsword, err := weapons.GetByID(weapons.Greatsword)
	s.Require().NoError(err)
	s.Require().True(char.IsProficientWith(&greatsword), "a paladin is proficient with martial weapons")

	definition, err := weaponattack.Assemble(&weaponattack.Input{Wielder: char, Weapon: &greatsword})
	s.Require().NoError(err)
	s.Equal(char.GetAbilityModifier(abilities.STR)+char.ProficiencyBonus(), definition.Attack.AttackBonus,
		"Strength plus the proficiency bonus")
	s.Contains(inventoryCounts(s.savedAndLoaded(char)), string(weapons.Greatsword), "and it owns the greatsword")
}

// TestEachRowlessClassIsCreatedWithItsProficienciesAndKit covers the six
// classes that had no level 1 row: each, created through the Draft and saved
// and loaded, holds its class's armour and weapon proficiencies and its fixed
// kit.
func (s *LevelOneRowsSuite) TestEachRowlessClassIsCreatedWithItsProficienciesAndKit() {
	for _, tc := range []struct {
		class classes.Class
		kit   map[string]int
	}{
		{class: classes.Druid, kit: map[string]int{"leather": 1}},
		{class: classes.Paladin, kit: map[string]int{"chain-mail": 1}},
		{class: classes.Ranger, kit: map[string]int{"longbow": 1, "arrows-20": 1}},
		{class: classes.Sorcerer, kit: map[string]int{"dagger": 2}},
		{class: classes.Warlock, kit: map[string]int{"leather": 1, "dagger": 2}},
		{class: classes.Wizard, kit: map[string]int{"spellbook": 1}},
	} {
		s.Run(string(tc.class), func() {
			char, err := levelOneDraftOf(s.T(), tc.class).ToCharacter(s.ctx, string(tc.class)+"-1", s.bus)
			s.Require().NoError(err)
			data := s.savedAndLoaded(char)
			want := classes.GetData(tc.class)

			s.ElementsMatch(want.Armor, data.ArmorProficiencies, "armour proficiencies")
			s.ElementsMatch(want.Weapons, data.WeaponProficiencies, "weapon proficiencies")
			for _, tool := range want.Tools {
				s.Contains(data.ToolProficiencies, tool, "tool proficiencies")
			}

			held := inventoryCounts(data)
			for id, quantity := range tc.kit {
				s.GreaterOrEqual(held[id], quantity, "the fixed kit holds %d %s", quantity, id)
			}
		})
	}
}

// TestADruidsExplorersPackIsUnpackedIntoItsContents: the druid's fixed pack is
// materialized the way every starting pack is, into its contents.
func (s *LevelOneRowsSuite) TestADruidsExplorersPackIsUnpackedIntoItsContents() {
	char, err := levelOneDraftOf(s.T(), classes.Druid).ToCharacter(s.ctx, "druid-1", s.bus)
	s.Require().NoError(err)
	held := inventoryCounts(s.savedAndLoaded(char))
	s.Positive(held["bedroll"], "an explorer's pack holds a bedroll")
	s.NotContains(held, "explorer-pack", "the pack is unpacked, not held as a pack")
}
