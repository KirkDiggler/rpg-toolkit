// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package machine_test

import (
	"context"
	"encoding/json/v2"
	"math"
	"strconv"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects/machine"
)

type scaleSuite struct{ suite.Suite }

func TestScaleSuite(t *testing.T) { suite.Run(t, new(scaleSuite)) }

// scaleRecipe keeps one integer, "amount", and runs the given acts in order on
// the holder's turn end, staying in the same state.
func scaleRecipe(start any, acts ...machine.Act) machine.Recipe {
	return machine.Recipe{
		Ref:     core.Ref{Module: "test", Type: "machine", ID: "scaler"},
		Initial: "active", Bag: machine.Bag{"amount": start},
		States: map[string]machine.State{
			"active": {Transitions: []machine.Transition{
				{On: beatTurnEnd, About: selSubject, Do: acts},
			}},
		},
	}
}

func scaleOf(times, over int, round machine.Rounding) machine.Act {
	return machine.Act{Scale: &machine.ScaleAct{Key: "amount", Times: times, Over: over, Round: round}}
}

func addOf(delta int) machine.Act {
	return machine.Act{Add: &machine.AddAct{Key: "amount", Delta: delta}}
}

// beat compiles r, applies it, publishes one turn end about the holder and
// returns the machine, the publish error and a reader of the bag.
func (s *scaleSuite) beat(r machine.Recipe) (*machine.Machine, error) {
	program, err := r.Compile(rageVocabulary())
	s.Require().NoError(err)
	m := machine.New(machine.Config{Program: program, HolderID: holder})
	bus := events.NewEventBus()
	ctx := context.Background()
	s.Require().NoError(m.Apply(ctx, bus))
	return m, turnEndTopic.On(bus).Publish(ctx, turnEnd{SubjectID: holder})
}

func (s *scaleSuite) TestWorkedNumbers() {
	for _, tc := range []struct {
		name        string
		value       int
		times, over int
		round       machine.Rounding
		want        int
	}{
		{"6 halved down", 6, 1, 2, machine.RoundDown, 3},
		{"6 halved up", 6, 1, 2, machine.RoundUp, 3},
		{"5 halved down", 5, 1, 2, machine.RoundDown, 2},
		{"5 halved up", 5, 1, 2, machine.RoundUp, 3},
		{"1 halved down", 1, 1, 2, machine.RoundDown, 0},
		{"1 halved up", 1, 1, 2, machine.RoundUp, 1},
		{"3 doubled", 3, 2, 1, machine.RoundDown, 6},
		{"7 by two thirds down", 7, 2, 3, machine.RoundDown, 4},
		{"7 by two thirds up", 7, 2, 3, machine.RoundUp, 5},
		{"minus 5 halved down", -5, 1, 2, machine.RoundDown, -3},
		{"minus 5 halved up", -5, 1, 2, machine.RoundUp, -2},
	} {
		s.Run(tc.name, func() {
			program, err := scaleRecipe(tc.value, scaleOf(tc.times, tc.over, tc.round)).Compile(rageVocabulary())
			s.Require().NoError(err)
			m := machine.New(machine.Config{Program: program, HolderID: holder})
			bus := events.NewEventBus()
			ctx := context.Background()
			s.Require().NoError(m.Apply(ctx, bus))
			s.Equal(tc.value, m.Bag()["amount"], "the value before the beat")
			s.Require().NoError(turnEndTopic.On(bus).Publish(ctx, turnEnd{SubjectID: holder}))
			s.Equal(tc.want, m.Bag()["amount"])
		})
	}
}

// The value read before the beat is kept and asserted, so a 0 after it is a
// result of scaling and not an unset key.
func (s *scaleSuite) TestOneHalvedDownReadsOneThenZero() {
	program, err := scaleRecipe(1, scaleOf(1, 2, machine.RoundDown)).Compile(rageVocabulary())
	s.Require().NoError(err)
	m := machine.New(machine.Config{Program: program, HolderID: holder})
	bus := events.NewEventBus()
	ctx := context.Background()
	s.Require().NoError(m.Apply(ctx, bus))
	s.Equal(1, m.Bag()["amount"])
	s.Require().NoError(turnEndTopic.On(bus).Publish(ctx, turnEnd{SubjectID: holder}))
	s.Equal(0, m.Bag()["amount"])
}

func (s *scaleSuite) TestActsRunInOrder() {
	addThenScale, err := s.beat(scaleRecipe(4, addOf(2), scaleOf(1, 2, machine.RoundDown)))
	s.Require().NoError(err)
	s.Equal(3, addThenScale.Bag()["amount"], "(4 + 2) / 2")
	scaleThenAdd, err := s.beat(scaleRecipe(4, scaleOf(1, 2, machine.RoundDown), addOf(2)))
	s.Require().NoError(err)
	s.Equal(4, scaleThenAdd.Bag()["amount"], "4 / 2 + 2")
}

func (s *scaleSuite) TestRefusalsAtValidation() {
	for _, tc := range []struct {
		name  string
		build func() machine.Recipe
		want  string
	}{
		{"a key the bag does not declare", func() machine.Recipe {
			r := scaleRecipe(4, scaleOf(1, 2, machine.RoundDown))
			r.States["active"].Transitions[0].Do[0].Scale.Key = "missing"
			return r
		}, `scale key "missing" is not declared in the bag`},
		{"a key that is not an integer", func() machine.Recipe {
			r := scaleRecipe(4, scaleOf(1, 2, machine.RoundDown))
			r.Bag["marked"] = false
			r.States["active"].Transitions[0].Do[0].Scale.Key = "marked"
			return r
		}, `scale key "marked" is declared bool, want int`},
		{"times of zero", func() machine.Recipe {
			return scaleRecipe(4, scaleOf(0, 2, machine.RoundDown))
		}, `scale times is 0, want at least 1`},
		{"over of zero", func() machine.Recipe {
			return scaleRecipe(4, scaleOf(1, 0, machine.RoundDown))
		}, `scale over is 0, want at least 1`},
		{"round missing", func() machine.Recipe {
			return scaleRecipe(4, scaleOf(1, 2, ""))
		}, `scale round is missing, want "down" or "up"`},
		{"round of an unknown word", func() machine.Recipe {
			return scaleRecipe(4, scaleOf(1, 2, "nearest"))
		}, `scale round "nearest" is neither "down" nor "up"`},
		{"scale and another field both set", func() machine.Recipe {
			r := scaleRecipe(4, scaleOf(1, 2, machine.RoundDown))
			r.States["active"].Transitions[0].Do[0].Add = &machine.AddAct{Key: "amount", Delta: 1}
			return r
		}, `act sets 2 fields, want exactly 1`},
	} {
		s.Run(tc.name, func() {
			_, err := tc.build().Compile(rageVocabulary())
			s.EqualError(err, `invalid recipe: test:machine:scaler: state "active" transition 0 act 0: `+tc.want)
		})
	}
}

func (s *scaleSuite) TestOverflowRefusesTheWholeTransitionBeforeAnyWrite() {
	start := math.MaxInt / 2
	recipe := scaleRecipe(start, addOf(1), scaleOf(2, 1, machine.RoundDown),
		machine.Act{Set: &machine.SetAct{Key: "marked", Value: machine.BoolScalar(false)}})
	recipe.Bag["marked"] = true
	program, err := recipe.Compile(rageVocabulary())
	s.Require().NoError(err)
	m := machine.New(machine.Config{Program: program, HolderID: holder})
	bus := events.NewEventBus()
	ctx := context.Background()
	s.Require().NoError(m.Apply(ctx, bus))
	s.Equal(start, m.Bag()["amount"])
	s.Equal(true, m.Bag()["marked"])
	err = turnEndTopic.On(bus).Publish(ctx, turnEnd{SubjectID: holder})
	s.Require().Error(err)
	s.ErrorIs(err, machine.ErrInvalidAct)
	s.EqualError(err, `invalid machine act: integer overflow multiplying `+strconv.Itoa(start+1)+` by 2 in "amount"`)
	s.Equal(start, m.Bag()["amount"], "the add before the scale is not seen")
	s.Equal(true, m.Bag()["marked"])
}

func (s *scaleSuite) TestStoredFormRoundTripsAndRunsTheSame() {
	recipe := scaleRecipe(5, scaleOf(1, 2, machine.RoundUp))
	raw, err := json.Marshal(recipe)
	s.Require().NoError(err)
	s.Contains(string(raw), `"scale":{"key":"amount","times":1,"over":2,"round":"up"}`)
	var decoded machine.Recipe
	s.Require().NoError(json.Unmarshal(raw, &decoded))
	s.Equal(recipe, decoded)
	m, err := s.beat(decoded)
	s.Require().NoError(err)
	s.Equal(3, m.Bag()["amount"])
}

// A scale that succeeds is staged, not written: when a later act of the same
// transition refuses, the bag still reads what it read before.
func (s *scaleSuite) TestScaleBeforeARefusedActIsNotSeen() {
	program, err := scaleRecipe(math.MaxInt, scaleOf(1, 2, machine.RoundDown), addOf(math.MaxInt)).Compile(rageVocabulary())
	s.Require().NoError(err)
	m := machine.New(machine.Config{Program: program, HolderID: holder})
	bus := events.NewEventBus()
	ctx := context.Background()
	s.Require().NoError(m.Apply(ctx, bus))
	s.Equal(math.MaxInt, m.Bag()["amount"])
	err = turnEndTopic.On(bus).Publish(ctx, turnEnd{SubjectID: holder})
	s.Require().ErrorIs(err, machine.ErrInvalidAct)
	s.Equal(math.MaxInt, m.Bag()["amount"], "the scale before the refused add is not seen")
}
