package races

import "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"

// Offered reports whether a draft may take race: a race the catalogue
// holds, or a subrace with a row under its race (the Dark Elf has none, so
// it is not offered, as a subclass with no row is not). A subrace's traits
// come only from its row; one with no row would be its race and nothing
// more, under its own name.
func Offered(race Race) bool {
	if race.IsSubrace() {
		return GetSubraceData(race.ParentRace(), race) != nil
	}
	return RaceData[race] != nil
}

// AbilityIncreases is what race and subrace add to the ability scores:
// the race's Data.AbilityIncreases and the subrace's row's, summed (a Hill
// Dwarf's Con +2 and Wis +1). Empty when the catalogue holds neither. A
// new map each call: writing to it reaches no row.
func AbilityIncreases(race Race, subrace Subrace) map[abilities.Ability]int {
	out := map[abilities.Ability]int{}
	if data := RaceData[race]; data != nil {
		for ability, by := range data.AbilityIncreases {
			out[ability] += by
		}
	}
	if sub := GetSubraceData(race, subrace); sub != nil {
		for ability, by := range sub.AbilityIncreases {
			out[ability] += by
		}
	}
	return out
}

// Speed is the walking speed in feet race and subrace give: the subrace's
// row's when it has one (the Wood Elf's Fleet of Foot, 35), else the
// race's; 0 when the catalogue holds neither.
func Speed(race Race, subrace Subrace) int {
	if sub := GetSubraceData(race, subrace); sub != nil && sub.Speed > 0 {
		return sub.Speed
	}
	if data := RaceData[race]; data != nil {
		return data.Speed
	}
	return 0
}
