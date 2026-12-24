// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
)

// THE SESSION TELLS WHAT A LANDING ENDED (rpg-project#1731, rpg-project#1670).
// One small site (testdata/the-session-tells-what-a-landing-ended-walk.yaml):
// the roster's gatehouse with one guard, a corner wall that hides one member
// from another, Sick (a remedy ends it) and Remedy (a mark). Three readers:
//   - tellsAfter reads the acts a player was handed after a count taken before
//     the verb (Manager's act stream, captured by actCapture);
//   - storyTellsAfter reads the player's own story, the beats the encounter
//     told that player, through the manager's test hook (LoadWorldForTest);
//   - holds reads the character sheet in the store.
//
// The audience is read from the story and not the acts: a party member's acts
// at shared view carry a friend's story, so Carol's acts hold Alice's giving and
// ending whoever the encounter told, and could not show who was left out.
const (
	landingEndedSitePath = "testdata/the-session-tells-what-a-landing-ended-walk.yaml"
	sickName             = "Sick"
	remedyName           = "Remedy"
)

// newLandingEndedScene launches the site in free roam for the sheets given.
func newLandingEndedScene(t *testing.T, sheets ...*character.Data) *statusScene {
	t.Helper()
	return launchLandingEndedScene(t, false, sheets...)
}

// launchLandingEndedScene is [newLandingEndedScene] with statuses live or not
// ([session.Config.StatusesLive]).
func launchLandingEndedScene(t *testing.T, live bool, sheets ...*character.Data) *statusScene {
	t.Helper()
	s := &statusScene{
		usedUpScene: &usedUpScene{t: t, sess: newFakeSessions(), encs: newFakeEncounters(), run: "sess"},
		acts:        &actCapture{}, d20: &queueDice{},
	}
	s.chars = newFakeCharacters(sheets...)
	var err error
	s.mgr, err = session.NewManager(&session.Config{
		Record: session.DiscardRecord{}, Acts: session.Told(s.acts), Seats: newFakeSeats(),
		CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{}, Dice: s.d20,
		TurnDriver: session.Pass{}, Sessions: s.sess, Encounters: s.encs, Characters: s.chars,
		StatusesLive: live,
	})
	require.NoError(t, err)
	raw, err := os.ReadFile(landingEndedSitePath)
	require.NoError(t, err)
	s.compiled, err = dungeonspec.Load(raw)
	require.NoError(t, err, "the site loads")
	party := make([]string, 0, len(sheets))
	for _, sheet := range sheets {
		party = append(party, sheet.ID)
	}
	_, err = s.mgr.Launch(context.Background(), &session.LaunchInput{
		Session: s.run, DungeonKey: "landing-ended-site", Dungeon: &s.compiled, Party: party,
	})
	require.NoError(t, err)
	return s
}

// statusTell is one thing a player was handed about a status: that it is on a holder
// (Ended false, Reason empty) or that it ended on a holder, with the reason.
type statusTell struct {
	Holder string
	Name   string
	Ended  bool
	Reason string
}

// tellsAfter is every status giving and ending in the acts the viewer was
// handed after the act count given, in the order handed: the one reader of
// what a verb told a player about statuses.
func (s *statusScene) tellsAfter(viewer string, from int) []statusTell {
	s.t.Helper()
	var out []statusTell
	for _, act := range s.acts.of(viewer)[from:] {
		switch body := act.Body.(type) {
		case session.ActivateAct:
			for _, r := range body.Results {
				if r.Kind == string(encounter.ResultConditionApplied) {
					out = append(out, statusTell{Holder: r.Target.ID, Name: r.Name})
				}
			}
		case session.StateChange:
			if body.Change == session.StateConditionRemoved && body.Condition != nil {
				out = append(out, statusTell{Holder: body.Party.ID, Name: body.Condition.Name, Ended: true, Reason: body.Condition.Reason})
			}
		}
	}
	return out
}

// storyTellsAfter is every status giving and ending in the viewer's OWN story
// after the record sequence given, in order: the one reader of who the
// encounter told. It reads the story and not the acts, because the acts a member
// is folded at shared view carry party friends' stories as well.
func (s *statusScene) storyTellsAfter(viewer string, afterSeq uint64) []statusTell {
	s.t.Helper()
	var out []statusTell
	for _, b := range beatsNamed(storyBeatsAfter(s.t, s.mgr, s.run, viewer, afterSeq), encounter.BeatActivationResult) {
		result, _ := b.Fields["result"].(map[string]any)
		kind, _ := result["kind"].(string)
		holder, _ := b.Fields["actor"].(string)
		name, _ := result["name"].(string)
		reason, _ := result["reason"].(string)
		switch kind {
		case string(encounter.ResultConditionApplied):
			out = append(out, statusTell{Holder: holder, Name: name})
		case string(encounter.ResultConditionRemoved):
			out = append(out, statusTell{Holder: holder, Name: name, Ended: true, Reason: reason})
		}
	}
	return out
}

// storyMark is the record sequence of the last beat in the viewer's story, the
// point a verb's own beats are read after.
func (s *statusScene) storyMark(viewer string) uint64 {
	s.t.Helper()
	return lastSeq(storyBeats(s.t, s.mgr, s.run, viewer))
}

// Example 1. A cure is reported: Alice is given Sick, then Remedy; for the
// second verb she is handed that Remedy is on her and that Sick ended on her,
// in that order; Bob, who sees her, is handed the same; Carol, behind the
// wall, is told neither.
func TestACureIsToldToTheHolderAndWitnessesButNotAcrossAWall(t *testing.T) {
	s := newLandingEndedScene(t, fighter("alice", 40), fighter("bob", 40), fighter("carol", 40))
	s.hideBehindTheCornerWall("carol")
	s.say("alice", "guard-1", "sick-me")
	require.Equal(t, 1, s.holds("alice", sickName), "alice is sick")
	aliceFrom, bobFrom := s.actsTold("alice"), s.actsTold("bob")
	aliceMark, bobMark, carolMark := s.storyMark("alice"), s.storyMark("bob"), s.storyMark("carol")

	s.say("alice", "guard-1", "remedy-me")

	cured := []statusTell{
		{Holder: "alice", Name: remedyName},
		{Holder: "alice", Name: sickName, Ended: true, Reason: givenEnding("remedy").reason(t, s.mgr, s.run, "alice")},
	}
	assert.Equal(t, cured, s.storyTellsAfter("alice", aliceMark), "alice's story: the remedy, then the ending")
	assert.Equal(t, cured, s.storyTellsAfter("bob", bobMark), "bob, who sees her, is told the same")
	assert.Empty(t, s.storyTellsAfter("carol", carolMark), "carol, behind the wall, is told neither (after bob's positive from the same reader)")
	require.Equal(t, cured, s.tellsAfter("alice", aliceFrom), "alice's acts: the remedy, then the ending")
	require.Equal(t, cured, s.tellsAfter("bob", bobFrom), "bob's acts: the same")
	require.Equal(t, 0, s.holds("alice", sickName), "her sheet no longer holds Sick")
}

// Example 2. A creature's cure is reported: the guard is given Sick, then Remedy.
// The giving to a creature is told to nobody; the ending of Sick on him is told
// to who sees him and not to Carol.
func TestACreaturesEndingIsToldToWitnessesButNotAcrossAWall(t *testing.T) {
	s := newLandingEndedScene(t, fighter("alice", 40), fighter("bob", 40), fighter("carol", 40))
	s.hideBehindTheCornerWall("carol")
	s.say("alice", "guard-1", "sick-guard")
	aliceFrom, bobFrom := s.actsTold("alice"), s.actsTold("bob")
	aliceMark, bobMark, carolMark := s.storyMark("alice"), s.storyMark("bob"), s.storyMark("carol")

	s.say("alice", "guard-1", "remedy-guard")

	ended := []statusTell{{Holder: "guard-1", Name: sickName, Ended: true, Reason: givenEnding("remedy").reason(t, s.mgr, s.run, "guard-1")}}
	assert.Equal(t, ended, s.storyTellsAfter("alice", aliceMark), "alice's story: only the ending, the giving to a creature is told to nobody")
	assert.Equal(t, ended, s.storyTellsAfter("bob", bobMark), "bob's story: the same")
	assert.Empty(t, s.storyTellsAfter("carol", carolMark), "carol, behind the wall, is told nothing (after bob's positive from the same reader)")
	require.Equal(t, ended, s.tellsAfter("alice", aliceFrom), "alice's acts: the same")
	require.Equal(t, ended, s.tellsAfter("bob", bobFrom), "bob's acts: the same")
}

// Example 3. A giving that ends nothing tells nothing more: a first verb that
// does end a status is told (asserted), then Alice is given Remedy while holding
// nothing it ends. She is handed that Remedy is on her and no ending.
func TestAGivingThatEndsNothingTellsNothingMore(t *testing.T) {
	s := newLandingEndedScene(t, fighter("alice", 40), fighter("bob", 40))
	s.say("alice", "guard-1", "sick-guard")
	cureMark := s.storyMark("alice")
	s.say("alice", "guard-1", "remedy-guard")
	require.Equal(t, []statusTell{{Holder: "guard-1", Name: sickName, Ended: true, Reason: givenEnding("remedy").reason(t, s.mgr, s.run, "guard-1")}},
		s.storyTellsAfter("alice", cureMark), "a giving that ends a status is told its ending (the same reader's positive)")
	aliceFrom, bobFrom := s.actsTold("alice"), s.actsTold("bob")
	aliceMark, bobMark := s.storyMark("alice"), s.storyMark("bob")

	s.say("alice", "guard-1", "remedy-me")

	given := []statusTell{{Holder: "alice", Name: remedyName}}
	require.Equal(t, given, s.storyTellsAfter("alice", aliceMark), "alice's story: that Remedy is on her, and no ending")
	require.Equal(t, given, s.storyTellsAfter("bob", bobMark), "bob's story: the same")
	require.Equal(t, given, s.tellsAfter("alice", aliceFrom), "alice's acts: the same")
	require.Equal(t, given, s.tellsAfter("bob", bobFrom), "bob's acts: the same")
}

// Example 4. A watcher is nudged once: in the verb that gives Remedy and ends
// Sick, Bob is handed exactly one sight change naming Alice, though the giving
// and the ending each change what she holds.
func TestAWatcherIsToldOneSightChangeWhenAGivingAlsoEndsAStatus(t *testing.T) {
	s := newLandingEndedScene(t, fighter("alice", 40), fighter("bob", 40))
	s.say("alice", "guard-1", "sick-me")
	bobFrom := s.actsTold("bob")

	s.say("alice", "guard-1", "remedy-me")

	require.Len(t, s.tellsAfter("bob", bobFrom), 2, "the verb gave and ended, and bob was handed both")
	s.requireToldSightChange("bob", "alice", bobFrom, "bob is nudged once")
}

// A defeat closes the run, so the ending the defeat caused is told to nobody:
// the only player holds Fragile (a hit to zero ends it), a driven enemy's blow
// drops her to zero, and the verb that carried the blow succeeds with the run
// over.
func TestAHitThatDefeatsThePartyAndEndsAStatusSucceedsAndTheRunIsOver(t *testing.T) {
	alice := fighter("alice", 1)
	s := newUsedUpSceneWith(t, session.Driver(), []string{
		"stance: neutral # sparrers", "stance: hostile # sparrers",
		"templates:\n", "statuses:\n  fragile:\n    name: Fragile\n    maintenance: [ { ends_on: dropped to zero } ]\n    again: ignored\ntemplates:\n",
		"    lines:\n      - id: give-draught",
		"    lines:\n      - id: fragile-me\n        say: Make me fragile\n        success:\n          - say: Done.\n            apply_status: { status: fragile, to: speaker }\n      - id: give-draught",
	}, alice)
	ctx := context.Background()
	s.say("alice", "guard-1", "fragile-me")
	require.Equal(t, 1, (&statusScene{usedUpScene: s}).holds("alice", "Fragile"), "alice holds Fragile")
	require.Equal(t, 1, s.stored("alice").HitPoints, "and one hit point")
	before, err := s.mgr.LoadWorldForTest(ctx, s.run)
	require.NoError(t, err)
	open, err := before.Status()
	require.NoError(t, err)
	require.True(t, open.Open, "the run is open before the blow")
	s.dice.mu.Lock()
	s.dice.strike = true
	s.dice.mu.Unlock()

	_, err = s.mgr.EndTurn(ctx, &session.EndTurnInput{
		Session: s.run, Member: "alice", DeclarationID: currentEndTurnID(t, s.mgr, s.run, "alice"),
	})

	require.NoError(t, err, "the verb that carried the defeating blow succeeds")
	require.Zero(t, s.stored("alice").HitPoints, "her hit points are at zero")
	enc, err := s.mgr.LoadWorldForTest(ctx, s.run)
	require.NoError(t, err)
	status, err := enc.Status()
	require.NoError(t, err)
	require.False(t, status.Open, "and the run is closed")
	require.NotNil(t, status.Outcome, "with an ending")
}

// Example 5. An ending inside an ability is told once: alice holds Wary (Dodge
// ends it) and uses Dodge. Alice and Bob, who sees her, are each handed that
// Wary ended on her exactly once, by its own name with its reason, beside the
// ability's own Dodging. The ability's own results (its removal and its
// Dodging) are handed to every member, Carol behind the wall included, because
// an activation's results ride the activation's beat; what the landing tells
// after it, to the holder and who sees her, is told nothing more, so Carol is
// handed the removal once as well, and Alice and Bob once.
func TestAnEndingInsideAnAbilityIsToldOnce(t *testing.T) {
	s := newLandingEndedScene(t, fighter("alice", 40), fighter("bob", 40), fighter("carol", 40))
	s.hideBehindTheCornerWall("carol")
	s.say("alice", "guard-1", "wary-me")
	require.Equal(t, 1, s.holds("alice", "Wary"), "alice holds Wary")
	aliceFrom, bobFrom, carolFrom := s.actsTold("alice"), s.actsTold("bob"), s.actsTold("carol")
	aliceMark, bobMark, carolMark := s.storyMark("alice"), s.storyMark("bob"), s.storyMark("carol")

	s.activate("alice", s.rowsNamed("alice", "Dodge")[0].ID)

	wary := statusTell{Holder: "alice", Name: "Wary", Ended: true, Reason: givenEnding("dodging").reason(t, s.mgr, s.run, "alice")}
	dodged := []statusTell{wary, {Holder: "alice", Name: "Dodging"}}
	if heldOf(t, s.mgr, s.run, "alice").Statuses {
		// Ruled kept: over statuses a giving is told before the ending it
		// causes, Dodging and then Wary ended.
		dodged = []statusTell{{Holder: "alice", Name: "Dodging"}, wary}
	}
	require.Equal(t, dodged, s.storyTellsAfter("alice", aliceMark), "alice's story: Wary ended once, then Dodging")
	require.Equal(t, dodged, s.storyTellsAfter("bob", bobMark), "bob's story: the same")
	require.Equal(t, dodged, s.storyTellsAfter("carol", carolMark), "carol's story: the ability's own removal and result, once")
	require.Equal(t, dodged, s.tellsAfter("alice", aliceFrom), "alice's acts: the same")
	require.Equal(t, dodged, s.tellsAfter("bob", bobFrom), "bob's acts: the same")
	require.Equal(t, dodged, s.tellsAfter("carol", carolFrom), "carol's acts (her friends' stories folded): the same")
	require.Equal(t, 0, s.holds("alice", "Wary"), "the sheet no longer holds Wary")
}
