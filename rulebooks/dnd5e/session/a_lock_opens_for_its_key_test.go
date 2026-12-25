// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

// a_lock_opens_for_its_key_test.go is rpg-project#1448's step 3 at the
// session: a lock may list a KEY as a way through, a key is a HOLDABLE PROP the
// encounter says who holds, and the session asks the scene before any die is
// staged and reads no sheet. The key's holder opens with no roll and is told
// which key; everyone else rolls against the lock's checks alone; a key-only
// lock refuses one without the key. Played on the small site
// testdata/a-lock-opens-for-its-key-site.yaml, never the castle. A member holds
// the key by a REAL Hold, and a die a waiting roll asks about comes from a REAL
// Guidance cast.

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

// sheetTraffic is a character store that counts the reads and the saves of each
// sheet.
type sheetTraffic struct {
	*fakeCharacters
	mu     sync.Mutex
	reads  map[string]int
	writes map[string]int
}

func (r *sheetTraffic) GetCharacter(ctx context.Context, id string) (*character.Data, error) {
	r.mu.Lock()
	r.reads[id]++
	r.mu.Unlock()
	return r.fakeCharacters.GetCharacter(ctx, id)
}

func (r *sheetTraffic) SaveCharacter(ctx context.Context, data *character.Data) error {
	r.mu.Lock()
	r.writes[data.ID]++
	r.mu.Unlock()
	return r.fakeCharacters.SaveCharacter(ctx, data)
}

func (r *sheetTraffic) readsOf(id string) int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.reads[id]
}

func (r *sheetTraffic) savesOf(id string) int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.writes[id]
}

// keyScene is the site launched for alice, bob and a cleric, free roam.
type keyScene struct {
	t        *testing.T
	mgr      *session.Manager
	chars    *fakeCharacters
	repo     *sheetTraffic
	sess     *fakeSessions
	encs     *fakeEncounters
	dice     *drawDice
	compiled dungeonspec.Compiled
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
	s.repo = &sheetTraffic{fakeCharacters: s.chars, reads: map[string]int{}, writes: map[string]int{}}
	s.manager()
	raw, err := os.ReadFile(keySitePath)
	require.NoError(t, err)
	// The party starts beside the servants' door with the key beside it, or, at
	// the gate, beside the gate with the key beside that.
	start, keyAt := "{q: -5, r: 12}", "{x: 3.4641, y: 0, z: 18, rotationY: 0}"
	if atTheGate {
		start, keyAt = "{q: -3, r: 7}", "{x: 2.598, y: 0, z: 10.5, rotationY: 0}"
	}
	require.Contains(t, string(raw), "partyStart: {q: -4, r: 11}")
	require.Contains(t, string(raw), "transform: {x: 3.4641, y: 0, z: 18, rotationY: 0}")
	text := strings.Replace(string(raw), "partyStart: {q: -4, r: 11}", "partyStart: "+start, 1)
	text = strings.Replace(text, "transform: {x: 3.4641, y: 0, z: 18, rotationY: 0}", "transform: "+keyAt, 1)
	compiled, err := dungeonspec.Load([]byte(text))
	require.NoError(t, err)
	if edit != nil {
		edit(&compiled)
	}
	s.compiled = compiled
	_, err = s.mgr.Launch(context.Background(), &session.LaunchInput{
		Session: "sess", DungeonKey: "key-site", Dungeon: &compiled, Party: []string{"alice", "bob", "cleric"},
	})
	require.NoError(t, err)
	lookAgainLive(t, s.mgr, s.repo.fakeCharacters, s.sess, "sess")
	return s
}

// manager builds the host over the scene's stores: called again, it is a
// restart over the same saved world.
func (s *keyScene) manager() {
	var err error
	s.mgr, err = session.NewManager(&session.Config{StatusesLive: true,
		Record: session.DiscardRecord{}, Acts: session.Told(session.DiscardActs{}), Seats: newFakeSeats(),
		CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{}, Dice: s.dice,
		TurnDriver: session.Pass{}, Sessions: s.sess, Encounters: s.encs, Characters: s.repo,
	})
	require.NoError(s.t, err)
}

// hold is a member picking the key up, by the hold verb.
func (s *keyScene) hold(member string) {
	s.t.Helper()
	_, err := s.mgr.Hold(context.Background(), &session.HoldInput{
		Session: "sess", Member: member, Target: "brass-key", Range: 3,
	})
	require.NoError(s.t, err, "%s holds the key", member)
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

// 1. The member who holds the key opens the two-way door with no roll, and the
// sheet is neither read nor saved by the unlock.
func TestAHeldKeyOpensTheTwoWayDoorWithNoRollAndNoSheet(t *testing.T) {
	s := newKeyScene(t, false)
	s.hold("alice")
	drawn, reads, saves := s.dice.count(), s.repo.readsOf("alice"), s.repo.savesOf("alice")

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
	require.Equal(t, saves, s.repo.savesOf("alice"), "her sheet was not saved by the unlock")

	// The wrapper does count: a line that gives an inventory item reads and
	// saves the same sheet.
	s.say("alice", "give-cloak")
	require.Greater(t, s.repo.readsOf("alice"), reads, "a give reads her sheet")
	require.Greater(t, s.repo.savesOf("alice"), saves, "and saves it")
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
	reads, saves := s.repo.readsOf("bob"), s.repo.savesOf("bob")
	// The baseline: a refusal that never reaches the key step (a door that is
	// nowhere) reads the sheet as much as any verb's opening does.
	_, err := s.unlock("bob", "a-lock-opens-for-its-key-site/nowhere")
	require.ErrorIs(t, err, session.ErrNoConnection)
	baseline := s.repo.readsOf("bob") - reads
	reads = s.repo.readsOf("bob")

	out, err := s.unlock("bob", keyOnlyDoor)

	require.ErrorIs(t, err, session.ErrLockNeedsKey)
	require.Nil(t, out)
	require.Contains(t, err.Error(), "opens only to its key")
	require.Zero(t, s.dice.count(), "no die was drawn")
	require.Equal(t, beforeSeq, lastSeq(storyBeats(t, s.mgr, "sess", "bob")), "nothing was written")
	require.Equal(t, sheet, storedSheet(t, s.chars, "bob"))
	require.Equal(t, saves, s.repo.savesOf("bob"), "and nothing saved")
	require.Equal(t, baseline, s.repo.readsOf("bob")-reads, "and his sheet was not read for a key: no more than a refusal that never reaches it")
	require.Equal(t, "locked", s.door("bob", keyOnlyDoor).State, "the door stays locked")
	s.say("bob", "give-cloak")
	require.Greater(t, s.repo.readsOf("bob"), reads, "the wrapper counts: a give reads his sheet")
}

// 4. The key-only door with the key opens.
func TestAHeldKeyOpensAKeyOnlyDoor(t *testing.T) {
	s := newKeyScene(t, true)
	s.hold("alice")

	out, err := s.unlock("alice", keyOnlyDoor)

	require.NoError(t, err)
	require.NotNil(t, out.Key)
	require.Equal(t, "open", out.Door.State)
}

// 5. The opener must be the holder: while one member holds the key, the other's
// unlock of the two-way door rolls, of the key-only door is refused, and the
// holder's opens each. (The two doors are not in reach of one place, so two
// scenes: the servants' door, and the gate.)
func TestAKeyOpensTheDoorOnlyForItsHolder(t *testing.T) {
	servants := newKeyScene(t, false, 1, 1)
	servants.hold("alice")
	rolled, err := servants.unlock("bob", twoWayDoor)
	require.NoError(t, err, "bob rolls against the check")
	require.Nil(t, rolled.Key, "the key is not his to use")
	require.False(t, rolled.Beaten, "and he missed")
	require.Positive(t, servants.dice.count(), "a die was drawn for him")
	opened, err := servants.unlock("alice", twoWayDoor)
	require.NoError(t, err)
	require.NotNil(t, opened.Key, "the holder's opens")
	require.Equal(t, "open", opened.Door.State)

	gate := newKeyScene(t, true)
	gate.hold("alice")
	_, err = gate.unlock("bob", keyOnlyDoor)
	require.ErrorIs(t, err, session.ErrLockNeedsKey, "the key-only door is refused to him")
	opened, err = gate.unlock("alice", keyOnlyDoor)
	require.NoError(t, err)
	require.NotNil(t, opened.Key, "and the holder opens it")
}

// 6. A lock being worked by another member's waiting roll refuses the key
// holder too, and the door stays locked.
func TestALockBeingWorkedRefusesTheKeyHolderToo(t *testing.T) {
	s := newKeyScene(t, false, 1, 1, 1)
	s.hold("bob")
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
	s.hold("alice")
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
	s.hold("alice")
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

// 10. Save and load between the hold and the unlock: the key still opens it.
func TestTheHeldKeyStillOpensTheDoorAfterARestart(t *testing.T) {
	s := newKeyScene(t, true)
	s.hold("alice")

	s.manager()
	out, err := s.unlock("alice", keyOnlyDoor)

	require.NoError(t, err)
	require.NotNil(t, out.Key)
}

// 9. THE RULING: a key is the encounter's, held, never carried on a sheet. A
// member picks it up and the run ends; in a new run on the same site with the
// same character nobody holds it, it lies where the site put it, and the
// sheet never carried it.
func TestARestartedRunStartsWithNobodyHoldingTheKey(t *testing.T) {
	s := newKeyScene(t, false)
	s.hold("alice")
	s.say("alice", "give-cloak")
	held := func(run string) []string {
		out, err := s.mgr.Knowledge(context.Background(), &session.KnowledgeInput{Session: run, Member: "alice", Player: "player-alice"})
		require.NoError(t, err)
		return out.Holding
	}
	require.Equal(t, []string{"brass-key"}, held("sess"), "the read works in the old run: she holds the key")
	_, err := s.mgr.Hold(context.Background(), &session.HoldInput{Session: "sess", Member: "bob", Target: "brass-key", Range: 3})
	require.ErrorIs(t, err, session.ErrAlreadyHeld, "and in the old run it is hers: bob cannot pick it up")
	_, err = s.mgr.End(context.Background(), &session.EndInput{Session: "sess", Ending: session.EndingWithdrawn})
	require.NoError(t, err)

	_, err = s.mgr.Launch(context.Background(), &session.LaunchInput{
		Session: "sess2", DungeonKey: "key-site", Dungeon: &s.compiled, Party: []string{"alice", "bob", "cleric"},
	})
	require.NoError(t, err, "the same site, the same characters")
	lookAgainLive(t, s.mgr, s.repo.fakeCharacters, s.sess, "sess2")

	require.Empty(t, held("sess2"), "she holds nothing in the new run")
	// It lies where the site put it: another member can pick it up now, as
	// they could not while she held it in the old run.
	_, err = s.mgr.Hold(context.Background(), &session.HoldInput{Session: "sess2", Member: "bob", Target: "brass-key", Range: 3})
	require.NoError(t, err, "the key lies unheld in the new run")
	require.Equal(t, []string{"brass-key"}, heldBy(t, s, "sess2", "bob"), "and bob holds it now")
	var rows []string
	for _, a := range heldAuthored(storedSheet(t, s.chars, "alice")) {
		rows = append(rows, a.From.Item)
	}
	require.Contains(t, rows, "lieutenants-cloak", "her sheet holds the inventory item a line gave her")
	require.NotContains(t, rows, "brass-key", "and never carried the key")
}

// heldBy is what a member holds in a run, by the knowledge view.
func heldBy(t *testing.T, s *keyScene, run, member string) []string {
	t.Helper()
	out, err := s.mgr.Knowledge(context.Background(), &session.KnowledgeInput{Session: run, Member: member, Player: "player-" + member})
	require.NoError(t, err)
	return out.Holding
}
