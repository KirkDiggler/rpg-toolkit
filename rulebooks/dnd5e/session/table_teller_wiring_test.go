// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// table_teller_wiring_test.go pins what the teller does on every verb that
// carries one (rpg-project#1583, S6c): the moment it lands, on whom, about
// whom, told to whom (nobody), and the dice it rolls on.

// landing is one landing as the author's record holds it.
type landing struct {
	Member, Moment, About, Result string
	Audience                      []string
}

// landingsSince is the table landings the record gained after its first n
// events, in order.
func landingsSince(t *testing.T, s *tableScene, n int) []landing {
	t.Helper()
	out, err := readRecord(s.mgr, "")
	require.NoError(t, err)
	var got []landing
	for _, ev := range out.Events[n:] {
		if ev.Beat != "behavior_decision" {
			continue
		}
		var body struct {
			Member  string `json:"member"`
			Landing *struct {
				About  string `json:"about"`
				Moment string `json:"moment"`
				Result string `json:"result"`
				Sender string `json:"sender"`
			} `json:"landing"`
		}
		require.NoError(t, json.Unmarshal(ev.Fields, &body))
		if body.Landing == nil || body.Landing.Sender != string(session.TableSender) {
			continue
		}
		got = append(got, landing{Member: body.Member, Moment: body.Landing.Moment, About: body.Landing.About,
			Result: body.Landing.Result, Audience: ev.Audience})
	}

	return got
}

// recordLen is how many events the record holds now.
func recordLen(t *testing.T, s *tableScene) int {
	t.Helper()
	out, err := readRecord(s.mgr, "")
	require.NoError(t, err)

	return len(out.Events)
}

// momentsOf is the landings that name a moment, by guard.
func momentsOf(ls []landing, moment, guard string) []landing {
	var out []landing
	for _, l := range ls {
		if l.Moment == moment && l.Member == guard {
			out = append(out, l)
		}
	}

	return out
}

// requireToNobody says no landing was told to anyone: not the table's seats, not
// those who see it, and not the one a moment is about.
func requireToNobody(t *testing.T, ls []landing) {
	t.Helper()
	require.NotEmpty(t, ls, "positive first: there were landings to check")
	for _, l := range ls {
		require.Empty(t, l.Audience, "the %s landing on %s is told to no one, %q included", l.Moment, l.Member, l.About)
	}
}

// SITTING DOWN LANDS `sat` ON EACH NPC SEAT THAT HAS A ROUTINE, naming the sitter,
// and tells no one. A guard with no routine at all gets no trace: there is
// nothing for the moment to land on.
func TestSittingDownLandsSatOnEachGuardNamingTheSitter(t *testing.T) {
	s := machineScene(t, sendersGambler("          - { keep: { faces: [3] } }\n"), "gambler", "gambler")
	at := recordLen(t, s)
	s.move("alice", session.TableMoveSit)
	ls := landingsSince(t, s, at)
	for _, guard := range []string{"guard-1", "guard-2"} {
		sat := momentsOf(ls, "sat", guard)
		require.Len(t, sat, 1, "%s is told someone sat down", guard)
		require.Equal(t, "alice", sat[0].About, "naming the sitter")
		require.Equal(t, "no_step", sat[0].Result, "his routine has no step on the moment: it was told, and stepped nothing")
	}
	require.Len(t, ls, 2, "and only the two seated guards were told")
	requireToNobody(t, ls)
	for _, kind := range kindsOf(t, s, "alice") {
		require.NotEqual(t, "behavior_decision", string(kind))
	}

	// a guard with NO routine gets no trace at all.
	half := machineScene(t, sendersGambler("          - { keep: { faces: [3] } }\n"), "gambler", "")
	at = recordLen(t, half)
	half.move("alice", session.TableMoveSit)
	ls = landingsSince(t, half, at)
	require.Len(t, momentsOf(ls, "sat", "guard-1"), 1, "positive first: the guard with a routine is traced")
	require.Empty(t, momentsOf(ls, "sat", "guard-2"), "the guard with none is not")
}

// A CAUGHT TURN LANDS `caught` ON THE GUARD WHO CAUGHT IT, naming the turner and
// telling no one, the turner above all. Positive first: a guard that did not
// beat the cheat is told nothing.
func TestACaughtTurnLandsCaughtOnTheCatcherNamingTheTurner(t *testing.T) {
	quiet := aCaughtHand(t, watcherRoutine, 20)
	for _, l := range landingsSince(t, quiet, 0) {
		require.NotEqual(t, "caught", l.Moment, "nobody beat the cheat: nobody was told")
	}

	s := aCaughtHand(t, watcherRoutine, 5)
	caught := momentsOf(landingsSince(t, s, 0), "caught", "guard-1")
	require.Len(t, caught, 1, "the guard who beat it is told")
	require.Equal(t, "alice", caught[0].About, "naming the turner")
	require.Empty(t, caught[0].Audience, "and the turner is never told that he was")
	requireToNobody(t, caught)
}

// LEAVING PLAYS THE GUARDS ON AND TELLS THEM AS A DEAL DOES: a player who leaves
// when the turn is bob's passes it to guard-1, who is told the turn is his and
// what is under his cup, in the Leave verb itself.
func TestLeavingTellsTheGuardsWhoPlayOn(t *testing.T) {
	s := machineScene(t, sendersGambler("          - { keep: { faces: [3] } }\n"), "gambler", "")
	for _, who := range []string{"alice", "bob"} {
		s.move(who, session.TableMoveSit)
	}
	s.move("alice", session.TableMoveDeal)
	s.finishTurn("alice")
	s.finishTurn("bob")
	s.move("alice", session.TableMoveDeal) // the second hand: guard-2, alice, bob, guard-1
	s.finishTurn("alice")
	at := recordLen(t, s)
	require.Empty(t, landingsSince(t, s, at), "precondition: nothing told since")

	_, err := s.rawMove("bob", session.TableMoveLeave)
	require.NoError(t, err)
	s.playTheTableOn()
	ls := landingsSince(t, s, at)
	require.NotEmpty(t, momentsOf(ls, "dealt", "guard-1"), "guard-1 played on inside the Leave, and was told")
	require.NotEmpty(t, momentsOf(ls, "table-turn", "guard-1"))
	require.NotEmpty(t, momentsOf(ls, "rolled", "guard-1"))
	requireToNobody(t, ls)
}

// THE PICK DRAWS FROM THE VERB'S OWN DICE, RIGHT AFTER THE ROLL IT ANSWERS: the
// order is the table's roll (five dice), then his pick, the sixth draw, on the
// same stream the table rolled from, and not on a roller of the landing's own.
// A guard's roll waits under his cup (ruling 33), so the deal draws the five
// dice and the NUDGE draws the sixth: the order is the same, the move is not.
func TestThePickIsTheSixthDrawFromTheVerbsOwnDice(t *testing.T) {
	s := machineScene(t, sendersGambler("          - { keep: { faces: [3] } }\n"), "gambler", "")
	for _, who := range []string{"alice", "bob"} {
		s.move(who, session.TableMoveSit)
	}
	s.script(3, 3, 5, 1, 6, 1)
	s.dice.mark()
	_, err := s.rawMove("alice", session.TableMoveDeal)
	require.NoError(t, err)
	require.Len(t, s.dice.log, 5, "the deal draws his roll and stops: his roll waits under the cup")
	_, err = s.rawMove("alice", session.TableMovePlayOn)
	require.NoError(t, err)

	require.GreaterOrEqual(t, len(s.dice.log), 6, "the nudge's own dice were asked for the pick, after the roll")
	require.Equal(t, []int{3, 3, 5, 1, 6}, s.dice.log[:5], "his roll is the first five draws")
	require.Equal(t, []int{6, 6, 6, 6, 6}, s.dice.sizes[:5], "five dice of six sides")
	require.NotEqual(t, 6, s.dice.sizes[5], "the sixth draw is the pick's, on its own die")
	require.Equal(t, 2, firstKept(t, s, "guard-1", 0), "and it picked the row that keeps the 3s")
}

// A LAND ERROR THAT IS NOT `cannot step` FAILS THE PLAYER'S VERB: it is never
// read as `cannot act`. The landing's pick die fails (a real Land error, the one
// way a landing the door accepted can still fail), the verb ends with that error,
// and nothing is saved or recorded. Positive first: the same deal, the dice
// working, picks.
func TestALandErrorThatIsNotCannotStepFailsTheVerb(t *testing.T) {
	s := machineScene(t, sendersGambler("          - { keep: { faces: [3] } }\n"), "gambler", "")
	for _, who := range []string{"alice", "bob"} {
		s.move(who, session.TableMoveSit)
	}
	s.script(3, 3, 5, 1, 6, 1)
	s.dice.mark()
	s.dice.failAt = 6 // the pick's die
	_, err := s.rawMove("alice", session.TableMoveDeal)
	require.NoError(t, err, "positive first: the deal draws his roll and puts it under the cup, the pick is the nudge's")
	before := asJSON(t, s.sitting())
	records := recordLen(t, s)
	guardBefore := s.guardState("guard-1")

	_, err = s.rawMove("alice", session.TableMovePlayOn)
	require.Error(t, err, "the landing failed, so the nudge did")
	require.ErrorContains(t, err, "the dice failed", "with the landing's own error (the session says it in its own words), not a guard who cannot act")
	require.ErrorContains(t, err, "guard guard-1 is told rolled")
	require.Equal(t, before, asJSON(t, s.sitting()), "nothing of the table was saved")
	require.Equal(t, records, recordLen(t, s), "nothing was recorded")
	require.Equal(t, guardBefore, s.guardState("guard-1"))
	require.NotContains(t, recordKinds(t, s), tableplay.StepNotDealt, "and he was not read as a guard who cannot act")

	// positive first, after the fact: with the dice working the same nudge picks.
	s.dice.failAt = 0
	s.script(1)
	_, err = s.rawMove("alice", session.TableMovePlayOn)
	require.NoError(t, err)
	require.Equal(t, 2, firstKept(t, s, "guard-1", 0))
}

// ---- the table's numbers, through the door ---------------------------------------

// potRows keeps one die at a pot of at least n and three below it.
func potRows(n string) string {
	return "          - { when: [{ number: { name: pot, at_least: " + n + " } }], keep: { best: 1 } }\n" +
		"          - { when: [{ not: { number: { name: pot, at_least: " + n + " } } }], keep: { best: 3 } }\n"
}

// dealFor sits the people given and has alice deal, the guard's roll scripted.
func (s *tableScene) dealFor(people []string, faces ...int) {
	s.t.Helper()
	for _, who := range people {
		_, err := s.rawMove(who, session.TableMoveSit)
		require.NoError(s.t, err)
	}
	s.script(append(append([]int{}, faces...), 1)...)
	_, err := s.rawMove("alice", session.TableMoveDeal)
	require.NoError(s.t, err)
	s.playTheTableOn()
}

// THE POT REACHES HIS ROWS: a `number: pot at_least 100` row holds on one side
// of the threshold and not the other, read through a real landing from a real
// deal (the pot of two players and two guards is 80 copper, of three players
// and two guards 100).
func TestARowReadsThePotThroughTheDoor(t *testing.T) {
	small := machineScene(t, sendersGambler(potRows("100")), "gambler", "")
	small.dealFor([]string{"alice", "bob"}, 3, 1, 2, 5, 6)
	require.Equal(t, 80, small.tablePot(), "precondition: a pot of 80")
	require.Equal(t, 3, firstKept(t, small, "guard-1", 0), "under the line: the row that keeps three")

	big := machineScene(t, sendersGambler(potRows("100")), "gambler", "")
	big.dealFor([]string{"alice", "bob", "carol"}, 3, 1, 2, 5, 6)
	require.Equal(t, 100, big.tablePot(), "a pot of 100, at the bound")
	require.Equal(t, 1, firstKept(t, big, "guard-1", 0), "at the line: the row that keeps one")

	edge := machineScene(t, sendersGambler(potRows("101")), "gambler", "")
	edge.dealFor([]string{"alice", "bob", "carol"}, 3, 1, 2, 5, 6)
	require.Equal(t, 3, firstKept(t, edge, "guard-1", 0), "a copper short of 101: under it")
}

// THE FACES HE IS LOOKING AT REACH HIS ROWS: a `number: cup.3 at_least 2` row
// is open on two 3s and not on one.
func TestARowReadsWhatIsShowingThroughTheDoor(t *testing.T) {
	rows := "          - { when: [{ number: { name: cup.3, at_least: 2 } }], keep: { faces: [3] } }\n" +
		"          - { keep: { best: 3 } }\n"
	two := machineScene(t, sendersGambler(rows), "gambler", "")
	two.dealFor([]string{"alice", "bob"}, 3, 3, 5, 1, 6)
	require.Equal(t, 2, firstKept(t, two, "guard-1", 0), "two 3s: the first row keeps the 3s")

	one := machineScene(t, sendersGambler(rows), "gambler", "")
	one.dealFor([]string{"alice", "bob"}, 3, 1, 5, 6, 2)
	require.Equal(t, 3, firstKept(t, one, "guard-1", 0), "one 3: the first row is not open, the second keeps three")
}

const turnerRoutine = `behaviorDefinitions:
  turner:
    recipe:
      ref: site:behaviors:turner
      initial: ready
      states:
        ready:
          transitions:
            - on: rolled
              do:
                - pick: hand
    table:
      hand:
        from: table
        rows:
          - { make: { palm: { pick: highest, to: [3] } } }
`

// turnerSite is the cheat site with guard-1 a turner; allow says whether the
// palm has a use to spend.
func turnerSite(t *testing.T, allow bool) *tableScene {
	t.Helper()
	pairs := []string{cheatGame, cheatGames,
		"games:\n  ladys-favor:", turnerRoutine + "games:\n  ladys-favor:",
		guard1Own, guard1Own + "        behaviors: [ { id: turner, use: turner } ]\n"}
	if !allow {
		// A table plays its game as written, so the palm that is not allowed is a palm
		// of no uses: `palm-uses` starts at 0 and the move is never open.
		pairs = append(pairs, "    #cheat palm\n", "    #cheat palm uses=0\n")
	}

	return machineSite(t, pairs...)
}

// A TURN IS OPEN WHILE ONE IS LEFT: a row that asks for a turn is open and turns
// a die when the table lists the cheat (`palm-uses` is at least one), and is
// closed when it does not (`palm-uses` is 0): no turn is made, and the verb
// goes on with the default.
func TestARowThatAsksForATurnIsOpenOnlyWhileOneIsLeft(t *testing.T) {
	turned := func(s *tableScene) []int {
		var faces []int
		for _, st := range recordSteps(t, s) {
			if st.Kind == tableplay.StepTurned && st.Seat == "guard-1" {
				faces = append(faces, st.To)
			}
		}

		return faces
	}
	open := turnerSite(t, true)
	// guard-1 rolls [6 3 3 3 3]; the pick; his cheat roll (a d20).
	open.script(6, 3, 3, 3, 3, 1, 15)
	require.NoError(t, open.deal())
	require.Equal(t, []int{3}, turned(open), "a turn was left: the row was open and turned the 6 to a 3")

	closed := turnerSite(t, false)
	closed.script(6, 3, 3, 3, 3, 1, 15)
	require.NoError(t, closed.deal())
	require.Empty(t, turned(closed), "none was left: the row was closed, and nothing was turned")
	require.Contains(t, recordKinds(t, closed), tableplay.StepKept, "and he played on with the default")
}
