// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/currency"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// table_teller_test.go is THE TABLE TELLING NPC SEATS THROUGH THE DOOR
// (rpg-project#1583, S6c): a guard with a machine is told what a player in his
// seat would be told, his machine answers from its own lists (`from: table`),
// and nobody else learns that he was asked.

const (
	guard1Own = "      guard-1:\n        faction: garrison\n        options:\n          - use: the-gifts\n"
	guard2Own = "      guard-2:\n        faction: garrison\n        options:\n          - use: the-gifts\n"
)

// deal sits alice and bob and has alice deal.
func (s *tableScene) deal() error {
	s.t.Helper()
	for _, who := range []string{"alice", "bob"} {
		_, err := s.rawMove(who, session.TableMoveSit)
		require.NoError(s.t, err)
	}
	_, err := s.rawMove("alice", session.TableMoveDeal)
	if err == nil {
		s.playTheTableOn()
	}

	return err
}

// firstKept is how many dice a guard kept the first time he kept.
func firstKept(t *testing.T, s *tableScene, guard string, skip int) int {
	t.Helper()
	for _, st := range recordSteps(t, s)[skip:] {
		if st.Kind == tableplay.StepKept && st.Seat == guard {
			return len(st.Faces)
		}
	}
	require.Fail(t, "the guard never kept", guard)

	return 0
}

// firstKeptFaces is the faces a guard kept the first time he kept, after the
// first skip steps of the record: the dice by face, not by count.
func firstKeptFaces(t *testing.T, s *tableScene, guard string, skip int) []int {
	t.Helper()
	for _, st := range recordSteps(t, s)[skip:] {
		if st.Kind == tableplay.StepKept && st.Seat == guard {
			return st.Faces
		}
	}
	require.Fail(t, "the guard never kept", guard)

	return nil
}

// sendersGambler is one behavior definition: a gambler whose step on his roll
// picks the `hand` list, stated as the table's.
func sendersGambler(rows string) string {
	return "  gambler:\n    recipe:\n      ref: site:behaviors:gambler\n      initial: calm\n" +
		"      states:\n        calm:\n          transitions:\n            - on: rolled\n              do:\n                - pick: hand\n" +
		"    table:\n      hand:\n        from: table\n        rows:\n" + rows
}

// wary is a gambler that is calm until a hand is dealt to him, wary after, and
// picks the `hand` list on his roll only once he is wary.
func warySender(rows string) string {
	return "  wary-gambler:\n    recipe:\n      ref: site:behaviors:wary-gambler\n      initial: calm\n" +
		"      states:\n        calm:\n          transitions:\n            - on: dealt\n              to: wary\n              reason: a hand is dealt\n" +
		"        wary:\n          transitions:\n            - on: rolled\n              do:\n                - pick: hand\n" +
		"    table:\n      hand:\n        from: table\n        rows:\n" + rows
}

// guardState is the state of a guard's machine in the stored run.
func (s *tableScene) guardState(id string) string {
	s.t.Helper()
	enc, err := s.mgr.LoadWorldForTest(context.Background(), "sess")
	require.NoError(s.t, err)
	for _, m := range enc.ToData().Members {
		if string(m.ID) != id || m.Behaviors == nil {
			continue
		}
		for _, instance := range m.Behaviors.Progress.Instances {
			if instance.ID == m.Behaviors.BodyInstance {
				return instance.Blob.State
			}
		}
	}
	require.FailNow(s.t, "no machine", id)

	return ""
}

// machineScene launches the small table site for alice, bob and carol with the
// routines given bound to guard-1 (and guard-2 when it names one), the site
// loaded WITH the table's senders as a host does.
func machineScene(t *testing.T, routines, guard1, guard2 string) *tableScene {
	t.Helper()
	bind := func(own, id string) string {
		if id == "" {
			return own
		}

		return own + "        behaviors: [ { id: " + id + ", use: " + id + " } ]\n"
	}
	text := tableSiteText(t,
		"games:\n  ladys-favor:", "behaviorDefinitions:\n"+routines+"games:\n  ladys-favor:",
		guard1Own, bind(guard1Own, guard1),
		guard2Own, bind(guard2Own, guard2),
	)
	s := &tableScene{t: t, sess: newFakeSessions(), encs: newFakeEncounters(), dice: &tableDice{},
		now: time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC), driver: session.Driver(), machined: true}
	people := []string{"alice", "bob", "carol"}
	sheets := make([]*character.Data, 0, len(people))
	for _, id := range people {
		sheet := talkingFighter(id)
		sheet.Wallet = currency.FromCopper(1000)
		sheets = append(sheets, sheet)
	}
	s.chars = newFakeCharacters(sheets...)
	s.manager()
	compiled, err := dungeonspec.LoadWith(&dungeonspec.LoadInput{Raw: []byte(text), SendersFor: session.SendersFor})
	require.NoError(t, err, "the site loads with the table's senders")
	_, err = s.mgr.Launch(context.Background(), &session.LaunchInput{
		Session: "sess", DungeonKey: "table-games-site", Dungeon: &compiled, Party: people,
	})
	require.NoError(t, err)

	return s
}

func TestAGuardKeepsByTheRowHisMachinePicks(t *testing.T) {
	s := machineScene(t, sendersGambler("          - { keep: { faces: [3] } }\n"), "gambler", "")
	// guard-1 rolls [3 3 5 1 6]; the door's pick then rolls one die; the rest are ones.
	s.script(3, 3, 5, 1, 6, 1)
	require.NoError(t, s.deal())
	require.Equal(t, 2, firstKept(t, s, "guard-1", 0), "the row said keep the 3s: two dice")
}

// downGuard puts a guard's creature down in the stored run.
func (s *tableScene) downGuard(id string) {
	s.t.Helper()
	found := false
	for i := range s.sess.byID["sess"].NPCs {
		if s.sess.byID["sess"].NPCs[i].ID == id {
			s.sess.byID["sess"].NPCs[i].HitPoints = 0
			found = true
		}
	}
	require.True(s.t, found, "guard %s is in the run", id)
}

// tablePot is the open hand's pot, in copper.
func (s *tableScene) tablePot() int {
	hand := mustView(s.t, s.sitting()).Hand
	if hand == nil {
		return 0
	}

	return hand.Pot
}

// ASKING TELLS NOBODY: the landings a guard's machine took write only
// record-only entries, so no player's acts or events hold that he was asked,
// which state he is in, or which row answered. Positive first: the author's
// record holds the landings, and the guard's row was carried out.
func TestTheLandingsTellNobodyElse(t *testing.T) {
	s := machineScene(t, sendersGambler("          - { keep: { faces: [3] } }\n"), "gambler", "")
	s.script(3, 3, 5, 1, 6, 1)
	require.NoError(t, s.deal())
	require.Equal(t, 2, firstKept(t, s, "guard-1", 0), "precondition: the row was carried out")

	out, err := readRecord(s.mgr, "")
	require.NoError(t, err)
	landings, moved := 0, 0
	for _, ev := range out.Events {
		switch ev.Beat {
		case "behavior_decision", "answered", "table":
			landings++
			require.Empty(t, ev.Audience, "a landing's %s entry is told to no one", ev.Beat)
		case "table_step":
			body, err := session.TableStepOfRecord(ev.Fields)
			require.NoError(t, err)
			if body.Step.Kind == tableplay.StepMoved {
				moved++
				require.Empty(t, ev.Audience, "what the table did with his answer is told to no one")
			}
		}
	}
	require.Positive(t, landings, "the author's record holds the landings")
	require.Positive(t, moved, "and what the table did with his answer")

	for _, who := range []string{"alice", "bob", "carol"} {
		for _, kind := range kindsOf(t, s, who) {
			require.NotEqual(t, tableplay.StepMoved, kind, "%s is not told what a guard answered", who)
		}
		for _, act := range tableActs(t, s.mgr, who) {
			require.NotContains(t, asJSON(t, act), "gambler", "%s holds nothing of his routine", who)
			require.NotContains(t, asJSON(t, act), "calm", "%s holds nothing of his state", who)
		}
	}
}

// A GUARD WHOSE CREATURE IS DOWN SITS THE DEAL OUT: the bug this closes (the
// table never looked, so a downed guard kept rolling and keeping). Positive
// first: an able guard is dealt in and plays.
func TestAGuardWhoCannotActSitsOutTheDeal(t *testing.T) {
	able := machineScene(t, sendersGambler("          - { keep: { faces: [3] } }\n"), "gambler", "")
	require.NoError(t, able.deal())
	require.Equal(t, 20, able.sitting().Settings.Stake.Copper)
	require.Equal(t, 280, able.purse("guard-1"), "an able guard's stake is taken")
	require.Contains(t, recordKinds(t, able), tableplay.StepRolled)

	s := machineScene(t, sendersGambler("          - { keep: { faces: [3] } }\n"), "gambler", "")
	for _, who := range []string{"alice", "bob"} {
		_, err := s.rawMove(who, session.TableMoveSit)
		require.NoError(t, err)
	}
	s.downGuard("guard-1")
	coinsBefore := s.coinsOf()
	s.dice.mark()
	_, err := s.rawMove("alice", session.TableMoveDeal)
	require.NoError(t, err)

	require.Equal(t, 300, s.purse("guard-1"), "his purse is unchanged")
	require.Equal(t, 3*20, s.tablePot(), "the pot is the stakes of those dealt in: alice, bob and guard-2")
	for _, st := range recordSteps(t, s) {
		require.False(t, st.Kind == tableplay.StepRolled && st.Seat == "guard-1", "no die was rolled for him")
	}
	for _, who := range []string{"alice", "bob", "carol"} { // carol sees the table too: a public step reaches her
		var notDealt []string
		for _, act := range tableActs(t, s.mgr, who) {
			if act.Step.Kind == tableplay.StepNotDealt {
				notDealt = append(notDealt, act.Step.Seat)
			}
		}
		require.Equal(t, []string{"guard-1"}, notDealt, "%s is told who sat the hand out", who)
	}
	require.Equal(t, coinsBefore["bob"]-20, s.coins("bob"))
	require.Equal(t, coinsBefore["alice"]-20, s.coins("alice"))
}

// A GUARD WHO GOES DOWN MID-HAND FOLDS WHEN HIS TURN COMES: nothing is rolled
// for him, a `folded` step is told to every seat, the hand goes on, and his stake
// stays in the pot.
func TestAGuardWhoCannotActFoldsHisSeat(t *testing.T) {
	s := machineScene(t, sendersGambler("          - { keep: { faces: [3] } }\n"), "gambler", "")
	for _, who := range []string{"alice", "bob"} {
		_, err := s.rawMove(who, session.TableMoveSit)
		require.NoError(t, err)
	}
	// the first hand is played through, so the button moves: in the second the
	// order is guard-2, alice, bob, guard-1, and guard-1's turn comes after bob's.
	s.move("alice", session.TableMoveDeal)
	for _, who := range []string{"alice", "bob"} {
		s.move(who, session.TableMoveRoll)
		s.move(who, session.TableMoveShow)
		s.move(who, session.TableMoveKeep, 0, 1, 2, 3, 4)
	}
	before := s.purse("guard-1")
	s.move("alice", session.TableMoveDeal)
	for _, who := range []string{"alice", "bob"} {
		s.move(who, session.TableMoveRoll)
		s.move(who, session.TableMoveShow)
		if who == "alice" {
			s.move(who, session.TableMoveKeep, 0, 1, 2, 3, 4)
		}
	}
	dealtIn := s.purse("guard-1")
	require.Equal(t, before-20, dealtIn, "positive first: guard-1 is dealt in to the second hand")

	// bob's keep passes the turn round to guard-1, who has gone down.
	s.downGuard("guard-1")
	pot := s.tablePot()
	s.dice.mark()
	_, err := s.rawMove("bob", session.TableMoveKeep, 0, 1, 2, 3, 4)
	require.NoError(t, err)

	var folds []tableplay.Step
	for _, st := range recordSteps(t, s) {
		if st.Kind == tableplay.StepFolded {
			folds = append(folds, st)
		}
	}
	require.Len(t, folds, 1)
	require.Equal(t, "guard-1", folds[0].Seat)
	require.Empty(t, s.dice.log, "no die was rolled for him, and no other: the hand ended")
	require.Equal(t, dealtIn, s.purse("guard-1"), "his stake stays in the pot, never returned")
	require.Positive(t, pot)
	for _, who := range []string{"alice", "bob", "carol"} {
		var told bool
		for _, act := range tableActs(t, s.mgr, who) {
			told = told || (act.Step.Kind == tableplay.StepFolded && act.Step.Seat == "guard-1")
		}
		require.True(t, told, "%s is told the guard folded", who)
	}
}

// THE NO-HAND CASE: when the guards' own answers leave too few seats the player
// is told plainly that no hand opened and why.
func TestAPlayerIsToldWhyNoHandOpened(t *testing.T) {
	s := machineScene(t, sendersGambler("          - { keep: { faces: [3] } }\n"), "", "")
	_, err := s.rawMove("alice", session.TableMoveSit)
	require.NoError(t, err)
	s.downGuard("guard-1")
	s.downGuard("guard-2")
	before := s.coinsOf()
	out, err := s.rawMove("alice", session.TableMoveDeal)
	require.NoError(t, err, "the deal is not refused")
	require.Nil(t, out.Table.Hand, "no hand opened")
	var kinds []tableplay.StepKind
	for _, act := range tableActs(t, s.mgr, "alice") {
		kinds = append(kinds, act.Step.Kind)
		if act.Step.Kind == tableplay.StepNoHand {
			require.Contains(t, act.Step.Detail[0], "could play the hand")
		}
	}
	require.Contains(t, kinds, tableplay.StepNotDealt)
	require.Contains(t, kinds, tableplay.StepNoHand, "alice is told, in a step, that no hand opened")
	require.Equal(t, before, s.coinsOf(), "no coin moved")
}

// recordKinds is the kinds of table steps the run's record holds.
func recordKinds(t *testing.T, s *tableScene) []tableplay.StepKind {
	t.Helper()
	var out []tableplay.StepKind
	for _, st := range recordSteps(t, s) {
		out = append(out, st.Kind)
	}

	return out
}

// handOutcome is everything a hand left: what each seat was told, the coins, his
// state, and how often his machine moved and each moment was told him.
type handOutcome struct {
	acts       map[string]string
	coins      map[string]int
	purses     map[string]int
	state      string
	stateBeats int
	told       map[string]int
}

// playTwoHands plays two hands at the table with a wary gambler. Between every
// two verbs, when restart is set, the host's manager is built again over the
// same stores: a restart at every point the verbs' boundaries allow, among them
// the one between his seat's roll and bob's keep (a guard's own roll and keep are
// one run inside a player's verb, so there is no boundary between them; the one
// before the verb that plays him is the nearest there is).
func playTwoHands(t *testing.T, restart bool) handOutcome {
	t.Helper()
	s := machineScene(t, warySender("          - { keep: { faces: [3] } }\n"), "wary-gambler", "")
	step := func() {
		if restart {
			s.manager()
		}
	}
	for _, who := range []string{"alice", "bob"} {
		s.move(who, session.TableMoveSit)
		step()
	}
	s.script(3, 3, 5, 1, 6, 1)
	_, err := s.rawMove("alice", session.TableMoveDeal)
	require.NoError(t, err)
	step()
	s.playTheTableOn()
	step()
	for _, who := range []string{"alice", "bob"} {
		for _, kind := range []session.TableMoveKind{session.TableMoveRoll, session.TableMoveShow} {
			s.move(who, kind)
			step()
		}
		s.move(who, session.TableMoveKeep, 0, 1, 2, 3, 4)
		step()
	}
	s.script(3, 3, 5, 1, 6, 1, 3, 3, 3, 3, 3, 3)
	_, err = s.rawMove("alice", session.TableMoveDeal)
	require.NoError(t, err)
	step()
	s.playTheTableOn()
	step()
	s.finishTurn("alice")
	step()
	s.move("bob", session.TableMoveRoll)
	step()
	s.move("bob", session.TableMoveShow)
	step() // saved here: his turn comes with the verb that follows
	_, err = s.rawMove("bob", session.TableMoveKeep, 0, 1, 2, 3, 4)
	require.NoError(t, err)
	step()
	s.playTheTableOn()

	out := handOutcome{acts: map[string]string{}, coins: s.coinsOf(), purses: s.purses(),
		state: s.guardState("guard-1"), told: map[string]int{}}
	for _, who := range []string{"alice", "bob", "carol"} {
		out.acts[who] = orderingKey.ReplaceAllString(asJSON(t, tableActs(t, s.mgr, who)), "ID")
	}
	events, err := readRecord(s.mgr, "")
	require.NoError(t, err)
	for _, ev := range events.Events {
		if ev.Beat == "state" {
			out.stateBeats++
		}
	}
	for _, l := range landingsSince(t, s, 0) {
		if l.Member == "guard-1" {
			out.told[l.Moment]++
		}
	}

	return out
}

// A HAND SAVED AT EVERY BOUNDARY RESUMES AS THE UNINTERRUPTED HAND ENDS: his state
// is the state he had, each seat was told the same, the coins are the same, his
// machine moved once (calm to wary, on the first deal) and each moment was
// told him once for each time it happened, never twice.
func TestAHandSavedMidwayResumesWithHisState(t *testing.T) {
	straight := playTwoHands(t, false)
	require.Equal(t, "wary", straight.state, "precondition: the deal of the first hand moved him")
	require.Equal(t, 1, straight.stateBeats, "his machine moved once")
	require.Equal(t, 2, straight.told["dealt"], "told he was dealt in once a hand, twice in all")
	require.Equal(t, 2, straight.told["dealing"])

	resumed := playTwoHands(t, true)
	require.Equal(t, straight.state, resumed.state, "after every restart he is the state he had")
	require.Equal(t, 1, resumed.stateBeats, "no step of his machine fired twice")
	require.Equal(t, straight.told, resumed.told, "no moment was told him twice, none missed")
	require.Equal(t, straight.acts, resumed.acts, "every seat was told the same")
	require.Equal(t, straight.coins, resumed.coins, "the coins of the players are the same")
	require.Equal(t, straight.purses, resumed.purses, "and the purses")
}

// A VERB THAT FAILS AFTER A LANDING SAVES NOTHING: his machine stepped in memory
// when the deal told him, and the roll then failed; the stored run is as it
// was, so he is still calm and the sitting holds no hand.
func TestAVerbThatFailsAfterALandingSavesNothing(t *testing.T) {
	s := machineScene(t, warySender("          - { keep: { faces: [3] } }\n"), "wary-gambler", "")
	for _, who := range []string{"alice", "bob"} {
		_, err := s.rawMove(who, session.TableMoveSit)
		require.NoError(t, err)
	}
	before := asJSON(t, s.sitting())
	beforeRecord, err := readRecord(s.mgr, "")
	require.NoError(t, err)

	s.dice.broken = context.DeadlineExceeded
	_, err = s.rawMove("alice", session.TableMoveDeal)
	require.Error(t, err, "the roll after the landing failed, so the verb did")
	require.Equal(t, "calm", s.guardState("guard-1"), "the landing's state change was not saved")
	require.Equal(t, before, asJSON(t, s.sitting()), "nor was the table's")
	afterRecord, err := readRecord(s.mgr, "")
	require.NoError(t, err)
	require.Equal(t, beforeRecord.Events, afterRecord.Events, "and the record gained nothing")

	s.dice.broken = nil
	require.NoError(t, s.deal2())
	require.Equal(t, "wary", s.guardState("guard-1"), "positive first: the same deal, with working dice, moves him")
}

// deal2 is deal for a table whose players already sat.
func (s *tableScene) deal2() error {
	_, err := s.rawMove("alice", session.TableMoveDeal)

	return err
}

// THE DIE ORDER IS FIXED AND SO IS THE HAND: two replays of one save with the
// same dice give the same record, entry for entry (ordering keys aside).
func TestTheSameSaveReplaysTheSameHand(t *testing.T) {
	play := func() []string {
		s := machineScene(t, warySender("          - { keep: { faces: [3] } }\n"), "wary-gambler", "")
		s.script(3, 3, 5, 1, 6, 1)
		require.NoError(t, s.deal())
		out, err := readRecord(s.mgr, "")
		require.NoError(t, err)
		var lines []string
		for _, ev := range out.Events {
			lines = append(lines, ev.Beat+" "+string(ev.Fields))
		}

		return lines
	}
	first, second := play(), play()
	require.NotEmpty(t, first)
	require.Equal(t, len(first), len(second))
	norm := func(in []string) []string {
		out := make([]string, len(in))
		for i, l := range in {
			out[i] = orderingKey.ReplaceAllString(l, "ID")
		}

		return out
	}
	require.Equal(t, norm(first), norm(second), "the same save and the same dice replay the same hand")
}

// THE OLD WORDS ARE REFUSED BY NAME AND NEVER RUN. The session no longer asks the
// side door, so a site that still wrote the old words would have loaded and its
// guards quietly played the default: a style vanishing from a site that loads.
// The encounter now refuses them when the site loads, in its own sentence, with
// a pointer to the replacement: a `play:` row, a game's `ways`. Positive first:
// the new dialect (a list that states `from: table`) loads, launches and plays.
func TestARetiredWordInASiteIsRefusedAtLoadWithTheEncountersSentenceAndNeverRuns(t *testing.T) {
	ok := machineScene(t, sendersGambler("          - { keep: { faces: [3] } }\n"), "gambler", "")
	ok.script(3, 3, 5, 1, 6, 1)
	require.NoError(t, ok.deal())
	require.Equal(t, 2, firstKept(t, ok, "guard-1", 0), "positive first: the new dialect plays")

	careful := "  plays:\n    recipe:\n      ref: site:behaviors:plays\n      initial: ready\n      states:\n        ready:\n          transitions:\n            - on: time\n              do:\n                - pick: time\n" +
		"    table:\n      time: [ { hold: {} } ]\n      table: [ { play: careful } ]\n"
	for name, tc := range map[string]struct {
		pairs []string
		words []string
	}{
		"a play row": {
			pairs: []string{
				"games:\n  ladys-favor:", "behaviorDefinitions:\n" + careful + "games:\n  ladys-favor:",
				guard1Own, guard1Own + "        behaviors: [ { id: plays, use: plays } ]\n"},
			words: []string{"`play` is retired", "a style of play is a bundle of the table's rows", "from: <sender>"},
		},
		"a game's ways": {
			pairs: []string{"    slots: [Wish, Wager, Leap, Favor, Fortune]\n",
				"    slots: [Wish, Wager, Leap, Favor, Fortune]\n    ways:\n      only-threes: { keepFaces: [3] }\n"},
			words: []string{"games.ladys-favor.ways", "`ways` on a game is retired", "`bundles:` with `from: <sender>`"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := dungeonspec.LoadWith(&dungeonspec.LoadInput{Raw: []byte(tableSiteText(t, tc.pairs...)), SendersFor: session.SendersFor})
			require.Error(t, err, "the site is refused when it loads, so the session is never handed it")
			for _, word := range tc.words {
				require.Contains(t, err.Error(), word)
			}
		})
	}
}

// ---- helpers shared with the scenarios ----

// machineSite launches the small table site with the replacements given (old,
// new pairs), loaded WITH the table's senders as a host does, for alice, bob and
// carol.
func machineSite(t *testing.T, pairs ...string) *tableScene {
	t.Helper()
	s := &tableScene{t: t, sess: newFakeSessions(), encs: newFakeEncounters(), dice: &tableDice{},
		now: time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC), driver: session.Driver(), machined: true}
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

// finishTurn is a player's whole turn: roll, show, keep every die.
func (s *tableScene) finishTurn(member string) {
	s.t.Helper()
	s.move(member, session.TableMoveRoll)
	s.move(member, session.TableMoveShow)
	s.move(member, session.TableMoveKeep, 0, 1, 2, 3, 4)
}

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
