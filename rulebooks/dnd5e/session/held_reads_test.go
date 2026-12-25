// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// held_reads_test.go is WHAT A MEMBER HOLDS, READ ONE WAY. Every shared test
// helper that asks "does she hold X" asks here first: the session's own rule
// ([session.Manager.HeldForTest], over the session's game and the stored
// sheet) reads the member from its statuses, and the helper answers from the
// rows the sheet shows (CharacterState.Statuses) or, for what a row does not
// show, the statuses as saved.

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
	return status.CountRounds
}

// domainReaction is what a cleric's domain gives at creation beyond what
// any cleric holds, as the rules make it ([character.StatusesAtLevel] with
// the domain, less the same without it): its reaction, with the uses its
// Wisdom score gives. A fixture that hand-adds the feature and its pool gives
// this beside them.
func domainReaction(t testing.TB, domain classes.Subclass, wisdom int) []status.Data {
	t.Helper()
	scores := shared.AbilityScores{abilities.WIS: wisdom}
	with, err := character.StatusesAtLevel(&character.StatusesAtLevelInput{Class: classes.Cleric, Level: 1, Subclass: domain, Scores: scores})
	require.NoError(t, err)
	without, err := character.StatusesAtLevel(&character.StatusesAtLevelInput{Class: classes.Cleric, Level: 1, Scores: scores})
	require.NoError(t, err)
	return slices.DeleteFunc(with.Statuses, func(d status.Data) bool {
		return slices.ContainsFunc(without.Statuses, func(w status.Data) bool { return w.ID == d.ID })
	})
}

// compulsion is Command's order as a member holds it: whom it holds, who
// spoke the word, the word, and its turns left.
type compulsion struct {
	MemberID     string
	CasterID     string
	Word         string
	TurnEndsLeft int
}

// commandedIn is Command's compulsion among the statuses member holds: the
// first commanded status given, its word and its giver as the status was
// given them (spells.CommandWordParameter and [status.GiverHole]), its turns
// left.
func commandedIn(saved []status.Data, member string) (*compulsion, bool) {
	for _, d := range saved {
		if d.ID != refs.Conditions.Commanded().ID {
			continue
		}
		word, _ := d.With[spells.CommandWordParameter].(string)
		giver, _ := d.With[status.GiverHole].(string)
		return &compulsion{MemberID: member, CasterID: giver, Word: word, TurnEndsLeft: d.Have["turns"]}, true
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

// holdNoConditions clears every condition the run's sheets hold, players' and
// stat blocks' alike, so each is read from its statuses alone: a live test's
// ground, as launch still seats the free reactions as conditions.
// allOnStatuses strips every stored sheet of run to its statuses, as the
// flip leaves it: each character holds no condition and the free reactions as
// statuses ([toStatuses]); each monster holds no condition (a monster is
// minted holding its statuses). A ported suite calls it after its launch
// with statuses live.
func allOnStatuses(chars *fakeCharacters, sessions *fakeSessions, run string) {
	for _, sheet := range chars.byID {
		toStatuses(sheet)
	}
	for i := range sessions.byID[run].NPCs {
		sessions.byID[run].NPCs[i].Conditions = nil
	}
}

// lookAgainOnStatuses is [allOnStatuses] followed by a re-look at every
// member of run, so each sighting is of the sheets as stripped: launch
// seated the free reactions as conditions and every watcher's testimony of
// a creature was taken of them, which keeps an attack's preview on the
// conditions path until somebody looks again.
func lookAgainOnStatuses(t testing.TB, mgr *session.Manager, chars *fakeCharacters, sessions *fakeSessions, run string) {
	t.Helper()
	allOnStatuses(chars, sessions, run)
	world, err := mgr.LoadWorldForTest(context.Background(), run)
	require.NoError(t, err, "the run's world loads")
	members := make([]string, 0)
	for _, member := range world.ToData().Members {
		members = append(members, string(member.ID))
	}
	slices.Sort(members)
	_, err = mgr.Recheck(context.Background(), &session.RecheckInput{Session: run, Members: members})
	require.NoError(t, err, "a re-look at everyone after the sheets are stripped")
}

// lookAgainLive is [lookAgainOnStatuses] with its precondition asserted:
// every seated member with a sheet is then read from their statuses, so a
// test made live cannot pass on the conditions path by accident.
func lookAgainLive(t testing.TB, mgr *session.Manager, chars *fakeCharacters, sessions *fakeSessions, run string) {
	t.Helper()
	lookAgainOnStatuses(t, mgr, chars, sessions, run)
	world, err := mgr.LoadWorldForTest(context.Background(), run)
	require.NoError(t, err, "the run's world loads")
	for _, member := range world.ToData().Members {
		if _, sheet := chars.byID[string(member.ID)]; sheet {
			heldOf(t, mgr, run, string(member.ID)) // fails unless read from statuses
		}
	}
}

func holdNoConditions(chars *fakeCharacters, sessions *fakeSessions, run string) {
	for _, sheet := range chars.byID {
		sheet.Conditions = nil
	}
	for i := range sessions.byID[run].NPCs {
		sessions.byID[run].NPCs[i].Conditions = nil
	}
}

// withSaveDC gives each of statuses the number "save_dc" ([status.NumberSaveDC])
// as dc. A status that asks a save at its holder's spell save DC (Wrath of the
// Storm) reads it from the holder's sheet only where the sheet casts; a
// fixture that hands a cleric's status to a sheet that does not cast gives the
// DC the legacy path worked out for that sheet, as the given number wins
// ([status.FillFor]).
func withSaveDC(statuses []status.Data, dc int) []status.Data {
	for i := range statuses {
		if statuses[i].With == nil {
			statuses[i].With = map[string]any{}
		}
		statuses[i].With[status.NumberSaveDC] = dc
	}
	return statuses
}

// onStatusesBeforeLaunch strips each fixture sheet to its statuses before a
// launch (no condition, the free reactions as statuses), so the launch and
// everything after it read the sheets from their statuses with no re-look.
// A test that counts what its launch saves uses it in place of a look after
// the launch, which would save again.
func onStatusesBeforeLaunch(chars *fakeCharacters) {
	for id, sheet := range chars.byID {
		sheet.Conditions = nil
		chars.byID[id] = withFreeStatuses(sheet)
	}
}

// requireReadOnStatuses is lookAgainLive's precondition alone: every seated
// member with a sheet is read from their statuses. It saves nothing.
func requireReadOnStatuses(t testing.TB, mgr *session.Manager, chars *fakeCharacters, run string) {
	t.Helper()
	world, err := mgr.LoadWorldForTest(context.Background(), run)
	require.NoError(t, err, "the run's world loads")
	for _, member := range world.ToData().Members {
		if _, sheet := chars.byID[string(member.ID)]; sheet {
			heldOf(t, mgr, run, string(member.ID)) // fails unless read from statuses
		}
	}
}

// rulebookStatus is the rulebook's status of id ([status.Rulebook]): the
// title and detail a row or a description names it by.
func rulebookStatus(t testing.TB, id string) status.Status {
	t.Helper()
	for _, st := range status.Rulebook() {
		if st.Name == id {
			return st
		}
	}
	t.Fatalf("the rulebook has no status %q", id)
	return status.Status{}
}
