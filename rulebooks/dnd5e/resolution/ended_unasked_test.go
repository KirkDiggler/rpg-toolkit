// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"encoding/json"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// d20Counter is facedRoller counting the d20s it throws.
type d20Counter struct {
	facedRoller
	d20s *int
}

// Roll is facedRoller's, counting a d20.
func (r d20Counter) Roll(ctx context.Context, size int) (int, error) {
	if size == 20 {
		*r.d20s++
	}
	return r.facedRoller.Roll(ctx, size)
}

// RollN is facedRoller's, counting each d20.
func (r d20Counter) RollN(ctx context.Context, count, size int) ([]int, error) {
	if size == 20 {
		*r.d20s += count
	}
	return r.facedRoller.RollN(ctx, count, size)
}

// hurtSaveGame is the rulebook with two authored statuses that ask a Con
// save when their holder is damaged: "dazed", which also ends on being
// damaged, and "wary", which does not.
func (s *ContestDamageTestSuite) hurtSaveGame() *status.Game {
	site := map[string]json.RawMessage{}
	for id, words := range map[string]string{
		"dazed": `{"name":"Dazed","changes":[{"advantage":"checks"}],"maintenance":[{"ends_on":"damaged"},` +
			`{"save_when":{"on":"damaged","ability":"constitution","dc":10,"ends_on":"success"}}],"again":"refused"}`,
		"wary": `{"name":"Wary","changes":[{"advantage":"checks"}],"maintenance":[` +
			`{"save_when":{"on":"damaged","ability":"constitution","dc":10,"ends_on":"success"}}],"again":"refused"}`,
	} {
		out, err := status.CompileStatus(&status.CompileInput{ID: id, Status: json.RawMessage(words), AllowUnreleased: true})
		s.Require().NoError(err)
		for k, v := range out.Statuses {
			site[k] = v
		}
	}
	game, err := shapesGame(site, nil)
	s.Require().NoError(err)
	return game
}

// hurtHolding is a failed save's psychic damage dealt to the hero holding
// held, on game, counting the d20s thrown.
func (s *ContestDamageTestSuite) hurtHolding(game *status.Game, held status.Data, d20s *int) *Output {
	saver := s.saver(14)
	saver.Statuses = []status.Data{held}
	roller := d20Counter{facedRoller: facedRoller{d20: straightRoll, other: psychicFace}, d20s: d20s}
	machine := NewContest(&ContestInput{
		Gate: mockeryGate(), SaverID: heroID, Damage: psychic(), SourceName: mockeryName, Cause: mockedCause(),
		Roller: roller,
	})
	out, err := Resolve(s.ctx, &Input{Game: game,
		World:        s.world(),
		Participants: []Participant{{Character: saver}, {Monster: s.wolfData()}},
		Machine:      machine,
		Capabilities: encounter.Capabilities{
			Initiative: orderAsGiven{}, Driver: passDriver{}, Participation: everyoneParticipates{},
			Sight: everyoneSeesTheWholeMap{}, Roller: roller, Equipment: noHandsAreObserved{},
			HeldStatuses: noHandsAreObserved{}, Sheets: noSheetsAsked{}, Actors: Actors,
		},
	})
	s.Require().NoError(err)
	s.Require().False(s.outcome(out).Succeeded, "the contest's save failed and its damage landed")
	return out
}

// Gap 30: a status that ends on its holder being damaged and asks a save
// on the same blow ends once, damaged, and is asked nothing: an ended
// status is not asked again in the hearing that ended it. No die is thrown
// for it and nothing is told on Saved.
func (s *ContestDamageTestSuite) TestAStatusEndedByTheBlowAsksNoSaveOnIt() {
	d20s := 0
	out := s.hurtHolding(s.hurtSaveGame(), status.Data{ID: "dazed", Link: "d-1"}, &d20s)

	s.Equal([][3]string{{heroID, status.RefOf("dazed").String(), string(status.ReasonDamaged)}}, endedOf(out.Ended),
		"ended once, damaged")
	s.Empty(out.Saved, "an ended status asks no save")
	s.Equal(1, d20s, "the contest's own save is the only d20")
}

// The same question of a status the blow does not end is asked: the
// rule passes over an ended status's question, not every question.
func (s *ContestDamageTestSuite) TestAStatusTheBlowDoesNotEndIsAskedItsSave() {
	d20s := 0
	out := s.hurtHolding(s.hurtSaveGame(), status.Data{ID: "wary", Link: "w-1"}, &d20s)

	s.Require().Len(out.Saved, 1, "the status that stayed asks its save")
	s.Equal(2, d20s, "the contest's save and the status's")
}
