// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"encoding/json"
	"maps"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// An author places fog or fire in a room (the areas proposal's addendum 2):
// a burning floor and a bank of smoke written in an author's words,
// compiled, and played through the burning floor's stories (A3) by a
// small courier for one place and the creatures in it.

// authoredFloor is a burning floor in an author's words: whoever steps
// in, or starts a turn in it (or, outside a fight, stands in it at a
// world round), makes a Dexterity save against 13 and takes 2d6 fire, half
// on a success; it goes out when doused.
const authoredFloor = `{"name":"Burning floor",
 "occupants":{"on":["entered","turn starts"],"damage":{"dice":"2d6","type":"fire"},
   "save":{"ability":"dexterity","dc":13,"success":"half"}},
 "maintenance":[{"ends_on":"doused"}]}`

// authoredSmoke is a bank of smoke: nothing is seen through it.
const authoredSmoke = `{"name":"Smoke","obscures":"heavy","maintenance":[{"ends_on":"run"}]}`

// floorID and pitID are the floor's status and the place that holds it.
const (
	floorID = "burning-floor"
	pitID   = "burning-pit"
)

type PlacesAuthoredSuite struct {
	suite.Suite
	game *status.Game
}

func TestPlacesAuthoredSuite(t *testing.T) { suite.Run(t, new(PlacesAuthoredSuite)) }

func (s *PlacesAuthoredSuite) SetupTest() {
	shapes := map[string]json.RawMessage{}
	for id, doc := range map[string]string{floorID: authoredFloor, "smoke": authoredSmoke} {
		out, err := status.CompileStatus(&status.CompileInput{ID: id, Status: json.RawMessage(doc), AllowUnreleased: true})
		s.Require().NoError(err, id)
		maps.Copy(shapes, out.Statuses)
	}
	s.Require().Contains(shapes, floorID+status.TouchedSuffix, "occupants writes the marker beside the floor")
	g, err := status.RulebookGame().WithShapes(shapes)
	s.Require().NoError(err)
	s.Require().Empty(g.Check())
	s.game = g
}

// pitBench is a courier for one place (the pit) holding the floor, and
// the creatures in it: it gives the marker the place's steps apply to
// the occupant, as the courier records a place's giving (its giver and
// what it came from are the place), rolls each save from the bench's
// rolls, and keeps the world clock's counts for a creature outside a
// fight.
type pitBench struct {
	r        *require.Assertions
	game     *status.Game
	place    status.Held
	held     map[string]status.Held
	rolls    map[string][]int
	dealt    map[string][]status.DealDamage
	running  map[string]map[string]int
	fighting bool
	gone     []effects.Gone
}

func (s *PlacesAuthoredSuite) bench(fighting bool) *pitBench {
	b := &pitBench{r: s.Require(), game: s.game, held: map[string]status.Held{}, rolls: map[string][]int{},
		dealt: map[string][]status.DealDamage{}, running: map[string]map[string]int{}, fighting: fighting}
	floor := given(s.T(), s.game, floorID, map[string]any{status.FromHole: status.OriginOfPlace(pitID).String()})
	dos, place, _ := took(s.T(), nil, floor)
	s.Empty(dos, "the floor does nothing as it is placed")
	b.place = place
	return b
}

// occupant is the pit hearing subject for who, an occupant event.
func (b *pitBench) occupant(subject effects.Subject, who string) {
	dos, after, gone := b.place.Hear(event(subject, facts{status.FacetForced: status.No}))
	b.place, b.gone = after, append(b.gone, gone...)
	for _, do := range dos {
		apply, ok := do.(status.Apply)
		b.r.True(ok, "a place's step here is an apply: %v", do)
		b.r.Equal(status.PartOccupant, apply.To)
		given, err := b.game.Give(&status.GiveInput{ID: apply.Status,
			With: map[string]any{status.GiverHole: pitID, status.FromHole: status.OriginOfPlace(pitID).String()}})
		b.r.NoError(err)
		dos, after, _, err := b.held[who].Take(given.Status)
		b.r.NoError(err)
		b.held[who] = after
		b.carry(who, dos)
	}
}

// hear is who hearing subject with f.
func (b *pitBench) hear(who string, subject effects.Subject, f facts) {
	dos, after, _ := b.held[who].Hear(event(subject, f))
	b.held[who] = after
	b.carry(who, dos)
}

// carry does what dos say for who.
func (b *pitBench) carry(who string, dos []status.Do) {
	for _, do := range dos {
		switch do := do.(type) {
		case status.AskSave:
			b.r.NotEmpty(b.rolls[who], "%s is asked a save and the bench has no roll", who)
			roll := b.rolls[who][0]
			b.rolls[who] = b.rolls[who][1:]
			result := status.Failed
			if roll >= do.DC {
				result = status.Passed
			}
			b.hear(who, status.SaveResult, facts{status.FacetSave: result, status.FacetFor: do.For})
		case status.DealDamage:
			b.dealt[who] = append(b.dealt[who], do)
		case status.Count:
			if do.OutsideFight && b.fighting {
				continue
			}
			if b.running[who] == nil {
				b.running[who] = map[string]int{}
			}
			b.running[who][do.Name] = do.Rounds
		default:
			b.r.Failf("unexpected step", "%s: %v", who, do)
		}
	}
}

// lapse is the world clock's counts going down by a round, each run out
// lapsing at its holder.
func (b *pitBench) lapse() {
	for _, who := range slices.Sorted(maps.Keys(b.running)) {
		for _, name := range slices.Sorted(maps.Keys(b.running[who])) {
			b.running[who][name]--
			if b.running[who][name] > 0 {
				continue
			}
			delete(b.running[who], name)
			b.hear(who, status.Lapsed, facts{status.FacetCount: effects.Value(name), status.FacetHalved: status.No})
		}
	}
}

// worldRound is a round of the world passing outside a fight, in the
// host's order (OccupantRound's contract): the counts lapse, then the pit
// hears OccupantRound for each creature inside.
func (b *pitBench) worldRound(inside ...string) {
	b.lapse()
	for _, who := range inside {
		b.occupant(status.OccupantRound, who)
	}
}

var (
	burn  = status.DealDamage{Dice: "2d6", Type: status.Fire, To: "holder"}
	singe = status.DealDamage{Dice: "2d6", Half: true, Type: status.Fire, To: "holder"}
)

func (s *PlacesAuthoredSuite) TestSteppingInBurnsOnceATurn() {
	b := s.bench(true)
	b.rolls["kara"] = []int{4, 5}
	b.occupant(status.Entered, "kara")
	s.Equal([]status.DealDamage{burn}, b.dealt["kara"], "a failed save takes the dice")
	s.Equal([]string{floorID + status.TouchedSuffix}, heldNames(b.held["kara"]))

	b.occupant(status.Entered, "kara")
	s.Len(b.dealt["kara"], 1, "stepping out and in again the same turn asks nothing")

	b.hear("kara", status.OtherTurnEnd, nil)
	s.Empty(b.held["kara"], "any turn's end lets the next one in")
	b.occupant(status.OccupantTurnStart, "kara")
	s.Equal([]status.DealDamage{burn, burn}, b.dealt["kara"], "starting a turn in it burns again")
}

func (s *PlacesAuthoredSuite) TestASuccessTakesHalf() {
	b := s.bench(true)
	b.rolls["kara"] = []int{15}
	b.occupant(status.Entered, "kara")
	s.Equal([]status.DealDamage{singe}, b.dealt["kara"])
}

// Outside a fight it burns at each world round as well as stepping in:
// two rounds running, each burns, because the round's counts lapse
// before the place hears OccupantRound.
func (s *PlacesAuthoredSuite) TestOutsideAFightItBurnsEveryWorldRound() {
	b := s.bench(false)
	b.rolls["kara"] = []int{1, 1, 1}
	b.occupant(status.Entered, "kara")
	s.Len(b.dealt["kara"], 1)
	s.Equal(map[string]int{"touched": 1}, b.running["kara"], "outside a fight the marker counts a world round")

	b.worldRound("kara")
	s.Len(b.dealt["kara"], 2, "the first round burns")
	b.worldRound("kara")
	s.Len(b.dealt["kara"], 3, "and the second, running")
}

// The order is the contract: raised before the counts lapse, the marker
// from the round before is still held, the giving gives nothing, and the
// floor would burn every other round.
func (s *PlacesAuthoredSuite) TestRaisedBeforeTheCountsLapseTheRoundBurnsNothing() {
	b := s.bench(false)
	b.rolls["kara"] = []int{1}
	b.occupant(status.Entered, "kara")
	b.occupant(status.OccupantRound, "kara")
	s.Len(b.dealt["kara"], 1, "the marker still held refuses the round's giving")
}

func (s *PlacesAuthoredSuite) TestDousedPutsItOut() {
	b := s.bench(true)
	dos, after, gone := b.place.Hear(event(status.Doused, nil))
	s.Empty(dos)
	s.Empty(after)
	s.Require().Len(gone, 1)
	s.Equal(status.ReasonDoused, gone[0].Why)
}

func (s *PlacesAuthoredSuite) TestTheMarkerIsBookkeepingAndRecordsThePlace() {
	marker := floorID + status.TouchedSuffix
	s.True(status.IsBookkeeping(marker))
	place, ok := status.TouchedStatusOf(marker)
	s.True(ok)
	s.Equal(floorID, place)
	_, ok = status.TouchedStatusOf(status.TouchedSuffix)
	s.False(ok, "the suffix alone is not a marker")
	for _, st := range status.Rulebook() {
		_, ok := status.TouchedStatusOf(st.Name)
		s.False(ok, st.Name)
	}

	b := s.bench(true)
	b.rolls["kara"] = []int{20}
	b.occupant(status.Entered, "kara")
	data, err := status.ToData(b.held["kara"][0])
	s.Require().NoError(err)
	from, ok, err := status.FromOf(data)
	s.Require().NoError(err)
	s.True(ok)
	s.Equal(status.OriginOfPlace(pitID), from)
	s.Equal(pitID, data.With[status.GiverHole])
}

func (s *PlacesAuthoredSuite) TestSmokeTakesSightAway() {
	smoke := given(s.T(), s.game, "smoke", nil)
	_, place, _ := took(s.T(), nil, smoke)
	veils, err := status.ReadVeils(map[string]status.Held{"kara": nil}, map[string]status.Held{"chapel": place})
	s.Require().NoError(err)
	feet, veiled := veils.Through("kara", "chapel")
	s.True(veiled)
	s.Zero(feet)
}

func (s *PlacesAuthoredSuite) TestOnlyAPlaceHoldsAPlacesStatus() {
	for id, want := range map[string]bool{
		floorID: true, "smoke": true, status.FogCloudID: true,
		floorID + status.TouchedSuffix: false, "prone": false, status.ConcentratingID: false,
	} {
		got, err := s.game.ForPlaces(id)
		s.Require().NoError(err, id)
		s.Equal(want, got, id)
	}
	_, err := s.game.ForPlaces("nowhere")
	s.ErrorIs(err, status.ErrNotInGame)
}

func (s *PlacesAuthoredSuite) TestAPlacesWordsAreRefusedWhereTheyDoNotBelong() {
	for doc, path := range map[string]string{
		`{"name":"X","obscures":"heavy","changes":[{"advantage":"checks"}],"maintenance":[{"ends_on":"run"}],"again":"refused"}`: "changes",
		`{"name":"X","obscures":"heavy","when_given":[{"heal":1}]}`:                                                              "when_given",
		`{"name":"X","obscures":"heavy","kept_by":"giver","maintenance":[{"ends_on":"run"}]}`:                                    "kept_by",
		`{"name":"X","obscures":"heavy"}`:                                                                                                                                             "maintenance",
		`{"name":"X","occupants":{"on":["entered"]},"maintenance":[{"ends_on":"run"}]}`:                                                                                               "occupants.damage",
		`{"name":"X","occupants":{"on":["entered"],"damage":{"dice":"2d7","type":"fire"}},"maintenance":[{"ends_on":"run"}]}`:                                                         "occupants.damage.dice",
		`{"name":"X","occupants":{"on":["entered"],"damage":{"dice":"21d6","type":"fire"}},"maintenance":[{"ends_on":"run"}]}`:                                                        "occupants.damage.dice",
		`{"name":"X","occupants":{"on":["left"],"damage":{"dice":"2d6","type":"fire"}},"maintenance":[{"ends_on":"run"}]}`:                                                            "occupants.on[0]",
		`{"name":"X","occupants":{"on":["entered"],"damage":{"dice":"2d6","type":"fire"},"save":{"ability":"dexterity","dc":13}},"maintenance":[{"ends_on":"run"}]}`:                  "occupants.save.success",
		`{"name":"X","occupants":{"on":["entered"],"damage":{"dice":"2d6","type":"fire"},"save":{"ability":"dexterity","dc":31,"success":"half"}},"maintenance":[{"ends_on":"run"}]}`: "occupants.save.dc",
		`{"name":"X","occupants":{"on":["entered"],"damage":{"dice":"2d6","type":"fire"},"burns":true},"maintenance":[{"ends_on":"run"}]}`:                                            "occupants.burns",
	} {
		_, err := status.CompileStatus(&status.CompileInput{ID: "x", Status: json.RawMessage(doc), AllowUnreleased: true})
		var refusal *status.Refusal
		s.Require().ErrorAs(err, &refusal, doc)
		s.Equal(path, refusal.Path, doc)
	}
}

func (s *PlacesAuthoredSuite) TestLightlyObscuredIsNotInTheShapeAndIsHeldBack() {
	doc := json.RawMessage(`{"name":"Haze","obscures":"light","maintenance":[{"ends_on":"run"}]}`)
	_, err := status.CompileStatus(&status.CompileInput{ID: "haze", Status: doc, AllowUnreleased: true})
	s.ErrorIs(err, status.ErrStatusGap, "not ruled: no veil is invented for it")
	_, err = status.CompileStatus(&status.CompileInput{ID: "haze", Status: doc})
	s.Require().ErrorIs(err, status.ErrBadStatus)
	s.ErrorContains(err, "built in the rules and not yet released to sites")
}

// A site writes a place's words: released, they compile above the line,
// and a world's list carries the floor and its marker, compiled as the
// entry's own, and plays them.
func (s *PlacesAuthoredSuite) TestAWorldsListPlacesTheFloorAndItsMarker() {
	for _, doc := range []string{authoredFloor, authoredSmoke} {
		_, err := status.CompileStatus(&status.CompileInput{ID: "x", Status: json.RawMessage(doc)})
		s.Require().NoError(err, "released to sites")
	}
	g, err := status.RulebookGame().WithWorld(map[string]json.RawMessage{
		floorID: json.RawMessage(authoredFloor), "smoke": json.RawMessage(authoredSmoke)})
	s.Require().NoError(err)
	s.True(g.Has(floorID+status.TouchedSuffix), "the marker is the floor's own entry")
	words := map[string]json.RawMessage{floorID: json.RawMessage(authoredFloor)}
	s.Empty(status.CheckWorld(words, floorID), "the floor checks whole, its marker with it")
	s.NotEmpty(status.CheckWorld(map[string]json.RawMessage{"pit-touched": json.RawMessage(authoredFloor)}, "pit-touched"),
		"a world entry may not take a marker's name")
	s.Empty(g.Unknown([]status.Data{{ID: floorID}, {ID: floorID + status.TouchedSuffix}, {ID: "smoke"}}))
	forPlaces, err := g.ForPlaces(floorID)
	s.Require().NoError(err)
	s.True(forPlaces)

	s.game = g
	b := s.bench(true)
	b.rolls["kara"] = []int{4}
	b.occupant(status.Entered, "kara")
	s.Equal([]status.DealDamage{burn}, b.dealt["kara"])
}

func (s *PlacesAuthoredSuite) TestAPlaceSaysWhatItDoes() {
	floor, err := status.Say(&status.SayInput{ID: floorID, Status: json.RawMessage(authoredFloor), AllowUnreleased: true})
	s.Require().NoError(err)
	s.Equal("Burning floor: when a creature enters it, or a creature in it starts its turn and, outside a fight, at each round of the world, "+
		"it deals 2d6 fire damage to whoever is in it, once a turn; whoever is in it makes a dexterity saving throw against 13, and a success takes half the damage. "+
		"It ends when it is put out with water. A second giving is refused while it is held.", floor.Sentence)
	s.Equal("occupants", floor.Parts[0].Path)

	smoke, err := status.Say(&status.SayInput{ID: "smoke", Status: json.RawMessage(authoredSmoke), AllowUnreleased: true})
	s.Require().NoError(err)
	s.Equal("Smoke: the place heavily obscures sight: nothing is seen through it. It ends when the run ends. A second giving is refused while it is held.", smoke.Sentence)
}
