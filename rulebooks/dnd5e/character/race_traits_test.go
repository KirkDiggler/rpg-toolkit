// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character/choices"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/languages"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/proficiencies"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/races"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/skills"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// traitState is what the rulebook does with a 2014 level-1 racial trait.
type traitState int

const (
	// plays: the trait reaches the sheet and does what it says (a
	// proficiency held, a score raised, a sense held, a question asked).
	plays traitState = iota
	// described: the race or subrace has a row for it (a races.Trait the
	// sheet can show), and nothing plays it yet.
	described
	// notBuilt: nothing carries it.
	notBuilt
)

// raceTrait is one 2014 level-1 trait of a race or subrace, and what this
// build does with it. row is its races.Trait ID when it has one. built is
// what having it would look like on a sheet made of the race (a Sage
// wizard, [raceTraitSheet]): it must hold for plays, and must NOT hold for
// notBuilt, so building one fails here until the table says so. why is
// owed by every trait that is not played.
type raceTrait struct {
	name  string
	state traitState
	row   string
	built func(*traitSheet) bool
	why   string
}

// RaceTraitsSuite is the guard rpg-project#2088 asks for: every race and
// subrace the game offers names each of its 2014 level-1 traits, and each
// is played, a row not yet in play, or not built with a reason. A trait
// whose data is commented out, or a row no reader reaches, fails here.
type RaceTraitsSuite struct {
	suite.Suite
}

func TestRaceTraitsSuite(t *testing.T) { suite.Run(t, new(RaceTraitsSuite)) }

// raceTraits2014 is the 2014 PHB's level-1 traits of each race and subrace
// the game offers (age, alignment and size are not traits a sheet plays).
// A subrace's own traits are listed under it; its race's apply too.
var raceTraits2014 = map[races.Race][]raceTrait{
	races.Dwarf: {
		{name: "Ability Score Increase (Con +2)", state: plays, built: raised(abilities.CON, 2)},
		{name: "Speed 25", state: plays, built: speed(25)},
		{name: "Darkvision", state: plays, row: "darkvision", built: holdsStatus("darkvision")},
		{name: "Dwarven Resilience", state: described, row: "dwarven-resilience",
			why: "advantage on saves against poison and resistance to poison damage: no status gives it"},
		{name: "Dwarven Combat Training", state: plays, built: wields(proficiencies.WeaponBattleaxe,
			proficiencies.WeaponHandaxe, proficiencies.WeaponLightHammer, proficiencies.WeaponWarhammer)},
		{name: "Tool Proficiency", state: plays, built: picksTool},
		{name: "Stonecunning", state: described, row: "stonecunning",
			why: "double proficiency on History checks about stonework: no check reads it"},
		{name: "Languages", state: plays, built: speaks(languages.Common, languages.Dwarvish)},
	},
	races.HillDwarf: {
		{name: "Ability Score Increase (Wis +1)", state: plays, built: raised(abilities.WIS, 1)},
		{name: "Dwarven Toughness", state: plays, row: "dwarven-toughness", built: func(t *traitSheet) bool {
			return holdsStatus("dwarven_toughness")(t) && t.char.GetMaxHitPoints() == t.data.MaxHitPoints+t.char.GetLevel()
		}},
	},
	races.MountainDwarf: {
		{name: "Ability Score Increase (Str +2)", state: plays, built: raised(abilities.STR, 2)},
		{name: "Dwarven Armor Training", state: plays, built: wears(proficiencies.ArmorLight, proficiencies.ArmorMedium)},
	},
	races.Elf: {
		{name: "Ability Score Increase (Dex +2)", state: plays, built: raised(abilities.DEX, 2)},
		{name: "Speed 30", state: plays, built: speed(30)},
		{name: "Darkvision", state: plays, row: "darkvision", built: holdsStatus("darkvision")},
		{name: "Keen Senses", state: plays, row: "keen-senses", built: trained(skills.Perception)},
		{name: "Fey Ancestry", state: described, row: "fey-ancestry",
			why: "advantage against being charmed and no magical sleep: no status gives it"},
		{name: "Trance", state: described, row: "trance", why: "a four-hour long rest: rests do not read it"},
		{name: "Languages", state: plays, built: speaks(languages.Common, languages.Elvish)},
	},
	races.HighElf: {
		{name: "Ability Score Increase (Int +1)", state: plays, built: raised(abilities.INT, 1)},
		{name: "Elf Weapon Training", state: plays, built: wields(proficiencies.WeaponLongsword,
			proficiencies.WeaponShortsword, proficiencies.WeaponShortbow, proficiencies.WeaponLongbow)},
		{name: "Cantrip (one wizard cantrip)", state: notBuilt, built: asksCantrip,
			why: "no question asks it (choices.HighElfCantrip is an id nothing reads)"},
		{name: "Extra Language", state: plays, built: picksLanguage},
	},
	races.WoodElf: {
		{name: "Ability Score Increase (Wis +1)", state: plays, built: raised(abilities.WIS, 1)},
		{name: "Elf Weapon Training", state: plays, built: wields(proficiencies.WeaponLongsword,
			proficiencies.WeaponShortsword, proficiencies.WeaponShortbow, proficiencies.WeaponLongbow)},
		{name: "Fleet of Foot", state: plays, row: "fleet-of-foot", built: speed(35)},
		{name: "Mask of the Wild", state: described, row: "mask-of-the-wild",
			why: "hide when lightly obscured by nature: hiding does not read it"},
	},
	races.DarkElf: {
		{name: "Ability Score Increase (Cha +1)", state: notBuilt, built: raised(abilities.CHA, 1),
			why: notOfferedWhy},
		{name: "Superior Darkvision", state: notBuilt, built: hasRow("superior-darkvision"),
			why: notOfferedWhy},
		{name: "Sunlight Sensitivity", state: notBuilt, built: hasRow("sunlight-sensitivity"),
			why: notOfferedWhy},
		{name: "Drow Magic", state: notBuilt, built: hasRow("drow-magic"),
			why: notOfferedWhy},
		{name: "Drow Weapon Training", state: notBuilt, built: wields(proficiencies.WeaponRapier, proficiencies.WeaponShortsword),
			why: notOfferedWhy},
	},
	races.Halfling: {
		{name: "Ability Score Increase (Dex +2)", state: plays, built: raised(abilities.DEX, 2)},
		{name: "Speed 25", state: plays, built: speed(25)},
		{name: "Lucky", state: described, row: "lucky", why: "reroll a natural 1: rolls do not read it"},
		{name: "Brave", state: described, row: "brave", why: "advantage against being frightened: no status gives it"},
		{name: "Halfling Nimbleness", state: described, row: "halfling-nimbleness",
			why: "move through a larger creature's space: movement does not read it"},
		{name: "Languages", state: plays, built: speaks(languages.Common, languages.Halfling)},
	},
	races.LightfootHalfling: {
		{name: "Ability Score Increase (Cha +1)", state: plays, built: raised(abilities.CHA, 1)},
		{name: "Naturally Stealthy", state: described, row: "naturally-stealthy",
			why: "hide behind a larger creature: hiding does not read it"},
	},
	races.StoutHalfling: {
		{name: "Ability Score Increase (Con +1)", state: plays, built: raised(abilities.CON, 1)},
		{name: "Stout Resilience", state: described, row: "stout-resilience",
			why: "advantage on saves against poison and resistance to poison damage: no status gives it"},
	},
	races.Human: {
		{name: "Ability Score Increase (+1 each)", state: plays, built: raisedAll(1)},
		{name: "Speed 30", state: plays, built: speed(30)},
		{name: "Languages (Common and one extra)", state: plays, built: func(t *traitSheet) bool {
			return speaks(languages.Common)(t) && picksLanguage(t)
		}},
	},
	races.Dragonborn: {
		{name: "Ability Score Increase (Str +2, Cha +1)", state: plays, built: func(t *traitSheet) bool {
			return raised(abilities.STR, 2)(t) && raised(abilities.CHA, 1)(t)
		}},
		{name: "Speed 30", state: plays, built: speed(30)},
		{name: "Draconic Ancestry", state: described, row: "draconic-ancestry",
			why: "a row only: no question asks the dragon, so Breath Weapon and the resistance have no damage type"},
		{name: "Breath Weapon", state: described, row: "breath-weapon", why: "no action or feature gives it"},
		{name: "Damage Resistance", state: described, row: "damage-resistance", why: "no status gives it"},
		{name: "Languages", state: plays, built: speaks(languages.Common, languages.Draconic)},
	},
	races.Gnome: {
		{name: "Ability Score Increase (Int +2)", state: plays, built: raised(abilities.INT, 2)},
		{name: "Speed 25", state: plays, built: speed(25)},
		{name: "Darkvision", state: plays, row: "darkvision", built: holdsStatus("darkvision")},
		{name: "Gnome Cunning", state: described, row: "gnome-cunning",
			why: "advantage on Int, Wis and Cha saves against magic: no status gives it"},
		{name: "Languages", state: plays, built: speaks(languages.Common, languages.Gnomish)},
	},
	races.ForestGnome: {
		{name: "Ability Score Increase (Dex +1)", state: plays, built: raised(abilities.DEX, 1)},
		{name: "Natural Illusionist", state: described, row: "natural-illusionist",
			why: "the minor illusion cantrip: not given to the sheet"},
		{name: "Speak with Small Beasts", state: described, row: "speak-with-small-beasts",
			why: "talk with small beasts: nothing reads it"},
	},
	races.RockGnome: {
		{name: "Ability Score Increase (Con +1)", state: plays, built: raised(abilities.CON, 1)},
		{name: "Artificer's Lore", state: described, row: "artificers-lore",
			why: "double proficiency on History checks about magic items: no check reads it"},
		{name: "Tinker (tinker's tools)", state: plays, built: func(t *traitSheet) bool {
			return slices.Contains(t.data.ToolProficiencies, proficiencies.ToolTinker)
		}},
		{name: "Tinker (devices)", state: described, row: "tinker",
			why: "the clockwork toy, fire starter and music box: nothing builds them"},
	},
	races.HalfElf: {
		{name: "Ability Score Increase (Cha +2)", state: plays, built: raised(abilities.CHA, 2)},
		{name: "Ability Score Increase (two others +1)", state: notBuilt, built: raisedTwoOthers,
			why: "races.Data.AbilityChoice is data no question asks"},
		{name: "Speed 30", state: plays, built: speed(30)},
		{name: "Darkvision", state: plays, row: "darkvision", built: holdsStatus("darkvision")},
		{name: "Fey Ancestry", state: described, row: "fey-ancestry",
			why: "advantage against being charmed and no magical sleep: no status gives it"},
		{name: "Skill Versatility", state: plays, built: picksSkills},
		{name: "Languages (Common, Elvish and one extra)", state: plays, built: func(t *traitSheet) bool {
			return speaks(languages.Common, languages.Elvish)(t) && picksLanguage(t)
		}},
	},
	races.HalfOrc: {
		{name: "Ability Score Increase (Str +2, Con +1)", state: plays, built: func(t *traitSheet) bool {
			return raised(abilities.STR, 2)(t) && raised(abilities.CON, 1)(t)
		}},
		{name: "Speed 30", state: plays, built: speed(30)},
		{name: "Darkvision", state: plays, row: "darkvision", built: holdsStatus("darkvision")},
		{name: "Menacing", state: plays, row: "menacing", built: trained(skills.Intimidation)},
		{name: "Relentless Endurance", state: described, row: "relentless-endurance",
			why: "drop to 1 hit point instead of 0 once a long rest: no status gives it"},
		{name: "Savage Attacks", state: described, row: "savage-attacks",
			why: "an extra weapon die on a melee critical: attacks do not read it"},
		{name: "Languages", state: plays, built: speaks(languages.Common, languages.Orc)},
	},
	races.Tiefling: {
		{name: "Ability Score Increase (Cha +2, Int +1)", state: plays, built: func(t *traitSheet) bool {
			return raised(abilities.CHA, 2)(t) && raised(abilities.INT, 1)(t)
		}},
		{name: "Speed 30", state: plays, built: speed(30)},
		{name: "Darkvision", state: plays, row: "darkvision", built: holdsStatus("darkvision")},
		{name: "Hellish Resistance", state: described, row: "hellish-resistance",
			why: "resistance to fire damage: no status gives it"},
		{name: "Infernal Legacy", state: described, row: "infernal-legacy",
			why: "the thaumaturgy cantrip: not given to the sheet"},
		{name: "Languages", state: plays, built: speaks(languages.Common, languages.Infernal)},
	},
}

// notOfferedWhy is why the Dark Elf is in the survey and not offered: a
// subrace with no row is not offered (as a subclass with none is not), and
// its traits are not invented here (rpg-project#2089).
const notOfferedWhy = "not offered: the subrace has no row, and its 2014 traits are not written"

// Every race and subrace the game offers is in the table, and the table
// names no other but one it lists as not offered, every trait of which is
// not built, says why, and has no row; a draft is refused it in words.
func (s *RaceTraitsSuite) TestEveryOfferedRaceIsSurveyed() {
	var surveyedOffered []races.Race
	for _, race := range sortedKeys(raceTraits2014) {
		if races.Offered(race) {
			surveyedOffered = append(surveyedOffered, race)
			continue
		}
		parent, subrace := splitRace(race)
		s.Nil(races.GetSubraceData(parent, subrace), "%s is not offered: it has no row", race)
		for _, tr := range raceTraits2014[race] {
			s.Equal(notBuilt, tr.state, "%s %s: a race not offered builds nothing", race, tr.name)
			s.Equal(notOfferedWhy, tr.why, "%s %s", race, tr.name)
		}
		draft, err := NewDraft(&DraftConfig{ID: "not-offered", PlayerID: "p"})
		s.Require().NoError(err)
		s.EqualError(draft.SetRace(&SetRaceInput{RaceID: parent, SubraceID: subrace}),
			race.Name()+" is not available yet", "a draft is refused it")
	}
	s.Equal(sortedRaces(), surveyedOffered)
	s.Contains(sortedKeys(raceTraits2014), races.DarkElf, "the Dark Elf is listed, as not offered")
	s.False(races.Offered(races.DarkElf))
}

// Each trait is what the table says: played (and so built on the sheet),
// a row not yet in play (and so a row, with why), or not built (and so not
// on the sheet, with why).
func (s *RaceTraitsSuite) TestEveryTraitIsWhatTheSurveySays() {
	for race, traits := range raceTraits2014 {
		if !races.Offered(race) {
			continue // no sheet can be made of it (TestEveryOfferedRaceIsSurveyed)
		}
		sheet := raceTraitSheet(s, race)
		for _, tr := range traits {
			if tr.row != "" {
				s.True(sheet.hasRow(tr.row), "%s %s: its row %q is in the race's data", race, tr.name, tr.row)
			}
			switch tr.state {
			case plays:
				s.Require().NotNil(tr.built, "%s %s", race, tr.name)
				s.True(tr.built(sheet), "%s %s plays: it is on the sheet", race, tr.name)
			case described:
				s.NotEmpty(tr.row, "%s %s: a described trait has a row", race, tr.name)
				s.NotEmpty(tr.why, "%s %s: says why it does not play", race, tr.name)
			case notBuilt:
				s.NotEmpty(tr.why, "%s %s: says why it is not built", race, tr.name)
				s.Require().NotNil(tr.built, "%s %s: says what built would be", race, tr.name)
				s.False(tr.built(sheet), "%s %s is listed as not built, and is built: say so in the survey", race, tr.name)
			}
		}
	}
}

// Every row the data holds is a trait the survey names: a row cannot be
// added, or a trait renamed, without the survey saying what it does.
func (s *RaceTraitsSuite) TestEveryRowIsSurveyed() {
	for race := range raceTraits2014 {
		parent, subrace := splitRace(race)
		var rows []races.Trait
		if race.IsSubrace() {
			if sub := races.GetSubraceData(parent, subrace); sub != nil {
				rows = sub.Traits
			}
		} else if data := races.GetData(parent); data != nil {
			rows = data.Traits
		}
		for _, row := range rows {
			s.True(slices.ContainsFunc(raceTraits2014[race], func(tr raceTrait) bool { return tr.row == row.ID }),
				"%s's row %q is in the survey", race, row.ID)
		}
	}
}

// traitSheet is a race made a Sage wizard from baseScores, with what the
// race's offer asks.
type traitSheet struct {
	race, parent races.Race
	subrace      races.Subrace
	char         *Character
	data         *Data
	reqs         []*choices.Requirements
	// answer is the race's answer the sheet was made with, from its offer.
	answer RaceChoices
}

// baseScores are the scores every surveyed sheet is made from.
var baseScores = map[abilities.Ability]int{
	abilities.STR: 14, abilities.DEX: 10, abilities.CON: 14, abilities.INT: 15, abilities.WIS: 12, abilities.CHA: 8,
}

func splitRace(race races.Race) (races.Race, races.Subrace) {
	if race.IsSubrace() {
		return race.ParentRace(), race
	}
	return race, ""
}

func raceTraitSheet(s *RaceTraitsSuite, race races.Race) *traitSheet {
	parent, subrace := splitRace(race)
	p := &RaceProficienciesSuite{}
	p.SetT(s.T())
	p.SetupTest()
	char, answer := p.sheetAnswered(parent, subrace, classes.Wizard)
	return &traitSheet{race: race, parent: parent, subrace: subrace, char: char, answer: answer,
		data: mustToData(s.T(), char), reqs: choices.RaceRequirementsFor(parent, subrace)}
}

func (t *traitSheet) hasRow(id string) bool {
	var rows []races.Trait
	if t.race.IsSubrace() {
		if sub := races.GetSubraceData(t.parent, t.subrace); sub != nil {
			rows = sub.Traits
		}
	} else if data := races.GetData(t.parent); data != nil {
		rows = data.Traits
	}
	return slices.ContainsFunc(rows, func(r races.Trait) bool { return r.ID == id })
}

func raised(ability abilities.Ability, by int) func(*traitSheet) bool {
	return func(t *traitSheet) bool { return t.data.AbilityScores[ability] >= baseScores[ability]+by }
}

func raisedAll(by int) func(*traitSheet) bool {
	return func(t *traitSheet) bool {
		for ability, base := range baseScores {
			if t.data.AbilityScores[ability] < base+by {
				return false
			}
		}
		return true
	}
}

func speed(feet int) func(*traitSheet) bool {
	return func(t *traitSheet) bool { return t.char.GetSpeed() == feet }
}

func holdsStatus(id string) func(*traitSheet) bool {
	return func(t *traitSheet) bool {
		return slices.ContainsFunc(t.char.Statuses(), func(st status.Data) bool { return st.ID == id })
	}
}

func hasRow(id string) func(*traitSheet) bool {
	return func(t *traitSheet) bool { return t.hasRow(id) }
}

func wields(weapons ...proficiencies.Weapon) func(*traitSheet) bool {
	return func(t *traitSheet) bool {
		for _, w := range weapons {
			if !slices.Contains(t.data.WeaponProficiencies, w) {
				return false
			}
		}
		return true
	}
}

func wears(armor ...proficiencies.Armor) func(*traitSheet) bool {
	return func(t *traitSheet) bool {
		for _, a := range armor {
			if !slices.Contains(t.data.ArmorProficiencies, a) {
				return false
			}
		}
		return true
	}
}

func trained(want ...skills.Skill) func(*traitSheet) bool {
	return func(t *traitSheet) bool {
		for _, skill := range want {
			if _, ok := t.data.Skills[skill]; !ok {
				return false
			}
		}
		return true
	}
}

func speaks(langs ...languages.Language) func(*traitSheet) bool {
	return func(t *traitSheet) bool {
		for _, l := range langs {
			if !slices.Contains(t.data.Languages, l) {
				return false
			}
		}
		return true
	}
}

// picksTool: the race's offer asks a tool, and the tool answered is on
// the sheet.
func picksTool(t *traitSheet) bool {
	if !slices.ContainsFunc(t.reqs, func(r *choices.Requirements) bool { return r != nil && r.Tools != nil }) ||
		len(t.answer.Tools) == 0 {
		return false
	}
	for _, tool := range t.answer.Tools {
		if !slices.Contains(t.data.ToolProficiencies, proficiencies.Tool(tool)) {
			return false
		}
	}
	return true
}

// picksSkills: the race's offer asks skills, and as many skills as it asks
// are answered and on the sheet.
func picksSkills(t *traitSheet) bool {
	count := 0
	for _, r := range t.reqs {
		if r != nil && r.Skills != nil {
			count += r.Skills.Count
		}
	}
	if count == 0 || len(t.answer.Skills) != count {
		return false
	}
	return trained(t.answer.Skills...)(t)
}

// picksLanguage: the race's offer asks a language, and the language
// answered is on the sheet.
func picksLanguage(t *traitSheet) bool {
	if !slices.ContainsFunc(t.reqs, func(r *choices.Requirements) bool { return r != nil && len(r.Languages) > 0 }) ||
		len(t.answer.Languages) == 0 {
		return false
	}
	return speaks(t.answer.Languages...)(t)
}

// raisedTwoOthers: two abilities besides Charisma are each raised by one.
func raisedTwoOthers(t *traitSheet) bool {
	raised := 0
	for ability, base := range baseScores {
		if ability != abilities.CHA && t.data.AbilityScores[ability] >= base+1 {
			raised++
		}
	}
	return raised >= 2
}

func asksCantrip(t *traitSheet) bool {
	return slices.ContainsFunc(t.reqs, func(r *choices.Requirements) bool { return r != nil && r.Cantrips != nil })
}
