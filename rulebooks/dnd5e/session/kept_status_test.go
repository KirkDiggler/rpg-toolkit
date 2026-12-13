// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
)

const (
	keptDamaged       = `{"name":"Held","kept_by":"giver","changes":[{"cannot":["move"]}],"maintenance":[{"ends_on":"damaged"}],"again":"ignored"}`
	keptConcentration = `{"name":"Held","kept_by":"giver","changes":[{"cannot":["move"]}],"maintenance":[{"concentration":"constitution"}],"again":"ignored"}`
)

type keptRun struct {
	mgr        *session.Manager
	characters *fakeCharacters
	encounters *fakeEncounters
}

// launchKeptRun borrows the party kitchen's wall so Alice and Bob see the
// cook and Carol does not. Remove the hound: only two receivers are in sight.
func launchKeptRun(t *testing.T, definition, receiver string, rounds int) keptRun {
	t.Helper()
	sc := partyKitchen()
	sc.Field.Sharing = encounter.SharingOwn
	sc.Monsters = sc.Monsters[:1]
	line := receiverLine("hold", receiver)
	grant := line.Grants[0].Consequence.ApplyStatus
	grant.Status = json.RawMessage(definition)
	if rounds > 0 {
		grant.Until = &encounter.StatusUntil{Rounds: rounds}
	}
	sc.Monsters[0].Options = []encounter.Option{line}
	characters := newFakeCharacters(armedFighter("alice"), armedFighter("bob"), armedFighter("carol"))
	encounters := newFakeEncounters()
	mgr, err := session.NewManager(&session.Config{
		Record: session.DiscardRecord{}, Acts: session.DiscardActs{}, Seats: newFakeSeats(),
		CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{},
		Dice: testDice{}, TurnDriver: session.Pass{}, Sessions: newFakeSessions(), Encounters: encounters, Characters: characters,
	})
	require.NoError(t, err)
	out := launchScene(t, mgr, sc)
	require.Empty(t, out.Formed)
	return keptRun{mgr: mgr, characters: characters, encounters: encounters}
}

func (s keptRun) speak() error {
	_, err := s.mgr.Speak(context.Background(), &session.SpeakInput{Session: "sess", Member: "alice", Target: "cook", OptionID: "hold"})
	return err
}

func (s keptRun) wait(t *testing.T) {
	t.Helper()
	_, err := s.mgr.Wait(context.Background(), &session.WaitInput{Session: "sess", Member: "alice"})
	require.NoError(t, err)
}

func (s keptRun) given(t *testing.T, reader string) []string {
	t.Helper()
	var members []string
	for _, beat := range beatsNamed(storyBeats(t, s.mgr, "sess", reader), encounter.BeatActivationResult) {
		var payload struct {
			Actor  string
			Result struct{ Name, Kind string }
		}
		beat.decode(t, &payload)
		if payload.Result.Name == "Held" && payload.Result.Kind == string(encounter.ResultConditionApplied) {
			members = append(members, payload.Actor)
		}
	}
	return members
}

func (s keptRun) held(t *testing.T, who string) int {
	t.Helper()
	return heldRowsOf(t, s.characters, who)
}

func TestKeptGivingR1TellsAtTheReceiversRecord(t *testing.T) {
	t.Run("ordinary control", func(t *testing.T) {
		s := launchKeptRun(t, heldStatus, "speaker", 0)
		require.NoError(t, s.speak())
		require.Equal(t, 1, s.held(t, "alice"))
	})
	s := launchKeptRun(t, keptDamaged, "speaker", 0)
	require.NoError(t, s.speak(), "a kept giving must tell its recipient record and land the line")
	require.Equal(t, 1, s.held(t, "alice"))
	for _, reader := range []struct {
		who  string
		want []string
	}{{"alice", []string{"alice"}}, {"bob", []string{"alice"}}, {"carol", nil}} {
		require.Equal(t, reader.want, s.given(t, reader.who), reader.who)
	}
}

func TestKeptGivingR2CountEndsTheGiving(t *testing.T) {
	t.Run("ordinary control", func(t *testing.T) {
		s := launchKeptRun(t, heldStatus, "speaker", 2)
		require.NoError(t, s.speak())
		s.wait(t)
		require.Equal(t, 1, s.held(t, "alice"))
		s.wait(t)
		require.Zero(t, s.held(t, "alice"))
	})
	s := launchKeptRun(t, keptDamaged, "speaker", 2)
	require.NoError(t, s.speak(), "the timed giving must land before its count can run")
	s.wait(t)
	require.Equal(t, 1, s.held(t, "alice"))
	s.wait(t)
	require.Zero(t, s.held(t, "alice"), "the giver's lapse ends the receiver's status")
}

func TestKeptGivingR3ConcentrationHoldsBothReceivers(t *testing.T) {
	t.Run("ordinary control", func(t *testing.T) {
		s := launchKeptRun(t, heldStatus, "party_in_sight", 0)
		require.NoError(t, s.speak())
		require.Equal(t, 1, s.held(t, "alice"))
		require.Equal(t, 1, s.held(t, "bob"))
		require.Zero(t, s.held(t, "carol"))
	})
	s := launchKeptRun(t, keptConcentration, "party_in_sight", 0)
	require.NoError(t, s.speak(), "the party giving must land before either benefit can be inspected")
	require.Equal(t, 1, s.held(t, "alice"), "a second application must not strip the first recipient")
	require.Equal(t, 1, s.held(t, "bob"))
	require.Zero(t, s.held(t, "carol"))
}
