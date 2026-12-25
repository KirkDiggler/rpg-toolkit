// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// StrikeTargetHoldsTestSuite strikes at a member who holds a status an author
// wrote with "attacks against you", through this module's own doors: the status
// is given by GiveStatus, the swing is a strike machine resolved by Resolve.
// What the target holds changes the ATTACKER's roll, so the strike's frame must
// say what the target holds (the rules refuse a frame that does not).
type StrikeTargetHoldsTestSuite struct {
	suite.Suite

	ctx context.Context
}

func TestStrikeTargetHoldsSuite(t *testing.T) {
	suite.Run(t, new(StrikeTargetHoldsTestSuite))
}

func (s *StrikeTargetHoldsTestSuite) SetupTest() {
	s.ctx = context.Background()
}

// markedStatus names the status the told roll must name as its source.
const markedStatus = "Marked"

// decidedD20 decides every die: a straight d20 is Single, a rolled-twice pair
// is Pair, any other die is the damage face.
type decidedD20 struct {
	single int
	pair   []int
}

func (r decidedD20) Roll(_ context.Context, sides int) (int, error) {
	if sides == 20 {
		return r.single, nil
	}

	return 2, nil
}

func (r decidedD20) RollN(_ context.Context, count, sides int) ([]int, error) {
	if sides == 20 && count == 2 {
		return append([]int(nil), r.pair...), nil
	}
	faces := make([]int, count)
	for i := range faces {
		faces[i] = 2
	}

	return faces, nil
}

// the three members every test in this suite plays with.
type holdsFixture struct {
	fixtures *ContestDamageTestSuite
	hero     *character.Data
	bard     *character.Data
	wolf     *monster.Data
}

func (s *StrikeTargetHoldsTestSuite) fixture() *holdsFixture {
	fixtures := &ContestDamageTestSuite{}
	fixtures.SetT(s.T())
	fixtures.ctx = s.ctx

	return &holdsFixture{fixtures: fixtures, hero: fixtures.saver(14), bard: fixtures.bard(1), wolf: fixtures.wolfData()}
}

func (f *holdsFixture) participants() []Participant {
	return []Participant{{Character: f.hero}, {Character: f.bard}, {Monster: f.wolf}}
}

func (s *StrikeTargetHoldsTestSuite) capabilities() encounter.Capabilities {
	return encounter.Capabilities{
		Initiative:    orderAsGiven{},
		Driver:        passDriver{},
		Participation: everyoneParticipates{},
		Sight:         everyoneSeesTheWholeMap{},
		Equipment:     noHandsAreObserved{},
		Conditions:    noHandsAreObserved{},
		Sheets:        noSheetsAsked{},
		Roller:        dice.NewRoller(),
		Actors:        Actors,
	}
}

// compile compiles a status the way the session does before giving it.
func (s *StrikeTargetHoldsTestSuite) compile(changes string, until *status.Until) *status.CompileOutput {
	return s.compileAs("marked", markedStatus, changes, until)
}

// compileAs is compile for a status of its own id and name.
func (s *StrikeTargetHoldsTestSuite) compileAs(id, name, changes string, until *status.Until) *status.CompileOutput {
	words := `{"name":"` + name + `","changes":[` + changes + `],"maintenance":[{"ends_on":"rest"}],"again":"refused"}`
	compiled, err := status.Compile(&status.CompileInput{ID: id, Status: json.RawMessage(words), Until: until})
	s.Require().NoError(err)

	return compiled
}

// give is the first door: it gives the member the status and puts the saved
// sheets back in the fixture, so every later door reads what a save would.
func (s *StrikeTargetHoldsTestSuite) give(f *holdsFixture, compiled *status.CompileOutput, member string) {
	out, err := GiveStatus(s.ctx, &GiveStatusInput{
		Interaction: &Input{Game: rulebookGame(), World: f.fixtures.world(), Participants: f.participants(), Capabilities: s.capabilities()},
		Member:      member, Library: compiled.Library, StatusID: compiled.DefinitionID,
		SourceID: "cook", Source: cookRef(), ApplicationID: compiled.DefinitionID + ":" + member,
	})
	s.Require().NoError(err)
	f.take(s, out.Resolved)
}

// take adopts every sheet the output says came back dirty.
func (f *holdsFixture) take(s *StrikeTargetHoldsTestSuite, out *Output) {
	for _, data := range out.DirtyCharacters {
		switch data.ID {
		case heroID:
			f.hero = data
		case bardID:
			f.bard = data
		}
	}
	for _, data := range out.DirtyMonsters {
		if data.ID == wolfID {
			f.wolf = data
		}
	}
}

// strike swings attacker at target and returns what the strike told.
func (s *StrikeTargetHoldsTestSuite) strike(f *holdsFixture, attacker, target string, roller decidedD20) (StrikeOutcome, error) {
	return s.strikeWith(f, attacker, target, claw("1d4"), roller)
}

// strikeWith is strike with the swing's own definition.
func (s *StrikeTargetHoldsTestSuite) strikeWith(f *holdsFixture, attacker, target string, definition combatActions.Definition, roller decidedD20) (StrikeOutcome, error) {
	machine := NewStrike(&StrikeInput{AttackerID: attacker, TargetID: target, Definition: definition, Roller: roller})
	out, err := Resolve(s.ctx, &Input{Game: rulebookGame(),
		World: f.fixtures.world(), Participants: f.participants(), Machine: machine, Capabilities: s.capabilities(),
	})
	if err != nil {
		return StrikeOutcome{}, err
	}
	told, ok := out.Outcome.(StrikeOutcome)
	s.Require().True(ok, "a strike tells a StrikeOutcome")

	return told, nil
}

// d20 is the attack's d20 trace as the told roll carries it.
func (s *StrikeTargetHoldsTestSuite) d20(told StrikeOutcome) *dnd5eEvents.DiceTrace {
	s.Require().NotNil(told.Calculation)
	for _, component := range told.Calculation.Components {
		if component.Dice != nil && component.Dice.DieSize == 20 {
			return component.Dice
		}
	}
	s.Require().Fail("the told roll carries no d20")

	return nil
}

// The two d20s every "against you" test decides: 18 and 3. A straight swing is 11.
var decided = decidedD20{single: 11, pair: []int{18, 3}}

// twoKeeping states what a rolled-twice attack looks like: both faces, the
// kept one, the rule and the status that brought it. It asserts only what is
// there; it asserts no absence.
func (s *StrikeTargetHoldsTestSuite) twoKeeping(trace *dnd5eEvents.DiceTrace, rule dnd5eEvents.KeepRule, kept int) {
	s.Equal([]int{18, 3}, trace.OriginalRolls, "two d20s")
	s.Equal(kept, trace.Subtotal)
	s.Require().NotNil(trace.Keep)
	s.Equal(rule, trace.Keep.Rule)
	sources := trace.Keep.Granted
	if rule == dnd5eEvents.KeepDisadvantage {
		sources = trace.Keep.Imposed
	}
	s.Require().Len(sources, 1)
	s.Equal(markedStatus, sources[0].Name, "the status is the named source")
}

// oneStraight states a plain attack: one d20 and no keep rule at all. It
// holds the module's two absences (the second d20, the keep rule), so every
// test that calls it first shows the SAME reader, [StrikeTargetHoldsTestSuite.d20],
// returning two d20s in that test.
func (s *StrikeTargetHoldsTestSuite) oneStraight(trace *dnd5eEvents.DiceTrace) {
	s.Equal([]int{11}, trace.OriginalRolls, "one d20")
	s.Nil(trace.Keep, "no rule touched it")
}

// 1. A strike at a holder of "disadvantage: attacks against you" rolls two d20s and keeps the lower.
func (s *StrikeTargetHoldsTestSuite) TestStrikeAtADisadvantageHolderKeepsTheLower() {
	f := s.fixture()
	s.give(f, s.compile(`{"disadvantage":"attacks against you"}`, nil), heroID)

	told, err := s.strike(f, wolfID, heroID, decided)

	s.Require().NoError(err)
	s.twoKeeping(s.d20(told), dnd5eEvents.KeepDisadvantage, 3)
}

// 2. The same for "advantage: attacks against you": the higher is kept.
func (s *StrikeTargetHoldsTestSuite) TestStrikeAtAnAdvantageHolderKeepsTheHigher() {
	f := s.fixture()
	s.give(f, s.compile(`{"advantage":"attacks against you"}`, nil), heroID)

	told, err := s.strike(f, wolfID, heroID, decided)

	s.Require().NoError(err)
	s.twoKeeping(s.d20(told), dnd5eEvents.KeepAdvantage, 18)
}

// 3. A strike BY the holder at someone else is one d20.
func (s *StrikeTargetHoldsTestSuite) TestStrikeByTheHolderIsOneD20() {
	f := s.fixture()
	s.give(f, s.compile(`{"disadvantage":"attacks against you"}`, nil), heroID)
	atHolder, err := s.strike(f, wolfID, heroID, decided)
	s.Require().NoError(err)
	s.twoKeeping(s.d20(atHolder), dnd5eEvents.KeepDisadvantage, 3)

	byHolder, err := s.strike(f, heroID, wolfID, decided)

	s.Require().NoError(err)
	s.oneStraight(s.d20(byHolder))
}

// 4. A strike at someone who holds nothing is one d20 and its outcome is what
// it is without any status: 11 plus the claw's bonus, a hit.
func (s *StrikeTargetHoldsTestSuite) TestStrikeAtSomeoneHoldingNothingIsUnchanged() {
	f := s.fixture()
	s.give(f, s.compile(`{"disadvantage":"attacks against you"}`, nil), heroID)
	atHolder, err := s.strike(f, wolfID, heroID, decided)
	s.Require().NoError(err)
	s.twoKeeping(s.d20(atHolder), dnd5eEvents.KeepDisadvantage, 3)

	atBard, err := s.strike(f, wolfID, bardID, decided)

	s.Require().NoError(err)
	s.oneStraight(s.d20(atBard))
	s.Equal(11, atBard.Roll)
	s.Equal(11+clawBonus, atBard.Total)
	s.True(atBard.Hit)
}

// 5. "when: attack melee" narrows it: a melee strike at the holder has it, a ranged one does not.
func (s *StrikeTargetHoldsTestSuite) TestAMeleeWhenNarrowsAgainstYouToMelee() {
	f := s.fixture()
	s.give(f, s.compile(`{"disadvantage":"attacks against you","when":{"attack":"melee"}}`, nil), heroID)
	melee, err := s.strike(f, wolfID, heroID, decided)
	s.Require().NoError(err)
	s.twoKeeping(s.d20(melee), dnd5eEvents.KeepDisadvantage, 3)

	bow := claw("1d4")
	bow.Attack.Delivery = combatActions.AttackDelivery{Ranged: &combatActions.RangedDelivery{NormalFeet: 20, LongFeet: 60}}
	ranged, err := s.strikeWith(f, wolfID, heroID, bow, decided)

	s.Require().NoError(err)
	s.oneStraight(s.d20(ranged))
}

// 6. Someone who holds a status that changes nothing about attacks is struck at
// with one d20 and no error, beside a holder whose strike showed two.
func (s *StrikeTargetHoldsTestSuite) TestAStatusAboutChecksDoesNotRefuseTheStrike() {
	f := s.fixture()
	s.give(f, s.compile(`{"disadvantage":"attacks against you"}`, nil), heroID)
	s.give(f, s.compileAs("rested", "Rested", `{"advantage":"checks"}`, nil), bardID)
	atHolder, err := s.strike(f, wolfID, heroID, decided)
	s.Require().NoError(err)
	s.twoKeeping(s.d20(atHolder), dnd5eEvents.KeepDisadvantage, 3)

	atChecksHolder, err := s.strike(f, wolfID, bardID, decided)

	s.Require().NoError(err, "a status about checks must not refuse a strike")
	s.oneStraight(s.d20(atChecksHolder))
}

// 7. After the status ends (its rounds lapse at the module's own boundary door), a strike at them is one d20.
func (s *StrikeTargetHoldsTestSuite) TestAfterTheStatusEndsTheStrikeIsOneD20() {
	f := s.fixture()
	s.give(f, s.compile(`{"disadvantage":"attacks against you"}`, &status.Until{Rounds: 3}), heroID)
	while, err := s.strike(f, wolfID, heroID, decided)
	s.Require().NoError(err)
	s.twoKeeping(s.d20(while), dnd5eEvents.KeepDisadvantage, 3)

	machine, err := NewBoundary(&BoundaryInput{Lapses: []Lapse{{Member: heroID, ApplicationID: "marked:" + heroID}}})
	s.Require().NoError(err)
	lapsed, err := Resolve(s.ctx, &Input{Game: rulebookGame(), World: f.fixtures.world(), Participants: f.participants(), Machine: machine, Capabilities: s.capabilities()})
	s.Require().NoError(err)
	f.take(s, lapsed)
	after, err := s.strike(f, wolfID, heroID, decided)

	s.Require().NoError(err)
	s.oneStraight(s.d20(after))
}

// 8. A monster target holds a status the same way.
func (s *StrikeTargetHoldsTestSuite) TestAMonsterTargetHoldsItToo() {
	f := s.fixture()
	s.give(f, s.compile(`{"disadvantage":"attacks against you"}`, nil), wolfID)

	told, err := s.strike(f, heroID, wolfID, decided)

	s.Require().NoError(err)
	s.twoKeeping(s.d20(told), dnd5eEvents.KeepDisadvantage, 3)
}
