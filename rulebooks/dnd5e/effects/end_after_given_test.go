// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package effects_test

import (
	"context"

	"github.com/KirkDiggler/rpg-toolkit/events"
	fx "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	dndfx "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/effects"
	dndevents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
)

// A part that ends its status a number of its holder's turns AFTER its holder
// is given another, by name (rpg-project#1678). It starts a count of its own on the
// matching giving and ends the status when that count runs out.

// endAfterGiven is the kind's name on the wire; a test pins it here.
const endAfterGiven fx.KindName = "end_after_given"

const coffeeIn4 = `{"given":"coffee","turns":4}`

// afterGiven is one running part: its assembly, its bus, and the reasons it ended with.
type afterGiven struct {
	assembly *fx.Assembly
	bus      events.EventBus
	reasons  *[]string
}

func (s *partsSuite) afterGivenRunning(params string) afterGiven {
	var reasons []string
	input := partInput("after-given", endAfterGiven, params)
	assembly, err := fx.Assemble(fx.AssemblyInput{Key: "application-1", Parts: []fx.PartInput{s.bind(input)},
		Lifecycle: fx.AssemblyLifecycle{End: func(_ context.Context, _ events.EventBus, end fx.AssemblyEnd) error {
			reasons = append(reasons, end.Reason)
			return nil
		}}})
	s.Require().NoError(err)
	bus := events.NewEventBus()
	s.Require().NoError(assembly.Apply(context.Background(), bus))
	return afterGiven{assembly: assembly, bus: bus, reasons: &reasons}
}

func (a afterGiven) part() fx.Snapshot { return a.assembly.Snapshot().Parts["after-given"] }

func (s *partsSuite) turnEnd(bus events.EventBus, who string) {
	s.Require().NoError(dndevents.TurnEndTopic.On(bus).Publish(context.Background(), dndevents.TurnEndEvent{SubjectID: who}))
}

// It waits: its holder's turns end and nothing is counted.
func (s *partsSuite) TestAnAfterGivenPartWaitsWithItsFullCountWhileItsHolderTakesTurns() {
	p := s.afterGivenRunning(coffeeIn4)
	s.Equal("waiting", p.part().State, "it begins waiting")
	s.Equal(4, p.part().Bag["remaining"], "it begins with its full count")

	s.turnEnd(p.bus, "maintainer")
	s.turnEnd(p.bus, "maintainer")

	s.Equal("waiting", p.part().State)
	s.Equal(4, p.part().Bag["remaining"])
}

// The named giving starts the count at its full number.
func (s *partsSuite) TestAnAfterGivenPartStartsCountingWhenItsHolderIsGivenTheName() {
	p := s.afterGivenRunning(coffeeIn4)
	s.Equal("waiting", p.part().State)

	s.give(p.bus, "maintainer", siteStatus("coffee"))

	s.Equal("counting", p.part().State)
	s.Equal(4, p.part().Bag["remaining"])
}

// Another name does not start it; the right one after it does.
func (s *partsSuite) TestAnAfterGivenPartIgnoresAnotherName() {
	p := s.afterGivenRunning(coffeeIn4)

	s.give(p.bus, "maintainer", siteStatus("tea"))
	s.Equal("waiting", p.part().State, "tea does not match the named giving")
	s.give(p.bus, "maintainer", siteStatus("coffee"))

	s.Equal("counting", p.part().State)
}

// Only its own holder: coffee given to someone else does not start the count.
func (s *partsSuite) TestAnAfterGivenPartStartsOnlyForItsHolder() {
	p := s.afterGivenRunning(coffeeIn4)

	s.give(p.bus, "someone-else", siteStatus("coffee"))
	s.Equal("waiting", p.part().State, "coffee given to someone else does not match")
	s.give(p.bus, "maintainer", siteStatus("coffee"))

	s.Equal("counting", p.part().State)
}

// A rulebook condition is named by the id its ref carries.
func (s *partsSuite) TestAnAfterGivenPartMatchesTheNamedRulebookCondition() {
	p := s.afterGivenRunning(`{"given":"prone","turns":2}`)

	s.give(p.bus, "maintainer", rulebookCondition("dodging"))
	s.Equal("waiting", p.part().State, "another rulebook condition passes")
	s.give(p.bus, "maintainer", rulebookCondition("prone"))

	s.Equal("counting", p.part().State)
	s.Equal(2, p.part().Bag["remaining"])
}

// Only its holder's own turns move the count.
func (s *partsSuite) TestAnAfterGivenPartCountsOnlyItsHoldersTurns() {
	p := s.afterGivenRunning(coffeeIn4)
	s.give(p.bus, "maintainer", siteStatus("coffee"))

	s.turnEnd(p.bus, "someone-else")
	s.Equal(4, p.part().Bag["remaining"], "another's turn ends and the count stays")
	s.turnEnd(p.bus, "maintainer")

	s.Equal(3, p.part().Bag["remaining"])
	s.Equal("counting", p.part().State)
}

// A second giving of the name while it is counting changes nothing.
func (s *partsSuite) TestAnAfterGivenPartDoesNotRestartWhenTheNameIsGivenAgain() {
	p := s.afterGivenRunning(coffeeIn4)
	s.give(p.bus, "maintainer", siteStatus("coffee"))
	s.turnEnd(p.bus, "maintainer")
	s.Equal(3, p.part().Bag["remaining"], "one turn counted")

	s.give(p.bus, "maintainer", siteStatus("coffee"))

	s.Equal(3, p.part().Bag["remaining"])
	s.Equal("counting", p.part().State)
}

// At the end of the count it ends the status, and the reason names the name.
func (s *partsSuite) TestAnAfterGivenPartEndsAtTheLastCountedTurnWithItsReason() {
	p := s.afterGivenRunning(`{"given":"coffee","turns":2}`)
	s.give(p.bus, "maintainer", siteStatus("coffee"))
	s.turnEnd(p.bus, "maintainer")
	s.Equal(1, p.part().Bag["remaining"], "one turn left")

	s.turnEnd(p.bus, "maintainer")

	s.Equal([]string{"after_given_coffee"}, *p.reasons)
}

// It reacts only to givings after the part is attached.
func (s *partsSuite) TestAnAfterGivenPartDoesNotReactToGivingsBeforeAttachment() {
	var reasons []string
	assembly, err := fx.Assemble(fx.AssemblyInput{Key: "application-1", Parts: []fx.PartInput{s.bind(partInput("after-given", endAfterGiven, coffeeIn4))},
		Lifecycle: fx.AssemblyLifecycle{End: func(_ context.Context, _ events.EventBus, end fx.AssemblyEnd) error {
			reasons = append(reasons, end.Reason)
			return nil
		}}})
	s.Require().NoError(err)
	bus := events.NewEventBus()
	s.give(bus, "maintainer", siteStatus("coffee"))
	s.Require().NoError(assembly.Apply(context.Background(), bus))
	p := afterGiven{assembly: assembly, bus: bus, reasons: &reasons}
	s.Equal("waiting", p.part().State, "the coffee given before it was held did not start it")

	s.give(bus, "maintainer", siteStatus("coffee"))

	s.Equal("counting", p.part().State, "the coffee given after it was held did")
}

// The count is its own and is kept: through a save and a load, while waiting
// and while counting.
func (s *partsSuite) TestAnAfterGivenPartIsKeptThroughASaveAndALoadWhileWaitingAndWhileCounting() {
	input := partInput("after-given", endAfterGiven, coffeeIn4)
	definition := fx.AssemblyInput{Key: "application-1", Parts: []fx.PartInput{s.bind(input)},
		Lifecycle: fx.AssemblyLifecycle{End: func(context.Context, events.EventBus, fx.AssemblyEnd) error { return nil }}}
	ctx := context.Background()
	assembly, err := fx.Assemble(definition)
	s.Require().NoError(err)
	bus := events.NewEventBus()
	s.Require().NoError(assembly.Apply(ctx, bus))

	// while waiting
	waiting := assembly.Snapshot()
	s.Equal("waiting", waiting.Parts["after-given"].State)
	s.Require().NoError(assembly.Remove(ctx, bus))
	restored, err := fx.RestoreAssembly(fx.RestoreAssemblyInput{Definition: definition, Snapshot: &waiting})
	s.Require().NoError(err)
	s.Equal("waiting", restored.Snapshot().Parts["after-given"].State)
	s.Equal(4, restored.Snapshot().Parts["after-given"].Bag["remaining"])
	bus = events.NewEventBus()
	s.Require().NoError(restored.Apply(ctx, bus))
	s.give(bus, "maintainer", siteStatus("coffee"))
	s.turnEnd(bus, "maintainer")
	s.Equal("counting", restored.Snapshot().Parts["after-given"].State, "a part restored while waiting still reacts to the named giving")
	s.Equal(3, restored.Snapshot().Parts["after-given"].Bag["remaining"])

	// while counting
	counting := restored.Snapshot()
	s.Require().NoError(restored.Remove(ctx, bus))
	again, err := fx.RestoreAssembly(fx.RestoreAssemblyInput{Definition: definition, Snapshot: &counting})
	s.Require().NoError(err)
	s.Equal("counting", again.Snapshot().Parts["after-given"].State)
	s.Equal(3, again.Snapshot().Parts["after-given"].Bag["remaining"])
	bus = events.NewEventBus()
	s.Require().NoError(again.Apply(ctx, bus))
	s.turnEnd(bus, "maintainer")
	s.Equal(2, again.Snapshot().Parts["after-given"].Bag["remaining"], "a part restored while counting counts on")
}

func (s *partsSuite) TestAnAfterGivenPartIsRefusedByItsSentence() {
	_, err := dndfx.BindPart(partInput("after-given", endAfterGiven, coffeeIn4))
	s.Require().NoError(err, "the same part with a name and a number binds")
	for params, says := range map[string]string{
		`{"turns":4}`:                     `end_after_given requires the name of the status it waits for`,
		`{"given":"","turns":4}`:          `end_after_given requires the name of the status it waits for`,
		`{"given":"  ","turns":4}`:        `end_after_given requires the name of the status it waits for`,
		`{"given":"coffee"}`:              `end_after_given requires turns from 1 to 1000`,
		`{"given":"coffee","turns":0}`:    `end_after_given requires turns from 1 to 1000`,
		`{"given":"coffee","turns":-1}`:   `end_after_given requires turns from 1 to 1000`,
		`{"given":"coffee","turns":1001}`: `end_after_given requires turns from 1 to 1000`,
	} {
		_, err := dndfx.BindPart(partInput("after-given", endAfterGiven, params))
		s.Require().Error(err, params)
		s.Equal(says, err.Error(), params)
	}
	// The library words the unknown-member refusal differently from run to run,
	// so only what it says about the member is pinned.
	_, err = dndfx.BindPart(partInput("after-given", endAfterGiven, `{"given":"a","turns":1,"x":1}`))
	s.Require().Error(err)
	s.Contains(err.Error(), `unknown object member name "x"`)
	for _, edge := range []string{`{"given":"coffee","turns":1}`, `{"given":"coffee","turns":1000}`} {
		_, err := dndfx.BindPart(partInput("after-given", endAfterGiven, edge))
		s.Require().NoError(err, edge)
	}
}

// "Given" means being a recipient (rpg-project#1687): see end_when_given_test.go.

// The coordinator's record of the named thing changes nothing: it is waiting,
// with its full count, before and after.
func (s *partsSuite) TestAnAfterGivenPartDoesNotStartOnTheCoordinatorsRecordOfTheNamedThing() {
	p := s.afterGivenRunning(coffeeIn4)
	s.Equal("waiting", p.part().State)
	s.Equal(4, p.part().Bag["remaining"])

	s.give(p.bus, "maintainer", coordinatorCopy{siteStatus("coffee").(*givenStatus)})

	s.Equal("waiting", p.part().State)
	s.Equal(4, p.part().Bag["remaining"])
}

// The recipient's record, after the coordinator's, starts the count.
func (s *partsSuite) TestAnAfterGivenPartStartsOnTheRecipientsRecordOfTheNamedThing() {
	p := s.afterGivenRunning(coffeeIn4)
	s.give(p.bus, "maintainer", coordinatorCopy{siteStatus("coffee").(*givenStatus)})
	s.Equal("waiting", p.part().State)

	s.give(p.bus, "maintainer", siteStatus("coffee"))

	s.Equal("counting", p.part().State)
	s.Equal(4, p.part().Bag["remaining"])
}

// A rulebook condition is one record and counts as given.
func (s *partsSuite) TestAnAfterGivenPartCountsARulebookConditionAsARecipientsRecord() {
	p := s.afterGivenRunning(`{"given":"prone","turns":2}`)
	s.Equal("waiting", p.part().State)

	s.give(p.bus, "maintainer", rulebookCondition("prone"))

	s.Equal("counting", p.part().State)
	s.Equal(2, p.part().Bag["remaining"])
}
