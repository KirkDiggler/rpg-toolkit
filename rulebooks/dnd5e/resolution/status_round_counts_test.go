// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"encoding/json"
	"slices"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/core"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

const (
	roundDrunk     = "drunk:hero"
	firstCup       = "coffee:first"
	secondCup      = "coffee:second"
	afterCoffee    = `{"ends_after_given":{"status":"coffee","rounds":4}}`
	halvedByCoffee = `{"rounds_halve_when_given":"coffee"}`
	coffeeWords    = `{"name":"Coffee","changes":[{"advantage":"saves"}],"maintenance":[{"ends_on":"rest"}],` +
		`"when_given":[{"heal":1}],"again":"ignored"}`
)

func coffeeRef() core.Ref { return core.Ref{Module: "site", Type: "statuses", ID: "coffee"} }

func (s *GiveStatusTestSuite) giveRoundStatus(in *Input, compiled *status.CompileOutput, source core.Ref,
	giver, receiver, application string,
) *GiveStatusOutput {
	out, err := s.callRoundGive(in, compiled, source, giver, receiver, application)
	s.Require().NoError(err)
	return out
}

func (s *GiveStatusTestSuite) callRoundGive(in *Input, compiled *status.CompileOutput, source core.Ref,
	giver, receiver, application string,
) (*GiveStatusOutput, error) {
	return GiveStatus(s.ctx, &GiveStatusInput{
		Interaction: in, Member: receiver, SourceID: giver, Source: source, ApplicationID: application,
		Library: compiled.Library, StatusID: compiled.DefinitionID, Name: compiled.Name,
		WhenGiven: compiled.WhenGiven, Again: compiled.Again, HoldsNothing: compiled.HoldsNothing,
	})
}

func (s *GiveStatusTestSuite) holdRoundDrunk(fixtures *ContestDamageTestSuite, maintenance string, rounds int, kept bool) *Input {
	keeping := ""
	if kept {
		keeping = `"kept_by":"giver",`
	}
	words := `{"name":"Drunk",` + keeping + `"changes":[{"disadvantage":"saves"}],"again":"ignored",` +
		`"maintenance":[{"ends_on":"rest"},` + maintenance + `]}`
	compile := &status.CompileInput{ID: "drunk", Status: json.RawMessage(words), AllowUnreleased: true}
	if rounds > 0 {
		compile.Until = &status.Until{Rounds: rounds}
	}
	compiled, err := status.Compile(compile)
	s.Require().NoError(err)
	in := s.interaction(fixtures, Participant{Character: fixtures.saver(14)}, Participant{Character: fixtures.bard(1)})
	out := s.giveRoundStatus(in, compiled, core.Ref{Module: "site", Type: "statuses", ID: "drunk"}, bardID, heroID, roundDrunk)
	s.Empty(out.Resolved.StatusRoundCountChanges, "loading or first holding Drunk does not announce a count")
	s.followRoundSheets(fixtures, in, out.Resolved)
	return in
}

func (s *GiveStatusTestSuite) followRoundSheets(fixtures *ContestDamageTestSuite, in *Input, out *Output) {
	for i, participant := range in.Participants {
		in.Participants[i].Character = s.sheetOr(fixtures, out, participant.ID(), participant.Character)
	}
}

func (s *GiveStatusTestSuite) cup(in *Input, compiled *status.CompileOutput, member, application string) *GiveStatusOutput {
	return s.giveRoundStatus(in, compiled, coffeeRef(), bardID, member, application)
}

func beganAfterCoffee(member string) StatusRoundCountChange {
	return StatusRoundCountChange{Member: member, ApplicationID: roundDrunk, CountName: "after-given", Rounds: 4}
}

func halvedByCup(member string) StatusRoundCountChange {
	return StatusRoundCountChange{Member: member, ApplicationID: roundDrunk, Numerator: 1, Denominator: 2, RoundDown: true, Cause: "coffee"}
}

func (s *GiveStatusTestSuite) TestCoffeeBeginsTheNamedCountOnlyOnce() {
	fixtures := s.fixtures()
	in := s.holdRoundDrunk(fixtures, afterCoffee, 0, false)
	coffee := s.compiledAs("coffee", coffeeWords)
	first := s.cup(in, coffee, heroID, firstCup)
	s.Equal([]StatusRoundCountChange{beganAfterCoffee(heroID)}, first.Resolved.StatusRoundCountChanges)
	s.followRoundSheets(fixtures, in, first.Resolved)
	second := s.cup(in, coffee, heroID, secondCup)
	s.False(second.AlreadyHeld, "the second cup is a separate giving")
	s.Empty(second.Resolved.StatusRoundCountChanges)
}

func (s *GiveStatusTestSuite) TestEachFreshCoffeeScalesTheGivingsCount() {
	fixtures := s.fixtures()
	in := s.holdRoundDrunk(fixtures, halvedByCoffee, 8, false)
	coffee := s.compiledAs("coffee", coffeeWords)
	for _, application := range []string{firstCup, secondCup} {
		out := s.cup(in, coffee, heroID, application)
		s.Equal([]StatusRoundCountChange{halvedByCup(heroID)}, out.Resolved.StatusRoundCountChanges)
		s.followRoundSheets(fixtures, in, out.Resolved)
	}
}

func (s *GiveStatusTestSuite) TestKeptCountsReactToTheKeepersCoffeeInPublicationOrder() {
	fixtures := s.fixtures()
	in := s.holdRoundDrunk(fixtures, afterCoffee+`,`+halvedByCoffee, 8, true)
	coffee := s.compiledAs("coffee", coffeeWords)
	receiver := s.cup(in, coffee, heroID, firstCup)
	s.Empty(receiver.Resolved.StatusRoundCountChanges, "the receiver does not keep either count")
	s.followRoundSheets(fixtures, in, receiver.Resolved)
	giver := s.cup(in, coffee, bardID, secondCup)
	s.Equal([]StatusRoundCountChange{beganAfterCoffee(bardID), halvedByCup(bardID)}, giver.Resolved.StatusRoundCountChanges)
}

func (s *GiveStatusTestSuite) TestBoundaryPublishesTheNamedLapse() {
	fixtures := s.fixtures()
	in := s.holdRoundDrunk(fixtures, afterCoffee, 0, false)
	cup := s.cup(in, s.compiledAs("coffee", coffeeWords), heroID, firstCup)
	s.followRoundSheets(fixtures, in, cup.Resolved)

	out := s.boundary(in, &BoundaryInput{Lapses: []Lapse{{Member: heroID, ApplicationID: roundDrunk, CountName: "unknown-count"}}})
	s.Empty(s.said(out).Ended)
	s.Empty(out.DirtyCharacters)
	out = s.boundary(in, &BoundaryInput{Lapses: []Lapse{{Member: heroID, ApplicationID: roundDrunk, CountName: "after-given"}}})
	s.told(s.said(out).Ended, heroID, "Drunk", "rounds_after_given_coffee")
	s.Empty(out.Ended, "lapse endings have one home")
	s.NotContains(s.namesOn(fixtures.sheet(out, heroID)), "Drunk")
}

func (s *GiveStatusTestSuite) TestBoundaryEchoesWhyTheGivingsOwnCountLapsed() {
	fixtures := s.fixtures()
	in := s.holdRoundDrunk(fixtures, halvedByCoffee, 1, false)
	cup := s.cup(in, s.compiledAs("coffee", coffeeWords), heroID, firstCup)
	s.followRoundSheets(fixtures, in, cup.Resolved)

	out := s.boundary(in, &BoundaryInput{Lapses: []Lapse{{Member: heroID, ApplicationID: roundDrunk, Cause: "coffee"}}})
	s.told(s.said(out).Ended, heroID, "Drunk", "given_coffee")
	s.Empty(out.Ended, "lapse endings have one home")
	s.NotContains(s.namesOn(fixtures.sheet(out, heroID)), "Drunk")
}

func (s *GiveStatusTestSuite) TestCoffeeGivenByAnActionAlsoReportsTheCount() {
	fixtures := s.fixtures()
	in := s.holdRoundDrunk(fixtures, afterCoffee, 0, false)
	// This action delivers a composed condition, whose origin is what the
	// rules read as the name of the thing given. No authored content is changed.
	machine, err := NewAction(&ActionInput{
		AttackerID: heroID,
		Definition: combatActions.Definition{
			Ref: coffeeRef(), Name: "Coffee",
			Effect: &combatActions.EffectProfile{To: combatActions.EffectSelf, Condition: &combatActions.ConditionApplication{
				Ref: *refs.Conditions.Raging(), Parameters: json.RawMessage(`{"damage_bonus":{"fixed":2}}`),
			}},
		},
	})
	s.Require().NoError(err)
	in.Machine = machine
	out, err := Resolve(s.ctx, in)
	s.Require().NoError(err)
	s.Equal([]StatusRoundCountChange{beganAfterCoffee(heroID)}, out.StatusRoundCountChanges)
}

func (s *GiveStatusTestSuite) TestRefusedCoffeeReturnsNoOutputOrCounts() {
	in := s.holdRoundDrunk(s.fixtures(), afterCoffee, 0, false)
	out, err := s.callRoundGive(in, s.compiledAs("coffee", coffeeWords), coffeeRef(), bardID, "absent", firstCup)
	s.ErrorIs(err, ErrBadParticipant)
	s.Nil(out)
}

func (s *GiveStatusTestSuite) TestWhichCupsCountAsGiven() {
	for _, tc := range []struct {
		name, words                           string
		holdsCoffee, alreadyHeld, startedOver bool
		secondHeard                           bool
	}{
		{name: "again ignored", words: coffeeWords, holdsCoffee: true, alreadyHeld: true},
		{name: "again starts over", words: strings.ReplaceAll(coffeeWords, `"ignored"`, `"starts over"`), holdsCoffee: true, alreadyHeld: true, startedOver: true, secondHeard: true},
		{name: "holds nothing", words: `{"name":"Coffee","when_given":[{"heal":1}]}`, secondHeard: true},
	} {
		s.Run(tc.name, func() {
			fixtures := s.fixtures()
			in := s.holdRoundDrunk(fixtures, halvedByCoffee, 8, false)
			compiled := s.compiledAs("coffee", tc.words)
			first := s.cup(in, compiled, heroID, firstCup)
			s.False(first.AlreadyHeld)
			s.Require().Len(first.WhenGiven, 1)
			s.Equal([]StatusRoundCountChange{halvedByCup(heroID)}, first.Resolved.StatusRoundCountChanges)
			s.followRoundSheets(fixtures, in, first.Resolved)
			s.Equal(tc.holdsCoffee, slices.Contains(s.namesOn(s.sheetOr(fixtures, first.Resolved, heroID, fixtures.saver(14))), "Coffee"))

			second := s.cup(in, compiled, heroID, firstCup)
			s.Equal(tc.alreadyHeld, second.AlreadyHeld)
			s.Equal(tc.startedOver, second.StartedOver)
			if !tc.alreadyHeld || tc.startedOver {
				s.Len(second.WhenGiven, 1, "the act still runs")
			} else {
				s.Empty(second.WhenGiven)
			}
			s.Empty(second.Effects, "no condition is applied again")
			if tc.secondHeard {
				s.Equal([]StatusRoundCountChange{halvedByCup(heroID)}, second.Resolved.StatusRoundCountChanges)
			} else {
				s.Empty(second.Resolved.StatusRoundCountChanges)
			}
		})
	}
}
