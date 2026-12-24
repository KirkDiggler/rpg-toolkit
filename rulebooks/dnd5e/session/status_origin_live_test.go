// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// status_origin_live_test.go: a status records what gave it
// (rpg-project#1932), on the statuses path: a prop's line its prop, a
// creature's line or state its member, a thing the thing, an ability the
// ability. The saved status says it ([status.FromOf]) and the sheet's row
// carries it ([session.StatusRow].From).

// originOf is the origin the member's saved status id records.
func originOf(t *testing.T, saved []status.Data, id string) status.Origin {
	t.Helper()
	for _, d := range saved {
		if d.ID == id {
			from, ok, err := status.FromOf(d)
			require.NoError(t, err)
			require.True(t, ok, "status %q records what gave it", id)
			return from
		}
	}
	require.Failf(t, "not held", "status %q is not held", id)
	return status.Origin{}
}

// rowFrom is the From of the member's row titled title.
func rowFrom(t *testing.T, mgr *session.Manager, run, member, title string) string {
	t.Helper()
	read := heldOf(t, mgr, run, member)
	require.True(t, read.Statuses, "%s is read from her statuses", member)
	for _, row := range read.Rows {
		if row.Title == title {
			return row.From
		}
	}
	require.Failf(t, "no row", "%s has no row titled %q", member, title)
	return ""
}

// TestTheCastlesLinesRecordTheirOwners: in the castle, alice tastes the
// cook's feast (a creature's line) and prays at the altar (a prop's line);
// Feasted records the cook, Prayed the altar, by its id as the site names
// it, and her rows carry both.
func TestTheCastlesLinesRecordTheirOwners(t *testing.T) {
	ctx := context.Background()
	compiled, err := dungeonspec.Load(castleSource(t))
	require.NoError(t, err)
	c := &freeRoamCastle{
		live: &actCapture{}, dice: &castleDice{d20s: []int{18}},
		characters: newFakeCharacters(armedFighter("alice"), healingCleric()),
		encounters: newFakeEncounters(), sessions: newFakeSessions(), seats: newFakeSeats(),
	}
	c.mgr, err = session.NewManager(&session.Config{StatusesLive: true,
		Record: session.DiscardRecord{}, Acts: session.Told(c.live), Seats: c.seats, CharacterConfig: newFakeCharacterConfig(),
		PresentationIDs: testPresentationIDs{}, Dice: c.dice, TurnDriver: session.Driver(),
		Sessions: c.sessions, Encounters: c.encounters, Characters: c.characters,
	})
	require.NoError(t, err)
	_, err = c.mgr.Launch(ctx, &session.LaunchInput{Session: "sess", Dungeon: &compiled, Party: []string{"alice", "cleric"}})
	require.NoError(t, err)
	for _, sheet := range c.characters.byID {
		toStatuses(sheet)
	}
	require.NoError(t, npcsToStatuses(c.sessions))
	cook, err := c.mgr.Where(ctx, &session.WhereInput{Session: "sess", Member: "cook"})
	require.NoError(t, err)
	require.NoError(t, c.setCell("alice", cook.Position.X-1, cook.Position.Y))
	require.NoError(t, c.sayToTheCook(c.mgr, "alice", "taste"))

	standIn(c, "alice", spatial.Position{X: beforeTheAltar.X - 1, Y: beforeTheAltar.Y})
	_, err = c.mgr.Move(ctx, &session.MoveInput{Session: "sess", Member: "alice", Path: []spatial.Position{beforeTheAltar}})
	require.NoError(t, err)
	_, err = c.mgr.Interact(ctx, &session.InteractInput{Session: "sess", Actor: "alice", Prop: "altar", OptionID: "pray"})
	require.NoError(t, err)

	saved := c.characters.byID["alice"].Statuses
	require.Equal(t, status.OriginOfMember("cook"), originOf(t, saved, "feasted"), "the cook's line")
	require.Equal(t, status.OriginOfProp("altar"), originOf(t, saved, "prayed"), "the altar's line")
	require.Equal(t, "member:cook", rowFrom(t, c.mgr, "sess", "alice", "Feasted"))
	require.Equal(t, "prop:altar", rowFrom(t, c.mgr, "sess", "alice", "Prayed"))
}

// TestAThingsStatusRecordsTheThing: the tonic's Bull's strength records the
// tonic, not the rulebook's status ability its grant is described as.
func TestAThingsStatusRecordsTheThing(t *testing.T) {
	s := launchWorldScene(t, nil, fighter("alice", 40))
	s.givenBy("alice", "give-tonic")
	s.activate("alice", s.rowsNamed("alice", tonicRow)[0].ID)

	tonic := status.Origin{Kind: status.OriginRef, ID: "site:items:bulls-tonic"}
	require.Equal(t, tonic, originOf(t, s.stored("alice").Statuses, worldBulls))
	require.Equal(t, tonic.String(), rowFrom(t, s.mgr, s.run, "alice", bullsName))
}

// TestRagesStatusRecordsRage: Raging records the Rage feature that gave it.
func TestRagesStatusRecordsRage(t *testing.T) {
	scene := launchActivationEventScene(t, true, ragingBarbarian("alice", 2), armedFighter("bob"))
	holdNoConditions(scene.characters, scene.sessions, "sess")
	rageID := activationSelector(t, scene.mgr, "alice", refs.Features.Rage().String())
	_, err := scene.mgr.Activate(context.Background(), &session.ActivateInput{Session: "sess", Member: "alice", DeclarationID: rageID})
	require.NoError(t, err)

	require.Equal(t, status.OriginOfRef(refs.Features.Rage()),
		originOf(t, scene.characters.byID["alice"].Statuses, refs.Conditions.Raging().ID))
}

// StateOriginLiveSuite is the guard who marches a seen member to the cells
// ([StateStatusSuite]) with statuses live and every creature on statuses.
type StateOriginLiveSuite struct{ stateStatusBase }

func TestStateOriginLiveSuite(t *testing.T) { suite.Run(t, new(StateOriginLiveSuite)) }

// TestAStatesStatusRecordsItsCreature: alice walks into the guard's sight;
// the march his state gives her (one that holds something, so it is kept)
// records the guard.
func (s *StateOriginLiveSuite) TestAStatesStatusRecordsItsCreature() {
	var err error
	s.compiled, err = s.load(theGuardHolds)
	s.Require().NoError(err)
	s.characters = newFakeCharacters(armedFighter("alice"), armedFighter("bob"))
	s.sessions, s.encounters = newFakeSessions(), newFakeEncounters()
	mgr, err := session.NewManager(&session.Config{StatusesLive: true, Record: session.DiscardRecord{},
		Acts: session.Told(session.DiscardActs{}), Seats: newFakeSeats(), CharacterConfig: newFakeCharacterConfig(),
		PresentationIDs: testPresentationIDs{}, Dice: testDice{}, TurnDriver: session.Driver(),
		Sessions: s.sessions, Encounters: s.encounters, Characters: s.characters,
	})
	s.Require().NoError(err)
	_, err = mgr.Launch(context.Background(), &session.LaunchInput{Session: "sess", Dungeon: &s.compiled, Party: []string{"alice", "bob"}})
	s.Require().NoError(err)
	holdNoConditions(s.characters, s.sessions, "sess")

	s.walk(mgr, "alice", intoHisSight()...)

	s.Equal(status.OriginOfMember("guard"), originOf(s.T(), s.characters.byID["alice"].Statuses, "marched-and-held"))
}
