// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// origin_guard_test.go: every door that gives a status, walked once, and
// every status the scene ends with held checked for an origin
// (rpg-project#1932). origin_test.go says what each door records; this
// says no door records nothing.

// guarded is a suite a door's scene is played in: set up as testify would
// before a test.
type guarded interface {
	SetT(t *testing.T)
	SetupTest()
}

// setUp is s set up for t, as testify sets a suite up before each test.
func setUp[S guarded](t *testing.T, s S) S {
	s.SetT(t)
	s.SetupTest()
	return s
}

// heldWithoutOrigin is every status out's changed holders (sheets, monsters,
// places) hold that records no origin, as holder:status@link, skipping
// those named in before: what the scene's fixtures held going in.
func heldWithoutOrigin(t *testing.T, out *Output, before ...string) []string {
	t.Helper()
	var missing []string
	check := func(holder string, held []status.Data) {
		for _, st := range held {
			name := holder + ":" + st.ID + "@" + st.Link
			if slices.Contains(before, name) {
				continue
			}
			_, recorded, err := status.FromOf(st)
			require.NoError(t, err, name)
			if !recorded {
				missing = append(missing, name)
			}
		}
	}
	for _, ch := range out.DirtyCharacters {
		check(ch.ID, ch.Statuses)
	}
	for _, mon := range out.DirtyMonsters {
		check(mon.ID, mon.Statuses)
	}
	for _, place := range out.DirtyPlaces {
		check(place.ID, place.Statuses)
	}
	return missing
}

// TestEveryDoorsGivingRecordsAnOrigin walks one scene per door that gives a
// status and fails on any status held after it that records no origin. Each
// scene also requires the status it is there for, so a door that gives
// nothing cannot pass by holding nothing. A giving that has no origin to
// state (a line naming neither Source nor From, a contest naming no
// effect) is walked too, and must be refused with nothing given.
func TestEveryDoorsGivingRecordsAnOrigin(t *testing.T) {
	refused := []struct {
		name  string
		scene func(t *testing.T) (any, error)
	}{
		{"a line's giving that names nothing that gave it", func(t *testing.T) (any, error) {
			s := setUp(t, new(GiveStatusStatusesTestSuite))
			return s.giveFromNothing(GiveStatusInput{Member: heroID, StatusID: "fed", ApplicationID: "fed-1"}, s.party(nil)...)
		}},
		{"a contest that names no effect", func(t *testing.T) (any, error) {
			s := setUp(t, new(ContestDamageTestSuite))
			causeless := NewContest(&ContestInput{Gate: mockeryGate(), SaverID: heroID, Statuses: prone(),
				Roller: facedRoller{d20: straightRoll, other: psychicFace}})
			return s.resolve(s.saver(14), causeless, nil, nil)
		}},
	}
	for _, door := range refused {
		t.Run(door.name, func(t *testing.T) {
			out, err := door.scene(t)
			require.ErrorIs(t, err, ErrBadAction, "a giving with no origin to state is refused")
			require.Nil(t, out, "and gives nothing")
		})
	}

	doors := []struct {
		name string
		// scene plays the door, returning what it resolved, the holder and
		// status it must leave held, and what the fixtures held going in.
		scene func(t *testing.T) (out *Output, holder, id string, before []string)
	}{
		{"an activation", func(t *testing.T) (*Output, string, string, []string) {
			s := setUp(t, new(ActivateStatusTestSuite))
			out, err := s.activate(refs.CombatAbilities.Dodge(), "", facedRoller{d20: 20, other: 1}, s.scene(s.fixtures.barbarian(2))...)
			require.NoError(t, err)
			return out, heroID, "dodging", nil
		}},
		{"an effect", func(t *testing.T) (*Output, string, string, []string) {
			s := setUp(t, new(ActivateStatusTestSuite))
			out, err := s.rage(s.fixtures.barbarian(2), "rage-1")
			require.NoError(t, err)
			return out, heroID, "raging", nil
		}},
		{"a thing's effect", func(t *testing.T) (*Output, string, string, []string) {
			s := setUp(t, new(EffectGiveRoundsTestSuite))
			block := toughenedBlock("refused")
			data, _ := s.toughHolder(block)
			out, err := s.useOn(data, s.toughUse(data, "tonic-a"), "tough-a", 1)
			require.NoError(t, err)
			return out, activationFighterID, bullsID, nil
		}},
		{"a cast, with its keeper's concentrating and spell_lasting", func(t *testing.T) (*Output, string, string, []string) {
			s := setUp(t, new(CastStatusTestSuite))
			out, err := s.castIn(spells.ShieldOfFaith, "faith-1", []string{allyID}, "", dice.NewRoller(), s.party(nil)...)
			require.NoError(t, err)
			_, concentrating := status.Find(statusesOf(out, courierClericID), status.ConcentratingID)
			require.True(t, concentrating, "the caster keeps the cast")
			return out, allyID, "shield_of_faith", []string{courierClericID + ":marker@"}
		}},
		{"a cast that opens a place", func(t *testing.T) (*Output, string, string, []string) {
			s := setUp(t, new(PlacesTestSuite))
			out, err := s.run(s.fog(courierClericID, "fog-1", floorCentre), dice.NewRoller(), s.placesWorld(outside), nil, s.party(nil, nil, nil)...)
			require.NoError(t, err)
			return out, "fog-1", status.FogCloudID, []string{courierClericID + ":marker@"}
		}},
		{"a place's occupant copy", func(t *testing.T) (*Output, string, string, []string) {
			s := setUp(t, new(PlacesTestSuite))
			places, area := s.floor()
			roller := &facesRoller{faces: []int{2, 3, 4}}
			out, err := s.run(s.step(outside, onTheEdge, roller, nil), roller, s.placesWorld(outside, area), places, s.party(nil, nil, nil)...)
			require.NoError(t, err)
			return out, heroID, "scorched", []string{courierClericID + ":marker@", floorID + ":burning_floor@" + floorLink}
		}},
		{"an authored place opened through a giving", func(t *testing.T) (*Output, string, string, []string) {
			s := setUp(t, new(PlacesTestSuite))
			s.game = s.authoredGame(placesSite)
			_, area := s.pit()
			out, err := s.opening(s.placesWorld(outside, area), []Place{{ID: pitID}})
			require.NoError(t, err)
			return out.Resolved, pitID, authoredFloorID, nil
		}},
		{"an authored place's marker, stepped into", func(t *testing.T) (*Output, string, string, []string) {
			s := setUp(t, new(PlacesTestSuite))
			s.game = s.authoredGame(placesSite)
			places, area := s.pit()
			roller := &facesRoller{faces: []int{2, 3, 4}}
			out, err := s.run(s.step(outside, onTheEdge, roller, nil), roller, s.placesWorld(outside, area), places, s.party(nil, nil, nil)...)
			require.NoError(t, err)
			return out, heroID, touchedID, []string{courierClericID + ":marker@"}
		}},
		{"an authored place's marker, at a world round", func(t *testing.T) (*Output, string, string, []string) {
			s := setUp(t, new(PlacesTestSuite))
			s.game = s.authoredGame(placesSite)
			places, area := s.pit()
			roller := &facesRoller{faces: []int{2, 3, 4}}
			out, err := s.run(s.worldRound(roller, nil), roller, s.placesWorld(floorCentre, area), places, s.party(nil, nil, nil)...)
			require.NoError(t, err)
			return out, heroID, touchedID, []string{courierClericID + ":marker@"}
		}},
		{"an on-hit giving", func(t *testing.T) (*Output, string, string, []string) {
			s := setUp(t, new(StrikeCourierTestSuite))
			in := s.strike()
			in.Definition = gives("prone", nil)
			in.Definition.Ref = *refs.Actions.Strike()
			s.roll(15, 3)
			_, out := s.strikeAt(in, s.three(nil, nil, nil)...)
			return out, allyID, "prone", nil
		}},
		{"a line's giving from its source", func(t *testing.T) (*Output, string, string, []string) {
			s := setUp(t, new(GiveStatusStatusesTestSuite))
			out, err := s.give(GiveStatusInput{Member: heroID, StatusID: "fed", ApplicationID: "fed-1"}, s.party(nil)...)
			require.NoError(t, err)
			return out.Resolved, heroID, "fed", nil
		}},
		{"a line's giving from a prop", func(t *testing.T) (*Output, string, string, []string) {
			s := setUp(t, new(GiveStatusStatusesTestSuite))
			out, err := s.give(GiveStatusInput{Member: heroID, StatusID: "fed", ApplicationID: "fed-1",
				From: status.OriginOfProp("the-mad-king/cooks-ledger")}, s.party(nil)...)
			require.NoError(t, err)
			return out.Resolved, heroID, "fed", nil
		}},
		{"a table's giving", func(t *testing.T) (*Output, string, string, []string) {
			s := setUp(t, new(GiveStatusStatusesTestSuite))
			out, err := s.giveFromNothing(GiveStatusInput{Member: heroID, StatusID: "fed", ApplicationID: "fed-1",
				From: status.OriginOfTable("cellar/liars-dice")}, s.party(nil)...)
			require.NoError(t, err)
			return out.Resolved, heroID, "fed", nil
		}},
		{"a giving its giver keeps, with the keeper's record", func(t *testing.T) (*Output, string, string, []string) {
			s := setUp(t, new(GiveStatusStatusesTestSuite))
			s.ownHoldGame()
			out, err := s.give(GiveStatusInput{Member: heroID, StatusID: "guarded", ApplicationID: "g-1"}, s.party(nil)...)
			require.NoError(t, err)
			_, record := status.Find(statusesOf(out.Resolved, courierClericID), "guarded"+status.KeptSuffix)
			require.True(t, record, "the keeper holds the record")
			return out.Resolved, heroID, "guarded", []string{courierClericID + ":marker@"}
		}},
		{"a contest's failed save", func(t *testing.T) (*Output, string, string, []string) {
			s := setUp(t, new(ContestDamageTestSuite))
			out, err := s.resolve(s.saver(14), mock(nil, prone(), straightRoll), nil, nil)
			require.NoError(t, err)
			return out, heroID, "prone", nil
		}},
		{"a compelled word", func(t *testing.T) (*Output, string, string, []string) {
			s := setUp(t, new(GiveStatusStatusesTestSuite))
			commanded := *refs.Statuses.Commanded()
			out, err := Obey(s.ctx, &ObeyInput{Interaction: &Input{
				World: s.scenes.world(), Participants: s.party(nil), Game: s.scenes.game,
				Capabilities: encounter.Capabilities{
					Initiative: orderAsGiven{}, Driver: passDriver{}, Participation: everyoneParticipates{},
					Sight: everyoneSeesTheWholeMap{}, Equipment: noHandsAreObserved{}, HeldStatuses: noHandsAreObserved{},
					Sheets: noSheetsAsked{}, Roller: dice.NewRoller(), Actors: Actors,
				},
			}, Member: heroID, Compulsion: status.Compelled{Word: status.CompelGrovel, By: courierClericID}, Source: commanded})
			require.NoError(t, err)
			return out.Resolved, heroID, "prone", nil
		}},
		{"a status's own apply step, across a pause", func(t *testing.T) (*Output, string, string, []string) {
			s := setUp(t, new(CourierPauseTestSuite))
			s.courier.game = s.courier.gameOf(pauseSite(originSite))
			gifting := status.Data{ID: "gifting"}
			out, _, err := s.roll(10, &sequenceRoller{singles: []int{13}}, gifting)
			require.NoError(t, err)
			require.NotNil(t, out.Posed)
			out, _, err = s.resume(out, Decline(), &sequenceRoller{}, gifting)
			require.NoError(t, err)
			return out, heroID, "mark", []string{heroID + ":gifting@"}
		}},
	}

	for _, door := range doors {
		t.Run(door.name, func(t *testing.T) {
			out, holder, id, before := door.scene(t)
			require.NotNil(t, out)
			held := slices.ContainsFunc(heldBy(out, holder), func(st status.Data) bool { return st.ID == id })
			require.True(t, held, "the door gives %s to %s", id, holder)
			require.Empty(t, heldWithoutOrigin(t, out, before...), "every status held after %s records an origin", door.name)
		})
	}
}

// heldBy is what holder holds in out: a changed sheet, monster or place.
func heldBy(out *Output, holder string) []status.Data {
	if held := statusesOf(out, holder); held != nil {
		return held
	}
	for _, mon := range out.DirtyMonsters {
		if mon.ID == holder {
			return mon.Statuses
		}
	}
	for _, place := range out.DirtyPlaces {
		if place.ID == holder {
			return place.Statuses
		}
	}
	return nil
}

// TestAContestThatGivesStatusesNamesItsEffect: a contest's giving records
// its effect (Cause.EffectRef) as the origin; a contest giving Statuses
// with no effect named has no origin to state and is refused before a die.
func (s *ContestDamageTestSuite) TestAContestThatGivesStatusesNamesItsEffect() {
	out, err := s.resolve(s.saver(14), mock(nil, prone(), straightRoll), nil, nil)
	s.Require().NoError(err)
	s.Equal(mockedCause().EffectRef.String(), originOf(s, s.sheet(out, heroID).Statuses, "prone").String())

	roller := &facesRoller{faces: []int{straightRoll}}
	causeless := NewContest(&ContestInput{Gate: mockeryGate(), SaverID: heroID, Statuses: prone(), Roller: roller})
	out, err = s.resolve(s.saver(14), causeless, nil, nil)
	s.Require().ErrorIs(err, ErrBadAction)
	s.ErrorContains(err, "Cause.EffectRef")
	s.Nil(out)
	s.Equal([]int{straightRoll}, roller.faces, "refused before the save is rolled")
}
