// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// LeafWordsSuite covers what the leaf gained and the status form now reads
// and writes: a fleeting status (the castle's "Marched to the cells"), a
// resource that starts empty (Drunk's coffee timer), an ending with grace
// (rage), a title and detail, and once_per as a list.
type LeafWordsSuite struct {
	suite.Suite
	game *status.Game
}

func TestLeafWordsSuite(t *testing.T) { suite.Run(t, new(LeafWordsSuite)) }

const castleLeafSet = `{
  "marched-to-the-cells": {"title": "Marched to the cells", "detail": "The guards march you down to the cells.",
    "fleeting": true, "effects": [
    {"on": ["taken"], "do": [
      {"kind": "show", "screen": "fade_out"},
      {"kind": "show", "screen": "words", "words": "The guards march you down to the cells."},
      {"kind": "pass", "rounds": 5},
      {"kind": "relocate", "to": "cells"},
      {"kind": "show", "screen": "fade_in"}
    ]}
  ]},
  "drunk": {"title": "Drunk", "again": "ignore",
    "resources": {"coffee": {"max": 4, "start": 0}}, "ends_when_empty": ["coffee"],
    "effects": [
      {"on": ["save"], "do": [{"kind": "mode", "toward": "disadvantage"}]},
      {"name": "sobering", "on": ["given"], "when": [{"status": ["coffee"]}], "fill": {"coffee": "all"}},
      {"name": "a round", "on": ["turn_start"], "drain": {"coffee": 1}}
    ]},
  "raging": {"title": "Raging", "again": "replace",
    "ends": [{"name": "fades", "on": ["turn_end"], "unless": ["attack", "hurt"], "grace": true}],
    "effects": [
      {"on": ["damage"], "when": [{"reach": ["melee"], "ability": ["str"]}], "do": [{"kind": "bonus", "amount": 2}]}
    ]}
}`

func (s *LeafWordsSuite) SetupTest() {
	s.game = siteGame(s.T(), castleLeafSet)
	s.Empty(s.game.Check())
}

// Marched to the cells is never held: given, it does its steps on taken and
// is gone with Done.
func (s *LeafWordsSuite) TestMarchedToTheCells() {
	marched := given(s.T(), s.game, "marched-to-the-cells", nil)
	s.Equal("Marched to the cells", marched.Title)
	s.Equal("The guards march you down to the cells.", marched.Detail)

	guarded := status.Held{given(s.T(), s.game, "drunk", nil)}
	dos, after, gone := took(s.T(), guarded, marched)
	s.Equal([]status.Do{
		status.Show{Screen: status.ScreenFadeOut},
		status.Show{Screen: status.ScreenWords, Words: "The guards march you down to the cells."},
		status.Pass{Rounds: 5},
		status.Relocate{To: "cells"},
		status.Show{Screen: status.ScreenFadeIn},
	}, dos)
	s.Equal([]effects.Gone{{Status: "marched-to-the-cells", Why: effects.Done}}, gone)
	s.Equal([]string{"drunk"}, heldNames(after), "never held")

	_, _, gone = took(s.T(), after, marched)
	s.Equal([]effects.Gone{{Status: "marched-to-the-cells", Why: effects.Done}}, gone, "every giving acts")
}

// A fleeting status that could hear anything but taken is refused.
func (s *LeafWordsSuite) TestAFleetingStatusHearsOnlyTaken() {
	_, err := status.Decode("decoded", []byte(`{"fleeting": true, "effects": [{"on": ["turn_start"], "do": [{"kind": "heal", "amount": 1}]}]}`))
	s.EqualError(err, `effect 0 is on "turn_start", which a fleeting status never hears; it hears only "taken"`)

	_, err = status.Decode("decoded", []byte(`{"fleeting": true, "again": "stack", "effects": [{"on": ["taken"], "do": [{"kind": "heal", "amount": 1}]}]}`))
	s.Error(err, "a fleeting status is never given again, so it writes no again")
}

// Drunk holds until four of the holder's turns after coffee: the timer
// starts empty, coffee fills it, and each turn start counts it down.
func (s *LeafWordsSuite) TestDrunksCoffeeTimer() {
	held := status.Held{given(s.T(), s.game, "drunk", nil)}
	coffee := func() int { return held[0].Resources["coffee"].Have }

	for range 3 {
		_, held, _ = held.Hear(event(status.TurnStart, nil))
	}
	s.Equal([]string{"drunk"}, heldNames(held), "no coffee: drunk does not wear off")
	s.Equal(0, coffee())

	_, held, _ = held.Hear(event(status.Given, facts{status.FacetStatus: "coffee"}))
	s.Equal(4, coffee(), "coffee starts the timer")
	var gone []effects.Gone
	for range 3 {
		_, held, gone = held.Hear(event(status.TurnStart, nil))
		s.Empty(gone)
	}
	s.Equal(1, coffee())
	s.Equal(status.ModeDisadvantage, rollMode(asked(held, event(status.Save, nil))), "still drunk")
	_, held, gone = held.Hear(event(status.TurnStart, nil))
	s.Equal([]effects.Gone{{Status: "drunk", Why: effects.Emptied}}, gone, "the fourth turn sobers")
	s.Empty(held)
}

// Rage does not end at the end of the turn it was entered on; after that,
// a turn without an attack or damage ends it.
func (s *LeafWordsSuite) TestRageWithGrace() {
	var barbarian status.Held
	_, barbarian, _ = took(s.T(), barbarian, given(s.T(), s.game, "raging", nil))

	_, barbarian, gone := barbarian.Hear(event(status.TurnEnd, nil))
	s.Empty(gone, "the turn rage was entered on")

	_, barbarian, _ = barbarian.Hear(event(status.Attack, nil))
	_, barbarian, gone = barbarian.Hear(event(status.TurnEnd, nil))
	s.Empty(gone, "attacked this turn")

	_, barbarian, gone = barbarian.Hear(event(status.TurnEnd, nil))
	s.Equal([]effects.Gone{{Status: "raging", Why: effects.ByRule}}, gone, "a turn without attacking or being hurt")
	s.Empty(barbarian)
}

// Grace needs an unless: the leaf refuses it, through Decode.
func (s *LeafWordsSuite) TestGraceNeedsUnless() {
	_, err := status.Decode("decoded", []byte(`{"again": "replace", "ends": [{"name": "fades", "on": ["turn_end"], "grace": true}]}`))
	s.EqualError(err, `ending 0 has grace and no unless; grace puts off an unless ending once`)
}

// The new fields and once_per as a list come back through Encode and
// Decode; once_per still reads a single event.
func (s *LeafWordsSuite) TestTheNewFieldsRoundTrip() {
	st := status.Status{
		Title: "Sneak attack", Detail: "Once per turn, extra damage.", Again: effects.Ignore,
		Ends: []effects.Ending{{Name: "fades", On: []effects.Subject{status.TurnEnd}, Unless: []effects.Subject{status.Attack}, Grace: true}},
		Effects: []status.Effect{{
			Name: "sneak", On: []effects.Subject{status.Damage}, OncePer: []effects.Subject{status.TurnStart, status.OtherTurnStart},
			Do: []status.Do{status.Bonus{Dice: "1d6"}},
		}},
	}
	text, err := status.Encode(st)
	s.Require().NoError(err)
	back, err := status.Decode("sneak_attack", text)
	s.Require().NoError(err)
	st.Name = "sneak_attack" // Encode writes no name; Decode names what it reads
	s.Equal(st, back)

	fleeting := status.Status{Fleeting: true, Effects: []status.Effect{
		{On: []effects.Subject{effects.Taken}, Do: []status.Do{status.Heal{Amount: 3}}},
	}}
	text, err = status.Encode(fleeting)
	s.Require().NoError(err)
	back, err = status.Decode("tonic", text)
	s.Require().NoError(err)
	fleeting.Name = "tonic"
	s.Equal(fleeting, back)

	one := decoded(s.T(), `{"again": "stack", "effects": [{"name": "a", "once_per": "turn_start", "on": ["attack"]}]}`)
	s.Equal([]effects.Subject{status.TurnStart}, one.Effects[0].OncePer)
}

// Rows show a status by its title (in words made from its id when it has
// none: TestAnUntitledStatusIsNamedInWords).
func (s *LeafWordsSuite) TestRowsShowTheTitle() {
	held := status.Held{given(s.T(), s.game, "raging", nil)}
	attack := event(status.Damage, facts{status.FacetReach: status.Melee, status.FacetAbility: status.Str})
	s.Equal([]status.Row{{ID: "barbarian:raging#0:#0", Who: "barbarian", Status: "raging", Title: "Raging", State: effects.Applies, Does: "+2",
		To: "to the damage it deals", Takes: status.TakesNow, Why: "It uses Strength; It is a melee attack"}},
		rowsAt("barbarian", held, attack))
}

// An offer that costs one of its own ends_when_empty resources would end
// at the payment and never hear its yes: the check refuses it.
func (s *LeafWordsSuite) TestAnOfferCannotSpendWhatEndsIt() {
	g := siteGame(s.T(), `{
	  "inspired": {"again": "replace", "resources": {"die": {"max": 1, "start": 1}}, "ends_when_empty": ["die"], "effects": [
	    {"on": ["rolled"], "do": [{"kind": "offer", "to": "holder", "for": "bardic-inspiration", "label": "Bardic Inspiration", "says": "Use Bardic Inspiration?", "costs": {"inspired": {"die": 1}}}]},
	    {"on": ["choice"], "when": [{"for": ["bardic-inspiration"], "choice": ["yes"]}], "do": [{"kind": "bonus", "dice": "1d6"}]}
	  ]}
	}`)
	s.Equal([]string{`inspired: effect 0 offers "bardic-inspiration" for "die", which can empty it and end it before it hears the yes; drain "die" on the choice instead`},
		messages(g.Check()))
}
