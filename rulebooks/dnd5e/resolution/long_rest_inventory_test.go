// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"encoding/json"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/magicitems"
)

// windCloak is a worn authored thing with one use that comes back on a long
// rest, worth fifty gold, with its one use spent.
func (s *LongRestTestSuite) windCloak() magicitems.Data {
	compiled, err := magicitems.Compile(&magicitems.CompileInput{
		ID: "wind-cloak",
		Authored: json.RawMessage(`{"name": "Wind cloak", "slot": "cloak", "value": "50 gp", "lets": [` +
			`{"use": "second wind", "with": {"level": 1}, "uses": {"max": 1, "refills": {"on": ["long rest"]}}}]}`),
	})
	s.Require().NoError(err)
	item, err := magicitems.New("wind-cloak", compiled.Description,
		magicitems.Stamp{Site: "the-site", Item: "wind-cloak", Version: "v1"})
	s.Require().NoError(err)
	item.Left["second-wind"] = 0

	return item
}

// coin is an authored thing that is only carried: no slot, no grants, no pool.
func (s *LongRestTestSuite) coin() magicitems.Data {
	compiled, err := magicitems.Compile(&magicitems.CompileInput{
		ID: "lucky-coin", Authored: json.RawMessage(`{"name": "Lucky coin", "value": "1 gp"}`),
	})
	s.Require().NoError(err)
	item, err := magicitems.New("lucky-coin", compiled.Description,
		magicitems.Stamp{Site: "the-site", Item: "lucky-coin", Version: "v1"})
	s.Require().NoError(err)

	return item
}

// sheetWithTheCloakWorn is the fighter holding a rulebook row, a carried
// authored row and a worn authored row with its use spent.
func (s *LongRestTestSuite) sheetWithTheCloakWorn() *character.Data {
	data := s.fighter()
	s.Require().NoError(character.AddItem(data, s.coin()))
	s.Require().NoError(character.AddItem(data, s.windCloak()))
	data.EquipmentSlots[character.SlotCloak] = "wind-cloak"

	return data
}

func authoredRow(data *character.Data, id string) *magicitems.Data {
	for _, row := range data.Inventory {
		if row.Authored != nil && row.Authored.ID == id {
			return row.Authored
		}
	}

	return nil
}

func (s *LongRestTestSuite) rested(data *character.Data) *character.Data {
	out, err := LongRest(s.ctx, &LongRestInput{Game: rulebookGame(), Character: data})
	s.Require().NoError(err)

	return out.Character
}

// TestALongRestRefillsOnlyTheWornAuthoredThing: of a rulebook row, a carried
// authored row and a worn one with a spent use, only the worn one changes.
func (s *LongRestTestSuite) TestALongRestRefillsOnlyTheWornAuthoredThing() {
	before := s.sheetWithTheCloakWorn()
	s.Require().Len(before.Inventory, 3, "a rulebook row, the coin and the cloak")
	s.Require().NotNil(authoredRow(before, "wind-cloak"))
	s.Require().NotNil(authoredRow(before, "lucky-coin"))
	s.Require().Equal(0, authoredRow(before, "wind-cloak").Left["second-wind"], "the use starts spent")
	coinBefore := authoredRow(s.sheetWithTheCloakWorn(), "lucky-coin")

	after := s.rested(before)

	s.Require().Len(after.Inventory, 3)
	s.Equal(1, authoredRow(after, "wind-cloak").Left["second-wind"], "the worn cloak is refilled")
	s.Equal(coinBefore, authoredRow(after, "lucky-coin"), "a carried thing is untouched")
	s.Equal(before.Inventory[0], after.Inventory[0], "a rulebook row is untouched")
}

// TestRestingACopyLeavesTheOriginalsAuthoredRowAlone is the shared-pointer
// case: the sheet handed in still shows the spent use after the rest.
func (s *LongRestTestSuite) TestRestingACopyLeavesTheOriginalsAuthoredRowAlone() {
	original := s.sheetWithTheCloakWorn()
	s.Require().Equal(0, authoredRow(original, "wind-cloak").Left["second-wind"])

	after := s.rested(original)

	s.Require().Equal(1, authoredRow(after, "wind-cloak").Left["second-wind"], "the rest did refill the copy")
	s.Equal(0, authoredRow(original, "wind-cloak").Left["second-wind"], "and the original still shows the spent use")
}

// TestARestKeepsTheStampTheFormatAndTheWorth: what says where an authored row
// came from and what it is worth is the same after the rest as before.
func (s *LongRestTestSuite) TestARestKeepsTheStampTheFormatAndTheWorth() {
	before := authoredRow(s.sheetWithTheCloakWorn(), "wind-cloak")
	s.Require().NotNil(before.Description.Worth, "the fixture carries a worth")
	s.Require().Equal(magicitems.FormatCurrent, before.Format)

	after := authoredRow(s.rested(s.sheetWithTheCloakWorn()), "wind-cloak")

	s.Equal(before.From, after.From)
	s.Equal(before.Format, after.Format)
	s.Require().NotNil(after.Description.Worth)
	s.Equal(*before.Description.Worth, *after.Description.Worth)
}

// TestARefusedRestLeavesTheSheetHandedInUnchanged: a rest that errors changes
// nothing of the record it was given, authored rows included.
func (s *LongRestTestSuite) TestARefusedRestLeavesTheSheetHandedInUnchanged() {
	original := s.sheetWithTheCloakWorn()
	original.Conditions = append(original.Conditions, json.RawMessage(`{"ref":"dnd5e:conditions:nonexistent"}`))
	before, err := json.Marshal(original)
	s.Require().NoError(err)

	_, err = LongRest(s.ctx, &LongRestInput{Game: rulebookGame(), Character: original})
	s.Require().Error(err, "a condition nobody could load refuses the rest")

	after, err := json.Marshal(original)
	s.Require().NoError(err)
	s.JSONEq(string(before), string(after))
	s.Equal(0, authoredRow(original, "wind-cloak").Left["second-wind"])
}
