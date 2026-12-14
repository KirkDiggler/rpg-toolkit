// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package effects_test

import (
	"context"

	"github.com/KirkDiggler/rpg-toolkit/events"
	fx "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects/machine"
	dndfx "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/effects"
	dndevents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
)

const halveLapseOnCoffee = `{"halved_by":["coffee"]}`

type roundLapseProbe struct {
	bus     events.EventBus
	changes []dndevents.StatusRoundCountChangedEvent
	ends    []string
}

func (s *partsSuite) roundLapse() *roundLapseProbe {
	p := &roundLapseProbe{bus: events.NewEventBus()}
	bound, err := dndfx.BindPart(partInput("lapse", dndfx.KindLapse, halveLapseOnCoffee))
	s.Require().NoError(err)
	s.Require().NotNil(bound.RoundCountChange)
	var assembly *fx.Assembly
	assembly, err = fx.Assemble(fx.AssemblyInput{Key: "application-1", Parts: []fx.PartInput{bound.Part}, Lifecycle: fx.AssemblyLifecycle{
		End: func(_ context.Context, _ events.EventBus, end fx.AssemblyEnd) error {
			p.ends = append(p.ends, end.Reason)
			return nil
		},
		Changed: func(_ context.Context, _ events.EventBus, change fx.AssemblyChange) error {
			s.Equal("lapse", change.PartKey)
			count, ok := bound.RoundCountChange(assembly.Snapshot().Parts[change.PartKey])
			s.Require().True(ok)
			p.changes = append(p.changes, count)
			return nil
		},
	}})
	s.Require().NoError(err)
	s.Require().NoError(assembly.Apply(context.Background(), p.bus))
	return p
}

func (s *partsSuite) TestHalvingLapsePartAsksForOneScalePerMatchingGiving() {
	p := s.roundLapse()
	s.Empty(p.changes, "attachment asks for nothing")
	s.give(p.bus, "maintainer", siteStatus("tea"))
	s.give(p.bus, "someone-else", siteStatus("coffee"))
	s.Empty(p.changes, "wrong name and wrong holder ask for nothing")

	want := dndevents.StatusRoundCountChangedEvent{SubjectID: "maintainer", ApplicationID: "application-1",
		Numerator: 1, Denominator: 2, RoundDown: true, Cause: "coffee"}
	s.give(p.bus, "maintainer", siteStatus("coffee"))
	s.Equal([]dndevents.StatusRoundCountChangedEvent{want}, p.changes)
	s.give(p.bus, "maintainer", siteStatus("coffee"))
	s.Equal([]dndevents.StatusRoundCountChangedEvent{want, want}, p.changes)
	s.Empty(p.ends, "the part never ends from a giving without an answer from world time")

	s.Require().NoError(dndevents.StatusLapsedTopic.On(p.bus).Publish(context.Background(),
		dndevents.StatusLapsedEvent{SubjectID: "maintainer", ApplicationID: "application-1", Cause: "coffee"}))
	s.Equal([]string{"given_coffee"}, p.ends)
}

func (s *partsSuite) TestHalvingLapseWithUnknownCauseUsesTheNaturalReason() {
	p := s.roundLapse()
	s.give(p.bus, "maintainer", siteStatus("coffee"))
	s.Require().Len(p.changes, 1, "the part does halve for coffee")

	s.Require().NoError(dndevents.StatusLapsedTopic.On(p.bus).Publish(context.Background(),
		dndevents.StatusLapsedEvent{SubjectID: "maintainer", ApplicationID: "application-1", Cause: "tea"}))
	s.Equal([]string{"rounds_passed"}, p.ends, "the cause neither replaces the reason nor prevents expiry")
}

func (s *partsSuite) TestInspectRoundAfterGivenRejectsATurnCounter() {
	in := &dndfx.InspectPartInput{Declaration: partInput("after-given", dndfx.KindEndAfterGiven, `{"given":"coffee","rounds":4}`).Declaration,
		Snapshot: fx.Snapshot{State: "counting", Bag: machine.Bag{}}}
	ok, err := dndfx.InspectPart(in)
	s.Require().NoError(err)
	s.Equal(&dndfx.PartInfo{AfterGiven: &dndfx.AfterGivenInfo{Counting: true}}, ok)

	in.Snapshot.Bag["remaining"] = 3
	_, err = dndfx.InspectPart(in)
	s.EqualError(err, "end_after_given in rounds requires an explicit empty bag")
}

func (s *partsSuite) TestInspectHalvingLapseRejectsAnUnknownSavedHalvingID() {
	in := &dndfx.InspectPartInput{Declaration: partInput("lapse", dndfx.KindLapse, halveLapseOnCoffee).Declaration,
		Snapshot: fx.Snapshot{State: "active", Bag: machine.Bag{"halving": "coffee"}}}
	_, err := dndfx.InspectPart(in)
	s.Require().NoError(err)

	in.Snapshot.Bag["halving"] = "tea"
	_, err = dndfx.InspectPart(in)
	s.EqualError(err, "lapse requires a known state and a valid last halving")
}
