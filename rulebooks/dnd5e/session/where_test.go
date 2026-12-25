// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

// where_test.go pins the self-position read (rpg-toolkit#1050), the reshape's
// last piece.
//
// It reuses offsetWorld, whose rooms are anchored at (40,20) and (46,20). That
// is the whole reason these assertions mean anything: a Where that echoed the
// stored room-local cell instead of projecting the live one would answer (1,1)
// where the truth is (41,21), and in a world anchored at the origin those are
// the same number.

import (
	"context"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

type WhereSuite struct {
	suite.Suite

	characters *fakeCharacters

	sessions   *fakeSessions
	encounters *fakeEncounters
	mgr        *session.Manager
}

func TestWhereSuite(t *testing.T) {
	suite.Run(t, new(WhereSuite))
}

func (s *WhereSuite) SetupTest() {
	s.sessions, s.encounters = newFakeSessions(), newFakeEncounters()
	characters := testCharacters()
	s.characters = characters
	mgr, err := session.NewManager(&session.Config{StatusesLive: true, Record: session.DiscardRecord{}, Acts: session.Told(session.DiscardActs{}), Seats: newFakeSeats(), CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{},
		Dice: testDice{}, TurnDriver: session.Pass{}, Sessions: s.sessions, Encounters: s.encounters,
		Characters: s.characters,
	})
	s.Require().NoError(err)

	launchScene(s.T(), mgr, offsetWorld())
	lookAgainLive(s.T(), mgr, characters, s.sessions, "sess")
	s.mgr = mgr
}

type currentReadRepo struct {
	*fakeEncounters
	fullReads int
	missing   bool
	err       error
}

func (r *currentReadRepo) GetEncounter(ctx context.Context, id string) (*encounter.EncounterData, error) {
	r.fullReads++
	return r.fakeEncounters.GetEncounter(ctx, id)
}

func (r *currentReadRepo) GetCurrentEncounter(ctx context.Context, id string) (*session.CurrentEncounterData, error) {
	if r.missing || r.err != nil {
		return nil, r.err
	}
	data, err := r.fakeEncounters.GetEncounter(ctx, id)
	if err != nil {
		return nil, err
	}
	data.Log.Entries, data.Log.Audiences = nil, nil
	return (*session.CurrentEncounterData)(data), nil
}

func (s *WhereSuite) TestCurrentPositionAfterMove() {
	ctx := context.Background()
	_, err := s.mgr.Move(ctx, &session.MoveInput{Session: "sess", Member: "alice", Path: []spatial.Position{hexCell(42, 22)}})
	s.Require().NoError(err)
	want := s.where("alice")
	repo := &currentReadRepo{fakeEncounters: s.encounters}
	characters := testCharacters()
	s.characters = characters
	s.mgr, err = session.NewManager(&session.Config{StatusesLive: true,
		Record: session.DiscardRecord{}, Acts: session.Told(session.DiscardActs{}), Seats: newFakeSeats(),
		CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{},
		Dice: testDice{}, TurnDriver: session.Pass{}, Sessions: s.sessions, Encounters: repo, Characters: s.characters,
	})
	s.Require().NoError(err)
	s.Equal(hexCell(42, 22), want)
	s.Equal(want, s.where("alice"))
	_, err = s.mgr.Where(ctx, &session.WhereInput{Member: "alice"})
	s.ErrorIs(err, session.ErrNoSessionID)
	in := &session.WhereInput{Session: "sess", Member: "absent"}
	_, err = s.mgr.Where(ctx, in)
	s.ErrorIs(err, session.ErrNoMember)
	in.Member = "alice"
	repo.err = session.ErrNotFound
	_, err = s.mgr.Where(ctx, in)
	s.ErrorIs(err, session.ErrNoEncounter)
	repo.err = context.Canceled
	_, err = s.mgr.Where(ctx, in)
	s.ErrorIs(err, context.Canceled)
	repo.err, repo.missing = nil, true
	_, err = s.mgr.Where(ctx, in)
	s.ErrorIs(err, session.ErrBadRepository)
	s.ErrorContains(err, "GetCurrentEncounter")
	s.Zero(repo.fullReads)
}

func (s *WhereSuite) TestCurrentViewDoesNotRetryFailures() {
	repo := &currentReadRepo{fakeEncounters: s.encounters}
	characters := testCharacters()
	s.characters = characters
	reader, err := session.NewManager(&session.Config{StatusesLive: true,
		Record: session.DiscardRecord{}, Acts: session.Told(session.DiscardActs{}), Seats: newFakeSeats(),
		CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{},
		Dice: testDice{}, TurnDriver: session.Pass{}, Sessions: s.sessions, Encounters: repo, Characters: s.characters,
	})
	s.Require().NoError(err)
	in := &session.ViewInput{Session: "sess", Member: "absent"}
	_, err = reader.View(context.Background(), in)
	s.ErrorIs(err, session.ErrNoMember)
	in.Member = "alice"
	for _, tc := range []struct{ failure, want error }{
		{session.ErrNotFound, session.ErrNoEncounter}, {context.Canceled, context.Canceled}, {nil, session.ErrBadRepository},
	} {
		repo.err, repo.missing = tc.failure, true
		_, err = reader.View(context.Background(), in)
		s.ErrorIs(err, tc.want)
		if tc.failure == nil {
			s.ErrorContains(err, "GetCurrentEncounter")
		}
	}
	s.Zero(repo.fullReads)
}

func (s *WhereSuite) TestCurrentTablesFailWithoutRetry() {
	// Even an empty list needs a current world and a member in that world.
	repo := &currentReadRepo{fakeEncounters: s.encounters}
	reader := managerOverStores(s.T(), s.sessions, repo, s.characters)
	in := &session.TablesInput{Session: "sess", Member: "absent"}
	_, err := reader.Tables(context.Background(), in)
	s.ErrorIs(err, session.ErrNoMember)
	in.Member = "alice"
	out, err := reader.Tables(context.Background(), in)
	s.Require().NoError(err)
	s.Empty(out.Tables)
	s.Empty(out.Refused)
	for _, tc := range []struct{ failure, want error }{
		{session.ErrNotFound, session.ErrNoEncounter}, {context.Canceled, context.Canceled}, {nil, session.ErrBadRepository},
	} {
		repo.err, repo.missing = tc.failure, true
		_, err = reader.Tables(context.Background(), in)
		s.ErrorIs(err, tc.want)
		if tc.failure == nil {
			s.ErrorContains(err, "GetCurrentEncounter")
		}
	}
	s.Zero(repo.fullReads)
}

func (s *WhereSuite) where(member string) spatial.Position {
	out, err := s.mgr.Where(context.Background(), &session.WhereInput{
		Session: "sess", Member: member,
	})
	s.Require().NoError(err)
	return out.Position
}

// TestAClientCanAskWhereItStands is the headline: the question answered
// directly, rather than remembered from the last Move.
func (s *WhereSuite) TestAClientCanAskWhereItStands() {
	s.Equal(hexCell(41, 21), s.where("alice"),
		"authored [41,21], as the map speaks it")
}

// TestTheAnswerIsWhereTheyAreNow is the derive-don't-echo pin, and the case a
// reconnecting client actually hits.
//
// The member walks, the client is told nothing (a fresh one would not have been
// listening), and the read still answers correctly. An implementation that
// reported the placement the world was CONSTRUCTED with — the obvious way to
// get this wrong, since that is what the stored blob holds — passes the first
// test in this file and fails this one.
func (s *WhereSuite) TestTheAnswerIsWhereTheyAreNow() {
	_, err := s.mgr.Move(context.Background(), &session.MoveInput{
		Session: "sess", Member: "alice",
		Path: []spatial.Position{hexCell(42, 22), hexCell(43, 22)},
	})
	s.Require().NoError(err)

	s.Equal(hexCell(43, 22), s.where("alice"), "where the walk left her")
}

// TestTheAnswerAgreesWithTheMap crosses the read against the other one a client
// renders with. A cell that is not on the map is a member drawn outside the
// dungeon.
func (s *WhereSuite) TestTheAnswerAgreesWithTheMap() {
	atlas, err := s.mgr.Atlas(context.Background(), &session.AtlasInput{Session: "sess", Member: "alice"})
	s.Require().NoError(err)

	cells := map[spatial.Position]bool{}
	for _, cell := range atlas.Cells {
		cells[cell] = true
	}

	s.True(cells[s.where("alice")], "she stands on a cell the map contains")
}

// TestItSurvivesAReconnect: the read goes through the stored session like every
// other verb, so a client that has lost everything can ask cold.
//
// A second Manager over the same repositories IS the reconnect — nothing of the
// first one's memory carries over, which is the point of the seam holding no
// session process.
func (s *WhereSuite) TestItSurvivesAReconnect() {
	_, err := s.mgr.Move(context.Background(), &session.MoveInput{
		Session: "sess", Member: "alice",
		Path: []spatial.Position{hexCell(42, 22)},
	})
	s.Require().NoError(err)

	characters := testCharacters()
	s.characters = characters
	reconnected, err := session.NewManager(&session.Config{StatusesLive: true, Record: session.DiscardRecord{}, Acts: session.Told(session.DiscardActs{}), Seats: newFakeSeats(), CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{},
		Dice: testDice{}, TurnDriver: session.Pass{}, Sessions: s.sessions, Encounters: s.encounters,
		Characters: s.characters,
	})
	s.Require().NoError(err)

	out, err := reconnected.Where(context.Background(), &session.WhereInput{
		Session: "sess", Member: "alice",
	})
	s.Require().NoError(err)
	s.Equal(hexCell(42, 22), out.Position, "read cold from what was persisted")
}

// TestItRefusesWhatItCannotAnswer covers the three ways to ask badly.
func (s *WhereSuite) TestItRefusesWhatItCannotAnswer() {
	ctx := context.Background()

	_, err := s.mgr.Where(ctx, nil)
	s.ErrorIs(err, session.ErrNilInput)

	_, err = s.mgr.Where(ctx, &session.WhereInput{Session: "sess"})
	s.ErrorIs(err, session.ErrNoMemberID, "refused before the session is loaded")

	_, err = s.mgr.Where(ctx, &session.WhereInput{Session: "sess", Member: "nobody"})
	s.ErrorIs(err, session.ErrNoMember, "a member this encounter does not have")

	_, err = s.mgr.Where(ctx, &session.WhereInput{Session: "nope", Member: "alice"})
	s.ErrorIs(err, session.ErrNoSession)

	_, err = s.mgr.Where(ctx, &session.WhereInput{Member: "alice"})
	s.ErrorIs(err, session.ErrNoSessionID, "an empty session id is refused before any load")
}
