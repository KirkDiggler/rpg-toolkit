// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"encoding/json"
	"maps"

	"github.com/KirkDiggler/rpg-toolkit/core"

	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/healing"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// heal_ceiling_test.go proves a cast's heal ceiling is read
// (rpg-toolkit#3302's hard condition, review m3): the cast deliverer holds
// the roll to [status.Heal.Regains] under the declaration's ceiling, the
// arithmetic a status's heal step uses too. Half of the hero's 14 is 7.

// TestACastHealIsHeldToItsCeiling is the cast door: Healing Word declared
// "no higher than half its hit point maximum" heals a hero at 5 of 14 up
// to 7 and no further, and the calculation says so by the ceiling's words
// and still sums to what was healed; a hero already at 8 regains nothing;
// the same heal with no ceiling heals past 7. Catches: the ceiling unread
// (the hero reaches 5 + the roll), the cap applied without a component
// (the calculation no longer sums), or the ceiling read as a floor.
func (s *CastStatusTestSuite) TestACastHealIsHeldToItsCeiling() {
	heal := func(hp int, ceiling *status.Ceiling) ImposedEffect {
		party := s.party(nil)
		party[0].Character.HitPoints = hp
		d := s.definition(spells.HealingWord)
		d.Cast.Healing.Ceiling = ceiling
		out, err := s.castDefined(d, "", []string{heroID}, "", facedRoller{d20: 10, other: 4}, party...)
		s.Require().NoError(err)
		target := s.castOf(out).Targets[0]
		s.Require().Equal([]ImposedEffectKind{ImposedHealing}, kinds(target.Applied))
		return target.Applied[0]
	}
	half := &status.Ceiling{Numerator: 1, Denominator: 2}

	open := heal(5, nil)
	s.Greater(open.After, 7, "with no ceiling the roll heals past half (the fixture rolls more than 2)")

	held := heal(5, half)
	s.Equal(5, held.Before)
	s.Equal(7, held.After, "held to half its maximum")
	s.Equal(2, held.Amount)
	s.Require().NotNil(held.Calculation)
	s.Equal(2, held.Calculation.Total, "the calculation is what was healed")
	sum := 0
	var labels []string
	for _, c := range held.Calculation.Components {
		if c.Modifier != nil {
			sum += *c.Modifier
		}
		if c.Dice != nil {
			sum += c.Dice.Subtotal
		}
		labels = append(labels, c.Source.Label)
	}
	s.Equal(2, sum, "the components still sum to the total")
	s.Contains(labels, "no higher than half its hit point maximum")

	above := heal(8, half)
	s.Equal(8, above.After, "already above half: nothing regained")
	s.Equal(0, above.Amount)
}

// TestARolledZeroUnderACeilingHealsNothing is rpg-toolkit#3311 review m4: a
// cast heal whose roll comes to zero (a modifier below the die) under a
// ceiling heals nothing. Catches: a zero total read as heal_to's "up to the
// ceiling" (#3302's m1, reached from a cast).
func (s *CastStatusTestSuite) TestARolledZeroUnderACeilingHealsNothing() {
	party := s.party(nil)
	party[0].Character.HitPoints = 3
	d := s.definition(spells.HealingWord)
	d.Cast.Healing.Ceiling = &status.Ceiling{Numerator: 1, Denominator: 2}
	d.Cast.Healing.Modifiers = append(d.Cast.Healing.Modifiers, healing.Modifier{Source: dnd5eEvents.RollSource{Ref: &core.Ref{Module: "test", Type: "statuses", ID: "cursed"}, Name: "Cursed"}, Amount: -20})
	out, err := s.castDefined(d, "", []string{heroID}, "", facedRoller{d20: 10, other: 4}, party...)
	s.Require().NoError(err)
	healed := s.castOf(out).Targets[0].Applied[0]
	s.Equal(0, healed.Amount, "a zero roll is no heal")
	s.Equal(3, healed.After, "not up to half")
}

// mendedWords heals its holder up to half its maximum when given: the
// author's heal_to, still held back from sites (the rulebook releases it
// once a resolution carrying Regains is taken), compiled here unreleased.
const mendedWords = `{"name":"Mended","when_given":[{"heal_to":"half"}]}`

// TestAStatusHealToHalfMendsToHalfAndNoFurther is the status heal step's
// door: a hero at 3 of 14 given Mended is healed to 7, the room under the
// ceiling; one at 10 regains nothing. Catches: the heal step giving the
// step's Amount (zero for heal_to, so nothing heals), or ignoring the
// ceiling (the heal fills to the maximum).
func (s *GiveStatusStatusesTestSuite) TestAStatusHealToHalfMendsToHalfAndNoFurther() {
	var site map[string]json.RawMessage
	s.Require().NoError(json.Unmarshal([]byte(castStatusSite), &site))
	maps.Copy(site, s.compiled("mended", mendedWords))
	game, err := shapesGame(site, nil)
	s.Require().NoError(err)
	s.scenes.game = game

	for _, tc := range []struct {
		name           string
		hp, after, got int
	}{
		{"below half", 3, 7, 4},
		{"above half", 10, 10, 0},
	} {
		s.Run(tc.name, func() {
			party := s.party(nil)
			party[0].Character.HitPoints = tc.hp
			out, err := s.give(GiveStatusInput{Member: heroID, StatusID: "mended", ApplicationID: "mend-1"}, party...)
			s.Require().NoError(err)
			s.Require().NotEmpty(out.WhenGiven)
			s.Equal(tc.got, out.WhenGiven[0].Applied)
			s.Equal(tc.after, out.WhenGiven[0].HitPointsAfter)
		})
	}
}
