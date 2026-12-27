// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"encoding/json"
	"os"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// A STATUS THAT IS GIVEN IS TOLD (rpg-project#1601, story #1448). One small
// site (testdata/a-status-that-is-given-walk.yaml): the runs-out gatehouse with
// two statuses that have no words of their own when given (Drunk, ignored at a
// second giving; Dizzy, started over by one) and the lines that give them.
const (
	statusGivenSitePath = "testdata/a-status-that-is-given-walk.yaml"
	drunkName           = "Drunk"
	dizzyName           = "Dizzy"
)

// newGivenScene launches the site for the sheets given, in free roam.
func newGivenScene(t *testing.T, sheets ...*character.Data) *statusScene {
	t.Helper()
	return launchGivenScene(t, sheets...)
}

// launchGivenScene is [newGivenScene], every sheet read from its
// statuses (the only path since the flip).
func launchGivenScene(t *testing.T, sheets ...*character.Data) *statusScene {
	t.Helper()
	s := &statusScene{
		usedUpScene: &usedUpScene{t: t, sess: newFakeSessions(), encs: newFakeEncounters(), run: "sess"},
		acts:        &actCapture{}, d20: &queueDice{},
	}
	s.chars = newFakeCharacters(sheets...)
	var err error
	s.mgr, err = newTestManager(&session.Config{
		Record: session.DiscardRecord{}, Acts: session.Told(s.acts), Seats: newFakeSeats(),
		CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{}, Dice: s.d20,
		TurnDriver: session.Pass{}, Sessions: s.sess, Encounters: s.encs, Characters: s.chars,
	})
	require.NoError(t, err)
	raw, err := os.ReadFile(statusGivenSitePath)
	require.NoError(t, err)
	s.compiled, err = dungeonspec.Load(raw)
	require.NoError(t, err, "the site loads")
	party := make([]string, 0, len(sheets))
	for _, sheet := range sheets {
		party = append(party, sheet.ID)
	}
	_, err = hostLaunch(s.mgr, context.Background(), &session.LaunchInput{
		Session: s.run, DungeonKey: "given-site", Dungeon: withWorld(&s.compiled, worldFile(statusGivenSitePath)), Party: party,
	})
	require.NoError(t, err)
	return s
}

// given is one condition-applied entry: who holds it, its name, its detail.
type given struct{ Holder, Name, Detail string }

// toldGiven is every condition-applied entry in the member's OWN story, in
// order: the one reader of what a member was told was given.
func (s *statusScene) toldGiven(member string) []given {
	s.t.Helper()
	var out []given
	for _, b := range beatsNamed(storyBeats(s.t, s.mgr, s.run, member), encounter.BeatActivationResult) {
		result, _ := b.Fields["result"].(map[string]any)
		if kind, _ := result["kind"].(string); kind != string(encounter.ResultStatusGiven) {
			continue
		}
		holder, _ := b.Fields["actor"].(string)
		name, _ := result["name"].(string)
		detail, _ := result["detail"].(string)
		out = append(out, given{Holder: holder, Name: name, Detail: detail})
	}
	return out
}

// recordGiven is every condition-applied entry in the run's whole record, with
// who it was told to: the one reader of the record.
func (s *statusScene) recordGiven() []recordedGiven {
	s.t.Helper()
	read, err := s.mgr.Record(context.Background(), &session.RecordReadInput{Session: s.run})
	require.NoError(s.t, err)
	var out []recordedGiven
	for _, e := range read.Events {
		if e.Beat != encounter.BeatActivationResult {
			continue
		}
		var body struct {
			Actor  string `json:"actor"`
			Result struct {
				Kind   string `json:"kind"`
				Name   string `json:"name"`
				Detail string `json:"detail"`
			} `json:"result"`
		}
		require.NoError(s.t, json.Unmarshal(e.Fields, &body))
		if body.Result.Kind != string(encounter.ResultStatusGiven) {
			continue
		}
		out = append(out, recordedGiven{
			given:    given{Holder: body.Actor, Name: body.Result.Name, Detail: body.Result.Detail},
			Audience: e.Audience,
		})
	}
	return out
}

type recordedGiven struct {
	given
	Audience []string
}

// Test 1. A line gives one of the party a status with no words of its own:
// their own story holds exactly one condition-applied entry, by its name.
func TestALineThatGivesAStatusWithNoWordsOfItsOwnTellsItsHolderByName(t *testing.T) {
	s := newGivenScene(t, fighter("alice", 40), fighter("bob", 40))

	s.say("alice", "guard-1", "drink-me")

	require.Equal(t, 1, s.holds("alice", drunkName), "the sheet holds it")
	require.Equal(t, []given{{Holder: "alice", Name: drunkName}}, s.toldGiven("alice"),
		"exactly one entry, the status's own name, no detail")
}

// Test 2. A used thing gives a status: exactly one entry, by its name.
func TestAUsedThingThatGivesAStatusTellsItsHolderOnceByName(t *testing.T) {
	s := newGivenScene(t, fighter("alice", 40), fighter("bob", 40))
	s.givenBy("alice", "give-quick-tonic")

	s.activate("alice", s.rowsNamed("alice", quickTonicRow)[0].ID)

	require.Equal(t, 1, s.holds("alice", bullsName), "the sheet holds it")
	require.Equal(t, []given{{Holder: "alice", Name: bullsName}}, s.toldGiven("alice"),
		"exactly one entry, by the status's name")
}

// Test 3. Who is told: bob, who sees alice, is told; carol, behind the corner
// wall, is not. Carol uses her tonic first so her own reader has returned an entry
// before it is asked to stay unchanged.
func TestAGivenStatusIsToldToWhoSeesTheHolderAndNotToWhoDoesNot(t *testing.T) {
	s := newGivenScene(t, fighter("alice", 40), fighter("bob", 40), fighter("carol", 40))
	s.givenBy("carol", "give-quick-tonic")
	_, err := s.mgr.Move(context.Background(), &session.MoveInput{Session: s.run, Member: "carol", Path: []spatial.Position{
		axial(-6, 11), axial(-6, 10), axial(-6, 9), axial(-6, 8), axial(-7, 8), axial(-7, 7), axial(-6, 7),
	}})
	require.NoError(t, err, "carol walks behind the corner wall")
	s.activate("carol", s.rowsNamed("carol", quickTonicRow)[0].ID)
	require.Equal(t, []given{{Holder: "carol", Name: bullsName}}, s.toldGiven("carol"), "carol is told her own (the reader that showed her one)")

	s.say("alice", "guard-1", "drink-me")

	require.Equal(t, []given{{Holder: "alice", Name: drunkName}}, s.toldGiven("alice"), "the holder is told")
	require.Equal(t, []given{{Holder: "alice", Name: drunkName}}, s.toldGiven("bob"), "bob, who sees alice, is told")
	require.Equal(t, []given{{Holder: "carol", Name: bullsName}}, s.toldGiven("carol"),
		"carol, out of alice's sight, is told of her own and nothing more")
}

// Test 4. A line gives a status to the creature spoken to: the record holds
// exactly one entry naming that creature and the status, told to no one, and
// alice's own story (alice sees the creature) holds only her own.
func TestAStatusGivenToTheCreatureSpokenToIsInTheRecordAndToldToNoMember(t *testing.T) {
	s := newGivenScene(t, fighter("alice", 40), fighter("bob", 40))
	s.say("alice", "guard-1", "drink-me")
	require.Len(t, s.toldGiven("alice"), 1, "alice's reader has returned her own")

	s.say("alice", "guard-1", "drink-guard")

	recorded := s.recordGiven()
	var creature []recordedGiven
	for _, r := range recorded {
		if r.Holder == "guard-1" {
			creature = append(creature, r)
		}
	}
	require.Len(t, creature, 1, "exactly one entry names the creature")
	require.Equal(t, given{Holder: "guard-1", Name: drunkName}, creature[0].given)
	require.Len(t, recorded, 2, "the record holds alice's and the creature's, in all")
	var party []recordedGiven
	for _, r := range recorded {
		if r.Holder == "alice" {
			party = append(party, r)
		}
	}
	require.Len(t, party, 1, "exactly one entry names alice")
	require.Equal(t, []string{"alice", "bob", "guard-1", "sparrer"}, party[0].Audience, "alice's giving is told to her and to everyone who sees her (the reader's positive)")
	require.Empty(t, creature[0].Audience, "the creature's is told to no one")
	require.Equal(t, []given{{Holder: "alice", Name: drunkName}}, s.toldGiven("alice"),
		"alice's story is her own entry and not the creature's")
	require.Equal(t, []given{{Holder: "alice", Name: drunkName}}, s.toldGiven("bob"),
		"nor is bob's")
}

// Test 5. A second giving that starts over: exactly two entries in all, the
// second with the detail "starts over".
func TestASecondGivingThatStartsOverIsToldAgainWithThatDetail(t *testing.T) {
	s := newGivenScene(t, fighter("alice", 40), fighter("bob", 40))
	s.say("alice", "guard-1", "dizzy-me")
	require.Equal(t, []given{{Holder: "alice", Name: dizzyName}}, s.toldGiven("alice"), "the first is told, no detail")

	s.say("alice", "guard-1", "dizzy-me")

	require.Equal(t, []given{
		{Holder: "alice", Name: dizzyName},
		{Holder: "alice", Name: dizzyName, Detail: "starts over"},
	}, s.toldGiven("alice"), "two entries in all, the second starts over")
	require.Equal(t, 1, s.holds("alice", dizzyName), "still held once")
}

// Test 6a. A second giving that is ignored tells nothing more.
func TestASecondGivingThatIsIgnoredIsNotToldAgain(t *testing.T) {
	s := newGivenScene(t, fighter("alice", 40), fighter("bob", 40))
	s.say("alice", "guard-1", "drink-me")
	require.Len(t, s.toldGiven("alice"), 1, "the first is told (the reader that will be asked again)")

	s.say("alice", "guard-1", "drink-me")

	require.Equal(t, 1, s.holds("alice", drunkName), "still held once")
	require.Equal(t, []given{{Holder: "alice", Name: drunkName}}, s.toldGiven("alice"), "still exactly one entry")
}

// Test 6b. A use refused ahead ("Already holding ...") tells nothing more: its
// sentence is the reason, and the one entry stays the one.
func TestAUseRefusedAheadBecauseTheStatusIsHeldTellsNothingMore(t *testing.T) {
	s := newGivenScene(t, fighter("alice", 40), fighter("bob", 40))
	s.givenBy("alice", "give-quick-tonic")
	s.say("alice", "guard-1", "bull-me")
	require.Len(t, s.toldGiven("alice"), 1, "the line's giving is told (the reader that will be asked again)")

	_, err := s.tryActivate("alice", s.rowsNamed("alice", quickTonicRow)[0].ID)

	require.ErrorIs(t, err, session.ErrCannotActivate, "refused, not stale")
	require.Equal(t, s.alreadyHoldingBulls("alice"), err.Error(), "refused because it is held")
	require.Equal(t, []given{{Holder: "alice", Name: bullsName}}, s.toldGiven("alice"), "still exactly one entry")
}

// Test 7. The ending is still told once, beside its giving.
func TestAGivenStatusThatRunsOutIsToldGivenOnceAndEndedOnce(t *testing.T) {
	s := newGivenScene(t, fighter("alice", 40), fighter("bob", 40))
	s.givenBy("alice", "give-quick-tonic")
	s.activate("alice", s.rowsNamed("alice", quickTonicRow)[0].ID)
	require.Len(t, s.toldGiven("alice"), 1, "told given (the reader that will be asked again)")
	require.Equal(t, 1, s.holds("alice", bullsName), "held after the use (the reader that will be asked for Zero)")
	s.wait("alice")
	s.wait("alice")

	require.Zero(t, s.holds("alice", bullsName), "it ran out")
	require.Equal(t, []given{{Holder: "alice", Name: bullsName}}, s.toldGiven("alice"), "given once")
	told := s.lifted("alice", "alice", bullsName)
	require.Len(t, told, 1, "ended once")
	require.Equal(t, endsRoundsPassed.reason(t, s.mgr, s.run, "alice"), told[0].Reason)
	endsRoundsPassed.requireCount(t, s.mgr, s.encs, s.run, "alice", "bulls-strength")
}
