// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// held_reads_test.go is WHAT A MEMBER HOLDS, READ ONE WAY. Every shared test
// helper that asks "does she hold X" asks here first: the session's own rule
// ([session.Manager.HeldForTest], which is readsStatuses over the session's
// game and the stored sheet) says which ONE system the member is read from.
// Read from statuses, the helper answers from the rows the sheet shows
// (CharacterState.Statuses) or, for what a row does not show, the statuses as
// saved; read from conditions, it answers as it always did. A helper never
// reads both and never decides for itself which to read.

// heldOf is what member of the session run holds, as the session reads it.
func heldOf(t testing.TB, mgr *session.Manager, run, member string) session.HeldForTest {
	t.Helper()
	held, err := mgr.HeldForTest(context.Background(), run, member)
	require.NoError(t, err, "reading what %s holds", member)
	return held
}

// titled is how many of rows are titled title: a site status's title is its
// authored name, as a condition's Name was.
func titled(rows []session.StatusRow, title string) int {
	n := 0
	for _, row := range rows {
		if row.Title == title {
			n++
		}
	}
	return n
}

// rowOf says whether rows hold the status id.
func rowOf(rows []session.StatusRow, id string) bool {
	want := status.RefOf(id).String()
	for _, row := range rows {
		if row.Ref == want {
			return true
		}
	}
	return false
}

// statusIDOf is the status a rulebook condition ref names: the rulebook
// gives each one the condition's own id (refs.Conditions.Dodging() is the
// status "dodging"), as creation gives a domain reaction the feature's.
func statusIDOf(ref string) string {
	if parsed, err := core.ParseString(ref); err == nil {
		return parsed.ID
	}
	return ref[strings.LastIndex(ref, ":")+1:]
}

// ownCountName is the name a lapse carries for a giving's own count, as the
// member is read: "" on the legacy path, where the own count is the unnamed
// one, and [status.CountRounds] on the statuses path, where every count is
// named and a status's own rounds are the count called "rounds".
func ownCountName(t testing.TB, mgr *session.Manager, run, member string) string {
	t.Helper()
	if heldOf(t, mgr, run, member).Statuses {
		return status.CountRounds
	}
	return ""
}

// domainReaction is the status creation gives a cleric's domain reaction
// (character.Draft.compileStatuses): the feature's own id, given with its
// uses. A fixture that hand-adds the feature and its pool gives this beside
// them, with the pool's uses.
func domainReaction(feature *core.Ref, uses int) []status.Data {
	return session.GivenStatusesForTest(classes.StatusRef{ID: feature.ID, With: map[string]any{status.NumberUses: uses}})
}

// commandedIn is Command's compulsion among the statuses member holds, as
// [conditions.DecodeCommanded] reads it from conditions: the first commanded
// status given, its word and its giver as the status was given them
// (spells.CommandWordParameter and [status.GiverHole]), its turns left.
func commandedIn(saved []status.Data, member string) (*conditions.CommandedConditionData, bool) {
	for _, d := range saved {
		if d.ID != refs.Conditions.Commanded().ID {
			continue
		}
		word, _ := d.With[spells.CommandWordParameter].(string)
		giver, _ := d.With[status.GiverHole].(string)
		return &conditions.CommandedConditionData{
			Ref: refs.Conditions.Commanded(), MemberID: member, CasterID: giver, Word: word,
			TurnEndsLeft: d.Have["turns"],
		}, true
	}
	return nil, false
}

// commandsIn is how many commanded statuses are saved: each caster's order is
// its own giving.
func commandsIn(saved []status.Data) int {
	n := 0
	for _, d := range saved {
		if d.ID == refs.Conditions.Commanded().ID {
			n++
		}
	}
	return n
}
