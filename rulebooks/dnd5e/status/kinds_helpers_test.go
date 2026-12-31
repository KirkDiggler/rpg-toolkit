// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// facts is short for an event's facts in the kinds suites.
type facts = effects.Facts

// event is the event: what fired, and its facts.
func event(subject effects.Subject, f facts) effects.Event {
	return effects.Event{Subject: subject, Facts: f}
}

// rowsAt is who's rows for held at the moment of es: each event
// previewed, its subject asked, and the answers and gones given to
// [status.Game.Rows].
func rowsAt(who string, held status.Held, es ...effects.Event) []status.Row {
	in := &status.RowsInput{Who: who, Held: held}
	for _, e := range es {
		said, _, gone := held.Preview(e)
		in.Asked = append(in.Asked, e.Subject)
		in.Answers = append(in.Answers, said...)
		in.Gone = append(in.Gone, gone...)
	}
	return status.RulebookGame().Rows(in)
}

// asked is what held does on e, with what it would spend thrown away.
func asked(held status.Held, e effects.Event) []status.Do {
	dos, _ := held.Fire(e)
	return dos
}

// siteGame is a game whose statuses are the site set written as one JSON
// object by id, and no rulebook statuses.
func siteGame(t *testing.T, site string) *status.Game {
	t.Helper()
	var byID map[string]json.RawMessage
	require.NoError(t, json.Unmarshal([]byte(site), &byID))
	g, err := gameOfShapes(byID)
	require.NoError(t, err)
	return g
}

// given is the status called id given from g with with.
func given(t *testing.T, g *status.Game, id string, with map[string]any) status.Status {
	t.Helper()
	out, err := g.Give(&status.GiveInput{ID: id, With: with})
	require.NoError(t, err)
	return out.Status
}

// holdingFrom is what one creature holds: the named statuses of a site
// set, each given with nothing.
func holdingFrom(t *testing.T, site string, ids ...string) status.Held {
	t.Helper()
	g := siteGame(t, site)
	var held status.Held
	for _, id := range ids {
		held = append(held, given(t, g, id, nil))
	}
	return held
}

// decoded is one status written alone, read.
func decoded(t *testing.T, text string) status.Status {
	t.Helper()
	st, err := status.Decode("decoded", []byte(text))
	require.NoError(t, err)
	return st
}

// heldNames lists what held holds, by name, in order; never nil.
func heldNames(held status.Held) []string {
	names := []string{}
	for _, st := range held {
		names = append(names, st.Name)
	}
	return names
}

// bonusDice is the dice the bonuses in dos add.
func bonusDice(dos []status.Do) []string {
	_, dice := status.Sum(status.Of[status.Bonus](dos))
	return dice
}

// bonusAmount is the flat amount the bonuses in dos add.
func bonusAmount(dos []status.Do) int {
	amount, _ := status.Sum(status.Of[status.Bonus](dos))
	return amount
}

// rollMode is what the modes in dos come to.
func rollMode(dos []status.Do) effects.Value {
	return status.Cancel(status.Of[status.Mode](dos))
}

// effectsSubject is a subject written as a plain word.
func effectsSubject(word string) effects.Subject { return effects.Subject(word) }

// took is held.Take(st), which must not fail.
func took(t *testing.T, held status.Held, st status.Status) ([]status.Do, status.Held, []effects.Gone) {
	t.Helper()
	dos, after, gone, err := held.Take(st)
	require.NoError(t, err)
	return dos, after, gone
}

// ruleWhy is the reason the rulebook's statuses give an ending on subject:
// rested for either rest, fight_ended for the fight's end, next_turn for
// the holder's turn start, dropped_to_zero, and expired for a turn end.
func ruleWhy(subject effects.Subject) effects.Value {
	return map[effects.Subject]effects.Value{
		status.ShortRest: status.ReasonRested, status.LongRest: status.ReasonRested,
		status.FightEnd: status.ReasonFightEnded, status.TurnStart: status.ReasonNextTurn,
		status.DroppedToZero: status.ReasonDroppedToZero, status.TurnEnd: status.ReasonExpired,
	}[subject]
}

// gameOfShapes is a game of statuses written in the rules' shape alone,
// no rulebook beside them.
func gameOfShapes(shapes map[string]json.RawMessage) (*status.Game, error) {
	g, err := status.NewGame(&status.GameInput{})
	if err != nil {
		return nil, err
	}
	return g.WithShapes(shapes)
}

// useOf is uses, each from no named status, as one ([status.UseOf]); it
// fails the test on a conflict.
func useOf(t *testing.T, uses []status.Use) status.Use {
	t.Helper()
	sourced := make([]status.SourcedUse, len(uses))
	for i, u := range uses {
		sourced[i] = status.SourcedUse{Use: u}
	}
	use, err := status.UseOf(sourced)
	require.NoError(t, err)
	return use
}
