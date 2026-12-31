// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"encoding/json"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/weapons"
)

// wield_truth_test.go: the row is the promise before the roll and the
// strike's own hearing is the truth at it (rpg-project#2061, review of
// rpg-toolkit#3242). They agree because one function fills one bonus with
// the same numbers, never because the strike rolls a cached amount.

// strikeTruths are world statuses that change between the wield and the
// roll, or read a number only the roll has:
//   - stoke: at the attack roll, replaces the holder's ember with amount 5;
//   - ember: adds its amount to the blow;
//   - one_shot: +3 to the blow, ending itself at the attack roll;
//   - echo: adds the damage rolled again (a number the row cannot know).
const strikeTruths = `{
  "stoke": {"again": "replace", "effects": [{"on": ["attack"], "do": [{"kind": "apply", "status": "ember", "to": "holder", "with": {"amount": 5}}]}]},
  "ember": {"again": "replace", "effects": [{"on": ["damage"], "do": [{"kind": "bonus", "amount_from": "amount"}]}]},
  "one_shot": {"again": "replace", "effects": [{"on": ["damage"], "do": [{"kind": "bonus", "amount": 3}]}],
    "ends": [{"on": ["attack"], "why": "consumed"}]},
  "echo": {"again": "replace", "effects": [{"on": ["damage"], "do": [{"kind": "bonus", "amount_from": "damage"}]}]}
}`

// truthsSwing is a fighter with a longsword holding held, its row and its
// strike at the wolf.
func (s *WieldRowsTestSuite) truthsSwing(held ...status.Data) (WieldedAttack, StrikeOutcome) {
	var shapes map[string]json.RawMessage
	s.Require().NoError(json.Unmarshal([]byte(strikeTruths), &shapes))
	game, err := shapesGame(shapes, nil)
	s.Require().NoError(err)
	record := s.sheetOf(classes.Fighter, rowHands{main: string(weapons.Longsword)})
	record.Statuses = append(record.Statuses, held...)
	given := s.mainHandOf(record)
	out, err := WieldAttacks(s.ctx, &WieldAttacksInput{Game: game, Character: record, Definitions: []combatActions.Definition{given}})
	s.Require().NoError(err)
	s.Require().Empty(out.Attacks[0].Refused)
	outcome, err := s.rowStrike(game, record, given)
	s.Require().NoError(err)
	return out.Attacks[0], outcome
}

// rowDamage is each status's flat damage on row, by id.
func rowDamage(row WieldedAttack) map[string]int {
	out := map[string]int{}
	for _, b := range row.Bonuses {
		if b.Roll == status.Damage {
			out[b.Status] += b.Bonus.Amount
		}
	}
	return out
}

// A copy replaced under the same link between the wield and the blow rolls
// its new amount: the row promised ember 1, stoke replaced it with 5 at the
// attack roll, and the blow adds 5, the amount the sheet now holds.
func (s *WieldRowsTestSuite) TestACopyReplacedBeforeTheBlowRollsItsNewAmount() {
	row, outcome := s.truthsSwing(status.Data{ID: "stoke"}, status.Data{ID: "ember", With: map[string]any{"amount": 1}})

	s.Equal(map[string]int{"ember": 1}, rowDamage(row), "the row is the promise before the roll")
	s.Equal(map[string]int{"Ember": 5}, statusDamage(outcome), "the blow rolls the copy held at the blow")
}

// A status that ends before the roll is not rolled: one_shot is on the
// row, ends at the attack roll, and adds nothing to the blow.
func (s *WieldRowsTestSuite) TestAStatusEndedBeforeTheBlowIsNotRolled() {
	row, outcome := s.truthsSwing(status.Data{ID: "one_shot"})

	s.Equal(map[string]int{"one_shot": 3}, rowDamage(row))
	s.Empty(statusDamage(outcome))
}

// A bonus whose number the row's question does not carry (the damage
// rolled) is not on the row and does not refuse it; the strike's hearing
// fills it from the blow and rolls it.
func (s *WieldRowsTestSuite) TestABonusOnANumberOnlyTheRollHasIsLeftToTheStrike() {
	row, outcome := s.truthsSwing(status.Data{ID: "echo"})

	s.Empty(row.Bonuses)
	s.Positive(statusDamage(outcome)["Echo"], "the blow fills echo from the damage rolled, naming it as it has no title")
}

// Dice are never counted in a row's flat totals: a blessed archer's row
// says Archery's +2 to hit beside Bless's 1d4, which the row lists and the
// strike rolls; AttackBonus is the sheet's and the +2 only.
func (s *WieldRowsTestSuite) TestARowsDiceAreListedNotCounted() {
	record := s.sheetOf(classes.Fighter, rowHands{main: string(weapons.Longbow)})
	s.Require().True(holdsStatus(record, "fighting_style_archery"))
	record.Statuses = append(record.Statuses, status.Data{ID: "blessed", With: map[string]any{status.GiverHole: heroID}})
	given := s.mainHandOf(record)
	row := s.doorRow(record, given)

	var dice []string
	for _, b := range row.Bonuses {
		if b.Bonus.Dice != "" {
			dice = append(dice, b.Status+" "+b.Bonus.Dice)
		}
	}
	s.Equal([]string{"blessed 1d4"}, dice, "the row lists Bless's die")
	s.Equal(given.Attack.AttackBonus+2, row.AttackBonus(), "and counts only the flat +2")
	s.Zero(row.DamageBonus())
}
