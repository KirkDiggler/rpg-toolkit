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

// A status ends when its holder takes damage (rpg-project#1690): the end_on part on
// the damage_received beat.

const endOnDamaged = `{"beat":"damage_received","reason":"damaged"}`

func (s *partsSuite) damagedAssembly(reasons *[]string, parts ...fx.PartInput) *fx.Assembly {
	assembly, err := fx.Assemble(fx.AssemblyInput{Key: "application-1", Parts: parts,
		Lifecycle: fx.AssemblyLifecycle{End: func(_ context.Context, _ events.EventBus, end fx.AssemblyEnd) error {
			*reasons = append(*reasons, end.Reason)
			return nil
		}}})
	s.Require().NoError(err)
	return assembly
}

func (s *partsSuite) damage(bus events.EventBus, who string, amount int, droppedToZero bool) {
	s.Require().NoError(dndevents.DamageTakenTopic.On(bus).Publish(context.Background(),
		&dndevents.DamageTakenEvent{MemberID: who, Amount: amount, DroppedToZero: droppedToZero}))
}

func (s *partsSuite) damagedRunning() (*fx.Assembly, events.EventBus, *[]string) {
	var reasons []string
	assembly := s.damagedAssembly(&reasons, s.bind(partInput("ends-0", dndfx.KindEndOn, endOnDamaged)))
	bus := events.NewEventBus()
	s.Require().NoError(assembly.Apply(context.Background(), bus))
	return assembly, bus, &reasons
}

// Damage on its holder ends it, and the reason takes damage.
func (s *partsSuite) TestAnEndOnDamagedPartEndsWhenItsHolderTakesDamage() {
	assembly, bus, reasons := s.damagedRunning()
	s.Equal("active", assembly.Snapshot().Parts["ends-0"].State)

	s.damage(bus, "maintainer", 3, false)

	s.Equal([]string{"damaged"}, *reasons)
}

// A hit of no damage changes nothing: the same exact state before and after,
// and the next real hit ends it.
func (s *partsSuite) TestAnEndOnDamagedPartIsNotEndedByAHitForNothing() {
	assembly, bus, reasons := s.damagedRunning()
	s.Equal("active", assembly.Snapshot().Parts["ends-0"].State)

	s.damage(bus, "maintainer", 0, false)
	s.Equal("active", assembly.Snapshot().Parts["ends-0"].State)
	s.damage(bus, "maintainer", 1, false)

	s.Equal([]string{"damaged"}, *reasons, "the hit that landed ended it")
}

// Damage on another member changes nothing.
func (s *partsSuite) TestAnEndOnDamagedPartIsNotEndedByAnotherMembersDamage() {
	assembly, bus, reasons := s.damagedRunning()
	s.Equal("active", assembly.Snapshot().Parts["ends-0"].State)

	s.damage(bus, "someone-else", 3, false)
	s.Equal("active", assembly.Snapshot().Parts["ends-0"].State)
	s.damage(bus, "maintainer", 3, false)

	s.Equal([]string{"damaged"}, *reasons, "its own holder's damage ended it")
}

// One hit that damages AND drops its holder to zero, with both endings on the
// status: it ends once, and the reason is the one of the part held first.
func (s *partsSuite) TestAHitThatDamagesAndDropsToZeroEndsAStatusWithBothEndingsOnce() {
	var reasons []string
	damagedFirst := s.damagedAssembly(&reasons,
		s.bind(partInput("ends-0", dndfx.KindEndOn, endOnDamaged)),
		s.bind(partInput("ends-1", dndfx.KindEndOn, `{"beat":"dropped_to_zero","reason":"dropped_to_zero"}`)))
	bus := events.NewEventBus()
	s.Require().NoError(damagedFirst.Apply(context.Background(), bus))
	s.Equal("active", damagedFirst.Snapshot().Parts["ends-0"].State)

	s.damage(bus, "maintainer", 20, true)

	s.Equal([]string{"damaged"}, reasons)
}

func (s *partsSuite) TestAnEndOnPartStillRefusesABeatItDoesNotSupport() {
	_, err := dndfx.BindPart(partInput("ends-0", dndfx.KindEndOn, endOnDamaged))
	s.Require().NoError(err, "the same part on the supported beat binds")
	_, err = dndfx.BindPart(partInput("ends-0", dndfx.KindEndOn, `{"beat":"attack_attempt","reason":"damaged"}`))
	s.Require().Error(err)
	s.Equal("end policy requires a supported holder beat and an explicit reason", err.Error())
}

// The same hit with the endings the other way round: the reason is the one of
// the part held first, so the order a status writes its endings in decides it.
func (s *partsSuite) TestTheReasonOfAHitThatDamagesAndDropsToZeroIsTheFirstEndingHeld() {
	var reasons []string
	zeroFirst := s.damagedAssembly(&reasons,
		s.bind(partInput("ends-0", dndfx.KindEndOn, `{"beat":"dropped_to_zero","reason":"dropped_to_zero"}`)),
		s.bind(partInput("ends-1", dndfx.KindEndOn, endOnDamaged)))
	bus := events.NewEventBus()
	s.Require().NoError(zeroFirst.Apply(context.Background(), bus))
	s.Equal("active", zeroFirst.Snapshot().Parts["ends-0"].State)

	s.damage(bus, "maintainer", 20, true)

	s.Equal([]string{"dropped_to_zero"}, reasons)
}
