// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// ClockBoundaryTestSuite is the acceptance for rpg-project#294, and every test in it
// is deliberately shaped the same way: put a condition on a sheet, END A TURN
// THROUGH THE REAL VERB, and read the answer back out of what was PERSISTED.
//
// Not one of them publishes a turn event by hand. That is the whole point. The
// suites that did — conditions/dodging_test.go, helped_test.go,
// unconscious_test.go — passed for the entire time these rules were inert,
// because they were the only thing in the codebase publishing a turn boundary
// at all. The product's only publisher then was combat.TurnManager, which had
// zero call sites anywhere including its own tests, and which rpg-project#319
// Phase 6 deleted outright. The real verb these tests drive is what publishes
// a boundary now.
//
// So the assertion that matters is not "the condition reacted". It is "the game
// told it to".
type ClockBoundaryTestSuite struct {
	suite.Suite

	ctx        context.Context
	sessions   *fakeSessions
	encounters *fakeEncounters
	characters *fakeCharacters
}

func TestClockBoundarySuite(t *testing.T) { suite.Run(t, new(ClockBoundaryTestSuite)) }

func (s *ClockBoundaryTestSuite) SetupTest() { s.ctx = context.Background() }

// fight wires a two-player turn clock with alice active, and gives alice
// whatever statuses the test is about.
func (s *ClockBoundaryTestSuite) fight(aliceStatuses ...status.Data) *session.Manager {
	return s.fightAs(classes.Fighter, aliceStatuses...)
}

// fightAs is fight with alice levelled in class: a class-scaled effect reads
// its holder's levels in its own class off her level record at each use
// (rpg-project#538), so a rage is held by a barbarian and a sneak attack by a
// rogue, never by a fighter carrying a copied level.
func (s *ClockBoundaryTestSuite) fightAs(class classes.Class, aliceStatuses ...status.Data) *session.Manager {
	alice := armedFighter("alice")
	alice.ClassID = class
	alice.Levels = syntheticLevels(class, 3)

	s.sessions, s.encounters = newFakeSessions(), newFakeEncounters()
	s.characters = newFakeCharacters(alice, armedFighter("bob"))

	dice := &sequenceDice{}
	mgr, err := session.NewManager(&session.Config{StatusesLive: true, Record: session.DiscardRecord{}, Acts: session.Told(session.DiscardActs{}), Seats: newFakeSeats(), CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{},
		Dice: dice, TurnDriver: session.Pass{},
		Sessions: s.sessions, Encounters: s.encounters, Characters: s.characters,
	})
	s.Require().NoError(err)

	s.launchFight(mgr, dice, aliceStatuses)
	return mgr
}

// launchFight launches the duel on a turn clock of alice, bob and a skeleton,
// alice active, and only then gives alice the statuses the scene is about.
//
// The composition's participation census decides a fight by CONTACT sides,
// and two armed players are one side: without a monster standing in the
// fight, the very first turn end reconciles the bubble away. A skeleton beside
// alice keeps the fight a real two-sided one, so the boundaries below fire on
// turns that survive it — the skeleton's own driven turn passes, which is all
// the scene ever needed of it. It stands last in the order, where a monster
// that joined the running duel always stood.
//
// The fight forms at launch and rolls initiative there; the clock is then
// authored over it, so those rolls come from a script of their own and the
// scene's {15, 5} starts unspent, as it did when the duel was authored. The
// statuses are written after launch because a launch long-rests every
// party sheet first.
func (s *ClockBoundaryTestSuite) launchFight(mgr *session.Manager, dice *sequenceDice, aliceStatuses []status.Data) {
	s.T().Helper()
	dice.rolls = []int{10, 10, 10, 10, 10, 10}
	sc := freeRoamDuelWorld()
	sc.Monsters = []dungeonspec.MonsterPlacement{monsterAt("skel-1", refs.Monsters.Skeleton().String(), 3, 1)}
	launchScene(s.T(), mgr, sc)
	lookAgainLive(s.T(), mgr, s.characters, s.sessions, "sess")
	authorTurnClock(s.T(), s.encounters, testSession, []string{"alice", "bob", "skel-1"}, 0)
	dice.rolls, dice.next = []int{15, 5}, 0

	sheet := *s.characters.byID["alice"]
	sheet.Statuses = append(slices.Clone(sheet.Statuses), aliceStatuses...)
	s.characters.byID["alice"] = &sheet
}

func (s *ClockBoundaryTestSuite) endTurn(mgr *session.Manager, member string) {
	s.T().Helper()
	_, err := mgr.EndTurn(s.ctx, &session.EndTurnInput{
		Session: "sess", Member: member,
		DeclarationID: currentEndTurnID(s.T(), mgr, "sess", member),
	})
	s.Require().NoError(err)
}

// held is the status ref names on a member's sheet as the repository
// actually holds it — not what an in-memory object thinks — or nil. A status
// that expired but never reached disk expires again next request, forever.
func (s *ClockBoundaryTestSuite) held(id, ref string) *status.Data {
	s.T().Helper()
	sheet, err := s.characters.GetCharacter(s.ctx, id)
	s.Require().NoError(err)
	s.Require().NotNil(sheet)
	at := slices.IndexFunc(sheet.Statuses, func(held status.Data) bool { return held.ID == statusIDOf(ref) })
	if at < 0 {
		return nil
	}
	return &sheet.Statuses[at]
}

// dodgingStatus is member taking the Dodge action: the dodging status, given
// by them.
func dodgingStatus(member string) status.Data {
	return session.GivenStatusesForTest(classes.StatusRef{ID: refs.Conditions.Dodging().ID,
		With: map[string]any{status.GiverHole: member}})[0]
}

// startedRage is member's rage as it starts: the raging status as the rage
// gives it, holding the grace a rage is taken with (its first turn end is
// not checked for combat activity).
func startedRage(member string) status.Data {
	raging := session.GivenStatusesForTest(classes.StatusRef{ID: refs.Conditions.Raging().ID,
		With: map[string]any{status.GiverHole: member, "damage_bonus": 2}})[0]
	raging.Marks = []string{rageGrace}
	return raging
}

// sneakAttackOnce is the mark a used sneak attack leaves on its status until
// the once-per resets.
const sneakAttackOnce = "once sneak attack"

// TestDodgeLapsesWhenItsOwnersTurnComesAround.
//
// RAW: dodging lasts until the start of your next turn. Before this slice it
// lasted until the end of the encounter, because nothing ever published a turn
// start — so a player who dodged once was harder to hit for the whole fight.
//
// alice dodges and ends her turn; bob ends his; the clock comes back to alice
// and HER turn start is what removes it.
func (s *ClockBoundaryTestSuite) TestDodgeLapsesWhenItsOwnersTurnComesAround() {
	mgr := s.fight(dodgingStatus("alice"))
	s.Require().NotNil(s.held("alice", refs.Conditions.Dodging().String()), "alice starts the fight dodging")

	s.endTurn(mgr, "alice")
	s.Require().NotNil(s.held("alice", refs.Conditions.Dodging().String()),
		"and is STILL dodging through bob's turn — that is the whole rule")

	s.endTurn(mgr, "bob")
	s.Nil(s.held("alice", refs.Conditions.Dodging().String()),
		"alice's own turn starting is what ends it")
}

// TestSneakAttackForgetsItsDiceWhenTheTurnEnds.
//
// Once per turn, not once per fight. The flag is persisted state on the
// condition, so this asserts on the STORED BLOB rather than on presence:
// the condition is meant to survive, with its memory cleared.
func (s *ClockBoundaryTestSuite) TestSneakAttackForgetsItsDiceWhenTheTurnEnds() {
	used := session.GivenStatusesForTest(classes.StatusRef{ID: refs.Conditions.SneakAttack().ID})[0]
	used.Marks = []string{sneakAttackOnce}
	mgr := s.fightAs(classes.Rogue, used)

	s.endTurn(mgr, "alice")

	stored := s.held("alice", refs.Conditions.SneakAttack().String())
	s.Require().NotNil(stored, "the status survives; only its memory of this turn is cleared")
	s.NotContains(stored.Marks, sneakAttackOnce, "a rogue sneak attacks once per TURN, not once per fight")
}

// TestRageLapsesWhenTheBarbarianDidNothing.
//
// RAW: rage ends if your turn ends and you have neither attacked a hostile
// creature nor taken damage since your last turn. raging.go has implemented
// that correctly since long before this slice, on a turn end that never came —
// so rage was permanent, and TurnsActive was permanently 0.
//
// This is also the case Kirk used to rule out round boundaries: rage runs from
// your turn to your turn, so ending ALICE's turn is what decides it, whatever
// the round is doing.
//
// TWO turn ends, since rpg-project#295 part 2: the turn a rage STARTED is not
// checked (Kirk's ruling — "I cannot imagine activating rage would end at the
// end of the turn activated"). The intermediate assertion is what makes this a
// test of the grace rather than of a count, and it is the acceptance for that
// ruling from the far end of the chain: the grace has to survive the trip
// through resolution, the announcer seam, and the persisted sheet, not just
// the condition's own unit test.
func (s *ClockBoundaryTestSuite) TestRageLapsesWhenTheBarbarianDidNothing() {
	mgr := s.fightAs(classes.Barbarian, startedRage("alice"))
	s.Require().NotNil(s.held("alice", refs.Conditions.Raging().String()), "alice starts raging")

	// Alice's own turn ends: graced, and anchored to the round the clock says.
	s.endTurn(mgr, "alice")
	s.Require().NotNil(s.held("alice", refs.Conditions.Raging().String()),
		"the turn a rage started is not checked — it survives its own activation turn ending")

	// Round the order back to alice so she gets a SECOND turn end, this one
	// checked. Still no attack and no damage taken.
	s.endTurn(mgr, "bob")
	s.endTurn(mgr, "alice")

	s.Nil(s.held("alice", refs.Conditions.Raging().String()),
		"a barbarian who neither swung nor was hit stops raging when their NEXT turn ends")
}

// TestOneAdvanceReachesEveryoneAndEachDecidesForItself.
//
// Ending ALICE's turn crosses two boundaries: alice's turn ended, and bob's
// began. Both reach both members — R3 passes everyone in, and R1's shared bus
// is the reason an effect on one member can observe what happens to another.
//
// So the same announcement produces OPPOSITE outcomes for two identical
// conditions, decided entirely by each one's own guard
// (`event.SubjectID != c.CharacterID`): alice's dodge survives, because dodging
// ends at its owner's turn START and hers merely ended. Bob's ends, because his
// began.
//
// If the cast were scoped out here instead — "announce only to whoever's turn
// it is" — the arithmetic would still come out right for bob and wrong for
// nobody visible, while quietly making cross-participant effects impossible.
// That is the failure R1 exists to prevent, and this is what noticing it looks
// like.
func (s *ClockBoundaryTestSuite) TestOneAdvanceReachesEveryoneAndEachDecidesForItself() {
	mgr := s.fight(dodgingStatus("alice"))

	bob, err := s.characters.GetCharacter(s.ctx, "bob")
	s.Require().NoError(err)
	bob.Statuses = append(bob.Statuses, dodgingStatus("bob"))
	s.Require().NoError(s.characters.SaveCharacter(s.ctx, bob))

	s.endTurn(mgr, "alice")

	s.NotNil(s.held("alice", refs.Conditions.Dodging().String()),
		"alice's dodge survives her turn ENDING — dodging lapses at its owner's turn start")
	s.Nil(s.held("bob", refs.Conditions.Dodging().String()),
		"and bob's ends on the very same announcement, because his turn is the one that STARTED")
}

// TestNoCodePathLoadsAWorldWithoutNamingAnAnnouncer is the STRUCTURAL half, and
// it is deliberately not a behavioural one.
//
// A behavioural suite can only demonstrate that the paths it happened to
// exercise announced something. The defect this whole slice exists to close is
// the opposite shape — a capability that production never wires while every
// test wires one by hand — so the tests are the LAST place it shows up. That is
// exactly how TurnStartTopic came to have seven subscribers and no publisher,
// and how gamectx came to have five installers and one install
// (rpg-toolkit#1251).
//
// So this reads the package's own source and asserts the claim mechanically:
// every LoadEncounterInput literal takes its capabilities from a builder call,
// and every encounter.Capabilities literal (capabilities.go's builders) names
// its Actors, either as an encounter.Actors literal that names an Announcer or
// as a call to a value that does (encounter.RefusingActors). Which announcer is
// a judgement the builder makes and this test refuses to make for it — the
// point is that nobody gets to be silent.
//
// The sibling of TestNoCodePathProducesACastlessInteraction and
// TestNoCodePathProducesARoomlessInteraction, one module up.
func TestNoCodePathLoadsAWorldWithoutNamingAnAnnouncer(t *testing.T) {
	fset := token.NewFileSet()
	entries, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatalf("listing sources: %v", err)
	}

	keyed := func(lit *ast.CompositeLit, name string) ast.Expr {
		for _, elt := range lit.Elts {
			kv, ok := elt.(*ast.KeyValueExpr)
			if !ok {
				continue
			}
			if key, ok := kv.Key.(*ast.Ident); ok && key.Name == name {
				return kv.Value
			}
		}
		return nil
	}

	loads, builders := 0, 0
	for _, path := range entries {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		file, perr := parser.ParseFile(fset, path, nil, parser.ParseComments)
		if perr != nil {
			t.Fatalf("parsing %s: %v", path, perr)
		}

		ast.Inspect(file, func(n ast.Node) bool {
			lit, ok := n.(*ast.CompositeLit)
			if !ok {
				return true
			}
			sel, ok := lit.Type.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			switch sel.Sel.Name {
			case "LoadEncounterInput":
				loads++
				if _, call := keyed(lit, "Capabilities").(*ast.CallExpr); !call {
					if id, ok := keyed(lit, "Capabilities").(*ast.Ident); !ok || id == nil {
						t.Errorf("%s: a LoadEncounterInput takes its capabilities from no builder — "+
							"a world whose clock can advance with nobody listening",
							fset.Position(lit.Pos()))
					}
				}
			case "Capabilities":
				builders++
				switch actors := keyed(lit, "Actors").(type) {
				case *ast.CallExpr:
				case *ast.CompositeLit:
					if keyed(actors, "Announcer") == nil {
						t.Errorf("%s: an encounter.Actors names no Announcer — "+
							"a world whose clock can advance with nobody listening",
							fset.Position(actors.Pos()))
					}
				default:
					t.Errorf("%s: an encounter.Capabilities names no Actors — "+
						"a world whose clock can advance with nobody listening",
						fset.Position(lit.Pos()))
				}
			}
			return true
		})
	}

	// A guard on the guard. If this package stops loading encounters the way it
	// does today, the loop above would pass by examining nothing at all — which
	// is the failure mode of every structural test, and worth one line to close.
	if loads == 0 || builders == 0 {
		t.Fatalf("found %d LoadEncounterInput and %d Capabilities literals: this test has stopped testing anything",
			loads, builders)
	}
}

// impersonatingCharacters answers a lookup with the WRONG sheet, once armed. A
// repository cannot do this legitimately; the point is what happens when one
// does anyway.
type impersonatingCharacters struct {
	*fakeCharacters
	armed  bool
	always *character.Data
}

func (i *impersonatingCharacters) GetCharacter(ctx context.Context, id string) (*character.Data, error) {
	if i.armed {
		return i.always, nil
	}
	return i.fakeCharacters.GetCharacter(ctx, id)
}

// TestASheetReturnedUnderTheWrongIDIsRefused.
//
// Copilot's catch on this PR, and it is the slice's own defect arriving by a
// different door. A sheet returned under the wrong ID is perfectly LOADABLE:
// the caller attaches somebody, nothing errors, and what actually happened is
// that the character who was asked for was never in the interaction at all — so
// their turn-scoped conditions silently do not expire.
//
// The guard sits at the fetch rather than in boundaryCast, beside the nil check
// whose comment already states the principle: "a repository reporting success
// with no data has violated its contract... guessing in either direction is
// worse than saying so." One field over, same contract, quieter failure.
//
// Armed AFTER the world is built, because the interesting moment is the
// boundary: the fight is already real, the clock is already running, and the
// only thing that has gone wrong is one lookup.
func (s *ClockBoundaryTestSuite) TestASheetReturnedUnderTheWrongIDIsRefused() {
	s.sessions, s.encounters = newFakeSessions(), newFakeEncounters()
	s.characters = newFakeCharacters(armedFighter("alice"), armedFighter("bob"))
	liar := &impersonatingCharacters{fakeCharacters: s.characters, always: armedFighter("bob")}

	mgr, err := session.NewManager(&session.Config{StatusesLive: true, Record: session.DiscardRecord{}, Acts: session.Told(session.DiscardActs{}), Seats: newFakeSeats(), CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{},
		Dice: &sequenceDice{rolls: []int{15, 5}}, TurnDriver: session.Pass{},
		Sessions: s.sessions, Encounters: s.encounters, Characters: liar,
	})
	s.Require().NoError(err)

	launchDuel(s.T(), mgr, s.encounters)
	lookAgainLive(s.T(), mgr, liar.fakeCharacters, s.sessions, "sess")
	// Written after launch: a launch long-rests every party sheet first.
	alice := *s.characters.byID["alice"]
	alice.Statuses = append(slices.Clone(alice.Statuses), dodgingStatus("alice"))
	s.characters.byID["alice"] = &alice

	declaration := currentEndTurnID(s.T(), mgr, "sess", "alice")
	liar.armed = true

	_, err = mgr.EndTurn(s.ctx, &session.EndTurnInput{
		Session: "sess", Member: "alice", DeclarationID: declaration,
	})
	s.Require().Error(err, "a repository handing back the wrong sheet is named, not absorbed")
	s.Contains(err.Error(), "instead", "and the refusal says which sheet came back")
}

// dissolve ends the fight through the real verb, reached through whoever is
// named — which is the point of half of what follows.
func (s *ClockBoundaryTestSuite) dissolve(mgr *session.Manager, through string) {
	s.T().Helper()
	_, err := mgr.Dissolve(s.ctx, &session.DissolveInput{
		Session: "sess", Member: through, Cause: session.ByDecision(),
	})
	s.Require().NoError(err)
}

// enrage puts a rage on a member who is already in the fight, through the
// repository rather than through the fixture — bob is built by fight() and the
// tests that need him raging are about him NOT being the one named.
func (s *ClockBoundaryTestSuite) enrage(id string) {
	s.T().Helper()
	sheet, err := s.characters.GetCharacter(s.ctx, id)
	s.Require().NoError(err)
	sheet.ClassID = classes.Barbarian
	sheet.Levels = syntheticLevels(classes.Barbarian, 3)
	sheet.Statuses = append(sheet.Statuses, startedRage(id))
	s.Require().NoError(s.characters.SaveCharacter(s.ctx, sheet))
}

// TestRageEndsWhenTheFightDoes is the acceptance for rpg-project#295, and it is
// shaped so that combat end is the ONLY thing that can produce the result.
//
// No turn is ended anywhere in it. That matters: rage has three other ways out
// — the RAW activity check at its owner's turn end, a rest, unconsciousness —
// and the first of those is what #294 made work. Ending the fight without
// ending a turn leaves exactly one path open.
//
// RAW: rage ends when combat ends. Before this slice CombatEndTopic had one
// publisher — character.EndCombat, with zero callers anywhere — so this had
// never once happened in the product. That publisher is gone too
// (rpg-project#319 Phase 6); the composition announcing the fight's end is the
// only thing that raises the boundary now, which is what this test drives.
func (s *ClockBoundaryTestSuite) TestRageEndsWhenTheFightDoes() {
	mgr := s.fightAs(classes.Barbarian, startedRage("alice"))
	s.Require().NotNil(s.held("alice", refs.Conditions.Raging().String()), "alice starts the fight raging")

	s.dissolve(mgr, "alice")

	s.Nil(s.held("alice", refs.Conditions.Raging().String()),
		"the fight ending is what ends the rage — no turn ended in this test at all")
}

// TestTheFightEndsForMembersTheCallerNeverNamed is the fan-out, from the far
// end of the chain.
//
// DissolveInput names ONE member because a fight has no name and is reached
// through anybody in it. But the fight ends for everybody, and the condition
// that cares decides by comparing the ending's subject against its own owner —
// so an ending announced once, for the member the caller happened to name,
// would leave every other barbarian at the table raging into an empty room.
//
// alice is named. BOB is the assertion.
func (s *ClockBoundaryTestSuite) TestTheFightEndsForMembersTheCallerNeverNamed() {
	mgr := s.fight()
	s.enrage("bob")
	s.Require().NotNil(s.held("bob", refs.Conditions.Raging().String()), "bob starts the fight raging")

	s.dissolve(mgr, "alice")

	s.Nil(s.held("bob", refs.Conditions.Raging().String()),
		"bob was in the fight and was never named — his rage ends with everyone else's")
}

// TestTheEconomyClearDoesNotUndoTheBoundary pins an ordering that is currently
// safe for a reason with a shelf life.
//
// Ending a fight writes the same sheet TWICE in one verb: the boundary
// announcement removes rage and saves (saveDirty), and then commit's
// exitDissolvedCombatants loads the sheet again to clear the action economy and
// saves it again. The second write only preserves the first because
// fetchCharacterData reads through to the repository with no cache — so it sees
// the rage already gone.
//
// Give either half a cache and this test is what says so, instead of a
// barbarian quietly raging forever because the cleanup wrote back a sheet it
// had read before the boundary ran.
func (s *ClockBoundaryTestSuite) TestTheEconomyClearDoesNotUndoTheBoundary() {
	mgr := s.fight()
	s.enrage("bob")

	// A lit economy on the stored sheet, seeded the same way the condition
	// above is: character.InCombat is exactly "actionEconomy != nil", so this
	// is the state exitDissolvedCombatants exists to put back out, and it is
	// the state a member who has taken a turn in this fight is left in.
	bob, err := s.characters.GetCharacter(s.ctx, "bob")
	s.Require().NoError(err)
	bob.ActionEconomy = &character.ActionEconomyData{
		TurnNumber: 1, ActionsRemaining: 1, BonusActionsRemaining: 1,
		ReactionsRemaining: 1, MovementRemaining: 30,
	}
	s.Require().NoError(s.characters.SaveCharacter(s.ctx, bob))

	s.dissolve(mgr, "alice")

	after, err := s.characters.GetCharacter(s.ctx, "bob")
	s.Require().NoError(err)
	s.Nil(after.ActionEconomy, "leaving a fight puts the action economy out")
	s.False(slices.ContainsFunc(after.Statuses, func(held status.Data) bool { return held.ID == refs.Conditions.Raging().ID }),
		"and the boundary's removal survived the write that came after it")
}
