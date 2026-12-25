// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
)

// Open a second manager on the very same persisted run. Only its encounter
// repository offers the current checkpoint. Writes still go to the first.
func actionReader(t *testing.T, sessions *fakeSessions, encounters *fakeEncounters, characters *fakeCharacters) *session.Manager {
	t.Helper()
	repo := &currentReadRepo{fakeEncounters: encounters}
	t.Cleanup(func() { require.Zero(t, repo.fullReads, "action reads fetched the story") })
	mgr, err := session.NewManager(&session.Config{StatusesLive: true,
		Record: session.DiscardRecord{}, Acts: session.Told(session.DiscardActs{}), Seats: newFakeSeats(),
		CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{},
		Dice: testDice{}, TurnDriver: session.Pass{}, Sessions: sessions, Encounters: repo, Characters: characters,
	})
	require.NoError(t, err)
	return mgr
}

func compareActions(t *testing.T, full, current *session.Manager, member string) {
	t.Helper()
	ctx := context.Background()
	turn := &session.TurnInput{Session: "sess", Member: member}
	wantTurn, err := full.Turn(ctx, turn)
	require.NoError(t, err)
	gotTurn, err := current.Turn(ctx, turn)
	require.NoError(t, err)
	require.Equal(t, wantTurn, gotTurn)
	panel := &session.AffordInput{Session: "sess", Member: member}
	want, err := full.Afford(ctx, panel)
	require.NoError(t, err)
	got, err := current.Afford(ctx, panel)
	require.NoError(t, err)
	require.Equal(t, want, got)
}

func (s *TurnTestSuite) TestCurrentActionsAcrossClockChange() {
	reader := actionReader(s.T(), s.sessions, s.encounters, s.characters)
	compareActions(s.T(), s.mgr, reader, "alice")
	s.fight()
	compareActions(s.T(), s.mgr, reader, "alice")
	compareActions(s.T(), s.mgr, reader, "ogre")
}

func (s *ReactWindowSuite) TestCurrentReactionSelectorsSurviveOnlyTheirWindow() {
	full := s.twoSkeletons()
	reader := actionReader(s.T(), s.sessions, s.encounters, s.characters)
	ctx := context.Background()
	_, err := full.EndTurn(ctx, &session.EndTurnInput{Session: "sess", Member: "fighter",
		DeclarationID: currentEndTurnID(s.T(), reader, "sess", "fighter")})
	s.Require().NoError(err)
	compareActions(s.T(), full, reader, "fighter")
	first := s.reactRow(reader, "fighter")
	s.Require().NotEmpty(first.ID)
	hold := &session.ReactInput{Session: "sess", Member: "fighter", DeclarationID: first.ID, Answer: session.Decline()}
	_, err = full.React(ctx, hold)
	s.Require().NoError(err)
	compareActions(s.T(), full, reader, "fighter")
	second := s.reactRow(reader, "fighter")
	s.Require().NotEqual(first.ID, second.ID)
	_, err = full.React(ctx, hold)
	s.ErrorIs(err, session.ErrNoWindow)
	_, err = full.React(ctx, &session.ReactInput{Session: "sess", Member: "fighter", DeclarationID: second.ID, Answer: session.Take("")})
	s.Require().NoError(err)
	s.Equal(hexCell(0, 0), s.where(full, "skel-2"))
	compareActions(s.T(), full, reader, "fighter")
}

func (s *CastSuite) TestCurrentCastPreviewAndStaleSelector() {
	s.scene(castingBardWithSpells("bard", spells.BurningHands), 1, 1, 2, 3, 4)
	reader := actionReader(s.T(), s.sessions, s.encounters, s.characters)
	aim := s.cellOf("skeleton")
	in := &session.AffordInput{Session: "sess", Member: "bard", CastAim: &session.CastAim{
		DeclarationID: s.castRow(spells.BurningHands).ID, Cell: &aim,
	}}
	want, err := s.mgr.Afford(context.Background(), in)
	s.Require().NoError(err)
	got, err := reader.Afford(context.Background(), in)
	s.Require().NoError(err)
	s.Require().Equal(want, got)
	s.Require().NotNil(got.CastAim)
	s.Equal([]string{"skeleton"}, got.CastAim.AffectedMembers)
	in.CastAim.DeclarationID = "stale"
	_, err = reader.Afford(context.Background(), in)
	s.ErrorIs(err, session.ErrStaleDeclaration)
}

func (s *TurnTestSuite) TestCurrentActionsFailWithoutRetry() {
	repo := &currentReadRepo{fakeEncounters: s.encounters}
	reader := managerOverStores(s.T(), s.sessions, repo, s.characters)
	for _, tc := range []struct{ failure, want error }{
		{session.ErrNotFound, session.ErrNoEncounter}, {context.Canceled, context.Canceled}, {nil, session.ErrBadRepository},
	} {
		repo.err, repo.missing = tc.failure, true
		_, err := reader.Turn(context.Background(), &session.TurnInput{Session: "sess", Member: "alice"})
		s.ErrorIs(err, tc.want)
		if tc.failure == nil {
			s.ErrorContains(err, "GetCurrentEncounter")
		}
		_, err = reader.Afford(context.Background(), &session.AffordInput{Session: "sess", Member: "alice"})
		s.ErrorIs(err, tc.want)
		if tc.failure == nil {
			s.ErrorContains(err, "GetCurrentEncounter")
		}
	}
	s.Zero(repo.fullReads)
}
