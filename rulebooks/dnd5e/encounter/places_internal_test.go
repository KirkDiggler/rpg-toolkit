// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

// places_internal_test.go pins AN AUTHORED PLACE (places.go): a stretch of
// floor that holds a status while it stands. It stands from the start or when
// a row or a state names it; the encounter returns every opening and closing
// to the host and gives no status itself (C1). Internal, because the live due
// list and the runtime areas are the composition's own.

import (
	"context"
	"encoding/json"
	"math"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

const (
	plSmoke   = "chapel-smoke"
	plFire    = "pit-fire"
	plLight   = "light-the-pit"
	plDouse   = "douse-the-pit"
	plBrazier = PropID("brazier")
)

type PlacesSuite struct {
	suite.Suite
}

func TestPlacesSuite(t *testing.T) { suite.Run(t, new(PlacesSuite)) }

// places is the hall's two places: smoke standing from the start, away from
// alice and the guard, and a fire pit standing only when named.
func (s *PlacesSuite) places() []PlaceInput {
	return []PlaceInput{
		{ID: plSmoke, Name: "Chapel smoke", Cells: []spatial.Position{{X: 7, Y: 1}, {X: 8, Y: 2}}, Holds: "heavily-obscured",
			Ref: "dnd5e:conditions:heavily-obscured", Opens: PlaceOpensAtLaunch},
		{ID: plFire, Name: "Burning pit", Cells: []spatial.Position{{X: 5, Y: 3}}, Holds: "burning", Ref: "dnd5e:conditions:burning",
			Opens: PlaceOpensWhenNamed, UntilRounds: 3},
	}
}

// setup is the posted hall with the places, a guard whose lines light and
// douse the pit, and a brazier whose deed lights it.
func (s *PlacesSuite) setup(outcomes map[string][]Consequence) *SetupInput {
	t := s.T()
	rows := []Answer{{Weight: 1, Say: "So be it."}}
	guard := soGuardIn(t, outcomes,
		Option{ID: plLight, Say: "Light the pit.", Success: rows, Grants: []RowGrant{{Row: 0, Consequence: Consequence{OpenPlace: plFire}}}},
		Option{ID: plDouse, Say: "Douse the pit.", Success: rows, Grants: []RowGrant{{Row: 0, Consequence: Consequence{ClosePlace: plFire}}}},
	)
	in := postedSetup(everyoneSeesTheWholeMap{}, guard)
	no := false
	in.Field.Props = []PropInput{{
		ID: plBrazier, Ref: "dnd5e:props:test:brazier", At: spatial.Position{X: 1, Y: 2},
		BlocksMovement: &no, BlocksLineOfSight: &no,
		Options: []Option{{ID: "tip", Do: "You tip the brazier into the pit.", Success: []Answer{{Weight: 1}},
			Grants: []RowGrant{{Row: 0, Consequence: Consequence{OpenPlace: plFire}}}}},
	}}
	in.Field.Places = s.places()
	return in
}

func (s *PlacesSuite) open(outcomes map[string][]Consequence) *Encounter {
	enc, err := NewEncounter(s.setup(outcomes))
	s.Require().NoError(err)
	return enc
}

func (s *PlacesSuite) say(enc *Encounter, line string) *SpeakOutput {
	out, err := enc.Speak(context.Background(), &SpeakInput{
		Range: rsReach, Actor: "alice", Target: soGuard, OptionID: line, Roller: wakeRollsOne{},
		Revision: enc.noteRevision(soGuard, "alice"),
	})
	s.Require().NoError(err)
	return out
}

func (s *PlacesSuite) TestALaunchPlaceStandsFromTheStart() {
	enc := s.open(nil)

	s.True(enc.PlaceStands(plSmoke), "the smoke stands from the start")
	s.False(enc.PlaceStands(plFire), "the pit stands only when named")
	area := enc.sightAreas[plSmoke]
	s.Equal(SightArea{ID: plSmoke, SourceKind: AreaSourcePlace, SourceID: plSmoke, Name: "Chapel smoke", Ref: "dnd5e:conditions:heavily-obscured", Told: "Chapel smoke",
		Cells: canonicalCells([]spatial.Position{enc.field.cellAt(spatial.Position{X: 7, Y: 1}), enc.field.cellAt(spatial.Position{X: 8, Y: 2})})}, area)
	s.True(enc.inSightArea(area, enc.field.cellAt(spatial.Position{X: 7, Y: 1})))
	s.False(enc.inSightArea(area, enc.field.cellAt(spatial.Position{X: 1, Y: 1})), "alice is not in the smoke")
}

// A standing place is the same runtime place a cast opens: smoke over alice
// veils her from the guard she speaks to.
func (s *PlacesSuite) TestAStandingPlaceVeilsSight() {
	in := s.setup(nil)
	in.Field.Places[0].Cells = []spatial.Position{{X: 1, Y: 1}}
	enc, err := NewEncounter(in)
	s.Require().NoError(err)

	_, err = enc.Speak(context.Background(), &SpeakInput{
		Range: rsReach, Actor: "alice", Target: soGuard, OptionID: plLight, Roller: wakeRollsOne{},
	})
	s.ErrorIs(err, ErrUnwitnessed, "the guard cannot see alice through the smoke")
}

func (s *PlacesSuite) TestAPlaceIsReadByItsID() {
	enc := s.open(nil)

	p, ok := enc.Place(plFire)
	s.Require().True(ok)
	s.Equal("burning", p.Holds)
	s.Equal(3, p.UntilRounds)
	_, ok = enc.Place("nowhere")
	s.False(ok)
}

func (s *PlacesSuite) TestTheHostOpensAndClosesAPlace() {
	enc := s.open(nil)

	opened, err := enc.OpenPlace(&OpenPlaceInput{Place: plFire})
	s.Require().NoError(err)
	s.True(opened)
	s.True(enc.PlaceStands(plFire))
	told := len(enc.ToData().Log.Entries)
	opened, err = enc.OpenPlace(&OpenPlaceInput{Place: plFire})
	s.Require().NoError(err)
	s.False(opened, "a place that stands is not opened again, and that is an answer")
	s.Equal(told, len(enc.ToData().Log.Entries), "and nothing is told")

	closed, err := enc.ClosePlace(&ClosePlaceInput{Place: plFire, Reason: "doused"})
	s.Require().NoError(err)
	s.True(closed)
	s.False(enc.PlaceStands(plFire))
	closed, err = enc.ClosePlace(&ClosePlaceInput{Place: plFire})
	s.Require().NoError(err)
	s.False(closed, "a place that does not stand is not closed, and that is an answer")
}

func (s *PlacesSuite) TestAPlaceTheSiteDoesNotHaveIsRefused() {
	enc := s.open(nil)

	_, err := enc.OpenPlace(&OpenPlaceInput{Place: "nowhere"})
	s.ErrorIs(err, ErrNoPlace)
	_, err = enc.ClosePlace(&ClosePlaceInput{Place: "nowhere"})
	s.ErrorIs(err, ErrNoPlace)
	_, err = enc.OpenPlace(nil)
	s.ErrorIs(err, ErrNilInput)
	_, err = enc.ClosePlace(nil)
	s.ErrorIs(err, ErrNilInput)
}

func (s *PlacesSuite) TestARowReturnsThePlaceItOpensAndClosesAndDoesNothing() {
	enc := s.open(nil)

	out := s.say(enc, plLight)
	s.Equal([]PlaceChange{{Place: plFire, Open: true}}, out.Places)
	s.Empty(out.Statuses, "the encounter gives no status")
	s.False(enc.PlaceStands(plFire), "the row returns the opening; the host opens the place")

	out = s.say(enc, plDouse)
	s.Equal([]PlaceChange{{Place: plFire}}, out.Places)
}

func (s *PlacesSuite) TestAPropsDeedReturnsThePlaceItOpens() {
	enc := s.open(nil)

	out, err := enc.Interact(&InteractInput{Range: rsReach, Actor: "alice", Prop: plBrazier, OptionID: "tip", Roller: wakeRollsOne{}})
	s.Require().NoError(err)
	s.Equal([]PlaceChange{{Place: plFire, Open: true}}, out.Places)
}

func (s *PlacesSuite) TestAStatesPlaceIsHeldDue() {
	enc := s.open(map[string][]Consequence{"wary": {{OpenPlace: plFire}}})
	s.False(enc.HasDuePlaces())

	soClaim(s.T(), enc, false)

	s.True(enc.HasDuePlaces())
	s.Equal([]DuePlace{{By: soGuard, State: "wary", Change: PlaceChange{Place: plFire, Open: true}}}, enc.TakeDuePlaces())
	s.False(enc.HasDuePlaces())
	s.Empty(enc.TakeDuePlaces(), "a second take hands over nothing")
	s.False(enc.PlaceStands(plFire), "held due, not opened")
}

func (s *PlacesSuite) TestAConsequenceNamingNoPlaceIsRefusedAtSetup() {
	for name, edit := range map[string]func(in *SetupInput){
		"a row": func(in *SetupInput) {
			in.Field.Props[0].Options[0].Grants[0].Consequence.OpenPlace = "nowhere"
		},
		"a state": func(in *SetupInput) {
			for i := range in.Members {
				if in.Members[i].ID == soGuard {
					in.Members[i].Outcomes = map[string][]Consequence{"wary": {{ClosePlace: "nowhere"}}}
				}
			}
		},
	} {
		s.Run(name, func() {
			in := s.setup(nil)
			edit(in)
			_, err := NewEncounter(in)
			s.ErrorIs(err, ErrNoPlace)
		})
	}
}

func (s *PlacesSuite) TestAConsequenceIsOneKind() {
	in := s.setup(nil)
	in.Field.Props[0].Options[0].Grants[0].Consequence.ClosePlace = plSmoke
	_, err := NewEncounter(in)
	s.ErrorContains(err, "two kinds")
}

func (s *PlacesSuite) TestAPlaceWrittenWronglyIsRefused() {
	floor := []spatial.Position{{X: 1, Y: 1}}
	for name, p := range map[string]PlaceInput{
		"no id":         {Cells: floor, Holds: "x", Ref: "dnd5e:conditions:x", Opens: PlaceOpensAtLaunch},
		"no status":     {ID: "a", Cells: floor, Ref: "dnd5e:conditions:x", Opens: PlaceOpensAtLaunch},
		"no ref":        {ID: "a", Cells: floor, Holds: "x", Opens: PlaceOpensAtLaunch},
		"a bare ref":    {ID: "a", Cells: floor, Holds: "x", Ref: "x", Opens: PlaceOpensAtLaunch},
		"no opens word": {ID: "a", Cells: floor, Holds: "x", Ref: "dnd5e:conditions:x", Opens: "sometimes"},
		"a count below": {ID: "a", Cells: floor, Holds: "x", Ref: "dnd5e:conditions:x", Opens: PlaceOpensAtLaunch, UntilRounds: -1},
		"no cells":      {ID: "a", Holds: "x", Ref: "dnd5e:conditions:x", Opens: PlaceOpensAtLaunch},
		"off the floor": {ID: "a", Cells: []spatial.Position{{X: 40, Y: 40}}, Holds: "x", Ref: "dnd5e:conditions:x", Opens: PlaceOpensAtLaunch},
		"half a cell":   {ID: "a", Cells: []spatial.Position{{X: 1.5, Y: 1}}, Holds: "x", Ref: "dnd5e:conditions:x", Opens: PlaceOpensAtLaunch},
	} {
		s.Run(name, func() {
			in := s.setup(nil)
			in.Field.Props[0].Options = nil
			in.Field.Places = []PlaceInput{p}
			_, err := NewEncounter(in)
			s.ErrorIs(err, ErrNoPlace)
		})
	}
	s.Run("two of one id", func() {
		in := s.setup(nil)
		in.Field.Places = append(in.Field.Places, in.Field.Places[0])
		_, err := NewEncounter(in)
		s.ErrorIs(err, ErrNoPlace)
	})
}

func (s *PlacesSuite) TestThePlacesSurviveTheSavedForm() {
	in := s.setup(nil)
	enc, err := NewEncounter(in)
	s.Require().NoError(err)
	_, err = enc.ClosePlace(&ClosePlaceInput{Place: plSmoke, Reason: "cleared"})
	s.Require().NoError(err)
	_, err = enc.OpenPlace(&OpenPlaceInput{Place: plFire})
	s.Require().NoError(err)

	raw, err := json.Marshal(enc.ToData())
	s.Require().NoError(err)
	var data EncounterData
	s.Require().NoError(json.Unmarshal(raw, &data))
	loaded, err := LoadEncounter(&LoadEncounterInput{Data: data, Capabilities: in.Capabilities})
	s.Require().NoError(err)

	s.False(loaded.PlaceStands(plSmoke), "a launch place closed in the run stays closed: load does not reopen it")
	s.True(loaded.PlaceStands(plFire))
	p, ok := loaded.Place(plFire)
	s.Require().True(ok)
	s.Equal(s.places()[1], p)
}

// A place and a caster of one id are two owners: closing the place never
// ends the caster's cloud, and the caster's ending never closes the place.
func (s *PlacesSuite) TestAPlaceAndACasterOfOneIDOwnTheirOwnAreas() {
	in := s.setup(nil)
	in.Field.Places[1].ID = string(soGuard)
	in.Members[1].Options[1].Grants[0].Consequence.OpenPlace = string(soGuard)
	in.Members[1].Options[2].Grants[0].Consequence.ClosePlace = string(soGuard)
	in.Field.Props[0].Options[0].Grants[0].Consequence.OpenPlace = string(soGuard)
	enc, err := NewEncounter(in)
	s.Require().NoError(err)
	cloud := &SightAreaInput{ID: string(soGuard) + "/concentration", SourceID: string(soGuard), Cells: []spatial.Position{{X: 9, Y: 4}}}

	s.Require().NoError(enc.AddSightArea(cloud))
	_, err = enc.OpenPlace(&OpenPlaceInput{Place: string(soGuard)})
	s.Require().NoError(err)
	closed, err := enc.ClosePlace(&ClosePlaceInput{Place: string(soGuard)})
	s.Require().NoError(err)
	s.True(closed)
	s.Contains(enc.sightAreas, cloud.ID, "closing the place left the guard's cloud standing")
	s.Equal(AreaSourceMember, enc.sightAreas[cloud.ID].SourceKind, "an input of no kind is a member's")

	_, err = enc.OpenPlace(&OpenPlaceInput{Place: string(soGuard)})
	s.Require().NoError(err)
	removed, err := enc.RemoveSightArea(&RemoveSightAreaInput{SourceID: string(soGuard)})
	s.Require().NoError(err)
	s.True(removed)
	s.NotContains(enc.sightAreas, cloud.ID)
	s.True(enc.PlaceStands(string(soGuard)), "the guard's ending left the place standing")

	_, err = enc.RemoveSightArea(&RemoveSightAreaInput{SourceKind: "weather", SourceID: string(soGuard)})
	s.ErrorIs(err, ErrInvalidData, "an owner of no kind is refused")
}

// A member's area already open under a place's id is a clash, refused rather
// than answered quietly: the place does not stand, so opening it is not a
// no-op.
func (s *PlacesSuite) TestAPlaceWhoseIDAMembersAreaHoldsIsRefused() {
	enc := s.open(nil)
	s.Require().NoError(enc.AddSightArea(&SightAreaInput{ID: plFire, SourceID: "alice", Cells: []spatial.Position{{X: 9, Y: 4}}}))

	opened, err := enc.OpenPlace(&OpenPlaceInput{Place: plFire})
	s.ErrorIs(err, ErrInvalidData)
	s.False(opened)
	s.False(enc.PlaceStands(plFire))
}

// WHAT A PLACE'S GIVING FILLS IN IS ITS OWN (rpg-project#1932): the place
// carries its status's `with` through the saved form unread, and the copy
// [Encounter.Place] hands out shares nothing with the encounter's.
func (s *PlacesSuite) TestAPlacesWithSurvivesTheSavedFormAndIsItsOwn() {
	in := s.setup(nil)
	in.Field.Places[1].With = map[string]any{"region": "region-pit", "words": []any{"hot"}}
	enc, err := NewEncounter(in)
	s.Require().NoError(err)
	in.Field.Places[1].With["region"] = "changed after setup"

	raw, err := json.Marshal(enc.ToData())
	s.Require().NoError(err)
	var data EncounterData
	s.Require().NoError(json.Unmarshal(raw, &data))
	loaded, err := LoadEncounter(&LoadEncounterInput{Data: data, Capabilities: in.Capabilities})
	s.Require().NoError(err)

	p, ok := loaded.Place(plFire)
	s.Require().True(ok)
	s.Equal(map[string]any{"region": "region-pit", "words": []any{"hot"}}, p.With, "carried through the save, not the caller's later edit")
	p.With["words"].([]any)[0] = "cold"
	again, _ := loaded.Place(plFire)
	s.Equal([]any{"hot"}, again.With["words"], "the copy handed out shares no list with the encounter's")
	smoke, _ := loaded.Place(plSmoke)
	s.Nil(smoke.With, "a place with no `with` fills nothing")
}

func (s *PlacesSuite) TestAPlacesWithJSONCannotWriteIsRefused() {
	for name, with := range map[string]map[string]any{
		"a blank hole": {" ": "x"},
		"a NaN":        {"dc": math.NaN()},
	} {
		s.Run(name, func() {
			in := s.setup(nil)
			in.Field.Places[1].With = with
			_, err := NewEncounter(in)
			s.ErrorIs(err, ErrNoPlace)
		})
	}
}
