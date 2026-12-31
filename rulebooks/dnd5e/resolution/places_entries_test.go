// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"encoding/json"
	"slices"

	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/skills"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// clericsFog is the scene after the cleric's Fog Cloud (fog-1): the
// places, the areas, and what the cleric holds (her marker first).
func (s *PlacesTestSuite) clericsFog() ([]Place, []encounter.SightAreaData, []status.Data) {
	first, err := s.run(s.fog(courierClericID, "fog-1", floorCentre), dice.NewRoller(), s.placesWorld(outside), nil, s.party(nil, nil, nil)...)
	s.Require().NoError(err)
	places := placesAfter(nil, first)
	s.Require().Len(places, 1)
	return places, areasOf(nil, first), statusesOf(first, courierClericID)
}

// others is the hero and the ally, holding nothing.
func (s *PlacesTestSuite) others() []Participant {
	return []Participant{s.member(heroID), s.member(allyID)}
}

// fogEnded is the place's fog ending for why.
func fogEnded(why string) [3]string {
	return [3]string{"fog-1", status.RefOf(status.FogCloudID).String(), why}
}

// placesEndedOf is ended as place, ref and reason.
func placesEndedOf(ended []PlaceEnded) [][3]string {
	var got [][3]string
	for _, e := range ended {
		got = append(got, [3]string{e.Place, e.Status, e.Reason})
	}
	return got
}

// alone is the guard that out's member-addressed endings and removals name
// only the participants (the character and others), never a place
// ([strangersAddressed]).
func (s *PlacesTestSuite) alone(out any, character Participant, others []Participant) {
	s.T().Helper()
	s.Empty(strangersAddressed(out, append([]Participant{character}, others...)),
		"an ending addressed to someone who is no participant")
}

// endedOf is ended as holder, ref and reason.
func endedOf(ended []encounter.ActivationResult) [][3]string {
	var got [][3]string
	for _, e := range ended {
		got = append(got, [3]string{string(e.Address.MemberID), e.Address.StatusRef, e.Reason})
	}
	return got
}

// TestARestEndsTheFog: the cleric keeps Fog Cloud up and rests, short or
// long; spell_lasting ends on the rest and its link takes the place's fog
// with it. The place comes back empty, its area to close, and its fog's
// ending is told with the rest's reason, passed on by the spell's
// lasting. Another's rest keeps it.
func (s *PlacesTestSuite) TestARestEndsTheFog() {
	places, _, cleric := s.clericsFog()

	long, err := LongRest(s.ctx, &LongRestInput{
		Character: s.member(courierClericID, cleric...).Character, Others: s.others(), Game: s.game, Places: places,
	})
	s.Require().NoError(err)
	s.Equal([]Place{{ID: "fog-1"}}, long.DirtyPlaces, "a long rest ends the fog")
	s.Equal([][3]string{fogEnded(string(status.ReasonRested))}, placesEndedOf(long.PlacesEnded),
		"the spell's lasting passes the rest's reason on to the place")
	s.NotContains(endedOf(long.Ended), fogEnded(string(status.ReasonRested)), "a place's ending is no member's")
	s.alone(long, s.member(courierClericID, cleric...), s.others())

	short, err := ShortRest(s.ctx, &ShortRestInput{
		Character: s.member(courierClericID, cleric...).Character, Others: s.others(), Game: s.game, Places: places,
	})
	s.Require().NoError(err)
	s.Equal([]Place{{ID: "fog-1"}}, short.DirtyPlaces, "so does a short rest")
	s.Equal([][3]string{fogEnded(string(status.ReasonRested))}, placesEndedOf(short.PlacesEnded))
	s.alone(short, s.member(courierClericID, cleric...), s.others())

	rested, err := LongRest(s.ctx, &LongRestInput{Character: s.member(heroID).Character,
		Others: []Participant{s.member(allyID), s.member(courierClericID, cleric...)}, Game: s.game, Places: places})
	s.Require().NoError(err)
	s.Empty(rested.DirtyPlaces, "another's rest keeps it")
	s.Empty(rested.PlacesEnded)
}

// TestAFightsEndKeepsTheFog: the cleric's fight ends; spell_lasting is a
// count on her clock, not the fight's, so it holds, and the place with it.
func (s *PlacesTestSuite) TestAFightsEndKeepsTheFog() {
	places, areas, cleric := s.clericsFog()
	machine, err := NewBoundary(&BoundaryInput{Crossed: []encounter.Boundary{turn(encounter.CombatEnded, courierClericID)}})
	s.Require().NoError(err)
	out, err := s.run(machine, dice.NewRoller(), s.placesWorld(outside, areas...), places, s.party(nil, nil, cleric[1:])...)
	s.Require().NoError(err)
	s.Empty(out.DirtyPlaces, "the fog stands")
	s.Empty(out.ClosedAreas)
	s.Empty(out.PlacesEnded)
}

// TestACastersDepartureClosesTheFog: the cleric leaves the run; what she
// held comes off, her link ends, and the place empties.
func (s *PlacesTestSuite) TestACastersDepartureClosesTheFog() {
	places, _, cleric := s.clericsFog()
	out, err := Depart(s.ctx, &DepartInput{
		Character: s.member(courierClericID, cleric...).Character, Others: s.others(), Game: s.game, Places: places,
	})
	s.Require().NoError(err)
	s.Equal([]Place{{ID: "fog-1"}}, out.DirtyPlaces)
	s.Equal([][3]string{fogEnded(DepartedReason)}, placesEndedOf(out.PlacesEnded), "told with the departure's reason")
	s.alone(out, s.member(courierClericID, cleric...), s.others())

	stays, err := Depart(s.ctx, &DepartInput{Character: s.member(heroID).Character,
		Others: []Participant{s.member(allyID), s.member(courierClericID, cleric...)}, Game: s.game, Places: places})
	s.Require().NoError(err)
	s.Empty(stays.DirtyPlaces, "another's departure keeps it")
}

// TestACheckOrASaveThatEndsTheHoldClosesTheFog: the cleric holds letgo,
// which lets her concentration go on her check or her save: a check (also
// one that then pauses at Guidance's die), a skill roll and a saving throw
// each end her hold and empty the place; handed no places, the save is
// refused, naming the place her hold reaches.
func (s *PlacesTestSuite) TestACheckOrASaveThatEndsTheHoldClosesTheFog() {
	places, _, cleric := s.clericsFog()
	holding := func() Participant { return s.member(courierClericID, append(cleric, status.Data{ID: "letgo"})...) }

	check, err := MakeCheck(s.ctx, &CheckInput{
		Character: holding().Character, Others: s.others(), Game: s.game, Places: places,
		Approaches: []encounter.CheckApproach{route(skills.Perception, 10)}, Roller: &facesRoller{faces: []int{10}},
		Chooser: declineEveryOffer{},
	})
	s.Require().NoError(err)
	s.Require().Nil(check.Posed)
	s.Equal([]Place{{ID: "fog-1"}}, check.DirtyPlaces, "a check")
	s.Equal([][3]string{fogEnded(string(status.ReasonConcentrationBroken))}, placesEndedOf(check.PlacesEnded))
	s.alone(check, holding(), s.others())

	posed, err := MakeCheck(s.ctx, &CheckInput{
		Character: s.member(courierClericID, append(cleric, status.Data{ID: "letgo"}, status.Data{ID: "guided"})...).Character,
		Others:    s.others(), Game: s.game, Places: places,
		Approaches: []encounter.CheckApproach{route(skills.Perception, 10)}, Roller: &facesRoller{faces: []int{3}},
	})
	s.Require().NoError(err)
	s.Require().NotNil(posed.Posed, "Guidance's die is offered after the hold let go")
	s.Equal([]Place{{ID: "fog-1"}}, posed.DirtyPlaces, "a paused check tells the place it emptied")
	s.Equal([][3]string{fogEnded(string(status.ReasonConcentrationBroken))}, placesEndedOf(posed.PlacesEnded))

	skill, err := RollSkill(s.ctx, &SkillRollInput{
		Character: holding().Character, Others: s.others(), Game: s.game, Places: places,
		Skill: string(skills.Perception), Roller: &facesRoller{faces: []int{10}},
	})
	s.Require().NoError(err)
	s.Equal([]Place{{ID: "fog-1"}}, skill.DirtyPlaces, "a skill roll")
	s.Equal([][3]string{fogEnded(string(status.ReasonConcentrationBroken))}, placesEndedOf(skill.PlacesEnded))

	save, err := RollSave(s.ctx, &SaveRollInput{
		Character: holding().Character, Others: s.others(), Game: s.game, Places: places,
		Ability: abilities.CON, Roller: &facesRoller{faces: []int{10}},
	})
	s.Require().NoError(err)
	s.Equal([]Place{{ID: "fog-1"}}, save.DirtyPlaces, "a saving throw")
	s.Equal([][3]string{fogEnded(string(status.ReasonConcentrationBroken))}, placesEndedOf(save.PlacesEnded))

	none, err := RollSave(s.ctx, &SaveRollInput{
		Character: holding().Character, Others: s.others(), Game: s.game,
		Ability: abilities.CON, Roller: &facesRoller{faces: []int{10}},
	})
	s.Require().ErrorIs(err, ErrHolderNotHandedIn, "her hold reaches the place, which must be handed in")
	s.Require().ErrorContains(err, "fog-1")
	s.Nil(none)
}

// TestEveryEntryLoadsItsPlaces: a place named with a participant's id is
// refused by every entry that takes places, so each loads them.
func (s *PlacesTestSuite) TestEveryEntryLoadsItsPlaces() {
	bad := []Place{{ID: heroID}}
	hero := func() Participant { return s.member(heroID, status.Data{ID: "marker"}) }
	others := []Participant{s.member(allyID), s.member(courierClericID, status.Data{ID: "marker"})}
	for name, call := range map[string]func() error{
		"long rest": func() error {
			_, err := LongRest(s.ctx, &LongRestInput{Character: hero().Character, Others: others, Game: s.game, Places: bad})
			return err
		},
		"short rest": func() error {
			_, err := ShortRest(s.ctx, &ShortRestInput{Character: hero().Character, Others: others, Game: s.game, Places: bad})
			return err
		},
		"departure": func() error {
			_, err := Depart(s.ctx, &DepartInput{Character: hero().Character, Others: others, Game: s.game, Places: bad})
			return err
		},
		"check": func() error {
			_, err := MakeCheck(s.ctx, &CheckInput{Character: hero().Character, Others: others, Game: s.game, Places: bad,
				Approaches: []encounter.CheckApproach{route(skills.Perception, 10)}, Roller: &facesRoller{faces: []int{10}}})
			return err
		},
		"resumed check": func() error {
			_, err := ResumeCheck(s.ctx, &CheckResumeInput{Pause: s.checkPause(others), Answer: Decline(),
				Character: hero().Character, Others: others, Game: s.game, Places: bad})
			return err
		},
		"skill roll": func() error {
			_, err := RollSkill(s.ctx, &SkillRollInput{Character: hero().Character, Others: others, Game: s.game, Places: bad,
				Skill: string(skills.Perception), Roller: &facesRoller{faces: []int{10}}})
			return err
		},
		"saving throw": func() error {
			_, err := RollSave(s.ctx, &SaveRollInput{Character: hero().Character, Others: others, Game: s.game, Places: bad,
				Ability: abilities.CON, Roller: &facesRoller{faces: []int{10}}})
			return err
		},
	} {
		err := call()
		s.Require().ErrorIs(err, ErrBadParticipant, name)
		s.ErrorContains(err, "participant's id", name)
	}
}

// checkPause is the hero's Perception check on a 3 holding Guidance, with
// nobody to choose: the statuses path's pause a resumed check takes up.
func (s *PlacesTestSuite) checkPause(others []Participant) Pause {
	out, err := MakeCheck(s.ctx, &CheckInput{Character: s.member(heroID, status.Data{ID: "guided"}).Character,
		Others: others, Game: s.game,
		Approaches: []encounter.CheckApproach{route(skills.Perception, 10)}, Roller: &facesRoller{faces: []int{3}}})
	s.Require().NoError(err)
	s.Require().NotNil(out.Posed, "Guidance's die is offered")
	return *out.Posed
}

// TestAPlacesCountedStatusLapsesThroughTheBoundary: the cleric's Fog
// Cloud, its place given the burning floor (2d6 at DC 13 for 3 rounds)
// in fog_cloud's stead, opens the place under the cast's link; the
// floor's burns count begins on the place, keyed by the place's id. Its
// lapse, through the boundary's own door, ends the floor (expired) and
// closes the place.
func (s *PlacesTestSuite) TestAPlacesCountedStatusLapsesThroughTheBoundary() {
	d := spells.CastDefinition(spells.CastDefinitionInput{Spell: spells.FogCloud, SpellSaveDC: castStatusDC})
	s.Require().NotNil(d)
	d.Cast.Area.Place.Status = combatActions.StatusGiving{ID: "burning_floor", With: map[string]any{"dice": "2d6", "dc": 13, "rounds": 3}}
	machine, err := NewAction(&ActionInput{ApplicationID: "fog-1", Definition: *d, AttackerID: courierClericID,
		AreaCenter: &floorCentre, Roller: dice.NewRoller(), StaleTargetPolicy: StaleTargetRefuse})
	s.Require().NoError(err)
	cast, err := s.run(machine, dice.NewRoller(), s.placesWorld(outside), nil, s.party(nil, nil, nil)...)
	s.Require().NoError(err)
	s.Equal(map[string]string{"burning_floor": "fog-1"}, placeHolds(cast, "fog-1"))
	reads, err := s.game.ReadsLink("burning_floor")
	s.Require().NoError(err)
	s.Require().True(reads, "precondition: the floor gives scorched under its link")
	s.Equal("fog-1", placeStatus(cast, "fog-1", "burning_floor").With[status.LinkHole],
		"the floor reads its link, so the cast's is filled (rpg-project#2040)")
	var counted []StatusRoundCountChange
	for _, c := range cast.StatusRoundCountChanges {
		if c.Member == "fog-1" {
			counted = append(counted, c)
		}
	}
	s.Require().Len(counted, 1, "the floor's count begins on the place")
	s.Equal("fog-1", counted[0].ApplicationID)
	s.Equal("burns", counted[0].CountName)
	s.Equal(3, counted[0].Rounds)

	places, areas := placesAfter(nil, cast), areasOf(nil, cast)
	lapse, err := NewBoundary(&BoundaryInput{Lapses: []Lapse{{Member: "fog-1", ApplicationID: "fog-1", CountName: "burns"}}})
	s.Require().NoError(err)
	out, err := s.run(lapse, dice.NewRoller(), s.placesWorld(outside, areas...), places,
		s.party(nil, nil, statusesOf(cast, courierClericID)[1:])...)
	s.Require().NoError(err)
	s.Equal([]Place{{ID: "fog-1"}}, out.DirtyPlaces)
	s.Equal([]string{"fog-1"}, out.ClosedAreas)
	s.Equal([][3]string{{"fog-1", ref("burning_floor"), "expired"}}, placesEndedOf(out.PlacesEnded))
}

// TestARestWithoutTheFogIsRefused: the cleric keeps Fog Cloud up and
// rests with the place not passed in. Her hold names the place it reached
// ([status.ReachOf]), so the rest, which ends her spell, is refused naming
// the place, and her record does not move.
func (s *PlacesTestSuite) TestARestWithoutTheFogIsRefused() {
	_, _, cleric := s.clericsFog()
	held := s.member(courierClericID, cleric...).Character
	s.Require().True(slices.ContainsFunc(cleric, func(d status.Data) bool {
		return d.ID == status.ConcentratingID && slices.Contains(d.Marks, status.ReachPrefix+"place:fog-1")
	}), "the cast marked its hold with the place: %+v", cleric)
	before, err := json.Marshal(held)
	s.Require().NoError(err)

	out, err := ShortRest(s.ctx, &ShortRestInput{Character: held, Others: s.others(), Game: s.game})
	s.Require().ErrorIs(err, ErrHolderNotHandedIn)
	var missing *HolderNotHandedInError
	s.Require().ErrorAs(err, &missing)
	s.Equal([]string{"fog-1"}, missing.Missing)
	s.Equal([]string{courierClericID}, missing.Givers)
	s.Equal("fog-1", missing.Link)
	s.Nil(out)
	after, err := json.Marshal(held)
	s.Require().NoError(err)
	s.JSONEq(string(before), string(after), "the caller's record must not move")
}

// TestAnEmptiedPlaceLeavesTheReach: the burning floor in the fog's stead
// lapses by its own rule at the boundary and the place empties, while the
// ally still holds a status under the cast's link, so the cleric's hold
// stands. In that same call her statuses stop naming the place and still
// name the ally, so a later rest handed the ally and no places is not
// refused, and ends the ally's share.
func (s *PlacesTestSuite) TestAnEmptiedPlaceLeavesTheReach() {
	d := spells.CastDefinition(spells.CastDefinitionInput{Spell: spells.FogCloud, SpellSaveDC: castStatusDC})
	s.Require().NotNil(d)
	d.Cast.Area.Place.Status = combatActions.StatusGiving{ID: "burning_floor", With: map[string]any{"dice": "2d6", "dc": 13, "rounds": 3}}
	machine, err := NewAction(&ActionInput{ApplicationID: "fog-1", Definition: *d, AttackerID: courierClericID,
		AreaCenter: &floorCentre, Roller: dice.NewRoller(), StaleTargetPolicy: StaleTargetRefuse})
	s.Require().NoError(err)
	cast, err := s.run(machine, dice.NewRoller(), s.placesWorld(outside), nil, s.party(nil, nil, nil)...)
	s.Require().NoError(err)
	reaches := func(held []status.Data, who string) bool {
		return slices.ContainsFunc(held, func(d status.Data) bool { return slices.Contains(d.Marks, status.ReachPrefix+who) })
	}
	s.Require().True(reaches(statusesOf(cast, courierClericID), "place:fog-1"), "the cast marked the place")

	// The ally's share under the same link, and the hold's mark for it.
	share := status.Data{ID: "baned", Link: "fog-1", With: map[string]any{status.GiverHole: courierClericID}}
	var cleric []status.Data
	for _, held := range statusesOf(cast, courierClericID)[1:] {
		if held.Link == "fog-1" {
			held.Marks = append(slices.Clone(held.Marks), status.ReachPrefix+"member:"+allyID)
		}
		cleric = append(cleric, held)
	}

	lapse, err := NewBoundary(&BoundaryInput{Lapses: []Lapse{{Member: "fog-1", ApplicationID: "fog-1", CountName: "burns"}}})
	s.Require().NoError(err)
	out, err := s.run(lapse, dice.NewRoller(), s.placesWorld(outside, areasOf(nil, cast)...), placesAfter(nil, cast),
		s.party(nil, []status.Data{share}, cleric)...)
	s.Require().NoError(err)
	s.Equal([]string{"fog-1"}, out.ClosedAreas)
	after := statusesOf(out, courierClericID)
	s.Require().True(slices.ContainsFunc(after, func(d status.Data) bool { return d.ID == status.ConcentratingID }),
		"the ally's share keeps the hold: %+v", after)
	s.False(reaches(after, "place:fog-1"), "no status of hers names the emptied place: %+v", after)
	s.True(reaches(after, "member:"+allyID), "the ally is still reached")

	rest, err := ShortRest(s.ctx, &ShortRestInput{
		Character: s.member(courierClericID, append([]status.Data{{ID: "marker"}}, after...)...).Character,
		Others:    []Participant{s.member(heroID), s.member(allyID, share)}, Game: s.game,
	})
	s.Require().NoError(err, "a rest without the place it emptied is not refused")
	s.Require().Len(rest.DirtyCharacters, 1)
	s.Equal(allyID, rest.DirtyCharacters[0].ID)
	s.Empty(rest.DirtyCharacters[0].Statuses, "the rest ended the ally's share with the hold")
}
