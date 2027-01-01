// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// SpeedSuite holds a creature's speed as a question its statuses answer
// (rpg-project#2072): [status.SpeedOf] writes the order once, and
// [status.ReadSheet] asks [status.Speed] with the sheet's armor facts.
type SpeedSuite struct {
	suite.Suite
	game *status.Game
}

func TestSpeedSuite(t *testing.T) { suite.Run(t, new(SpeedSuite)) }

func (s *SpeedSuite) SetupTest() { s.game = status.RulebookGame() }

func (s *SpeedSuite) speedOf(base int, said ...status.SpeedSaid) *status.SpeedRead {
	out, err := status.SpeedOf(&status.SpeedInput{Base: base, Said: said})
	s.Require().NoError(err)
	return out
}

var (
	plusTen = status.SpeedSaid{Status: "quick", Title: "Quick", Do: status.Bonus{Amount: 10}}
	halved  = status.SpeedSaid{Status: "tired", Title: "Tired", Do: status.Scale{Num: 1, Den: 2}}
	stopped = status.SpeedSaid{Status: "held", Title: "Held", Do: status.Scale{Num: 0, Den: 1}}
)

// Adding comes before halving, whatever order the answers came in: 30 + 10
// halved is 20, not 25; and the breakdown lists the base, the addition,
// then the scale.
func (s *SpeedSuite) TestAddingComesBeforeHalving() {
	got := s.speedOf(30, halved, plusTen)

	s.Equal(20, got.Feet)
	s.Equal([]status.SpeedPart{
		{Title: status.SheetSpeedTitle, Add: 30},
		{Status: "quick", Title: "Quick", Add: 10},
		{Status: "tired", Title: "Tired", Num: 1, Den: 2},
	}, got.Parts)
}

// A scale of 0 wins over every addition.
func (s *SpeedSuite) TestSpeedZeroOutlastsAnyAddition() {
	s.Equal(0, s.speedOf(30, plusTen, stopped, plusTen).Feet)
}

// An odd speed halved rounds down; two halvings multiply.
func (s *SpeedSuite) TestHalvingRoundsDownAndHalvingsMultiply() {
	s.Equal(17, s.speedOf(35, halved).Feet)
	s.Equal(8, s.speedOf(35, halved, halved).Feet)
}

// A subtraction below nothing leaves speed 0, never negative.
func (s *SpeedSuite) TestSpeedIsNeverBelowZero() {
	s.Equal(0, s.speedOf(30, status.SpeedSaid{Status: "mired", Do: status.Bonus{Amount: 40, Subtract: true}}).Feet)
}

// What comes to nothing adds no line: a bonus of 0 and a scale of 1/1.
func (s *SpeedSuite) TestNothingAddsNoLine() {
	got := s.speedOf(25,
		status.SpeedSaid{Status: "a", Do: status.Bonus{}},
		status.SpeedSaid{Status: "b", Do: status.Scale{Num: 2, Den: 2}},
		status.SpeedSaid{Status: "c", Do: status.Mode{Toward: status.ModeAdvantage}})

	s.Equal(&status.SpeedRead{Feet: 25, Parts: []status.SpeedPart{{Title: status.SheetSpeedTitle, Add: 25}}}, got)
}

// A speed cannot be dice, typed, or scaled by a broken fraction, and needs
// an input.
func (s *SpeedSuite) TestRefusals() {
	for name, said := range map[string]status.SpeedSaid{
		"dice":  {Status: "x", Do: status.Bonus{Dice: "1d4"}},
		"typed": {Status: "x", Do: status.Bonus{Amount: 5, Type: "fire"}},
		"den 0": {Status: "x", Do: status.Scale{Num: 1}},
		"num<0": {Status: "x", Do: status.Scale{Num: -1, Den: 2}},
	} {
		_, err := status.SpeedOf(&status.SpeedInput{Base: 30, Said: []status.SpeedSaid{said}})
		s.Error(err, name)
	}
	_, err := status.SpeedOf(nil)
	s.Error(err)
}

// Doors: Decode and Game.Check. A scale is written with a whole fraction,
// on speed only.
func (s *SpeedSuite) TestAWrittenScaleIsCheckedAndHomedOnSpeed() {
	_, err := status.Decode("bad", []byte(`{"again": "ignore", "effects": [{"on": ["speed"], "do": [{"kind": "scale", "num": 1, "den": 0}]}]}`))
	s.Require().Error(err)
	s.Contains(err.Error(), "den must be at least 1")

	g := siteGame(s.T(), `{
	  "misplaced": {"again": "ignore", "effects": [{"on": ["attack"], "do": [{"kind": "scale", "num": 1, "den": 2}]}]},
	  "slowed_down": {"again": "ignore", "effects": [{"on": ["speed"], "do": [{"kind": "scale", "num": 2, "den": 3}]}]}
	}`)
	s.Equal([]string{`misplaced: effect 0: a scale answers only "speed" or "hit_dice", not "attack"`}, messages(g.Check()))
	held, err := g.LoadHeld([]status.Data{{ID: "slowed_down"}})
	s.Require().NoError(err)
	read, err := status.ReadSheet(held, status.SheetFacts{Speed: 30})
	s.Require().NoError(err)
	s.Equal(20, read.Speed.Feet)
}

// sheet is held's speed read on a sheet of base 30 with armored, shield and
// numbers.
func (s *SpeedSuite) sheet(saved []status.Data, armored, shield status.Said, numbers map[string]int) (status.SpeedRead, error) {
	held, err := s.game.LoadHeld(saved)
	s.Require().NoError(err)
	read, err := status.ReadSheet(held, status.SheetFacts{Armored: armored, Shield: shield, Speed: 30, Numbers: numbers})
	return read.Speed, err
}

func exhausted(level int) status.Data {
	return status.Data{ID: refs.Statuses.Exhaustion().ID, Have: map[string]int{status.ExhaustionLevel: level}}
}

var unarmoredMovement = status.Data{ID: refs.Statuses.UnarmoredMovement().ID}

// Door: ReadSheet. Exhaustion halves speed from its second level, not
// before; the breakdown names it.
func (s *SpeedSuite) TestExhaustionHalvesSpeedFromTheSecondLevel() {
	one, err := s.sheet([]status.Data{exhausted(1)}, status.SaysNo, status.SaysNo, nil)
	s.Require().NoError(err)
	s.Equal(30, one.Feet)

	for _, level := range []int{2, 3, 4} {
		got, err := s.sheet([]status.Data{exhausted(level)}, status.SaysNo, status.SaysNo, nil)
		s.Require().NoError(err)
		s.Equal(status.SpeedRead{Feet: 15, Parts: []status.SpeedPart{
			{Title: status.SheetSpeedTitle, Add: 30}, {Status: "exhaustion", Title: "Exhaustion", Num: 1, Den: 2},
		}}, got, "level %d", level)
	}
}

// Door: ReadSheet. From the fifth level exhaustion leaves speed 0 (2014:
// "speed reduced to 0"), beside its "cannot move": an Unarmored Movement
// monk too. A Dash, measured in this speed, banks nothing
// (combat.SpendProfile.AtSpeed); the "cannot move" is what stops the
// creature.
func (s *SpeedSuite) TestExhaustionLeavesSpeedZeroFromTheFifthLevel() {
	for _, level := range []int{5, 6} {
		got, err := s.sheet([]status.Data{exhausted(level)}, status.SaysNo, status.SaysNo, nil)
		s.Require().NoError(err)
		s.Equal(status.SpeedRead{Feet: 0, Parts: []status.SpeedPart{
			{Title: status.SheetSpeedTitle, Add: 30},
			{Status: "exhaustion", Title: "Exhaustion", Num: 1, Den: 2},
			{Status: "exhaustion", Title: "Exhaustion", Num: 0, Den: 1},
		}}, got, "level %d", level)
	}
	monk, err := s.sheet([]status.Data{unarmoredMovement, exhausted(5)}, status.SaysNo, status.SaysNo, map[string]int{"monk_level": 18})
	s.Require().NoError(err)
	s.Zero(monk.Feet, "no addition outlasts speed 0")
}

// Door: ReadSheet. Unarmored Movement adds by the monk level, unarmored and
// shieldless only.
func (s *SpeedSuite) TestUnarmoredMovementAddsByMonkLevelUnarmoredOnly() {
	for level, want := range map[int]int{2: 40, 5: 40, 6: 45, 10: 50, 14: 55, 18: 60} {
		got, err := s.sheet([]status.Data{unarmoredMovement}, status.SaysNo, status.SaysNo, map[string]int{"monk_level": level})
		s.Require().NoError(err)
		s.Equal(want, got.Feet, "monk %d", level)
	}
	for name, facts := range map[string][2]status.Said{
		"armored": {status.SaysYes, status.SaysNo},
		"shield":  {status.SaysNo, status.SaysYes},
	} {
		got, err := s.sheet([]status.Data{unarmoredMovement}, facts[0], facts[1], map[string]int{"monk_level": 2})
		s.Require().NoError(err)
		s.Equal(30, got.Feet, name)
	}
}

// Door: ReadSheet. A monk 2 exhausted twice: 30 + 10, halved, is 20.
func (s *SpeedSuite) TestAnExhaustedMonkAddsThenHalves() {
	got, err := s.sheet([]status.Data{unarmoredMovement, exhausted(2)}, status.SaysNo, status.SaysNo, map[string]int{"monk_level": 2})
	s.Require().NoError(err)
	s.Equal(status.SpeedRead{Feet: 20, Parts: []status.SpeedPart{
		{Title: status.SheetSpeedTitle, Add: 30},
		{Status: "unarmored_movement", Title: "Unarmored Movement", Add: 10},
		{Status: "exhaustion", Title: "Exhaustion", Num: 1, Den: 2},
	}}, got)
}

// Door: ReadSheet. A sheet that does not say whether it wears armor (a
// stat block) cannot read Unarmored Movement, and says so by name.
func (s *SpeedSuite) TestUnsaidArmorRefusesUnarmoredMovementByName() {
	_, err := s.sheet([]status.Data{unarmoredMovement}, status.Unsaid, status.SaysNo, map[string]int{"monk_level": 2})
	s.Require().Error(err)
	s.Contains(err.Error(), "unarmored_movement")
}
