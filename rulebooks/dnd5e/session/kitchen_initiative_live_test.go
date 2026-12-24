// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"testing"
)

// kitchen_initiative_live_test.go is the kitchen's Warmed up in a forming
// fight, with statuses live: alice's roll carries the status's +1 exactly
// once, under the status's own title, after Dexterity. The bonus is the
// sheet's own initiative contribution; the session adds nothing beside it,
// so it is never counted twice.

func TestALiveWarmedUpMemberRollsPlusOneOnceWhenAFightForms(t *testing.T) {
	s := &KitchenStatusSuite{live: true}
	s.SetT(t)
	s.SetupTest()
	holdNoConditions(s.characters, s.sessions, "sess")
	s.say("warm")
	s.Require().True(heldOf(t, s.mgr, "sess", "alice").Statuses, "precondition: alice is read from her statuses")

	s.Equal([]string{"alice", "a-goblin"}, s.walk(), "the +1 breaks the tie")
	entry, ok := fightFormedFor(s.stream, "alice")
	s.Require().True(ok, "alice is told the fight formed")
	s.Require().NotNil(entry.Fight)
	alice := rollOfMember(entry.Fight.Rolls, "alice")
	s.Require().NotNil(alice)
	var names []string
	for _, m := range alice.Modifiers {
		names = append(names, m.Source)
	}
	s.Equal([]string{"Dexterity", "Warmed up"}, names, "Warmed up is counted once, by its title")
	s.Equal(1, modifierNamed(alice, "Warmed up").Value)
	sum := alice.Dice[0]
	for _, m := range alice.Modifiers {
		sum += m.Value
	}
	s.Equal(sum, alice.Total)
}
