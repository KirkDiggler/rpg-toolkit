// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/armor"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster/monsters"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monstertraits"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/races"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// CourierArmorTestSuite is armor class without the chain (task R5): the
// sheet's own armor class with what the holder's statuses answer to the
// armor class question, read off a cast of loaded sheets and their held
// statuses, and the projection that shows it.
//
// The EffectiveACTestSuite cases are re-expressed here with statuses, same
// numbers: unarmored 12 → 14 with unarmored defense, chain mail 16 → 17
// with defense, a monster's stat block 13. Its hit-deciding halves (the
// same roll hits one and misses the other) need the strike to read this
// armor class, which is R6's; they stay on the condition path until then.
type CourierArmorTestSuite struct {
	suite.Suite

	ctx  context.Context
	game *status.Game
}

func TestCourierArmorSuite(t *testing.T) {
	suite.Run(t, new(CourierArmorTestSuite))
}

func (s *CourierArmorTestSuite) SetupTest() {
	s.ctx = context.Background()
	game, err := status.NewGame(&status.GameInput{Rulebook: status.Rulebook()})
	s.Require().NoError(err)
	s.game = game
}

// armorBarbarian is a level-1 barbarian, Dex 14 (+2), Con 16 (+3),
// unarmored and holding saved.
func (s *CourierArmorTestSuite) armorBarbarian(saved ...status.Data) *character.Data {
	return &character.Data{
		ID: heroID, PlayerID: "player-1", Name: "Standre", Level: 1,
		ClassID: classes.Barbarian, RaceID: races.Human,
		AbilityScores: shared.AbilityScores{
			abilities.STR: 16, abilities.DEX: 14, abilities.CON: 16,
			abilities.INT: 10, abilities.WIS: 12, abilities.CHA: 8,
		},
		HitPoints: 15, MaxHitPoints: 15, ProficiencyBonus: 2,
		Statuses: saved,
	}
}

// armorWearing is data wearing worn in its armor slot.
func armorWearing(data *character.Data, worn armor.ArmorID) *character.Data {
	data.Inventory = append(data.Inventory, character.InventoryItemData{Type: shared.EquipmentTypeArmor, ID: worn, Quantity: 1})
	data.EquipmentSlots = character.EquipmentSlots{character.SlotArmor: worn}
	return data
}

// armorCast is a cast of the given sheets, loaded, with their held statuses
// loaded from the suite's game.
func (s *CourierArmorTestSuite) armorCast(characters []*character.Data, monsterData ...*monster.Data) *Participants {
	cast := &Participants{characters: map[string]*character.Character{}, monsters: map[string]*monster.Monster{}}
	for _, d := range characters {
		ch, err := character.Load(s.ctx, d)
		s.Require().NoError(err)
		cast.characters[d.ID] = ch
		cast.order = append(cast.order, d.ID)
	}
	for _, d := range monsterData {
		m, err := monstertraits.LoadMonster(s.ctx, d)
		s.Require().NoError(err)
		cast.monsters[d.ID] = m
		cast.order = append(cast.order, d.ID)
	}
	s.Require().NoError(loadCourier(cast, s.game))
	return cast
}

// armorOf is holder's armor class in a cast of the one character.
func (s *CourierArmorTestSuite) armorOf(data *character.Data) *combat.ACBreakdown {
	ac, err := s.armorCast([]*character.Data{data}).armorClass(data.ID)
	s.Require().NoError(err)
	return ac
}

// armorSources is each status component's source id and value.
func armorSources(ac *combat.ACBreakdown) map[string]int {
	out := map[string]int{}
	for _, c := range ac.Components {
		if c.Type == combat.ACSourceCondition {
			out[c.Source.String()] = c.Value
		}
	}
	return out
}

var barbarianUnarmored = status.Data{ID: "unarmored_defense", With: map[string]any{"mod": "con_mod", "with_shield": "yes"}}

// Bench Example_live lines 1–2: 10 + Dex + Con unarmored; armor makes the
// sheet's own number win and unarmored defense answers nothing.
func (s *CourierArmorTestSuite) TestUnarmoredDefenseTakesTheHigher() {
	bare := s.armorOf(s.armorBarbarian())
	s.Equal(12, bare.Total, "the sheet's own: 10 + Dex")

	defended := s.armorOf(s.armorBarbarian(barbarianUnarmored))
	s.Equal(15, defended.Total, "10 + Dex + Con")
	s.Equal(map[string]int{status.RefOf("unarmored_defense").String(): 3}, armorSources(defended))
	s.Contains(character.ACNote(defended), "Unarmored Defense", "the note names it")

	plated := s.armorOf(armorWearing(s.armorBarbarian(barbarianUnarmored), armor.Breastplate))
	s.Equal(16, plated.Total, "a breastplate: 14 + Dex 2; unarmored defense does not apply")
	s.Empty(armorSources(plated))
}

func (s *CourierArmorTestSuite) TestDefenseAddsOneWhenArmored() {
	mailed := s.armorOf(armorWearing(s.armorBarbarian(), armor.ChainMail))
	s.Equal(16, mailed.Total)

	defended := s.armorOf(armorWearing(s.armorBarbarian(status.Data{ID: "fighting_style_defense"}), armor.ChainMail))
	s.Equal(17, defended.Total, "Defense is +1 in armor")
	s.Equal(map[string]int{status.RefOf("fighting_style_defense").String(): 1}, armorSources(defended),
		"the breakdown names fighting_style_defense")

	bare := s.armorOf(s.armorBarbarian(status.Data{ID: "fighting_style_defense"}))
	s.Equal(12, bare.Total, "nothing out of armor")
}

func (s *CourierArmorTestSuite) TestShieldOfFaithOverlapsAndAddsTwoOnce() {
	once := s.armorOf(s.armorBarbarian(status.Data{ID: "shield_of_faith", Link: "sof#1"}))
	s.Equal(14, once.Total)

	twice := s.armorOf(s.armorBarbarian(
		status.Data{ID: "shield_of_faith", Link: "sof#1"}, status.Data{ID: "shield_of_faith", Link: "sof#2"}))
	s.Equal(14, twice.Total, "two castings: +2 once")
	s.Equal(map[string]int{status.RefOf("shield_of_faith").String(): 2}, armorSources(twice))
}

// A monster's stat block names a number, not what it wears, so armored is
// left out: a status that reads it refuses the read, naming the monster
// and the status, instead of reading "no".
func (s *CourierArmorTestSuite) TestAMonsterWithAnArmorReadingStatusRefuses() {
	wolf := monsters.NewWolf(wolfID).ToData()
	wolf.Statuses = []status.Data{{ID: "fighting_style_defense"}}
	_, err := s.armorCast(nil, wolf).armorClass(wolfID)
	s.Require().ErrorIs(err, ErrStatusCannotAnswer)
	s.Contains(err.Error(), wolfID)
	s.Contains(err.Error(), "fighting_style_defense")
	s.Contains(err.Error(), "armored is missing")

	// A status that reads nothing about armor still answers for a monster.
	warded := monsters.NewWolf(wolfID).ToData()
	warded.Statuses = []status.Data{{ID: "shield_of_faith", Link: "sof#1"}}
	ac, err := s.armorCast(nil, warded).armorClass(wolfID)
	s.Require().NoError(err)
	s.Equal(15, ac.Total, "the wolf's 13 + 2")
}

// Re-expressed from EffectiveACTestSuite: the same numbers on the statuses
// path, a monster target included.
func (s *CourierArmorTestSuite) TestTheEffectiveACNumbersHoldOnStatuses() {
	hero := s.armorBarbarian()
	hero.AbilityScores[abilities.CON] = 14
	s.Equal(12, s.armorOf(hero).Total, "unarmored and without the feature: 10 + DEX(+2)")
	hero = s.armorBarbarian(barbarianUnarmored)
	hero.AbilityScores[abilities.CON] = 14
	s.Equal(14, s.armorOf(hero).Total, "Unarmored Defense adds CON(+2): 10 + DEX + CON")

	s.Equal(16, s.armorOf(armorWearing(s.armorBarbarian(), armor.ChainMail)).Total, "chain mail's 16, not the unarmoured 12")
	s.Equal(17, s.armorOf(armorWearing(s.armorBarbarian(status.Data{ID: "fighting_style_defense"}), armor.ChainMail)).Total)

	ac, err := s.armorCast(nil, monsters.NewWolf(wolfID).ToData()).armorClass(wolfID)
	s.Require().NoError(err)
	s.Equal(13, ac.Total, "the wolf's own natural armor")
}

// Re-expressed from TestStrikeRefusesATargetThatCannotDeriveAC: a holder
// whose armor class cannot be read refuses, naming it, and never falls back
// to the sheet's number.
func (s *CourierArmorTestSuite) TestAnArmorClassThatCannotBeReadRefuses() {
	cast := s.armorCast([]*character.Data{s.armorBarbarian()})
	ac, err := cast.armorClass("defender-1")
	s.Require().ErrorIs(err, ErrBadParticipant)
	s.Contains(err.Error(), "defender-1")
	s.Nil(ac)
}

// Nothing held, or no courier at all: the sheet's own armor class.
func (s *CourierArmorTestSuite) TestNoCourierIsTheSheetsOwn() {
	ch, err := character.Load(s.ctx, armorWearing(s.armorBarbarian(), armor.ChainMail))
	s.Require().NoError(err)
	cast := &Participants{characters: map[string]*character.Character{heroID: ch}, order: []string{heroID}}
	ac, err := cast.armorClass(heroID)
	s.Require().NoError(err)
	s.Equal(ch.SheetAC(), ac)
}

// The projection shows the courier's armor class for a sheet that holds
// statuses, in its breakdown and in its equipment view alike.
func (s *CourierArmorTestSuite) TestProjectCharacterShowsTheSameArmorClass() {
	record := s.armorBarbarian(barbarianUnarmored, status.Data{ID: "shield_of_faith", Link: "sof#1"})
	want := s.armorOf(record)
	s.Equal(17, want.Total)

	out, err := ProjectCharacter(s.ctx, &ProjectCharacterInput{Character: s.armorBarbarian(
		barbarianUnarmored, status.Data{ID: "shield_of_faith", Link: "sof#1"}), Game: s.game})
	s.Require().NoError(err)
	s.Equal(want, out.ArmorClass)
	s.Require().NotNil(out.Equipment)
	s.Equal(17, out.Equipment.ACTotal)
	s.Equal(character.ACNote(want), out.Equipment.ACNote)
}

// One flip: a sheet holding statuses and a condition blob is read by one
// system, the legacy one ([callOnStatuses]); its statuses are carried
// untouched until R13.
func (s *CourierArmorTestSuite) TestTheProjectionOfBothSystemsIsLegacy() {
	record := s.armorBarbarian(barbarianUnarmored)
	raw, err := (&conditions.UnarmoredDefenseCondition{
		MemberID: heroID, Type: conditions.UnarmoredDefenseBarbarian, Source: "dnd5e:classes:barbarian",
	}).ToJSON()
	s.Require().NoError(err)
	record.Conditions = []json.RawMessage{raw}

	out, err := ProjectCharacter(s.ctx, &ProjectCharacterInput{Character: record, Game: s.game})
	s.Require().NoError(err, "a mixed sheet is no refusal until R13")
	s.Equal(15, out.ArmorClass.Total, "the chain's 10 + Dex + Con, the status not read")
	s.Equal(15, out.Equipment.ACTotal)
}

// A sheet with no statuses is read on the condition path, as before.
func (s *CourierArmorTestSuite) TestTheProjectionOfAConditionSheetIsUnchanged() {
	record := s.armorBarbarian()
	raw, err := (&conditions.UnarmoredDefenseCondition{
		MemberID: heroID, Type: conditions.UnarmoredDefenseBarbarian, Source: "dnd5e:classes:barbarian",
	}).ToJSON()
	s.Require().NoError(err)
	record.Conditions = []json.RawMessage{raw}

	out, err := ProjectCharacter(s.ctx, &ProjectCharacterInput{Game: rulebookGame(), Character: record})
	s.Require().NoError(err)
	s.Equal(15, out.ArmorClass.Total, "the chain's 10 + Dex + Con")
	s.Equal(15, out.Equipment.ACTotal)
}

// A Base that beats the sheet's own number is one component worth the
// difference; one that does not beat it adds nothing (bench Example_live's
// unarmored defense written as a formula).
func (s *CourierArmorTestSuite) TestABaseThatWinsIsTheDifference() {
	game, err := shapesGame(map[string]json.RawMessage{
		"tough_hide": json.RawMessage(`{"again": "ignore", "effects": [{"name": "hide", "on": ["armor_class"],
			"when": [{"armored": ["no"]}], "do": [{"kind": "base", "amount": 10, "amount_from": ["dex_mod", "con_mod"]}]}]}`),
	}, nil)
	s.Require().NoError(err)
	s.game = game

	hide := s.armorOf(s.armorBarbarian(status.Data{ID: "tough_hide"}, status.Data{ID: "shield_of_faith", Link: "sof#1"}))
	s.Equal(17, hide.Total, "the higher of 12 and 10 + 2 + 3, then +2")
	s.Equal(map[string]int{status.RefOf("tough_hide").String(): 3, status.RefOf("shield_of_faith").String(): 2},
		armorSources(hide))

	weak := s.armorBarbarian(status.Data{ID: "tough_hide"})
	weak.AbilityScores[abilities.CON] = 8
	ac := s.armorOf(weak)
	s.Equal(12, ac.Total, "10 + 2 - 1 loses to the sheet's 12")
	s.Empty(armorSources(ac))
}

// The projection hands its game to the attach: a held status loads there
// (shield of faith counts); an id nobody has loads inert and counts for
// nothing; and a rulebook status that no longer fits refuses the
// projection, naming the participant and the status, instead of being
// skipped. With no game the projection is legacy and the status is carried
// untouched.
func (s *CourierArmorTestSuite) TestTheProjectionLoadsHeldStatusesFromItsGame() {
	out, err := ProjectCharacter(s.ctx, &ProjectCharacterInput{
		Character: s.armorBarbarian(status.Data{ID: "shield_of_faith", Link: "sof#1"}), Game: s.game})
	s.Require().NoError(err)
	s.Equal(14, out.ArmorClass.Total, "12 + shield of faith's 2: the status loaded")

	out, err = ProjectCharacter(s.ctx, &ProjectCharacterInput{
		Character: s.armorBarbarian(status.Data{ID: "no_such_status"}), Game: s.game})
	s.Require().NoError(err, "an id nobody has loads inert")
	s.Equal(12, out.ArmorClass.Total, "and counts for nothing")

	_, err = ProjectCharacter(s.ctx, &ProjectCharacterInput{
		Character: s.armorBarbarian(misfitBlessed), Game: s.game})
	s.Require().ErrorIs(err, ErrBadParticipant)
	s.Contains(err.Error(), heroID)
	s.Contains(err.Error(), "blessed")

	out, err = ProjectCharacter(s.ctx, &ProjectCharacterInput{Game: rulebookGame(),
		Character: s.armorBarbarian(status.Data{ID: "shield_of_faith", Link: "sof#1"})})
	s.Require().NoError(err, "no game is no refusal until R13")
	s.Equal(12, out.ArmorClass.Total, "the status is not read")
}
