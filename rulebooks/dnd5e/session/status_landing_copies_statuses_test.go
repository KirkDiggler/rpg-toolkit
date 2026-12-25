// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
)

// status_landing_copies_statuses_test.go is A STATUS HELD TWICE IS TWO
// HOLDINGS on the statuses path: the sparrer's `steady` is kept by its
// giver (so each giver's copy has its own link) and stacks; it gives
// itself one for good (alice asks its line) and guard-1's machine gives it
// another for a round, so the sparrer holds two copies from two givers. The
// second giving lands its own moment (loud steps to rowdy), and guard-1's
// copy lapsing while the sparrer's own stays lands its ended (rowdy steps to
// eased). Told apart by id alone, neither would land: the sparrer holds
// `steady` throughout.

// Text changes on the machine-gives site: `steady` is kept and stacks, guard-1's machine
// gives it for a round, and rowdy hears an ending.
const (
	steadyRefused = "    name: Steady\n    changes:\n      - advantage: checks\n        when: { ability: strength }\n" +
		"    maintenance: [ { ends_on: rest } ]\n    again: refused"
	steadyStacks = "    name: Steady\n    kept_by: giver\n    changes:\n      - advantage: checks\n        when: { ability: strength }\n" +
		"    maintenance: [ { ends_on: rest } ]\n    again: stacks"
	guardGivesForever = "        - apply_status: { status: steady, to: the_one_named }\n"
	guardGivesARound  = "        - apply_status: { status: steady, to: the_one_named, until: { rounds: 1 } }\n"
	rowdyWas          = "        rowdy:\n          transitions:\n            - { on: time, do: [{ pick: time }] }\n" +
		"            - { on: turn, do: [{ pick: time }] }\n"
	rowdyEases = "        rowdy:\n          transitions:\n            - { on: \"status_ended:steady\", to: eased }\n" +
		"            - { on: time, do: [{ pick: time }] }\n            - { on: turn, do: [{ pick: time }] }\n" +
		"        eased:\n          transitions:\n            - { on: time, do: [{ pick: time }] }\n" +
		"            - { on: turn, do: [{ pick: time }] }\n"
)

// StatusCopiesLandSuite lands a status held twice, copy by copy.
type StatusCopiesLandSuite struct {
	suite.Suite
	scene    *disScene
	sessions *fakeSessions
}

func TestStatusCopiesLandSuite(t *testing.T) { suite.Run(t, new(StatusCopiesLandSuite)) }

// SetupTest launches the landing scene with statuses live and every sheet
// stripped to its statuses.
func (s *StatusCopiesLandSuite) SetupTest() {
	var sessions *fakeSessions
	s.scene = newLandingSceneConfigured(s.T(), func(c *session.Config) {
		c.StatusesLive = true
		sessions = c.Sessions.(*fakeSessions)
	}, append(machineGivesChanges(), steadyRefused, steadyStacks, guardGivesForever, guardGivesARound, rowdyWas, rowdyEases)...)
	ctx := context.Background()
	for _, id := range []string{"alice", "bob"} {
		sheet, err := s.scene.chars.GetCharacter(ctx, id)
		s.Require().NoError(err)
		toStatuses(sheet)
		s.Require().NoError(s.scene.chars.SaveCharacter(ctx, sheet))
	}
	s.Require().NoError(npcsToStatuses(sessions))
	s.sessions = sessions
}

// steadyCopies is how many copies of `steady` the sparrer's stored sheet
// holds (the sheet's facts name a status once, however many copies).
func (s *StatusCopiesLandSuite) steadyCopies() int {
	data, err := s.sessions.GetSession(context.Background(), "sess")
	s.Require().NoError(err)
	copies := 0
	for _, npc := range data.NPCs {
		if npc.ID != "sparrer" {
			continue
		}
		for _, held := range npc.Statuses {
			if held.ID == "steady" {
				copies++
			}
		}
	}
	return copies
}

// waitUntilHeld is alice waiting, up to three times, until the sparrer
// holds n copies of `steady`.
func (s *StatusCopiesLandSuite) waitUntilHeld(n int) {
	for i := 0; i < 3 && s.steadyCopies() != n; i++ {
		_, err := s.scene.mgr.Wait(context.Background(), &session.WaitInput{Session: s.scene.run, Member: "alice"})
		s.Require().NoError(err)
	}
}

// TestASecondCopyLandsAndOneCopyEndingLandsOnStatuses: the second giving
// lands while the first is held, and one copy's end lands while the other
// stays.
func (s *StatusCopiesLandSuite) TestASecondCopyLandsAndOneCopyEndingLandsOnStatuses() {
	s.scene.sayTo("alice", "sparrer", "steady-me")
	s.Require().Equal(1, s.steadyCopies())
	s.Require().Equal("loud", s.scene.machineStateOf("sparrer"), "positive first: the first giving landed")

	s.waitUntilHeld(2)

	s.Equal(2, s.steadyCopies(), "guard-1's machine gave it a second copy")
	s.Equal("rowdy", s.scene.machineStateOf("sparrer"), "the second copy landed its own moment")

	s.waitUntilHeld(1)

	s.Equal(1, s.steadyCopies(), "guard-1's copy ran out, the sparrer's own stays")
	s.Equal([]string{"steady"}, s.scene.statusesOf("sparrer"))
	s.Equal("eased", s.scene.machineStateOf("sparrer"), "and the one copy's end landed")
}
