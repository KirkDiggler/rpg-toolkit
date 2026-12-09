// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// table_scenarios_test.go is the story's observable scenarios (rpg-project#1583,
// S6c-2): an NPC at a table plays from his own machine, in the new dialect:
// routines with states, steps `on: rolled` and `on: dealt` that pick lists
// stated `from: table`, a style written as a bundle.

// ---- scenario 1: a gambler who reacts to his actual roll -----------------------

const (
	roundsLine = `  the-rounds:
    lines:
      - id: pour
        say: Have one on the house.
        success:
          - say: Cheers.
            give:
              - { topic: drunk, to: spoken_to, about: speaker }
`
	// threesGambler is a style: a bundle of the table's rows placed on him.
	threesGambler = `bundles:
  threes-gambler:
    from: table
    rows:
      - { when: [{ number: { name: showing.3, at_least: 2 } }], keep: { faces: [3] } }
      - { keep: { best: 3 } }
`
	gamblerRoutine = `behaviorDefinitions:
  gambler:
    recipe:
      ref: site:behaviors:gambler
      initial: sober
      states:
        sober:
          transitions:
            - on: "topic:drunk"
              to: drunk
              reason: he was bought a drink
            - on: rolled
              do:
                - pick: sober-hand
        drunk:
          transitions:
            - on: rolled
              do:
                - pick: drunk-hand
    table:
      sober-hand:
        from: table
        rows:
          - { keep: { faces: [6] } }
      drunk-hand:
        from: table
        rows:
          - use: threes-gambler
`
	// anotherGambler is the same style on a second creature, with no rows of his
	// own: only the bundle, and he is drunk from the start.
	anotherGambler = `  drunk-gambler:
    recipe:
      ref: site:behaviors:drunk-gambler
      initial: drunk
      states:
        drunk:
          transitions:
            - on: rolled
              do:
                - pick: drunk-hand
    table:
      drunk-hand:
        from: table
        rows:
          - use: threes-gambler
`
)

func gamblerSite(t *testing.T) *tableScene {
	t.Helper()

	return machineSite(t,
		"conversations:\n  the-gifts:\n", "conversations:\n"+roundsLine+"  the-gifts:\n",
		"games:\n  ladys-favor:", threesGambler+gamblerRoutine+"games:\n  ladys-favor:",
		guard1Own, guard1Own+"          - use: the-rounds\n        behaviors: [ { id: gambler, use: gambler } ]\n",
	)
}

// drunkRoll is the dice guard-1 keeps on his first roll after he is bought a
// drink: the second hand is dealt, a line is said to him, and his turn comes
// after bob's.
func drunkRoll(t *testing.T, roll []int) []int {
	t.Helper()
	s := gamblerSite(t)
	require.NoError(t, s.deal())
	require.Equal(t, "sober", s.guardState("guard-1"))
	s.finishTurn("alice")
	s.finishTurn("bob")
	played := len(recordSteps(t, s))

	s.move("alice", session.TableMoveDeal)
	_, err := speakAsOffered(context.Background(), s.mgr, &session.SpeakInput{
		Session: "sess", Member: "alice", Target: "guard-1", OptionID: "pour",
	})
	require.NoError(t, err)
	require.Equal(t, "drunk", s.guardState("guard-1"), "the topic told him moved his machine, inside the same Speak")
	s.finishTurn("alice")
	s.move("bob", session.TableMoveRoll)
	s.move("bob", session.TableMoveShow)
	s.script(append(append([]int{}, roll...), 1)...)
	// (rawMove: the plain `move` replays the verb without a teller, which is
	// not what a guard with a machine does.)
	_, err = s.rawMove("bob", session.TableMoveKeep, 0, 1, 2, 3, 4)
	require.NoError(t, err)
	s.playTheTableOn()

	return firstKeptFaces(t, s, "guard-1", played)
}

func TestAGamblerKeepsByHisRollFromABundleOnHim(t *testing.T) {
	// precondition, positive first: the style is a bundle placed on him, and
	// on a second creature who has no rows of his own.
	compiled, err := dungeonspec.LoadWith(&dungeonspec.LoadInput{
		Raw: []byte(tableSiteText(t,
			"conversations:\n  the-gifts:\n", "conversations:\n"+roundsLine+"  the-gifts:\n",
			"games:\n  ladys-favor:", threesGambler+gamblerRoutine+anotherGambler+"games:\n  ladys-favor:",
			guard1Own, guard1Own+"          - use: the-rounds\n        behaviors: [ { id: gambler, use: gambler } ]\n",
			guard2Own, guard2Own+"        behaviors: [ { id: drunk-gambler, use: drunk-gambler } ]\n")),
		SendersFor: session.SendersFor,
	})
	require.NoError(t, err)
	bundleOn := func(id string) []encounter.Answer {
		for _, m := range compiled.Monsters {
			if m.ID == id {
				return m.Behaviors.Instances[0].Instance.Table["drunk-hand"]
			}
		}
		require.FailNow(t, "no such creature in the compiled site", id)

		return nil
	}
	for _, id := range []string{"guard-1", "guard-2"} {
		rows := bundleOn(id)
		require.Len(t, rows, 1, "%s's list is the bundle and nothing else: no rows of his own", id)
		require.Equal(t, "threes-gambler", rows[0].From, "%s's list holds a use of the stated bundle", id)
		require.Len(t, rows[0].Rows, 2, "the bundle is a group of its rows")
	}

	// sober, he keeps by one rule that is not the table's default (the best two
	// scores would keep the 3s and the 1): the 6, by face.
	sober := gamblerSite(t)
	sober.script(3, 3, 5, 1, 6, 1)
	require.NoError(t, sober.deal())
	require.Equal(t, []int{6}, firstKeptFaces(t, sober, "guard-1", 0), "sober: his own rule keeps the 6")

	// drunk, a row tests his actual roll.
	require.Equal(t, []int{3, 3}, drunkRoll(t, []int{3, 3, 5, 1, 6}), "two 3s showing: the row keeps the 3s")
	require.Equal(t, []int{3, 1, 2}, drunkRoll(t, []int{3, 1, 5, 6, 2}), "one 3 showing: the first row is not open, the second keeps his best three")

	// the same bundle on a second creature gives him the same style.
	other := machineSite(t,
		"games:\n  ladys-favor:", threesGambler+"behaviorDefinitions:\n"+anotherGambler+"games:\n  ladys-favor:",
		guard2Own, guard2Own+"        behaviors: [ { id: drunk-gambler, use: drunk-gambler } ]\n")
	other.script(1, 1, 1, 1, 1, 3, 3, 5, 1, 6, 1) // guard-1 has no machine: one roll; then guard-2's
	require.NoError(t, other.deal())
	require.Equal(t, []int{3, 3}, firstKeptFaces(t, other, "guard-2", 0), "guard-2 keeps the 3s by the bundle alone")
}

// ---- scenario 2a: the caught cheater, at the same table -------------------------

// theNextHand finishes the hand and deals the next, so every guard's turn in
// it is played.
func (s *tableScene) theNextHand() {
	s.t.Helper()
	_, err := s.rawMove("alice", session.TableMoveShow)
	require.NoError(s.t, err)
	s.move("alice", session.TableMoveKeep, 0, 1, 2, 3, 4)
	s.finishTurn("bob")
	s.finishTurn("carol")
	s.move("alice", session.TableMoveDeal)
	for _, who := range []string{"alice", "bob", "carol"} {
		s.finishTurn(who)
	}
}

// watchedBy is how many times the record holds a guard watching.
func watchedBy(t *testing.T, s *tableScene, guard string) int {
	t.Helper()
	n := 0
	for _, st := range recordSteps(t, s) {
		if st.Kind == tableplay.StepWatched && st.Seat == guard {
			n++
		}
	}

	return n
}

func TestACaughtCheaterIsWatchedForAtTheNextDeal(t *testing.T) {
	s := aCaughtHand(t, watcherRoutine, 5)
	caught := momentsOf(landingsSince(t, s, 0), "caught", "guard-1")
	require.Len(t, caught, 1, "`caught` landed on the guard who beat the cheat")
	require.Equal(t, "alice", caught[0].About, "naming her")
	require.Equal(t, "wary", s.guardState("guard-1"), "and he moved on the moment itself")
	require.Zero(t, watchedBy(t, s, "guard-1"), "he has not watched yet: nothing was dealt since")
	s.theNextHand()
	require.Equal(t, 1, watchedBy(t, s, "guard-1"), "at the next deal his wary state picks the row that watches")

	// positive first for the absence: the same hand where no guard beat the cheat.
	quiet := aCaughtHand(t, watcherRoutine, 20)
	require.Equal(t, "calm", quiet.guardState("guard-1"), "he did not beat it: nothing was told him")
	quiet.theNextHand()
	require.Zero(t, watchedBy(t, quiet, "guard-1"), "and he does not watch at the next deal")
}

// ---- a guard in a fight folds his seat ------------------------------------------

// startAFightWith has alice walk beside guard-1 and strike him: a real fight,
// begun through the session's own verbs (a declaration refreshed after the
// walk; the one read before it is stale, the target being out of reach).
func (s *tableScene) startAFightWith(target string) {
	s.t.Helper()
	_, err := s.mgr.Move(context.Background(), &session.MoveInput{
		Session: "sess", Member: "alice",
		Path: []spatial.Position{{X: -4, Y: 10}, {X: -5, Y: 10}},
	})
	require.NoError(s.t, err, "alice walks beside him")
	attack := currentDeclaration(s.t, s.mgr, "sess", "alice", session.VerbAttack)
	_, err = s.mgr.Attack(context.Background(), &session.AttackInput{
		Session: "sess", Attacker: "alice", Target: target, DeclarationID: attack.ID,
	})
	require.NoError(s.t, err, "and strikes: the fight begins")
}

// tableCoins is every coin there is at the table's run: the players' wallets,
// the guards' purses, the open pot and what a tie carries to the next hand.
func (s *tableScene) tableCoins() int {
	total := s.tablePot() + mustView(s.t, s.sitting()).Carry
	for _, c := range s.coinsOf() {
		total += c
	}
	for _, p := range s.purses() {
		total += p
	}

	return total
}

// A FIGHT IN THE MIDDLE OF A HAND CALLS IT OFF (ruling 32, rpg-project#1617),
// where it once folded the guard's seat and played on: the second hand is dealt,
// alice strikes guard-1, and the hand is over for the whole table, every stake
// back, nothing rolled and nothing folded. A guard who is DOWN and not in a
// fight still folds his seat when his turn comes (TestAGuardWhoCannotActFoldsHisSeat).
// Positive first: dealt in and able, he plays his first hand.
func TestAGuardInAFightCallsTheHandOffInsteadOfFolding(t *testing.T) {
	s := gamblerSite(t)
	for _, who := range []string{"alice", "bob"} {
		_, err := s.rawMove(who, session.TableMoveSit)
		require.NoError(t, err)
	}
	_, err := s.rawMove("alice", session.TableMoveDeal)
	require.NoError(t, err)
	s.playTheTableOn()
	require.Contains(t, recordKinds(t, s), tableplay.StepRolled, "positive first: guard-1 was dealt in and played")
	for _, who := range []string{"alice", "bob"} {
		s.finishTurn(who)
	}

	// the second hand: guard-2, alice, bob, guard-1.
	before := s.purse("guard-1")
	_, err = s.rawMove("alice", session.TableMoveDeal)
	require.NoError(t, err)
	s.playTheTableOn()
	dealtIn := s.purse("guard-1")
	require.Equal(t, before-20, dealtIn, "guard-1 is dealt in to the second hand")
	s.finishTurn("alice")
	s.move("bob", session.TableMoveRoll)
	s.move("bob", session.TableMoveShow)

	coins := s.tableCoins()
	s.startAFightWith("guard-1")
	require.Nil(t, mustView(t, s.sitting()).Hand, "the fight called the hand off")
	require.Equal(t, before, s.purse("guard-1"), "his stake is back on his sheet")
	require.Equal(t, coins, s.tableCoins(), "coins are conserved through the call-off")
	s.dice.mark()
	_, err = s.rawMove("bob", session.TableMoveKeep, 0, 1, 2, 3, 4)
	require.ErrorIs(t, err, session.ErrNoHand, "there is no hand left to keep in")
	require.Empty(t, s.dice.log, "no die was rolled for anyone")
	for _, st := range recordSteps(t, s) {
		require.NotEqual(t, tableplay.StepFolded, st.Kind, "no seat was folded")
	}
	for _, who := range []string{"alice", "bob", "carol"} {
		require.Contains(t, kindsOf(t, s, who), tableplay.StepCalledOff, "%s is told the hand was called off", who)
	}
}

// NO HAND IS DEALT WHILE A SEATED GUARD IS IN A FIGHT (ruling 32,
// rpg-project#1617), where both guards once sat the deal out and the others
// played: hostile to the party and in sight of it, both guards are in a fight
// when the deal is asked for, and it is refused with its sentence, taking no
// stake. A guard who is DOWN and not in a fight still sits the deal out
// (TestAGuardWhoCannotActSitsOutTheDeal). Positive first: the same site with
// a neutral stance deals them in.
func TestAGuardInAFightRefusesTheDeal(t *testing.T) {
	neutral := machineSite(t)
	require.NoError(t, neutral.deal())
	require.Equal(t, 280, neutral.purse("guard-1"), "positive first: neutral, he is dealt in")

	s := machineSite(t, "    stance: neutral\n", "    stance: hostile\n")
	for _, who := range []string{"alice", "bob"} {
		_, err := s.rawMove(who, session.TableMoveSit)
		require.NoError(t, err)
	}
	coins := s.tableCoins()
	_, err := s.rawMove("alice", session.TableMoveDeal)
	require.ErrorIs(t, err, session.ErrFightAtTable)
	require.ErrorContains(t, err, "No hand can be dealt while someone at the table is in a fight.")
	require.Equal(t, 300, s.purse("guard-1"), "no stake was taken")
	require.Equal(t, coins, s.tableCoins())
	require.Zero(t, s.tablePot(), "no hand was opened")
	require.NotContains(t, recordKinds(t, s), tableplay.StepRolled, "and no die was rolled for anyone")
}

// A GUARD WITH NO MACHINE, AND WHAT THE WIRING ADDS. Players' steps and every
// die draw are what tableplay makes with no teller (the move helper replays the
// verb without one and compares the stored sitting and the steps), and the
// author's record differs from the record of the world alone by two kinds of
// entry only: the table's own steps and the door's decide trace
// (`behavior_decision`, record only, `no_routine`), one for each telling of
// each guard. Said as a number for one hand: see the log of the test.
func TestAGuardWithNoMachinePlaysAsEveryGuardAlwaysHas(t *testing.T) {
	s := machineSite(t)
	baseline, err := readRecord(s.mgr, "")
	require.NoError(t, err)

	s.script(3, 3, 5, 1, 6, 1, 3, 2)
	for _, who := range []string{"alice", "bob"} {
		s.move(who, session.TableMoveSit)
	}
	s.move("alice", session.TableMoveDeal) // `move` asserts the stored sitting and the steps are tableplay's own
	for _, who := range []string{"alice", "bob"} {
		s.move(who, session.TableMoveRoll)
		s.move(who, session.TableMoveShow)
		s.move(who, session.TableMoveKeep, 0, 1, 2, 3, 4)
	}

	after, err := readRecord(s.mgr, "")
	require.NoError(t, err)
	kinds := map[string]int{}
	traces := map[string]int{}
	for _, ev := range after.Events[len(baseline.Events):] {
		kinds[ev.Beat]++
		if ev.Beat == "behavior_decision" {
			require.Empty(t, ev.Audience, "a trace is told to no one")
			require.Contains(t, string(ev.Fields), `"result":"no_routine"`)
			var who struct {
				Member string `json:"member"`
			}
			require.NoError(t, json.Unmarshal(ev.Fields, &who))
			traces[who.Member]++
		}
	}
	require.Positive(t, kinds["table_step"], "positive first: the hand was played")
	var other []string
	for kind := range kinds {
		if kind != "table_step" && kind != "behavior_decision" {
			other = append(other, kind)
		}
	}
	require.Empty(t, other, "the author's record gains table steps and decide traces and nothing else")
	// a creature with no routine gets no trace at all.
	require.Zero(t, traces["guard-1"])
	require.Zero(t, traces["guard-2"])
}

// ---- what a landing writes is told to nobody, her above all ---------------------

// THE CAUGHT LANDING'S STATE CHANGE IS TOLD TO NO ONE: the state beat that moves
// him to wary carries the landing's audience, which is nobody, and the turner
// above all never learns he was told. The `caught` step picks no row by design,
// so it writes no `answered` entry; the entries a landing's pick writes are
// pinned where a landing does answer (TestTheLandingsTellNobodyElse and
// TestAPlayerWhoLeavesTheRunMidHandHasTheGuardsPlayedOnAndTold). Positive first:
// the state beat is there.
func TestWhatTheCaughtLandingWritesIsToldToNobody(t *testing.T) {
	s := aCaughtHand(t, watcherRoutine, 5)
	out, err := readRecord(s.mgr, "")
	require.NoError(t, err)
	states := 0
	for _, ev := range out.Events {
		if ev.Beat != "state" {
			continue
		}
		if strings.Contains(string(ev.Fields), `"member":"guard-1"`) {
			states++
		}
		require.Empty(t, ev.Audience, "a state entry a landing wrote is told to no one: %s", ev.Fields)
	}
	require.Equal(t, 1, states, "positive first: guard-1 moved to wary on the moment, and it is in the record")
	for _, kind := range kindsOf(t, s, "alice") {
		require.NotEqual(t, tableplay.StepMoved, kind)
	}
}

// ---- a player who leaves the run mid-hand ----------------------------------------

// A PLAYER WHO LEAVES THE RUN MID-HAND takes his seat off the table through the
// session's departure, and the guards are played on and told as the table does
// it for a move: the teller is on that path too. What the landings write is told
// to no one: the decide traces and the `answered` entries of the rows he picks.
func TestAPlayerWhoLeavesTheRunMidHandHasTheGuardsPlayedOnAndTold(t *testing.T) {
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

	_, err := s.mgr.Exit(context.Background(), &session.ExitInput{At: hostTime, Session: "sess", Member: "bob"})
	require.NoError(t, err)
	s.playTheTableOn()
	ls := landingsSince(t, s, at)
	require.NotEmpty(t, momentsOf(ls, "dealt", "guard-1"), "guard-1 played on when bob left the run, and was told")
	require.NotEmpty(t, momentsOf(ls, "rolled", "guard-1"))
	requireToNobody(t, ls)

	events, err := readRecord(s.mgr, "")
	require.NoError(t, err)
	answered := 0
	for _, ev := range events.Events[at:] {
		if ev.Beat == "answered" {
			answered++
			require.Empty(t, ev.Audience, "the entry of the row he picked is told to no one: %s", ev.Fields)
		}
	}
	require.Positive(t, answered, "positive first: his rolled landing picked a row")
}

// ---- what a human sees of a guard's roll and of a guard's turn ---------------------

// A GUARD'S `rolled` STEP REACHES NO HUMAN: it is told to the guard, who has no
// screen, and to no one else; the record holds it. Positive first.
func TestAGuardsRolledStepReachesNoHuman(t *testing.T) {
	s := machineScene(t, sendersGambler("          - { keep: { faces: [3] } }\n"), "gambler", "")
	s.script(3, 3, 5, 1, 6, 1)
	require.NoError(t, s.deal())
	var guards int
	for _, st := range recordSteps(t, s) {
		if st.Kind == tableplay.StepRolled && st.Seat == "guard-1" {
			guards++
		}
	}
	require.Positive(t, guards, "positive first: the record holds the guard's rolls")
	for _, who := range []string{"alice", "bob", "carol"} {
		for _, act := range tableActs(t, s.mgr, who) {
			require.False(t, act.Step.Kind == tableplay.StepRolled && act.Step.Seat != who,
				"%s is told another seat's roll", who)
		}
	}
}

// honestRoutine is a turner's twin that never turns: he keeps the best two.
const honestRoutine = `behaviorDefinitions:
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
          - { keep: { best_scores: 2 } }
`

// A GUARD WHO TURNS A DIE LOOKS, TO THE OTHERS, EXACTLY LIKE ONE WHO DOES NOT: a
// `turn: worst` row and a row that only keeps, on rolls that end on the same
// faces, give every human the same acts and the same table (ruling 18, "yes
// they should look identical"). Positive first: the turning guard did turn.
func TestAGuardWhoTurnsLooksLikeOneWhoDoesNot(t *testing.T) {
	play := func(routine string, script ...int) *tableScene {
		pairs := []string{cheatGame, cheatGames, cheatStake, cheatTable,
			"games:\n  ladys-favor:", routine + "games:\n  ladys-favor:",
			guard1Own, guard1Own + "        behaviors: [ { id: turner, use: turner } ]\n"}
		s := machineSite(t, pairs...)
		s.script(script...)
		require.NoError(t, s.deal())

		return s
	}
	// he rolls a 6 and turns it to a 3; a cheat roll of 20 is beaten by no one.
	turning := play(turnerRoutine, 6, 3, 3, 3, 3, 1, 20)
	var turned int
	for _, st := range recordSteps(t, turning) {
		if st.Kind == tableplay.StepTurned && st.Seat == "guard-1" {
			turned++
		}
	}
	require.Equal(t, 1, turned, "positive first: he turned a die")
	honest := play(honestRoutine, 3, 3, 3, 3, 3, 1)
	require.Zero(t, func() int {
		n := 0
		for _, st := range recordSteps(t, honest) {
			if st.Kind == tableplay.StepTurned {
				n++
			}
		}

		return n
	}(), "the other did not")

	for _, who := range []string{"alice", "bob", "carol"} {
		acts := func(s *tableScene) string {
			return orderingKey.ReplaceAllString(asJSON(t, tableActs(t, s.mgr, who)), "ID")
		}
		require.Equal(t, acts(honest), acts(turning), "%s sees the same acts either way", who)
		tables := func(s *tableScene) string {
			read, err := s.mgr.Tables(context.Background(), &session.TablesInput{Session: "sess", Member: who})
			require.NoError(t, err)

			return orderingKey.ReplaceAllString(asJSON(t, read), "ID")
		}
		require.Equal(t, tables(honest), tables(turning), "and the same table")
	}
}
