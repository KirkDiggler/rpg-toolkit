// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

// a_lock_opens_for_its_key_test.go is rpg-project#1448's step 3 at the
// session: a lock may list a KEY as a way through, and the session asks the
// member's sheet (the same read a line's `has` uses) before any die is staged.
// The key's holder opens with no roll and is told which key; everyone else
// rolls against the lock's checks alone; a key-only lock refuses one without
// the key. Played on the small site testdata/a-lock-opens-for-its-key-site.yaml,
// never the castle. A key reaches a sheet by a REAL give (the line hand-key),
// and a die a waiting roll asks about by a REAL Guidance cast.

import (
	"context"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/mind/machine"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/magicitems"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

const (
	keySitePath = "testdata/a-lock-opens-for-its-key-site.yaml"
	twoWayDoor  = "a-lock-opens-for-its-key-site/26369b41-e58f-475d-963a-95086d4cd868"
	keyOnlyDoor = "a-lock-opens-for-its-key-site/gate-wall-door"
)

// drawDice counts every die drawn from it: scripted faces first, then 10.
type drawDice struct {
	mu    sync.Mutex
	rolls []int
	drawn int
}

func (d *drawDice) Roll(_ context.Context, size int) (int, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	face := 10
	if d.drawn < len(d.rolls) {
		face = d.rolls[d.drawn]
	}
	d.drawn++
	return onTheDie(face, size), nil
}

func (d *drawDice) RollN(ctx context.Context, count, size int) ([]int, error) {
	out := make([]int, 0, count)
	for i := 0; i < count; i++ {
		face, err := d.Roll(ctx, size)
		if err != nil {
			return nil, err
		}
		out = append(out, face)
	}
	return out, nil
}

func (d *drawDice) count() int {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.drawn
}

// keyScene is the site launched for alice, bob and a cleric, free roam.
type keyScene struct {
	t     *testing.T
	mgr   *session.Manager
	chars *fakeCharacters
	sess  *fakeSessions
	encs  *fakeEncounters
	dice  *drawDice
}

// newKeyScene launches the site with the party beside the servants' door (the
// two-way door), or, when atTheGate, beside the gate (the key-only door).
func newKeyScene(t *testing.T, atTheGate bool, rolls ...int) *keyScene {
	t.Helper()
	return newKeySceneWith(t, atTheGate, nil, rolls...)
}

// newKeySceneWith is newKeyScene with the compiled site's own hand on it.
func newKeySceneWith(
	t *testing.T, atTheGate bool, edit func(*dungeonspec.Compiled), rolls ...int,
) *keyScene {
	t.Helper()
	s := &keyScene{t: t, sess: newFakeSessions(), encs: newFakeEncounters(), dice: &drawDice{rolls: rolls}}
	s.chars = newFakeCharacters(talkingFighter("alice"), talkingFighter("bob"), castingCleric())
	s.manager()
	raw, err := os.ReadFile(keySitePath)
	require.NoError(t, err)
	start := "{q: -5, r: 12}"
	if atTheGate {
		start = "{q: -3, r: 7}"
	}
	require.Contains(t, string(raw), "partyStart: {q: -4, r: 11}")
	text := strings.Replace(string(raw), "partyStart: {q: -4, r: 11}", "partyStart: "+start, 1)
	compiled, err := dungeonspec.Load([]byte(text))
	require.NoError(t, err)
	if edit != nil {
		edit(&compiled)
	}
	_, err = s.mgr.Launch(context.Background(), &session.LaunchInput{
		Session: "sess", DungeonKey: "key-site", Dungeon: &compiled, Party: []string{"alice", "bob", "cleric"},
	})
	require.NoError(t, err)
	return s
}

// manager builds the host over the scene's stores: called again, it is a
// restart over the same saved world.
func (s *keyScene) manager() {
	var err error
	s.mgr, err = session.NewManager(&session.Config{
		Record: session.DiscardRecord{}, Acts: session.DiscardActs{}, Seats: newFakeSeats(),
		CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{}, Dice: s.dice,
		TurnDriver: session.Pass{}, Sessions: s.sess, Encounters: s.encs, Characters: s.chars,
	})
	require.NoError(s.t, err)
}

func (s *keyScene) say(member, line string) {
	s.t.Helper()
	_, err := speakAsOffered(context.Background(), s.mgr, &session.SpeakInput{
		Session: "sess", Member: member, Target: "guard-1", OptionID: line,
	})
	require.NoError(s.t, err)
}

func (s *keyScene) unlock(member, door string) (*session.UnlockOutput, error) {
	return s.mgr.Unlock(context.Background(), &session.UnlockInput{Session: "sess", Member: member, Door: door})
}

func (s *keyScene) door(member, id string) session.Door {
	s.t.Helper()
	out, err := s.mgr.Doors(context.Background(), &session.DoorsInput{Session: "sess", Member: member})
	require.NoError(s.t, err)
	for _, d := range out.Doors {
		if d.ID == id {
			return d
		}
	}
	require.FailNow(s.t, "no such door", "%s sees no %s in %v", member, id, out.Doors)
	return session.Door{}
}

func (s *keyScene) react(member string) session.Declaration {
	out, err := s.mgr.Afford(context.Background(), &session.AffordInput{Session: "sess", Member: member})
	require.NoError(s.t, err)
	return declarationsByVerb(out.Declarations)[session.VerbReact]
}

// 1. Given the key by the line, the member opens the two-way door with no roll.
func TestAKeyOpensTheTwoWayDoorWithNoRoll(t *testing.T) {
	s := newKeyScene(t, false)
	s.say("alice", "hand-key")
	drawn := s.dice.count()

	out, err := s.unlock("alice", twoWayDoor)

	require.NoError(t, err)
	require.NotNil(t, out.Key, "she is told which key")
	require.Equal(t, session.UnlockKey{Item: "brass-key", Name: "Brass key"}, *out.Key)
	require.True(t, out.Beaten)
	require.Zero(t, out.Total)
	require.Zero(t, out.DC)
	require.Equal(t, "open", out.Door.State)
	require.Equal(t, drawn, s.dice.count(), "no die was drawn")
	require.Empty(t, s.react("alice").ID, "and no roll window is open")
}

// 2. Without the key the same door rolls against its one check.
func TestWithoutTheKeyTheTwoWayDoorRollsItsCheckAlone(t *testing.T) {
	s := newKeyScene(t, false)

	out, err := s.unlock("bob", twoWayDoor)

	require.NoError(t, err)
	require.Nil(t, out.Key)
	require.Equal(t, session.DoorApproach{Ability: "dex", DC: 13}, out.Applied, "the check was the only way handed to the rules")
	require.Positive(t, s.dice.count(), "a die was drawn")
}

// 3. The key-only door without the key refuses, with nothing spent or written.
func TestAKeyOnlyDoorRefusesOneWithoutTheKey(t *testing.T) {
	s := newKeyScene(t, true)
	beforeSeq := lastSeq(storyBeats(t, s.mgr, "sess", "bob"))
	sheet := storedSheet(t, s.chars, "bob")

	out, err := s.unlock("bob", keyOnlyDoor)

	require.ErrorIs(t, err, session.ErrLockNeedsKey)
	require.Nil(t, out)
	require.Contains(t, err.Error(), "opens only to its key")
	require.Zero(t, s.dice.count(), "no die was drawn")
	require.Equal(t, beforeSeq, lastSeq(storyBeats(t, s.mgr, "sess", "bob")), "nothing was written")
	require.Equal(t, sheet, storedSheet(t, s.chars, "bob"))
	require.Equal(t, "locked", s.door("bob", keyOnlyDoor).State, "the door stays locked")
}

// 4. The key-only door with the key opens.
func TestAKeyOpensAKeyOnlyDoor(t *testing.T) {
	s := newKeyScene(t, true)
	s.say("alice", "hand-key")

	out, err := s.unlock("alice", keyOnlyDoor)

	require.NoError(t, err)
	require.NotNil(t, out.Key)
	require.Equal(t, "open", out.Door.State)
}

// 5. A thing with the same id copied from ANOTHER site does not open it.
func TestAKeyFromAnotherSiteDoesNotOpenTheLock(t *testing.T) {
	s := newKeyScene(t, true)
	sheet := storedSheet(t, s.chars, "bob")
	other, err := magicitems.New("brass-key-elsewhere", magicitems.Description{
		Name: "Brass key", Ref: core.Ref{Module: "site", Type: "items", ID: "brass-key"},
	}, magicitems.Stamp{Site: "another-site", Item: "brass-key", Version: "v"})
	require.NoError(t, err)
	require.NoError(t, character.AddItem(sheet, other), "through the rules' own door")
	require.NoError(t, s.chars.SaveCharacter(context.Background(), sheet))

	_, err = s.unlock("bob", keyOnlyDoor)
	require.ErrorIs(t, err, session.ErrLockNeedsKey, "another site's key is no key here")

	s.say("bob", "hand-key")
	out, err := s.unlock("bob", keyOnlyDoor)
	require.NoError(t, err, "this site's key is")
	require.Equal(t, "open", out.Door.State)
}

// 6. A lock being worked by another member's waiting roll refuses the key
// holder too, and the door stays locked.
func TestALockBeingWorkedRefusesTheKeyHolderToo(t *testing.T) {
	s := newKeyScene(t, false, 1, 1, 1)
	s.say("bob", "hand-key")
	castGuidanceOnKey(t, s, "alice")
	out, err := s.unlock("alice", twoWayDoor)
	require.NoError(t, err)
	require.True(t, out.Paused, "alice rolls against the check and is asked about her die")

	_, err = s.unlock("bob", twoWayDoor)

	require.ErrorIs(t, err, session.ErrLockWorked, "even the key's holder")
	require.Equal(t, "locked", s.door("bob", twoWayDoor).State)
}

// 6b. A post holding the door answers its refusal, key or no key, and the door
// stays locked.
func TestAPostHoldingTheDoorAnswersItsRefusalToTheKeyHolder(t *testing.T) {
	ref, err := core.ParseString("dnd5e:machines:vault-post")
	require.NoError(t, err)
	s := newKeySceneWith(t, false, func(c *dungeonspec.Compiled) {
		skeleton := monsterAt("skel-1", refs.Monsters.Skeleton().String(), 0, 0)
		behind := spatial.Position{X: -6, Y: 13}
		skeleton.At = authoredOf(behind)
		skeleton.Faction = "garrison"
		skeleton.Behaviors.Instances[0].Instance.Recipe = machine.Recipe{
			Ref: *ref, Initial: "idle", States: map[string]machine.State{"idle": {}, "posted": {}},
		}
		skeleton.Posts = map[string]encounter.Post{"posted": {Door: twoWayDoor, Cells: []spatial.Position{behind}}}
		c.Monsters = append(c.Monsters, skeleton)
	})
	s.say("alice", "hand-key")
	data := s.encs.byID["sess"]
	for i := range data.Members {
		if data.Members[i].ID == "skel-1" {
			b := data.Members[i].Behaviors
			require.NotNil(t, b)
			for j := range b.Progress.Instances {
				if b.Progress.Instances[j].ID == b.BodyInstance {
					b.Progress.Instances[j].Blob.State = "posted"
				}
			}
		}
	}

	out, err := s.unlock("alice", twoWayDoor)

	require.NoError(t, err, "a post's hold is an answer, never an error")
	require.NotNil(t, out.Refused, "the post answers")
	require.Nil(t, out.Key, "and no key was used")
	require.Equal(t, "locked", s.door("alice", twoWayDoor).State)
}

// castGuidanceOnKey is a real Guidance cast through the Cast door.
func castGuidanceOnKey(t *testing.T, s *keyScene, target string) {
	t.Helper()
	out, err := s.mgr.Afford(context.Background(), &session.AffordInput{Session: "sess", Member: "cleric"})
	require.NoError(t, err)
	var cast session.Declaration
	for _, d := range out.Declarations {
		if d.Verb == session.VerbCast && d.Spell != nil && d.Spell.Ref == refs.Spells.Guidance().String() {
			cast = d
		}
	}
	require.NotEmpty(t, cast.ID, "the cleric is offered Guidance")
	_, err = s.mgr.Cast(context.Background(), &session.CastInput{
		Session: "sess", Member: "cleric", DeclarationID: cast.ID, Target: target,
	})
	require.NoError(t, err)
}

// 7. After the key opens it, another member is told it opened, the record's
// beat says the key was the way, and nobody hears a crash.
func TestAnotherMemberIsToldAKeyOpenedTheDoor(t *testing.T) {
	s := newKeyScene(t, false)
	s.say("alice", "hand-key")
	before := lastSeq(storyBeats(t, s.mgr, "sess", "bob"))

	_, err := s.unlock("alice", twoWayDoor)
	require.NoError(t, err)

	after := storyBeatsAfter(t, s.mgr, "sess", "bob", before)
	doors := beatsNamed(after, encounter.BeatDoor)
	require.Len(t, doors, 1, "bob is told the door changed")
	require.Equal(t, "open", doors[0].Fields["state"])
	applied, ok := doors[0].Fields["applied"].(map[string]any)
	require.True(t, ok, "the beat names the way")
	require.Equal(t, "brass-key", applied["key"])
	require.Empty(t, beatsNamed(after, encounter.BeatHeard), "nobody hears a crash")
}

// 8. The door view shows the lock's ways with the key way's Key set.
func TestTheDoorViewShowsTheKeyWayWithNoAbilityOrDC(t *testing.T) {
	s := newKeyScene(t, false)

	lock := s.door("bob", twoWayDoor).Lock

	require.NotNil(t, lock)
	require.Equal(t, []session.DoorApproach{{Ability: "dex", DC: 13}, {Key: "brass-key"}}, lock.Approaches)
}

// 9. Save and load between the give and the unlock: the key still opens it.
func TestTheKeyStillOpensTheDoorAfterARestart(t *testing.T) {
	s := newKeyScene(t, true)
	s.say("alice", "hand-key")

	s.manager()
	out, err := s.unlock("alice", keyOnlyDoor)

	require.NoError(t, err)
	require.NotNil(t, out.Key)
}
