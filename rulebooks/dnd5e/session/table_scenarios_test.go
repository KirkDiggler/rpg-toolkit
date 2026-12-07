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
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/currency"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// table_scenarios_test.go is the story's observable scenarios (rpg-project#1583,
// S6c-2): an NPC at a table plays from his own machine, in the new dialect:
// routines with states, steps `on: rolled` and `on: dealt` that pick lists
// stated `from: table`, a style written as a bundle.

// machineSite launches the small table site with the replacements given (old,
// new pairs), loaded WITH the table's senders as a host does, for alice, bob and
// carol.
func machineSite(t *testing.T, pairs ...string) *tableScene {
	t.Helper()
	s := &tableScene{t: t, sess: newFakeSessions(), encs: newFakeEncounters(), dice: &tableDice{},
		now: time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC), driver: session.Driver()}
	people := []string{"alice", "bob", "carol"}
	sheets := make([]*character.Data, 0, len(people))
	for _, id := range people {
		sheet := talkingFighter(id)
		sheet.Wallet = currency.FromCopper(1000)
		sheets = append(sheets, sheet)
	}
	s.chars = newFakeCharacters(sheets...)
	s.manager()
	compiled, err := dungeonspec.LoadWith(&dungeonspec.LoadInput{Raw: []byte(tableSiteText(t, pairs...)), SendersFor: session.SendersFor})
	require.NoError(t, err, "the site loads with the table's senders")
	_, err = s.mgr.Launch(context.Background(), &session.LaunchInput{
		Session: "sess", DungeonKey: "table-games-site", Dungeon: &compiled, Party: people,
	})
	require.NoError(t, err)

	return s
}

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
          - { keep: { best_scores: 2 } }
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

// finishTurn is a player's whole turn: roll, show, keep every die.
func (s *tableScene) finishTurn(member string) {
	s.t.Helper()
	s.move(member, session.TableMoveRoll)
	s.move(member, session.TableMoveShow)
	s.move(member, session.TableMoveKeep, 0, 1, 2, 3, 4)
}

// drunkRoll is the dice guard-1 keeps on his first roll after he is bought a
// drink: the second hand is dealt, a line is said to him, and his turn comes
// after bob's.
func drunkRoll(t *testing.T, roll []int) int {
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

	return firstKept(t, s, "guard-1", played)
}

func TestAGamblerKeepsByHisRollFromABundleOnHim(t *testing.T) {
	// precondition, positive first: the style is a bundle placed on him.
	compiled, err := dungeonspec.LoadWith(&dungeonspec.LoadInput{
		Raw: []byte(tableSiteText(t,
			"conversations:\n  the-gifts:\n", "conversations:\n"+roundsLine+"  the-gifts:\n",
			"games:\n  ladys-favor:", threesGambler+gamblerRoutine+"games:\n  ladys-favor:",
			guard1Own, guard1Own+"          - use: the-rounds\n        behaviors: [ { id: gambler, use: gambler } ]\n")),
		SendersFor: session.SendersFor,
	})
	require.NoError(t, err)
	for _, m := range compiled.Monsters {
		if m.ID != "guard-1" {
			continue
		}
		rows := m.Behaviors.Instances[0].Instance.Table["drunk-hand"]
		require.Len(t, rows, 1)
		require.Len(t, rows[0].Rows, 2, "the bundle is a group of his rows")
	}

	// sober, he keeps by one rule: the best two scores.
	sober := gamblerSite(t)
	sober.script(3, 3, 5, 1, 6, 1)
	require.NoError(t, sober.deal())
	require.Equal(t, 3, firstKept(t, sober, "guard-1", 0), "sober: best two scores of 3 3 5 1 6 are the 3s and the 1")

	// drunk, a row tests his actual roll.
	require.Equal(t, 2, drunkRoll(t, []int{3, 3, 5, 1, 6}), "two 3s showing: the row keeps the 3s")
	require.Equal(t, 3, drunkRoll(t, []int{3, 1, 5, 6, 2}), "one 3 showing: the first row is not open, the second keeps his best three")
}

// ---- scenario 2a: the caught cheater, at the same table -------------------------

const watcherRoutine = `behaviorDefinitions:
  watcher:
    recipe:
      ref: site:behaviors:watcher
      initial: calm
      states:
        calm:
          transitions:
            - on: caught
              to: wary
              reason: he caught a cheat
        wary:
          transitions:
            - on: dealt
              do:
                - pick: watch-hand
    table:
      watch-hand:
        from: table
        rows:
          - { watch: true }
`

// cheatSiteWith is the cheat site (a game with a turn cheat, a table that
// allows it) with the guard-1 routine and the other replacements given.
func cheatSiteWith(t *testing.T, routine string, pairs ...string) *tableScene {
	t.Helper()
	all := append([]string{
		cheatGame, cheatGames, cheatStake, cheatTable,
		"games:\n  ladys-favor:", routine + "games:\n  ladys-favor:",
		guard1Own, guard1Own + "        behaviors: [ { id: policy, use: " + routineID(routine) + " } ]\n",
	}, pairs...)

	return machineSite(t, all...)
}

// routineID is the id of the one behavior definition in a routine's text.
func routineID(routine string) string {
	return strings.TrimSuffix(strings.TrimSpace(strings.SplitN(strings.SplitN(routine, "behaviorDefinitions:\n", 2)[1], "\n", 2)[0]), ":")
}

// aCaughtHand deals alice, bob and carol a hand, bob watches (a 20) and alice
// turns her first die with a cheat roll of cheat; each guard stands at 9, so a
// cheat roll of 5 is beaten by every seat and one of 20 by none.
func aCaughtHand(t *testing.T, routine string, cheat int, pairs ...string) *tableScene {
	t.Helper()
	s := cheatSiteWith(t, routine, pairs...)
	script := append(append([]int{}, handScript()[:10]...), 3, 3, 3, 3, 3)
	s.script(append(script, 20, cheat)...)
	for _, who := range []string{"alice", "bob", "carol"} {
		s.move(who, session.TableMoveSit)
	}
	s.move("alice", session.TableMoveDeal)
	s.move("alice", session.TableMoveRoll)
	_, err := s.watch("bob")
	require.NoError(t, err)
	_, err = s.turn("alice", 0, 5)
	require.NoError(t, err)

	return s
}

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
	require.Equal(t, "wary", s.guardState("guard-1"), "`caught` landed naming her, and he moved on the moment itself")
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
	total := s.tablePot() + s.sitting().Table.Carry
	for _, c := range s.coinsOf() {
		total += c
	}
	for _, p := range s.sitting().Purses {
		total += p
	}

	return total
}

// A GUARD WHO IS IN A FIGHT, off the world's clock, folds when his turn comes:
// nothing is rolled for him, every seat is told, the player's verb succeeds, and
// coins are conserved. Positive first: dealt in and able, he plays his first hand.
func TestAGuardInAFightFoldsHisSeat(t *testing.T) {
	s := gamblerSite(t)
	for _, who := range []string{"alice", "bob"} {
		_, err := s.rawMove(who, session.TableMoveSit)
		require.NoError(t, err)
	}
	_, err := s.rawMove("alice", session.TableMoveDeal)
	require.NoError(t, err)
	require.Contains(t, recordKinds(t, s), tableplay.StepRolled, "positive first: guard-1 was dealt in and played")
	for _, who := range []string{"alice", "bob"} {
		s.finishTurn(who)
	}

	// the second hand: guard-2, alice, bob, guard-1.
	before := s.sitting().Purses["guard-1"]
	_, err = s.rawMove("alice", session.TableMoveDeal)
	require.NoError(t, err)
	dealtIn := s.sitting().Purses["guard-1"]
	require.Equal(t, before-20, dealtIn, "guard-1 is dealt in to the second hand")
	s.finishTurn("alice")
	s.move("bob", session.TableMoveRoll)
	s.move("bob", session.TableMoveShow)

	s.startAFightWith("guard-1")
	pot, coins := s.tablePot(), s.tableCoins()
	s.dice.mark()
	_, err = s.rawMove("bob", session.TableMoveKeep, 0, 1, 2, 3, 4)
	require.NoError(t, err, "the player's verb succeeds")

	var folds []tableplay.Step
	for _, st := range recordSteps(t, s) {
		if st.Kind == tableplay.StepFolded {
			folds = append(folds, st)
		}
	}
	require.Len(t, folds, 1)
	require.Equal(t, "guard-1", folds[0].Seat)
	require.Empty(t, s.dice.log, "no die was rolled for him")
	require.Equal(t, dealtIn, s.sitting().Purses["guard-1"], "his stake stays in the pot")
	require.Positive(t, pot)
	require.Equal(t, coins, s.tableCoins(), "coins are conserved through the fold and the settle")
	for _, who := range []string{"alice", "bob", "carol"} {
		var told bool
		for _, act := range tableActs(t, s.mgr, who) {
			told = told || (act.Step.Kind == tableplay.StepFolded && act.Step.Seat == "guard-1")
		}
		require.True(t, told, "%s is told the guard folded", who)
	}
}

// A GUARD IN A FIGHT FROM THE START SITS OUT THE DEAL: hostile to the party and
// in sight of it, both guards are off the world's clock when the hand is dealt.
// Positive first: the same site with a neutral stance deals them in.
func TestAGuardInAFightSitsOutTheDeal(t *testing.T) {
	neutral := machineSite(t)
	require.NoError(t, neutral.deal())
	require.Equal(t, 280, neutral.sitting().Purses["guard-1"], "positive first: neutral, he is dealt in")

	s := machineSite(t, "    stance: neutral\n", "    stance: hostile\n")
	require.NoError(t, s.deal())
	require.Equal(t, 300, s.sitting().Purses["guard-1"], "in a fight, no stake is taken")
	require.Equal(t, 2*20, s.tablePot(), "the pot is alice's and bob's")
	require.NotContains(t, recordKinds(t, s), tableplay.StepRolled, "and no die is rolled for either guard")
	require.Contains(t, recordKinds(t, s), tableplay.StepNotDealt)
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
	require.Positive(t, traces["guard-1"])
	t.Logf("one hand, two guards with no machine: %d traces for guard-1, %d for guard-2, %d table steps",
		traces["guard-1"], traces["guard-2"], kinds["table_step"])
}
