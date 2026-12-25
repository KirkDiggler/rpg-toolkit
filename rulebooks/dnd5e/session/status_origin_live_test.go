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
// ability, a table's game the table. The saved status says it
// ([status.FromOf]) and the sheet's row carries it
// ([session.StatusRow].From). No status records itself.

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

// castleLines is the castle, live, with alice given the cook's feast (a
// creature's line) and the altar's prayer (a prop's line).
func castleLines(t *testing.T) *freeRoamCastle {
	t.Helper()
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
	return c
}

// thingAndLine is the thing site, live, with alice given Bull's strength
// by the tonic (a thing used) and bob given it by guard-1's line.
func thingAndLine(t *testing.T) *statusScene {
	t.Helper()
	s := launchWorldScene(t, nil, fighter("alice", 40), fighter("bob", 40))
	s.givenBy("alice", "give-tonic")
	s.activate("alice", s.rowsNamed("alice", tonicRow)[0].ID)
	s.givenBy("bob", "bull-me")
	return s
}

// rageGiving is alice, live, raging: Raging given by an ability.
func rageGiving(t *testing.T) *activationEventScene {
	t.Helper()
	scene := launchActivationEventScene(t, ragingBarbarian("alice", 2), armedFighter("bob"))
	holdNoConditions(scene.characters, scene.sessions, "sess")
	rageID := activationSelector(t, scene.mgr, "alice", refs.Features.Rage().String())
	_, err := scene.mgr.Activate(context.Background(), &session.ActivateInput{Session: "sess", Member: "alice", DeclarationID: rageID})
	require.NoError(t, err)
	return scene
}

// tableGiving is the contest table, live, with alice given Tipsy by the
// table's game for a failed drink.
func tableGiving(t *testing.T) *tableScene {
	t.Helper()
	s := contestSceneOf(t, contestSite("tipsy", tipsyChanges), true)
	require.True(t, heldOf(t, s.mgr, "sess", "alice").Statuses, "precondition: alice is read from her statuses")
	_, err := s.play("alice", contestMove, 1)
	require.NoError(t, err)
	return s
}

// stateGiving is the guard's yard, live, alice marched and held by his
// state for walking into his sight (a status that holds something, so it
// is kept).
func stateGiving(t *testing.T) *StateOriginLiveSuite {
	t.Helper()
	s := new(StateOriginLiveSuite)
	s.SetT(t)
	var err error
	s.compiled, err = s.load(theGuardHolds)
	require.NoError(t, err)
	s.characters = newFakeCharacters(armedFighter("alice"), armedFighter("bob"))
	s.sessions, s.encounters = newFakeSessions(), newFakeEncounters()
	mgr, err := session.NewManager(&session.Config{StatusesLive: true, Record: session.DiscardRecord{},
		Acts: session.Told(session.DiscardActs{}), Seats: newFakeSeats(), CharacterConfig: newFakeCharacterConfig(),
		PresentationIDs: testPresentationIDs{}, Dice: testDice{}, TurnDriver: session.Driver(),
		Sessions: s.sessions, Encounters: s.encounters, Characters: s.characters,
	})
	require.NoError(t, err)
	_, err = mgr.Launch(context.Background(), &session.LaunchInput{Session: "sess", Dungeon: &s.compiled, Party: []string{"alice", "bob"}})
	require.NoError(t, err)
	holdNoConditions(s.characters, s.sessions, "sess")
	s.walk(mgr, "alice", intoHisSight()...)
	return s
}

// TestTheCastlesLinesRecordTheirOwners: Feasted records the cook, Prayed
// the altar, by its id as the encounter names it, and her rows carry both.
func TestTheCastlesLinesRecordTheirOwners(t *testing.T) {
	c := castleLines(t)

	saved := c.characters.byID["alice"].Statuses
	require.Equal(t, status.OriginOfMember("cook"), originOf(t, saved, "feasted"), "the cook's line")
	require.Equal(t, status.OriginOfProp("altar"), originOf(t, saved, "prayed"), "the altar's line")
	require.Equal(t, "member:cook", rowFrom(t, c.mgr, "sess", "alice", "Feasted"))
	require.Equal(t, "prop:altar", rowFrom(t, c.mgr, "sess", "alice", "Prayed"))
}

// TestAThingsStatusRecordsTheThing: the tonic's Bull's strength records the
// tonic, not the rulebook's status ability its grant is described as.
func TestAThingsStatusRecordsTheThing(t *testing.T) {
	s := thingAndLine(t)

	tonic := status.Origin{Kind: status.OriginRef, ID: "site:items:bulls-tonic"}
	require.Equal(t, tonic, originOf(t, s.stored("alice").Statuses, worldBulls))
	require.Equal(t, tonic.String(), rowFrom(t, s.mgr, s.run, "alice", bullsName))
}

// TestRagesStatusRecordsRage: Raging records the Rage feature that gave it.
func TestRagesStatusRecordsRage(t *testing.T) {
	scene := rageGiving(t)

	require.Equal(t, status.OriginOfRef(refs.Features.Rage()),
		originOf(t, scene.characters.byID["alice"].Statuses, refs.Conditions.Raging().ID))
}

// StateOriginLiveSuite is the guard who marches a seen member to the cells
// ([StateStatusSuite]) with statuses live and every creature on statuses.
type StateOriginLiveSuite struct{ stateStatusBase }

func TestStateOriginLiveSuite(t *testing.T) { suite.Run(t, new(StateOriginLiveSuite)) }

// TestAStatesStatusRecordsItsCreature: the march the guard's state gives
// alice records the guard.
func (s *StateOriginLiveSuite) TestAStatesStatusRecordsItsCreature() {
	given := stateGiving(s.T())

	s.Equal(status.OriginOfMember("guard"), originOf(s.T(), given.characters.byID["alice"].Statuses, "marched-and-held"))
}

// TestATableGamesStatusRecordsItsTable: the Tipsy the table's game gives
// alice records the table it was given at, and her row carries it.
func TestATableGamesStatusRecordsItsTable(t *testing.T) {
	s := tableGiving(t)

	table := status.OriginOfTable(s.sitting().Settings.ID)
	stored, err := s.chars.GetCharacter(context.Background(), "alice")
	require.NoError(t, err)
	require.Equal(t, table, originOf(t, stored.Statuses, "tipsy"))
	require.Equal(t, table.String(), rowFrom(t, s.mgr, "sess", "alice", "Tipsy"))
}

// recordsItself is whether d's origin names the status itself: a ref to a
// status ("site:statuses:<id>", "dnd5e:statuses:<id>"), or any ref whose id
// is the status's own.
func recordsItself(d status.Data, from status.Origin) bool {
	ref, isRef := from.Ref()
	return isRef && (ref.Type == "statuses" || ref.ID == d.ID)
}

// sweptStatuses is every status saved in the stores: each character's
// sheet's and each stat block's of the session run.
func sweptStatuses(chars *fakeCharacters, sessions *fakeSessions, run string) []status.Data {
	var all []status.Data
	for _, sheet := range chars.byID {
		all = append(all, sheet.Statuses...)
	}
	for _, npc := range sessions.byID[run].NPCs {
		all = append(all, npc.Statuses...)
	}
	return all
}

// TestNoStatusOnTheStatusesPathRecordsItself: every road's giving, each in
// the site that has it (no one site has them all), then every status saved
// anywhere in each is swept: none records itself as its origin, and each
// road's own status records one.
func TestNoStatusOnTheStatusesPathRecordsItself(t *testing.T) {
	type swept struct {
		road   string
		saved  []status.Data
		gave   []string // the ids the road gave, each of which must record an origin
		holder []status.Data
	}
	castle := castleLines(t)
	thing := thingAndLine(t)
	rage := rageGiving(t)
	table := tableGiving(t)
	state := stateGiving(t)
	roads := []swept{
		{"a creature's line and a prop's line", sweptStatuses(castle.characters, castle.sessions, "sess"),
			[]string{"feasted", "prayed"}, castle.characters.byID["alice"].Statuses},
		{"a thing used", sweptStatuses(thing.chars, thing.sess, thing.run),
			[]string{worldBulls}, thing.stored("alice").Statuses},
		{"a creature's line, beside it", nil, []string{"bulls-strength"}, thing.stored("bob").Statuses},
		{"an ability", sweptStatuses(rage.characters, rage.sessions, "sess"),
			[]string{refs.Conditions.Raging().ID}, rage.characters.byID["alice"].Statuses},
		{"a table's game", sweptStatuses(table.chars, table.sess, "sess"),
			[]string{"tipsy"}, table.chars.byID["alice"].Statuses},
		{"a creature's state", sweptStatuses(state.characters, state.sessions, "sess"),
			[]string{"marched-and-held"}, state.characters.byID["alice"].Statuses},
	}
	count := 0
	for _, r := range roads {
		for _, id := range r.gave {
			from := originOf(t, r.holder, id)
			require.False(t, recordsItself(status.Data{ID: id}, from), "%s: %q records itself (%s)", r.road, id, from)
		}
		for _, d := range r.saved {
			from, ok, err := status.FromOf(d)
			require.NoError(t, err, "%s: %q", r.road, d.ID)
			if !ok {
				continue
			}
			count++
			require.False(t, recordsItself(d, from), "%s: %q records itself (%s)", r.road, d.ID, from)
		}
	}
	require.Positive(t, count, "the sweep read origins")
}
