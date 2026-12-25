// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

// a_creature_holds_a_thing_test.go is rpg-project#1448's "an npc can give the
// key" at the session: a creature's binding `holds:` a holdable prop, and the
// session passes the compiled placement's HoldsProps to the encounter when it
// launches the run, so the creature starts with the key in its hands, on no
// map, and nobody else can pick it up. Played on the small site
// testdata/a-creature-holds-a-thing-site.yaml, never the castle.

import (
	"context"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
)

const holdSitePath = "testdata/a-creature-holds-a-thing-site.yaml"

// holdSaves is a character store that counts saves.
type holdSaves struct {
	*fakeCharacters
	mu    sync.Mutex
	saves int
}

func (h *holdSaves) SaveCharacter(ctx context.Context, data *character.Data) error {
	h.mu.Lock()
	h.saves++
	h.mu.Unlock()
	return h.fakeCharacters.SaveCharacter(ctx, data)
}

// holdScene is the site launched for alice and bob, free roam.
type holdScene struct {
	t    *testing.T
	mgr  *session.Manager
	repo *holdSaves
	sess *fakeSessions
	encs *fakeEncounters
	dice *drawDice
}

// newHoldScene launches the site; atTheGate starts the party beside the gate,
// the key-only door beyond the guard.
func newHoldScene(t *testing.T, atTheGate bool) *holdScene {
	t.Helper()
	s := &holdScene{t: t, sess: newFakeSessions(), encs: newFakeEncounters(), dice: &drawDice{}}
	s.repo = &holdSaves{fakeCharacters: newFakeCharacters(talkingFighter("alice"), talkingFighter("bob"))}
	s.manager()
	raw, err := os.ReadFile(holdSitePath)
	require.NoError(t, err)
	text := string(raw)
	if atTheGate {
		require.Contains(t, text, "partyStart: {q: -4, r: 11}")
		text = strings.Replace(text, "partyStart: {q: -4, r: 11}", "partyStart: {q: -3, r: 7}", 1)
	}
	compiled, err := dungeonspec.Load([]byte(text))
	require.NoError(t, err)
	_, err = s.mgr.Launch(context.Background(), &session.LaunchInput{
		Session: "sess", DungeonKey: "hold-site", Dungeon: &compiled, Party: []string{"alice", "bob"},
	})
	require.NoError(t, err)
	lookAgainLive(t, s.mgr, s.repo.fakeCharacters, s.sess, "sess")
	return s
}

// manager builds the host over the scene's stores: called again, it is a
// restart over the same saved world.
func (s *holdScene) manager() {
	var err error
	s.mgr, err = session.NewManager(&session.Config{StatusesLive: true,
		Record: session.DiscardRecord{}, Acts: session.Told(session.DiscardActs{}), Seats: newFakeSeats(),
		CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{}, Dice: s.dice,
		TurnDriver: session.Pass{}, Sessions: s.sess, Encounters: s.encs, Characters: s.repo,
	})
	require.NoError(s.t, err)
}

// heldBy is what a member holds, read from the encounter itself.
func (s *holdScene) heldBy(member string) []string {
	s.t.Helper()
	enc, err := s.mgr.LoadWorldForTest(context.Background(), "sess")
	require.NoError(s.t, err)
	held, err := enc.HeldProps(&encounter.ViewInput{Member: encounter.MemberID(member)})
	require.NoError(s.t, err)
	out := make([]string, 0, len(held))
	for _, id := range held {
		out = append(out, string(id))
	}
	return out
}

func (s *holdScene) hold(member, prop string) error {
	_, err := s.mgr.Hold(context.Background(), &session.HoldInput{Session: "sess", Member: member, Target: prop, Range: 3})
	return err
}

// 1. After launch the guard holds the key: the lantern on the floor can be
// held, the key is not on the floor, and picking it up is refused with nothing
// saved.
func TestACreatureLaunchedHoldsItsKey(t *testing.T) {
	s := newHoldScene(t, false)
	require.NoError(t, s.hold("alice", "lantern"), "the floor prop can be held")
	require.Equal(t, []string{"lantern"}, s.heldBy("alice"))
	require.Contains(t, s.heldBy("guard-1"), "brass-key", "the guard holds the key from the first moment")
	before := lastSeq(storyBeats(t, s.mgr, "sess", "bob"))
	saves := s.repo.saves

	err := s.hold("bob", "brass-key")

	require.ErrorIs(t, err, session.ErrAlreadyHeld, "the key is in the guard's hands, not on the floor")
	require.Equal(t, before, lastSeq(storyBeats(t, s.mgr, "sess", "bob")), "nothing was written")
	require.Equal(t, saves, s.repo.saves, "nothing was saved")
	require.Empty(t, s.heldBy("bob"))
}

// 2. The key-only door refuses a member while the guard holds the key.
func TestAKeyOnlyDoorRefusesWhileTheGuardHoldsTheKey(t *testing.T) {
	s := newHoldScene(t, true)
	doors, err := s.mgr.Doors(context.Background(), &session.DoorsInput{Session: "sess", Member: "bob"})
	require.NoError(t, err)
	var ways []session.DoorApproach
	for _, d := range doors.Doors {
		if strings.HasSuffix(d.ID, "gate-wall-door") && d.Lock != nil {
			ways = d.Lock.Approaches
		}
	}
	require.Equal(t, []session.DoorApproach{{Key: "brass-key"}}, ways, "the gate is locked to the key alone")
	require.Contains(t, s.heldBy("guard-1"), "brass-key", "the guard holds it")

	_, err = s.mgr.Unlock(context.Background(), &session.UnlockInput{
		Session: "sess", Member: "bob", Door: "a-creature-holds-a-thing-site/gate-wall-door",
	})

	require.ErrorIs(t, err, session.ErrLockNeedsKey)
	require.Zero(t, s.dice.count(), "no die was drawn")
}

// 5. Save and load right after launch: the guard still holds the key.
func TestTheGuardStillHoldsTheKeyAfterARestart(t *testing.T) {
	s := newHoldScene(t, false)
	require.Contains(t, s.heldBy("guard-1"), "brass-key")

	s.manager()

	require.Contains(t, s.heldBy("guard-1"), "brass-key", "the holding came back with the run")
	require.ErrorIs(t, s.hold("alice", "brass-key"), session.ErrAlreadyHeld, "and it is still not on the floor")
}

// 3. A guard that holds the key is felled and looted through the session's own
// doors (the lieutenants' cloak scene: one critical blow, then Loot), and the
// looter holds the key. Left out: the unlock after the loot, because that
// scene's site has no door; a holder opens a key-only door in
// TestAHeldKeyOpensAKeyOnlyDoor.
func TestALooterOfAGuardWhoHoldsTheKeyHoldsIt(t *testing.T) {
	text := cloakSite(t,
		"    items: []\n",
		"    items:\n      - id: brass-key\n        kind: prop\n        assetRef: dnd5e:props:dark-fortress:altar_01\n        label: Brass key\n        transform: {x: 0, y: 0, z: 6, rotationY: 0}\n",
		"    propDeclarations: {}\n",
		"    propDeclarations:\n      brass-key:\n        blocksMovement: false\n        blocksLineOfSight: false\n        footprint: {width: 0.3, depth: 0.3, offsetX: 0, offsetZ: 0}\n",
		"    doorBindings:\n      gate-wall-door: {}\n",
		"    propBindings:\n      brass-key:\n        holdable: true\n    doorBindings:\n      gate-wall-door: {}\n",
		"        equipment: [lieutenants-cloak]\n",
		"        equipment: [lieutenants-cloak]\n        holds: [brass-key]\n",
	)
	s := newCloakSceneOn(t, text, "sess-hold", nil, "alice")
	enc, err := s.mgr.LoadWorldForTest(context.Background(), s.id)
	require.NoError(t, err)
	held := func(member string) []string {
		out, herr := enc.HeldProps(&encounter.ViewInput{Member: encounter.MemberID(member)})
		require.NoError(t, herr)
		var ids []string
		for _, id := range out {
			ids = append(ids, string(id))
		}
		return ids
	}
	require.Contains(t, held("guard"), "brass-key", "the guard holds the key until he is felled")
	require.Empty(t, held("alice"), "and she holds nothing")

	_, err = s.loot("alice")
	require.NoError(t, err)

	enc, err = s.mgr.LoadWorldForTest(context.Background(), s.id)
	require.NoError(t, err)
	require.Contains(t, held("alice"), "brass-key", "the looter holds the key")
	require.NotContains(t, held("guard"), "brass-key", "and the body no longer does")
}
