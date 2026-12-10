// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

// table_fight_test.go is BASE GAME S17 (rpg-project#1617, ruling 32 on
// rpg-project#851): when a fight breaks out at a table, everyone is kicked
// and refunded. A fight that includes ANY creature seated at a table calls
// the hand in progress off for the whole table, in the commit of the verb that
// formed it. Played on the small site (testdata/table-games-site.yaml) with
// alice, bob and carol: alice and bob sit, guard-1 and guard-2 are the table's
// guards, carol sits nowhere.

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/currency"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// wordsCalledOffByAFight is what every seat reads when a fight calls the hand
// off: a placeholder of the operator's, written out here so a change of the
// words is a change of this test.
const wordsCalledOffByAFight = "The hand was called off: someone at the table is in a fight."

// aHandWithACup seats alice and bob (bob sitting out the hand when bobSitsOut),
// deals, and has alice roll: her dice are under her cup. Every seat that paid
// has paid 20 cp.
func aHandWithACup(t *testing.T, bobSitsOut bool) *tableScene {
	t.Helper()
	s := newGamblerlessSite(t)
	for _, who := range []string{"alice", "bob"} {
		_, err := s.rawMove(who, session.TableMoveSit)
		require.NoError(t, err)
	}
	if bobSitsOut {
		_, err := s.rawMove("bob", session.TableMoveSitOut)
		require.NoError(t, err)
	}
	_, err := s.rawMove("alice", session.TableMoveDeal)
	require.NoError(t, err)
	s.playTheTableOn()
	s.dice.mark()
	_, err = s.rawMove("alice", session.TableMoveRoll)
	require.NoError(t, err)
	require.NotEmpty(t, s.dice.log, "precondition: her dice are rolled, under her cup")
	require.NotNil(t, mustView(t, s.sitting()).Hand, "precondition: a hand is open")

	return s
}

// newGamblerlessSite is the machine site with no routines on its guards: they
// play as every guard always has.
func newGamblerlessSite(t *testing.T) *tableScene { return machineSite(t) }

// strikeBy has the striker, who stands beside nobody yet, walk next to guard-1
// and strike the target: a real fight, through the session's own verbs.
func (s *tableScene) strikeBy(striker, target string) {
	s.t.Helper()
	if target != "guard-2" { // carol already stands beside guard-2; guard-1 is a step away
		_, err := s.mgr.Move(context.Background(), &session.MoveInput{
			Session: "sess", Member: striker, Path: []spatial.Position{{X: -5, Y: 10}},
		})
		require.NoError(s.t, err, "%s walks beside the guards", striker)
	}
	attack := currentDeclaration(s.t, s.mgr, "sess", striker, session.VerbAttack)
	_, err := s.mgr.Attack(context.Background(), &session.AttackInput{
		Session: "sess", Attacker: striker, Target: target, DeclarationID: attack.ID,
	})
	require.NoError(s.t, err, "%s strikes %s: the fight begins", striker, target)
}

// calledOff is what tableplay makes of the sitting before the fight, called
// off: the whole expectation of the session's call-off.
type calledOff struct {
	data    tableplay.SittingData
	wallets map[string]int
	steps   []tableplay.Step
}

// expectCalledOff runs tableplay.CallOff on the scene's sitting as it stands.
func (s *tableScene) expectCalledOff() calledOff {
	s.t.Helper()
	out, err := tableplay.CallOff(context.Background(), &tableplay.CallOffInput{Data: s.sitting(), Host: s.expectDoor()})
	require.NoError(s.t, err)
	wallets := map[string]int{}
	for _, change := range out.Wallets {
		wallets[change.Member] += change.Delta
	}

	return calledOff{data: out.Data, wallets: wallets, steps: out.Steps}
}

// holdings is every coin holder the scene has: players and guards.
func (s *tableScene) holdings() map[string]int {
	out := s.coinsOf()
	for id, copper := range s.purses() {
		out[id] = copper
	}

	return out
}

// requireCalledOff says the hand was called off exactly as tableplay calls a
// hand off, with every coin where it says, and nobody unseated.
func (s *tableScene) requireCalledOff(before map[string]int, want calledOff, seatsBefore []string) {
	s.t.Helper()
	require.Equal(s.t, asJSON(s.t, want.data), asJSON(s.t, s.sitting()),
		"the stored table is what tableplay makes of a called-off hand: counted, voided, the carry as it leaves it")
	require.Nil(s.t, mustView(s.t, s.sitting()).Hand, "no hand is open")
	for member, copper := range s.holdings() {
		require.Equal(s.t, before[member]+want.wallets[member], copper, "%s holds what the call-off gives back", member)
	}
	require.Equal(s.t, seatsBefore, seatMembers(s.t, s.sitting()), "nobody is unseated")
}

func TestAFightStruckOnASeatedPlayerCallsTheHandOff(t *testing.T) {
	s := aHandWithACup(t, false)
	before, want, total := s.holdings(), s.expectCalledOff(), s.tableCoins()
	seats := seatMembers(t, s.sitting())
	require.Equal(t, 1000-20, before["alice"], "precondition, positive first: she paid her stake")
	require.Equal(t, 300-20, before["guard-1"], "and so did a guard, from his sheet")
	require.Positive(t, want.wallets["alice"], "precondition: the call-off has a refund to give")

	s.startAFightWith("guard-1")
	s.requireCalledOff(before, want, seats)
	require.Equal(t, 1000, s.coins("alice"), "alice has her stake back, in her wallet")
	require.Equal(t, 1000, s.coins("bob"), "so has bob")
	require.Equal(t, 300, s.purse("guard-1"), "and the guard, on his sheet")
	require.Equal(t, 300, s.purse("guard-2"))
	require.Equal(t, total, s.tableCoins(), "coin is conserved")
	for _, who := range []string{"alice", "bob", "carol"} {
		var told []tableplay.Step
		for _, act := range tableActs(t, s.mgr, who) {
			if act.Step.Kind == tableplay.StepCalledOff {
				told = append(told, act.Step)
			}
		}
		require.Len(t, told, 1, "%s is told the hand was called off", who)
		require.Equal(t, []string{wordsCalledOffByAFight}, told[0].Detail, "and why")
	}
}

func TestAFightStruckOnASeatedGuardCallsTheHandOff(t *testing.T) {
	s := aHandWithACup(t, false)
	before, want, total := s.holdings(), s.expectCalledOff(), s.tableCoins()
	seats := seatMembers(t, s.sitting())
	require.Positive(t, want.wallets["guard-1"], "precondition, positive first: the guard paid, so he is owed")

	s.strikeBy("carol", "guard-1")
	s.requireCalledOff(before, want, seats)
	require.Equal(t, 300, s.purse("guard-1"), "the guard struck has his stake back on his sheet")
	require.Equal(t, 1000, s.coins("alice"))
	require.Equal(t, 1000, s.coins("bob"))
	require.Equal(t, 1000, s.coins("carol"), "carol sat nowhere, paid nothing and is paid nothing")
	require.Equal(t, total, s.tableCoins(), "coin is conserved")
}

func TestEveryStakeComesBackAndCoinIsConserved(t *testing.T) {
	// Bob sits out the hand: he paid nothing, so he is given nothing back.
	s := aHandWithACup(t, true)
	before, want, total := s.holdings(), s.expectCalledOff(), s.tableCoins()
	require.Equal(t, 1000, before["bob"], "precondition: bob paid no stake")
	require.Zero(t, want.wallets["bob"], "so the call-off owes him none")
	refunded := 0
	for _, copper := range want.wallets {
		refunded += copper
	}
	require.Equal(t, 3*20, refunded, "precondition, positive first: three seats paid, and are owed")

	s.startAFightWith("guard-1")
	s.requireCalledOff(before, want, seatMembers(t, s.sitting()))
	require.Equal(t, 1000, s.coins("bob"), "the seat that paid nothing got nothing")
	require.Equal(t, 1000, s.coins("alice"))
	require.Equal(t, total, s.tableCoins(), "returns plus what stays in the pot equal the pot")
}

// seatMembers is every member seated at the sitting, as the table shows them.
func seatMembers(t *testing.T, sitting tableplay.SittingData) []string {
	t.Helper()
	var out []string
	for _, seat := range mustView(t, sitting).Seats {
		out = append(out, seat.Member)
	}

	return out
}

func TestTheCupIsNeverShownWhenAFightCallsOffTheHand(t *testing.T) {
	s := aHandWithACup(t, false)
	faces := slices.Clone(s.dice.log)
	stepsBefore := len(recordSteps(t, s))
	actsBefore := map[string]int{}
	for _, who := range []string{"alice", "bob", "carol"} {
		actsBefore[who] = len(tableActs(t, s.mgr, who))
	}
	require.NotEmpty(t, faces)

	s.startAFightWith("guard-1")
	var kinds []tableplay.StepKind
	for _, step := range recordSteps(t, s)[stepsBefore:] {
		kinds = append(kinds, step.Kind)
		require.Empty(t, step.Faces, "no step of the call-off carries a face")
		require.Empty(t, step.Kept)
		require.Nil(t, step.View.Hand, "and the table after it holds no hand to show")
	}
	require.Equal(t, []tableplay.StepKind{tableplay.StepCalledOff, tableplay.StepButton}, kinds,
		"the record gained exactly the call-off and the button: no roll was shown, kept or compared")
	for _, who := range []string{"alice", "bob", "carol"} {
		for _, act := range tableActs(t, s.mgr, who)[actsBefore[who]:] {
			require.Empty(t, act.Step.Faces, "%s is shown no face", who)
			require.Nil(t, act.Step.View.Hand, "%s", who)
		}
	}
}

// inAFight is whether the encounter has the member on a turn clock.
func (s *tableScene) inAFight(member string) bool {
	s.t.Helper()
	enc, err := s.mgr.LoadWorldForTest(context.Background(), "sess")
	require.NoError(s.t, err)
	got, err := enc.ClockOf(&encounter.ClockOfInput{Member: encounter.MemberID(member)})
	require.NoError(s.t, err)

	return got.Kind == encounter.ClockTurn
}

// seatedAndInAFight seats alice and bob, opens no hand, and has alice strike
// guard-1: seated creatures are in a fight with no hand to call off.
func seatedAndInAFight(t *testing.T) *tableScene {
	t.Helper()
	s := newGamblerlessSite(t)
	for _, who := range []string{"alice", "bob"} {
		_, err := s.rawMove(who, session.TableMoveSit)
		require.NoError(t, err)
	}
	s.startAFightWith("guard-1")
	require.True(t, s.inAFight("alice"), "precondition: a seated player is in the fight")
	require.True(t, s.inAFight("guard-1"), "precondition: so is a seated guard")

	return s
}

// endTheFight has alice's fight dissolve by decision, as a verb does.
func (s *tableScene) endTheFight() {
	s.t.Helper()
	_, err := s.mgr.Dissolve(context.Background(), &session.DissolveInput{
		Session: "sess", Member: "alice", Cause: session.ByDecision(),
	})
	require.NoError(s.t, err)
	require.False(s.t, s.inAFight("alice"), "precondition: the fight is over")
	require.False(s.t, s.inAFight("guard-1"))
}

const wordsNoDealInAFight = "No hand can be dealt while someone at the table is in a fight."

func TestNoDealWhileASeatedCreatureIsInAFight(t *testing.T) {
	// POSITIVE FIRST: the same table, the same dealer, no fight: the deal goes through.
	calm := newGamblerlessSite(t)
	for _, who := range []string{"alice", "bob"} {
		_, err := calm.rawMove(who, session.TableMoveSit)
		require.NoError(t, err)
	}
	_, err := calm.rawMove("bob", session.TableMoveDeal)
	require.NoError(t, err, "positive first: with no fight, bob deals")

	s := seatedAndInAFight(t)
	before := s.frozen()
	for _, dealer := range []string{"bob", "alice"} {
		_, err := s.rawMove(dealer, session.TableMoveDeal)
		require.ErrorIs(t, err, session.ErrFightAtTable, "%s's deal is refused for the fight, asked fresh each time", dealer)
		require.ErrorContains(t, err, wordsNoDealInAFight)
		s.requireHeld(before, "a deal refused for a fight")
	}
}

func TestDealIsNotOfferedDuringAFight(t *testing.T) {
	// POSITIVE FIRST: between hands, with no fight, deal is offered to both seats.
	calm := newGamblerlessSite(t)
	for _, who := range []string{"alice", "bob"} {
		_, err := calm.rawMove(who, session.TableMoveSit)
		require.NoError(t, err)
	}
	require.Contains(t, movesOf(calm.tables("bob").Offers[messHall]), "deal", "positive first")

	s := seatedAndInAFight(t)
	for _, who := range []string{"alice", "bob"} {
		read := s.tables(who)
		require.NotEmpty(t, read.Offers[messHall].Moves, "%s still has moves", who)
		require.NotContains(t, movesOf(read.Offers[messHall]), "deal", "%s is not offered a deal in a fight", who)
		require.Equal(t, read.Tables[0].Offered, read.Offers[messHall].Moves, "the view and the offers agree")
	}
	require.Equal(t, []string{"sit"}, movesOf(s.tables("carol").Offers[messHall]), "carol, unseated, is offered what she was")
	out, err := s.rawMove("bob", session.TableMoveSitOut)
	require.NoError(t, err)
	require.NotContains(t, movesOf(out.Offers), "deal", "a move's own answer drops it too")
}

// OFFERED IS ACCEPTED, DURING A FIGHT TOO: for every seat and every move the
// table could be asked for, a move the seat was offered is accepted, and a deal
// or a sit it was not offered is refused (a sit_in by a seat that is not
// sitting out is accepted as a no change, as it is between hands, so it is
// not held to the second half). Each ask is made on a fresh table in the same
// state.
func TestOfferedIsAcceptedDuringAFight(t *testing.T) {
	kinds := []session.TableMoveKind{
		session.TableMoveSit, session.TableMoveLeave, session.TableMoveSitOut, session.TableMoveSitIn, session.TableMoveDeal,
	}
	offeredSomething := false
	for _, who := range []string{"alice", "bob", "carol"} {
		for _, kind := range kinds {
			s := seatedAndInAFight(t)
			offered := movesOf(s.tables(who).Offers[messHall])
			_, err := s.rawMove(who, kind)
			isOffered := slices.Contains(offered, string(kind))
			offeredSomething = offeredSomething || isOffered
			if isOffered {
				require.NoError(t, err, "%s was offered %s, so it is accepted", who, kind)
			} else if kind == session.TableMoveDeal || kind == session.TableMoveSit {
				require.Error(t, err, "%s was not offered %s, so it is refused", who, kind)
			}
		}
	}
	require.True(t, offeredSomething, "positive first: some moves were offered, so the property looked at some")
}

func TestTheNextDealWorksWhenTheFightIsOver(t *testing.T) {
	s := seatedAndInAFight(t)
	_, err := s.rawMove("bob", session.TableMoveDeal)
	require.ErrorIs(t, err, session.ErrFightAtTable, "positive first: the fight refuses the deal")
	s.manager() // a save and a load in the middle of the fight: nothing about it is stored
	before := s.frozen()
	_, err = s.rawMove("bob", session.TableMoveDeal)
	require.ErrorIs(t, err, session.ErrFightAtTable, "the rule is asked fresh after a restart")
	s.requireHeld(before, "the refused deal")
	require.NotContains(t, asJSON(t, s.sitting()), "fight", "the table holds nothing about the fight")

	s.endTheFight()
	s.script(handScript()...)
	_, err = s.rawMove("bob", session.TableMoveDeal)
	require.NoError(t, err, "the first deal after the fight just works")
	require.NotNil(t, mustView(t, s.sitting()).Hand, "a hand is open")
	require.Equal(t, 980, s.coins("alice"), "stakes are taken again")
}

func TestASeatThatSatOutStaysSatOut(t *testing.T) {
	s := newGamblerlessSite(t)
	for _, who := range []string{"alice", "bob"} {
		_, err := s.rawMove(who, session.TableMoveSit)
		require.NoError(t, err)
	}
	_, err := s.rawMove("bob", session.TableMoveSitOut)
	require.NoError(t, err)
	s.startAFightWith("guard-1")
	require.True(t, s.inAFight("alice"), "precondition: the fight is on")
	_, err = s.rawMove("alice", session.TableMoveDeal)
	require.ErrorIs(t, err, session.ErrFightAtTable)
	s.endTheFight()
	require.Contains(t, s.sitting().SittingOut, "bob", "he is still sitting out when the fight is over")

	_, err = s.rawMove("alice", session.TableMoveDeal)
	require.NoError(t, err)
	require.Equal(t, 1000, s.coins("bob"), "bob was not dealt in: no stake was taken from him")
	require.Equal(t, 980, s.coins("alice"), "positive first: she was")
}

// A FIGHT THAT INCLUDES ONLY SOME SEATED CREATURES STILL CALLS OFF THE WHOLE
// TABLE. Striking one garrison creature turns the whole garrison hostile, so a
// fight at a table of one faction takes every guard; here guard-2 is of another
// faction, neutral to the party, and is not in the fight. The hand is called
// off for him too, and no hand is dealt while guard-1 and the players fight.
func TestAWholeTableIsCalledOffWhenOnlySomeSeatsFight(t *testing.T) {
	s := machineSite(t,
		"  - {id: garrison}\ndispositions:\n",
		"  - {id: garrison}\n  - {id: wanderers}\ndispositions:\n  - between: [wanderers, party]\n    stance: neutral\n",
		guard2Own, "      guard-2:\n        faction: wanderers\n        options:\n          - use: the-gifts\n",
	)
	for _, who := range []string{"alice", "bob"} {
		_, err := s.rawMove(who, session.TableMoveSit)
		require.NoError(t, err)
	}
	_, err := s.rawMove("alice", session.TableMoveDeal)
	require.NoError(t, err)
	require.Equal(t, 280, s.purse("guard-2"), "precondition: guard-2 paid his stake into the hand")
	total := s.tableCoins()

	s.strikeBy("carol", "guard-1")
	require.True(t, s.inAFight("guard-1"), "precondition: the struck guard is in the fight")
	require.False(t, s.inAFight("guard-2"), "precondition, positive first: the other seated creature is not")
	require.Nil(t, mustView(t, s.sitting()).Hand, "the hand is called off for the whole table")
	require.Equal(t, 300, s.purse("guard-2"), "including the guard who is not fighting: his stake is back")
	require.Equal(t, 300, s.purse("guard-1"))
	require.Equal(t, total, s.tableCoins())
	_, err = s.rawMove("bob", session.TableMoveDeal)
	require.ErrorIs(t, err, session.ErrFightAtTable, "and no hand is dealt while one seated creature fights")
}

// strikeAndAsk is alice's strike on guard-1 after her walk, and how many times
// bob's sheet was asked for during the strike alone.
func (s *tableScene) strikeAndAsk() (asks int, err error) {
	s.t.Helper()
	_, merr := s.mgr.Move(context.Background(), &session.MoveInput{
		Session: "sess", Member: "alice", Path: []spatial.Position{{X: -4, Y: 10}, {X: -5, Y: 10}},
	})
	require.NoError(s.t, merr, "alice walks beside him")
	attack := currentDeclaration(s.t, s.mgr, "sess", "alice", session.VerbAttack)
	base := s.chars.asked["bob"]
	_, err = s.mgr.Attack(context.Background(), &session.AttackInput{
		Session: "sess", Attacker: "alice", Target: "guard-1", DeclarationID: attack.ID,
	})

	return s.chars.asked["bob"] - base, err
}

// A FAILED VERB CALLS NOTHING OFF: the call-off is part of the commit of the
// verb that formed the fight, so when that verb fails nothing is called off,
// nobody is refunded and nothing is saved (a payment is provisional). The
// failure is the character store going down on bob's sheet at the last ask of
// the strike, which is the call-off's refund to him.
func TestAFailedVerbCallsNothingOff(t *testing.T) {
	// POSITIVE FIRST: the same strike, the store up, calls the hand off, and the
	// dry run says how many times the strike asks for bob's sheet.
	dry := aHandWithACup(t, false)
	asks, err := dry.strikeAndAsk()
	require.NoError(t, err)
	require.Nil(t, mustView(t, dry.sitting()).Hand, "positive first: with the store up, the hand is called off")
	require.Positive(t, asks, "and the strike asked for bob's sheet, to refund him")

	// The store goes down on bob's sheet at each ask of the strike in turn. The
	// ask that is the call-off's own is the one whose failure the verb names
	// ("call off the hand"): its failure must leave everything as it was.
	reached := false
	for k := asks; k >= 1 && !reached; k-- {
		s := aHandWithACup(t, false)
		_, merr := s.mgr.Move(context.Background(), &session.MoveInput{
			Session: "sess", Member: "alice", Path: []spatial.Position{{X: -4, Y: 10}, {X: -5, Y: 10}},
		})
		require.NoError(t, merr)
		attack := currentDeclaration(t, s.mgr, "sess", "alice", session.VerbAttack)
		before := s.frozen()
		s.chars.failFrom = map[string]int{"bob": s.chars.asked["bob"] + k}
		_, err = s.mgr.Attack(context.Background(), &session.AttackInput{
			Session: "sess", Attacker: "alice", Target: "guard-1", DeclarationID: attack.ID,
		})
		if err == nil || !strings.Contains(err.Error(), "call off the hand") {
			continue
		}
		reached = true
		require.ErrorContains(t, err, "the character store is down")
		// (The strike saves the attacker's own sheet before its commit, as every
		// attack does, so the count of character saves is not held to: coin is.)
		after := s.frozen()
		require.Equal(t, before.wallets, after.wallets, "nobody's coin changed")
		require.Equal(t, before.purses, after.purses, "no guard's purse changed")
		require.Equal(t, before.sheets, after.sheets, "no guard's sheet changed")
		require.Equal(t, before.sitting, after.sitting, "the stored table is as it was")
		require.Equal(t, before.saves, after.saves, "the run saved nothing")
		require.NotNil(t, mustView(t, s.sitting()).Hand, "the hand is still open")
	}
	require.True(t, reached, "the failure was injected inside the call-off at some ask of the strike")
}

// mixedFactionSite is the table site with guard-2 of a faction of his own,
// neutral to the party: a strike on one guard then leaves the other out of the fight.
func mixedFactionSite(t *testing.T) *tableScene {
	t.Helper()

	return machineSite(t,
		"  - {id: garrison}\ndispositions:\n",
		"  - {id: garrison}\n  - {id: wanderers}\ndispositions:\n  - between: [wanderers, party]\n    stance: neutral\n",
		guard2Own, "      guard-2:\n        faction: wanderers\n        options:\n          - use: the-gifts\n",
	)
}

// calledOffActs is every called_off act each of alice, bob and carol holds.
func calledOffActs(t *testing.T, s *tableScene) map[string][]session.TableStepAct {
	t.Helper()
	out := map[string][]session.TableStepAct{}
	for _, who := range []string{"alice", "bob", "carol"} {
		for _, act := range tableActs(t, s.mgr, who) {
			if act.Step.Kind == tableplay.StepCalledOff {
				out[who] = append(out[who], act)
			}
		}
	}

	return out
}

// THE CALL-OFF NAMES NO FIGHTER: a seat out of sight of the fight reads the
// step in the same words, and the same `By`, whoever is fighting. The two
// fights differ in who is in them (guard-1 and the garrison, or guard-2 alone
// of the guards); every seat and every field of what each is told is the same.
func TestTheCallOffNamesNoFighterToAnySeat(t *testing.T) {
	read := func(striked string) map[string][]session.TableStepAct {
		s := mixedFactionSite(t)
		for _, who := range []string{"alice", "bob"} {
			_, err := s.rawMove(who, session.TableMoveSit)
			require.NoError(t, err)
		}
		_, err := s.rawMove("alice", session.TableMoveDeal)
		require.NoError(t, err)
		s.strikeBy("carol", striked)
		require.Equal(t, striked == "guard-1", s.inAFight("guard-1"), "precondition: who is in the fight differs")
		require.Equal(t, striked == "guard-2", s.inAFight("guard-2"))

		return calledOffActs(t, s)
	}
	first, second := read("guard-1"), read("guard-2")
	for _, who := range []string{"alice", "bob", "carol"} {
		require.Len(t, first[who], 1, "positive first: %s is told the call-off", who)
		require.Len(t, second[who], 1)
		a, b := first[who][0], second[who][0]
		require.Equal(t, a.By, b.By, "%s: the actor is the same whoever fights", who)
		require.Empty(t, a.Step.Seat, "the step names no seat")
		require.Equal(t, asJSON(t, a.Step), asJSON(t, b.Step), "%s: every field of the step is the same", who)
	}
}

// THE FIGHT IS ASKED OF A SEAT ONLY: someone not seated who asks to deal during a
// fight is told to sit down, as at any quiet table, and learns nothing of a fight
// she may not see. Positive first: a seated member is told about the fight. A seat
// that sits out hears about the fight too (the table is shut to every seat).
func TestAnUnseatedMemberAskingToDealIsNotToldOfTheFight(t *testing.T) {
	s := seatedAndInAFight(t)
	_, err := s.rawMove("bob", session.TableMoveDeal)
	require.ErrorIs(t, err, session.ErrFightAtTable, "positive first: a seated member is told of the fight")

	before := s.frozen()
	_, err = s.rawMove("carol", session.TableMoveDeal)
	require.ErrorIs(t, err, session.ErrNotAtTable, "carol is not seated: she is told to sit down")
	require.ErrorContains(t, err, "You are not sitting at this table. Sit down first.")
	require.NotErrorIs(t, err, session.ErrFightAtTable)
	s.requireHeld(before, "a refused deal")
}

// A CARRY IN THE POT COMES THROUGH A CALL-OFF UNTOUCHED: a fine in the open pot
// leaves more than the seats' shares, so the call-off returns every stake and
// what is left is the carry. It is exactly what tableplay.CallOff leaves, it is
// refunded to nobody (no fighter, no seat, no guard), and it joins the next hand's
// pot once the fight is over. The mutant that pays the carry out fails the
// holdings of every member; the mutant that drops it fails the next pot.
func TestTheCarryComesThroughACallOffUntouched(t *testing.T) {
	const fine = 7
	s := aHandWithACup(t, false)
	fined, err := tableplay.Fine(context.Background(), &tableplay.FineInput{
		Data: s.sitting(), Member: "alice", Amount: fine, To: tableplay.ToPot, Host: s.expectDoor(),
	})
	require.NoError(t, err)
	s.sess.byID["sess"].Tables[0] = fined.Data
	s.chars.byID["alice"].Wallet = currency.FromCopper(s.coins("alice") - fine)
	before, want, total := s.holdings(), s.expectCalledOff(), s.tableCoins()
	require.Equal(t, 4*20+fine, mustView(t, s.sitting()).Hand.Pot, "precondition, positive first: the pot holds the fine")
	require.Equal(t, fine, mustView(t, want.data).Carry, "and a call-off leaves it as the carry")

	s.startAFightWith("guard-1")
	s.requireCalledOff(before, want, seatMembers(t, s.sitting()))
	require.Equal(t, fine, mustView(t, s.sitting()).Carry, "the carry is as the call-off leaves it")
	require.Equal(t, total, s.tableCoins(), "carry included, coin is conserved")
	for member, copper := range s.holdings() {
		require.Equal(t, before[member]+want.wallets[member], copper, "%s was paid back his stake and none of the carry", member)
	}

	s.endTheFight()
	s.script(handScript()...)
	_, err = s.rawMove("bob", session.TableMoveDeal)
	require.NoError(t, err)
	require.Equal(t, 4*20+fine, mustView(t, s.sitting()).Hand.Pot, "the carry joins the next hand's pot")
}
