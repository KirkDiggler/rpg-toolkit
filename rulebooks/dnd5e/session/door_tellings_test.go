// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// door_tellings_test.go: WHAT A DOOR'S SHEETS DID IS TOLD THROUGH THE DOOR
// (the interim review of rpg-toolkit#3211). Each door that rests or lets a
// member go tells what a held status's step gave and what a sheet refused:
//
//   - a rester is told the exhaustion a status the Rest door's short rest
//     ends gives as it ends;
//   - a step a sheet refuses (a grant heard with no turn to bank into) is
//     shown to its holder alone, `<name> <step>: <why>`, at every door that
//     can refuse: the Rest door, Launch's and Join's first rest, and a
//     departure.
//
// No rulebook status grants at a rest or a departure (frenzied grants at a
// turn start only), so the refusing status is joined to the rulebook in the
// rules' own shape ([session.WithRuleShapesForTest]); the door, resolution
// and the sheet that refuses are the real ones.

// grantStep is a status step granting one bonus melee attack.
const grantStep = `{"name":"steels","on":[%q],"do":[{"kind":"grant","capacity":{"bonus_melee_attack":1}}]}`

// refusingShapes are three statuses whose step grants where no turn is: at
// a short rest, at a long rest, and as the run ends (a departure).
func refusingShapes() map[string]json.RawMessage {
	shape := func(title, extra, on string) json.RawMessage {
		return json.RawMessage(`{"title":"` + title + `","again":"replace",` + extra +
			`"effects":[` + strings.Replace(grantStep, "%q", `"`+on+`"`, 1) + `]}`)
	}
	return map[string]json.RawMessage{
		"steeled-at-rest": shape("Steeled at rest", "", "short_rest"),
		"steeled-at-dawn": shape("Steeled at dawn", "", "long_rest"),
		"steeled-parting": shape("Steeled parting", `"ends":[{"on":["run_end"],"why":"run_ended"}],`, "ends"),
	}
}

// hallTable is a launched hall with no hostile in it, its sheets and the
// acts it told.
type hallTable struct {
	mgr        *session.Manager
	characters *fakeCharacters
	stream     *fakeStream
}

// newHallTable seats party in an open hall; every other sheet is stored
// only, for a Join.
func newHallTable(t *testing.T, party []string, sheets ...*character.Data) *hallTable {
	t.Helper()
	h := &hallTable{characters: newFakeCharacters(sheets...), stream: &fakeStream{}}
	mgr, err := newTestManager(&session.Config{Record: session.DiscardRecord{}, Acts: session.Told(h.stream),
		Seats: newFakeSeats(), CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{},
		Dice: testDice{}, TurnDriver: session.Pass{},
		Sessions: newFakeSessions(), Encounters: newFakeEncounters(), Characters: h.characters,
	})
	require.NoError(t, err)
	h.mgr = mgr
	seats := make([]sceneSeat, 0, len(party))
	for i, id := range party {
		seats = append(seats, seatAt(id, 1+i, 1))
	}
	launchScene(t, mgr, scene{
		Field: encounter.FieldInput{Canvas: pointyCanvas(), Regions: []encounter.RegionInput{rectRegion("hall", 0, 0, 8, 8)}},
		Party: seats,
	})
	return h
}

// shownTo is every ShowAct's words published to recipient, in order.
func (h *hallTable) shownTo(recipient string) []string {
	var words []string
	for _, act := range h.stream.published {
		if show, ok := act.Body.(session.ShowAct); ok && act.Recipient == recipient {
			words = append(words, show.Words)
		}
	}
	return words
}

// holding is a sheet holding the status id, as stored.
func holding(sheet *character.Data, id string) *character.Data {
	sheet.Statuses = append(sheet.Statuses, status.Data{ID: id})
	return sheet
}

// requireRefusalShownToAliceAlone: alice is shown one refusal, named by the
// held copy's title, with its step and the sheet's words; bob is shown none.
func requireRefusalShownToAliceAlone(t *testing.T, h *hallTable, title string) {
	t.Helper()
	shown := h.shownTo("alice")
	require.Len(t, shown, 1, "the refusal is shown to its holder, once")
	require.True(t, strings.HasPrefix(shown[0], title+" "), "named by the held copy's title: %q", shown[0])
	require.Contains(t, shown[0], ": ", "with the sheet's words: %q", shown[0])
	require.Empty(t, h.shownTo("bob"), "the holder alone is shown it")
}

func TestTheRestDoorShowsARefusedStepToItsHolderAlone(t *testing.T) {
	session.WithRuleShapesForTest(t, refusingShapes())
	h := newHallTable(t, []string{"alice", "bob"}, holding(armedFighter("alice"), "steeled-at-rest"), armedFighter("bob"))
	h.stream.published = nil

	_, err := h.mgr.Rest(context.Background(), &session.RestInput{
		Session: "sess", Kind: session.RestShort, Resters: []session.Rester{{Member: "alice"}, {Member: "bob"}},
	})
	require.NoError(t, err)
	requireRefusalShownToAliceAlone(t, h, "Steeled at rest")
}

func TestALaunchsFirstRestShowsARefusedStepToItsHolderAlone(t *testing.T) {
	session.WithRuleShapesForTest(t, refusingShapes())
	h := newHallTable(t, []string{"alice", "bob"}, holding(armedFighter("alice"), "steeled-at-dawn"), armedFighter("bob"))
	requireRefusalShownToAliceAlone(t, h, "Steeled at dawn")
}

func TestAJoinsFirstRestShowsARefusedStepToItsHolderAlone(t *testing.T) {
	session.WithRuleShapesForTest(t, refusingShapes())
	h := newHallTable(t, []string{"bob"}, holding(armedFighter("alice"), "steeled-at-dawn"), armedFighter("bob"))
	h.stream.published = nil

	_, err := h.mgr.Join(context.Background(), &session.JoinInput{Session: "sess", Member: "alice", Position: spatial.Position{X: 3, Y: 1}})
	require.NoError(t, err)
	requireRefusalShownToAliceAlone(t, h, "Steeled at dawn")
}

func TestADepartureShowsARefusedStepToItsHolderAlone(t *testing.T) {
	session.WithRuleShapesForTest(t, refusingShapes())
	h := newHallTable(t, []string{"alice", "bob"}, holding(armedFighter("alice"), "steeled-parting"), armedFighter("bob"))
	h.stream.published = nil

	_, err := h.mgr.Exit(context.Background(), &session.ExitInput{Session: "sess", Member: "alice", At: time.Unix(1_800_000_000, 0)})
	require.NoError(t, err)
	requireRefusalShownToAliceAlone(t, h, "Steeled parting")
}

// TestWhatTheRestDoorsEndingsGiveIsToldToTheRester: a status the short rest
// ends gives its holder exhaustion as it ends; the Rest door tells that
// giving to her. The frenzied rows of rpg-toolkit#3229 cannot reach this
// door: Frenzy is a bonus action, offered only on a turn, Rest refuses a
// rester in a fight, and a fight's end ends the rage (with its exhaustion)
// before any Rest. So the ending is joined in the rules' own shape, as
// resolution's own told-givings fixture writes it.
func TestWhatTheRestDoorsEndingsGiveIsToldToTheRester(t *testing.T) {
	session.WithRuleShapesForTest(t, map[string]json.RawMessage{"wearyrest": json.RawMessage(
		`{"title":"Weary rest","again":"replace","ends":[{"on":["short_rest"],"why":"rested"}],` +
			`"effects":[{"on":["ends"],"do":[{"kind":"apply","status":"exhaustion","to":"holder"}]}]}`)})
	h := newHallTable(t, []string{"alice", "bob"}, holding(armedFighter("alice"), "wearyrest"), armedFighter("bob"))
	h.stream.published = nil

	_, err := h.mgr.Rest(context.Background(), &session.RestInput{
		Session: "sess", Kind: session.RestShort, Resters: []session.Rester{{Member: "alice"}},
	})
	require.NoError(t, err)

	_, exhausted := status.Find(h.characters.byID["alice"].Statuses, string(refs.Statuses.Exhaustion().ID))
	require.True(t, exhausted, "precondition: the rest's ending gave her exhaustion")
	exhaustion := status.RefOf(string(refs.Statuses.Exhaustion().ID)).String()
	n := 0
	for _, act := range h.stream.published {
		body, ok := act.Body.(session.ActivateAct)
		if !ok || act.Recipient != "alice" {
			continue
		}
		for _, result := range body.Results {
			if result.Kind == string(encounter.ResultStatusGiven) && result.Ref == exhaustion {
				n++
			}
		}
	}
	require.Equal(t, 1, n, "the exhaustion the rest gave is told to her, once")
}

// TestAGivingTheRulesRefuseIsRefusedByNameAtTheDoor: a status a held
// status's step gives that its holder cannot hold (Unarmored Movement reads
// a monk level a fighter does not have) is refused by the rules as given,
// before anything changes (resolution.ErrGivingRefused,
// rpg-project#2072). The door answers ErrGivingRefused, a refusal of the
// rules: never "character data could not be loaded" (the sheet is fine),
// never stale, never an error a host cannot name.
func TestAGivingTheRulesRefuseIsRefusedByNameAtTheDoor(t *testing.T) {
	session.WithRuleShapesForTest(t, map[string]json.RawMessage{
		"fleet-at-rest": json.RawMessage(`{"title":"Fleet at rest","again":"replace","effects":[` +
			`{"name":"fleet","on":["short_rest"],"do":[{"kind":"apply","status":"unarmored_movement","to":"holder"}]}]}`),
	})
	h := newHallTable(t, []string{"alice", "bob"}, holding(armedFighter("alice"), "fleet-at-rest"), armedFighter("bob"))
	before := *h.characters.byID["alice"]

	_, err := h.mgr.Rest(context.Background(), &session.RestInput{
		Session: "sess", Kind: session.RestShort, Resters: []session.Rester{{Member: "alice"}, {Member: "bob"}},
	})

	require.ErrorIs(t, err, session.ErrGivingRefused)
	require.NotErrorIs(t, err, session.ErrBadCharacter, "the sheet is fine; the rules refused the giving")
	require.NotErrorIs(t, err, session.ErrStaleDeclaration)
	require.ErrorContains(t, err, "monk_level", "the account names what the holder lacks")
	require.Equal(t, before.Statuses, h.characters.byID["alice"].Statuses, "nothing was given")
}

// Catches the claim that a refused giving writes nothing, at the one door
// where that is not so: Launch saves the party's rested sheets and seats
// before it places the board (launch.go step 3), so a giving refused by the
// turn a launch's fight begins comes back as ErrGivingRefused AND
// ErrSaveFailed, its report naming what landed. The giving itself was not
// written, the run was not saved, and launching again answers the same.
func TestALaunchWhoseFirstTurnGivesWhatCannotBeHeldReportsWhatItWrote(t *testing.T) {
	session.WithRuleShapesForTest(t, map[string]json.RawMessage{
		"fleet-at-start": json.RawMessage(`{"title":"Fleet at start","again":"replace","effects":[` +
			`{"name":"fleet","on":["turn_start"],"do":[{"kind":"apply","status":"unarmored_movement","to":"holder"}]}]}`),
	})
	characters := newFakeCharacters(holding(armedFighter("alice"), "fleet-at-start"))
	sessions := newFakeSessions()
	mgr, err := newTestManager(&session.Config{Record: session.DiscardRecord{}, Acts: session.Told(&fakeStream{}),
		Seats: newFakeSeats(), CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{},
		Dice: testDice{}, TurnDriver: session.Pass{},
		Sessions: sessions, Encounters: newFakeEncounters(), Characters: characters,
	})
	require.NoError(t, err)
	in := sceneInput(scene{
		Field: encounter.FieldInput{Canvas: pointyCanvas(), Regions: []encounter.RegionInput{rectRegion("hall", 0, 0, 8, 8)}},
		Party: []sceneSeat{seatAt("alice", 1, 1)},
		Monsters: []dungeonspec.MonsterPlacement{
			monsterAt("skeleton", refs.Monsters.Skeleton().String(), 2, 1),
		},
	})

	for _, try := range []string{"first", "again"} {
		_, err = hostLaunch(mgr, context.Background(), in)
		require.ErrorIs(t, err, session.ErrGivingRefused, "%s: the rules refuse the giving", try)
		require.ErrorIs(t, err, session.ErrSaveFailed, "%s: and the launch had written before it", try)
		var saveErr *session.SaveError
		require.ErrorAs(t, err, &saveErr)
		require.ElementsMatch(t, []string{"character:alice", "seat:alice"}, saveErr.Report.Written,
			"%s: the report names the rested sheet and the seat", try)
		require.Empty(t, saveErr.Report.Failed, "%s: nothing failed to write", try)
		_, given := status.Find(characters.byID["alice"].Statuses, "unarmored_movement")
		require.False(t, given, "%s: the giving was not written", try)
		_, getErr := sessions.GetSession(context.Background(), in.Session)
		require.ErrorIs(t, getErr, session.ErrNotFound, "%s: no run was saved", try)
	}
}
