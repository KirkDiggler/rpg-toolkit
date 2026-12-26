// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resolution"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
)

const (
	statusSitePath  = "testdata/a-thing-gives-a-status-walk.yaml"
	carriedSitePath = "testdata/a-thing-gives-a-status-carried-walk.yaml"
	// statusDoor and carriedDoor are the servants' doors, locked with a
	// strength check of DC 15; alice and bob (STR 16, +3) start beside them.
	statusDoor  = "a-thing-gives-a-status-walk/26369b41-e58f-475d-963a-95086d4cd868"
	carriedDoor = "a-thing-gives-a-status-carried-walk/26369b41-e58f-475d-963a-95086d4cd868"

	bullsName     = "Bull's strength"
	bullsWords    = "Your arms feel like oak."
	tonicRow      = "Bull's strength · Bull's tonic"
	quickTonicRow = "Bull's strength · Quick tonic"
	cloakRow      = "Bull's strength · Bull's cloak"
)

// statusScene is the site launched for the sheets given. It is the used-up
// scene's readers and doors (a row, a use, what was shown, the stored sheet)
// with the d20s decided and the acts captured, as the disadvantage scene has.
type statusScene struct {
	*usedUpScene
	acts *actCapture
	d20  *queueDice
	// seats is the scene's seat store, when its launch keeps it
	// ([launchWorldScene]).
	seats *fakeSeats
}

// newStatusScene launches the site in free roam, with changes made to its text
// as pairs of text and replacement.
func newStatusScene(t *testing.T, driver session.TurnDriver, changes []string, sheets ...*character.Data) *statusScene {
	t.Helper()
	return launchStatusScene(t, driver, changes, sheets...)
}

// launchStatusScene is [newStatusScene]: statuses live
// and every sheet on its statuses.
func launchStatusScene(t *testing.T, driver session.TurnDriver, changes []string, sheets ...*character.Data) *statusScene {
	t.Helper()
	return hostStatusScene(t, true, driver, changes, sheets...)
}

// hostStatusScene launches the site with statuses live or not; not live is
// only for a test not yet live (a finding awaiting its ruling).
func hostStatusScene(t *testing.T, live bool, driver session.TurnDriver, changes []string, sheets ...*character.Data) *statusScene {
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
		TurnDriver: driver, Sessions: s.sess, Encounters: s.encs, Characters: s.chars,
	})
	require.NoError(t, err)
	raw, err := os.ReadFile(statusSitePath)
	require.NoError(t, err)
	text := string(raw)
	for i := 0; i < len(changes); i += 2 {
		require.Contains(t, text, changes[i], "the site has the text being changed")
		text = strings.Replace(text, changes[i], changes[i+1], 1)
	}
	s.compiled, err = dungeonspec.Load([]byte(text))
	require.NoError(t, err, "the site loads")
	party := make([]string, 0, len(sheets))
	for _, sheet := range sheets {
		party = append(party, sheet.ID)
	}
	_, err = hostLaunch(s.mgr, context.Background(), &session.LaunchInput{
		Session: s.run, DungeonKey: "status-site", Dungeon: &s.compiled, Party: party,
	})
	require.NoError(t, err)
	if live && len(party) > 0 {
		lookAgainOnStatuses(t, s.mgr, s.chars, s.sess, s.run)
	}
	return s
}

// holds counts the conditions named name on the member's saved sheet, as the
// host reads it: the sheet's status view. The one reader of a held status, for
// a status a line gave and for one a thing gave.
func (s *statusScene) holds(member, name string) int {
	s.t.Helper()
	held := heldOf(s.t, s.mgr, s.run, member)
	return titled(held.Rows, name)
}

// tryActivate is the Activate door, answering what it answers.
func (s *statusScene) tryActivate(member, id string) (*session.ActivateOutput, error) {
	s.t.Helper()
	return s.mgr.Activate(context.Background(), &session.ActivateInput{Session: s.run, Member: member, DeclarationID: id})
}

// unlock is the member's try at the locked door, with the d20s decided.
func (s *statusScene) unlock(door, member string, faces ...int) *session.UnlockOutput {
	s.t.Helper()
	s.d20.next(faces...)
	require.Equal(s.t, len(faces), s.d20.left(), "the decided d20s wait to be drawn")
	out, err := s.mgr.Unlock(context.Background(), &session.UnlockInput{Session: s.run, Member: member, Door: door})
	require.NoError(s.t, err)
	require.Zero(s.t, s.d20.left(), "every decided d20 was drawn")
	return out
}

// doorRoll is the check the member is told their last try at the door made.
func (s *statusScene) doorRoll(member string) *session.Roll {
	s.t.Helper()
	var roll *session.Roll
	for _, f := range where[session.DoorAct](s.acts.of(member), func(a session.DoorAct) bool {
		return a.Roll != nil && a.By.ID == member
	}) {
		roll = f.body.Roll
	}
	require.NotNil(s.t, roll, "%s is told the roll of their try at the door", member)
	return roll
}

// wait is one round of free roam through the Wait door.
func (s *statusScene) wait(member string) {
	s.t.Helper()
	_, err := s.mgr.Wait(context.Background(), &session.WaitInput{Session: s.run, Member: member})
	require.NoError(s.t, err)
}

// shortRest is a short rest through the rest door for the member.
func (s *statusScene) shortRest(member string) {
	s.t.Helper()
	_, err := s.mgr.Rest(context.Background(), &session.RestInput{
		Session: s.run, Kind: session.RestShort, Resters: []session.Rester{{Member: member}},
	})
	require.NoError(s.t, err)
}

// givenBy is the member given each thing by the line, in order.
func (s *statusScene) givenBy(member string, lines ...string) {
	s.t.Helper()
	for _, line := range lines {
		s.say(member, "guard-1", line)
	}
}

// Test 1. The site loads; a member given the tonic by a line has the row
// "Bull's strength · Bull's tonic" in Afford, available, with nothing worn.
func TestAGivenTonicIsOfferedFromThePackAsAStatusRow(t *testing.T) {
	s := newStatusScene(t, session.Pass{}, nil, fighter("alice", 40), fighter("bob", 40))
	s.givenBy("alice", "give-tonic", "give-cloak")

	rows := s.rowsNamed("alice", tonicRow)

	require.Len(t, rows, 1, "the tonic is a row")
	require.True(t, rows[0].Available, "available")
	require.Equal(t, refs.Actions.Status().String(), rows[0].Ability.Ref, "it is the status ability")
	require.Len(t, held(s.stored("alice"), "bulls-cloak"), 1, "she owns the cloak, nothing is worn")
}

// Test 2. Used in free roam: the charge is spent, the user holds the status
// (the reader that shows bob's, given by a line), is shown the words and the
// use-up sentence alone, and the tonic is off the stored sheet beside a thing
// that is still on it.
func TestUsingATonicGivesTheStatusAndTellsTheUserAlone(t *testing.T) {
	s := newStatusScene(t, session.Pass{}, nil, fighter("alice", 40), fighter("bob", 40))
	s.givenBy("alice", "give-tonic", "give-cloak")
	s.say("bob", "guard-1", "bull-me")
	require.Equal(t, 1, s.holds("bob", bullsName), "bob holds what a line gave him, read by the one reader")
	require.Equal(t, 1, timesShown(s.shown("bob"), bullsWords), "and was shown the words of it")
	require.Len(t, held(s.stored("alice"), "bulls-tonic"), 1, "the tonic is on alice's sheet before")
	tonic := held(s.stored("alice"), "bulls-tonic")[0].ID
	require.Equal(t, 1, itemLeft(s.stored("alice"), tonic), "with its one charge")

	s.activate("alice", s.rowsNamed("alice", tonicRow)[0].ID)

	require.Equal(t, 1, s.holds("alice", bullsName), "alice holds it, read by the same reader")
	require.Equal(t, 1, timesShown(s.shown("alice"), bullsWords), "alice is shown the words once")
	require.Equal(t, 1, timesShown(s.shown("alice"), "You use up: Bull's tonic."), "and told what she used up")
	require.Equal(t, []string{bullsWords}, s.shown("bob"), "bob's stream carries his own words and nothing of alice's use")
	require.Len(t, held(s.stored("alice"), "bulls-cloak"), 1, "a thing is still on the sheet")
	require.Empty(t, held(s.stored("alice"), "bulls-tonic"), "the tonic is off it")
}

// Test 3. The user's strength check at the locked door is two d20s with the
// higher kept and names the status; the other member's is one d20.
func TestAMembersStrengthCheckWithTheTonicsStatusIsTwoD20sAndTheHigherCounts(t *testing.T) {
	s := newStatusScene(t, session.Pass{}, nil, fighter("alice", 40), fighter("bob", 40))
	s.givenBy("alice", "give-tonic")
	s.activate("alice", s.rowsNamed("alice", tonicRow)[0].ID)

	first := s.unlock(statusDoor, "alice", 4, 9)

	require.False(t, first.Beaten, "the higher face, 9, and the +3 do not beat DC 15; the lower would be 4")
	rolled, kept := rolledD20(t, s.doorRoll("alice"))
	require.Equal(t, []int{4, 9}, rolled, "two d20s")
	require.Equal(t, []int{9}, kept, "the higher counts")
	require.Equal(t, 12, first.Total, "9 and the +3")
	require.Equal(t, []string{bullsName}, influences(s.doorRoll("alice"), session.InfluenceAdvantage))

	second := s.unlock(statusDoor, "bob", 17)
	require.True(t, second.Beaten, "bob's 17 and the +3 beat it")
	bobRolled, _ := rolledD20(t, s.doorRoll("bob"))
	require.Equal(t, []int{17}, bobRolled, "bob's is one d20, read by the reader that showed alice's two")
}

// alreadyHoldingBulls is the sentence a use refused because the member holds
// Bull's strength reads: the rules' words, the same over statuses
// (status.Game.RefusesGiving) and over conditions
// (features.RefuseHeldStatus): "already holding" and the status's title as
// the author wrote it.
func (s *statusScene) alreadyHoldingBulls(string) string {
	return "Already holding Bull's strength."
}

// Test 4. A second tonic while the status is held is refused BECAUSE it is
// held, as a refusal and not an internal error, and the second tonic is still
// carried with its charge.
func TestASecondTonicWhileTheStatusIsHeldIsRefusedBecauseItIsHeld(t *testing.T) {
	s := newStatusScene(t, session.Pass{}, nil, fighter("alice", 40), fighter("bob", 40))
	s.givenBy("alice", "give-tonic", "give-second-tonic")
	require.Len(t, held(s.stored("alice"), "bulls-tonic"), 2, "two tonics are carried")
	first := s.rowsNamed("alice", tonicRow)
	require.Len(t, first, 2, "and two rows are offered")
	s.activate("alice", first[0].ID)
	require.Equal(t, 1, s.holds("alice", bullsName))
	left := held(s.stored("alice"), "bulls-tonic")
	require.Len(t, left, 1, "one tonic is left")
	require.Equal(t, 1, itemLeft(s.stored("alice"), left[0].ID), "with its charge")

	fresh := s.rowsNamed("alice", tonicRow)
	require.Len(t, fresh, 1, "a fresh Afford still offers the second tonic")
	_, err := s.tryActivate("alice", fresh[0].ID)

	require.ErrorIs(t, err, session.ErrCannotActivate, "a refusal with a sentence, not an internal error")
	require.Equal(t, s.alreadyHoldingBulls("alice"), err.Error(), "the player reads the sentence and nothing else")
	require.ErrorIs(t, err, resolution.ErrActivationRefused, "the resolution's own refusal is still there to match")
	require.Equal(t, 1, s.holds("alice", bullsName), "still held once")
	still := held(s.stored("alice"), "bulls-tonic")
	require.Len(t, still, 1, "the second tonic is still carried")
	require.Equal(t, 1, itemLeft(s.stored("alice"), still[0].ID), "with its charge, read as the first one's was")
}

// Test 5a. The same status given first by a line: the tonic is refused the
// same way, one application.
func TestATonicAfterTheSameStatusFromALineIsRefusedBecauseItIsHeld(t *testing.T) {
	s := newStatusScene(t, session.Pass{}, nil, fighter("alice", 40), fighter("bob", 40))
	s.givenBy("alice", "give-tonic")
	s.say("alice", "guard-1", "bull-me")
	require.Equal(t, 1, s.holds("alice", bullsName), "the line gave it")
	tonic := held(s.stored("alice"), "bulls-tonic")
	require.Len(t, tonic, 1)
	require.Equal(t, 1, itemLeft(s.stored("alice"), tonic[0].ID))

	rows := s.rowsNamed("alice", tonicRow)
	require.Len(t, rows, 1)
	_, err := s.tryActivate("alice", rows[0].ID)

	require.ErrorIs(t, err, session.ErrCannotActivate)
	require.Equal(t, s.alreadyHoldingBulls("alice"), err.Error(), "refused because the line's giving is held, in one sentence")
	require.Equal(t, 1, s.holds("alice", bullsName), "still one")
	require.Equal(t, 1, itemLeft(s.stored("alice"), tonic[0].ID), "the charge is not spent")
}

// Test 5b. The tonic first, then the line: the line's giving is ignored as a
// second giving is today, and the count is not restarted.
func TestALineAfterTheTonicIsIgnoredAndTheCountIsNotRestarted(t *testing.T) {
	s := newStatusScene(t, session.Pass{}, nil, fighter("alice", 40), fighter("bob", 40))
	s.givenBy("alice", "give-quick-tonic")
	s.activate("alice", s.rowsNamed("alice", quickTonicRow)[0].ID)
	require.Equal(t, 1, s.holds("alice", bullsName), "the tonic gave it for two rounds")
	s.wait("alice")
	require.Equal(t, 1, s.holds("alice", bullsName), "one round on, still held")

	_, err := speakAsOffered(context.Background(), s.mgr, &session.SpeakInput{
		Session: s.run, Member: "alice", Target: "guard-1", OptionID: "bull-me",
	})

	require.NoError(t, err, "the second giving is answered, not refused")
	require.Equal(t, 1, s.holds("alice", bullsName), "held once, not twice")
	s.wait("alice")
	require.Zero(t, s.holds("alice", bullsName), "the second round ended it: the line did not restart the count")
}

// Test 6. Two rounds on a quick tonic: after two rounds pass through the Wait
// door the status is gone and a tonic can be used again.
func TestAQuickTonicsStatusEndsAfterTwoRoundsAndATonicCanBeUsedAgain(t *testing.T) {
	s := newStatusScene(t, session.Pass{}, nil, fighter("alice", 40), fighter("bob", 40))
	s.givenBy("alice", "give-quick-tonic", "give-tonic")
	s.activate("alice", s.rowsNamed("alice", quickTonicRow)[0].ID)
	require.Equal(t, 1, s.holds("alice", bullsName), "held after the use")
	s.wait("alice")
	require.Equal(t, 1, s.holds("alice", bullsName), "held after one round")

	s.wait("alice")

	require.Zero(t, s.holds("alice", bullsName), "gone after two rounds (the reader that showed it held)")
	s.activate("alice", s.rowsNamed("alice", tonicRow)[0].ID)
	require.Equal(t, 1, s.holds("alice", bullsName), "and a tonic is used again")
}

// Test 7. The status ends at a rest through the rest door.
func TestTheTonicsStatusEndsAtARest(t *testing.T) {
	s := newStatusScene(t, session.Pass{}, nil, fighter("alice", 40), fighter("bob", 40))
	s.givenBy("alice", "give-tonic")
	s.activate("alice", s.rowsNamed("alice", tonicRow)[0].ID)
	require.Equal(t, 1, s.holds("alice", bullsName), "held before the rest")

	s.shortRest("alice")

	require.Zero(t, s.holds("alice", bullsName), "ended at the rest (the reader that showed it held)")
}

// Test 8. Carried: the tonic is given on the first site and not used; a new
// run IN THE SAME WORLD on a second site that declares no status, with the
// same characters; the tonic names its status by id, the world's list holds
// it, and it is used there, held, and gives advantage at that site's door.
func TestATonicIsCarriedToASiteThatDeclaresNoStatusAndWorksThere(t *testing.T) {
	s := newStatusScene(t, session.Pass{}, nil, fighter("alice", 40), fighter("bob", 40))
	s.givenBy("alice", "give-tonic")
	require.Len(t, held(s.stored("alice"), "bulls-tonic"), 1, "she carries it out of the first run")
	raw, err := os.ReadFile(carriedSitePath)
	require.NoError(t, err)
	first, err := os.ReadFile(statusSitePath)
	require.NoError(t, err)
	require.Equal(t, 1, strings.Count(string(first), "\nstatuses:"), "the first site declares its status")
	require.Equal(t, 0, strings.Count(string(raw), "\nstatuses:"), "the second site declares no status")
	second, err := dungeonspec.Load(raw)
	require.NoError(t, err, "the second site loads")
	ctx := context.Background()
	_, err = s.mgr.End(ctx, &session.EndInput{Session: s.run, Ending: session.EndingWithdrawn})
	require.NoError(t, err)
	s.run = "sess2"
	_, err = hostLaunch(s.mgr, ctx, &session.LaunchInput{
		Session: s.run, DungeonKey: "carried-site", Dungeon: &second, Party: []string{"alice", "bob"}, World: "sess",
	})
	require.NoError(t, err)
	rows := s.rowsNamed("alice", tonicRow)
	require.Len(t, rows, 1, "the tonic's row is offered in the second run of the world")

	s.activate("alice", rows[0].ID)

	require.Equal(t, 1, s.holds("alice", bullsName), "its status is held")
	s.unlock(carriedDoor, "alice", 4, 17)
	rolled, kept := rolledD20(t, s.doorRoll("alice"))
	require.Equal(t, []int{4, 17}, rolled, "two d20s at the second site's door")
	require.Equal(t, []int{17}, kept)
}

// Test 8b. Carried into a world whose list lacks its status: the tonic names
// a status this world does not have, so it has nothing to give there; its
// row is shown unavailable with [session.ShortfallNotInThisWorld], naming the
// status.
func TestATonicCarriedIntoAWorldWithoutItsStatusHasNothingToGive(t *testing.T) {
	s := newStatusScene(t, session.Pass{}, nil, fighter("alice", 40), fighter("bob", 40))
	s.givenBy("alice", "give-tonic")
	require.Len(t, s.rowsNamed("alice", tonicRow), 1, "positive first: offered in the world that lists it")
	raw, err := os.ReadFile(carriedSitePath)
	require.NoError(t, err)
	second, err := dungeonspec.Load(raw)
	require.NoError(t, err)
	ctx := context.Background()
	_, err = s.mgr.End(ctx, &session.EndInput{Session: s.run, Ending: session.EndingWithdrawn})
	require.NoError(t, err)
	s.run = "sess2"
	_, err = hostLaunch(s.mgr, ctx, &session.LaunchInput{
		Session: s.run, DungeonKey: "carried-site", Dungeon: &second, Party: []string{"alice", "bob"},
	})
	require.NoError(t, err, "carrying it is no refusal")
	require.Len(t, held(s.stored("alice"), "bulls-tonic"), 1, "she still carries it")
	rows := s.rowsNamed("alice", "Bull's tonic · Bull's tonic")
	require.Len(t, rows, 1, "the tonic's row is shown, under the thing's own name")
	require.False(t, rows[0].Available, "and is not offered")
	require.NotNil(t, rows[0].Why)
	require.Equal(t, session.ShortfallNotInThisWorld, rows[0].Why.Reason, "a reason of its own, which a client words")
	require.Equal(t, "bulls-strength", rows[0].Why.Status, "naming the status this world lacks")
	require.Contains(t, rows[0].Why.Text, `no status called "bulls-strength" on the world's list`, "the rules' words stay")

}

// swing is the member's swing at the target through the Attack door, which
// starts a fight when the target is a neutral creature.
func (s *statusScene) swing(attacker, target string) {
	s.t.Helper()
	var id string
	for _, d := range s.offered(attacker) {
		if d.Verb == session.VerbAttack {
			id = d.ID
		}
	}
	require.NotEmpty(s.t, id, "%s is offered a swing", attacker)
	_, err := s.mgr.Attack(context.Background(), &session.AttackInput{
		Session: s.run, Attacker: attacker, Target: target, DeclarationID: id,
	})
	require.NoError(s.t, err)
}

// Test 9. A cloak with a slot that gives a status and refills on a short rest:
// offered only when worn (through Equip), costs a bonus action in a fight on
// the member's turn, and a second use on the same turn is refused BECAUSE the
// bonus action is spent (the reason read on a fresh Afford). Afford never asks
// the resolution whether a status is held, so the refusal read there is the
// budget's whatever the status is.
func TestAWornCloakGivesTheStatusForABonusActionAndASecondUseIsRefusedForTheBonusAction(t *testing.T) {
	s := newStatusScene(t, session.Driver(), nil, fighter("alice", 100), fighter("bob", 40))
	s.givenBy("bob", "give-cloak")
	bobCloak := held(s.stored("bob"), "bulls-cloak")
	require.Len(t, bobCloak, 1)
	_, err := s.mgr.Equip(context.Background(), &session.EquipInput{
		Character: "bob", Slot: string(character.SlotCloak), Item: bobCloak[0].ID,
	})
	require.NoError(t, err)
	require.Len(t, s.rowsNamed("bob", cloakRow), 1, "worn through Equip, bob's cloak is a row")
	s.givenBy("alice", "give-cloak")
	cloak := held(s.stored("alice"), "bulls-cloak")
	require.Len(t, cloak, 1)
	require.Empty(t, s.rowsNamed("alice", cloakRow), "alice's cloak, not worn, offers nothing (the reader that showed bob's row)")
	_, err = s.mgr.Equip(context.Background(), &session.EquipInput{
		Character: "alice", Slot: string(character.SlotCloak), Item: cloak[0].ID,
	})
	require.NoError(t, err)
	require.Len(t, s.rowsNamed("alice", cloakRow), 1, "worn through Equip, its row is offered")

	s.swing("alice", "sparrer")
	turn, err := s.mgr.Turn(context.Background(), &session.TurnInput{Session: s.run, Member: "alice"})
	require.NoError(t, err)
	require.Equal(t, "alice", turn.Active, "the fight is on and it is alice's turn")
	rows := s.rowsNamed("alice", cloakRow)
	require.Len(t, rows, 1, "the worn cloak's row is offered")
	require.True(t, rows[0].Available)
	require.Equal(t, session.SlotBonus, rows[0].Slot, "it costs a bonus action")
	require.Equal(t, 1, s.stored("alice").ActionEconomy.BonusActionsRemaining, "her bonus action is there to spend")
	require.Equal(t, 2, itemLeft(s.stored("alice"), cloak[0].ID), "two charges before")

	s.activate("alice", rows[0].ID)

	require.Equal(t, 1, s.holds("alice", bullsName), "the status is held")
	require.Zero(t, s.stored("alice").ActionEconomy.BonusActionsRemaining, "the bonus action is spent")
	require.Equal(t, 1, itemLeft(s.stored("alice"), cloak[0].ID), "one charge is spent and one is left")
	again := s.rowsNamed("alice", cloakRow)
	require.Len(t, again, 1)
	require.False(t, again[0].Available)
	require.NotNil(t, again[0].Why)
	require.Equal(t, session.ShortfallNoBudget, again[0].Why.Reason, "the reason is the budget")
	require.Equal(t, session.CurrencyBonus, again[0].Why.Currency, "the bonus action")
	require.Equal(t, "bonus: 1 needed, 0 left", again[0].Why.Text)
	_, err = s.tryActivate("alice", again[0].ID)
	require.ErrorIs(t, err, session.ErrStaleDeclaration, "the unavailable row is refused as stale")
}

// Test 10. A site whose thing names a status the status compiler refuses does
// not load, and the sentence names where the site lists that status: the
// thing names it by id, and its words are the list's. The status is one only
// the quick tonic gives, so no line's status is refused first.
func TestASiteWhoseThingNamesAStatusTheCompilerRefusesDoesNotLoad(t *testing.T) {
	raw, err := os.ReadFile(statusSitePath)
	require.NoError(t, err)
	text := string(raw)
	require.Contains(t, text, "give: { status: bulls-strength, until: { rounds: 2 } }")
	text = strings.Replace(text, "give: { status: bulls-strength, until: { rounds: 2 } }",
		"give: { status: ox-strength, until: { rounds: 2 } }", 1)
	text = strings.Replace(text, "statuses:\n", "statuses:\n  ox-strength:\n    name: Ox strength\n"+
		"    changes:\n      - advantage: checks\n        when: { ability: brawn }\n"+
		"    maintenance: [ { ends_on: rest } ]\n    again: refused\n", 1)
	compiled, err := dungeonspec.Load([]byte(text))
	require.NoError(t, err, "the file reads; the refusal is the rules'")
	s := newStatusScene(t, session.Pass{}, nil, fighter("alice", 40))
	_, err = hostLaunch(s.mgr, context.Background(), &session.LaunchInput{
		Session: "refused", DungeonKey: "status-site", Dungeon: &compiled, Party: []string{"alice"},
	})

	require.Error(t, err, "the site does not launch")
	t.Logf("refused with: %v", err)
	require.ErrorIs(t, err, session.ErrUnknownContent)
	require.Contains(t, err.Error(), "statuses.ox-strength", "the sentence names where the site lists the status the thing gives")
	require.Contains(t, err.Error(), "brawn", "and the rules' word for what is wrong")
}

// A SECOND THING GIVING A WORLD STATUS ALREADY HELD (rpg-project#1932): alice
// holds the world's Bull's strength from her tonic; her quick tonic gives the
// same status. Her sheet reads, and its row is described from the world's
// status: refused again, the row says she already holds it; one whose
// status stacks is offered. Catches the description falling back to the
// rulebook's game, where the world's status is missing and the row fails.
func TestASecondThingGivingAWorldStatusAlreadyHeldIsDescribed(t *testing.T) {
	for _, tc := range []struct {
		again     string
		available bool
	}{{"refused", false}, {"stacks", true}} {
		t.Run(tc.again, func(t *testing.T) {
			s := newStatusScene(t, session.Pass{}, []string{"again: refused", "again: " + tc.again},
				fighter("alice", 40), fighter("bob", 40))
			s.givenBy("alice", "give-quick-tonic", "give-tonic")
			s.activate("alice", s.rowsNamed("alice", tonicRow)[0].ID)
			require.Equal(t, 1, s.holds("alice", bullsName), "she holds the world's status")
			read := heldOf(t, s.mgr, s.run, "alice")
			require.Equal(t, 1, titled(read.Rows, bullsName), "her sheet reads it from the world's list")

			rows := s.rowsNamed("alice", quickTonicRow)
			require.Len(t, rows, 1, "the quick tonic's row is described from the world's status")
			require.Equal(t, tc.available, rows[0].Available)
			if !tc.available {
				require.NotNil(t, rows[0].Why)
				require.Equal(t, "already holding "+bullsName, rows[0].Why.Text)
				require.Equal(t, session.ShortfallUnavailable, rows[0].Why.Reason, "a held status is no missing one")
				require.Empty(t, rows[0].Why.Status)
			}
		})
	}
}
