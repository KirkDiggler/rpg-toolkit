// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster/monsters"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// placesSite is the cast scenes' marker and breaker (and letgo, which lets
// its holder's concentration go on a check or a save) beside the addendum's
// burning floor (rpg-project#1932, A3), copied from the root's own test:
// it is not 5e and ships nowhere. The floor gives each occupant a scorched
// marker, once a turn, which asks a Dexterity save and deals the dice,
// half on a pass. A snare beside it says what it heard: walked or shoved
// in, and stepped out.
const placesSite = `{
  "marker": {"again": "stack"},
  "breaker": {"again": "replace", "effects": [{"on": ["doused"], "do": [
    {"kind": "end", "status": "concentrating", "to": "holder"}]}]},
  "letgo": {"again": "replace", "effects": [
    {"on": ["check"], "do": [{"kind": "end", "status": "concentrating", "to": "holder"}]},
    {"on": ["save"], "do": [{"kind": "end", "status": "concentrating", "to": "holder"}]}]},
  "burning_floor": {"title": "Burning floor", "again": "replace",
    "ends": [{"on": ["lapsed"], "when": [{"count": ["burns"]}], "why": "expired"}, {"on": ["doused"]}],
    "effects": [
      {"name": "enter", "on": ["entered"], "do": [{"kind": "apply", "status": "scorched", "to": "occupant", "with": {"dice": "$dice", "dc": "$dc"}, "link": "$link"}]},
      {"name": "stay", "on": ["occupant_turn_start"], "do": [{"kind": "apply", "status": "scorched", "to": "occupant", "with": {"dice": "$dice", "dc": "$dc"}, "link": "$link"}]},
      {"name": "burns", "on": ["taken"], "do": [{"kind": "count", "name": "burns", "rounds_from": "rounds"}]}
    ]},
  "snare": {"title": "Snare", "again": "replace", "effects": [
    {"name": "shoved", "on": ["entered"], "when": [{"forced": ["yes"]}], "do": [{"kind": "show", "words": "shoved in"}]},
    {"name": "walked", "on": ["entered"], "when": [{"forced": ["no"]}], "do": [{"kind": "show", "words": "walked in"}]},
    {"name": "out", "on": ["left"], "do": [{"kind": "show", "words": "stepped out"}]}]},
  "scorched": {"title": "Scorched", "again": "ignore",
    "ends": [{"on": ["turn_end"]}, {"on": ["other_turn_end"]}, {"on": ["fight_end"]}, {"on": ["run_end"]}],
    "effects": [
      {"name": "save", "on": ["taken"], "do": [{"kind": "save", "to": "holder", "ability": "dex", "dc": "$dc", "for": "scorch"}]},
      {"name": "burn", "on": ["save_result"], "when": [{"save": ["failed"], "for": ["scorch"]}], "do": [{"kind": "damage", "dice": "$dice", "type": "fire", "to": "holder"}]},
      {"name": "singe", "on": ["save_result"], "when": [{"save": ["passed"], "for": ["scorch"]}], "do": [{"kind": "damage", "dice": "$dice", "half": true, "type": "fire", "to": "holder"}]}
    ]}
}`

// The places' scene: a 10x10 room, the cleric far off at (1,1), the ally at
// (9,9), and the hero where the scene puts her. A burning floor stands
// centred on (5,5), five feet across each way: (4,5) is in it, (3,5) is
// not.
const (
	floorID   = "floor-1"
	floorLink = "fireball-1"
)

var (
	floorCentre = spatial.Position{X: 5, Y: 5}
	outside     = spatial.Position{X: 3, Y: 5}
	onTheEdge   = spatial.Position{X: 4, Y: 5}
)

// PlacesTestSuite is a place as a holder (rpg-project#1932): Fog Cloud's
// place on the statuses path, opened under its cast's link and closed when
// the link ends, and the occupant events proved with the test-only
// burning floor.
type PlacesTestSuite struct {
	courierScenes
}

func TestPlacesSuite(t *testing.T) { suite.Run(t, new(PlacesTestSuite)) }

func (s *PlacesTestSuite) SetupTest() {
	s.courierScenes.SetupTest()
	s.game = s.gameOf(placesSite)
}

// authored is canvas cell at as the offset a member is authored at: the
// pointy-top hex canvas reads an authored [col,row] as a cube column
// shifted by half the row.
func authored(at spatial.Position) spatial.Position {
	row := int(at.Y)
	return spatial.Position{X: at.X + float64((row-row&1)/2), Y: at.Y}
}

// placesWorld is the scene's room with the hero at canvas cell hero and
// areas standing.
func (s *PlacesTestSuite) placesWorld(hero spatial.Position, areas ...encounter.SightAreaData) encounter.EncounterData {
	enc, err := encounter.NewEncounter(&encounter.SetupInput{
		Field: encounter.FieldInput{Canvas: hexCanvas(), Regions: []encounter.RegionInput{rectRegion("room-1", 0, 10, 10)}},
		Members: []encounter.MemberInput{
			{ID: heroID, Kind: encounter.KindPlayer, Position: authored(hero)},
			{ID: allyID, Kind: encounter.KindPlayer, Position: spatial.Position{X: 9, Y: 9}},
			{ID: courierClericID, Kind: encounter.KindPlayer, Position: spatial.Position{X: 1, Y: 1}},
		},
		Endings: []encounter.EndingInput{{Key: "done", Trigger: encounter.TriggerExternal{}}},
		Capabilities: encounter.Capabilities{
			Initiative: orderAsGiven{}, Driver: passDriver{}, Participation: everyoneParticipates{},
			Sight: everyoneSeesTheWholeMap{}, Equipment: noHandsAreObserved{}, HeldStatuses: noHandsAreObserved{},
			Sheets: noSheetsAsked{},
			Actors: encounter.Actors{Striker: noAttacksExpected{}, Mover: encounter.RefusingMover{}, Announcer: quietAnnouncer{}},
		},
	})
	s.Require().NoError(err)
	data := enc.ToData()
	data.SightAreas = areas
	return data
}

// run resolves machine over cast in world, with places standing.
func (s *PlacesTestSuite) run(machine Machine, roller dice.Roller, world encounter.EncounterData, places []Place, cast ...Participant) (*Output, error) {
	s.Empty(unknownHeld(s.game, cast, places), "a scene holds an id the game does not have")
	return s.addressed(cast)(resolvePaid(s.ctx, &Input{
		World: world, Participants: cast, Places: places, Machine: machine, Game: s.game,
		Capabilities: encounter.Capabilities{
			Initiative: orderAsGiven{}, Driver: passDriver{}, Participation: everyoneParticipates{},
			Sight: everyoneSeesTheWholeMap{}, Equipment: noHandsAreObserved{}, HeldStatuses: noHandsAreObserved{},
			Sheets: noSheetsAsked{}, Roller: roller, Actors: Actors,
		},
	}))
}

// party is the hero holding hero, the ally holding ally, and the cleric
// holding a marker beside cleric, so the call is on the statuses path;
// each is a [caster], since each casts Fog Cloud in some scene.
func (s *PlacesTestSuite) party(hero, ally, cleric []status.Data) []Participant {
	return []Participant{
		caster(s.member(heroID, hero...)), caster(s.member(allyID, ally...)),
		caster(s.member(courierClericID, append([]status.Data{{ID: "marker"}}, cleric...)...)),
	}
}

// fog is caster's Fog Cloud under app, centred on centre.
func (s *PlacesTestSuite) fog(caster, app string, centre spatial.Position) Machine {
	d := spells.CastDefinition(spells.CastDefinitionInput{Spell: spells.FogCloud, SpellSaveDC: castStatusDC})
	s.Require().NotNil(d)
	machine, err := NewAction(&ActionInput{
		ApplicationID: app, Definition: *d, AttackerID: caster, AreaCenter: &centre,
		Roller: dice.NewRoller(), StaleTargetPolicy: StaleTargetRefuse,
	})
	s.Require().NoError(err)
	return machine
}

// areasOf is the areas the world would stand after out: standing, less
// what out closed, plus what it opened.
func areasOf(standing []encounter.SightAreaData, out *Output) []encounter.SightAreaData {
	var kept []encounter.SightAreaData
	for _, a := range standing {
		closed := false
		for _, id := range out.ClosedAreas {
			closed = closed || a.SourceID == id
		}
		if !closed {
			kept = append(kept, a)
		}
	}
	for _, in := range out.OpenedAreas {
		kept = append(kept, circleArea(in))
	}
	return kept
}

// placesAfter is standing as out leaves them: each place it changed
// replaced by what it holds now, and one holding nothing gone.
func placesAfter(standing []Place, out *Output) []Place {
	byID := map[string]Place{}
	var order []string
	for _, p := range standing {
		byID[p.ID] = p
		order = append(order, p.ID)
	}
	for _, p := range out.DirtyPlaces {
		if _, ok := byID[p.ID]; !ok {
			order = append(order, p.ID)
		}
		byID[p.ID] = p
	}
	var after []Place
	for _, id := range order {
		if len(byID[id].Statuses) > 0 {
			after = append(after, byID[id])
		}
	}
	return after
}

// placeHolds is the ids place holds after out, by link.
func placeHolds(out *Output, place string) map[string]string {
	for _, p := range out.DirtyPlaces {
		if p.ID == place {
			return links(p.Statuses)
		}
	}
	return nil
}

// placeStatus is the status id the place holds in out, by its saved data.
func placeStatus(out *Output, place, id string) status.Data {
	for _, p := range out.DirtyPlaces {
		if p.ID != place {
			continue
		}
		for _, st := range p.Statuses {
			if st.ID == id {
				return st
			}
		}
	}
	return status.Data{}
}

// TestAFogCloudOpensAPlaceUnderItsLink: the cleric's Fog Cloud on the
// statuses path opens one place, whose id is the cast's link, holding
// fog_cloud under that link with the spell as its origin; the area the
// host opens for it stands under the same id and tells "In Fog"; the
// cleric holds concentrating and spell_lasting under the link; and no
// sheet holds the fog.
func (s *PlacesTestSuite) TestAFogCloudOpensAPlaceUnderItsLink() {
	out, err := s.run(s.fog(courierClericID, "fog-1", floorCentre), dice.NewRoller(), s.placesWorld(outside), nil, s.party(nil, nil, nil)...)
	s.Require().NoError(err)

	s.Require().Len(out.DirtyPlaces, 1)
	place := out.DirtyPlaces[0]
	s.Equal("fog-1", place.ID, "the place's id is the cast's link")
	s.Require().Len(place.Statuses, 1)
	s.Equal(status.FogCloudID, place.Statuses[0].ID)
	s.Equal("fog-1", place.Statuses[0].Link)
	s.Equal(status.OriginOfRef(refs.Spells.FogCloud()).String(), place.Statuses[0].With[status.FromHole], "the spell is its origin")
	s.NotContains(place.Statuses[0].With, status.LinkHole, "fog_cloud reads no link, so none is saved (rpg-project#2040)")

	s.Require().Len(out.OpenedAreas, 1)
	opened := out.OpenedAreas[0]
	s.Equal("fog-1", opened.ID)
	s.Equal("fog-1", opened.SourceID, "closed by the place, never by the caster")
	s.Equal(refs.Spells.FogCloud().String(), opened.Ref)
	s.Equal("In Fog", opened.Told)
	s.Equal(floorCentre, opened.Center)
	s.Equal(20, opened.RadiusFeet)
	s.Empty(out.ClosedAreas)

	s.Equal(map[string]string{"marker": "", status.ConcentratingID: "fog-1", status.SpellLastingID: "fog-1"},
		links(statusesOf(out, courierClericID)), "the caster keeps it up under the link")
	for _, id := range []string{heroID, allyID, courierClericID} {
		s.NotContains(links(statusesOf(out, id)), status.FogCloudID, "%s holds no fog", id)
	}
}

// fogged is the scene after the cleric's Fog (fog-1) and the ally's
// (fog-2): the places, the areas, and the party holding what each cast
// gave.
func (s *PlacesTestSuite) fogged() ([]Place, []encounter.SightAreaData, []Participant) {
	first, err := s.run(s.fog(courierClericID, "fog-1", floorCentre), dice.NewRoller(), s.placesWorld(outside), nil, s.party(nil, nil, nil)...)
	s.Require().NoError(err)
	places, areas := placesAfter(nil, first), areasOf(nil, first)
	party := s.party(nil, nil, statusesOf(first, courierClericID)[1:])
	second, err := s.run(s.fog(allyID, "fog-2", spatial.Position{X: 8, Y: 8}), dice.NewRoller(), s.placesWorld(outside, areas...), places, party...)
	s.Require().NoError(err)
	s.Empty(second.ClosedAreas, "another caster's fog closes nothing")
	places, areas = placesAfter(places, second), areasOf(areas, second)
	s.Require().Len(places, 2)
	s.Require().Len(areas, 2)
	return places, areas, s.party(nil, statusesOf(second, allyID), statusesOf(first, courierClericID)[1:])
}

// TestTheLinkEndingClosesThePlace: the cleric's concentration ends (her
// breaker hears doused), and her link's end reaches the place: fog-1
// holds nothing, is handed back empty, and its area closes. The ally's
// fog-2 is untouched.
func (s *PlacesTestSuite) TestTheLinkEndingClosesThePlace() {
	places, areas, party := s.fogged()
	party[2].Character.Statuses = append(party[2].Character.Statuses, status.Data{ID: "breaker"})

	out, err := s.run(&courierProbe{at: doused(courierClericID)}, dice.NewRoller(), s.placesWorld(outside, areas...), places, party...)
	s.Require().NoError(err)
	s.Equal([]Place{{ID: "fog-1"}}, out.DirtyPlaces, "fog-1 holds nothing now; fog-2 did not change")
	s.Equal([]string{"fog-1"}, out.ClosedAreas)
	s.NotContains(links(statusesOf(out, courierClericID)), status.ConcentratingID)
	s.Equal([][3]string{{"fog-1", status.RefOf(status.FogCloudID).String(), string(status.ReasonConcentrationBroken)}},
		placesEndedOf(out.PlacesEnded), "the place's fog ends with its link, its concentration broken")
	s.Require().Len(out.ConcentrationBreaks, 1)
	for _, removed := range out.ConcentrationBreaks[0].Removed {
		s.NotEqual(encounter.MemberID("fog-1"), removed.Address.MemberID, "the break's Removed names members only")
	}
}

// TestARecastClosesTheFirstAndOpensTheSecond: the cleric casts Fog again
// while her first stands; concentrating's again ends the first link, so
// the first place closes and the second opens, and the ally's stands.
func (s *PlacesTestSuite) TestARecastClosesTheFirstAndOpensTheSecond() {
	places, areas, party := s.fogged()

	out, err := s.run(s.fog(courierClericID, "fog-3", spatial.Position{X: 2, Y: 8}), dice.NewRoller(), s.placesWorld(outside, areas...), places, party...)
	s.Require().NoError(err)
	s.Equal([]string{"fog-1"}, out.ClosedAreas)
	s.Require().Len(out.OpenedAreas, 1)
	s.Equal("fog-3", out.OpenedAreas[0].ID)
	s.Empty(placeHolds(out, "fog-1"), "the first is empty")
	s.Equal(map[string]string{status.FogCloudID: "fog-3"}, placeHolds(out, "fog-3"))
	s.Equal(map[string]string{"marker": "", status.ConcentratingID: "fog-3", status.SpellLastingID: "fog-3"},
		links(statusesOf(out, courierClericID)))
	after := placesAfter(places, out)
	s.Require().Len(after, 2)
	s.Equal("fog-2", after[0].ID, "the ally's stands")
	s.Equal("fog-3", after[1].ID)
}

// TestTheFogsLastingCountClosesIt: Fog Cloud asks the host for 600
// rounds on the cleric's clock (spell_lasting's lasting count, under the
// cast's link); her turn ends do not run it down, and its lapse ends the
// lasting, the link, and the place.
func (s *PlacesTestSuite) TestTheFogsLastingCountClosesIt() {
	first, err := s.run(s.fog(courierClericID, "fog-1", floorCentre), dice.NewRoller(), s.placesWorld(outside), nil, s.party(nil, nil, nil)...)
	s.Require().NoError(err)
	s.Contains(first.StatusRoundCountChanges, StatusRoundCountChange{
		Member: courierClericID, ApplicationID: "fog-1", CountName: "lasting", Rounds: 600,
	})
	places, areas := placesAfter(nil, first), areasOf(nil, first)
	party := s.party(nil, nil, statusesOf(first, courierClericID)[1:])

	cross := func(in *BoundaryInput) *Output {
		machine, err := NewBoundary(in)
		s.Require().NoError(err)
		out, err := s.run(machine, dice.NewRoller(), s.placesWorld(outside, areas...), places, party...)
		s.Require().NoError(err)
		return out
	}
	crossed := make([]encounter.Boundary, 601)
	for i := range crossed {
		crossed[i] = turn(encounter.TurnEnded, courierClericID)
	}
	out := cross(&BoundaryInput{Crossed: crossed})
	s.Empty(out.ClosedAreas, "601 turn ends keep it")
	s.Empty(out.DirtyPlaces)
	out = cross(&BoundaryInput{Lapses: []Lapse{{Member: courierClericID, ApplicationID: "fog-1", CountName: "lasting"}}})
	s.Equal([]string{"fog-1"}, out.ClosedAreas, "the lapse ends it")
	s.Equal([]Place{{ID: "fog-1"}}, out.DirtyPlaces)
	s.Equal([][3]string{fogEnded(string(status.ReasonExpired))}, placesEndedOf(out.PlacesEnded))
}

// floor is the burning floor's place, given 2d6 at DC 13 for 3 rounds
// under the fireball's link, and its area.
func (s *PlacesTestSuite) floor() ([]Place, encounter.SightAreaData) {
	return []Place{{ID: floorID, Statuses: []status.Data{{
			ID: "burning_floor", Link: floorLink, Title: "Burning floor",
			With: map[string]any{"dice": "2d6", "dc": 13, "rounds": 3, status.LinkHole: floorLink},
		}}}},
		circleArea(encounter.SightAreaInput{
			ID: floorID, SourceID: floorID, Name: "Burning floor", Center: floorCentre, RadiusFeet: 5,
		})
}

// step is the hero's step from→to, its offers put to chooser.
func (s *PlacesTestSuite) step(from, to spatial.Position, roller dice.Roller, chooser StatusChooser) Machine {
	machine, err := NewMovement(&MovementInput{
		Mover: heroID, MoverKind: "character", From: from, To: to,
		Reactions: &everyoneSwings{}, Roller: roller, Chooser: chooser,
	})
	s.Require().NoError(err)
	return machine
}

// hp is the hero's hit points after out, or before when out did not
// touch her.
func (s *PlacesTestSuite) hp(out *Output, before int) int {
	for _, ch := range out.DirtyCharacters {
		if ch.ID == heroID {
			return ch.HitPoints
		}
	}
	return before
}

// TestSteppingInDealsTheFailedSaveDice: the hero steps onto the burning
// floor; the floor hears Entered with her as its occupant and gives her
// scorched (its origin the place), whose Dexterity save she fails (a 2),
// so she takes the 2d6 (3 and 4).
func (s *PlacesTestSuite) TestSteppingInDealsTheFailedSaveDice() {
	places, area := s.floor()
	before := s.member(heroID).Character.HitPoints
	roller := &facesRoller{faces: []int{2, 3, 4}}
	out, err := s.run(s.step(outside, onTheEdge, roller, nil), roller, s.placesWorld(outside, area), places, s.party(nil, nil, nil)...)
	s.Require().NoError(err)
	s.Empty(roller.faces, "the save and the dice are rolled")
	s.Equal(before-7, s.hp(out, before))
	scorched, ok := status.Find(statusesOf(out, heroID), "scorched")
	s.Require().True(ok, "she holds the marker")
	s.Equal(floorLink, scorched.Link)
	s.Equal(status.OriginOfPlace(floorID).String(), scorched.With[status.FromHole], "what a place gives records the place")
	s.Equal(onTheEdge, s.moved(out).To, "the step lands")
	// No door tells what a place gives its occupant on entry: the call
	// does (rpg-project#2015).
	told := givenOf(out.Given, heroID, "scorched")
	s.Require().NotNil(told, "the marker is told")
	s.Equal(floorLink, told.Address.Link)
}

// moved is out's movement outcome.
func (s *PlacesTestSuite) moved(out *Output) MovementOutcome {
	moved, ok := out.Outcome.(MovementOutcome)
	s.Require().True(ok, "a step reports a movement outcome, not %T", out.Outcome)
	return moved
}

// TestOutAndInAgainOnTheSameTurnDealsNothing: scorched still held, the
// hero steps off the floor (Left, which the floor does nothing with) and
// on again: the second marker is ignored, so nothing is rolled or dealt.
func (s *PlacesTestSuite) TestOutAndInAgainOnTheSameTurnDealsNothing() {
	places, area := s.floor()
	roller := &facesRoller{faces: []int{2, 3, 4}}
	in, err := s.run(s.step(outside, onTheEdge, roller, nil), roller, s.placesWorld(outside, area), places, s.party(nil, nil, nil)...)
	s.Require().NoError(err)
	hero := statusesOf(in, heroID)
	hp := s.hp(in, 0)

	party := func() []Participant {
		p := s.party(hero, nil, nil)
		p[0].Character.HitPoints = hp
		return p
	}
	none := &facesRoller{}
	out, err := s.run(s.step(onTheEdge, outside, none, nil), none, s.placesWorld(onTheEdge, area), places, party()...)
	s.Require().NoError(err)
	s.Empty(out.DirtyPlaces, "the floor does nothing with Left")
	out, err = s.run(s.step(outside, onTheEdge, none, nil), none, s.placesWorld(outside, area), places, party()...)
	s.Require().NoError(err)
	s.Equal(hp, s.hp(out, hp), "once a turn: the second stepping in deals nothing")
	s.Equal(onTheEdge, s.moved(out).To)
}

// turnStart is the hero's turn starting, rolled with roller, seeded as a
// host seeds it: the hero holds an economy, so her round is in CombatTurns
// ([boundaryMachine.seeded]).
func (s *PlacesTestSuite) turnStart(roller dice.Roller) Machine {
	machine, err := NewBoundary(&BoundaryInput{Crossed: []encounter.Boundary{turn(encounter.TurnStarted, heroID)},
		CombatTurns: map[string]int{heroID: 1}, Roller: roller})
	s.Require().NoError(err)
	return machine
}

// TestATurnStartInsideDealsHalfOnAPass: the hero starts her turn on the
// floor; it hears OccupantTurnStart and scorches her; she passes (a 20)
// and takes half the 2d6 (7, so 3).
func (s *PlacesTestSuite) TestATurnStartInsideDealsHalfOnAPass() {
	places, area := s.floor()
	before := s.member(heroID).Character.HitPoints
	roller := &facesRoller{faces: []int{20, 3, 4}}
	out, err := s.run(s.turnStart(roller), roller, s.placesWorld(floorCentre, area), places, s.party(nil, nil, nil)...)
	s.Require().NoError(err)
	s.Empty(roller.faces)
	s.Equal(before-3, s.hp(out, before))

	none := &facesRoller{}
	out, err = s.run(s.turnStart(none), none, s.placesWorld(outside, area), places, s.party(nil, nil, nil)...)
	s.Require().NoError(err)
	s.Equal(before, s.hp(out, before), "a turn started off the floor is not scorched")
}

// TestAnOfferOnTheTurnStartSaveIsTakenOrPauses: whoever starts a turn on
// the floor holding Resistance is offered its die on the floor's save. An
// offer a place gave is answered as any other: with no chooser a monster
// nobody plays takes it (its d4 joins, 2 and 1, still a failure, and the
// die is spent), and the hero is asked, so the turn start pauses at the
// offer, as it does with a chooser that does not answer. Resumed over the
// paused output's sheets and declined, the save fails as it stands and
// she takes the dice once.
func (s *PlacesTestSuite) TestAnOfferOnTheTurnStartSaveIsTakenOrPauses() {
	places, area := s.floor()
	before := s.member(heroID).Character.HitPoints
	world := s.placesWorld(floorCentre, area)
	party := func(hero []status.Data) []Participant { return s.party(hero, nil, nil) }
	resistance := []status.Data{{ID: "resistance"}}

	wolf := monsters.NewWolf(heroID).ToData()
	wolf.Statuses = resistance
	wolfBefore := wolf.HitPoints
	roller := &facesRoller{faces: []int{2, 1, 3, 4}}
	beast := party(nil)
	beast[0] = Participant{Monster: wolf}
	out, err := s.run(s.turnStart(roller), roller, world, places, beast...)
	s.Require().NoError(err)
	s.Nil(out.Posed, "a monster nobody plays takes the place's offer")
	s.Empty(roller.faces, "the d4 joined")
	s.Empty(out.Passed, "nothing is passed over")
	s.Require().Len(out.DirtyMonsters, 1)
	beastAfter := out.DirtyMonsters[0]
	s.NotContains(links(beastAfter.Statuses), "resistance", "the die is spent")
	s.Equal(wolfBefore-7, beastAfter.HitPoints, "the save failed for the whole 2d6")

	roller = &facesRoller{faces: []int{2}}
	out, err = s.run(s.turnStart(roller), roller, world, places, party(resistance)...)
	s.Require().NoError(err)
	s.Require().NotNil(out.Posed, "with no chooser the hero is asked")
	s.Equal(heroID, out.Posed.Ask.Audience)
	s.Equal(before, s.hp(out, before), "nothing dealt before the answer")

	roller = &facesRoller{faces: []int{2}}
	machine, err := NewBoundary(&BoundaryInput{Crossed: []encounter.Boundary{turn(encounter.TurnStarted, heroID)},
		CombatTurns: map[string]int{heroID: 1}, Roller: roller, Chooser: silentChooser{}})
	s.Require().NoError(err)
	out, err = s.run(machine, roller, world, places, party(resistance)...)
	s.Require().NoError(err)
	s.Require().NotNil(out.Posed, "the turn start paused at the offer")
	s.Equal(PauseSaveRoll, out.Posed.Kind)
	s.Equal(heroID, out.Posed.Ask.Audience)
	s.Equal(2, out.Posed.Ask.Roll, "the ask shows the save's die")
	s.Empty(out.Passed)
	s.Equal(before, s.hp(out, before), "nothing dealt before the answer")

	roller = &facesRoller{faces: []int{3, 4}}
	resumed, err := Resume(&ResumeInput{Pause: *out.Posed, Answer: Decline(), Roller: roller})
	s.Require().NoError(err)
	out, err = s.run(resumed, roller, world, places, party(statusesOf(out, heroID))...)
	s.Require().NoError(err)
	s.Require().Nil(out.Posed)
	s.Empty(roller.faces)
	s.Contains(links(statusesOf(out, heroID)), "resistance", "declined, the die is kept")
	s.Equal(before-7, s.hp(out, before))
}

// TestAnOfferOnTheStepsSavePausesAndResumes: the hero, holding
// Resistance, steps onto the floor with a chooser that does not answer for
// her: the step pauses at the offer on her save, not landed, the marker
// already taken. Resumed over the paused output's sheets: taken, her d4
// joins the save (2 and 1, still a failure); declined, it does not; either
// way she takes the dice and the step lands once, on the resume.
func (s *PlacesTestSuite) TestAnOfferOnTheStepsSavePausesAndResumes() {
	places, area := s.floor()
	before := s.member(heroID).Character.HitPoints
	party := func() []Participant { return s.party([]status.Data{{ID: "resistance"}}, nil, nil) }
	roller := &facesRoller{faces: []int{2}}
	out, err := s.run(s.step(outside, onTheEdge, roller, silentChooser{}), roller, s.placesWorld(outside, area), places, party()...)
	s.Require().NoError(err)
	s.Require().NotNil(out.Posed, "the step paused at the offer")
	s.Equal(PauseSaveRoll, out.Posed.Kind)
	s.Equal(heroID, out.Posed.Ask.Audience)
	if moved, ok := out.Outcome.(MovementOutcome); ok {
		s.Equal(spatial.Position{}, moved.To, "the step has not landed")
	}
	posed := *out.Posed
	// Everything up to the pause happened: the host lands the paused
	// output's sheets, the hero holding the scorched marker she took.
	paused := statusesOf(out, heroID)
	s.Require().Contains(links(paused), "scorched", "the marker was taken before the save paused")
	resumed := func() []Participant { return s.party(paused, nil, nil) }

	for _, tc := range []struct {
		name   string
		answer Answer
		faces  []int
	}{
		{"taken", Take(""), []int{1, 3, 4}},
		{"declined", Decline(), []int{3, 4}},
	} {
		s.Run(tc.name, func() {
			roller := &facesRoller{faces: tc.faces}
			m, err := Resume(&ResumeInput{Pause: posed, Answer: tc.answer, Roller: roller, Chooser: silentChooser{}})
			s.Require().NoError(err)
			out, err := s.run(m, roller, s.placesWorld(outside, area), places, resumed()...)
			s.Require().NoError(err)
			s.Require().Nil(out.Posed, "the step completes")
			s.Empty(roller.faces)
			s.Equal(onTheEdge, s.moved(out).To, "the step lands, once")
			s.Equal(before-7, s.hp(out, before))
		})
	}
}

// TestAForcedStepOntoTheFloorScorches: a shove that moves the hero onto
// the floor is not her movement, provokes nothing, and still lands her in
// it: the floor hears Entered (forced) and scorches her.
func (s *PlacesTestSuite) TestAForcedStepOntoTheFloorScorches() {
	places, area := s.floor()
	before := s.member(heroID).Character.HitPoints
	roller := &facesRoller{faces: []int{2, 3, 4}}
	machine, err := NewMovement(&MovementInput{
		Mover: heroID, MoverKind: "character", From: outside, To: onTheEdge,
		ForcedBy: refs.Spells.Thunderwave(), Reactions: &everyoneSwings{}, Roller: roller,
	})
	s.Require().NoError(err)
	places[0].Statuses = append(places[0].Statuses, status.Data{ID: "snare"})
	out, err := s.run(machine, roller, s.placesWorld(outside, area), places, s.party(nil, nil, nil)...)
	s.Require().NoError(err)
	s.Empty(roller.faces)
	s.Equal(before-7, s.hp(out, before))
	s.Equal(onTheEdge, s.moved(out).To)
	s.Equal([]string{"shoved in"}, words(out), "the place hears that she was moved")
}

// TestAWalkedStepIsHeardAsWalkedAndLeavingAsLeft: the snare hears the
// hero walk in, then walk out, and nothing at a step that stays outside.
func (s *PlacesTestSuite) TestAWalkedStepIsHeardAsWalkedAndLeavingAsLeft() {
	_, area := s.floor()
	places := []Place{{ID: floorID, Statuses: []status.Data{{ID: "snare"}}}}
	none := &facesRoller{}
	in, err := s.run(s.step(outside, onTheEdge, none, nil), none, s.placesWorld(outside, area), places, s.party(nil, nil, nil)...)
	s.Require().NoError(err)
	s.Equal([]string{"walked in"}, words(in))
	out, err := s.run(s.step(onTheEdge, outside, none, nil), none, s.placesWorld(onTheEdge, area), places, s.party(nil, nil, nil)...)
	s.Require().NoError(err)
	s.Equal([]string{"stepped out"}, words(out))
	away := spatial.Position{X: 2, Y: 5}
	out, err = s.run(s.step(outside, away, none, nil), none, s.placesWorld(outside, area), places, s.party(nil, nil, nil)...)
	s.Require().NoError(err)
	s.Empty(words(out), "a step that never touches the place raises nothing there")
}

// TestAPlaceIsNamedOnceAndIsNoParticipant: a place handed twice, one
// with a participant's id, and one with no id are each refused.
func (s *PlacesTestSuite) TestAPlaceIsNamedOnceAndIsNoParticipant() {
	places, area := s.floor()
	for name, bad := range map[string][]Place{
		"twice":         append(places, places...),
		"a participant": {{ID: heroID}},
		"no id":         {{}},
	} {
		_, err := s.run(s.turnStart(&facesRoller{}), &facesRoller{}, s.placesWorld(outside, area), bad, s.party(nil, nil, nil)...)
		s.Require().ErrorIs(err, ErrBadParticipant, name)
	}
}

// TestAnAskedStepRaisesNoOccupantEventUntilItLands: the hero's step onto
// a snare leaves the ally's reach and the ally is asked: the step stops
// (E8), so the snare hears nothing; it hears her walk in on the resume,
// when the step lands.
func (s *MoveStatusTestSuite) TestAnAskedStepRaisesNoOccupantEventUntilItLands() {
	var site map[string]json.RawMessage
	s.Require().NoError(json.Unmarshal([]byte(placesSite), &site))
	game, err := shapesGame(site, nil)
	s.Require().NoError(err)
	s.game = game
	world := s.stepWorld()
	world.SightAreas = []encounter.SightAreaData{circleArea(encounter.SightAreaInput{ID: "snare-1", SourceID: "snare-1", Name: "Snare",
		Center: spatial.Position{X: 5, Y: 1}, RadiusFeet: 5})}
	places := []Place{{ID: "snare-1", Statuses: []status.Data{{ID: "snare"}}}}
	run := func(machine Machine) *Output {
		out, err := Resolve(s.ctx, &Input{
			World: world, Participants: s.cast(), Places: places, Machine: machine, Game: s.game, Capabilities: s.capabilities(),
		})
		s.Require().NoError(err)
		return out
	}

	out := run(s.step(askEveryone{}))
	moved := s.moved(out)
	s.Require().Len(moved.Asked, 1)
	s.Empty(words(out), "an asked step has not landed, and the place hears nothing")

	declined, err := Resume(&ResumeInput{Pause: moved.Asked[0], Answer: Decline(), Roller: dice.NewRoller()})
	s.Require().NoError(err)
	out = run(declined)
	s.Equal(spatial.Position{X: 5, Y: 1}, s.moved(out).To)
	s.Equal([]string{"walked in"}, words(out), "the resume lands it, and the place hears her walk in")
}
