// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// source_of_test.go: what a held status contributes names, as its source,
// who gave it ([status.SourceOf]), and its holder only when nothing named a
// giver.

// askRecorder takes every offer and keeps each ask it was put.
type askRecorder struct{ asks []Ask }

// Choose keeps ask and takes it.
func (r *askRecorder) Choose(_ context.Context, ask Ask) (Answer, bool) {
	r.asks = append(r.asks, ask)
	return Take(""), true
}

// sourceIDOf is the source id of calc's component whose ref is ref, "" when
// none has it.
func sourceIDOf(calc *dnd5eEvents.RollCalculation, ref string) string {
	for _, c := range calc.Components {
		if c.Source.Ref != nil && c.Source.Ref.String() == ref {
			return c.Source.SourceID
		}
	}
	return ""
}

// TestBlessesDieOnTheHerosSaveNamesItsCaster: the hero holds a Bless the
// cleric gave; its d4 on the hero's save names the cleric. A Bless no one
// gave names the hero who holds it.
func (s *SaveCourierTestSuite) TestBlessesDieOnTheHerosSaveNamesItsCaster() {
	given := status.Data{ID: "blessed", With: map[string]any{status.GiverHole: courierClericID}}
	_, result := s.throw(abilities.WIS, &d20Script{d20s: []int{10}, other: 3}, given)
	s.Equal(courierClericID, sourceIDOf(result.Calculation, status.RefOf("blessed").String()), "the caster, not the holder")

	_, own := s.throw(abilities.WIS, &d20Script{d20s: []int{10}, other: 3}, status.Data{ID: "blessed"})
	s.Equal(heroID, sourceIDOf(own.Calculation, status.RefOf("blessed").String()), "no giver named: the holder")
}

// TestAnOfferNamesWhoGaveTheStatusOffering: Resistance the cleric gave
// offers its die to the hero; the offer names the cleric as its source.
func (s *SaveCourierTestSuite) TestAnOfferNamesWhoGaveTheStatusOffering() {
	chooser := &askRecorder{}
	given := status.Data{ID: "resistance", With: map[string]any{status.GiverHole: courierClericID}}
	_, err := s.h.resolve(s.save(abilities.CON, &d20Script{d20s: []int{8}, other: 2}, chooser), s.h.member(heroID, given))
	s.Require().NoError(err)
	s.Require().Len(chooser.asks, 1)
	s.Equal(courierClericID, chooser.asks[0].Offer.SourceID)
}

// TestADieFromAStatusItsDrainEndedStillNamesItsGiver: Resistance the cleric
// gave is spent by its own die and ends before the die is settled; the die
// still names the cleric.
func (s *SaveCourierTestSuite) TestADieFromAStatusItsDrainEndedStillNamesItsGiver() {
	given := status.Data{ID: "resistance", With: map[string]any{status.GiverHole: courierClericID}}
	out, result := s.throw(abilities.CON, &d20Script{d20s: []int{8}, other: 2}, given)
	s.Empty(statusesOf(out, heroID), "the die is spent and the status ended")
	s.Equal(courierClericID, sourceIDOf(result.Calculation, status.RefOf("resistance").String()))
}

// TestAModeAStatusGrantsNamesWhoGaveIt: dodging given in the cleric's name
// keeps the hero's Dexterity save's higher die, and the mode's source names
// the cleric.
func (s *SaveCourierTestSuite) TestAModeAStatusGrantsNamesWhoGaveIt() {
	given := status.Data{ID: "dodging", With: map[string]any{status.GiverHole: courierClericID}}
	_, result := s.throw(abilities.DEX, &d20Script{d20s: []int{3, 17}}, given)
	var granted []string
	for _, c := range result.Calculation.Components {
		if c.Dice != nil && c.Dice.Keep != nil {
			for _, src := range c.Dice.Keep.Granted {
				granted = append(granted, src.SourceID)
			}
		}
	}
	s.Equal([]string{courierClericID}, granted)
}
