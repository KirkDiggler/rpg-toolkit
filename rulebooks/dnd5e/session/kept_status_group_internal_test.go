// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/saves"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

func TestKeptReviewRepeatingDueReceiverStartsANewGiving(t *testing.T) {
	grant := encounter.StatusGrant{ID: "held", To: "party_in_sight", Status: json.RawMessage(
		`{"name":"Held","kept_by":"giver","changes":[{"advantage":"saves"}],"maintenance":[{"ends_on":"run"}],"again":"refused"}`)}
	var due []encounter.DueStatus
	for _, member := range []encounter.MemberID{"alice", "bob", "bob", "carol"} {
		due = append(due, encounter.DueStatus{By: "cook", State: "giving", Status: encounter.GrantedStatus{Member: member, Grant: grant}})
	}
	require.Equal(t, [][]encounter.DueStatus{due[:2], due[2:]}, dueGroups(due))
}

func TestKeptReviewSheetlessGiverPreservesFirstRulesRefusal(t *testing.T) {
	for _, tc := range []struct {
		name string
		dead bool
	}{{"missing keeper control", false}, {"unhealable receiver", true}} {
		t.Run(tc.name, func(t *testing.T) {
			mgr, chars, scope := givingParty(t)
			if tc.dead {
				chars.byID["alice"].HitPoints = 0
				chars.byID["alice"].DeathSaveState = &saves.DeathSaveState{Dead: true, Failures: 3}
			}
			g := heldGrant("alice")
			g.Grant.Status = json.RawMessage(`{"name":"Held","kept_by":"giver","changes":[{"advantage":"saves"}],` +
				`"maintenance":[{"ends_on":"run"}],"when_given":[{"heal":2}],"again":"refused"}`)
			// This Held is the world's, as a site writing it makes it.
			mgr.worldStatuses = fixedWorldStatuses{"sess": {"held": g.Grant.Status}}
			scope.forgetGame()
			roster, err := scope.enc.Members()
			require.NoError(t, err)
			before := chars.saves
			_, refusal, fault := mgr.askStatus(context.Background(), scope, "hall", roster, g, statusFromLine, status.Origin{})
			require.NoError(t, fault)
			if tc.dead {
				require.ErrorContains(t, refusal, "target cannot receive healing")
				require.NotErrorIs(t, refusal, ErrNoSheet, "the resolver checks healing before keeper binding on the single-member road")
			} else {
				require.ErrorIs(t, refusal, ErrNoSheet)
				require.ErrorContains(t, refusal, `kept by "hall", who has no sheet here`, "the rules' own words")
			}
			require.Equal(t, before, chars.saves)
		})
	}
}

func TestKeptReviewApplicationLengthsDistinguishColonDelimitedTriples(t *testing.T) {
	one := keptStatusApplicationID("a:b", "c", "d")
	two := keptStatusApplicationID("a", "b:c", "d")
	require.Equal(t, "kept-status:3:a:b:1:c:d", one)
	require.Equal(t, "kept-status:1:a:3:b:c:d", two)
	require.NotEqual(t, one, two)
	require.NotEqual(t, statusApplicationID("a:b", "c", "d", "d"), one)
}
