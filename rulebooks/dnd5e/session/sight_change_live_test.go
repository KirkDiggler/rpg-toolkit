// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
)

// sight_change_live_test.go is the sight-change amendment
// (the_roster_carries_a_status_test.go) with statuses live
// ([session.Config.StatusesLive]) and every creature holding no stored
// condition, so each holding is read from its statuses: a status given to a
// seen creature, and one lapsing with the fight, still tell who sees the
// holder a sight change naming them.

// newLiveRosterStatusScene is the roster site with statuses live and no
// creature holding a condition.
func newLiveRosterStatusScene(t *testing.T) *statusScene {
	t.Helper()
	s := launchRosterStatusScene(t, true, fighter("alice", 40), fighter("bob", 40))
	holdNoConditions(s.chars, s.sess, s.run)
	require.True(t, heldOf(t, s.mgr, s.run, "alice").Statuses, "precondition: alice is read from her statuses")
	return s
}

func TestLiveAStatusGivenToASeenCreatureTellsWhoSeesItASightChange(t *testing.T) {
	s := newLiveRosterStatusScene(t)
	from := s.actsTold("bob")

	s.say("alice", "guard-1", "sway-guard")

	s.requireToldSightChange("bob", "guard-1", from, "bob is told his sight of the guard changed")
}

func TestLiveAStatusLapsingWithTheFightTellsWhoSeesTheCreatureASightChange(t *testing.T) {
	s := newLiveRosterStatusScene(t)
	s.say("alice", "sparrer", "slump-guard")
	s.swing("alice", "sparrer")
	from := s.actsTold("bob")

	s.dissolve("alice")

	s.requireToldSightChange("bob", "sparrer", from, "bob is told his sight of the creature changed")
}

func TestLiveAPlayersStatusGivenAndEndingWithTheFightTellsWhoWatchesThemASightChange(t *testing.T) {
	s := newLiveRosterStatusScene(t)
	from := s.actsTold("bob")

	s.say("alice", "guard-1", "slump-me")
	s.requireToldSightChange("bob", "alice", from, "told when it is given")
	s.swing("alice", "sparrer")
	from = s.actsTold("bob")
	s.dissolve("alice")

	s.requireToldSightChange("bob", "alice", from, "told when it ends")
}

// sightChangesAbout is every sight perception of the viewer's own, in their
// told acts after the count given, that names the subject as changed.
func sightChangesAbout(t *testing.T, mgr *session.Manager, run, viewer, subject string, from int) (int, []session.SightChange) {
	t.Helper()
	told, err := mgr.Acts(context.Background(), &session.ActsInput{Session: run, Member: viewer})
	require.NoError(t, err)
	var out []session.SightChange
	for _, act := range told.Acts[from:] {
		perceived, ok := act.Body.(session.Perception)
		if !ok || perceived.Sense != session.SenseSight || perceived.Sighted == nil || perceived.Observer.ID != viewer {
			continue
		}
		for _, id := range perceived.Sighted.Changed {
			if id == subject {
				out = append(out, *perceived.Sighted)
			}
		}
	}
	return len(told.Acts), out
}

// TestLiveARageEndingWithTheFightTellsWhoWatchesTheBarbarianASightChange:
// alice rages on statuses (no condition held), her ally watching; the fight
// ends and so does the rage, and her ally is told his sight of her changed,
// so his view of her is not left raging.
func TestLiveARageEndingWithTheFightTellsWhoWatchesTheBarbarianASightChange(t *testing.T) {
	s := &EffectRowsSuite{live: true}
	s.SetT(t)
	s.SetupTest()
	s.cave(ragingBarbarian("alice", 2))
	holdNoConditions(s.characters, s.sessions, erSession)
	require.True(t, heldOf(t, s.mgr, erSession, "alice").Statuses, "precondition: alice is read from her statuses")

	from, _ := sightChangesAbout(t, s.mgr, erSession, erAlly, "alice", 0)
	rage := activationFor(t, s.afford("alice").Declarations, refs.Features.Rage().String())
	_, err := s.mgr.Activate(s.ctx, &session.ActivateInput{Session: erSession, Member: "alice", DeclarationID: rage.ID})
	require.NoError(t, err)
	require.NotNil(t, s.ragingSaved(), "precondition: she rages, as a status")
	from, given := sightChangesAbout(t, s.mgr, erSession, erAlly, "alice", from)
	require.Len(t, given, 1, "her ally is told when the rage is taken")

	_, err = s.mgr.Dissolve(s.ctx, &session.DissolveInput{Session: erSession, Member: "alice", Cause: session.ByDecision()})
	require.NoError(t, err)

	require.Nil(t, s.ragingSaved(), "the fight ending ends the rage")
	_, ended := sightChangesAbout(t, s.mgr, erSession, erAlly, "alice", from)
	require.Equal(t, []session.SightChange{{Changed: []string{"alice"}}}, ended, "and her ally is told his sight of her changed")
}
