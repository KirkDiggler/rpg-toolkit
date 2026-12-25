// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

// a_thing_is_used_up_test.go is rpg-project#1537 (story #1448): a thing with no
// slot that grants an ability is offered from the pack with nothing worn, is
// gone from the sheet when its last charge is spent, and its user alone is
// shown "You use up: <name>." Played on the small site
// testdata/a-thing-is-used-up-walk.yaml, never the castle.
//
// Each scene's fixture is built before the first door: the sheets are saved
// with the hit points they start with. After the first door, every change of
// state comes through a door (a line said, a prop used, a verb, a rest, or a
// decided blow from the sparrer).

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/magicitems"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
)

const (
	usedUpSitePath = "testdata/a-thing-is-used-up-walk.yaml"

	draughtRowName = "Second Wind · Healing draught"
	cloakRowWords  = "Second Wind · Lieutenant's cloak"
	tonicRowName   = "Second Wind · Tonic"
)

// usedUpScene is the site launched for the members it is given.
type usedUpScene struct {
	t        *testing.T
	mgr      *session.Manager
	chars    *fakeCharacters
	sess     *fakeSessions
	encs     *fakeEncounters
	dice     *secondWindDice
	compiled dungeonspec.Compiled
	run      string
}

// fighter is a fighter with no Second Wind of their own and maxHP hit points.
// A launch starts a member at full health, so a member is hurt through a door
// (see [usedUpScene.hurt]), never by the sheet saved before the launch.
func fighter(id string, maxHP int) *character.Data {
	sheet := talkingFighter(id)
	sheet.HitPoints, sheet.MaxHitPoints = maxHP, maxHP
	return sheet
}

// newUsedUpScene launches the site in free roam for the sheets given.
func newUsedUpScene(t *testing.T, sheets ...*character.Data) *usedUpScene {
	t.Helper()
	return newUsedUpSceneWith(t, session.Pass{}, nil, sheets...)
}

// newUsedUpSceneWith launches the site with a turn driver and the text
// changes asked: a fight is the sparrers made hostile, with the driver that
// plays its turn.
func newUsedUpSceneWith(
	t *testing.T, driver session.TurnDriver, changes []string, sheets ...*character.Data,
) *usedUpScene {
	t.Helper()
	s := &usedUpScene{t: t, sess: newFakeSessions(), encs: newFakeEncounters(), dice: &secondWindDice{}, run: "sess"}
	s.chars = newFakeCharacters(sheets...)
	s.manager(driver)
	raw, err := os.ReadFile(usedUpSitePath)
	require.NoError(t, err)
	text := string(raw)
	for i := 0; i < len(changes); i += 2 {
		require.Contains(t, text, changes[i], "the site has the text being changed")
		text = strings.Replace(text, changes[i], changes[i+1], 1)
	}
	s.compiled, err = dungeonspec.Load([]byte(text))
	require.NoError(t, err)
	party := make([]string, 0, len(sheets))
	for _, sheet := range sheets {
		party = append(party, sheet.ID)
	}
	_, err = s.mgr.Launch(context.Background(), &session.LaunchInput{
		Session: s.run, DungeonKey: "used-up-site", Dungeon: &s.compiled, Party: party,
	})
	require.NoError(t, err)
	lookAgainLive(t, s.mgr, s.chars, s.sess, s.run)
	return s
}

func (s *usedUpScene) manager(driver session.TurnDriver) {
	var err error
	s.mgr, err = session.NewManager(&session.Config{StatusesLive: true,
		Record: session.DiscardRecord{}, Acts: session.Told(&actCapture{}), Seats: newFakeSeats(),
		CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{}, Dice: s.dice,
		TurnDriver: driver, Sessions: s.sess, Encounters: s.encs, Characters: s.chars,
	})
	require.NoError(s.t, err)
}

// secondRun ends the run and launches the same site again for the same
// members, as a new run: the sheets are the host's, and carry over.
func (s *usedUpScene) secondRun(party ...string) {
	s.t.Helper()
	_, err := s.mgr.End(context.Background(), &session.EndInput{Session: s.run, Ending: session.EndingWithdrawn})
	require.NoError(s.t, err)
	s.run = "sess2"
	_, err = s.mgr.Launch(context.Background(), &session.LaunchInput{
		Session: s.run, DungeonKey: "used-up-site", Dungeon: &s.compiled, Party: party,
	})
	require.NoError(s.t, err)
	lookAgainLive(s.t, s.mgr, s.chars, s.sess, s.run)
}

func (s *usedUpScene) say(member, guard, line string) {
	s.t.Helper()
	_, err := speakAsOffered(context.Background(), s.mgr, &session.SpeakInput{
		Session: s.run, Member: member, Target: guard, OptionID: line,
	})
	require.NoError(s.t, err)
}

func (s *usedUpScene) useProp(member, prop, option string) {
	s.t.Helper()
	ctx := context.Background()
	revision, err := offeredRevision(ctx, s.mgr, s.run, member, "", prop, option)
	require.NoError(s.t, err)
	_, err = s.mgr.Interact(ctx, &session.InteractInput{
		Session: s.run, Actor: member, Prop: prop, OptionID: option, Revision: revision,
	})
	require.NoError(s.t, err)
}

// hurt is a decided blow through the Attack door: the attacker's critical
// longsword hit (two d8 of 8, and 3) takes 19 off the victim.
func (s *usedUpScene) hurt(victim, attacker string) {
	s.t.Helper()
	var id string
	for _, d := range s.offered(attacker) {
		if d.Verb == session.VerbAttack {
			id = d.ID
		}
	}
	require.NotEmpty(s.t, id, "the attacker is offered a swing")
	s.dice.mu.Lock()
	s.dice.strike = true
	s.dice.mu.Unlock()
	out, err := s.mgr.Attack(context.Background(), &session.AttackInput{
		Session: s.run, Attacker: attacker, Target: victim, DeclarationID: id,
	})
	s.dice.mu.Lock()
	s.dice.strike = false
	s.dice.mu.Unlock()
	require.NoError(s.t, err)
	require.Equal(s.t, 19, out.Damage)
}

func (s *usedUpScene) stored(member string) *character.Data { return storedSheet(s.t, s.chars, member) }

// offered is what Afford offers the member, in its order.
func (s *usedUpScene) offered(member string) []session.Declaration {
	s.t.Helper()
	out, err := s.mgr.Afford(context.Background(), &session.AffordInput{Session: s.run, Member: member})
	require.NoError(s.t, err)
	return out.Declarations
}

// activateRows is the Activate rows the member is offered.
func (s *usedUpScene) activateRows(member string) []session.Declaration {
	var rows []session.Declaration
	for _, d := range s.offered(member) {
		if d.Verb == session.VerbActivate && d.Ability != nil {
			rows = append(rows, d)
		}
	}
	return rows
}

// rowsNamed is the member's Activate rows with this name.
func (s *usedUpScene) rowsNamed(member, name string) []session.Declaration {
	var rows []session.Declaration
	for _, d := range s.activateRows(member) {
		if d.Ability.Name == name {
			rows = append(rows, d)
		}
	}
	return rows
}

func (s *usedUpScene) activate(member, id string) {
	s.t.Helper()
	_, err := s.mgr.Activate(context.Background(), &session.ActivateInput{
		Session: s.run, Member: member, DeclarationID: id,
	})
	require.NoError(s.t, err)
}

// shown is the words shown to one member, in order.
func (s *usedUpScene) shown(member string) []string {
	var words []string
	for _, b := range beatsNamed(storyBeats(s.t, s.mgr, s.run, member), encounter.BeatShown) {
		if w, ok := b.Fields["words"].(string); ok {
			words = append(words, w)
		}
	}
	return words
}

// causeOf is the cause the beat that shows these words to the member carries.
func (s *usedUpScene) causeOf(member, words string) string {
	s.t.Helper()
	for _, b := range beatsNamed(storyBeats(s.t, s.mgr, s.run, member), encounter.BeatShown) {
		if w, _ := b.Fields["words"].(string); w == words {
			cause, _ := b.Fields["cause"].(string)
			return cause
		}
	}
	s.t.Fatalf("%s was never shown %q", member, words)
	return ""
}

// held is the authored copies of a site item the sheet holds, by item id.
func held(sheet *character.Data, item string) []*magicitems.Data {
	var out []*magicitems.Data
	for _, row := range heldAuthored(sheet) {
		if row.From.Item == item {
			out = append(out, row)
		}
	}
	return out
}

// offeredLines is the ids of the lines the member is offered at a creature on
// the panel.
func (s *usedUpScene) offeredLines(member, guard string) []string {
	s.t.Helper()
	var ids []string
	for _, d := range s.offered(member) {
		for _, row := range d.SpeakOptions {
			if row.Target == guard {
				ids = append(ids, row.OptionID)
			}
		}
	}
	return ids
}

// mustDraught is a draught as the site's block compiles, for a fixture sheet.
func mustDraught(t *testing.T, id string) magicitems.Data {
	t.Helper()
	description := wornDescription("healing-draught", "Healing draught")
	description.Pools["charges"] = magicitems.Pool{Maximum: 1}
	item, err := magicitems.New(id, description, magicitems.Stamp{Site: "used-up-site", Item: "healing-draught", Version: "v1"})
	require.NoError(t, err)
	return item
}

func timesShown(words []string, want string) int {
	n := 0
	for _, w := range words {
		if w == want {
			n++
		}
	}
	return n
}

// Test 1. Given by the line with nothing worn, the draught's row is offered;
// a cloak the member owns and does not wear is not.
func TestAGivenDraughtIsOfferedFromThePackAndAnUnwornCloakIsNot(t *testing.T) {
	s := newUsedUpScene(t, fighter("alice", 40), fighter("bob", 40))
	s.say("alice", "guard-1", "give-draught")
	s.say("alice", "guard-1", "give-cloak")

	rows := s.activateRows("alice")
	var names []string
	for _, r := range rows {
		names = append(names, r.Ability.Name)
	}
	require.Contains(t, names, draughtRowName, "the draught's row is offered, nothing worn")
	require.Len(t, held(s.stored("alice"), "lieutenants-cloak"), 1, "she owns the cloak")
	require.NotContains(t, names, cloakRowWords, "an unworn cloak grants no row, beside the draught's row")
	require.True(t, s.rowsNamed("alice", draughtRowName)[0].Available)
}

// Test 2. In free roam the use heals, the user alone reads "You use up", and
// the other member, who read a sentence of their own, does not.
func TestUsingADraughtHealsAndTellsTheUserAlone(t *testing.T) {
	s := newUsedUpScene(t, fighter("alice", 40), fighter("bob", 40))
	s.say("alice", "guard-1", "give-draught")
	s.say("bob", "guard-1", "give-draught")
	require.Contains(t, s.shown("alice"), "You receive: Healing draught.")
	s.hurt("alice", "bob")
	before := s.stored("alice").HitPoints
	require.Equal(t, 21, before, "40 less the blow's 19")

	s.activate("alice", s.rowsNamed("alice", draughtRowName)[0].ID)

	require.Equal(t, 32, s.stored("alice").HitPoints, "21 plus the d10 (a 10) plus the draught's 1")
	require.Equal(t, 1, timesShown(s.shown("alice"), "You use up: Healing draught."), "the user is told once")
	require.Equal(t, "site:items:healing-draught", s.causeOf("alice", "You receive: Healing draught."),
		"the receipt names the site's item")
	require.Equal(t, "site:items:healing-draught", s.causeOf("alice", "You use up: Healing draught."),
		"and so does the sentence of its use, not an id on the sheet")
	require.Contains(t, s.shown("bob"), "You receive: Healing draught.", "bob reads what he was shown")
	require.Zero(t, timesShown(s.shown("bob"), "You use up: Healing draught."), "and is not told of alice's")
	require.Len(t, beatsNamed(storyBeats(t, s.mgr, s.run, "bob"), encounter.BeatActivated), 1,
		"bob saw the activation's own act")
}

// Test 3. After the use the sheet no longer lists the draught and Afford no
// longer offers its row.
func TestAUsedUpDraughtIsOffTheSheetAndNotOffered(t *testing.T) {
	s := newUsedUpScene(t, fighter("alice", 40), fighter("bob", 40))
	s.say("alice", "guard-1", "give-draught")
	s.say("alice", "guard-1", "give-cloak")
	require.Len(t, held(s.stored("alice"), "healing-draught"), 1, "the sheet lists the draught before")
	require.Len(t, s.rowsNamed("alice", draughtRowName), 1, "and Afford offers its row")

	s.activate("alice", s.rowsNamed("alice", draughtRowName)[0].ID)

	require.Empty(t, held(s.stored("alice"), "healing-draught"), "the draught is off the sheet")
	require.Len(t, held(s.stored("alice"), "lieutenants-cloak"), 1, "the sheet still lists what it lists: the cloak")
	require.Empty(t, s.rowsNamed("alice", draughtRowName), "its row is no longer offered")
	require.NotEmpty(t, s.offered("alice"), "Afford still offers the rest")
}

// Test 4. In a fight, on the member's turn, the same use works and costs what
// a Second Wind costs: the bonus action. The sparrer's decided blow hurts
// her first.
func TestAFightersDraughtWorksOnTheirTurnAndCostsABonusAction(t *testing.T) {
	alice := fighter("alice", 60)
	require.NoError(t, character.AddItem(alice, mustDraught(t, "draught-1")))
	s := newUsedUpSceneWith(t, session.Driver(), []string{"stance: neutral # sparrers", "stance: hostile # sparrers"}, alice)
	ctx := context.Background()
	turn, err := s.mgr.Turn(ctx, &session.TurnInput{Session: s.run, Member: "alice"})
	require.NoError(t, err)
	require.Equal(t, "alice", turn.Active, "the fight is on and alice is first")
	require.Equal(t, 60, s.stored("alice").HitPoints, "a launch starts her at full health")

	s.dice.mu.Lock()
	s.dice.strike = true
	s.dice.mu.Unlock()
	for round := 0; round < 2; round++ {
		_, err = s.mgr.EndTurn(ctx, &session.EndTurnInput{
			Session: s.run, Member: "alice", DeclarationID: currentEndTurnID(t, s.mgr, s.run, "alice"),
		})
		require.NoError(t, err)
		turn, err = s.mgr.Turn(ctx, &session.TurnInput{Session: s.run, Member: "alice"})
		require.NoError(t, err)
		require.Equal(t, "alice", turn.Active, "it is alice's turn again")
	}
	s.dice.mu.Lock()
	s.dice.strike = false
	s.dice.mu.Unlock()
	hurt := s.stored("alice").HitPoints
	require.Equal(t, 44, hurt, "two critical dagger hits, two d4 (4 each) apiece, off her 60")
	require.NotNil(t, s.stored("alice").ActionEconomy)
	require.Equal(t, 1, s.stored("alice").ActionEconomy.BonusActionsRemaining, "her bonus action is there to spend")

	require.Len(t, held(s.stored("alice"), "healing-draught"), 1, "the sheet lists the draught before the use")
	s.activate("alice", s.rowsNamed("alice", draughtRowName)[0].ID)

	sheet := s.stored("alice")
	require.Equal(t, hurt+11, sheet.HitPoints)
	require.Zero(t, sheet.ActionEconomy.BonusActionsRemaining, "the bonus action is spent, as a Second Wind spends it")
	require.Equal(t, 1, timesShown(s.shown("alice"), "You use up: Healing draught."))
	require.Empty(t, held(sheet, "healing-draught"))
}

// Test 5. Two draughts are two things: one used, the other still owned and
// offered; one sentence.
func TestTwoDraughtsAreTwoThingsAndOneIsUsed(t *testing.T) {
	s := newUsedUpScene(t, fighter("alice", 40), fighter("bob", 40))
	s.say("alice", "guard-1", "give-draught")
	s.useProp("alice", "shelf", "take-draught")
	require.Len(t, held(s.stored("alice"), "healing-draught"), 2, "two draughts are on the sheet")
	rows := s.rowsNamed("alice", draughtRowName)
	require.Len(t, rows, 2, "and two rows are offered")
	require.Equal(t, 2, timesShown(s.shown("alice"), "You receive: Healing draught."))
	s.hurt("alice", "bob")

	s.activate("alice", rows[0].ID)

	left := held(s.stored("alice"), "healing-draught")
	require.Len(t, left, 1, "one draught is still owned")
	still := s.rowsNamed("alice", draughtRowName)
	require.Len(t, still, 1, "and still offered")
	require.Equal(t, left[0].ID, still[0].Ability.Giver.ItemID, "it is the one that was not used")
	require.NotEqual(t, rows[0].Ability.Giver.ItemID, left[0].ID)
	require.Equal(t, 1, timesShown(s.shown("alice"), "You use up: Healing draught."), "exactly one sentence")
}

// Test 6. A tonic's charge refills, so it stays when spent: no sentence, its
// row is unavailable with the rulebook's reason, and a short rest refills it.
func TestATonicThatRefillsStaysWhenSpentAndARestRefillsIt(t *testing.T) {
	s := newUsedUpScene(t, fighter("alice", 40), fighter("bob", 40))
	s.useProp("alice", "tonic-shelf", "take-tonic")
	require.Contains(t, s.shown("alice"), "You receive: Tonic.", "the member was shown the tonic arriving")

	s.activate("alice", s.rowsNamed("alice", tonicRowName)[0].ID)

	require.Len(t, held(s.stored("alice"), "tonic"), 1, "the tonic stays on the sheet")
	require.Zero(t, itemLeft(s.stored("alice"), held(s.stored("alice"), "tonic")[0].ID), "with nothing left in it")
	require.Zero(t, timesShown(s.shown("alice"), "You use up: Tonic."), "no sentence beside the receipt")
	row := s.rowsNamed("alice", tonicRowName)[0]
	require.False(t, row.Available)
	require.NotNil(t, row.Why)
	require.Contains(t, row.Why.Text, "the Tonic has no charges left")

	_, err := s.mgr.Rest(context.Background(), &session.RestInput{
		Session: s.run, Kind: session.RestShort, Resters: []session.Rester{{Member: "alice"}},
	})
	require.NoError(t, err)
	require.Equal(t, 1, itemLeft(s.stored("alice"), held(s.stored("alice"), "tonic")[0].ID), "the short rest refills it")
	require.True(t, s.rowsNamed("alice", tonicRowName)[0].Available)
}

// Test 7. A line that requires the draught is offered while it is owned and
// not once it is used up; another line is still offered.
func TestALineThatRequiresTheDraughtIsNotOfferedOnceItIsUsedUp(t *testing.T) {
	s := newUsedUpScene(t, fighter("alice", 40), fighter("bob", 40))
	require.Contains(t, s.offeredLines("alice", "guard-1"), "greet", "the reader holds a line before she has a draught")
	require.NotContains(t, s.offeredLines("alice", "guard-1"), "show-draught", "not offered before she has one")
	s.say("alice", "guard-1", "give-draught")
	require.Contains(t, s.offeredLines("alice", "guard-1"), "show-draught", "offered while she owns it")

	s.activate("alice", s.rowsNamed("alice", draughtRowName)[0].ID)

	lines := s.offeredLines("alice", "guard-1")
	require.Contains(t, lines, "greet", "a line that asks nothing is still offered")
	require.NotContains(t, lines, "show-draught", "the line that asked for the draught is not")
}

// Test 8. Between runs: a draught not used in run one is on the sheet in run
// two and used there; another character's, used in run one, is not there.
func TestADraughtIsKeptBetweenRunsAndAUsedOneIsNot(t *testing.T) {
	s := newUsedUpScene(t, fighter("alice", 40), fighter("bob", 40))
	s.say("alice", "guard-1", "give-draught")
	s.say("bob", "guard-1", "give-draught")
	s.hurt("bob", "alice")
	s.hurt("alice", "bob")
	require.Len(t, held(s.stored("bob"), "healing-draught"), 1, "bob holds his before the use")
	s.activate("bob", s.rowsNamed("bob", draughtRowName)[0].ID)
	require.Empty(t, held(s.stored("bob"), "healing-draught"), "bob used his")

	s.secondRun("alice", "bob")

	require.Len(t, held(s.stored("alice"), "healing-draught"), 1, "alice's came into the second run")
	require.Len(t, s.rowsNamed("alice", draughtRowName), 1, "and is offered there")
	require.Empty(t, held(s.stored("bob"), "healing-draught"), "bob's is not there")
	require.Empty(t, s.rowsNamed("bob", draughtRowName), "and is not offered")
	hurt := s.stored("alice").HitPoints
	s.hurt("alice", "bob")
	require.Less(t, s.stored("alice").HitPoints, hurt, "she is hurt again in the second run")
	before := s.stored("alice").HitPoints
	s.activate("alice", s.rowsNamed("alice", draughtRowName)[0].ID)
	require.Equal(t, before+11, s.stored("alice").HitPoints, "alice uses it in the second run")
	require.Equal(t, 1, timesShown(s.shown("alice"), "You use up: Healing draught."))
	require.Empty(t, held(s.stored("alice"), "healing-draught"))
}
