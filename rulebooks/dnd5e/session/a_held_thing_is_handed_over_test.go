// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

// a_held_thing_is_handed_over_test.go is rpg-project#1448's "an npc can give
// the key" at the session: a line's row hands a HELD thing over (the encounter
// moves it and weighs who holds it) and the hold act says who it came from, so
// a host can tell a hand-over from a pick-up. Played on the small site
// testdata/a-held-thing-is-handed-over-site.yaml, never the castle. A member
// holds a thing by a REAL Hold, coins arrive by a line that gives them, and a die
// a waiting roll asks about comes from a REAL Guidance cast.

import (
	"context"
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
)

const (
	handSitePath = "testdata/a-held-thing-is-handed-over-site.yaml"
	handGate     = "a-held-thing-is-handed-over-site/gate-wall-door"
)

// handScene is the site launched for alice, bob and a cleric, free roam.
type handScene struct {
	t     *testing.T
	mgr   *session.Manager
	chars *fakeCharacters
	repo  *sheetTraffic
	sess  *fakeSessions
	encs  *fakeEncounters
	dice  *drawDice
}

// newHandScene launches the site; atTheGate starts the party beside the gate,
// the key-only door beyond the guard.
func newHandScene(t *testing.T, atTheGate bool, rolls ...int) *handScene {
	t.Helper()
	s := &handScene{t: t, sess: newFakeSessions(), encs: newFakeEncounters(), dice: &drawDice{rolls: rolls}}
	s.chars = newFakeCharacters(talkingFighter("alice"), talkingFighter("bob"), castingCleric())
	s.repo = &sheetTraffic{fakeCharacters: s.chars, reads: map[string]int{}, writes: map[string]int{}}
	s.manager()
	raw, err := os.ReadFile(handSitePath)
	require.NoError(t, err)
	text := string(raw)
	if atTheGate {
		require.Contains(t, text, "partyStart: {q: -4, r: 11}")
		text = strings.Replace(text, "partyStart: {q: -4, r: 11}", "partyStart: {q: -3, r: 7}", 1)
	}
	compiled, err := dungeonspec.Load([]byte(text))
	require.NoError(t, err)
	_, err = s.mgr.Launch(context.Background(), &session.LaunchInput{
		Session: "sess", DungeonKey: "hand-site", Dungeon: &compiled, Party: []string{"alice", "bob", "cleric"},
	})
	require.NoError(t, err)
	lookAgainLive(t, s.mgr, s.repo.fakeCharacters, s.sess, "sess")
	return s
}

// manager builds the host over the scene's stores: called again, it is a
// restart over the same saved world.
func (s *handScene) manager() {
	var err error
	s.mgr, err = session.NewManager(&session.Config{StatusesLive: true,
		Record: session.DiscardRecord{}, Acts: session.Told(session.DiscardActs{}), Seats: newFakeSeats(),
		CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{}, Dice: s.dice,
		TurnDriver: session.Pass{}, Sessions: s.sess, Encounters: s.encs, Characters: s.repo,
	})
	require.NoError(s.t, err)
}

func (s *handScene) heldBy(member string) []string {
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

func (s *handScene) hold(member, prop string) {
	s.t.Helper()
	_, err := s.mgr.Hold(context.Background(), &session.HoldInput{Session: "sess", Member: member, Target: prop, Range: 3})
	require.NoError(s.t, err, "%s holds %s", member, prop)
}

func (s *handScene) trySay(member, line string) error {
	_, err := speakAsOffered(context.Background(), s.mgr, &session.SpeakInput{
		Session: "sess", Member: member, Target: "guard-1", OptionID: line,
	})
	return err
}

func (s *handScene) say(member, line string) {
	s.t.Helper()
	require.NoError(s.t, s.trySay(member, line), "%s says %s", member, line)
}

func (s *handScene) offered(member string) []string {
	out, err := s.mgr.Afford(context.Background(), &session.AffordInput{Session: "sess", Member: member})
	require.NoError(s.t, err)
	var ids []string
	for _, d := range out.Declarations {
		for _, row := range d.SpeakOptions {
			if row.Target == "guard-1" {
				ids = append(ids, row.OptionID)
			}
		}
	}
	return ids
}

// holdActs are the hold acts a member received, in order, each encoded as the
// transport encodes an act body.
func (s *handScene) holdActs(member string) []map[string]any {
	s.t.Helper()
	var out []map[string]any
	for _, act := range actsOf(s.t, s.mgr, member, "").Acts {
		if body, ok := act.Body.(session.HoldAct); ok {
			raw, err := json.Marshal(body)
			require.NoError(s.t, err)
			var fields map[string]any
			require.NoError(s.t, json.Unmarshal(raw, &fields))
			out = append(out, fields)
		}
	}
	return out
}

func (s *handScene) shown(member string) []string {
	var words []string
	for _, b := range beatsNamed(storyBeats(s.t, s.mgr, "sess", member), encounter.BeatShown) {
		if w, ok := b.Fields["words"].(string); ok {
			words = append(words, w)
		}
	}
	return words
}

// 1. A member says the line that gives the key: they hold it, the guard does
// not, and the key-only door opens to them, naming "Brass key".
func TestAGuardHandsTheKeyOverAndTheDoorOpens(t *testing.T) {
	s := newHandScene(t, true)
	require.Contains(t, s.heldBy("guard-1"), "brass-key", "the guard holds it first")
	require.Empty(t, s.heldBy("alice"))

	s.say("alice", "give-key")

	require.Equal(t, []string{"brass-key"}, s.heldBy("alice"), "she holds it now")
	require.NotContains(t, s.heldBy("guard-1"), "brass-key", "and he does not")
	out, err := s.mgr.Unlock(context.Background(), &session.UnlockInput{Session: "sess", Member: "alice", Door: handGate})
	require.NoError(t, err)
	require.NotNil(t, out.Key)
	require.Equal(t, session.UnlockKey{Item: "brass-key", Name: "Brass key"}, *out.Key)
	require.Equal(t, "open", out.Door.State)
}

// 2. The witness is told who it came from; a pick-up has no giver.
func TestAHandOverSaysWhoItCameFromAndAPickUpDoesNot(t *testing.T) {
	s := newHandScene(t, false)
	s.say("alice", "give-key")
	acts := s.holdActs("bob")
	require.Len(t, acts, 1, "bob saw the hand-over")
	require.Equal(t, map[string]any{"ID": "alice", "Kind": "member"}, acts[0]["By"], "to alice")
	require.Equal(t, map[string]any{"ID": "guard-1", "Kind": "member"}, acts[0]["From"], "from the guard")

	s.hold("alice", "purse")

	acts = s.holdActs("bob")
	require.Len(t, acts, 2, "bob saw the pick-up too")
	require.NotContains(t, acts[1], "From", "a pick-up has no giver: the field is absent from the encoded act")
	require.Contains(t, acts[1], "By")
}

// 3. After the hand-over the giving line is no longer offered; another line of
// the guard still is.
func TestTheGivingLineIsNotOfferedOnceTheKeyIsHandedOver(t *testing.T) {
	s := newHandScene(t, false)
	require.Contains(t, s.offered("bob"), "give-key", "offered while he holds it")
	s.say("alice", "give-key")

	offered := s.offered("bob")

	require.Contains(t, offered, "give-coins", "his other line is still offered")
	require.NotContains(t, offered, "give-key", "the giving line is not")
}

// 4. The purse: not offered to one who holds none, offered after a Hold, said,
// the guard holds it and the witness is told it came from the member.
func TestAPurseHandedToTheGuardIsHeldByHimAndSaidToHaveComeFromTheMember(t *testing.T) {
	s := newHandScene(t, false)
	require.Contains(t, s.offered("alice"), "give-key", "the list holds something")
	require.NotContains(t, s.offered("alice"), "take-purse", "no purse, no line")
	s.hold("alice", "purse")
	require.Contains(t, s.offered("alice"), "take-purse", "offered after the hold")

	s.say("alice", "take-purse")

	require.Contains(t, s.heldBy("guard-1"), "purse", "the guard holds the purse")
	require.NotContains(t, s.heldBy("alice"), "purse", "and she does not")
	acts := s.holdActs("bob")
	last := acts[len(acts)-1]
	require.Equal(t, map[string]any{"ID": "guard-1", "Kind": "member"}, last["By"], "the guard now holds it")
	require.Equal(t, map[string]any{"ID": "alice", "Kind": "member"}, last["From"], "from alice")
}

// 5. The purchase: the coins come off the sheet and the key is held, in one
// save, with the member shown what they handed over.
func TestAPurchaseTakesTheCoinsAndMovesTheKeyInOneSave(t *testing.T) {
	s := newHandScene(t, false)
	require.NotContains(t, s.offered("alice"), "buy-key", "no coins, no purchase")
	require.Contains(t, s.offered("alice"), "give-coins", "the list holds something")
	s.say("alice", "give-coins")
	require.Equal(t, 500, storedSheet(t, s.chars, "alice").Wallet.Copper, "5 gp, by a real give")
	require.Positive(t, s.repo.savesOf("alice"), "the wrapper counts: the give saved her sheet")
	require.Contains(t, s.offered("alice"), "buy-key")
	saves := s.repo.savesOf("alice")

	s.say("alice", "buy-key")

	require.Zero(t, storedSheet(t, s.chars, "alice").Wallet.Copper, "the coins are off her sheet")
	require.Contains(t, s.heldBy("alice"), "brass-key", "she holds the key")
	require.Contains(t, s.shown("alice"), "You hand over: 5 gp.")
	require.Equal(t, saves+1, s.repo.savesOf("alice"), "her sheet was saved once by that verb")
}

// 6. A waiting verdict while the guard loses the key cannot land: the window is
// closed, withdrawn, and the key stays where it went. The member is told nothing
// in words and receives no act about her window, what she put into the roll is
// still hers, the line spent nothing, and she can act again.
func TestAWaitingVerdictCannotLandOnceTheGuardLosesTheKey(t *testing.T) {
	s := newHandScene(t, false, 1)
	castGuidanceOnHand(t, s, "alice")
	require.True(t, s.holdsDie("alice"), "precondition: the cast gave her the die")
	round := s.worldRound()
	out, err := speakAsOffered(context.Background(), s.mgr, &session.SpeakInput{
		Session: "sess", Member: "alice", Target: "guard-1", OptionID: "earn-key",
	})
	require.NoError(t, err)
	require.True(t, out.Paused, "alice misses and is asked about her die")
	require.Equal(t, round, s.worldRound(), "nothing is spent while the line waits")
	row := declarationsByVerb(mustAfford(t, s.mgr, "alice"))[session.VerbReact]
	require.NotEmpty(t, row.ID, "precondition: her question stands")
	require.Contains(t, s.heldBy("guard-1"), "brass-key", "and the guard holds the key")
	held := actsOf(t, s.mgr, "alice", "").Acts
	require.NotEmpty(t, held)
	seen := held[len(held)-1].ID
	words := s.shown("alice")

	s.say("bob", "give-key")

	require.Empty(t, declarationsByVerb(mustAfford(t, s.mgr, "alice"))[session.VerbReact].ID, "her question is gone")
	_, err = s.mgr.React(context.Background(), &session.ReactInput{
		Session: "sess", Member: "alice", DeclarationID: row.ID, Answer: session.Decline(),
	})
	require.ErrorIs(t, err, session.ErrNoWindow, "the old row answers nothing")
	require.Contains(t, s.heldBy("bob"), "brass-key", "the key stays where it went")
	require.NotContains(t, s.heldBy("alice"), "brass-key")
	var withdrawn []witnessed
	for _, c := range beatsNamed(storyBeats(t, s.mgr, "sess", "alice"), encounter.BeatRollWindowClosed) {
		if c.Fields["answer"] == "withdrawn" {
			withdrawn = append(withdrawn, c)
		}
	}
	require.Len(t, withdrawn, 1, "her window is closed as withdrawn, with no verdict")

	// What she receives: the hold act she witnessed (the positive), and nothing
	// about her window, no words (the absences).
	fresh := actsOf(t, s.mgr, "alice", seen).Acts
	require.NotEmpty(t, fresh, "she receives the acts of the other member's line")
	var sawHold bool
	for _, act := range fresh {
		if hold, ok := act.Body.(session.HoldAct); ok && hold.By.ID == "bob" && hold.From.ID == "guard-1" {
			sawHold = true
		}
		require.NotEqual(t, session.FamilyClock, act.Family, "no act is about her window")
	}
	require.True(t, sawHold, "she witnessed the hold act: bob was handed the key by the guard")
	require.Equal(t, words, s.shown("alice"), "and she is shown no new words")

	// What she put into the roll is still hers, and the line spent nothing.
	require.True(t, s.holdsDie("alice"), "the Guidance is on her stored sheet, unspent")
	require.Equal(t, round, s.worldRound(), "the line spent no round: it was never charged")

	// She can act again.
	require.Contains(t, s.offered("alice"), "give-coins", "her offers list a line")
	s.say("alice", "give-coins")
	require.Equal(t, 500, storedSheet(t, s.chars, "alice").Wallet.Copper, "and saying it lands")
	require.Contains(t, s.shown("alice"), "You receive: 5 gp.", "and words are shown to her when there are some (so their absence above means something)")
}

// holdsDie is whether the member's stored sheet still carries Guidance.
func (s *handScene) holdsDie(member string) bool {
	s.t.Helper()
	if held := heldOf(s.t, s.mgr, "sess", member); held.Statuses {
		return rowOf(held.Rows, refs.Conditions.Guided().ID)
	}
	for _, raw := range storedSheet(s.t, s.chars, member).Conditions {
		var peek struct {
			Ref *core.Ref `json:"ref"`
		}
		if json.Unmarshal(raw, &peek) == nil && peek.Ref != nil && peek.Ref.ID == refs.Conditions.Guided().ID {
			return true
		}
	}
	return false
}

// worldRound is the world's own clock.
func (s *handScene) worldRound() int {
	s.t.Helper()
	enc, err := s.mgr.LoadWorldForTest(context.Background(), "sess")
	require.NoError(s.t, err)
	return enc.WorldRound()
}

func castGuidanceOnHand(t *testing.T, s *handScene, target string) {
	t.Helper()
	var cast session.Declaration
	for _, d := range mustAfford(t, s.mgr, "cleric") {
		if d.Verb == session.VerbCast && d.Spell != nil && d.Spell.Ref == refs.Spells.Guidance().String() {
			cast = d
		}
	}
	require.NotEmpty(t, cast.ID, "the cleric is offered Guidance")
	_, err := s.mgr.Cast(context.Background(), &session.CastInput{
		Session: "sess", Member: "cleric", DeclarationID: cast.ID, Target: target,
	})
	require.NoError(t, err)
}

// 7. Save and load between the offer and the saying: the hand-over lands once.
func TestAHandOverStillLandsOnceAfterARestart(t *testing.T) {
	s := newHandScene(t, false)
	require.Contains(t, s.offered("alice"), "give-key")

	s.manager()
	s.say("alice", "give-key")

	require.Equal(t, []string{"brass-key"}, s.heldBy("alice"))
	require.NotContains(t, s.heldBy("guard-1"), "brass-key")
	require.ErrorIs(t, s.trySay("bob", "give-key"), session.ErrNoOption, "it landed once: the key is no longer his to give")
}
