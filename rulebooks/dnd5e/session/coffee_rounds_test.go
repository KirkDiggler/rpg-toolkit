// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

const (
	afterCoffee = "      - ends_after_given: { status: coffee, rounds: 4 }\n"
	halfCoffee  = "      - rounds_halve_when_given: coffee\n"
	coffeeName  = "Coffee"
	restEnds    = "      - ends_on: rest\n"
)

// Put the drinks in the small tonic gatehouse through its authored YAML, not
// into a sheet or onto an encounter timer. Both seats start beside the guard.
func newCoffeeRounds(t *testing.T, maintenance string, rounds int, edits ...string) *statusScene {
	t.Helper()
	return launchCoffeeRounds(t, maintenance, rounds, edits...)
}

// launchCoffeeRounds is [newCoffeeRounds], with statuses live
// ([session.Config.StatusesLive]) as every status scene is.
func launchCoffeeRounds(t *testing.T, maintenance string, rounds int, edits ...string) *statusScene {
	t.Helper()
	return hostCoffeeRounds(t, true, maintenance, rounds, edits...)
}

// newCoffeeRoundsOnConditions is [newCoffeeRounds] with statuses not live,
// for a test not yet live (a finding awaiting its ruling).
func newCoffeeRoundsOnConditions(t *testing.T, maintenance string, rounds int, edits ...string) *statusScene {
	t.Helper()
	return hostCoffeeRounds(t, false, maintenance, rounds, edits...)
}

// hostCoffeeRounds is the coffee site with statuses live or not.
func hostCoffeeRounds(t *testing.T, live bool, maintenance string, rounds int, edits ...string) *statusScene {
	t.Helper()
	const statuses = `statuses:
  coffee:
    name: Coffee
    maintenance: [{ ends_on: rest }]
    again: refused
  drunk:
    name: Drunk
    changes: [{ disadvantage: saves }]
    maintenance:
`
	drunkGrant := "{ status: drunk, to: speaker }"
	if rounds > 0 {
		drunkGrant = fmt.Sprintf("{ status: drunk, to: speaker, until: { rounds: %d } }", rounds)
	}
	const lines = `  the-remedies:
    lines:
      - id: drink-ale
        say: May I have the ale?
        success:
          - say: Here is your ale.
            apply_status: `
	const cup = `      - id: drink-coffee
        say: May I have coffee?
        success:
          - say: Here is your coffee.
            apply_status: { status: coffee, to: speaker, until: { rounds: 1 } }
`
	return hostStatusScene(t, live, session.Pass{}, append([]string{
		"statuses:\n", statuses + maintenance + "    again: refused\n",
		"  the-remedies:\n    lines:\n", lines + drunkGrant + "\n" + cup,
	}, edits...), fighter("alice", 40), fighter("bob", 40))
}

func requireCoffeeBeforeEnding(t *testing.T, s *statusScene) {
	t.Helper()
	require.Equal(t, 1, s.holds("alice", drunkName), "Drunk is still held when coffee is given")
	require.Equal(t, 1, s.holds("alice", coffeeName), "coffee is a held mark just after the cup")
	for _, reader := range []string{"alice", "bob"} {
		require.Equal(t, []given{{Holder: "alice", Name: drunkName}, {Holder: "alice", Name: coffeeName}}, s.toldGiven(reader), reader)
		require.Empty(t, s.lifted(reader, "alice", drunkName), reader)
	}
}

// checkDrunkEnding is Drunk gone from alice, every reader told it ended once
// with the word she is read through, and on the statuses path the count the
// ending names is the one that lapsed. An ending by a giving is pinned by the
// story rows ([coffeeRows]): the giving's row stands before the ending's.
func checkDrunkEnding(t *testing.T, s *statusScene, e ending) {
	t.Helper()
	assert.Zero(t, s.holds("alice", drunkName), "Drunk should be gone at round %d", s.encs.byID[s.run].Clock.HighWater)
	reason := e.reason(t, s.mgr, s.run, "alice")
	e.requireCount(t, s.mgr, s.encs, s.run, "alice", "drunk")
	for _, reader := range []string{"alice", "bob"} {
		var reasons []string
		for _, lift := range s.lifted(reader, "alice", drunkName) {
			reasons = append(reasons, lift.Reason)
		}
		assert.Equal(t, []string{reason}, reasons, "%s reads one Drunk ending", reader)
	}
}

func TestCoffeeRoundsR1ArmsFourRoundsAfterTheCup(t *testing.T) {
	s := newCoffeeRounds(t, afterCoffee, 0)
	start := s.encs.byID[s.run].Clock.HighWater
	s.say("alice", "guard-1", "drink-ale")
	require.Equal(t, 1, s.holds("alice", drunkName))
	for range 2 {
		s.wait("alice")
	}
	s.say("alice", "guard-1", "drink-coffee")
	require.Equal(t, start+2, s.encs.byID[s.run].Clock.HighWater, "a free line at round 2")
	requireCoffeeBeforeEnding(t, s)
	for range 3 {
		s.wait("alice")
		require.Equal(t, 1, s.holds("alice", drunkName), "still held before round 6")
	}
	s.wait("alice")
	require.Equal(t, start+6, s.encs.byID[s.run].Clock.HighWater)
	checkDrunkEnding(t, s, endsAfterCoffee)
	coffeeRows(t, s, drunkGiven, coffeeGiven, endedRow(t, s, coffeeName, endsRoundsPassed), endedRow(t, s, drunkName, endsAfterCoffee))
}

func TestCoffeeRoundsR2HalvesSevenRemainingRounds(t *testing.T) {
	s := newCoffeeRounds(t, restEnds+halfCoffee, 10)
	start := s.encs.byID[s.run].Clock.HighWater
	s.say("alice", "guard-1", "drink-ale")
	for range 3 {
		s.wait("alice")
	}
	s.say("alice", "guard-1", "drink-coffee")
	require.Equal(t, start+3, s.encs.byID[s.run].Clock.HighWater, "seven rounds left before scaling")
	requireCoffeeBeforeEnding(t, s)
	for range 2 {
		s.wait("alice")
		require.Equal(t, 1, s.holds("alice", drunkName), "still held before rounded-down half lapses")
	}
	s.wait("alice")
	require.Equal(t, start+6, s.encs.byID[s.run].Clock.HighWater)
	checkDrunkEnding(t, s, endsRoundsPassed)
	// Also play the original deadline: on the pins it ends here, which
	// distinguishes the scale being lost from the giving's timer being lost.
	for range 4 {
		s.wait("alice")
	}
	checkDrunkEnding(t, s, endsRoundsPassed)
	coffeeRows(t, s, drunkGiven, coffeeGiven, endedRow(t, s, coffeeName, endsRoundsPassed), endedRow(t, s, drunkName, endsRoundsPassed))
}

// coffeeRows reads the two player stories, not a shared-view copy of an act.
func coffeeRows(t *testing.T, s *statusScene, want ...string) {
	t.Helper()
	for _, reader := range []string{"alice", "bob"} {
		var rows []string
		for _, b := range beatsNamed(storyBeats(t, s.mgr, s.run, reader), encounter.BeatActivationResult) {
			r, _ := b.Fields["result"].(map[string]any)
			name, _ := r["name"].(string)
			if name != drunkName && name != coffeeName {
				continue
			}
			switch r["kind"] {
			case string(encounter.ResultConditionApplied):
				row := name + " given"
				if r["detail"] == "starts over" {
					row += " (starts over)"
				}
				rows = append(rows, row)
			case string(encounter.ResultConditionRemoved):
				rows = append(rows, fmt.Sprintf("%s ended (%s)", name, r["reason"]))
			}
		}
		assert.Equal(t, want, rows, "%s's own story", reader)
	}
}

const (
	drunkGiven  = "Drunk given"
	coffeeGiven = "Coffee given"
)

// endedRow is the story row of name ending on alice, told with the word
// she is read through ([ending.reason]).
func endedRow(t *testing.T, s *statusScene, name string, e ending) string {
	t.Helper()
	return fmt.Sprintf("%s ended (%s)", name, e.reason(t, s.mgr, s.run, "alice"))
}

func TestCoffeeRoundsControls(t *testing.T) {
	t.Run("no_coffee_no_named_count", func(t *testing.T) {
		s := newCoffeeRounds(t, afterCoffee, 0)
		s.givenBy("alice", "drink-ale")
		for range 6 {
			s.wait("alice")
		}
		require.Equal(t, 1, s.holds("alice", drunkName))
		coffeeRows(t, s, drunkGiven)
	})
	t.Run("halve_an_unarmed_count_does_nothing", func(t *testing.T) {
		s := newCoffeeRounds(t, restEnds+halfCoffee, 0)
		s.givenBy("alice", "drink-ale", "drink-coffee")
		for range 6 {
			s.wait("alice")
		}
		require.Equal(t, 1, s.holds("alice", drunkName))
		coffeeRows(t, s, drunkGiven, coffeeGiven, endedRow(t, s, coffeeName, endsRoundsPassed))
	})
	t.Run("ends_when_given_is_still_immediate", func(t *testing.T) {
		s := newCoffeeRounds(t, "      - ends_when_given: coffee\n", 0)
		s.givenBy("alice", "drink-ale", "drink-coffee")
		checkDrunkEnding(t, s, endsGivenCoffee)
		coffeeRows(t, s, drunkGiven, coffeeGiven, endedRow(t, s, drunkName, endsGivenCoffee))
	})
}

// r0: give Drunk for 10; cup 1 leaves 5. r1: mark expires, leaving 4
// for Drunk; cup 2 leaves 2. r2: still Drunk. r3: the scaled count lapses.
func TestCoffeeRoundsTwoFreshCupsScaleTheRemainingCount(t *testing.T) {
	s := newCoffeeRounds(t, restEnds+halfCoffee, 10)
	s.givenBy("alice", "drink-ale", "drink-coffee")
	assertDrunkDeadline(t, s, 5)
	s.wait("alice")
	require.Zero(t, s.holds("alice", coffeeName), "the mark has expired, so the next cup is fresh")
	s.givenBy("alice", "drink-coffee")
	assertDrunkDeadline(t, s, 3)
	s.wait("alice")
	require.Equal(t, 1, s.holds("alice", drunkName))
	s.wait("alice")
	checkDrunkEnding(t, s, endsRoundsPassed)
	coffeeRows(t, s, drunkGiven, coffeeGiven, endedRow(t, s, coffeeName, endsRoundsPassed), coffeeGiven, endedRow(t, s, coffeeName, endsRoundsPassed), endedRow(t, s, drunkName, endsRoundsPassed))
}

// Today's rule, before call 103: the same-round ignored cup publishes no giving.
func TestCoffeeRoundsTodaysIgnoredCupInTheSameRoundHalvesOnlyOnce(t *testing.T) {
	s := newCoffeeRounds(t, restEnds+halfCoffee, 10)
	s.givenBy("alice", "drink-ale")
	for range 2 {
		s.wait("alice")
	}
	s.givenBy("alice", "drink-coffee", "drink-coffee")
	require.EqualValues(t, 2, s.encs.byID[s.run].Clock.HighWater, "two free cups at the same high-water")
	assertDrunkDeadline(t, s, 6) // 8 → 4 once, not 8 → 4 → 2.
	for range 3 {
		s.wait("alice")
		require.Equal(t, 1, s.holds("alice", drunkName))
	}
	s.wait("alice")
	checkDrunkEnding(t, s, endsRoundsPassed)
	coffeeRows(t, s, drunkGiven, coffeeGiven, endedRow(t, s, coffeeName, endsRoundsPassed), endedRow(t, s, drunkName, endsRoundsPassed))
}

func assertDrunkDeadline(t *testing.T, s *statusScene, want uint64) {
	t.Helper()
	var rounds []uint64
	for _, lapse := range s.encs.byID[s.run].Lapses {
		if lapse.Status == "drunk" && lapse.Count == ownCountName(t, s.mgr, s.run, string(lapse.Member)) {
			rounds = append(rounds, lapse.At)
		}
	}
	assert.Equal(t, []uint64{want}, rounds, "saved deadline of the giving's own count")
}

func TestCoffeeRoundsWithOneLeftEndsInTheCupVerb(t *testing.T) {
	s := newCoffeeRounds(t, restEnds+halfCoffee, 1)
	s.givenBy("alice", "drink-ale")
	require.Equal(t, 1, s.holds("alice", drunkName))
	s.givenBy("alice", "drink-coffee")
	require.Zero(t, s.encs.byID[s.run].Clock.HighWater, "no clock advance hid the same-verb lapse")
	require.Equal(t, 1, s.holds("alice", coffeeName), "the cup still lands")
	checkDrunkEnding(t, s, endsHalvedByCoffee)
	coffeeRows(t, s, drunkGiven, coffeeGiven, endedRow(t, s, drunkName, endsHalvedByCoffee))
	s.wait("alice")
	coffeeRows(t, s, drunkGiven, coffeeGiven, endedRow(t, s, drunkName, endsHalvedByCoffee), endedRow(t, s, coffeeName, endsRoundsPassed))
}

func TestCoffeeRoundsImmediateScaleAndNamedCountOnTheSameCup(t *testing.T) {
	// Write scaling before arming. A same-verb lapse can remove the origin
	// before the next change is applied, so the landing must read it first.
	s := newCoffeeRounds(t, halfCoffee+afterCoffee, 1)
	s.givenBy("alice", "drink-ale", "drink-coffee")
	checkDrunkEnding(t, s, endsHalvedByCoffee)
	coffeeRows(t, s, drunkGiven, coffeeGiven, endedRow(t, s, drunkName, endsHalvedByCoffee))
	for range 4 {
		s.wait("alice")
	}
	coffeeRows(t, s, drunkGiven, coffeeGiven, endedRow(t, s, drunkName, endsHalvedByCoffee), endedRow(t, s, coffeeName, endsRoundsPassed))
	checkDrunkEnding(t, s, endsHalvedByCoffee)
}

func TestCoffeeRoundsSecondFreshCupDoesNotMoveTheNamedDeadline(t *testing.T) {
	s := newCoffeeRounds(t, afterCoffee, 0)
	s.givenBy("alice", "drink-ale")
	for range 2 {
		s.wait("alice")
	}
	s.givenBy("alice", "drink-coffee")
	for range 2 {
		s.wait("alice")
	}
	require.Zero(t, s.holds("alice", coffeeName))
	s.givenBy("alice", "drink-coffee")
	s.wait("alice")
	require.Equal(t, 1, s.holds("alice", drunkName))
	s.wait("alice")
	checkDrunkEnding(t, s, endsAfterCoffee)
	coffeeRows(t, s, drunkGiven, coffeeGiven, endedRow(t, s, coffeeName, endsRoundsPassed), coffeeGiven, endedRow(t, s, coffeeName, endsRoundsPassed), endedRow(t, s, drunkName, endsAfterCoffee))
	for range 2 {
		s.wait("alice")
	}
	checkDrunkEnding(t, s, endsAfterCoffee)
}

func TestCoffeeRoundsBothWordsEndAtTheFirstCountOnly(t *testing.T) {
	for _, tc := range []struct {
		name                  string
		original, first, last int
		reason                ending
	}{
		{"scaled_first", 6, 3, 4, endsRoundsPassed},
		{"named_first", 10, 4, 5, endsAfterCoffee},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := newCoffeeRounds(t, afterCoffee+halfCoffee, tc.original)
			s.givenBy("alice", "drink-ale", "drink-coffee")
			for range tc.first - 1 {
				s.wait("alice")
				require.Equal(t, 1, s.holds("alice", drunkName))
			}
			s.wait("alice")
			checkDrunkEnding(t, s, tc.reason)
			for range tc.last - tc.first {
				s.wait("alice")
			}
			coffeeRows(t, s, drunkGiven, coffeeGiven, endedRow(t, s, coffeeName, endsRoundsPassed), endedRow(t, s, drunkName, tc.reason))
			checkDrunkEnding(t, s, tc.reason)
		})
	}
}

func TestCoffeeRoundsRestJumpsPastTheNamedCount(t *testing.T) {
	s := newCoffeeRounds(t, afterCoffee, 0)
	s.givenBy("alice", "drink-ale", "drink-coffee")
	requireCoffeeBeforeEnding(t, s)
	s.shortRest("bob") // neither of Alice's statuses is being rested.
	require.GreaterOrEqual(t, uint64(s.encs.byID[s.run].Clock.HighWater), uint64(4))
	checkDrunkEnding(t, s, endsAfterCoffee)
	coffeeRows(t, s, drunkGiven, coffeeGiven, endedRow(t, s, coffeeName, endsRoundsPassed), endedRow(t, s, drunkName, endsAfterCoffee))
}

func TestCoffeeRoundsSaveAndReloadBetweenCupAndEnding(t *testing.T) {
	s := newCoffeeRounds(t, afterCoffee, 0)
	s.givenBy("alice", "drink-ale", "drink-coffee")
	s.wait("alice")
	assertNamedDrunkCount(t, s, "alice", 4)
	// Discard the manager (and its caches) and play from the same saved stores.
	mgr, err := session.NewManager(&session.Config{StatusesLive: true,
		Record: session.DiscardRecord{}, Acts: session.Told(s.acts), Seats: newFakeSeats(),
		CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{}, Dice: s.d20,
		TurnDriver: session.Pass{}, Sessions: s.sess, Encounters: s.encs, Characters: s.chars,
	})
	require.NoError(t, err)
	s.mgr = mgr
	for range 2 {
		s.wait("alice")
		require.Equal(t, 1, s.holds("alice", drunkName))
	}
	s.wait("alice")
	checkDrunkEnding(t, s, endsAfterCoffee)
	coffeeRows(t, s, drunkGiven, coffeeGiven, endedRow(t, s, coffeeName, endsRoundsPassed), endedRow(t, s, drunkName, endsAfterCoffee))
}

func assertNamedDrunkCount(t *testing.T, s *statusScene, member encounter.MemberID, at uint64) {
	t.Helper()
	var found []uint64
	for _, lapse := range s.encs.byID[s.run].Lapses {
		if lapse.Status == "drunk" && lapse.Member == member && lapse.Count != ownCountName(t, s.mgr, s.run, string(member)) {
			found = append(found, lapse.At)
		}
	}
	assert.Equal(t, []uint64{at}, found, "named timer carries the real status id and holder")
}

func TestCoffeeRoundsRestartClearsThePreviousNamedCountEvenWithOwnCount(t *testing.T) {
	s := newCoffeeRounds(t, afterCoffee, 10,
		afterCoffee+"    again: refused\n", afterCoffee+"    again: starts over\n")
	s.givenBy("alice", "drink-ale", "drink-coffee")
	assertNamedDrunkCount(t, s, "alice", 4)
	for range 2 {
		s.wait("alice")
	}
	s.givenBy("alice", "drink-ale")
	require.Equal(t, 1, s.holds("alice", drunkName), "the new giving is held")
	assertDrunkDeadline(t, s, 12)
	for _, lapse := range s.encs.byID[s.run].Lapses {
		assert.Equal(t, ownCountName(t, s.mgr, s.run, string(lapse.Member)), lapse.Count, "the restarted giving did not keep the old named count")
	}
	for range 2 {
		s.wait("alice")
	}
	require.Equal(t, 1, s.holds("alice", drunkName), "the first cup's deadline cannot end the next drink")
	coffeeRows(t, s, drunkGiven, coffeeGiven, endedRow(t, s, coffeeName, endsRoundsPassed), "Drunk given (starts over)")
	for range 8 {
		s.wait("alice")
	}
	checkDrunkEnding(t, s, endsRoundsPassed)
	coffeeRows(t, s, drunkGiven, coffeeGiven, endedRow(t, s, coffeeName, endsRoundsPassed), "Drunk given (starts over)", endedRow(t, s, drunkName, endsRoundsPassed))
}

const checkedRoundsLine = `      - id: count-round
        say: Let me look for the time.
        check: [{ ability: investigation, dc: 1 }]
        success: [{ say: Another round. }]
        failure: [{ say: I lost count. }]
`

func TestCoffeeRoundsWorldPacesAndCheckedLines(t *testing.T) {
	for _, kind := range []string{"walking", "checked lines"} {
		t.Run(kind, func(t *testing.T) {
			s := newCoffeeRounds(t, afterCoffee, 0, "      - id: give-tonic\n", checkedRoundsLine+"      - id: give-tonic\n")
			s.givenBy("alice", "drink-ale", "drink-coffee")
			requireCoffeeBeforeEnding(t, s)
			if kind == "walking" {
				walkCoffeeRounds(t, s)
			} else {
				for i := 1; i <= 4; i++ {
					s.givenBy("alice", "count-round")
					require.EqualValues(t, i, s.encs.byID[s.run].Clock.HighWater)
					if i < 4 {
						require.Equal(t, 1, s.holds("alice", drunkName))
					}
				}
			}
			checkDrunkEnding(t, s, endsAfterCoffee)
			coffeeRows(t, s, drunkGiven, coffeeGiven, endedRow(t, s, coffeeName, endsRoundsPassed), endedRow(t, s, drunkName, endsAfterCoffee))
		})
	}
}

func walkCoffeeRounds(t *testing.T, s *statusScene) {
	t.Helper()
	ctx := context.Background()
	where, err := s.mgr.Where(ctx, &session.WhereInput{Session: s.run, Member: "alice"})
	require.NoError(t, err)
	bob, err := s.mgr.Where(ctx, &session.WhereInput{Session: s.run, Member: "bob"})
	require.NoError(t, err)
	there := spatial.Position{X: where.Position.X - 1, Y: where.Position.Y}
	if there == bob.Position {
		there.X += 2
	}
	var path []spatial.Position
	for range 9 {
		path = append(path, there, where.Position)
	}
	out, err := s.mgr.Move(ctx, &session.MoveInput{Session: s.run, Member: "alice", Path: path})
	require.NoError(t, err)
	require.Equal(t, session.MovementCompleted, out.Status)
	require.Greater(t, s.encs.byID[s.run].Clock.HighWater, 1, "one walk pays multiple paces")
	require.Less(t, s.encs.byID[s.run].Clock.HighWater, 4, "the multi-pace walk stops before the deadline")
	for steps := 0; steps < 12 && s.encs.byID[s.run].Clock.HighWater < 4; steps++ {
		require.Equal(t, 1, s.holds("alice", drunkName), "still held before the fourth pace")
		next := there
		if steps%2 != 0 {
			next = where.Position
		}
		out, err := s.mgr.Move(ctx, &session.MoveInput{Session: s.run, Member: "alice", Path: []spatial.Position{next}})
		require.NoError(t, err)
		require.Equal(t, session.MovementCompleted, out.Status)
	}
	require.EqualValues(t, 4, s.encs.byID[s.run].Clock.HighWater, "only walking pays these rounds")
}

func TestCoffeeRoundsCupAndEndingInsideFightRounds(t *testing.T) {
	s := newCoffeeRounds(t, afterCoffee, 0)
	s.swing("alice", "sparrer")
	s.givenBy("alice", "drink-ale", "drink-coffee")
	requireCoffeeBeforeEnding(t, s)
	start := s.encs.byID[s.run].Clock.HighWater
	turn := func() *session.TurnOutput {
		t.Helper()
		out, err := s.mgr.Turn(context.Background(), &session.TurnInput{Session: s.run, Member: "alice"})
		require.NoError(t, err)
		require.Equal(t, session.ClockTurn, out.Clock)
		return out
	}
	first := turn().Round
	for i := 0; i < 16 && s.encs.byID[s.run].Clock.HighWater < start+4; i++ {
		require.Equal(t, 1, s.holds("alice", drunkName), "still held before the fourth fight round")
		s.endTurn(turn().Active)
	}
	require.Equal(t, start+4, s.encs.byID[s.run].Clock.HighWater)
	require.Greater(t, turn().Round, first, "only EndTurn advanced the live fight")
	checkDrunkEnding(t, s, endsAfterCoffee)
	coffeeRows(t, s, drunkGiven, coffeeGiven, endedRow(t, s, coffeeName, endsRoundsPassed), endedRow(t, s, drunkName, endsAfterCoffee))
}

const keeperCoffeeLine = `      - id: coffee-for-keeper
        say: Will you have a coffee yourself?
        success:
          - say: Thank you.
            apply_status: { status: coffee, to: spoken_to, until: { rounds: 1 } }
`

// NOT YET LIVE (a finding awaiting the keeper ruling): live, the keeper's
// own record's ending is not told, as its bookkeeping.
func TestCoffeeRoundsKeptGivingUsesTheGiversCupNotTheReceivers(t *testing.T) {
	for _, tc := range []struct {
		name, maintenance string
		reason            ending
		count, after      int
	}{
		{"arms", afterCoffee, endsAfterCoffee, 0, 4},
		{"scales", restEnds + halfCoffee, endsRoundsPassed, 10, 4},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := newCoffeeRoundsOnConditions(t, tc.maintenance, tc.count,
				"  drunk:\n    name: Drunk\n", "  drunk:\n    name: Drunk\n    kept_by: giver\n",
				"      - id: give-tonic\n", keeperCoffeeLine+"      - id: give-tonic\n")
			s.givenBy("alice", "drink-ale", "drink-coffee")
			for i := range 2 {
				s.wait("alice")
				require.Equal(t, 1, s.holds("alice", drunkName))
				for _, lapse := range s.encs.byID[s.run].Lapses {
					if lapse.Status == "drunk" {
						require.Equal(t, uint64(10), lapse.At, "the receiver's cup did not alter the keeper's count at round %d", i+1)
						require.Equal(t, encounter.MemberID("guard-1"), lapse.Member)
					}
				}
			}
			s.givenBy("alice", "coffee-for-keeper")
			if tc.count == 0 {
				assertNamedDrunkCount(t, s, "guard-1", 6)
			} else {
				assertDrunkDeadline(t, s, 6)
			}
			wroteKeeperCup := false
			for _, row := range s.recordGiven() {
				if row.Name == coffeeName && row.Holder == "guard-1" {
					wroteKeeperCup = true
					require.Empty(t, row.Audience, "the keeper's cup is record-only")
				}
			}
			require.True(t, wroteKeeperCup)
			for range tc.after - 1 {
				s.wait("alice")
				require.Equal(t, 1, s.holds("alice", drunkName))
			}
			s.wait("alice")
			checkDrunkEnding(t, s, tc.reason)
			// As with an ordinary until on a kept giving, each reader sees
			// one removal on Alice and one of the keeper's own record.
			for _, reader := range []string{"alice", "bob"} {
				keeper := s.lifted(reader, "guard-1", drunkName)
				require.Len(t, keeper, 1, reader)
				require.Equal(t, tc.reason.reason(t, s.mgr, s.run, "guard-1"), keeper[0].Reason, reader)
			}
			coffeeRows(t, s, drunkGiven, coffeeGiven, endedRow(t, s, coffeeName, endsRoundsPassed), endedRow(t, s, coffeeName, endsRoundsPassed), endedRow(t, s, drunkName, tc.reason), endedRow(t, s, drunkName, tc.reason))
		})
	}
}

const stateCoffeePolicy = `behaviorDefinitions:
  coffee-policy:
    recipe:
      ref: site:behaviors:coffee-policy
      initial: waiting
      states:
        waiting:
          transitions:
            - on: topic
              when: { fact: { name: noted.as:coffee-order, op: eq, value: ready } }
              to: serving
              reason: someone asked for coffee
        serving: {}
    outcomes:
      serving:
        - apply_status: { status: coffee, to: the_one_named, until: { rounds: 1 } }
`

func TestCoffeeRoundsAlsoReactsToGivingsFromItemUseAndStateEntry(t *testing.T) {
	for _, road := range []string{"used thing", "state"} {
		t.Run(road, func(t *testing.T) {
			var edits []string
			if road == "used thing" {
				edits = []string{"name: Bull's tonic\n", "name: Coffee flask\n",
					"give: { status: bulls-strength, until: { rounds: 10 } }", "give: { status: coffee, until: { rounds: 1 } }"}
			} else {
				edits = []string{"behaviorDefinitions:\n", stateCoffeePolicy,
					"      guard-1:\n        faction: garrison\n", "      guard-1:\n        faction: garrison\n        behaviors: [{ id: coffee, use: coffee-policy }]\n        behaviorState: coffee\n",
					"apply_status: { status: coffee, to: speaker, until: { rounds: 1 } }",
					"give: { topic: coffee-order, as: ready, to: spoken_to, about: speaker }"}
			}
			s := newCoffeeRounds(t, afterCoffee, 0, edits...)
			s.givenBy("alice", "drink-ale")
			if road == "used thing" {
				s.givenBy("alice", "give-tonic")
				rows := s.rowsNamed("alice", "Coffee · Coffee flask")
				require.Len(t, rows, 1)
				s.activate("alice", rows[0].ID)
			} else {
				s.givenBy("alice", "drink-coffee")
			}
			requireCoffeeBeforeEnding(t, s)
			start := s.encs.byID[s.run].Clock.HighWater
			for range 3 {
				s.wait("alice")
				require.Equal(t, 1, s.holds("alice", drunkName))
			}
			s.wait("alice")
			require.Equal(t, start+4, s.encs.byID[s.run].Clock.HighWater)
			checkDrunkEnding(t, s, endsAfterCoffee)
			coffeeRows(t, s, drunkGiven, coffeeGiven, endedRow(t, s, coffeeName, endsRoundsPassed), endedRow(t, s, drunkName, endsAfterCoffee))
		})
	}
}
