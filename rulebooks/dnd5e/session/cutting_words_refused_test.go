package session_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// cutting_words_refused_test.go: a bystander status that cannot hear a
// standalone roll is told to its holder (rpg-toolkit#3316). A death save,
// and a check the encounter stages, cast the others beside the roller with
// no world, so a bystander's status that reads how far off the roller is
// cannot answer and is refused; DeathSaveOutput.Refused and
// CheckOutput.Refused name it, and the session shows it to the holder's
// player alone, as Output.Refused is shown.

// nearCutter is a bystander's status that, like Cutting Words, reads how
// far off the roller is, heard on any save (Cutting Words itself never
// hears a save, so a death save cannot show it).
func nearCutter() map[string]json.RawMessage {
	return map[string]json.RawMessage{"near_cutter": json.RawMessage(`{"title":"Near cutter","again":"replace","effects":[
		{"on":["other_rolled"],"when":[{"roll_kind":["save"],"within_60ft":["yes"]}],"do":[{"kind":"offer","to":"holder","for":"cut"}]}]}`)}
}

// wordsShownTo is every ShowAct's words published to recipient.
func wordsShownTo(stream *fakeStream, recipient string) []string {
	var words []string
	for _, act := range stream.published {
		if show, ok := act.Body.(session.ShowAct); ok && act.Recipient == recipient {
			words = append(words, show.Words)
		}
	}
	return words
}

func TestADeathSaveTellsTheBystanderItsStatusCouldNotHear(t *testing.T) {
	session.WithRuleShapesForTest(t, nearCutter())
	f := newDeathSaveFixture(t, 10)
	f.characters.byID["bob"].Statuses = append(f.characters.byID["bob"].Statuses, status.Data{ID: "near_cutter"})
	f.makeDying(0, 0)

	_, err := f.execute(f.declaration().ID)
	require.NoError(t, err)

	shown := wordsShownTo(f.stream, "bob")
	require.Len(t, shown, 1, "the refusal is shown to its holder: %q", shown)
	require.True(t, strings.HasPrefix(shown[0], "Near cutter "), "named by the status's title: %q", shown[0])
	require.Contains(t, shown[0], "Depends on", "in the rulebook's words: %q", shown[0])
	require.Empty(t, wordsShownTo(f.stream, "alice"), "the roller is shown no one's refusal")
}

// TestAnUnlockTellsTheBardItsCuttingWordsCouldNotHear: bob holds Cutting
// Words while alice, without the key, rolls the servants' door's check. The
// check is staged by the encounter and cast with no world, so Cutting Words,
// heard on her roll, cannot tell how far off she is: CheckOutput.Refused
// names it, and bob's player alone is shown it.
func TestAnUnlockTellsTheBardItsCuttingWordsCouldNotHear(t *testing.T) {
	s := newKeyScene(t, false)
	s.chars.byID["bob"].Statuses = append(s.chars.byID["bob"].Statuses,
		session.GivenStatusesForTest(classes.StatusRef{ID: "cutting_words"})...)
	stream := &fakeStream{}
	var err error
	s.mgr, err = newTestManager(&session.Config{Record: session.DiscardRecord{}, Acts: session.Told(stream), Seats: newFakeSeats(),
		CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{}, Dice: s.dice,
		TurnDriver: session.Pass{}, Sessions: s.sess, Encounters: s.encs, Characters: s.repo,
	})
	require.NoError(t, err)

	_, err = s.unlock("alice", twoWayDoor)
	require.NoError(t, err)

	shown := wordsShownTo(stream, "bob")
	require.Len(t, shown, 1, "the refusal is shown to the bard: %q", shown)
	require.True(t, strings.HasPrefix(shown[0], "Cutting Words "), "named by the status's title: %q", shown[0])
	require.Contains(t, shown[0], "Depends on", "in the rulebook's words: %q", shown[0])
	require.NotContains(t, shown[0], "alice", "naming no creature: %q", shown[0])
	require.Empty(t, wordsShownTo(stream, "alice"), "the roller is shown no one's refusal")
}
