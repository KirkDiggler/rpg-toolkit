// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// MoverSeamSuite is rung 2 of rpg-project#316: the session implements
// encounter.Mover, so an opportunity attack fires again — automatically, and on
// both sides of the fight.
type MoverSeamSuite struct {
	suite.Suite

	sessions   *fakeSessions
	encounters *fakeEncounters
	characters *fakeCharacters
}

func TestMoverSeamSuite(t *testing.T) {
	suite.Run(t, new(MoverSeamSuite))
}

func (s *MoverSeamSuite) SetupTest() {
	s.sessions = newFakeSessions()
	s.encounters = newFakeEncounters()
	s.characters = newFakeCharacters(armedFighter("fighter"), armedFighter("ally"))
}

// managerWith builds this suite's manager over one turn driver.
func (s *MoverSeamSuite) managerWith(driver session.TurnDriver) *session.Manager {
	mgr, err := session.NewManager(&session.Config{StatusesLive: true, Record: session.DiscardRecord{}, Acts: session.Told(session.DiscardActs{}), Seats: newFakeSeats(), CharacterConfig: newFakeCharacterConfig(),
		PresentationIDs: testPresentationIDs{}, Dice: testDice{}, TurnDriver: driver,
		Sessions: s.sessions, Encounters: s.encounters,
		Characters: s.characters,
	})
	s.Require().NoError(err)
	return mgr
}

// inCombat gives a stored sheet the action economy of somebody who is IN a
// fight, with reactions left in hand.
//
// AFTER Join, NEVER BEFORE, because Join writes the joined member's sheet from
// a freshly loaded character and an economy set beforehand does not survive it.
//
// THE ECONOMY IS LOAD-BEARING, not fixture decoration. A character with none is
// not in combat at all (character.InCombat) and the opportunity attack's own
// predicate asks CanReact before it publishes anything, so a reactor without
// one proves nothing about this seam. TestAReactorWithNoReactionLeftDoesNotSwing
// is the same fixture with the one number changed.
func (s *MoverSeamSuite) inCombat(id string, reactions int) {
	stored, err := s.characters.GetCharacter(context.Background(), id)
	s.Require().NoError(err)
	stored.ActionEconomy = &character.ActionEconomyData{
		TurnNumber: 1, ActionsRemaining: 1, BonusActionsRemaining: 1,
		ReactionsRemaining: reactions, MovementRemaining: 30,
	}
	s.Require().NoError(s.characters.SaveCharacter(context.Background(), stored))
}

// disengaging seats the Disengaging condition on a stored sheet — what Step of
// the Wind and the Disengage action both leave behind, written straight onto
// the sheet so this scene is about the walk rather than about how the condition
// got there.
func (s *MoverSeamSuite) disengaging(id string) {
	blob, err := conditions.NewDisengagingCondition(id).ToJSON()
	s.Require().NoError(err)

	stored, err := s.characters.GetCharacter(context.Background(), id)
	s.Require().NoError(err)
	stored.Conditions = append(stored.Conditions, blob)
	s.Require().NoError(s.characters.SaveCharacter(context.Background(), stored))
}

// retreatWalker walks one fixed path the first time it is asked and passes ever
// after — a monster that deliberately leaves a threatened square, which is the
// one thing session.Driver() will never do on its own.
type retreatWalker struct {
	path []spatial.Position
	gone bool
}

func (r *retreatWalker) Act(session.MonsterView) (session.TurnIntent, error) {
	if r.gone {
		return session.Pass{}, nil
	}
	r.gone = true
	return session.Move{Path: r.path}, nil
}

// reactedBeat is one story entry reduced to what these tests assert about it.
type reactedBeat struct {
	Beat     string   `json:"beat"`
	Actor    string   `json:"actor"`
	Targets  []string `json:"targets"`
	Reaction *struct {
		Ref  string `json:"ref"`
		Name string `json:"name"`
	} `json:"reaction"`
}

// reactionBeats reads member's whole story and returns every beat that names a
// reaction.
//
// READ OFF THE STORY, not off a verb's return value, because the story is what
// a player actually sees: the reaction reaches a client through the beat's own
// payload and nothing else carries it.
func (s *MoverSeamSuite) reactionBeats(mgr *session.Manager, member string) []reactedBeat {
	var out []reactedBeat
	for _, beat := range storyBeats(s.T(), mgr, "sess", member) {
		var body reactedBeat
		beat.decode(s.T(), &body)
		if body.Reaction == nil {
			continue
		}
		s.Require().Contains([]string{"struck", "missed"}, body.Beat,
			"a strike is the only thing recorded as a reaction today")
		out = append(out, body)
	}
	return out
}

// oaRef is the one reaction a step can provoke today.
func oaRef() string { return refs.Conditions.OpportunityAttack().String() }

// oaStatusRef is the opportunity attack as statuses name it, by its status
// ref: how a live run offers and tells it.
func oaStatusRef() string { return status.RefOf(refs.Conditions.OpportunityAttack().ID).String() }

// duel starts the standard scene: one fighter and one skeleton standing next to
// each other in an open tomb, in a fight, with the fighter holding a reaction.
// The cells are the axial cells the verbs speak.
func (s *MoverSeamSuite) duel(mgr *session.Manager, fighterAt, skeletonAt spatial.Position, reactions int) {
	sc := tombRoom(12, 6)
	sc.Party = []sceneSeat{{ID: "fighter", At: authoredOf(fighterAt)}}
	at := authoredOf(skeletonAt)
	sc.Monsters = []dungeonspec.MonsterPlacement{
		monsterAt("skel-1", refs.Monsters.Skeleton().String(), int(at.X), int(at.Y)),
	}
	launched := launchScene(s.T(), mgr, sc)
	lookAgainOnStatuses(s.T(), mgr, s.characters, s.sessions, "sess")
	s.Require().NotEmpty(launched.Formed, "adjacent and in sight starts the fight")
	// After the launch: its first-admission rest would refill what this sets.
	s.inCombat("fighter", reactions)
}

// TestAMonsterLeavingTheFightersReachAsksTheFighter is rung 2's first
// done-when as rung 3 left it. The monster's step still reaches the fighter's
// opportunity attack; what changed is who answers.
//
// THIS TEST USED TO ASSERT THE SWING and it was right to. The seam swung the
// fighter's longsword for her automatically, which is what rung 2 shipped and
// walked. Rung 3 makes the same step a QUESTION (rpg-project#316, ruling R4):
// a monster mover with a player reactor poses rather than resolving, and the
// answer is the fighter's. The swing itself, and the beat it records, moved to
// ReactWindowSuite, which drives the whole question-and-answer.
//
// What is asserted here is that nothing else moved: the trigger still fires,
// the reactor is still this fighter, and the step is still announced from the
// cell the monster has not yet left.
func (s *MoverSeamSuite) TestAMonsterLeavingTheFightersReachAsksTheFighter() {
	ctx := context.Background()
	mgr := s.managerWith(&retreatWalker{path: []spatial.Position{hexCell(3, 0), hexCell(4, 0)}})
	s.duel(mgr, hexCell(1, 0), hexCell(2, 0), 1)

	// The fighter passes; the skeleton's turn begins inside this one call, and
	// its first cell leaves the fighter's reach.
	_, err := mgr.EndTurn(ctx, &session.EndTurnInput{
		Session: "sess", Member: "fighter",
		DeclarationID: currentEndTurnID(s.T(), mgr, "sess", "fighter"),
	})
	s.Require().NoError(err, "a step that stops to ask is news, not a failure")

	s.Empty(s.reactionBeats(mgr, "fighter"), "nothing swung on the fighter's behalf")

	afford, err := mgr.Afford(ctx, &session.AffordInput{Session: "sess", Member: "fighter"})
	s.Require().NoError(err)
	var asked *session.Declaration
	for i := range afford.Declarations {
		if afford.Declarations[i].Verb == session.VerbReact {
			asked = &afford.Declarations[i]
		}
	}
	s.Require().NotNil(asked, "the fighter is asked whether she swings")
	s.Require().NotNil(asked.Reaction)
	s.Equal(status.RefOf(refs.Conditions.OpportunityAttack().ID).String(), asked.Reaction.Ref)
	s.Equal([]session.TargetCandidate{{Member: "skel-1", Available: true}}, asked.Candidates)

	where, err := mgr.Where(ctx, &session.WhereInput{Session: "sess", Member: "skel-1"})
	s.Require().NoError(err)
	s.Equal(hexCell(2, 0), where.Position, "the announced step is not taken until she answers")
}

// TestANimbleGoblinLeavingTheFightersReachAsksNobody is rpg-toolkit#2032 end
// to end: the same step the skeleton above takes, by a goblin. Its stat block
// carries Nimble Escape, so the composition asks this seam to Disengage
// before the walk, the seam seats the same Disengaging condition a player's
// Disengage leaves, and the step that asked the fighter for the skeleton asks
// her nothing for the goblin. The story names the trait once, before the walk.
func (s *MoverSeamSuite) TestANimbleGoblinLeavingTheFightersReachAsksNobody() {
	ctx := context.Background()
	mgr := s.nimbleRetreat()

	afford, err := mgr.Afford(ctx, &session.AffordInput{Session: "sess", Member: "fighter"})
	s.Require().NoError(err)
	for _, declaration := range afford.Declarations {
		s.NotEqual(session.VerbReact, declaration.Verb, "a disengaging goblin poses no opportunity window")
	}
	s.Empty(s.reactionBeats(mgr, "fighter"), "and nothing swung on her behalf")

	where, err := mgr.Where(ctx, &session.WhereInput{Session: "sess", Member: "gob-1"})
	s.Require().NoError(err)
	s.Equal(hexCell(4, 0), where.Position, "the whole walk was taken without stopping to ask")

	type activatedBeat struct {
		Actor   string `json:"actor"`
		Ability struct {
			Ref  string `json:"ref"`
			Name string `json:"name"`
		} `json:"ability"`
		Target string `json:"target"`
	}
	activated, moved := -1, -1
	for i, beat := range storyBeats(s.T(), mgr, "sess", "fighter") {
		switch beat.Beat {
		case encounter.BeatActivated:
			s.Equal(-1, activated, "the trait is told once")
			activated = i
			var body activatedBeat
			beat.decode(s.T(), &body)
			s.Equal("gob-1", body.Actor)
			s.Equal(status.RefOf(refs.MonsterTraits.NimbleEscape().ID).String(), body.Ability.Ref, "told by its status ref")
			s.Equal("Nimble Escape", body.Ability.Name)
			s.Empty(body.Target)
		case encounter.BeatMoved:
			if moved == -1 && beat.Fields["member"] == "gob-1" {
				moved = i
			}
		}
	}
	s.Require().NotEqual(-1, activated, "the fighter's story names the goblin's Nimble Escape")
	s.Require().NotEqual(-1, moved, "and the goblin's walk")
	s.Less(activated, moved, "the disengage is told before the walk")
}

// nimbleRetreat plays the goblin's scene up to the fighter's next turn: the
// fighter beside a goblin in a fight, she ends her turn, and the goblin walks
// two cells away from her and then passes.
func (s *MoverSeamSuite) nimbleRetreat() *session.Manager {
	mgr := s.managerWith(&retreatWalker{path: []spatial.Position{hexCell(3, 0), hexCell(4, 0)}})
	sc := tombRoom(12, 6)
	sc.Party = []sceneSeat{{ID: "fighter", At: authoredOf(hexCell(1, 0))}}
	at := authoredOf(hexCell(2, 0))
	sc.Monsters = []dungeonspec.MonsterPlacement{
		monsterAt("gob-1", refs.Monsters.Goblin().String(), int(at.X), int(at.Y)),
	}
	launched := launchScene(s.T(), mgr, sc)
	lookAgainOnStatuses(s.T(), mgr, s.characters, s.sessions, "sess")
	s.Require().NotEmpty(launched.Formed, "adjacent and in sight starts the fight")
	s.inCombat("fighter", 1)

	_, err := mgr.EndTurn(context.Background(), &session.EndTurnInput{
		Session: "sess", Member: "fighter",
		DeclarationID: currentEndTurnID(s.T(), mgr, "sess", "fighter"),
	})
	s.Require().NoError(err)
	return mgr
}

// TestANimbleGoblinStopsDisengagingAtItsTurnEnd: Disengaging lasts the turn
// it was spent in. Once the goblin's turn has ended and the fighter is active
// again, its stored sheet still carries the trait and its free reactions, and
// no longer carries Disengaging, so its next walk out of reach provokes unless
// it spends that turn's bonus action again.
func (s *MoverSeamSuite) TestANimbleGoblinStopsDisengagingAtItsTurnEnd() {
	ctx := context.Background()
	mgr := s.nimbleRetreat()

	turn, err := mgr.Turn(ctx, &session.TurnInput{Session: "sess", Member: "fighter"})
	s.Require().NoError(err)
	s.Equal("fighter", turn.Active, "the goblin's turn is over")

	disengaged := len(beatsNamed(storyBeats(s.T(), mgr, "sess", "fighter"), encounter.BeatActivated)) > 0
	s.Require().True(disengaged, "precondition: the goblin disengaged this turn, so there was something to clear")

	stored, err := s.sessions.GetSession(ctx, "sess")
	s.Require().NoError(err)
	var held []string
	for i := range stored.NPCs {
		if stored.NPCs[i].ID != "gob-1" {
			continue
		}
		for _, d := range stored.NPCs[i].Statuses {
			held = append(held, d.ID)
		}
	}
	s.Contains(held, refs.MonsterTraits.NimbleEscape().ID, "the trait stays on the stat block")
	s.Contains(held, refs.Conditions.OpportunityAttack().ID, "and so do its free reactions")
	s.NotContains(held, refs.Conditions.Disengaging().ID, "Disengaging ended with its turn")
}

// TestTheFighterLeavingAMonstersReachTakesTheBite is the same rule read from
// the other side — the half no stack has ever run, because the player's walk
// announced nothing at all.
func (s *MoverSeamSuite) TestTheFighterLeavingAMonstersReachTakesTheBite() {
	ctx := context.Background()
	mgr := s.managerWith(session.Pass{})
	s.duel(mgr, hexCell(2, 0), hexCell(3, 0), 1)

	out, err := mgr.Move(ctx, &session.MoveInput{
		Session: "sess", Member: "fighter", Path: []spatial.Position{hexCell(1, 0)},
		DeclarationID: currentMoveID(s.T(), mgr, "sess", "fighter"),
	})
	s.Require().NoError(err)
	s.Require().Len(out.Steps, 1, "the walk itself completes; the bite does not stop it")

	beats := s.reactionBeats(mgr, "fighter")
	s.Require().Len(beats, 1)
	s.Equal("skel-1", beats[0].Actor, "the skeleton swings")
	s.Equal([]string{"fighter"}, beats[0].Targets)
	s.Equal(status.RefOf(refs.Conditions.OpportunityAttack().ID).String(), beats[0].Reaction.Ref)
}

// TestADisengagingMoverProvokesNothing proves the design's claim that Disengage
// needs no special case here: the movement machine folds the chain, the
// Disengaging condition marks opportunity attacks prevented on the fold, and
// this seam never learns the word.
func (s *MoverSeamSuite) TestADisengagingMoverProvokesNothing() {
	ctx := context.Background()
	mgr := s.managerWith(session.Pass{})
	s.duel(mgr, hexCell(2, 0), hexCell(3, 0), 1)
	s.disengaging("fighter")

	out, err := mgr.Move(ctx, &session.MoveInput{
		Session: "sess", Member: "fighter", Path: []spatial.Position{hexCell(1, 0)},
		DeclarationID: currentMoveID(s.T(), mgr, "sess", "fighter"),
	})
	s.Require().NoError(err)
	s.Require().Len(out.Steps, 1)

	s.Empty(s.reactionBeats(mgr, "fighter"),
		"a disengaging walker leaves the same square and takes nothing")
}

// TestAnAlliedReactorDoesNotSwing is where rpg-toolkit#899 and #766 close. The
// condition publishes its trigger for an ally exactly as it does for an enemy —
// it holds geometry and economy, not sides — and this seam declines to hand a
// friend a weapon, because who is an enemy of whom is the RUN's answer.
func (s *MoverSeamSuite) TestAnAlliedReactorDoesNotSwing() {
	ctx := context.Background()
	mgr := s.managerWith(session.Pass{})

	sc := tombRoom(12, 6)
	sc.Party = []sceneSeat{seatAt("fighter", 2, 0), seatAt("ally", 3, 0)}
	launchScene(s.T(), mgr, sc)
	lookAgainOnStatuses(s.T(), mgr, s.characters, s.sessions, "sess")
	s.inCombat("ally", 1)

	// Free roam: two players and no monster, so no fight forms and no
	// declaration is offered.
	out, err := mgr.Move(ctx, &session.MoveInput{
		Session: "sess", Member: "fighter", Path: []spatial.Position{hexCell(1, 0)},
	})
	s.Require().NoError(err)
	s.Require().Len(out.Steps, 1)

	s.Empty(s.reactionBeats(mgr, "fighter"), "a friend does not swing at a friend walking away")
	s.Empty(s.reactionBeats(mgr, "ally"))

	// AND IT COST THE ALLY NOTHING. This is ruling R1 read from the seam: the
	// condition used to bill the reactor's economy the instant its trigger
	// published, so a friend walking past spent the ally's reaction for a
	// swing this gate had already refused. The offer is free now, and the
	// proof is a reaction still in hand.
	stored, err := s.characters.GetCharacter(ctx, "ally")
	s.Require().NoError(err)
	s.Require().NotNil(stored.ActionEconomy)
	s.Equal(1, stored.ActionEconomy.ReactionsRemaining,
		"a trigger nobody took must not bill the reactor")
}

// TestAReactorWithNoReactionLeftDoesNotSwing is TestAMonsterLeaving... with one
// number changed: the fighter has already spent this turn's reaction, so the
// condition never publishes and no beat is recorded.
func (s *MoverSeamSuite) TestAReactorWithNoReactionLeftDoesNotSwing() {
	ctx := context.Background()
	mgr := s.managerWith(&retreatWalker{path: []spatial.Position{hexCell(3, 0), hexCell(4, 0)}})
	s.duel(mgr, hexCell(1, 0), hexCell(2, 0), 0)

	_, err := mgr.EndTurn(ctx, &session.EndTurnInput{
		Session: "sess", Member: "fighter",
		DeclarationID: currentEndTurnID(s.T(), mgr, "sess", "fighter"),
	})
	s.Require().NoError(err)

	s.Empty(s.reactionBeats(mgr, "fighter"), "a spent reaction is no reaction")
}

// TestAReactionThatDropsTheWalkerStopsTheWalk is ruling R6 on the player's side
// of the walk: the swing was checked against the cell the walker still stood
// on, so a walker it fells stays in that cell and the remaining path is
// abandoned — a stop, not an error.
func (s *MoverSeamSuite) TestAReactionThatDropsTheWalkerStopsTheWalk() {
	ctx := context.Background()

	// Four hit points at FULL health, because Join re-seats a joining member
	// at their maximum: the shortsword's eight is certain to fell her.
	brittle := armedFighter("fighter")
	brittle.MaxHitPoints = 4
	brittle.HitPoints = 4
	s.characters = newFakeCharacters(brittle, armedFighter("ally"))
	mgr := s.managerWith(session.Pass{})
	s.duel(mgr, hexCell(2, 0), hexCell(3, 0), 1)
	out, err := mgr.Move(ctx, &session.MoveInput{
		Session: "sess", Member: "fighter", Path: []spatial.Position{hexCell(1, 0), hexCell(0, 0)},
		DeclarationID: currentMoveID(s.T(), mgr, "sess", "fighter"),
	})
	s.Require().NoError(err, "a walk cut short by a reaction is news, not a failure")
	s.Empty(out.Steps, "the blow landed before the first cell was entered")

	where, err := mgr.Where(ctx, &session.WhereInput{Session: "sess", Member: "fighter"})
	s.Require().NoError(err)
	s.Equal(hexCell(2, 0), where.Position, "she falls in the cell she was leaving, not the one she was entering")

	beats := s.reactionBeats(mgr, "fighter")
	s.Require().Len(beats, 1)
	s.Equal("struck", beats[0].Beat)
	s.Equal("skel-1", beats[0].Actor)
}
