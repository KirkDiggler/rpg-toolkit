// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/dice"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/capacity"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster/monsters"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// grantSite are site statuses whose step grants their holder turn
// capacity (rpg-project#2013):
//
//	striking  grants one bonus melee attack at its holder's turn start
//	restful   grants one bonus melee attack at a rest, and as its holder departs
//	rushed    grants one bonus melee attack as it is taken
//	offering  offers its holder something at its turn start, after striking
const grantSite = `"striking": {"title": "Striking", "again": "replace", "effects": [
    {"on": ["turn_start"], "do": [{"kind": "grant", "capacity": {"bonus_melee_attack": 1}}]}]},
  "restful": {"title": "Restful", "again": "replace", "effects": [
    {"on": ["long_rest", "short_rest", "run_end"], "do": [{"kind": "grant", "capacity": {"bonus_melee_attack": 1}}]}]},
  "offering": {"title": "Offering", "again": "replace", "effects": [
    {"on": ["turn_start"], "do": [{"kind": "offer", "to": "holder", "for": "go"}]}]},
  "rushed": {"title": "Rushed", "again": "replace", "effects": [
    {"on": ["taken"], "do": [{"kind": "grant", "capacity": {"bonus_melee_attack": 1}}]}]},
  `

// CourierGrantTestSuite drives a status's grant step through the doors
// that hear it: a turn-start boundary and a giving.
type CourierGrantTestSuite struct {
	courierScenes
}

func TestCourierGrantSuite(t *testing.T) {
	suite.Run(t, new(CourierGrantTestSuite))
}

func (s *CourierGrantTestSuite) SetupTest() {
	s.courierScenes.SetupTest()
	s.game = s.gameOf(strings.Replace(courierSite, `"watchful":`, grantSite+`"watchful":`, 1))
}

// turnStart is the hero's turn start in round, the hero fighting, over
// cast.
func (s *CourierGrantTestSuite) turnStart(round int, cast ...Participant) (*Output, error) {
	machine, err := NewBoundary(&BoundaryInput{
		Crossed:     []encounter.Boundary{{Kind: encounter.TurnStarted, Subject: heroID, Round: round}},
		CombatTurns: map[string]int{heroID: round},
	})
	s.Require().NoError(err)
	return s.resolve(machine, cast...)
}

// bonusMelee is how many bonus melee attacks data's saved sheet has
// banked: read from the saved turn record, since a sheet loaded without
// the scene's game cannot read the site statuses it holds.
func (s *CourierGrantTestSuite) bonusMelee(data *character.Data) int {
	s.Require().NotNil(data, "the hero's sheet was written back")
	s.Require().NotNil(data.ActionEconomy, "the hero is in a fight")
	return data.ActionEconomy.Granted[character.GrantedActionKey(capacity.BonusMeleeAttack)]
}

// hero is the hero as a participant from data.
func hero(data *character.Data) Participant { return Participant{Character: data} }

// Door: Boundary. The turn starts, the seed runs, then the statuses hear
// it: the grant lands after the seed, so it is there this turn.
func (s *CourierGrantTestSuite) TestAGrantOnTurnStartGivesTheCapacityThisTurn() {
	out, err := s.turnStart(1, s.member(heroID, status.Data{ID: "striking"}))
	s.Require().NoError(err)
	s.Equal(1, s.bonusMelee(sheetOf(out, heroID)))
	s.Empty(out.Refused)
}

// Door: Boundary, then the cost door. Paying one action in the same turn
// refreshes with the same turn number, which is no reseed: the grant
// still stands.
func (s *CourierGrantTestSuite) TestTheGrantSurvivesTheFirstPaidActionOfTheTurn() {
	out, err := s.turnStart(1, s.member(heroID, status.Data{ID: "striking"}))
	s.Require().NoError(err)
	sheet := sheetOf(out, heroID)

	paid, err := Resolve(s.ctx, &Input{
		World: s.world(), Participants: []Participant{hero(sheet)}, Machine: actedBy{&captureMachine{}, heroID}, Game: s.game,
		Capabilities: courierCapabilities(),
		Cost:         &Cost{PayerID: heroID, Profile: oneAction(), Turn: &Turn{Number: 1, Speed: 30}},
	})
	s.Require().NoError(err)
	after := sheetOf(paid, heroID)
	s.Require().NotNil(after)
	s.Equal(0, after.ActionEconomy.ActionsRemaining, "the action is paid")
	s.Equal(1, s.bonusMelee(after), "the grant stands")
}

// Door: Boundary, twice. The next turn's seed empties what was not spent,
// then the step grants one again: one, never two. This is the seed
// running BEFORE the hearing, through the real boundary: had the hearing
// come first, the seed would have emptied the grant and this would read 0.
func (s *CourierGrantTestSuite) TestTheGrantIsGoneNextTurn() {
	out, err := s.turnStart(1, s.member(heroID, status.Data{ID: "striking"}))
	s.Require().NoError(err)
	sheet := sheetOf(out, heroID)
	s.Require().Equal(1, s.bonusMelee(sheet))

	out, err = s.turnStart(2, hero(sheet))
	s.Require().NoError(err)
	s.Equal(1, s.bonusMelee(sheetOf(out, heroID)), "emptied by the seed, granted again by the step")
}

// Door: Boundary. A monster's sheet refuses a grant (no monster attack
// spends it yet): the refusal is told for that step and the monster's turn
// still starts. The boundary does not fail.
func (s *CourierGrantTestSuite) TestAGrantOnAMonsterIsRefusedAndItsTurnStillStarts() {
	wolf := monsters.NewWolf(heroID).ToData()
	wolf.Statuses = []status.Data{{ID: "striking"}}
	machine, err := NewBoundary(&BoundaryInput{
		Crossed: []encounter.Boundary{{Kind: encounter.TurnStarted, Subject: heroID, Round: 1}},
	})
	s.Require().NoError(err)
	out, err := s.resolve(machine, Participant{Monster: wolf}, s.member(allyID))
	s.Require().NoError(err, "a refused grant does not fail the turn start")

	boundary, ok := out.Outcome.(BoundaryOutcome)
	s.Require().True(ok)
	s.Equal(1, boundary.Announced, "the turn started")
	s.Require().Len(out.Refused, 1)
	refused := out.Refused[0]
	s.Equal(heroID, refused.Holder)
	s.Equal("striking", refused.Status)
	s.Contains(refused.Step, "grant")
	s.Contains(refused.Why, "no attack that spends", "in the sheet's words")
}

// give is a GiveStatus of id to the hero from the cleric, over cast.
func (s *CourierGrantTestSuite) give(id string, cast ...Participant) (*GiveStatusOutput, error) {
	return GiveStatus(s.ctx, &GiveStatusInput{
		Interaction: &Input{World: s.world(), Participants: cast, Game: s.game, Capabilities: courierCapabilities()},
		Member:      heroID, StatusID: id, SourceID: courierClericID, Source: cookRef(), ApplicationID: "rush-1",
	})
}

// Door: GiveStatus, outside a fight. A grant on taken has no turn to bank
// into: the sheet refuses it in its words, the refusal is told, and the
// status is still given (the grant is one step of it, not its giving).
func (s *CourierGrantTestSuite) TestAGrantTakenOutsideAFightIsRefusedAndTheStatusStillGiven() {
	out, err := s.give("rushed", s.member(heroID), s.member(courierClericID))
	s.Require().NoError(err)
	s.Contains(heldIDs(out.Resolved, heroID), "rushed", "the status is given")
	s.Require().Len(out.Resolved.Refused, 1)
	s.Equal("rushed", out.Resolved.Refused[0].Status)
	s.Contains(out.Resolved.Refused[0].Why, "has no turn to hold")
}

// Door: GiveStatus in a fight, off the holder's turn, then the holder's
// turn start. The grant banks into the hero's current turn record; the
// seed of the hero's next turn empties it, and a grant on taken does not
// come again.
func (s *CourierGrantTestSuite) TestAGrantTakenOffTheHoldersTurnIsEmptiedByItsNextSeed() {
	fighting, err := s.turnStart(1, s.member(heroID))
	s.Require().NoError(err)
	sheet := sheetOf(fighting, heroID)
	s.Require().NotNil(sheet, "the turn start put the hero in the fight")

	out, err := s.give("rushed", hero(sheet), s.member(courierClericID))
	s.Require().NoError(err)
	s.Empty(out.Resolved.Refused)
	sheet = sheetOf(out.Resolved, heroID)
	s.Equal(1, s.bonusMelee(sheet), "banked into the turn the hero is in")

	next, err := s.turnStart(2, hero(sheet))
	s.Require().NoError(err)
	s.Equal(0, s.bonusMelee(sheetOf(next, heroID)), "the next seed empties it")
}

// courierCapabilities are the courier scenes' capabilities.
func courierCapabilities() encounter.Capabilities {
	return encounter.Capabilities{
		Initiative: orderAsGiven{}, Driver: passDriver{}, Participation: everyoneParticipates{},
		Sight: everyoneSeesTheWholeMap{}, Equipment: noHandsAreObserved{}, HeldStatuses: noHandsAreObserved{},
		Sheets: noSheetsAsked{}, Roller: dice.NewRoller(), Actors: Actors,
	}
}

// Door: LongRest, ShortRest and Depart. A grant heard at a rest, or as
// its holder departs, has no turn to bank into: each tells the refusal and
// goes on.
func (s *CourierGrantTestSuite) TestAGrantHeardAtARestIsRefusedAndTheRestGoesOn() {
	long, err := LongRest(s.ctx, &LongRestInput{Character: s.member(heroID, status.Data{ID: "restful"}).Character, Game: s.game})
	s.Require().NoError(err)
	s.Require().Len(long.Refused, 1)
	s.Equal("restful", long.Refused[0].Status)
	s.Equal("Restful", long.Refused[0].Name, "named by the copy's title")
	s.Contains(long.Refused[0].Why, "has no turn to hold")

	short, err := ShortRest(s.ctx, &ShortRestInput{Character: s.member(heroID, status.Data{ID: "restful"}).Character, Game: s.game})
	s.Require().NoError(err)
	s.Require().Len(short.Refused, 1)
	s.Equal("Restful", short.Refused[0].Name)
	s.Contains(short.Refused[0].Why, "has no turn to hold")

	left, err := Depart(s.ctx, &DepartInput{Character: s.member(heroID, status.Data{ID: "restful"}).Character, Game: s.game})
	s.Require().NoError(err)
	s.Require().Len(left.Refused, 1)
	s.Equal("restful", left.Refused[0].Status)
	s.Equal("Restful", left.Refused[0].Name)
	s.Contains(left.Refused[0].Why, "has no turn to hold")
}

// Door: LongRest. A rester still holding an action economy (a long rest
// taken straight out of a fight) is no different: the rest leaves the fight
// before it hears anything, so a grant heard at the rest has no turn to bank
// into and is refused and told, never banked into the economy the rest then
// clears.
func (s *CourierGrantTestSuite) TestAGrantHeardAtALongRestFromAFightIsStillRefused() {
	sheet := s.member(heroID, status.Data{ID: "restful"}).Character
	sheet.ActionEconomy = &character.ActionEconomyData{
		TurnNumber: 1, ActionsRemaining: 1, BonusActionsRemaining: 1, ReactionsRemaining: 1, MovementRemaining: 30,
	}

	long, err := LongRest(s.ctx, &LongRestInput{Character: sheet, Game: s.game})
	s.Require().NoError(err)
	s.Require().Len(long.Refused, 1, "the grant is refused and told")
	s.Equal("restful", long.Refused[0].Status)
	s.Contains(long.Refused[0].Why, "has no turn to hold")
	s.Nil(long.Character.ActionEconomy, "the rest left the fight")
}

// Door: ShortRest. The same for a short rest (rpg-project#2064): a rester
// still holding an action economy (one who left a fight the fight
// outlived: a stance settle, encounter/flip.go, or a participation
// transfer, encounter/standing.go, neither of which the session clears)
// leaves the fight before the rest hears anything, so the grant is
// refused and told once, never banked.
func (s *CourierGrantTestSuite) TestAGrantHeardAtAShortRestFromAFightIsStillRefused() {
	sheet := s.member(heroID, status.Data{ID: "restful"}).Character
	sheet.ActionEconomy = &character.ActionEconomyData{
		TurnNumber: 1, ActionsRemaining: 1, BonusActionsRemaining: 1, ReactionsRemaining: 1, MovementRemaining: 30,
	}

	short, err := ShortRest(s.ctx, &ShortRestInput{Character: sheet, Game: s.game})
	s.Require().NoError(err)
	s.Require().Len(short.Refused, 1, "the grant is refused and told, once")
	s.Equal("restful", short.Refused[0].Status)
	s.Contains(short.Refused[0].Why, "has no turn to hold")
	s.Nil(short.Character.ActionEconomy, "the rest left the fight")
}

// Door: Boundary, twice. The hero and the ally both hold striking. Each
// grant lands on its own holder's sheet at its own holder's turn start:
// the hero's turn start grants the hero one and the ally none, and the
// ally's turn start grants the ally one and writes nothing to the hero.
// Catches: a grant keyed by the status rather than by its holder.
func (s *CourierGrantTestSuite) TestTwoHoldersOfOneGrantEachHoldTheirOwn() {
	both := []Participant{s.member(heroID, status.Data{ID: "striking"}), s.member(allyID, status.Data{ID: "striking"})}
	out, err := s.resolveTurns(heroID, 1, both...)
	s.Require().NoError(err)
	heroSheet := sheetOf(out, heroID)
	s.Equal(1, s.bonusMelee(heroSheet), "the hero's own turn start grants the hero")
	s.Equal(0, s.bonusMelee(sheetOf(out, allyID)), "the hero's turn start grants the ally nothing")
	s.Empty(out.Refused)

	allyHeld := heldOr(out, allyID, []status.Data{{ID: "striking"}})
	out, err = s.resolveTurns(allyID, 1, hero(heroSheet), s.member(allyID, allyHeld...))
	s.Require().NoError(err)
	s.Equal(1, s.bonusMelee(sheetOf(out, allyID)), "the ally's own turn start grants the ally")
	s.Nil(sheetOf(out, heroID), "the ally's turn start writes nothing to the hero: its one stands, neither doubled nor emptied")
}

// resolveTurns is subject's turn start in round, the hero and the ally
// fighting, over cast.
func (s *CourierGrantTestSuite) resolveTurns(subject string, round int, cast ...Participant) (*Output, error) {
	machine, err := NewBoundary(&BoundaryInput{
		Crossed:     []encounter.Boundary{{Kind: encounter.TurnStarted, Subject: encounter.MemberID(subject), Round: round}},
		CombatTurns: map[string]int{heroID: round, allyID: round},
	})
	s.Require().NoError(err)
	return s.resolve(machine, cast...)
}

// Door: Boundary, paused, then Resume. The wolf holds striking and then
// offering; its turn starts. Its grant is refused (a monster's sheet has
// no attack that spends it), then offering pauses the boundary. The
// paused output carries the refusal made before the pause; the resume
// carries on after the offer and does not repeat it. A refusal is told
// once, on the output of the call that made it.
func (s *CourierGrantTestSuite) TestARefusalBeforeAPauseIsToldOnThePausedOutputOnly() {
	held := []status.Data{{ID: "striking"}, {ID: "offering"}}
	machine, err := NewBoundary(&BoundaryInput{
		Crossed: []encounter.Boundary{{Kind: encounter.TurnStarted, Subject: heroID, Round: 1}},
	})
	s.Require().NoError(err)
	out, err := s.resolve(machine, s.member(heroID, held...), s.member(allyID))
	s.Require().NoError(err)
	s.Require().NotNil(out.Posed, "offering paused the turn start")
	s.Require().Len(out.Refused, 1, "the refusal before the pause is told with the pause")
	s.Equal("striking", out.Refused[0].Status)

	for _, answer := range []Answer{Take(""), Decline()} {
		m, err := Resume(&ResumeInput{Pause: *out.Posed, Answer: answer, Roller: &sequenceRoller{}})
		s.Require().NoError(err)
		resumed, err := s.resolve(m, s.member(heroID, heldOr(out, heroID, held)...), s.member(allyID))
		s.Require().NoError(err)
		s.Nil(resumed.Posed, "the turn start completes")
		s.Empty(resumed.Refused, "the resume does not tell the refusal again")
	}
}
