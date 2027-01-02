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
// and a check the encounter stages, are lent the encounter (rpg-toolkit
// #3329: who is whose ally, sight, voice) but no room, so a bystander's
// status that reads how far off the roller is still cannot answer and is
// refused; DeathSaveOutput.Refused and CheckOutput.Refused name it, and the
// session shows it to the holder's player alone, as Output.Refused is shown.
// One that wants a non-ally's roll is no offer on an ally's roll: nothing.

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

// cutterScene is the key scene with bob holding Cutting Words, told to a
// stream.
func cutterScene(t *testing.T) (*keyScene, *fakeStream) {
	t.Helper()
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
	return s, stream
}

// TestAnAllysUnlockTellsTheBardNothing: bob holds Cutting Words while alice,
// his party's own, rolls the servants' door's check without the key. The
// session lends the check its encounter (CheckInput.Live, rpg-toolkit#3329),
// so the rules know she is his ally and Cutting Words, which wants a roller
// who is not, is no offer: no window is asked, nothing is refused, and no
// one is shown anything. Before the lend this told bob a false refusal
// ("Depends on whether the one rolling is within 60 feet").
func TestAnAllysUnlockTellsTheBardNothing(t *testing.T) {
	s, stream := cutterScene(t)

	out, err := s.unlock("alice", twoWayDoor)
	require.NoError(t, err)

	require.False(t, out.Paused, "no window is asked of anyone")
	require.Empty(t, wordsShownTo(stream, "bob"), "the bard is told nothing")
	require.Empty(t, wordsShownTo(stream, "alice"), "nor is the roller")
}

// TestTheBardsOwnUnlockTellsHimNothing: bob rolls the check himself; his own
// Cutting Words hears another's roll, never his.
func TestTheBardsOwnUnlockTellsHimNothing(t *testing.T) {
	s, stream := cutterScene(t)

	out, err := s.unlock("bob", twoWayDoor)
	require.NoError(t, err)

	require.False(t, out.Paused)
	require.Empty(t, wordsShownTo(stream, "bob"))
}

// allySpite is a bystander's status that, like Cutting Words, wants a roller
// who is not its holder's ally, heard on any save and reading nothing else:
// lent the encounter, a death save knows whether the roller is an ally.
func allySpite() map[string]json.RawMessage {
	return map[string]json.RawMessage{"ally_spite": json.RawMessage(`{"title":"Spite","again":"replace","effects":[
		{"on":["other_rolled"],"when":[{"roll_kind":["save"],"roller_ally":["no"]}],"do":[{"kind":"offer","to":"holder","for":"spite"}]}]}`)}
}

// TestAnAllysDeathSaveTellsASpitefulBystanderNothing: bob holds Spite while
// alice, his ally, rolls a death save. The session lends the save its
// encounter (DeathSaveInput.Live), so the rules know she is his ally and
// Spite is no offer: bob is shown nothing. Lent nothing, whether she is his
// ally is unknown and Spite is refused and told to him.
func TestAnAllysDeathSaveTellsASpitefulBystanderNothing(t *testing.T) {
	session.WithRuleShapesForTest(t, allySpite())
	f := newDeathSaveFixture(t, 10)
	f.characters.byID["bob"].Statuses = append(f.characters.byID["bob"].Statuses, status.Data{ID: "ally_spite"})
	f.makeDying(0, 0)

	_, err := f.execute(f.declaration().ID)
	require.NoError(t, err)

	require.Empty(t, wordsShownTo(f.stream, "bob"), "an ally's death save is no offer to him")
	require.Empty(t, wordsShownTo(f.stream, "alice"))
}
