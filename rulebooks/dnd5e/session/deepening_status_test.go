// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// deepening_status_test.go: A DEEPENING STATUS GIVEN AGAIN (rpg-project#2000).
// Exhaustion is the rulebook's status whose Again is Deepen: a second giving
// adds no copy, and raises the held copy's level by one, up to 6. Two cooks
// in the kitchen each have a line giving alice exhaustion; every sheet is on
// statuses. The level is the rules' (resolution's Deepened answer). The
// session writes the sheet it answered, and tells the giving at the held
// copy's address. Each giving of a deepening status is its own occurrence,
// so the same cook giving it again deepens it too.

// exhaustionID is the rulebook's exhaustion, by its id.
const exhaustionID = "exhaustion"

// exhaustionRun is the kitchen with two cooks, "cook" and "other-cook",
// whose line "hold" gives its speaker the rulebook's exhaustion.
func exhaustionRun(t *testing.T) keptRun {
	t.Helper()
	s := launchKeptRunWith(t, session.Pass{}, heldStatus, "speaker", 0, func(sc *scene) {
		sc.Monsters[0].Options[0].Grants[0].Consequence.ApplyStatus.ID = exhaustionID
		other := sc.Monsters[0]
		other.ID, other.MemberID, other.At = "other-cook", "other-cook", spatial.Position{X: 2}
		sc.Monsters = append(sc.Monsters, other)
	})
	for _, id := range []string{"alice", "bob", "carol"} {
		sheet, err := s.characters.GetCharacter(context.Background(), id)
		require.NoError(t, err)
		toStatuses(sheet)
		require.NoError(t, s.characters.SaveCharacter(context.Background(), sheet))
	}
	require.NoError(t, npcsToStatuses(s.sessions))
	return s
}

// exhaustionHeld is who's stored copies of exhaustion: their links and the
// level each holds.
func exhaustionHeld(t *testing.T, s keptRun, who string) (links []string, levels []int) {
	t.Helper()
	sheet, err := s.characters.GetCharacter(context.Background(), who)
	require.NoError(t, err)
	for _, held := range sheet.Statuses {
		if held.ID == exhaustionID {
			links = append(links, held.Link)
			levels = append(levels, held.Have[status.ExhaustionLevel])
		}
	}
	return links, levels
}

// exhaustionTold is the links of the exhaustion givings told to reader, in
// the order told.
func exhaustionTold(t *testing.T, s keptRun, reader string) []string {
	t.Helper()
	var links []string
	for _, beat := range beatsNamed(storyBeats(t, s.mgr, "sess", reader), encounter.BeatActivationResult) {
		var payload struct {
			Result struct{ Name, Kind, Link string }
		}
		beat.decode(t, &payload)
		if payload.Result.Name == "Exhaustion" && payload.Result.Kind == string(encounter.ResultStatusGiven) {
			links = append(links, payload.Result.Link)
		}
	}
	return links
}

// Catches a deepened answer skipped as not given, which leaves the level
// the rules computed unwritten: two cooks each give alice exhaustion, and
// her one copy reads level 2. Both givings are told, each at the held
// copy's address (the first giving's link), never rebuilt from the second
// giving's own id.
func TestASiteGivesExhaustionTwiceAndTheSheetReadsTwo(t *testing.T) {
	s := exhaustionRun(t)
	require.NoError(t, s.speakTo("cook"))
	_, levels := exhaustionHeld(t, s, "alice")
	require.Equal(t, []int{1}, levels, "control: the first giving holds it at level 1")

	require.NoError(t, s.speakTo("other-cook"))

	links, levels := exhaustionHeld(t, s, "alice")
	require.Equal(t, []int{2}, levels, "one copy, deepened to 2")
	require.Equal(t, []string{links[0], links[0]}, exhaustionTold(t, s, "alice"),
		"both givings are told, at the held copy's address")
}

// Catches the per-giver id: the same cook giving exhaustion again is a new
// giving of a deepening status, not a repeat of the first, so it deepens.
func TestTheSameGiverGivesExhaustionAgain(t *testing.T) {
	s := exhaustionRun(t)
	require.NoError(t, s.speak())
	require.NoError(t, s.speak())

	links, levels := exhaustionHeld(t, s, "alice")
	require.Equal(t, []int{2}, levels, "the same giver's second dose deepens it")
	require.Equal(t, []string{links[0], links[0]}, exhaustionTold(t, s, "alice"))
}

// Catches the level lost across a save: every verb loads the session and
// saves it, so five givings cross five saves and loads, and read 5. Two
// more are at the top: level 6, and a giving there changes nothing.
func TestExhaustionSurvivesASaveAndLoadOfTheSession(t *testing.T) {
	s := exhaustionRun(t)
	for range 5 {
		require.NoError(t, s.speak())
	}
	_, levels := exhaustionHeld(t, s, "alice")
	require.Equal(t, []int{5}, levels)

	for range 2 {
		require.NoError(t, s.speak())
	}
	_, levels = exhaustionHeld(t, s, "alice")
	require.Equal(t, []int{status.ExhaustionMaxLevel}, levels, "it stops at its top")
}

// WHAT IS TRUE TODAY, not what is wanted: the line is said at the revision
// the menu was read at, and said again at that same revision. A plain line
// does not move what the cook has noted about alice, so the second is not
// refused as stale, and the session cannot tell a client's retry from a
// repeat (no id formed inside the session can). Each giving of a deepening
// status is its own occurrence, so it deepens again: level 2.
// rpg-project#2047, an idempotency key on every mutating command, is what
// flips this to one dose.
func TestALineRepeatedAtTheSameRevisionDeepensAgain(t *testing.T) {
	s := exhaustionRun(t)
	ctx := context.Background()
	revision, err := offeredRevision(ctx, s.mgr, "sess", "alice", "cook", "", "hold")
	require.NoError(t, err)
	in := func() *session.SpeakInput {
		return &session.SpeakInput{Session: "sess", Member: "alice", Target: "cook", OptionID: "hold", Revision: revision}
	}
	_, err = s.mgr.Speak(ctx, in())
	require.NoError(t, err)

	_, err = s.mgr.Speak(ctx, in())
	require.NoError(t, err, "the revision did not move: the line is said again")

	_, levels := exhaustionHeld(t, s, "alice")
	require.Equal(t, []int{2}, levels, "two doses (rpg-project#2047)")
}

// Catches a deepened answer arming the giving's own rounds. The line gives
// exhaustion for ten rounds. The first giving arms its count under the held
// copy's link. The second deepens that copy and holds nothing of its own,
// so it arms none: a count under its id would name a status nothing holds.
func TestADeepenedGivingArmsNoRoundsOfItsOwn(t *testing.T) {
	s := launchKeptRunWith(t, session.Pass{}, heldStatus, "speaker", 10, func(sc *scene) {
		sc.Monsters[0].Options[0].Grants[0].Consequence.ApplyStatus.ID = exhaustionID
	})
	require.NoError(t, s.speak())
	require.NoError(t, s.speak())

	links, levels := exhaustionHeld(t, s, "alice")
	require.Equal(t, []int{2}, levels, "control: it deepened")
	last := s.encounters.lapses[len(s.encounters.lapses)-1]
	var armed []string
	for _, lapse := range last {
		if lapse.Status == exhaustionID {
			armed = append(armed, lapse.Application)
		}
	}
	require.Equal(t, links, armed, "one count, the first giving's, under the held copy's link")
}

// Catches the thing's ahead-check refusing a giving because the status is
// held (S4, refuseSecondGivingAhead): the tonic gives exhaustion. alice
// drinks one, takes a second tonic, and drinks that too. The second use
// is not refused for her holding exhaustion, and her one copy reads 2.
func TestAThingGivingExhaustionIsNotRefusedAhead(t *testing.T) {
	s := launchWorldScene(t, []string{
		"give: { status: bulls-strength, until: { rounds: 10 } }", "give: { status: exhaustion }",
	}, fighter("alice", 40), fighter("bob", 40))
	const row = "Exhaustion · Bull's tonic"
	s.givenBy("alice", "give-tonic")
	s.activate("alice", s.rowsNamed("alice", row)[0].ID)
	s.givenBy("alice", "give-second-tonic")

	rows := s.rowsNamed("alice", row)
	require.Len(t, rows, 1, "the second tonic is offered")
	s.activate("alice", rows[0].ID)

	var levels []int
	for _, held := range s.stored("alice").Statuses {
		if held.ID == exhaustionID {
			levels = append(levels, held.Have[status.ExhaustionLevel])
		}
	}
	require.Equal(t, []int{2}, levels, "one copy, deepened by the second use")
}

// Catches a giving that changed nothing told as a dose: at level 6 a
// seventh giving leaves exhaustion where it is (the rules' report is
// Unchanged). With no level on the beat (G5), a told giving would read to
// the table as a real dose, so it is not told: six givings, six told, to
// alice and to bob alike.
func TestAGivingAtTheTopChangesNothingAndIsNotTold(t *testing.T) {
	s := exhaustionRun(t)
	for range status.ExhaustionMaxLevel + 1 {
		require.NoError(t, s.speak())
	}
	_, levels := exhaustionHeld(t, s, "alice")
	require.Equal(t, []int{status.ExhaustionMaxLevel}, levels)
	for _, reader := range []string{"alice", "bob"} {
		require.Len(t, exhaustionTold(t, s, reader), status.ExhaustionMaxLevel, reader)
	}
}
