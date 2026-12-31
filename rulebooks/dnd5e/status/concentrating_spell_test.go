// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// ConcentratingSpellSuite is concentrating saying which spell it keeps up:
// the spell's ref and name, given, required, saved and shown.
type ConcentratingSpellSuite struct{ suite.Suite }

func TestConcentratingSpellSuite(t *testing.T) { suite.Run(t, new(ConcentratingSpellSuite)) }

// blessWith is a bless's giving of concentrating, without the keys named
// in leave.
func blessWith(leave ...string) map[string]any {
	with := map[string]any{status.LinkHole: "bless#1", status.AbilityHole: "con", status.GiverHole: "cleric-1",
		status.ConcentratingSpellRef: "dnd5e:spells:bless", status.ConcentratingSpellName: "Bless"}
	for _, key := range leave {
		delete(with, key)
	}
	return with
}

func (s *ConcentratingSpellSuite) TestGivenWithoutTheSpellIsRefusedByName() {
	for _, key := range []string{status.ConcentratingSpellRef, status.ConcentratingSpellName} {
		_, err := status.RulebookGame().Give(&status.GiveInput{ID: status.ConcentratingID, With: blessWith(key)})
		s.ErrorContains(err, `"`+key+`"`, key)
		with := blessWith()
		with[key] = ""
		_, err = status.RulebookGame().Give(&status.GiveInput{ID: status.ConcentratingID, With: with})
		s.ErrorContains(err, `"`+key+`"`, "an empty %s", key)
	}
}

// Saved and loaded again, it still says the spell, and ConcentratingOn
// reads it from what was saved.
func (s *ConcentratingSpellSuite) TestTheRoundTripKeepsTheSpell() {
	g := status.RulebookGame()
	out, err := g.Give(&status.GiveInput{ID: status.ConcentratingID, With: blessWith()})
	s.Require().NoError(err)
	st := out.Status
	st.Link = "bless#1"
	data, err := status.ToData(st)
	s.Require().NoError(err)
	held, err := g.LoadHeld([]status.Data{data})
	s.Require().NoError(err)
	again, err := status.ToData(held[0])
	s.Require().NoError(err)
	s.Equal(data, again)
	ref, name, ok := status.ConcentratingOn(again)
	s.True(ok)
	s.Equal("dnd5e:spells:bless", ref)
	s.Equal("Bless", name)

	_, _, ok = status.ConcentratingOn(status.Data{ID: "blessed", With: blessWith()})
	s.False(ok, "only concentrating keeps a spell up")
}

func (s *ConcentratingSpellSuite) TestViewShowsTheSpellsName() {
	out, err := status.RulebookGame().Give(&status.GiveInput{ID: status.ConcentratingID, With: blessWith()})
	s.Require().NoError(err)
	blessed, err := status.RulebookGame().Give(&status.GiveInput{ID: "blessed", With: map[string]any{status.GiverHole: "cleric-1"}})
	s.Require().NoError(err)
	rows := status.RulebookGame().View(status.Held{out.Status, blessed.Status})
	s.Require().Len(rows, 2)
	s.Equal("Concentrating", rows[0].Title)
	s.Equal("Bless", rows[0].Spell)
	s.Empty(rows[1].Spell, "a status that keeps up no spell names none")
}

// An Apply of concentrating that leaves the spell out is found by the
// game's check, as a missing hole is.
func (s *ConcentratingSpellSuite) TestTheCheckAsksAnApplyForTheSpell() {
	g, err := status.RulebookGame().WithShapes(map[string]json.RawMessage{
		"kept-up": json.RawMessage(`{"again":"replace","effects":[{"name":"keep","on":["taken"],` +
			`"do":[{"kind":"apply","status":"concentrating","to":"holder","link":"$link","with":{"link":"$link","ability":"con"}}]}]}`),
	})
	s.Require().NoError(err)
	var problems []string
	for _, e := range g.Check() {
		problems = append(problems, e.Error())
	}
	s.Contains(problems, `kept-up: effect 0 applies "concentrating" and leaves its $spell_name empty`)
	s.Contains(problems, `kept-up: effect 0 applies "concentrating" and leaves its $spell_ref empty`)
}
