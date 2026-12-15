// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package effects_test

import (
	"context"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/events"
	fx "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	dndfx "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/effects"
)

// A count of turns that is halved when its holder is given another, by name
// (rpg-project#1686): the duration part's optional halved_by.

// halvedRunning is one running duration part with halved_by.
type halvedRunning struct {
	assembly *fx.Assembly
	bus      events.EventBus
	reasons  *[]string
}

func (s *partsSuite) halvedAssembly(params string, reasons *[]string) *fx.Assembly {
	assembly, err := fx.Assemble(fx.AssemblyInput{Key: "application-1", Parts: []fx.PartInput{s.bind(partInput("clock", dndfx.KindDuration, params))},
		Lifecycle: fx.AssemblyLifecycle{End: func(_ context.Context, _ events.EventBus, end fx.AssemblyEnd) error {
			*reasons = append(*reasons, end.Reason)
			return nil
		}}})
	s.Require().NoError(err)
	return assembly
}

func (s *partsSuite) halvedRunning(params string) halvedRunning {
	var reasons []string
	assembly := s.halvedAssembly(params, &reasons)
	bus := events.NewEventBus()
	s.Require().NoError(assembly.Apply(context.Background(), bus))
	return halvedRunning{assembly: assembly, bus: bus, reasons: &reasons}
}

func (h halvedRunning) left() any { return h.assembly.Snapshot().Parts["clock"].Bag["remaining"] }

const halvedBy8 = `{"turn_ends":8,"halved_by":["coffee"]}`

// Halving reads before and after: 8 left becomes 4, 7 becomes 3, 2 becomes 1.
func (s *partsSuite) TestADurationHalvesWhatIsLeftWhenItsHolderIsGivenTheName() {
	for _, tc := range []struct{ start, turns, before, after int }{
		{8, 0, 8, 4},
		{8, 1, 7, 3},
		{2, 0, 2, 1},
	} {
		s.Run(fmt.Sprintf("%d left", tc.before), func() {
			p := s.halvedRunning(fmt.Sprintf(`{"turn_ends":%d,"halved_by":["coffee"]}`, tc.start))
			for range tc.turns {
				s.turnEnd(p.bus, "maintainer")
			}
			s.Equal(tc.before, p.left())

			s.give(p.bus, "maintainer", siteStatus("coffee"))

			s.Equal(tc.after, p.left())
			s.Equal("active", p.assembly.Snapshot().Parts["clock"].State)
		})
	}
}

// With one left the name ends it at once, and the reason is the one
// end_when_given gives for the same name.
func (s *partsSuite) TestADurationWithOneLeftEndsWhenItsHolderIsGivenTheName() {
	p := s.halvedRunning(`{"turn_ends":2,"halved_by":["coffee"]}`)
	s.turnEnd(p.bus, "maintainer")
	s.Equal(1, p.left(), "one turn left")

	s.give(p.bus, "maintainer", siteStatus("coffee"))

	s.Equal([]string{"given_coffee"}, *p.reasons)
}

// Another name changes nothing: the same exact number before and after.
func (s *partsSuite) TestADurationIsNotHalvedByAnotherName() {
	p := s.halvedRunning(halvedBy8)
	s.Equal(8, p.left())

	s.give(p.bus, "maintainer", siteStatus("tea"))

	s.Equal(8, p.left())
}

// Another member's giving changes nothing; its own holder's does.
func (s *partsSuite) TestADurationIsHalvedOnlyByItsOwnHoldersGiving() {
	p := s.halvedRunning(halvedBy8)
	s.Equal(8, p.left())

	s.give(p.bus, "someone-else", siteStatus("coffee"))
	s.Equal(8, p.left())
	s.give(p.bus, "maintainer", siteStatus("coffee"))

	s.Equal(4, p.left(), "the holder's own giving halves it")
}

// A giving before it is held changes nothing.
func (s *partsSuite) TestADurationIsNotHalvedByWhatWasGivenBeforeItWasHeld() {
	var reasons []string
	assembly := s.halvedAssembly(halvedBy8, &reasons)
	bus := events.NewEventBus()
	s.give(bus, "maintainer", siteStatus("coffee"))
	s.Require().NoError(assembly.Apply(context.Background(), bus))
	p := halvedRunning{assembly: assembly, bus: bus, reasons: &reasons}
	s.Equal(8, p.left(), "the coffee given before it was held did not halve it")

	s.give(bus, "maintainer", siteStatus("coffee"))

	s.Equal(4, p.left(), "the coffee given after it was held did")
}

// Every matching giving halves the count again, and each name in the list counts.
func (s *partsSuite) TestADurationIsHalvedAgainByEveryGivingOfEveryNameItHas() {
	p := s.halvedRunning(`{"turn_ends":8,"halved_by":["coffee","tea"]}`)
	s.Equal(8, p.left())

	s.give(p.bus, "maintainer", siteStatus("coffee"))
	s.Equal(4, p.left())
	s.give(p.bus, "maintainer", siteStatus("tea"))
	s.Equal(2, p.left())
	s.give(p.bus, "maintainer", siteStatus("coffee"))
	s.Equal(1, p.left())
	s.give(p.bus, "maintainer", siteStatus("tea"))

	s.Equal([]string{"given_tea"}, *p.reasons, "with one left the next giving ends it, naming that giving")
}

// A halved count is the count: kept through a save and a load.
func (s *partsSuite) TestAHalvedDurationIsKeptThroughASaveAndALoad() {
	input := partInput("clock", dndfx.KindDuration, halvedBy8)
	definition := fx.AssemblyInput{Key: "application-1", Parts: []fx.PartInput{s.bind(input)},
		Lifecycle: fx.AssemblyLifecycle{End: func(context.Context, events.EventBus, fx.AssemblyEnd) error { return nil }}}
	ctx := context.Background()
	assembly, err := fx.Assemble(definition)
	s.Require().NoError(err)
	bus := events.NewEventBus()
	s.Require().NoError(assembly.Apply(ctx, bus))
	s.give(bus, "maintainer", siteStatus("coffee"))
	snapshot := assembly.Snapshot()
	s.Equal(4, snapshot.Parts["clock"].Bag["remaining"])
	s.Require().NoError(assembly.Remove(ctx, bus))

	restored, err := fx.RestoreAssembly(fx.RestoreAssemblyInput{Definition: definition, Snapshot: &snapshot})
	s.Require().NoError(err)
	info, err := dndfx.InspectPart(&dndfx.InspectPartInput{Declaration: input.Declaration, Snapshot: restored.Snapshot().Parts["clock"]})
	s.Require().NoError(err)
	s.Equal(&dndfx.PartInfo{Duration: &dndfx.DurationInfo{Remaining: 4}}, info)
	bus = events.NewEventBus()
	s.Require().NoError(restored.Apply(ctx, bus))
	s.turnEnd(bus, "maintainer")
	s.Equal(3, restored.Snapshot().Parts["clock"].Bag["remaining"], "it counts on from the halved number")
	s.give(bus, "maintainer", siteStatus("coffee"))
	s.Equal(1, restored.Snapshot().Parts["clock"].Bag["remaining"], "and still halves: 3 becomes 1")
}

func (s *partsSuite) TestADurationWithHalvedByIsRefusedByItsSentence() {
	_, err := dndfx.BindPart(partInput("clock", dndfx.KindDuration, halvedBy8))
	s.Require().NoError(err, "the same part with a name binds")
	for params, says := range map[string]string{
		`{"turn_ends":8,"halved_by":[""]}`:                      `duration requires the name of each status that halves it`,
		`{"turn_ends":8,"halved_by":["  "]}`:                    `duration requires the name of each status that halves it`,
		`{"turn_ends":8,"halved_by":["coffee","coffee"]}`:       `duration lists coffee twice in halved_by`,
		`{"turn_ends":8,"skip_first":true,"halved_by":["tea"]}`: `duration cannot halve its count while it has a first turn it does not count`,
	} {
		_, err := dndfx.BindPart(partInput("clock", dndfx.KindDuration, params))
		s.Require().Error(err, params)
		s.Equal(says, err.Error(), params)
	}
}

// coordinatorCopy is a status given the way the rules give one: a giving is
// two records, and two events with the same name, one for the coordinator's
// record and one for the recipient's. A count that is halved by the giving is
// halved once, by the record its holder holds.
type coordinatorCopy struct{ *givenStatus }

func (coordinatorCopy) IsCoordinatorRecord() bool { return true }

func (s *partsSuite) TestADurationIsHalvedOncePerGivingNotOncePerRecord() {
	p := s.halvedRunning(halvedBy8)
	s.Equal(8, p.left())

	s.give(p.bus, "maintainer", coordinatorCopy{siteStatus("coffee").(*givenStatus)})
	s.Equal(8, p.left(), "the coordinator's record of the giving does not halve it")
	s.give(p.bus, "maintainer", siteStatus("coffee"))

	s.Equal(4, p.left(), "the recipient's record of the same giving halves it, once")
}
