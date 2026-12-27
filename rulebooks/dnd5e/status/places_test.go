// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// PlacesSuite is a place holding statuses (rpg-project#1932, option A):
// the veils a place's statuses take from sight and how far each observer
// sees through them, and the occupant events a place hears, proved with
// test-only statuses. Darkness, devil's sight and the burning floor are
// NOT rulebook content: they are written here, in the test, to prove the
// shape holds them. Darkvision and blindsight are the rulebook's senses,
// given here with 60 feet.
type PlacesSuite struct{ suite.Suite }

func TestPlacesSuite(t *testing.T) { suite.Run(t, new(PlacesSuite)) }

// sightStatus is a test-only status that answers Sight with dos.
func sightStatus(name string, dos ...status.Do) status.Status {
	return status.Status{Name: name, Again: effects.Replace,
		Effects: []status.Effect{{Name: name, On: []effects.Subject{status.Sight}, Do: dos}}}
}

// sightGame is the rulebook with the test-only sight statuses beside it:
// a Darkness's place and devil's sight, as the design's addendum writes
// them, and a status that takes noticing away.
func (s *PlacesSuite) sightGame() *status.Game {
	extra := []status.Status{
		sightStatus("darkness", status.Obscures{Veil: status.VeilMagicalDarkness}),
		sightStatus("devils_sight", status.SeesThrough{Veil: status.VeilMagicalDarkness, Feet: 120},
			status.SeesThrough{Veil: status.VeilDarkness, Feet: 120}),
		{Name: "unseeing", Again: effects.Replace, Effects: []status.Effect{{Name: "unseeing",
			On: []effects.Subject{status.Can}, Do: []status.Do{status.Cannot{What: []effects.Value{status.CanNotice}}}}}},
		sightStatus("dim_and_foggy", status.Obscures{Veil: status.VeilDarkness}, status.Obscures{Veil: status.VeilHeavy}),
	}
	g, err := status.NewGame(&status.GameInput{Rulebook: append(status.Rulebook(), extra...)})
	s.Require().NoError(err)
	s.Require().Empty(g.Check())
	return g
}

// holding is what one holder holds: the named statuses of g, each given
// with nothing but a sense, given with 60 feet.
func (s *PlacesSuite) holding(g *status.Game, ids ...string) status.Held {
	var held status.Held
	for _, id := range ids {
		var with map[string]any
		if id == status.DarkvisionID || id == status.BlindsightID {
			with = map[string]any{status.NumberFeet: 60}
		}
		held = append(held, given(s.T(), g, id, with))
	}
	return held
}

// The addendum's table: two places stand, D a Darkness and F a Fog Cloud,
// and three observers look at a goblin 8 cells (40 feet) away whose lane
// crosses D. The encounter never learns what darkvision is: it compares
// the lane's length with the answer.
func (s *PlacesSuite) TestThreeObserversSeeThroughTwoPlacesAsTheirSightSays() {
	g := s.sightGame()
	veils, err := status.ReadVeils(
		map[string]status.Held{
			"dwarf":   s.holding(g, "darkvision"),
			"warlock": s.holding(g, "devils_sight"),
			"armor":   s.holding(g, "blindsight"),
		},
		map[string]status.Held{"D": s.holding(g, "darkness"), "F": s.holding(g, status.FogCloudID)},
	)
	s.Require().NoError(err)
	s.Equal(map[string][]status.Veil{"D": {status.VeilMagicalDarkness}, "F": {status.VeilHeavy}}, veils.Veiled)
	s.Equal(map[string]map[string]int{
		"dwarf":   {"D": 0, "F": 0},   // darkvision's veil is darkness, not magical darkness
		"warlock": {"D": 120, "F": 0}, // devil's sight: 24 cells of D, nothing of fog
		"armor":   {"D": 60, "F": 60}, // blindsight: 12 cells of either
	}, veils.Feet)

	const lane = 40 // 8 cells
	for observer, seen := range map[string]bool{"dwarf": false, "warlock": true, "armor": true} {
		feet, veiled := veils.Through(observer, "D")
		s.True(veiled)
		s.Equal(seen, lane <= feet, observer)
	}
}

// Darkvision sees nothing of a Darkness spell, and nothing but perceiving
// without sight sees anything of a fog: both are data, not rules.
func (s *PlacesSuite) TestOnlyTheVeilsOwnCounterSeesThroughIt() {
	g := s.sightGame()
	veils, err := status.ReadVeils(
		map[string]status.Held{
			"darkvision": s.holding(g, "darkvision"), "devils_sight": s.holding(g, "devils_sight"),
			"nothing": nil, "both": s.holding(g, "darkvision", "blindsight"),
		},
		map[string]status.Held{"darkness": s.holding(g, "darkness"), "fog": s.holding(g, status.FogCloudID)},
	)
	s.Require().NoError(err)
	s.Equal(map[string]int{"darkness": 0, "fog": 0}, veils.Feet["darkvision"])
	s.Equal(map[string]int{"darkness": 120, "fog": 0}, veils.Feet["devils_sight"])
	s.Equal(map[string]int{"darkness": 0, "fog": 0}, veils.Feet["nothing"])
	s.Equal(map[string]int{"darkness": 60, "fog": 60}, veils.Feet["both"], "the most of any that counters")
}

// A place whose statuses obscure nothing (a burning floor) is not veiled
// and blocks no sight; an observer the answer never named sees nothing
// through a veiled place; a place with two veils is seen through only as
// far as both are countered.
func (s *PlacesSuite) TestWhatIsNotVeiledAndWhatIsNotAsked() {
	g := s.sightGame()
	veils, err := status.ReadVeils(
		map[string]status.Held{"warlock": s.holding(g, "devils_sight"), "armor": s.holding(g, "blindsight")},
		map[string]status.Held{"floor": s.holding(g, "dodging"), "empty": nil, "mixed": s.holding(g, "dim_and_foggy")},
	)
	s.Require().NoError(err)
	_, veiled := veils.Through("warlock", "floor")
	s.False(veiled, "a place that obscures nothing")
	_, veiled = veils.Through("warlock", "empty")
	s.False(veiled)

	s.Equal([]status.Veil{status.VeilDarkness, status.VeilHeavy}, veils.Veiled["mixed"])
	feet, veiled := veils.Through("warlock", "mixed")
	s.True(veiled)
	s.Equal(0, feet, "devil's sight counters the dark but not the fog")
	feet, _ = veils.Through("armor", "mixed")
	s.Equal(60, feet)
	feet, veiled = veils.Through("stranger", "mixed")
	s.True(veiled)
	s.Equal(0, feet, "an observer never asked sees nothing through it")
}

// A blinded creature (it cannot see) perceives only as far as it does
// without sight: blindsight's feet, or nothing. One that cannot notice at
// all (asleep, unconscious) perceives nothing, blindsight or not.
func (s *PlacesSuite) TestABlindedHolderOfBlindsightPerceivesWithinItsRange() {
	g := s.sightGame()
	for name, tc := range map[string]struct {
		held []string
		want int
	}{
		"sighted":                  {nil, 120},
		"sighted with blindsight":  {[]string{"blindsight"}, 120},
		"blinded":                  {[]string{"blinded"}, 0},
		"blinded with blindsight":  {[]string{"blinded", "blindsight"}, 60},
		"blinded with darkvision":  {[]string{"blinded", "darkvision"}, 0},
		"unseeing":                 {[]string{"unseeing"}, 0},
		"unseeing with blindsight": {[]string{"unseeing", "blindsight"}, 0},
		"unseeing and blinded":     {[]string{"unseeing", "blinded", "blindsight"}, 0},
	} {
		read, err := status.ReadSheet(s.holding(g, tc.held...), status.SheetFacts{})
		s.Require().NoError(err, name)
		s.Equal(tc.want, read.SightFeet(120), name)
	}
}

// Fog Cloud is a rulebook status a place holds: heavily obscured, and no
// ending of its own (its caster's keepers end it through the link).
func (s *PlacesSuite) TestFogCloudIsTheRulebooksPlaceStatus() {
	g := status.RulebookGame()
	fog := given(s.T(), g, status.FogCloudID, map[string]any{status.LinkHole: "fog#1"})
	s.Empty(fog.Ends)
	s.Equal(effects.Replace, fog.Again)
	dos := asked(status.Held{fog}, event(status.Sight, nil))
	s.Equal([]status.Do{status.Obscures{Veil: status.VeilHeavy}}, dos)
}

// The two kinds read and write as data, and what they cannot say is
// refused when read: a place never obscures "any", feet are never below
// zero, a veil is one of the four, and both answer only sight.
func (s *PlacesSuite) TestTheKindsAreData() {
	st := decoded(s.T(), `{"again": "replace", "effects": [{"on": ["sight"], "do": [
		{"kind": "obscures", "veil": "magical_darkness"}, {"kind": "sees_through", "veil": "any", "feet": 30}]}]}`)
	s.Equal([]status.Do{status.Obscures{Veil: status.VeilMagicalDarkness}, status.SeesThrough{Veil: status.VeilAny, Feet: 30}},
		st.Effects[0].Do)
	text, err := status.Encode(st)
	s.Require().NoError(err)
	back, err := status.Decode("decoded", text)
	s.Require().NoError(err)
	s.Equal(st, back)

	for name, bad := range map[string]string{
		"obscures any":   `{"kind": "obscures", "veil": "any"}`,
		"unknown veil":   `{"kind": "sees_through", "veil": "murk", "feet": 5}`,
		"negative feet":  `{"kind": "sees_through", "veil": "any", "feet": -5}`,
		"obscures fails": `{"kind": "obscures", "veil": "heavy", "unknown": 1}`,
	} {
		_, err := status.Decode("decoded", []byte(`{"again": "replace", "effects": [{"on": ["sight"], "do": [`+bad+`]}]}`))
		s.Error(err, name)
	}

	g := siteGame(s.T(), `{
	  "misplaced": {"again": "replace", "effects": [{"on": ["turn_start"], "do": [{"kind": "obscures", "veil": "heavy"}]}]},
	  "a_step":    {"again": "replace", "effects": [{"on": ["sight"], "do": [{"kind": "heal", "amount": 1}]}]}
	}`)
	s.Equal([]string{
		`a_step: effect 0: a heal is a step, and "sight" is a question that carries out none`,
		`misplaced: effect 0: a obscures answers only "sight", not "turn_start"`,
	}, messages(g.Check()))
}

// burningFloor is the addendum's burning floor (A3), written as a site's
// statuses (it is not 5e and ships nowhere): the place's status hears its
// occupants and gives each a scorched marker, once a turn (again refused),
// which asks a Dexterity save and deals the dice, half on a pass. The
// floor burns for its own count of rounds, and goes out when doused.
const burningFloor = `{
  "burning_floor": {"title": "Burning floor", "again": "replace",
    "ends": [{"on": ["lapsed"], "when": [{"count": ["burns"]}], "why": "expired"}, {"on": ["doused"]}],
    "effects": [
      {"name": "enter", "on": ["entered"], "do": [{"kind": "apply", "status": "scorched", "to": "occupant", "with": {"dice": "$dice", "dc": "$dc"}, "link": "$link"}]},
      {"name": "stay", "on": ["occupant_turn_start"], "do": [{"kind": "apply", "status": "scorched", "to": "occupant", "with": {"dice": "$dice", "dc": "$dc"}, "link": "$link"}]},
      {"name": "burns", "on": ["taken"], "do": [{"kind": "count", "name": "burns", "rounds_from": "rounds"}]}
    ]},
  "scorched": {"title": "Scorched", "again": "ignore",
    "ends": [{"on": ["turn_end"]}, {"on": ["other_turn_end"]}, {"on": ["fight_end"]}, {"on": ["run_end"]}],
    "effects": [
      {"name": "save", "on": ["taken"], "do": [{"kind": "save", "to": "holder", "ability": "dex", "dc": "$dc", "for": "scorch"}]},
      {"name": "burn", "on": ["save_result"], "when": [{"save": ["failed"], "for": ["scorch"]}], "do": [{"kind": "damage", "dice": "$dice", "type": "fire", "to": "holder"}]},
      {"name": "singe", "on": ["save_result"], "when": [{"save": ["passed"], "for": ["scorch"]}], "do": [{"kind": "damage", "dice": "$dice", "half": true, "type": "fire", "to": "holder"}]}
    ]}
}`

// The burning floor checks whole beside the rulebook, and its place and
// its marker do what the addendum says, event by event: what a courier
// carries is the dos, so this is the shape proved; the courier's carrying
// of them is resolution's test.
func (s *PlacesSuite) TestABurningFloorIsAPlaceStatusAndAMarker() {
	var site map[string]json.RawMessage
	s.Require().NoError(json.Unmarshal([]byte(burningFloor), &site))
	g, err := status.RulebookGame().WithShapes(site)
	s.Require().NoError(err)
	s.Require().Empty(g.Check())

	floor := given(s.T(), g, "burning_floor", map[string]any{"dice": "2d6", "dc": 13, "rounds": 3, status.LinkHole: "fireball#1",
		status.FromHole: status.OriginOfRef(&core.Ref{Module: "dnd5e", Type: "spells", ID: "fireball"}).String()})
	dos, place, _ := took(s.T(), status.Held{}, floor)
	s.Equal([]status.Do{status.Count{Name: "burns", RoundsFrom: "rounds"}}, dos, "it counts its own rounds")

	marker := status.Apply{Status: "scorched", To: status.PartOccupant, With: map[string]any{"dice": "2d6", "dc": float64(13)}, Link: "fireball#1"}
	for _, subject := range []effects.Subject{status.Entered, status.OccupantTurnStart} {
		dos, _ = place.Fire(event(subject, facts{status.FacetForced: status.No}))
		s.Require().Len(dos, 1, subject)
		apply, ok := dos[0].(status.Apply)
		s.Require().True(ok, subject)
		s.Equal(marker.Status, apply.Status, subject)
		s.Equal(marker.To, apply.To, subject)
		s.Equal(marker.Link, apply.Link, subject)
		s.EqualValues(13, apply.With["dc"], subject)
		s.Equal("2d6", apply.With["dice"], subject)
	}
	s.Empty(asked(place, event(status.Left, nil)), "leaving does nothing")

	// The occupant takes the marker: a Dexterity save, then the dice on a
	// failure or half of them on a pass.
	scorched := given(s.T(), g, "scorched", map[string]any{"dice": "2d6", "dc": 13, status.LinkHole: "fireball#1",
		status.FromHole: status.OriginOfPlace("fireball#1").String()})
	dos, occupant, _ := took(s.T(), status.Held{}, scorched)
	s.Equal([]status.Do{status.AskSave{To: "holder", Ability: status.Dex, DC: 13, For: "scorch"}}, dos)
	failed := asked(occupant, event(status.SaveResult, facts{status.FacetFor: "scorch", status.FacetSave: status.Failed}))
	s.Equal([]status.Do{status.DealDamage{Dice: "2d6", Type: status.Fire, To: "holder"}}, failed)
	passed := asked(occupant, event(status.SaveResult, facts{status.FacetFor: "scorch", status.FacetSave: status.Passed}))
	s.Equal([]status.Do{status.DealDamage{Dice: "2d6", Half: true, Type: status.Fire, To: "holder"}}, passed)

	// Once a turn: a second marker while the first is held is a silent
	// no-op, and the turn's end lets the next one in.
	dos, again, _ := took(s.T(), occupant, scorched)
	s.Empty(dos, "stepping in again this turn asks nothing")
	s.Len(again, 1)
	_, after, gone := occupant.Hear(event(status.TurnEnd, nil))
	s.Empty(after)
	s.Len(gone, 1)
	again2, err := g.AgainOf("scorched")
	s.Require().NoError(err)
	s.Equal(effects.Ignore, again2)

	// The floor goes out when its count lapses or it is doused.
	for name, e := range map[string]effects.Event{
		"lapsed": event(status.Lapsed, facts{status.FacetCount: "burns"}),
		"doused": event(status.Doused, nil),
	} {
		_, after, gone := place.Hear(e)
		s.Empty(after, name)
		s.Len(gone, 1, name)
	}
}
