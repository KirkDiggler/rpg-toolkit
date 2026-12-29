// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resolution"
)

// resolveDodge resolves alice's Dodge the way [Manager.Activate] does,
// under application, and returns resolution's output unlanded, so what the
// rules asked of the host can be read before session lands it.
func (s *ActivationLinkSuite) resolveDodge(application string) (*resolution.Output, error) {
	scope, err := s.mgr.openForWrite(s.ctx, "sess")
	s.Require().NoError(err)
	machine, err := s.mgr.newActivation(scope, &resolution.ActivationInput{
		MemberID: "alice", Ability: refs.CombatAbilities.Dodge(),
		Roller: &diceSeam{roller: s.mgr.dice}, ApplicationID: application,
	})
	s.Require().NoError(err)
	game, err := scope.game()
	s.Require().NoError(err)
	s.Require().NotNil(game, "statuses are live")
	roster, err := scope.enc.Members()
	s.Require().NoError(err)
	cast, failures := s.mgr.compileResolutionCast(s.ctx, scope.data, game, roster, s.chars.byID["alice"])
	s.Require().Empty(failures)
	return s.mgr.resolve(s.ctx, scope, resolutionAsk{Live: scope.enc, Participants: cast, Machine: machine})
}

// TestADodgeCountsItsNextTurnUnderItsLink: on statuses, alice's Dodge gives
// dodging under the activation's link, and its next-turn count arrives under
// that link marked outside-a-fight (status.Count OutsideFight): the courier
// passes the mark, the host decides which clock she is on.
func (s *ActivationLinkSuite) TestADodgeCountsItsNextTurnUnderItsLink() {
	link := activationApplicationID("sess", refs.CombatAbilities.Dodge().ID, "alice")
	out, err := s.resolveDodge(link)
	s.Require().NoError(err)

	var counted []resolution.StatusRoundCountChange
	for _, change := range out.StatusRoundCountChanges {
		if change.ApplicationID == link {
			counted = append(counted, change)
		}
	}
	s.Contains(counted, resolution.StatusRoundCountChange{
		Member: "alice", ApplicationID: link, CountName: "next turn", Rounds: 1, OutsideFight: true,
	}, "the next turn is counted under the Dodge's link, marked outside-a-fight")
}

// TestAnUnlinkedDodgeIsRefused: the link is what a lapse names, so the
// courier refuses a Dodge given under none, by name; session always passes
// one ([activationApplicationID]).
func (s *ActivationLinkSuite) TestAnUnlinkedDodgeIsRefused() {
	_, err := s.resolveDodge("")
	s.Require().ErrorIs(err, resolution.ErrBadActivation)
	s.ErrorContains(err, "link")
}
