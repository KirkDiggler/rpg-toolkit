// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"encoding/json"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/weapons"
)

// A refused row is told the way every refused step is ([RefusedStep]):
// the held copy's title, the step in words, why. A host shows its Words
// and parses no error, so nothing of resolution's own text reaches a
// player: no "resolution:" prefix, no holder id, no question.

// TestARowAStatusCannotAnswerNamesItByTitle: a monk holding a Shillelagh
// club is refused the Martial Arts bonus strike, made from no hand, which
// Shillelagh (bound to the main hand) cannot answer. The row names
// Shillelagh by its title, says what it would do and why.
func (s *WieldRowsTestSuite) TestARowAStatusCannotAnswerNamesItByTitle() {
	record := s.sheetOf(classes.Monk, rowHands{main: string(weapons.Club)})
	linked := shillelaghOnTheClub()
	linked.Link = "spell-1"
	record.Statuses = append(record.Statuses, linked)
	sheet, err := character.Load(s.ctx, record)
	s.Require().NoError(err)
	price, err := character.CostOfMartialArtsBonusAttack(sheet)
	s.Require().NoError(err)
	bonus, err := character.AssembleMartialArtsBonusAttack(sheet, &character.AssembleMartialArtsBonusAttackInput{Cost: price})
	s.Require().NoError(err)

	out, err := WieldAttacks(s.ctx, &WieldAttacksInput{Game: rulebookGame(), Character: record, Definitions: []combatActions.Definition{bonus}})
	s.Require().NoError(err)

	s.Equal(RefusedCannotAnswer, out.Attacks[0].RefusedFor, "a host branches on the kind, never the words")
	s.Equal([]RefusedStep{{
		Holder: record.ID, Status: "shillelagh", Name: "Shillelagh", Link: "spell-1",
		Step: "may use Wisdom, damage die 1d8, magical", Why: "Depends on which hand holds the weapon",
	}}, out.Attacks[0].Refused)
	s.Equal("Shillelagh may use Wisdom, damage die 1d8, magical: Depends on which hand holds the weapon", out.Attacks[0].Refused[0].Words())
}

// TestARowTwoStatusesCompeteOverNamesEachCopy: the same monk's club is
// the player's choice between Martial Arts' Dexterity and Shillelagh's
// Wisdom. The row names each competing copy once, by its title, with what
// it offers, and the conflict as why.
func (s *WieldRowsTestSuite) TestARowTwoStatusesCompeteOverNamesEachCopy() {
	record := s.sheetOf(classes.Monk, rowHands{main: string(weapons.Club)})
	record.Statuses = append(record.Statuses, shillelaghOnTheClub())

	out, err := WieldAttacks(s.ctx, &WieldAttacksInput{Game: rulebookGame(), Character: record,
		Definitions: []combatActions.Definition{s.mainHandOf(record)}})
	s.Require().NoError(err)
	row := out.Attacks[0]

	why := "Martial Arts and Shillelagh both change how this weapon attacks; the choice is yours and none was made"
	s.Equal(RefusedConflict, row.RefusedFor)
	s.Equal([]RefusedStep{
		{Holder: record.ID, Status: "martial_arts", Name: "Martial Arts", Step: "may use Dexterity, damage die 1d4 or the weapon's own, whichever is higher", Why: why},
		{Holder: record.ID, Status: "shillelagh", Name: "Shillelagh", Step: "may use Wisdom, damage die 1d8, magical", Why: why},
	}, row.Refused)
	s.Equal("Martial Arts may use Dexterity, damage die 1d4 or the weapon's own, whichever is higher and "+
		"Shillelagh may use Wisdom, damage die 1d8, magical: "+why, RefusalWords(row.Refused), "the conflict is said once")
}

// TestARowANumberIsMissingForSaysItInWords: a fighter given Martial Arts
// has no monk level; the dagger's row names Martial Arts by its title,
// what it would do, and why in words, never the number's id.
func (s *MartialArtsDieTestSuite) TestARowANumberIsMissingForSaysItInWords() {
	record := holding(s.fighterWithMartialArts(), weapons.Longsword, weapons.Dagger)
	answers := s.wielded(s.game(), record, s.slotAttack(record, character.SlotOffHand))

	s.Equal(RefusedNoNumber, answers[0].RefusedFor)
	s.Equal([]RefusedStep{{
		Holder: record.ID, Status: "martial_arts", Name: "Martial Arts", Step: martialArtsStep, Why: "cannot be used by this creature",
	}}, answers[0].Refused)
	s.NotContains(answers[0].Refused[0].Words(), "monk_level")
}

// TestNoRefusedRowSpeaksResolutionsText: every refused row of a monk's
// Shillelagh club and its bonus strike, and of a fighter's Martial Arts
// dagger, says no "resolution:" and no holder id.
func (s *WieldRowsTestSuite) TestNoRefusedRowSpeaksResolutionsText() {
	record := s.sheetOf(classes.Monk, rowHands{main: string(weapons.Club)})
	record.Statuses = append(record.Statuses, shillelaghOnTheClub())
	sheet, err := character.Load(s.ctx, record)
	s.Require().NoError(err)
	price, err := character.CostOfMartialArtsBonusAttack(sheet)
	s.Require().NoError(err)
	bonus, err := character.AssembleMartialArtsBonusAttack(sheet, &character.AssembleMartialArtsBonusAttackInput{Cost: price})
	s.Require().NoError(err)

	out, err := WieldAttacks(s.ctx, &WieldAttacksInput{Game: rulebookGame(), Character: record,
		Definitions: []combatActions.Definition{s.mainHandOf(record), bonus}})
	s.Require().NoError(err)
	told := 0
	for _, attack := range out.Attacks {
		for _, step := range attack.Refused {
			told++
			s.NotContains(step.Words(), "resolution")
			s.NotContains(step.Words(), record.ID)
			s.NotContains(step.Words(), `"weapon"`)
		}
	}
	s.Equal(3, told, "two competing copies on the club, one on the bonus strike")
}

// heldAs is steps as held by holder: a strike that renames its sheet's id
// is refused with the same steps but for the holder it names.
func heldAs(steps []RefusedStep, holder string) []RefusedStep {
	out := make([]RefusedStep, len(steps))
	for i, step := range steps {
		step.Holder = holder
		out[i] = step
	}
	return out
}

// giantGripSite is a world status whose own two answers set a held
// weapon's die apart: 1d10 and 1d12.
const giantGripSite = `{"giant_grip": {"again": "replace", "effects": [` +
	`{"on": ["weapon"], "do": [{"kind": "use", "dice": "1d10"}]},` +
	`{"on": ["weapon"], "do": [{"kind": "use", "dice": "1d12"}]}]}}`

// TestOneCopysOwnDisagreementIsOneStep: one status whose own answers set
// different dice is one copy refusing the swing, told once, with the
// first answer it gave and its own words as why.
func (s *ProjectionTestSuite) TestOneCopysOwnDisagreementIsOneStep() {
	var shapes map[string]json.RawMessage
	s.Require().NoError(json.Unmarshal([]byte(giantGripSite), &shapes))
	game, err := shapesGame(shapes, nil)
	s.Require().NoError(err)

	out, err := ProjectCharacter(s.ctx, &ProjectCharacterInput{Game: game, Character: s.monkWithAClub(status.Data{ID: "giant_grip"})})
	s.Require().NoError(err)
	s.Require().Len(out.Unavailable, 1)
	s.Equal([]RefusedStep{{
		Holder: projectedHeroID, Status: "giant_grip", Name: "giant_grip", Step: "damage die 1d10",
		Why: "giant_grip sets different dice for the same weapon (1d10 and 1d12)",
	}}, out.Unavailable[0].Refused)
	s.Equal(RefusedConflict, out.Unavailable[0].RefusedFor, "one copy disagreeing with itself is a conflict")
}

// TestACompetingCopyIsNamedWithItsLink: a copy given under a link is told
// with it, so a host can tell two copies of one status apart.
func (s *ProjectionTestSuite) TestACompetingCopyIsNamedWithItsLink() {
	out, err := ProjectCharacter(s.ctx, &ProjectCharacterInput{Game: s.heavyHandGame(),
		Character: s.monkWithAClub(shillelaghOnTheClub(), status.Data{ID: "heavy_hand", Link: "ring-1"})})
	s.Require().NoError(err)
	s.Require().Len(out.Unavailable, 1)
	s.Require().Len(out.Unavailable[0].Refused, 2)
	s.Equal("", out.Unavailable[0].Refused[0].Link, "Shillelagh is held under none")
	s.Equal("ring-1", out.Unavailable[0].Refused[1].Link)
}

// TestARefusalWithNoStepSaysNameAndWhy: a step with nothing to say is
// shown as its name and why.
func (s *ProjectionTestSuite) TestARefusalWithNoStepSaysNameAndWhy() {
	s.Equal("Shillelagh: Depends on which hand holds the weapon", RefusedStep{Name: "Shillelagh", Why: "Depends on which hand holds the weapon"}.Words())
	s.Equal("A x: one; B y: two", RefusalWords([]RefusedStep{{Name: "A", Step: "x", Why: "one"}, {Name: "B", Step: "y", Why: "two"}}))
	s.Equal("A x and B: one; C y: two", RefusalWords([]RefusedStep{{Name: "A", Step: "x", Why: "one"}, {Name: "B", Why: "one"}, {Name: "C", Step: "y", Why: "two"}}),
		"steps sharing a why say it once")
	s.Equal("", RefusalWords(nil))
}
