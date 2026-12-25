// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"slices"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

type discoveryReviewDice struct{ calls int }

func (d *discoveryReviewDice) Roll(_ context.Context, size int) (int, error) {
	d.calls++
	return onTheDie(10, size), nil
}

func (s *AutomaticDiscoverySDKSuite) TestJoinDiscoveryUsesTheRestedRecordRatherThanTheStagedRage() {
	for _, rageAfterJoin := range []bool{false, true} {
		name := "first admission clears staged rage before the automatic check"
		if rageAfterJoin {
			name = "control: an actually raging character rolls strength with advantage"
		}
		s.Run(name, func() {
			ctx := context.Background()
			characters := newFakeCharacters(dwarfCharacter("alice"), ragingDwarfOnStatuses("bob"))
			dice := &discoveryReviewDice{}
			sessions := newFakeSessions()
			mgr, err := session.NewManager(&session.Config{StatusesLive: true, Record: session.DiscardRecord{}, Acts: session.Told(session.DiscardActs{}), Seats: newFakeSeats(),
				Sessions: sessions, Encounters: newFakeEncounters(), Characters: characters,
				CharacterConfig: newFakeCharacterConfig(),
				Dice:            dice,
				PresentationIDs: testPresentationIDs{}, TurnDriver: session.Pass{},
			})
			s.Require().NoError(err)
			world := authoredWorld()
			world.Session = "run"
			world.Field.Concealments = []encounter.ConcealmentInput{{
				ID: "hall/strength-secret", Checks: []encounter.CheckApproach{{Ability: "athletics", DC: 99}},
				Cells: []spatial.Position{{X: 3, Y: 1}},
			}}
			launchScene(s.T(), mgr, world)
			lookAgainLive(s.T(), mgr, characters, sessions, world.Session)
			position := spatial.Position{X: 2, Y: 1}
			if rageAfterJoin {
				position = spatial.Position{} // out of range during admission/rest
			}
			_, err = mgr.Join(ctx, &session.JoinInput{Session: "run", Member: "bob", Position: position})
			s.Require().NoError(err)
			s.False(slices.ContainsFunc(characters.byID["bob"].Statuses, func(held status.Data) bool {
				return held.ID == refs.Conditions.Raging().ID
			}), "first admission actually removed the old rage")
			if rageAfterJoin {
				s.Zero(dice.calls)
				characters.byID["bob"] = ragingDwarfOnStatuses("bob")
				_, err = mgr.Move(ctx, &session.MoveInput{Session: "run", Member: "bob", Path: []spatial.Position{{X: 1}, {X: 2}, {X: 3}}})
				s.Require().NoError(err)
				s.Equal(2, dice.calls, "the control proves stale rage would change the check")
			} else {
				s.Equal(1, dice.calls, "Join is not a walker: the consult must refresh its pre-rest staging")
			}
			checks := beatsNamed(storyBeats(s.T(), mgr, "run", "bob"), encounter.BeatDiscoveryChecked)
			s.Len(checks, 1)
		})
	}
}
