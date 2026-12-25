// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

// a_given_thing_test.go is rpg-project#1448's step 3 at the session: a line's
// or a prop's row gives an item or coins to the one who said or did it, the
// encounter returns it once per member per run and touches no sheet, and the
// session lands it inside the verb's one commit. Played on the small site
// testdata/a-given-thing-lands-site.yaml, never the castle.

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/play/intel"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/currency"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/magicitems"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// inspiredStatus is a real Bardic Inspiration die for a member, as a sheet
// holds it on statuses: the inspired status, given by bard-1.
func inspiredStatus() []status.Data {
	return session.GivenStatusesForTest(classes.StatusRef{
		ID:   refs.Conditions.Inspired().ID,
		With: map[string]any{status.GiverHole: "bard-1", "die": conditions.InspiredDie},
	})
}

func affordedRows(t *testing.T, mgr *session.Manager, member string) map[session.Verb]session.Declaration {
	t.Helper()
	out, err := mgr.Afford(context.Background(), &session.AffordInput{Session: "sess", Member: member})
	require.NoError(t, err)
	return declarationsByVerb(out.Declarations)
}

const givenSitePath = "testdata/a-given-thing-lands-site.yaml"

// giveSaves is a character store that refuses every save while fail is set.
type giveSaves struct {
	*fakeCharacters
	fail bool
}

func (g *giveSaves) SaveCharacter(ctx context.Context, data *character.Data) error {
	if g.fail {
		return os.ErrInvalid
	}
	return g.fakeCharacters.SaveCharacter(ctx, data)
}

// giveDice hands out the scripted rolls first and a 1 for every roll after
// them: the d20s a test cares about, then the picks of a single row.
type giveDice struct {
	rolls []int
	next  int
}

func (d *giveDice) Roll(_ context.Context, size int) (int, error) {
	face := 1
	if d.next < len(d.rolls) {
		face = d.rolls[d.next]
		d.next++
	}
	return onTheDie(face, size), nil
}

func (d *giveDice) RollN(ctx context.Context, count, size int) ([]int, error) {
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

// giveScene is the site launched for alice and bob, free roam.
type giveScene struct {
	t     *testing.T
	mgr   *session.Manager
	chars *fakeCharacters
	repo  *giveSaves
	sess  *fakeSessions
	encs  *fakeEncounters
	dice  *giveDice
}

func givenSiteText(t *testing.T, pairs ...string) string {
	t.Helper()
	raw, err := os.ReadFile(givenSitePath)
	require.NoError(t, err)
	text := string(raw)
	for i := 0; i < len(pairs); i += 2 {
		require.Contains(t, text, pairs[i], "the site has the text being changed")
		text = strings.Replace(text, pairs[i], pairs[i+1], 1)
	}
	return text
}

func newGiveScene(t *testing.T, rolls []int) *giveScene {
	t.Helper()
	s := &giveScene{t: t, sess: newFakeSessions(), encs: newFakeEncounters(), dice: &giveDice{rolls: rolls}}
	s.chars = newFakeCharacters(talkingFighter("alice"), talkingFighter("bob"))
	s.repo = &giveSaves{fakeCharacters: s.chars}
	s.manager()
	compiled, err := dungeonspec.Load([]byte(givenSiteText(t)))
	require.NoError(t, err)
	_, err = s.mgr.Launch(context.Background(), &session.LaunchInput{
		Session: "sess", DungeonKey: "gift-site", Dungeon: &compiled, Party: []string{"alice", "bob"},
	})
	require.NoError(t, err)
	lookAgainLive(t, s.mgr, s.repo.fakeCharacters, s.sess, "sess")
	return s
}

// manager builds the host over the scene's stores: called again, it is a
// restart over the same saved world.
func (s *giveScene) manager() {
	var err error
	s.mgr, err = session.NewManager(&session.Config{StatusesLive: true,
		Record: session.DiscardRecord{}, Acts: session.Told(session.DiscardActs{}), Seats: newFakeSeats(),
		CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{}, Dice: s.dice,
		TurnDriver: session.Pass{}, Sessions: s.sess, Encounters: s.encs, Characters: s.repo,
	})
	require.NoError(s.t, err)
}

func (s *giveScene) say(member, guard, line string) error {
	_, err := speakAsOffered(context.Background(), s.mgr, &session.SpeakInput{
		Session: "sess", Member: member, Target: guard, OptionID: line,
	})
	return err
}

func (s *giveScene) search(member string) error {
	ctx := context.Background()
	revision, err := offeredRevision(ctx, s.mgr, "sess", member, "", "shelf", "search")
	if err != nil {
		return err
	}
	_, err = s.mgr.Interact(ctx, &session.InteractInput{
		Session: "sess", Actor: member, Prop: "shelf", OptionID: "search", Revision: revision,
	})
	return err
}

func (s *giveScene) stored(id string) *character.Data { return storedSheet(s.t, s.chars, id) }

func (s *giveScene) keys(id string) []*magicitems.Data {
	var out []*magicitems.Data
	for _, item := range heldAuthored(s.stored(id)) {
		if item.From.Item == "brass-key" {
			out = append(out, item)
		}
	}
	return out
}

func (s *giveScene) coins(id string) int { return s.stored(id).Wallet.Copper }

// shown is the words shown to one member, in order.
func (s *giveScene) shown(member string) []string {
	var words []string
	for _, b := range beatsNamed(storyBeats(s.t, s.mgr, "sess", member), encounter.BeatShown) {
		if w, ok := b.Fields["words"].(string); ok {
			words = append(words, w)
		}
	}
	return words
}

func (s *giveScene) siteVersion() string {
	enc, err := s.mgr.LoadWorldForTest(context.Background(), "sess")
	require.NoError(s.t, err)
	return string(enc.Site().Hash())
}

// 1. A carried key lands as one stamped authored row.
func TestAGivenKeyLandsOnTheSheetStamped(t *testing.T) {
	s := newGiveScene(t, nil)

	require.NoError(t, s.say("alice", "guard-1", "hand-key"))

	keys := s.keys("alice")
	require.Len(t, keys, 1, "one authored row for the key")
	require.Equal(t, magicitems.Stamp{Site: "gift-site", Item: "brass-key", Version: s.siteVersion()}, keys[0].From)
	sheet, err := character.Load(context.Background(), s.stored("alice"))
	require.NoError(t, err)
	out, err := sheet.HoldsAuthoredItem(&character.HoldsAuthoredItemInput{Site: "gift-site", Item: "brass-key"})
	require.NoError(t, err)
	require.True(t, out.Holds)
}

// 2. A row gives coins: the wallet is up by exactly that, in copper.
func TestGivenCoinsAreAddedToTheWallet(t *testing.T) {
	s := newGiveScene(t, nil)
	before := s.coins("alice")

	require.NoError(t, s.say("alice", "guard-1", "ask-pay"))

	require.Equal(t, before+currency.FromGold(5).Copper, s.coins("alice"))
}

// 3. A note, an item and coins in one row: all three land, the note is held.
func TestARowGivingANoteAnItemAndCoinsLandsAllThree(t *testing.T) {
	s := newGiveScene(t, nil)
	before := s.coins("alice")

	require.NoError(t, s.say("alice", "guard-1", "ask-all"))

	require.Len(t, s.keys("alice"), 1)
	require.Equal(t, before+currency.FromGold(5).Copper, s.coins("alice"))
	holdings := s.encs.byID["sess"].Perception.Intel.Holdings[core.EntityID("member|guard-1")]
	_, held := holdings[intel.Subject("member|alice")][intel.Topic("knows-the-way")]
	require.True(t, held, "the creature holds the note as before")
}

// 4. Said again by the same member nothing more lands; another member's lands.
func TestSaidAgainNothingMoreLandsAndAnotherMemberGetsTheirOwn(t *testing.T) {
	s := newGiveScene(t, nil)
	require.NoError(t, s.say("alice", "guard-1", "ask-all"))
	coins := s.coins("alice")

	require.NoError(t, s.say("alice", "guard-1", "ask-all"), "the words still answer")
	require.Len(t, s.keys("alice"), 1, "no second key")
	require.Equal(t, coins, s.coins("alice"), "no more coins")

	require.NoError(t, s.say("bob", "guard-1", "ask-all"))
	require.Len(t, s.keys("bob"), 1, "bob's own lands")
	require.Equal(t, currency.FromGold(5).Copper, s.coins("bob"))
}

// 5. A save and reload between the two sayings: still once.
func TestAGiveHoldsOnceAcrossARestart(t *testing.T) {
	s := newGiveScene(t, nil)
	require.NoError(t, s.say("alice", "guard-1", "ask-all"))
	coins := s.coins("alice")

	s.manager()
	require.NoError(t, s.say("alice", "guard-1", "ask-all"))

	require.Len(t, s.keys("alice"), 1)
	require.Equal(t, coins, s.coins("alice"))
}

// 6. A one-per-character thing the member already holds is not given twice and
// is no error: a key given by one creature, then the same key by another.
func TestAOnePerCharacterThingAlreadyHeldIsNotGivenAgainAndIsNoError(t *testing.T) {
	s := newGiveScene(t, nil)
	require.NoError(t, s.say("alice", "guard-1", "hand-key"))
	coins := s.coins("alice")

	require.NoError(t, s.say("alice", "guard-2", "ask-all"), "no error: she holds the key already")

	require.Len(t, s.keys("alice"), 1, "still one key row")
	require.Equal(t, coins+currency.FromGold(5).Copper, s.coins("alice"), "the coins of that row still land")
}

// 7. A landing that fails fails the verb: nothing is saved, the encounter's
// mark is not kept, and the line can be said again.
func TestAGiveThatCannotLandFailsTheVerbAndCanBeSaidAgain(t *testing.T) {
	s := newGiveScene(t, nil)
	s.repo.fail = true

	err := s.say("alice", "guard-1", "ask-all")

	require.Error(t, err)
	require.Empty(t, s.keys("alice"))
	require.Zero(t, s.coins("alice"))
	require.Empty(t, s.encs.byID["sess"].Given, "the mark is saved only by the verb's commit")

	s.repo.fail = false
	require.NoError(t, s.say("alice", "guard-1", "ask-all"))
	require.Len(t, s.keys("alice"), 1)
	require.Equal(t, currency.FromGold(5).Copper, s.coins("alice"))
}

// 8. A site whose row gives a sum in a unit that is no coin does not launch.
func TestASiteGivingAnUnknownCoinUnitDoesNotLaunch(t *testing.T) {
	text := givenSiteText(t, "give:\n              - { coins: 5 gp, to: speaker }\n      # A list", "give:\n              - { coins: 5 zz, to: speaker }\n      # A list")
	compiled, err := dungeonspec.Load([]byte(text))
	require.NoError(t, err, "the encounter checks the shape only")
	characters := newFakeCharacters(talkingFighter("alice"))
	sessions := newFakeSessions()
	mgr, err := session.NewManager(&session.Config{StatusesLive: true,
		Record: session.DiscardRecord{}, Acts: session.Told(session.DiscardActs{}), Seats: newFakeSeats(),
		CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{}, Dice: testDice{},
		TurnDriver: session.Pass{}, Sessions: sessions, Encounters: newFakeEncounters(),
		Characters: characters,
	})
	require.NoError(t, err)

	_, err = mgr.Launch(context.Background(), &session.LaunchInput{
		Session: "sess", DungeonKey: "gift-site", Dungeon: &compiled, Party: []string{"alice"},
	})

	require.ErrorIs(t, err, session.ErrUnknownContent)
	require.Contains(t, err.Error(), `"ask-pay"`, "names the line")
	require.Contains(t, err.Error(), `5 zz`, "and the amount")
	checked, err := session.CheckContent(&session.CheckContentInput{Dungeon: &compiled})
	require.NoError(t, err)
	require.Len(t, checked.Coins, 1)
}

// 9. A prop's option gives a thing the same way.
func TestAPropsOptionGivesAKey(t *testing.T) {
	s := newGiveScene(t, []int{15})

	require.NoError(t, s.search("alice"))

	require.Len(t, s.keys("alice"), 1, "the shelf gave the key")
	require.NoError(t, s.search("alice"))
	require.Len(t, s.keys("alice"), 1, "once")
}

// 10a. A line whose check waits on a die: the give lands when the verdict
// lands, once.
func TestAGiveOfAWaitingCheckLandsWhenTheVerdictLands(t *testing.T) {
	s := newGiveScene(t, []int{3, 1})
	sheet := s.stored("alice")
	sheet.Statuses = append(sheet.Statuses, inspiredStatus()...)
	require.NoError(t, s.chars.SaveCharacter(context.Background(), sheet))
	before := s.coins("alice")

	require.NoError(t, s.say("alice", "guard-1", "bargain"))
	require.Equal(t, before, s.coins("alice"), "nothing lands while the question stands")
	row := affordedRows(t, s.mgr, "alice")[session.VerbReact]
	require.NotEmpty(t, row.ID, "the question stands")
	_, err := s.mgr.React(context.Background(), &session.ReactInput{
		Session: "sess", Member: "alice", DeclarationID: row.ID, Answer: session.Decline(),
	})
	require.NoError(t, err)

	require.Equal(t, before+1, s.coins("alice"), "the failure row's 1 cp, once, with the verdict")
}

// 10b. A kept roll that misses a success row gives nothing.
func TestAKeptRollThatMissesGivesNothing(t *testing.T) {
	s := newGiveScene(t, []int{3, 1})
	sheet := s.stored("alice")
	sheet.Statuses = append(sheet.Statuses, inspiredStatus()...)
	require.NoError(t, s.chars.SaveCharacter(context.Background(), sheet))

	require.NoError(t, s.search("alice"))
	require.NotEmpty(t, affordedRows(t, s.mgr, "alice")[session.VerbReact].ID, "the question stands")
	// alice is set down far from the shelf in the stored world, and bob's next
	// verb commits: the roll she waits on is kept, without the die.
	for i, m := range s.encs.byID["sess"].Members {
		if m.ID == "alice" {
			s.encs.byID["sess"].Members[i].Cell = &encounter.PositionData{X: -12, Y: 8}
		}
	}
	require.NoError(t, s.say("bob", "guard-1", "ask-pay"))
	require.Empty(t, affordedRows(t, s.mgr, "alice")[session.VerbReact].ID, "the question is closed")

	require.Empty(t, s.keys("alice"), "the key is a success row and the roll missed")
}

// 11. The receiver alone is shown the words, once per thing landed.
func TestTheReceiverAloneIsShownWhatTheyReceive(t *testing.T) {
	s := newGiveScene(t, nil)

	require.NoError(t, s.say("alice", "guard-1", "ask-all"))

	require.Equal(t, []string{"You receive: Brass key.", "You receive: 5 gp."}, s.shown("alice"))
	require.Empty(t, s.shown("bob"), "nobody else is shown it")
	require.NoError(t, s.say("alice", "guard-1", "ask-all"))
	require.Len(t, s.shown("alice"), 2, "said again, nothing more is shown")
}
