// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

// a_take_lands_on_the_sheet_test.go is rpg-project#1448's step 3 at the
// session: a line's row can TAKE an item or a sum from the one who said it. The
// encounter returns what was handed over and takes nothing off a sheet; the
// session lands it on the member's sheet before what the same row gives, in the
// verb's one save, and tells the member alone. Played on the small site
// testdata/a-take-lands-on-the-sheet-site.yaml, never the castle. A thing or a
// sum arrives on a sheet by a REAL give on a line.

import (
	"context"
	"os"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/magicitems"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
)

const takeSitePath = "testdata/a-take-lands-on-the-sheet-site.yaml"

// saveCounts is a character store that counts the saves of each sheet.
type saveCounts struct {
	*fakeCharacters
	mu    sync.Mutex
	saved map[string]int
}

func (s *saveCounts) SaveCharacter(ctx context.Context, data *character.Data) error {
	s.mu.Lock()
	s.saved[data.ID]++
	s.mu.Unlock()
	return s.fakeCharacters.SaveCharacter(ctx, data)
}

func (s *saveCounts) savesOf(id string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.saved[id]
}

// takeScene is the site launched for alice, bob and a cleric, free roam.
type takeScene struct {
	t     *testing.T
	mgr   *session.Manager
	chars *fakeCharacters
	repo  *saveCounts
	sess  *fakeSessions
	encs  *fakeEncounters
	dice  *giveDice
}

func newTakeScene(t *testing.T, rolls ...int) *takeScene {
	t.Helper()
	s := &takeScene{t: t, sess: newFakeSessions(), encs: newFakeEncounters(), dice: &giveDice{rolls: rolls}}
	s.chars = newFakeCharacters(talkingFighter("alice"), talkingFighter("bob"), castingCleric())
	s.repo = &saveCounts{fakeCharacters: s.chars, saved: map[string]int{}}
	s.manager()
	raw, err := os.ReadFile(takeSitePath)
	require.NoError(t, err)
	compiled, err := dungeonspec.Load(raw)
	require.NoError(t, err)
	_, err = s.mgr.Launch(context.Background(), &session.LaunchInput{
		Session: "sess", DungeonKey: "take-site", Dungeon: &compiled, Party: []string{"alice", "bob", "cleric"},
	})
	require.NoError(t, err)
	lookAgainLive(t, s.mgr, s.repo.fakeCharacters, s.sess, "sess")
	return s
}

// manager builds the host over the scene's stores: called again, it is a
// restart over the same saved world.
func (s *takeScene) manager() {
	var err error
	s.mgr, err = session.NewManager(&session.Config{StatusesLive: true,
		Record: session.DiscardRecord{}, Acts: session.Told(session.DiscardActs{}), Seats: newFakeSeats(),
		CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{}, Dice: s.dice,
		TurnDriver: session.Pass{}, Sessions: s.sess, Encounters: s.encs, Characters: s.repo,
	})
	require.NoError(s.t, err)
}

func (s *takeScene) trySay(member, line string) error {
	_, err := speakAsOffered(context.Background(), s.mgr, &session.SpeakInput{
		Session: "sess", Member: member, Target: "guard-1", OptionID: line,
	})
	return err
}

func (s *takeScene) say(member, line string) {
	s.t.Helper()
	require.NoError(s.t, s.trySay(member, line), "%s says %s", member, line)
}

func (s *takeScene) sheet(id string) *character.Data { return storedSheet(s.t, s.chars, id) }

// copies is how many authored rows of the item the stored sheet holds.
func (s *takeScene) copies(id, item string) int {
	n := 0
	for _, a := range heldAuthored(s.sheet(id)) {
		if a.From.Item == item {
			n++
		}
	}
	return n
}

func (s *takeScene) wallet(id string) int { return s.sheet(id).Wallet.Copper }

func (s *takeScene) offered(member string) []string {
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

func (s *takeScene) offeredProp(member string) []string {
	out, err := s.mgr.Afford(context.Background(), &session.AffordInput{Session: "sess", Member: member})
	require.NoError(s.t, err)
	var ids []string
	for _, d := range out.Declarations {
		for _, row := range d.InteractOptions {
			if row.Prop == "shelf" {
				ids = append(ids, row.OptionID)
			}
		}
	}
	return ids
}

// shown is the words shown to one member, in order.
func (s *takeScene) shown(member string) []string {
	var words []string
	for _, b := range beatsNamed(storyBeats(s.t, s.mgr, "sess", member), encounter.BeatShown) {
		if w, ok := b.Fields["words"].(string); ok {
			words = append(words, w)
		}
	}
	return words
}

// 1. A trade: the toy is off the sheet and the key is on it, in one save, and
// only the one who traded is told.
func TestATradeTakesTheToyAndGivesTheKeyInOneSave(t *testing.T) {
	s := newTakeScene(t)
	s.say("alice", "give-toy")
	require.Equal(t, 1, s.copies("alice", "toy-soldier"), "precondition: the give landed")
	saves := s.repo.savesOf("alice")

	s.say("alice", "trade-toy")

	require.Zero(t, s.copies("alice", "toy-soldier"), "the toy is off her sheet")
	require.Equal(t, 1, s.copies("alice", "brass-key"), "and the key is on it")
	require.Equal(t, saves+1, s.repo.savesOf("alice"), "her sheet was saved once by the trade")
	words := s.shown("alice")
	require.Equal(t, []string{"You receive: Toy soldier.", "You hand over: Toy soldier.", "You receive: Brass key."}, words,
		"told in order: the hand-over, then the receipt, of the same row")
	require.Empty(t, s.shown("bob"), "another member is shown neither")
}

// 2. Without the toy the line is no longer offered, and saying it is refused.
func TestAMemberWithNoToyIsNotOfferedTheTradeAndIsRefused(t *testing.T) {
	s := newTakeScene(t)
	s.say("alice", "give-toy")
	s.say("alice", "trade-toy")
	require.NotContains(t, s.offered("alice"), "trade-toy", "no toy")
	before := lastSeq(storyBeats(t, s.mgr, "sess", "alice"))
	sheet := s.sheet("alice")

	err := s.trySay("alice", "trade-toy")

	require.ErrorIs(t, err, session.ErrNoOption)
	require.Equal(t, before, lastSeq(storyBeats(t, s.mgr, "sess", "alice")), "nothing was written")
	require.Equal(t, sheet, s.sheet("alice"))
}

// 3. A sum: exactly the amount is taken in copper; one short is not offered it.
func TestAPayingLineTakesExactlyTheAmount(t *testing.T) {
	s := newTakeScene(t)
	s.say("alice", "ask-pay")
	s.say("bob", "pay-499")
	require.Equal(t, 500, s.wallet("alice"))
	require.NotContains(t, s.offered("bob"), "pay-toll", "one copper short")
	require.Contains(t, s.offered("alice"), "pay-toll")

	s.say("alice", "pay-toll")

	require.Zero(t, s.wallet("alice"), "exactly 5 gp taken: the wallet reads zero")
	require.NotContains(t, s.offered("alice"), "pay-toll", "and she can no longer pay")
}

// 4. A toll is paid every time its row lands, not once per run.
func TestATollIsTakenEveryTimeItIsPaid(t *testing.T) {
	s := newTakeScene(t)
	s.say("alice", "ask-pay")
	s.say("alice", "ask-all")
	require.Equal(t, 1000, s.wallet("alice"), "10 gp, from two lines")

	s.say("alice", "pay-toll")
	s.say("alice", "pay-toll")

	require.Zero(t, s.wallet("alice"), "taken twice")
}

// 5. A checked line whose failure row takes: a miss takes at the verdict, a made
// roll takes nothing, and nothing is taken while the roll waits.
func TestAMissedRollTakesTheSumWhenTheVerdictLands(t *testing.T) {
	// The first face picks the one row of ask-pay; the second is the d20.
	s := newTakeScene(t, 1, 3)
	s.say("alice", "ask-pay")

	s.say("alice", "haggle")

	require.Zero(t, s.wallet("alice"), "the failure row took 5 gp")
}

func TestAMadeRollTakesNothing(t *testing.T) {
	s := newTakeScene(t, 1, 18)
	s.say("alice", "ask-pay")

	s.say("alice", "haggle")

	require.Equal(t, 500, s.wallet("alice"), "the roll was made: nothing taken")
}

func TestNothingIsTakenWhileTheRollWaits(t *testing.T) {
	s := newTakeScene(t, 1, 3)
	s.say("alice", "ask-pay")
	castGuidanceOnTake(t, s, "alice")

	out, err := speakAsOffered(context.Background(), s.mgr, &session.SpeakInput{
		Session: "sess", Member: "alice", Target: "guard-1", OptionID: "haggle",
	})
	require.NoError(t, err)
	require.True(t, out.Paused, "she misses and is asked about her die")
	require.Equal(t, 500, s.wallet("alice"), "nothing is taken when the line waits")

	row := declarationsByVerb(mustAfford(t, s.mgr, "alice"))[session.VerbReact]
	_, err = s.mgr.React(context.Background(), &session.ReactInput{
		Session: "sess", Member: "alice", DeclarationID: row.ID, Answer: session.Decline(),
	})
	require.NoError(t, err)
	require.Zero(t, s.wallet("alice"), "it is taken when the verdict lands")
}

func castGuidanceOnTake(t *testing.T, s *takeScene, target string) {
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

// 6. A worn thing handed over comes off its slot.
func TestAWornThingHandedOverComesOffItsSlot(t *testing.T) {
	s := newTakeScene(t)
	s.say("alice", "give-cloak")
	var cloak string
	for _, a := range heldAuthored(s.sheet("alice")) {
		if a.From.Item == "lieutenants-cloak" {
			cloak = a.ID
		}
	}
	require.NotEmpty(t, cloak)
	_, err := s.mgr.Equip(context.Background(), &session.EquipInput{
		Character: "alice", Slot: string(character.SlotCloak), Item: cloak,
	})
	require.NoError(t, err)
	require.Equal(t, cloak, s.sheet("alice").EquipmentSlots[character.SlotCloak], "precondition: she wears it")

	s.say("alice", "take-cloak")

	require.Zero(t, s.copies("alice", "lieutenants-cloak"), "the cloak is gone")
	require.Empty(t, s.sheet("alice").EquipmentSlots[character.SlotCloak], "and the slot is empty")
}

// 7. Two copies of the same site item: one is taken, one remains. A copy from
// another site is no toy here.
func TestOneOfTwoCopiesIsTaken(t *testing.T) {
	s := newTakeScene(t)
	s.say("alice", "give-toy")
	s.say("alice", "give-toy-again")
	require.Equal(t, 2, s.copies("alice", "toy-soldier"), "precondition: two copies")

	s.say("alice", "trade-toy")

	require.Equal(t, 1, s.copies("alice", "toy-soldier"), "one remains")
}

func TestAToyFromAnotherSiteIsNotHandedOver(t *testing.T) {
	s := newTakeScene(t)
	sheet := s.sheet("bob")
	other, err := magicitems.New("toy-elsewhere", magicitems.Description{
		Name: "Toy soldier", Ref: core.Ref{Module: "site", Type: "items", ID: "toy-soldier"},
	}, magicitems.Stamp{Site: "another-site", Item: "toy-soldier", Version: "v"})
	require.NoError(t, err)
	require.NoError(t, character.AddItem(sheet, other), "through the rules' own door")
	require.NoError(t, s.chars.SaveCharacter(context.Background(), sheet))

	require.NotContains(t, s.offered("bob"), "trade-toy", "another site's toy is no toy here")
	s.say("bob", "give-toy")
	require.Contains(t, s.offered("bob"), "trade-toy", "this site's is")
	s.say("bob", "trade-toy")
	var left []string
	for _, a := range heldAuthored(s.sheet("bob")) {
		if a.From.Item == "toy-soldier" {
			left = append(left, a.From.Site)
		}
	}
	require.Equal(t, []string{"another-site"}, left, "this site's copy was taken; the other site's remains")
}

// 8. A prop's line takes, through Interact.
func TestAPropsLineTakesThroughInteract(t *testing.T) {
	s := newTakeScene(t)
	s.say("alice", "ask-pay")
	require.Contains(t, s.offeredProp("alice"), "pay-drawer")
	require.NotContains(t, s.offeredProp("bob"), "pay-drawer", "bob has no coins")

	_, err := s.mgr.Interact(context.Background(), &session.InteractInput{
		Session: "sess", Actor: "alice", Prop: "shelf", OptionID: "pay-drawer",
	})

	require.NoError(t, err)
	require.Equal(t, 200, s.wallet("alice"), "3 gp of 5 gp taken")
}

// 9. The `handed_over` beat is the member's alone, and the act stream carries
// nothing undecoded for it.
func TestTheHandedOverBeatIsTheMembersAloneAndNothingIsUndecoded(t *testing.T) {
	s := newTakeScene(t)
	s.say("alice", "ask-pay")
	s.say("alice", "pay-toll")

	require.Len(t, beatsNamed(storyBeats(t, s.mgr, "sess", "alice"), encounter.BeatHandedOver), 1, "alice holds it")
	require.Empty(t, beatsNamed(storyBeats(t, s.mgr, "sess", "bob"), encounter.BeatHandedOver), "bob does not")
	for _, member := range []string{"alice", "bob"} {
		for _, act := range actsOf(t, s.mgr, member, "").Acts {
			require.Empty(t, act.Undecoded, "%s: nothing undecoded on the act stream", member)
		}
	}
}

// 10. Save and load between the give and the take: the take still lands.
func TestATakeStillLandsAfterARestart(t *testing.T) {
	s := newTakeScene(t)
	s.say("alice", "give-toy")

	s.manager()
	s.say("alice", "trade-toy")

	require.Zero(t, s.copies("alice", "toy-soldier"))
	require.Equal(t, 1, s.copies("alice", "brass-key"))
}
