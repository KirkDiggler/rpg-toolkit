// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

// cast_giver_test.go is who gave a status, on the act a host is handed
// (the ruling: every held status records where it came from, and that
// reaches the wire). A status result's address names the giving's link
// ("cast:<act>/application/0"), which is a record, not an entity; the act's
// result carries the giver beside it, as the rules report it, so a client
// holding two Banes can tell whose is whose without parsing a link.

import (
	"context"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// statusResults is every status-applied result on the acts handed to
// recipient so far, with the activation's ability.
func (s *CastSuite) statusResults(recipient string) []session.ActivationResult {
	s.T().Helper()
	var out []session.ActivationResult
	for _, act := range s.stream.published {
		if act.Recipient != recipient {
			continue
		}
		body, ok := act.Body.(session.ActivateAct)
		if !ok || body.Ability.Ref != refs.Spells.Bane().String() {
			continue
		}
		for _, r := range body.Results {
			if r.Kind == string(encounter.ResultConditionApplied) {
				out = append(out, r)
			}
		}
	}
	return out
}

// castBane has member cast Bane on the skeleton.
func (s *CastSuite) castBane(member string) {
	s.T().Helper()
	s.member = member
	_, err := s.mgr.Cast(context.Background(), &session.CastInput{
		Session: "sess", Member: member, DeclarationID: s.castRow(spells.Bane).ID, Targets: []string{"skeleton"},
	})
	s.Require().NoError(err)
}

// Catches a status result that names its link where it should name who gave
// it: the bard's Bane on the skeleton names the bard as its giver, and its
// link as a link.
func (s *CastSuite) TestACastsStatusResultNamesItsCaster() {
	s.sceneWithAllies(castingBardWithSpells("bard", spells.Bane), nil, 4, 1)
	s.castBane("bard")
	results := s.statusResults("bard")
	s.Require().Len(results, 1, "one Bane landed on the skeleton")
	baned := results[0]
	s.Equal("skeleton", baned.Target.ID)
	s.Equal(status.RefOf(refs.Conditions.Baned().ID).String(), baned.Ref)
	s.Equal("bard", baned.Giver, "the caster is who gave it")
	s.True(strings.HasPrefix(baned.Link, "cast:"), "the link is the cast's record, kept apart: %q", baned.Link)
	s.NotEqual(baned.Giver, baned.Link)
}

// Catches two Banes told alike: two bards each cast Bane on the skeleton,
// and the two results name two givers and two links (the second save also
// rolls the first Bane's d4).
func (s *CastSuite) TestTwoBanesFromTwoCastersAreToldApart() {
	s.sceneWithAllies(castingBardWithSpells("bard", spells.Bane),
		[]*character.Data{castingBardWithSpells("minstrel", spells.Bane)}, 4, 1, 1, 1, 1)
	s.castBane("bard")
	for i := 0; i < 4; i++ {
		turn, err := s.mgr.Turn(context.Background(), &session.TurnInput{Session: "sess", Member: "bard"})
		s.Require().NoError(err)
		if turn.Active == "minstrel" {
			break
		}
		_, err = s.mgr.EndTurn(context.Background(), &session.EndTurnInput{Session: "sess", Member: turn.Active,
			DeclarationID: currentEndTurnID(s.T(), s.mgr, "sess", turn.Active)})
		s.Require().NoError(err)
	}
	s.castBane("minstrel")
	results := s.statusResults("minstrel")
	s.Require().Len(results, 2, "both Banes are told")
	s.Equal([]string{"bard", "minstrel"}, []string{results[0].Giver, results[1].Giver}, "each names its own caster")
	s.NotEqual(results[0].Link, results[1].Link, "under two links")
}

// Catches a removal that names its link where it should name who gave it:
// the bard rests, her Bane ends on the skeleton, and the lifted condition
// names the bard as its giver and the cast's link as its link.
func (s *CastSuite) TestAnEndedCastsStatusNamesItsCaster() {
	s.sceneWithAllies(castingBardWithSpells("bard", spells.Bane), nil, 4, 1)
	s.castBane("bard")
	link := s.statusResults("bard")[0].Link
	ctx := context.Background()
	_, err := s.mgr.Dissolve(ctx, &session.DissolveInput{Session: "sess", Member: "bard", Cause: session.ByDecision()})
	s.Require().NoError(err)
	_, err = s.mgr.Rest(ctx, &session.RestInput{Session: "sess", Kind: session.RestShort, Resters: []session.Rester{{Member: "bard"}}})
	s.Require().NoError(err)
	var lifted []*session.ConditionLifted
	for _, act := range s.stream.published {
		if change, ok := act.Body.(session.StateChange); ok && act.Recipient == "bard" && change.Condition != nil &&
			change.Condition.Ref == status.RefOf(refs.Conditions.Baned().ID).String() {
			lifted = append(lifted, change.Condition)
		}
	}
	s.Require().NotEmpty(lifted, "the Bane's end is told")
	for _, c := range lifted {
		s.Equal("bard", c.Giver)
		s.Equal(link, c.Link)
	}
}
