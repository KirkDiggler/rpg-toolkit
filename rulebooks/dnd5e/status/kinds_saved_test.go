// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// SavedSuite is the bench's saved_test.go: statuses saved half-way through
// and loaded again, and a definition that changes under a saved status.
type SavedSuite struct {
	suite.Suite
	game *status.Game
}

func TestSavedSuite(t *testing.T) { suite.Run(t, new(SavedSuite)) }

func (s *SavedSuite) SetupTest() {
	s.game = siteGame(s.T(), benchStored)
}

// store saves everything held to bytes: what a game server keeps between
// requests.
func (s *SavedSuite) store(held status.Held) []byte {
	var all []status.Data
	for _, st := range held {
		saved, err := status.ToData(st)
		s.Require().NoError(err)
		all = append(all, saved)
	}
	out, err := json.Marshal(all)
	s.Require().NoError(err)
	return out
}

// restore loads what store saved from g.
func (s *SavedSuite) restore(g *status.Game, data []byte) status.Held {
	var all []status.Data
	s.Require().NoError(json.Unmarshal(data, &all))
	held := status.Held{}
	for _, saved := range all {
		loaded, err := g.Load(&status.LoadInput{Saved: saved})
		s.Require().NoError(err)
		held = append(held, loaded.Status)
	}
	return held
}

func (s *SavedSuite) TestSavedHalfWay() {
	hit := func(held status.Held, damage int) status.Held {
		_, after := held.Fire(effects.Event{Subject: status.Hurt,
			Facts: facts{status.FacetReach: status.Melee}, Numbers: map[string]int{"damage": damage}})
		return after
	}
	agathys := given(s.T(), s.game, "armor-of-agathys", map[string]any{"ward": 10, "cold": 10})
	concentrating := given(s.T(), s.game, "concentrating", map[string]any{"link": "bless#1"})
	concentrating.Link = "bless#1"
	warlock := hit(status.Held{agathys, concentrating}, 4)

	data := s.store(warlock)
	s.JSONEq(`[{"id":"armor-of-agathys","with":{"cold":10,"ward":10},"have":{"ward":6}},{"id":"concentrating","link":"bless#1","with":{"link":"bless#1"}}]`, string(data))
	warlock = s.restore(s.game, data)
	s.Equal(6, warlock[0].Resources["ward"].Have, "loaded: ward")
	s.Equal(10, warlock[0].Resources["ward"].Max, "loaded: of")
	s.Equal("bless#1", warlock[1].Link, "loaded: link")

	clawed := effects.Event{Subject: status.Hurt, Facts: facts{status.FacetReach: status.Melee, status.FacetSave: status.Failed},
		Numbers: map[string]int{"damage": 9}}
	dos, warlock := warlock.Fire(clawed)
	s.Equal([]status.DealDamage{{Amount: 10, Type: status.Cold, To: "attacker"}}, status.Of[status.DealDamage](dos), "back at the attacker")
	s.Equal([]status.End{{Link: "bless#1", To: "everyone"}}, status.Of[status.End](dos), "ends")
	s.Empty(warlock, "holds nothing")
}

func (s *SavedSuite) TestRefusals() {
	_, err := status.ToData(status.Status{})
	s.EqualError(err, "a status with no name cannot be saved")

	_, err = s.game.Load(&status.LoadInput{Saved: status.Data{ID: "armor-of-agathys",
		With: map[string]any{"ward": 10, "cold": 10}, Have: map[string]int{"ward": 12}}})
	s.EqualError(err, `armor-of-agathys: resource "ward" starts at 12, outside 0 to 10`, "more than its max")

	_, err = s.game.Load(&status.LoadInput{Saved: status.Data{ID: "armor-of-agathys",
		With: map[string]any{"ward": 10, "cold": 10}, Have: map[string]int{"shield": 1}}})
	s.EqualError(err, `armor-of-agathys: saved resource "shield" is not declared`)

	gone, err := s.game.Load(&status.LoadInput{Saved: status.Data{ID: "mage armor"}})
	s.Require().NoError(err, "gone from the game: inert, not refused")
	why, inert := status.InertOf(gone.Status)
	s.True(inert)
	s.Equal(status.InertGone, why)

	_, err = s.game.Load(nil)
	s.Require().Error(err)
}

// A rulebook fix reaches a running game: what was saved against a status
// names its effects and endings by name, so counts and marks hold when the
// effects have moved and a new one has arrived in front of them.
func (s *SavedSuite) TestMarksHoldWhenTheDefinitionMoves() {
	const before = `{"again": "replace", "resources": {"uses": {"max": 3, "start": 3}},
	  "ends": [{"name": "keeps going", "on": ["turn_end"], "unless": ["attack"]}],
	  "effects": [
	    {"name": "sneak-attack", "on": ["damage"], "once_per": "turn_start", "drain": {"uses": 1}, "do": [{"kind": "bonus", "dice": "1d6"}]}
	  ]}`
	const after = `{"again": "replace", "resources": {"uses": {"max": 3, "start": 3}},
	  "ends": [{"name": "runs out", "on": ["long_rest"]}, {"name": "keeps going", "on": ["turn_end"], "unless": ["attack"]}],
	  "effects": [
	    {"name": "steady aim", "on": ["attack"], "once_per": "turn_start", "do": [{"kind": "mode", "toward": "advantage"}]},
	    {"name": "sneak-attack", "on": ["damage"], "once_per": "turn_start", "drain": {"uses": 1}, "do": [{"kind": "bonus", "dice": "1d6"}]}
	  ]}`
	game := func(text string) *status.Game {
		g, err := gameOfShapes(map[string]json.RawMessage{"cunning": json.RawMessage(text)})
		s.Require().NoError(err)
		return g
	}
	rogue := status.Held{given(s.T(), game(before), "cunning", nil)}
	dos, rogue := rogue.Fire(event(status.Attack, nil))
	s.Empty(dos)
	dos, rogue = rogue.Fire(event(status.Damage, nil))
	s.Equal([]string{"1d6"}, bonusDice(dos))
	s.Equal(map[string]bool{"once sneak-attack": true, "kept keeps going": true}, rogue[0].Marks)

	rogue = s.restore(game(after), s.store(rogue))
	s.Equal(2, rogue[0].Resources["uses"].Have, "the count holds")
	s.Equal(map[string]bool{"once sneak-attack": true, "kept keeps going": true}, rogue[0].Marks, "the marks hold")

	dos, rogue = rogue.Fire(event(status.Damage, nil))
	s.Equal([]string{}, bonusDice(dos), "sneak-attack is still spent this turn")
	s.Equal(2, rogue[0].Resources["uses"].Have)
	dos, _ = rogue.Fire(event(status.Attack, nil))
	s.Equal(status.ModeAdvantage, rollMode(dos), "the new effect has no mark yet")
	_, rogue = rogue.Fire(event(status.TurnEnd, nil))
	s.Equal([]string{"cunning"}, heldNames(rogue), "the kept ending is still put off once")
}
