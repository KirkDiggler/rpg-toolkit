// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"encoding/json"
	"maps"
	"slices"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// places_authored_test.go: an author places fire in a room (the areas
// proposal's addendum 2). The burning floor is compiled from the root's
// author words (held back until session's check lands, so compiled with
// AllowUnreleased as the root's own tests do), set in a place no cast
// opened, under no link, and played through the occupant doors: stepping
// in, a turn's start, and a round of the world outside a fight.

// authoredFloor is a burning floor in an author's words: whoever steps
// in or starts a turn in it (or, outside a fight, stands in it at a world
// round) makes a Dexterity save against 13 and takes 2d6 fire, half on a
// success.
const authoredFloor = `{"name":"Burning floor",
 "occupants":{"on":["entered","turn starts"],"damage":{"dice":"2d6","type":"fire"},
   "save":{"ability":"dexterity","dc":13,"success":"half"}},
 "maintenance":[{"ends_on":"doused"}]}`

// The authored floor's status, the marker it gives whoever is in it, and
// the place an author put it in.
const (
	authoredFloorID = "burning-floor"
	pitID           = "pit"
)

// touchedID is the marker the authored floor gives its occupant.
var touchedID = authoredFloorID + status.TouchedSuffix

// authoredGame is site's game with the authored floor compiled beside it.
func (s *PlacesTestSuite) authoredGame(site string) *status.Game {
	var shapes map[string]json.RawMessage
	s.Require().NoError(json.Unmarshal([]byte(site), &shapes))
	out, err := status.CompileStatus(&status.CompileInput{ID: authoredFloorID, Status: json.RawMessage(authoredFloor), AllowUnreleased: true})
	s.Require().NoError(err)
	s.Require().Contains(out.Statuses, touchedID, "occupants writes the marker beside the floor")
	maps.Copy(shapes, out.Statuses)
	game, err := shapesGame(shapes, nil)
	s.Require().NoError(err)
	s.Require().Empty(game.Check())
	return game
}

// pit is the place an author put the burning floor in, centred on the
// floor's centre and five feet across each way, holding the floor under
// no link as the courier gives a place its status (the place its giver
// and its origin), and its area.
func (s *PlacesTestSuite) pit() ([]Place, encounter.SightAreaData) {
	return []Place{{ID: pitID, Statuses: []status.Data{{ID: authoredFloorID, With: map[string]any{
			status.FromHole: status.OriginOfPlace(pitID).String(), status.GiverHole: pitID,
		}}}}},
		circleArea(encounter.SightAreaInput{
			ID: pitID, SourceID: pitID, Name: "Burning floor", Center: floorCentre, RadiusFeet: 5,
		})
}

// worldRound is a round of the world passing outside a fight, the
// round's lapses heard first, the fighters in turns.
func (s *PlacesTestSuite) worldRound(roller dice.Roller, turns map[string]int, lapses ...Lapse) Machine {
	machine, err := NewBoundary(&BoundaryInput{WorldRound: true, Lapses: lapses, CombatTurns: turns, Roller: roller})
	s.Require().NoError(err)
	return machine
}

// touchedLapse is the hero's marker's one-round count running out.
var touchedLapse = Lapse{Member: heroID, ApplicationID: pitID, CountName: "touched"}

// TestAnAuthoredPlaceBurnsAsItselfWhenSteppedIn: the hero, holding
// rebuke, steps into the pit and fails the save (a 2): she takes the 2d6
// (3 and 4). The marker she is given records the place as its origin
// and its giver, under the place's id as its link (the floor has none),
// and asks the host for its one round outside a fight. The damage and
// its save name the pit, which is no attacker: her rebuke marks no one,
// and no creature is credited.
func (s *PlacesTestSuite) TestAnAuthoredPlaceBurnsAsItselfWhenSteppedIn() {
	s.game = s.authoredGame(rebukeSite)
	places, area := s.pit()
	before := s.member(heroID).Character.HitPoints
	roller := &facesRoller{faces: []int{2, 3, 4}}
	out, err := s.run(s.step(outside, onTheEdge, roller, nil), roller, s.placesWorld(outside, area), places,
		s.party([]status.Data{{ID: "rebuke"}}, nil, nil)...)
	s.Require().NoError(err)
	s.Empty(roller.faces, "the save and the dice are rolled")
	s.Equal(before-7, s.hp(out, before))

	marker, held := status.Find(statusesOf(out, heroID), touchedID)
	s.Require().True(held, "she holds the marker")
	s.Equal(pitID, marker.Link, "under the place's id: the floor has no link")
	s.Equal(pitID, marker.With[status.GiverHole], "the place gave it")
	s.Equal(status.OriginOfPlace(pitID), recordedOrigin(s, statusesOf(out, heroID), touchedID))
	s.Contains(out.StatusRoundCountChanges, StatusRoundCountChange{
		Member: heroID, ApplicationID: pitID, CountName: "touched", Rounds: 1, OutsideFight: true,
	}, "its one round outside a fight is countable by holder, link and name")

	damage, save := s.dealtBy(out)
	s.Equal(pitID, damage, "nothing made the pit: it deals as itself")
	s.Equal(pitID, save)
	s.NotContains(placeHolds(out, pitID), "rebuked", "the pit deals as itself, but is no attacker")
	for _, id := range []string{heroID, allyID, courierClericID} {
		s.NotContains(links(statusesOf(out, id)), "rebuked", "%s is credited with nothing", id)
	}
}

// TestAnAuthoredPlaceBurnsAtATurnStart: the hero starts her turn in the
// pit, passes (a 20) and takes half the 2d6 (7, so 3), dealt by the pit.
func (s *PlacesTestSuite) TestAnAuthoredPlaceBurnsAtATurnStart() {
	s.game = s.authoredGame(placesSite)
	places, area := s.pit()
	before := s.member(heroID).Character.HitPoints
	roller := &facesRoller{faces: []int{20, 3, 4}}
	out, err := s.run(s.turnStart(roller), roller, s.placesWorld(floorCentre, area), places, s.party(nil, nil, nil)...)
	s.Require().NoError(err)
	s.Empty(roller.faces)
	s.Equal(before-3, s.hp(out, before))
	s.Require().Len(out.Acts, 1, "the floor's scorch deals once")
	s.Require().NotNil(out.Acts[0].Damage)
	s.Require().NotEmpty(out.Acts[0].Damage.Calculation.Components)
	s.Equal(pitID, out.Acts[0].Damage.Calculation.Components[0].Source.SourceID, "dealt by the pit")
}

// TestAWorldRoundBurnsWhoeverIsInsideOnceARound: outside a fight, a round
// of the world burns the hero standing in the pit (a 2: 3 and 4) and not
// the ally across the room. A second round while her marker's count still
// runs burns nothing; the round whose lapse ends it burns her again,
// because the lapse is heard before the place hears the round.
func (s *PlacesTestSuite) TestAWorldRoundBurnsWhoeverIsInsideOnceARound() {
	s.game = s.authoredGame(placesSite)
	places, area := s.pit()
	world := s.placesWorld(floorCentre, area)
	before := s.member(heroID).Character.HitPoints
	allyBefore := s.member(allyID).Character.HitPoints

	roller := &facesRoller{faces: []int{2, 3, 4}}
	first, err := s.run(s.worldRound(roller, nil), roller, world, places, s.party(nil, nil, nil)...)
	s.Require().NoError(err)
	s.Empty(roller.faces, "the round asks her save and rolls the dice")
	s.Equal(before-7, s.hp(first, before))
	s.Nil(statusesOf(first, allyID), "the ally across the room is not touched")
	s.Equal(allyBefore, s.member(allyID).Character.HitPoints)
	s.Contains(first.StatusRoundCountChanges, StatusRoundCountChange{
		Member: heroID, ApplicationID: pitID, CountName: "touched", Rounds: 1, OutsideFight: true,
	})

	held := statusesOf(first, heroID)
	none := &facesRoller{}
	second, err := s.run(s.worldRound(none, nil), none, world, places, s.party(held, nil, nil)...)
	s.Require().NoError(err)
	s.Equal(before, s.hp(second, before), "her marker still held, the round burns nothing")

	again := &facesRoller{faces: []int{2, 3, 4}}
	third, err := s.run(s.worldRound(again, nil, touchedLapse), again, world, places, s.party(held, nil, nil)...)
	s.Require().NoError(err)
	s.Empty(again.faces, "the lapse ends the marker first, so the round burns again")
	s.Equal(before-7, s.hp(third, before), "each scene starts her whole: the third round's 7")
	_, stillHeld := status.Find(statusesOf(third, heroID), touchedID)
	s.True(stillHeld, "and she holds a fresh one")
}

// TestAWorldRoundTouchesNoFighter: a creature on a fight's clock is not
// touched by a world round; its turn's start is what burns it.
func (s *PlacesTestSuite) TestAWorldRoundTouchesNoFighter() {
	s.game = s.authoredGame(placesSite)
	places, area := s.pit()
	none := &facesRoller{}
	out, err := s.run(s.worldRound(none, map[string]int{heroID: 1}), none, s.placesWorld(floorCentre, area), places,
		s.party(nil, nil, nil)...)
	s.Require().NoError(err)
	s.Nil(statusesOf(out, heroID), "a fighter in the pit is not touched by the world's round")
}

// TestAWorldRoundsOfferIsPassedOver: the hero in the pit holds
// Resistance, whose die is offered on the floor's save. A world round
// cannot pause: the offer is passed over and told, the save stands as
// rolled (a 2, failed) and she takes the dice.
func (s *PlacesTestSuite) TestAWorldRoundsOfferIsPassedOver() {
	s.game = s.authoredGame(placesSite)
	places, area := s.pit()
	before := s.member(heroID).Character.HitPoints
	roller := &facesRoller{faces: []int{2, 3, 4}}
	out, err := s.run(s.worldRound(roller, nil), roller, s.placesWorld(floorCentre, area), places,
		s.party([]status.Data{{ID: "resistance"}}, nil, nil)...)
	s.Require().NoError(err)
	s.Nil(out.Posed, "a world round never pauses")
	s.Require().Len(out.Passed, 1)
	s.Equal(heroID, out.Passed[0].Holder)
	s.Equal("resistance", out.Passed[0].Status)
	s.Equal(PassedCannotPause, out.Passed[0].Why)
	s.Equal(before-7, s.hp(out, before), "the save failed as rolled")
	s.Contains(links(statusesOf(out, heroID)), "resistance", "the die is not spent")
}

// TestAWorldRoundAloneIsABoundary: a world round with nothing crossed and
// nothing lapsed is a boundary; one with none of the three is still
// refused.
func (s *PlacesTestSuite) TestAWorldRoundAloneIsABoundary() {
	_, err := NewBoundary(&BoundaryInput{WorldRound: true})
	s.Require().NoError(err)
	_, err = NewBoundary(&BoundaryInput{})
	s.Require().ErrorIs(err, ErrBadBoundary)
}

// input is the places' call over cast in world, places standing, with no
// machine: a door that makes its own (a giving, a closing) is handed it.
func (s *PlacesTestSuite) input(world encounter.EncounterData, places []Place, cast ...Participant) *Input {
	return &Input{World: world, Participants: cast, Places: places, Game: s.game,
		Capabilities: encounter.Capabilities{
			Initiative: orderAsGiven{}, Driver: passDriver{}, Participation: everyoneParticipates{},
			Sight: everyoneSeesTheWholeMap{}, Equipment: noHandsAreObserved{}, HeldStatuses: noHandsAreObserved{},
			Sheets: noSheetsAsked{}, Roller: dice.NewRoller(), Actors: Actors,
		}}
}

// pitLink is the link the host opens the pit's floor under.
const pitLink = "place:" + pitID

// opening is the pit's floor given to the pit standing in places, as the
// host opens an author's place: the pit its giver and its origin.
func (s *PlacesTestSuite) opening(world encounter.EncounterData, places []Place) (*GiveStatusOutput, error) {
	return GiveStatus(s.ctx, &GiveStatusInput{Interaction: s.input(world, places, s.party(nil, nil, nil)...),
		Member: pitID, StatusID: authoredFloorID, ApplicationID: pitLink, SourceID: pitID, From: status.OriginOfPlace(pitID)})
}

// TestAnAuthoredPlaceIsOpenedThroughAGiving: the host opens the pit by
// giving it the floor: the place holds it under the opening's link, its
// origin and giver the pit, with nothing to hand in. Opened again (a row
// that opens an open place), the place already holds it: the giving is
// answered AlreadyHeld, nothing is given or told, and the place is not
// handed back. A status that is not a place's is refused to a place.
func (s *PlacesTestSuite) TestAnAuthoredPlaceIsOpenedThroughAGiving() {
	s.game = s.authoredGame(placesSite)
	_, area := s.pit()
	world := s.placesWorld(outside, area)
	empty := []Place{{ID: pitID}}
	out, err := s.opening(world, empty)
	s.Require().NoError(err)
	s.False(out.AlreadyHeld)
	s.Empty(out.Resolved.ReachDropped)
	held := placeHolds(out.Resolved, pitID)
	s.Equal(map[string]string{authoredFloorID: pitLink}, held, "the pit holds the floor under the opening's link")
	floor, ok := status.Find(out.Resolved.DirtyPlaces[0].Statuses, authoredFloorID)
	s.Require().True(ok)
	s.Equal(pitID, floor.With[status.GiverHole])
	s.Equal(status.OriginOfPlace(pitID), recordedOrigin(s, out.Resolved.DirtyPlaces[0].Statuses, authoredFloorID))

	again, err := s.opening(world, placesAfter(empty, out.Resolved))
	s.Require().NoError(err)
	s.True(again.AlreadyHeld, "an open place is answered as holding it")
	s.False(again.StartedOver)
	s.Empty(again.Effects, "nothing is given or told")
	s.Empty(again.Resolved.DirtyPlaces, "the place is not handed back")

	_, err = GiveStatus(s.ctx, &GiveStatusInput{Interaction: s.input(world, empty, s.party(nil, nil, nil)...),
		Member: pitID, StatusID: "marker", ApplicationID: "m-1", SourceID: pitID, From: status.OriginOfPlace(pitID)})
	s.Require().ErrorIs(err, ErrBadAction)
	s.ErrorContains(err, "is not a place's")
}

// TestClosingAnAuthoredPlaceEndsItsStatusAndLeavesTheMarker: the hero
// stepped into the open pit and holds its marker; the host closes the
// pit. The floor ends with ReasonClosed, told on PlacesEnded, and the pit
// is handed back empty. The hero's marker is untouched (it does not end
// on its link's end): she keeps it until her turn ends, and it hurts only
// as it is taken, so she takes nothing more. Its giver is the pit, which
// is no one to tell: the call that ends it needs no pit handed in.
// Closing the closed pit ends nothing, and a member is never closed.
func (s *PlacesTestSuite) TestClosingAnAuthoredPlaceEndsItsStatusAndLeavesTheMarker() {
	s.game = s.authoredGame(placesSite)
	_, area := s.pit()
	opened, err := s.opening(s.placesWorld(outside, area), []Place{{ID: pitID}})
	s.Require().NoError(err)
	places := placesAfter([]Place{{ID: pitID}}, opened.Resolved)
	roller := &facesRoller{faces: []int{2, 3, 4}}
	stepped, err := s.run(s.step(outside, onTheEdge, roller, nil), roller, s.placesWorld(outside, area), places, s.party(nil, nil, nil)...)
	s.Require().NoError(err)
	hero := statusesOf(stepped, heroID)
	marker, ok := status.Find(hero, touchedID)
	s.Require().True(ok)
	s.Equal(pitLink, marker.Link, "the marker is under the floor's link")

	world := s.placesWorld(onTheEdge, area)
	at := status.Address{Holder: pitID, Status: authoredFloorID, Link: pitLink}
	closed, err := ClosePlace(s.ctx, &ClosePlaceInput{Interaction: s.input(world, places, s.party(hero, nil, nil)...), Address: at, Why: PlaceClosedByRow})
	s.Require().NoError(err)
	s.True(closed.Closed)
	s.Equal([]Place{{ID: pitID}}, closed.Resolved.DirtyPlaces, "handed back empty")
	s.Equal([]PlaceEnded{{Place: pitID, Status: status.RefOf(authoredFloorID).String(), Link: pitLink, Name: "Burning floor",
		Reason: string(ReasonClosed), Description: "its place was closed"}}, closed.Resolved.PlacesEnded, "closed, in words")
	s.Nil(statusesOf(closed.Resolved, heroID), "the hero's marker is untouched by the closing")

	ended, err := s.run(s.turnEnd(), dice.NewRoller(), world, nil, s.party(hero, nil, nil)...)
	s.Require().NoError(err, "the pit is no one to tell: its marker ends with the pit not handed in")
	_, still := status.Find(statusesOf(ended, heroID), touchedID)
	s.False(still, "her turn's end ends the marker")
	s.Empty(ended.ReachDropped)

	again, err := ClosePlace(s.ctx, &ClosePlaceInput{Interaction: s.input(world, []Place{{ID: pitID}}, s.party(hero, nil, nil)...), Address: at, Why: PlaceClosedByRow})
	s.Require().NoError(err)
	s.False(again.Closed, "a closed place closes nothing")
	s.Empty(again.Resolved.PlacesEnded)

	_, err = ClosePlace(s.ctx, &ClosePlaceInput{Interaction: s.input(world, places, s.party(hero, nil, nil)...),
		Address: status.Address{Holder: heroID, Status: touchedID, Link: pitLink}, Why: PlaceClosedByRow})
	s.Require().ErrorIs(err, ErrBadParticipant)
	s.ErrorContains(err, heroID)
}

// TestTwoPitsOfOneStatusBurnOnceATurn answers what the shape gives, not
// what it should: two authored pits holding the same floor overlap where
// the hero stands. Stepping into both burns her once, and so does a turn
// started in both: the first pit's marker is held, and the second's
// giving of the same marker (again ignore, held whatever its link) gives
// nothing.
func (s *PlacesTestSuite) TestTwoPitsOfOneStatusBurnOnceATurn() {
	s.game = s.authoredGame(placesSite)
	places, area := s.pit()
	second := Place{ID: "pit-2", Statuses: []status.Data{{ID: authoredFloorID, With: map[string]any{
		status.FromHole: status.OriginOfPlace("pit-2").String(), status.GiverHole: "pit-2"}}}}
	secondArea := area
	secondArea.ID, secondArea.SourceID = "pit-2", "pit-2"
	both := append(places, second)
	before := s.member(heroID).Character.HitPoints

	roller := &facesRoller{faces: []int{2, 3, 4, 2, 3, 4}}
	out, err := s.run(s.step(outside, onTheEdge, roller, nil), roller, s.placesWorld(outside, area, secondArea), both, s.party(nil, nil, nil)...)
	s.Require().NoError(err)
	s.Equal([]int{2, 3, 4}, roller.faces, "one save and one 2d6")
	s.Equal(before-7, s.hp(out, before), "stepping into both burns once")
	s.Equal(map[string]string{touchedID: pitID}, links(statusesOf(out, heroID)), "the first pit's marker alone")

	roller = &facesRoller{faces: []int{2, 3, 4, 2, 3, 4}}
	out, err = s.run(s.turnStart(roller), roller, s.placesWorld(floorCentre, area, secondArea), both, s.party(nil, nil, nil)...)
	s.Require().NoError(err)
	s.Equal(before-7, s.hp(out, before), "a turn started in both burns once")
}

// retortSite is the places' site beside retort, an author's reaction that
// answers whoever hurt its holder: offered on hurt for the holder's
// reaction, taken it deals 2d10 fire to the attacker.
var retortSite = strings.TrimSuffix(strings.TrimSpace(placesSite), "}") + `,
  "retort": {"again": "ignore", "effects": [
    {"name": "offered", "on": ["hurt"], "do": [{"kind": "offer", "to": "holder", "for": "retort", "label": "Retort",
      "says": "Burn whoever hurt you.", "costs": {"turn": {"reaction": 1}}}]},
    {"name": "answered", "on": ["choice"], "when": [{"for": ["retort"], "choice": ["yes"]}],
      "do": [{"kind": "damage", "dice": "2d10", "type": "fire", "to": "attacker"}]}]}
}`

// TestAReactionAnsweringThePitsFireIsNotOffered: a hero burned by the
// pit, who holds a reaction that answers whoever hurt her, is never
// offered one that cannot land:
//
//   - Wrath of the Storm, the rulebook's one such reaction, answers a hit
//     by an attack roll: the fire offers nothing and spends no use.
//   - An author's retort, outside a fight, is not offered: there is no
//     reaction to price it with.
//   - In a fight, on the pit's damage at her turn's start, the retort is
//     not offered either: nobody made the pit, so the hurt has no
//     attacker for it to burn. It is passed over ([PassedNoOneToAnswer]),
//     nothing is paid, and a chooser who takes every offer takes nothing:
//     the call does not fail.
func (s *PlacesTestSuite) TestAReactionAnsweringThePitsFireIsNotOffered() {
	s.game = s.authoredGame(retortSite)
	places, area := s.pit()

	wrath := status.Data{ID: "wrath_of_the_storm", With: map[string]any{"save_dc": 13}}
	roller := &facesRoller{faces: []int{2, 3, 4}}
	party := s.party([]status.Data{wrath}, nil, nil)
	party[0] = pooled(party[0], stormUses, 1)
	out, err := s.run(s.step(outside, onTheEdge, roller, nil), roller, s.placesWorld(outside, area), places, party...)
	s.Require().NoError(err)
	s.Nil(out.Posed, "Wrath is not offered by the fire")
	_, ok := status.Find(statusesOf(out, heroID), "wrath_of_the_storm")
	s.Require().True(ok)
	s.Equal(1, poolLeft(out, heroID, stormUses), "no use is spent")

	retort := []status.Data{{ID: "retort"}}
	roller = &facesRoller{faces: []int{2, 3, 4}}
	out, err = s.run(s.step(outside, onTheEdge, roller, nil), roller, s.placesWorld(outside, area), places, s.party(retort, nil, nil)...)
	s.Require().NoError(err)
	s.Nil(out.Posed, "outside a fight the retort is not offered")

	for _, chooser := range []StatusChooser{nil, takeEveryOffer{}} {
		roller := &facesRoller{faces: []int{2, 3, 4}}
		m, err := NewBoundary(&BoundaryInput{Crossed: []encounter.Boundary{turn(encounter.TurnStarted, heroID)},
			CombatTurns: map[string]int{heroID: 1}, Roller: roller, Chooser: chooser})
		s.Require().NoError(err)
		out, err := s.run(m, roller, s.placesWorld(floorCentre, area), places, s.party(retort, nil, nil)...)
		s.Require().NoError(err, "taking every offer takes nothing that cannot land")
		s.Empty(roller.faces, "the save and the fire are rolled, and no retort")
		s.Nil(out.Posed, "in a fight the retort is not offered on the pit's damage")
		s.Equal([]PassedReason{PassedNoOneToAnswer}, passedWhy(out), "it is passed over: the hurt has no attacker")
		s.NotContains(placeHolds(out, pitID), "rebuked")
	}
}

// TestAReactionAnsweringACastFloorsFireAimsAtTheCaster: a floor the
// cleric's cast opened names her as its maker, so on its damage at the
// hero's turn's start, in a fight, the hero's retort is offered and,
// taken, burns the cleric (ruled: a made place's damage has its maker as
// attacker). Her concentration save is told with the retort's damage act,
// as any status's damage tells the concentration it tested: a check when
// she makes it; a break when she fails, her fog's scorch on the hero
// under it as what came off, and the fog's place ended. The scorch's own
// save is on the boundary's Saved.
func (s *PlacesTestSuite) TestAReactionAnsweringACastFloorsFireAimsAtTheCaster() {
	s.game = s.gameOf(retortSite)
	places, areas, cleric := s.castFloor()
	before := s.member(courierClericID).Character.HitPoints
	for _, concentration := range []int{20, 1} {
		party := s.party([]status.Data{{ID: "retort"}}, nil, cleric)
		roller := &facesRoller{faces: []int{2, 3, 4, 5, 6, concentration}}
		m, err := NewBoundary(&BoundaryInput{Crossed: []encounter.Boundary{turn(encounter.TurnStarted, heroID)},
			CombatTurns: map[string]int{heroID: 1, courierClericID: 2}, Roller: roller, Chooser: takeEveryOffer{}})
		s.Require().NoError(err)
		out, err := s.run(m, roller, s.placesWorld(intoTheFog, areas...), places, party...)
		s.Require().NoError(err)
		s.Empty(roller.faces, "the save, the fire, the retort's 2d10 and the caster's concentration save are rolled")
		s.Empty(passedWhy(out))
		after, ok := dirtyHP(out, courierClericID)
		s.Require().True(ok, "the caster is hurt")
		s.Equal(before-11, after, "the retort's 5+6 fire lands on the caster")

		boundary, ok := out.Outcome.(BoundaryOutcome)
		s.Require().True(ok)
		s.Require().Len(boundary.Saved, 1, "the scorch's save is the boundary's")
		s.Equal(encounter.MemberID(heroID), boundary.Saved[0].Save.Saver)
		s.Empty(out.ConcentrationChecks, "told with the act, not on the output too")
		s.Empty(out.ConcentrationBreaks, "told with the act, not on the output too")
		var retort *StatusAct
		for i := range out.Acts {
			if out.Acts[i].Status == "retort" && out.Acts[i].Damage != nil {
				retort = &out.Acts[i]
			}
		}
		s.Require().NotNil(retort, "the retort's damage is an act")
		s.Equal(encounter.MemberID(courierClericID), retort.Damage.Target)

		if concentration == 20 {
			s.Contains(links(statusesOf(out, courierClericID)), status.ConcentratingID, "her save made, she keeps her fog")
			s.Require().Len(retort.ConcentrationChecks, 1, "the check rides the retort's damage")
			s.Equal(encounter.MemberID(courierClericID), retort.ConcentrationChecks[0].Save.Saver)
			s.Empty(retort.ConcentrationBreaks)
			s.Empty(out.PlacesEnded)
			continue
		}
		s.NotContains(links(statusesOf(out, courierClericID)), status.ConcentratingID, "her save failed, her fog goes")
		s.Empty(retort.ConcentrationChecks)
		s.Require().Len(retort.ConcentrationBreaks, 1, "the break rides the retort's damage")
		broke := retort.ConcentrationBreaks[0]
		s.Equal(encounter.MemberID(courierClericID), broke.Caster)
		s.Equal("Fog Cloud", broke.Spell.Name)
		s.Equal(string(status.ReasonDamaged), broke.Reason)
		s.Require().NotNil(broke.Save)
		s.False(broke.Save.Succeeded)
		s.Require().Len(broke.Removed, 1, "the hero's scorch came off under the break")
		s.Equal(encounter.MemberID(heroID), broke.Removed[0].Address.MemberID)
		s.Equal("Scorched", broke.Removed[0].Name)
		s.Empty(out.Ended, "what came off is told under the break only")
		s.Equal([][3]string{{"fog-1", status.RefOf("burning_floor").String(), string(status.ReasonConcentrationBroken)}},
			placesEndedOf(out.PlacesEnded), "the fog's place ends with the hold")
	}
}

// passedWhy is why each offer out passed over was passed, in order.
func passedWhy(out *Output) []PassedReason {
	var why []PassedReason
	for _, p := range out.Passed {
		why = append(why, p.Why)
	}
	return why
}

// dirtyHP is id's hit points after out, and whether out touched them.
func dirtyHP(out *Output, id string) (int, bool) {
	for _, ch := range out.DirtyCharacters {
		if ch.ID == id {
			return ch.HitPoints, true
		}
	}
	return 0, false
}

// turnEnd is the hero's turn ending.
func (s *PlacesTestSuite) turnEnd() Machine {
	machine, err := NewBoundary(&BoundaryInput{Crossed: []encounter.Boundary{turn(encounter.TurnEnded, heroID)}})
	s.Require().NoError(err)
	return machine
}

// concentratingHero is the hero holding her own Fog Cloud: the place it
// opened (its area left out, so nobody stands in it) and what she holds.
func (s *PlacesTestSuite) concentratingHero() ([]Place, []status.Data) {
	cast, err := s.run(s.fog(heroID, "fog-h", spatial.Position{X: 8, Y: 2}), dice.NewRoller(), s.placesWorld(outside), nil, s.party(nil, nil, nil)...)
	s.Require().NoError(err)
	held := statusesOf(cast, heroID)
	s.Require().Contains(links(held), status.ConcentratingID)
	return placesAfter(nil, cast), held
}

// TestAConcentratingHeroBurnedByThePitIsToldOnTheAct: the hero, holding
// her own Fog Cloud, is burned by the pit, nobody's, and fails her
// concentration save (a 1). However the pit's fire reaches her (stepping
// in, her turn's start, a world round), the break rides the fire's damage
// act, the fog's place ends, and nothing is on the output's own
// concentration rows or Ended. The scorch's save is told once (on Saved
// for the step, on the boundary's Saved at a boundary); her concentration
// save only on its break.
func (s *PlacesTestSuite) TestAConcentratingHeroBurnedByThePitIsToldOnTheAct() {
	s.game = s.authoredGame(placesSite)
	pit, area := s.pit()
	fog, held := s.concentratingHero()
	places := append(pit, fog...)
	for _, door := range []struct {
		name string
		at   spatial.Position
		run  func(dice.Roller) Machine
	}{
		{"stepping in", outside, func(r dice.Roller) Machine { return s.step(outside, onTheEdge, r, nil) }},
		{"her turn's start", floorCentre, func(r dice.Roller) Machine {
			m, err := NewBoundary(&BoundaryInput{Crossed: []encounter.Boundary{turn(encounter.TurnStarted, heroID)},
				CombatTurns: map[string]int{heroID: 1}, Roller: r})
			s.Require().NoError(err)
			return m
		}},
		{"a world round", floorCentre, func(r dice.Roller) Machine { return s.worldRound(r, nil) }},
	} {
		roller := &facesRoller{faces: []int{2, 3, 4, 1}}
		out, err := s.run(door.run(roller), roller, s.placesWorld(door.at, area), places, s.party(held, nil, nil)...)
		s.Require().NoError(err, door.name)
		s.Empty(roller.faces, "%s: the scorch, its fire and her concentration save are rolled", door.name)
		s.NotContains(links(statusesOf(out, heroID)), status.ConcentratingID, door.name)
		s.Require().Len(out.Acts, 1, door.name)
		s.Require().NotNil(out.Acts[0].Damage, door.name)
		s.Require().Len(out.Acts[0].ConcentrationBreaks, 1, "%s: the break rides the fire's act", door.name)
		s.Equal("Fog Cloud", out.Acts[0].ConcentrationBreaks[0].Spell.Name, door.name)
		s.Empty(out.ConcentrationBreaks, door.name)
		s.Empty(out.Ended, door.name)
		s.Len(out.PlacesEnded, 1, "%s: the fog ends with the hold", door.name)
		told := out.Saved
		if boundary, ok := out.Outcome.(BoundaryOutcome); ok {
			told = append(told, boundary.Saved...)
		}
		s.Len(told, 1, "%s: the scorch's save is told, her concentration save only on its break", door.name)
	}
}

// TestACastPlacesEndingEndsWhatItGaveOrRefuses: the hero steps into the
// cleric's cast floor and is scorched under its link. When the cleric's
// concentration breaks (her breaker hears doused), the hold lets go of
// everything under the link: with the hero handed in her scorch ends with
// it, and nothing of the link is left anywhere; with the hero not handed
// in the call is refused naming her, before anything moves, so her scorch
// is never left orphaned under a dead link. The place remembers whom it
// reached for exactly this.
func (s *PlacesTestSuite) TestACastPlacesEndingEndsWhatItGaveOrRefuses() {
	places, areas, cleric := s.castFloor()
	roller := &facesRoller{faces: []int{2, 3, 4}}
	stepped, err := s.run(s.step(farOff, intoTheFog, roller, nil), roller, s.placesWorld(farOff, areas...), places,
		s.party(nil, nil, cleric)...)
	s.Require().NoError(err)
	hero := statusesOf(stepped, heroID)
	s.Equal("fog-1", links(hero)["scorched"])
	places = placesAfter(places, stepped)
	s.Equal([]string{reached(heroID)}, reachOf(places[0].Statuses, "fog-1"), "the place remembers the hero")
	breaking := append(slices.Clone(cleric), status.Data{ID: "breaker"})
	world := s.placesWorld(intoTheFog, areas...)

	party := s.party(hero, nil, breaking)
	_, err = s.run(&courierProbe{at: doused(courierClericID)}, dice.NewRoller(), world, places, party[1:]...)
	s.Require().ErrorIs(err, ErrHolderNotHandedIn, "the hero, not handed in, would be left holding a scorch under a dead link")
	s.ErrorContains(err, heroID)

	out, err := s.run(&courierProbe{at: doused(courierClericID)}, dice.NewRoller(), world, places, party...)
	s.Require().NoError(err)
	s.Equal([][3]string{{"fog-1", status.RefOf("burning_floor").String(), string(status.ReasonConcentrationBroken)}},
		placesEndedOf(out.PlacesEnded))
	for _, id := range []string{heroID, courierClericID} {
		for name, link := range links(statusesOf(out, id)) {
			s.NotEqual("fog-1", link, "%s's %s outlived the link", id, name)
		}
	}
	s.Require().Len(out.ConcentrationBreaks, 1)
	s.Require().Len(out.ConcentrationBreaks[0].Removed, 1)
	s.Equal(encounter.MemberID(heroID), out.ConcentrationBreaks[0].Removed[0].Address.MemberID, "the hero's scorch came off")
}

// TestAnAuthoredPlacesClosingLeavesOnlyItsMarker: the hero steps into the
// opened pit and takes its once-a-turn marker under the pit's link; the
// pit remembers her. Closing the pit, with her handed in or not, ends the
// pit's floor and nothing else: the marker, which ends at her turn's end
// and not with the link, is the one status of the link left anywhere.
// Nothing an author's occupants word gives ends with the link, so there
// is nothing to orphan.
func (s *PlacesTestSuite) TestAnAuthoredPlacesClosingLeavesOnlyItsMarker() {
	s.game = s.authoredGame(placesSite)
	_, area := s.pit()
	opened, err := s.opening(s.placesWorld(outside, area), []Place{{ID: pitID}})
	s.Require().NoError(err)
	places := placesAfter([]Place{{ID: pitID}}, opened.Resolved)
	roller := &facesRoller{faces: []int{2, 3, 4}}
	stepped, err := s.run(s.step(outside, onTheEdge, roller, nil), roller, s.placesWorld(outside, area), places, s.party(nil, nil, nil)...)
	s.Require().NoError(err)
	hero := statusesOf(stepped, heroID)
	places = placesAfter(places, stepped)
	s.Equal([]string{reached(heroID)}, reachOf(places[0].Statuses, pitLink), "the pit remembers the hero")

	world := s.placesWorld(onTheEdge, area)
	at := status.Address{Holder: pitID, Status: authoredFloorID, Link: pitLink}
	party := s.party(hero, nil, nil)
	for _, cast := range [][]Participant{party[1:], party} {
		closed, err := ClosePlace(s.ctx, &ClosePlaceInput{Interaction: s.input(world, places, cast...), Address: at, Why: PlaceClosedByRow})
		s.Require().NoError(err, "the marker outlives the pit: nobody need be handed in to close it")
		s.True(closed.Closed)
		s.Equal([]Place{{ID: pitID}}, closed.Resolved.DirtyPlaces, "handed back empty")
		s.Nil(statusesOf(closed.Resolved, heroID), "the hero, handed in or not, is untouched")
		s.Empty(closed.Resolved.ReachDropped)
	}
	s.Equal(map[string]string{touchedID: pitLink}, links(hero), "her marker is all that is left of the pit")
}

// TestACopyEndingWithItsCastPlaceAbsentLeavesThePlacesMark pins the cost
// of a place being no one to tell: the hero's scorch from the cleric's
// cast floor ends at her turn's end with the place not handed in, so the
// place still remembers her. A later break of the cleric's concentration
// with the hero not handed in is refused, though she holds nothing of the
// link (safe: never an orphan); with her handed in it goes through, and
// nothing of the link is left.
func (s *PlacesTestSuite) TestACopyEndingWithItsCastPlaceAbsentLeavesThePlacesMark() {
	places, areas, cleric := s.castFloor()
	roller := &facesRoller{faces: []int{2, 3, 4}}
	stepped, err := s.run(s.step(farOff, intoTheFog, roller, nil), roller, s.placesWorld(farOff, areas...), places,
		s.party(nil, nil, cleric)...)
	s.Require().NoError(err)
	places = placesAfter(places, stepped)
	world := s.placesWorld(intoTheFog, areas...)
	ended, err := s.run(s.turnEnd(), dice.NewRoller(), world, nil, s.party(statusesOf(stepped, heroID), nil, cleric)...)
	s.Require().NoError(err, "the place is no one to tell")
	s.Empty(links(statusesOf(ended, heroID)), "her scorch ends at her turn's end")
	s.Equal([]string{reached(heroID)}, reachOf(places[0].Statuses, "fog-1"), "the place, not handed in, still remembers her")

	party := s.party(statusesOf(ended, heroID), nil, append(slices.Clone(cleric), status.Data{ID: "breaker"}))
	_, err = s.run(&courierProbe{at: doused(courierClericID)}, dice.NewRoller(), world, places, party[1:]...)
	s.Require().ErrorIs(err, ErrHolderNotHandedIn, "the stale mark asks for her")
	out, err := s.run(&courierProbe{at: doused(courierClericID)}, dice.NewRoller(), world, places, party...)
	s.Require().NoError(err)
	s.Len(out.PlacesEnded, 1)
	for _, id := range []string{heroID, courierClericID} {
		for name, link := range links(statusesOf(out, id)) {
			s.NotEqual("fog-1", link, "%s's %s outlived the link", id, name)
		}
	}
}

// TestAPlaceWhoseCountRanOutIsToldExpired: the host closes the opened pit
// because its own count ran out (the encounter lapsed it), and the pit's
// floor is told expired, not closed. A closing that names no reason, or a
// reason outside the set, is refused before anything ends.
func (s *PlacesTestSuite) TestAPlaceWhoseCountRanOutIsToldExpired() {
	s.game = s.authoredGame(placesSite)
	_, area := s.pit()
	opened, err := s.opening(s.placesWorld(outside, area), []Place{{ID: pitID}})
	s.Require().NoError(err)
	places := placesAfter([]Place{{ID: pitID}}, opened.Resolved)
	world := s.placesWorld(outside, area)
	at := status.Address{Holder: pitID, Status: authoredFloorID, Link: pitLink}

	for _, why := range []PlaceClosure{"", "doused"} {
		out, err := ClosePlace(s.ctx, &ClosePlaceInput{Interaction: s.input(world, places, s.party(nil, nil, nil)...), Address: at, Why: why})
		s.Require().ErrorIs(err, ErrBadAction, "%q is no reason a place closes", why)
		s.ErrorContains(err, pitID)
		s.Nil(out)
	}

	closed, err := ClosePlace(s.ctx, &ClosePlaceInput{Interaction: s.input(world, places, s.party(nil, nil, nil)...), Address: at, Why: PlaceCountRanOut})
	s.Require().NoError(err)
	s.True(closed.Closed)
	s.Equal([]PlaceEnded{{Place: pitID, Status: status.RefOf(authoredFloorID).String(), Link: pitLink, Name: "Burning floor",
		Reason: string(status.ReasonExpired), Description: "its time ran out"}}, closed.Resolved.PlacesEnded, "its count ran out: expired, in words")
	s.Equal([]Place{{ID: pitID}}, closed.Resolved.DirtyPlaces)
}

// liveWorld is world loaded as the host holds it, for a question asked
// before any call.
func (s *PlacesTestSuite) liveWorld(world encounter.EncounterData) LiveWorld {
	enc, err := encounter.LoadEncounter(&encounter.LoadEncounterInput{
		Data: world,
		Capabilities: encounter.Capabilities{
			Initiative: orderAsGiven{}, Driver: passDriver{}, Participation: everyoneParticipates{},
			Sight: everyoneSeesTheWholeMap{}, Equipment: noHandsAreObserved{}, HeldStatuses: noHandsAreObserved{},
			Sheets: noSheetsAsked{}, Actors: Actors,
		},
	})
	s.Require().NoError(err)
	return enc
}

// TestAWorldRoundIsHeardOnlyByAnOccupantOutsideAFight: the hero stands in
// the pit, the ally across the room. A round is heard when someone not
// fighting stands in a place that holds something, and by no one when the
// hero is on a fight's clock, the pit holds nothing, there is no place, or
// only the ally is asked; the boundary hears a round by the same rule
// (TestAWorldRoundBurnsWhoeverIsInsideOnceARound, TestAWorldRoundTouchesNoFighter).
func (s *PlacesTestSuite) TestAWorldRoundIsHeardOnlyByAnOccupantOutsideAFight() {
	places, area := s.pit()
	live := s.liveWorld(s.placesWorld(floorCentre, area))
	everyone := []string{heroID, allyID, courierClericID}

	s.True(WorldRoundHeard(&WorldRoundHeardInput{Live: live, Places: places, Members: everyone}),
		"the hero in a holding pit hears the round")
	s.False(WorldRoundHeard(&WorldRoundHeardInput{
		Live: live, Places: places, Members: everyone, CombatTurns: map[string]int{heroID: 1},
	}), "a fighter hears no world round")
	s.False(WorldRoundHeard(&WorldRoundHeardInput{
		Live: live, Places: []Place{{ID: pitID}}, Members: everyone,
	}), "a place holding nothing is not heard in")
	s.False(WorldRoundHeard(&WorldRoundHeardInput{Live: live, Members: everyone}), "no place, no hearing")
	s.False(WorldRoundHeard(&WorldRoundHeardInput{Live: live, Places: places, Members: []string{allyID}}),
		"the ally across the room stands in no place")
	s.False(WorldRoundHeard(&WorldRoundHeardInput{Places: places, Members: everyone}), "no live world, no hearing")
	s.False(WorldRoundHeard(nil))
}
