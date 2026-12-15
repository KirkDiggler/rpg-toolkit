// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

// a_pick_needs_the_picks_test.go is rpg-project#1813 at the session: a lock's
// rolled way can need a thing carried, and a member rolls only the ways open
// to them. A lock whose every rolled way is shut for want of a thing refuses
// the attempt before any die, in a sentence naming what is missing.
//
// Played on testdata/a-pick-needs-the-picks-site.yaml, copied from
// a-lock-opens-for-its-key-site.yaml (the smallest site that already has a
// keyed lock): the servants' door rolls `dex` only with the Lockpicks in
// hand, the gate rolls `dex` with the Lockpicks or `str` with nothing. The
// two doors are not in reach of one place, so two scenes, as the key site does.

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
)

const (
	pickSitePath  = "testdata/a-pick-needs-the-picks-site.yaml"
	picksOnlyDoor = "a-pick-needs-the-picks-site/26369b41-e58f-475d-963a-95086d4cd868"
	picksOrStr    = "a-pick-needs-the-picks-site/gate-wall-door"
)

type pickScene struct {
	t   *testing.T
	mgr *session.Manager
	d   *drawDice
}

// newPickScene launches the site with the party beside the servants' door, or,
// atTheGate, beside the gate, the Lockpicks lying beside them.
func newPickScene(t *testing.T, atTheGate bool) *pickScene {
	t.Helper()
	return newPickSceneWith(t, atTheGate, "")
}

// servantsLock is the site's own binding of the servants' door, with its lock,
// as written in the site (the gate's lock has a first line like it, so the
// door's id anchors the rewrite).
const servantsLock = "      26369b41-e58f-475d-963a-95086d4cd868:\n        locked:\n          - { ability: dex, dc: 1, needs: picks }\n"

// newPickSceneWith is newPickScene with the servants' door's lock rewritten to
// the given `locked:` list lines (empty keeps the site's own).
func newPickSceneWith(t *testing.T, atTheGate bool, lock string) *pickScene {
	t.Helper()
	s := &pickScene{t: t, d: &drawDice{}}
	chars := newFakeCharacters(talkingFighter("alice"), talkingFighter("bob"), castingCleric())
	var err error
	s.mgr, err = session.NewManager(&session.Config{
		Record: session.DiscardRecord{}, Acts: session.DiscardActs{}, Seats: newFakeSeats(),
		CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{}, Dice: s.d,
		TurnDriver: session.Pass{}, Sessions: newFakeSessions(), Encounters: newFakeEncounters(), Characters: chars,
	})
	require.NoError(t, err)
	raw, err := os.ReadFile(pickSitePath)
	require.NoError(t, err)
	start, picksAt := "{q: -5, r: 12}", "{x: 3.4641, y: 0, z: 18, rotationY: 0}"
	if atTheGate {
		start, picksAt = "{q: -3, r: 7}", "{x: 2.598, y: 0, z: 10.5, rotationY: 0}"
	}
	require.Contains(t, string(raw), "partyStart: {q: -4, r: 11}")
	require.Contains(t, string(raw), "transform: {x: 3.4641, y: 0, z: 18, rotationY: 0}")
	text := strings.Replace(string(raw), "partyStart: {q: -4, r: 11}", "partyStart: "+start, 1)
	text = strings.Replace(text, "transform: {x: 3.4641, y: 0, z: 18, rotationY: 0}", "transform: "+picksAt, 1)
	if lock != "" {
		require.Contains(t, text, servantsLock)
		text = strings.Replace(text, servantsLock, "      26369b41-e58f-475d-963a-95086d4cd868:\n        locked:\n"+lock, 1)
	}
	compiled, err := dungeonspec.Load([]byte(text))
	require.NoError(t, err)
	_, err = s.mgr.Launch(context.Background(), &session.LaunchInput{
		Session: "sess", DungeonKey: "pick-site", Dungeon: &compiled, Party: []string{"alice", "bob", "cleric"},
	})
	require.NoError(t, err)
	return s
}

func (s *pickScene) pickUp(member string) {
	s.t.Helper()
	_, err := s.mgr.Hold(context.Background(), &session.HoldInput{
		Session: "sess", Member: member, Target: "picks", Range: 3,
	})
	require.NoError(s.t, err, "%s picks up the Lockpicks", member)
}

func (s *pickScene) unlock(member, door string) (*session.UnlockOutput, error) {
	return s.mgr.Unlock(context.Background(), &session.UnlockInput{Session: "sess", Member: member, Door: door})
}

// 1. Positive first: the member who holds the picks opens the door with a roll told.
func TestAMemberHoldingThePicksRollsTheirWay(t *testing.T) {
	s := newPickScene(t, false)
	s.pickUp("alice")

	out, err := s.unlock("alice", picksOnlyDoor)

	require.NoError(t, err)
	require.Positive(t, s.d.count(), "a die was drawn")
	require.True(t, out.Beaten)
	require.Equal(t, "dex", out.Applied.Ability)
	require.Equal(t, "picks", out.Applied.Needs)
	require.Equal(t, "open", out.Door.State)
}

// 2. Empty-handed, the same door is refused before any die, on a fresh run.
func TestAMemberWithoutThePicksIsRefusedBeforeAnyDie(t *testing.T) {
	s := newPickScene(t, false)
	before := lastSeq(storyBeats(t, s.mgr, "sess", "bob"))

	out, err := s.unlock("bob", picksOnlyDoor)

	require.ErrorIs(t, err, session.ErrLockNeedsThing)
	require.Nil(t, out)
	require.Contains(t, err.Error(), `picking the lock on "`+picksOnlyDoor+`" needs the Lockpicks`)
	require.Zero(t, s.d.count(), "no die was drawn")
	require.Equal(t, before, lastSeq(storyBeats(t, s.mgr, "sess", "bob")), "nothing was written")
	require.Equal(t, "locked", doorOf(t, s, "bob", picksOnlyDoor).State)
}

// 3. Empty-handed, a door with a way that needs nothing rolls that way.
func TestAMemberWithoutThePicksRollsTheWayThatNeedsNothing(t *testing.T) {
	s := newPickScene(t, true)

	out, err := s.unlock("bob", picksOrStr)

	require.NoError(t, err)
	require.Equal(t, "str", out.Applied.Ability, "the applied way told is str")
	require.Empty(t, out.Applied.Needs)
}

func doorOf(t *testing.T, s *pickScene, member, id string) session.Door {
	t.Helper()
	out, err := s.mgr.Doors(context.Background(), &session.DoorsInput{Session: "sess", Member: member})
	require.NoError(t, err)
	for _, d := range out.Doors {
		if d.ID == id {
			return d
		}
	}
	require.FailNow(t, "no such door", id)
	return session.Door{}
}

// 4. The door's ways, as the session reads them out, carry what each needs.
func TestADoorsWaysSayWhatEachNeeds(t *testing.T) {
	s := newPickScene(t, true)

	door := doorOf(t, s, "bob", picksOrStr)

	require.NotNil(t, door.Lock)
	require.Equal(t, []session.DoorApproach{
		{Ability: "dex", DC: 1, Needs: "picks"},
		{Ability: "str", DC: 1},
	}, door.Lock.Approaches)
}

// 5. A door whose needing dex way is strictly the better one (DC 1 against DC
// 30) still gives it to nobody who lacks the picks: the empty-handed member is
// handed the str way alone, so it is str that is applied and the door holds.
// Positive first: the holder of the picks takes the dex way on the same door.
func TestAShutWayIsNeverTheOneAppliedEvenWhenItIsTheBetter(t *testing.T) {
	const lock = "          - { ability: dex, dc: 1, needs: picks }\n          - { ability: str, dc: 30 }\n"

	holder := newPickSceneWith(t, false, lock)
	holder.pickUp("alice")
	opened, err := holder.unlock("alice", picksOnlyDoor)
	require.NoError(t, err)
	require.Equal(t, "dex", opened.Applied.Ability, "with the picks the better way is open")
	require.True(t, opened.Beaten)

	s := newPickSceneWith(t, false, lock)
	out, err := s.unlock("bob", picksOnlyDoor)
	require.NoError(t, err)
	require.Equal(t, "str", out.Applied.Ability, "empty-handed, only the str way was handed to the rules")
	require.Equal(t, 30, out.DC)
	require.False(t, out.Beaten, "and a DC 30 is not beaten on a 10")
	require.Equal(t, "locked", doorOf(t, s, "bob", picksOnlyDoor).State)
}

// 6. A key way beside a needing dex way, held by nobody: the key opens nothing
// for one who has none, the dex way is shut, and the refusal names the thing the
// dex way needs (the current behaviour, pinned).
func TestAKeyWayBesideAShutWayStillRefusesNamingTheThing(t *testing.T) {
	const lock = "          - { key: gloves }\n          - { ability: dex, dc: 1, needs: picks }\n"

	holder := newPickSceneWith(t, false, lock)
	holder.pickUp("alice")
	rolled, err := holder.unlock("alice", picksOnlyDoor)
	require.NoError(t, err, "positive first: the picks open the dex way beside the key way")
	require.Equal(t, "dex", rolled.Applied.Ability)

	s := newPickSceneWith(t, false, lock)
	out, err := s.unlock("bob", picksOnlyDoor)
	require.ErrorIs(t, err, session.ErrLockNeedsThing)
	require.Nil(t, out)
	require.Contains(t, err.Error(), "needs the Lockpicks")
	require.Zero(t, s.d.count(), "no die was drawn")
}
