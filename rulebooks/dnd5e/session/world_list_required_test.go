// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

// world_list_required_test.go: the world's list of statuses is the HOST'S
// (Kirk's ruling: a stand-in list kept in the game is removed). The session
// stores no list and writes none, so before a launch can succeed the host
// owns a list keyed by world (Config.WorldStatuses, required), names the
// world (LaunchInput.World, required), and has written every status the
// site lists into that world's list itself (ErrNotOnWorldList otherwise).

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
)

// worldListConfig is a whole config but its world list.
func worldListConfig() *session.Config {
	return &session.Config{
		Record: session.DiscardRecord{}, Acts: session.Told(session.DiscardActs{}), Seats: newFakeSeats(),
		CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{}, Dice: testDice{},
		TurnDriver: session.Pass{}, Sessions: newFakeSessions(), Encounters: newFakeEncounters(),
		Characters: newFakeCharacters(),
	}
}

// Catches a manager that plays with no world list: NewManager refuses,
// naming the missing piece; with one, it is built.
func TestAManagerWithNoWorldListIsRefused(t *testing.T) {
	_, err := session.NewManager(worldListConfig())
	require.ErrorIs(t, err, session.ErrIncompleteConfig)
	require.ErrorContains(t, err, "WorldStatuses")

	cfg := worldListConfig()
	cfg.WorldStatuses = newMemWorlds()
	mgr, err := session.NewManager(cfg)
	require.NoError(t, err, "control: the same config with a list is built")
	require.NotNil(t, mgr)
}

// Catches a run playing in a world nobody named: a launch naming no world
// is refused and nothing is saved; the same launch naming one plays.
func TestALaunchNamingNoWorldIsRefused(t *testing.T) {
	s := &statusScene{
		usedUpScene: &usedUpScene{t: t, sess: newFakeSessions(), encs: newFakeEncounters(), run: "sess"},
		acts:        &actCapture{}, d20: &queueDice{}, seats: newFakeSeats(),
	}
	s.chars = newFakeCharacters(fighter("alice", 40))
	worlds := newMemWorlds()
	mgr, err := session.NewManager(&session.Config{
		WorldStatuses: worlds,
		Record:        session.DiscardRecord{}, Acts: session.Told(s.acts), Seats: s.seats,
		CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{}, Dice: s.d20,
		TurnDriver: session.Pass{}, Sessions: s.sess, Encounters: s.encs, Characters: s.chars,
	})
	require.NoError(t, err)
	site := worldSite(t, nil)
	worlds.listSite("realm", site.Statuses)
	in := &session.LaunchInput{Session: "sess", DungeonKey: "status-site", Dungeon: &site, Party: []string{"alice"}}

	_, err = mgr.Launch(context.Background(), in)
	require.ErrorIs(t, err, session.ErrNoWorld)
	_, err = s.sess.GetSession(context.Background(), "sess")
	require.ErrorIs(t, err, session.ErrNotFound, "nothing is saved")

	in.World = "realm"
	_, err = mgr.Launch(context.Background(), in)
	require.NoError(t, err, "control: naming the world, it plays")
	saved, err := s.sess.GetSession(context.Background(), "sess")
	require.NoError(t, err)
	require.Equal(t, "realm", saved.World)
}

// Catches a site's status that nobody wrote into the world's list being
// launched anyway, to fail later when it is given: the launch is refused,
// naming the status and where the site lists it, and nothing is saved; once
// the host writes it into the list, the same launch plays.
func TestALaunchListingAStatusTheWorldLacksIsRefused(t *testing.T) {
	s := &statusScene{
		usedUpScene: &usedUpScene{t: t, sess: newFakeSessions(), encs: newFakeEncounters(), run: "sess"},
		acts:        &actCapture{}, d20: &queueDice{}, seats: newFakeSeats(),
	}
	s.chars = newFakeCharacters(fighter("alice", 40))
	worlds := newMemWorlds()
	mgr, err := session.NewManager(&session.Config{
		WorldStatuses: worlds,
		Record:        session.DiscardRecord{}, Acts: session.Told(s.acts), Seats: s.seats,
		CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{}, Dice: s.d20,
		TurnDriver: session.Pass{}, Sessions: s.sess, Encounters: s.encs, Characters: s.chars,
	})
	require.NoError(t, err)
	site := worldSite(t, nil)
	require.Contains(t, site.Statuses, worldBulls, "positive first: the site lists Bull's strength")
	in := &session.LaunchInput{Session: "sess", World: "realm", DungeonKey: "status-site", Dungeon: &site, Party: []string{"alice"}}

	_, err = mgr.Launch(context.Background(), in)
	require.ErrorIs(t, err, session.ErrNotOnWorldList)
	require.ErrorContains(t, err, `status "bulls-strength" at statuses.bulls-strength is not on world "realm"'s list`)
	_, err = s.sess.GetSession(context.Background(), "sess")
	require.ErrorIs(t, err, session.ErrNotFound, "nothing is saved")
	list, err := worlds.GetWorldStatuses(context.Background(), "realm")
	require.NoError(t, err)
	require.Empty(t, list, "and the session wrote nothing into the host's list")

	worlds.put("realm", worldBulls, site.Statuses[worldBulls])
	_, err = mgr.Launch(context.Background(), in)
	require.NoError(t, err, "control: once the host writes it, the same launch plays")
}
