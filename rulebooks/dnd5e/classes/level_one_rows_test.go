package classes

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/proficiencies"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
)

// allClasses is every class this rulebook defines, each of which creation
// builds from its level 1 row.
var allClasses = []Class{
	Barbarian, Bard, Cleric, Druid, Fighter, Monk,
	Paladin, Ranger, Rogue, Sorcerer, Warlock, Wizard,
}

// levelOneProficiencies collects the armour, weapon and tool proficiencies a
// class's level 1 rows give, the only place creation reads them from.
func levelOneProficiencies(class Class) (
	armor []proficiencies.Armor, weapon []proficiencies.Weapon, tool []proficiencies.Tool,
) {
	for _, grant := range GetGrantsForLevel(class, 1) {
		armor = append(armor, grant.ArmorProficiencies...)
		weapon = append(weapon, grant.WeaponProficiencies...)
		tool = append(tool, grant.ToolProficiencies...)
	}
	return armor, weapon, tool
}

// TestEveryClassLevelOneRowGivesItsClassDataProficiencies pins the two homes
// of a class's proficiencies together: what its level 1 row gives creation,
// and what [Data] states (and rpg-api shows the player at creation). A class
// whose row says less than its Data is a character promised proficiencies it
// does not get.
func TestEveryClassLevelOneRowGivesItsClassDataProficiencies(t *testing.T) {
	for _, class := range allClasses {
		t.Run(string(class), func(t *testing.T) {
			data := GetData(class)
			require.NotNil(t, data)

			armor, weapon, tool := levelOneProficiencies(class)
			require.ElementsMatch(t, data.Armor, armor, "armour proficiencies")
			require.ElementsMatch(t, data.Weapons, weapon, "weapon proficiencies")
			require.ElementsMatch(t, data.Tools, tool, "tool proficiencies")
		})
	}
}

// TestEveryClassStartsWithItsFixedKit is the dnd5eapi snapshot's fixed kit for
// the six classes that had no level 1 row, granted by that row. The ids are
// this codebase's own where the two spell an item differently, and the
// ranger's twenty arrows are the catalog's one bundle, arrows-20.
func TestEveryClassStartsWithItsFixedKit(t *testing.T) {
	type alias struct {
		id       shared.EquipmentID
		quantity int
	}
	aliases := map[string]alias{
		"leather-armor":  {id: "leather"},
		"explorers-pack": {id: "explorer-pack"},
		"arrow":          {id: "arrows-20", quantity: 1},
	}

	for _, tc := range []struct {
		class Class
		file  string
	}{
		{class: Druid, file: "druid"},
		{class: Paladin, file: "paladin"},
		{class: Ranger, file: "ranger"},
		{class: Sorcerer, file: "sorcerer"},
		{class: Warlock, file: "warlock"},
		{class: Wizard, file: "wizard"},
	} {
		t.Run(tc.file, func(t *testing.T) {
			want := map[shared.EquipmentID]int{}
			for index, quantity := range apiStartingEquipment(t, tc.file) {
				id := shared.EquipmentID(index)
				if a, ok := aliases[index]; ok {
					id = a.id
					if a.quantity > 0 {
						quantity = a.quantity
					}
				}
				want[id] += quantity
			}
			require.NotEmpty(t, want, "the snapshot lists a fixed kit for %s", tc.class)

			require.Equal(t, want, grantedEquipment(tc.class))
		})
	}
}
