// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

// condition_reads_test.go is THE SESSION FILLS WHAT THE `status` WORD READS OF
// A RULEBOOK CONDITION (rpg-project#1654, ruling 37): READING IS NOT TELLING.
// The sheet seam fills [encounter.SheetFacts.HeldConditions], which a guard's
// `status:<id>` and a row's `status` condition read (proved on the encounter
// side with this field); the statuses a member is told it holds
// ([encounter.SheetFacts.Statuses]) stay the site's alone.

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
)

func (s *disScene) factsOf(member string) encounter.SheetFacts {
	s.t.Helper()
	facts, err := session.SheetFactsForTest(context.Background(), s.mgr, s.run, member)
	require.NoError(s.t, err)

	return facts
}

// A CREATURE BLESSED BY ANOTHER MEMBER READS BLESSED: the sheet carries the
// condition kept up by the cleric's concentration; it is read, not told.
func TestACreatureBlessedByAnotherMemberReadsBlessed(t *testing.T) {
	s := newDisScene(t, session.Pass{})
	require.NotContains(t, s.factsOf("alice").HeldConditions, "blessed", "positive first: unblessed, she does not read it")

	blessed, carol := blessedSheets(t, "alice")
	s.chars.byID["alice"], s.chars.byID["carol"] = blessed, carol
	facts := s.factsOf("alice")
	require.Contains(t, facts.HeldConditions, "blessed", "blessed, she reads it")
	require.Empty(t, facts.Statuses, "but she is not TOLD it as a site status")
	require.NotContains(t, s.factsOf("bob").HeldConditions, "blessed", "bob beside her is not blessed")

	// The blessing ends (the stored sheet is the unblessed one again: a rest
	// through the Rest door needs the cleric in the run, which this small
	// scene does not seat). The read follows the sheet, never a memory.
	s.chars.byID["alice"] = talkingFighter("alice")
	require.NotContains(t, s.factsOf("alice").HeldConditions, "blessed", "once it ends, she reads it no more")
}

// A CONDITION EVERYONE CARRIES IS READ AS HELD, once: opportunity_attack is
// the free reaction every combatant has, a rulebook condition like any.
func TestAnEverydayConditionIsReadOnceAndNotTold(t *testing.T) {
	s := newDisScene(t, session.Pass{})
	facts := s.factsOf("alice")
	count := 0
	for _, id := range facts.HeldConditions {
		if id == "opportunity_attack" {
			count++
		}
	}
	require.Equal(t, 1, count, "held once: %v", facts.HeldConditions)
	require.Empty(t, facts.Statuses, "the told list is the site's alone")
}

// A SITE STATUS IS STILL TOLD AND READ BY ITS SITE ID, never as the carrier.
func TestASiteStatusIsStillToldByItsSiteIdBesideTheConditions(t *testing.T) {
	s := newDisScene(t, session.Pass{})
	s.say("alice", "curse-me")
	facts := s.factsOf("alice")
	require.Equal(t, []string{"cursed"}, facts.Statuses)
	require.NotContains(t, facts.HeldConditions, "linked-effects")
	require.NotContains(t, facts.HeldConditions, "cursed")
}

// THE NAMES A HOST PASSES are a read of the registry, and move nothing for a
// site that reads none.
func TestTheNamesAHostPassesMoveNothingForASiteThatReadsNone(t *testing.T) {
	names := session.ConditionNames()
	require.Equal(t, "Blessed", names["blessed"])
	require.NotContains(t, names, "linked-effects")

	raw, err := os.ReadFile(disadvantageSitePath)
	require.NoError(t, err)
	with, err := dungeonspec.LoadWith(&dungeonspec.LoadInput{Raw: raw, Conditions: names})
	require.NoError(t, err)
	without, err := dungeonspec.Load(raw)
	require.NoError(t, err)
	a, err := with.ContentHash()
	require.NoError(t, err)
	b, err := without.ContentHash()
	require.NoError(t, err)
	require.Equal(t, b, a, "the names change nothing for a site that reads none")
}

// A SITE STATUS MAY NOT TAKE A CONDITION'S ID, AT THE SESSION'S OWN CHECK, so
// that a load which was handed no names cannot let `status:blessed` read true
// for either: the content check, which every launch asks, refuses a status a
// line gives whose id is one the rules read. (Positive first: the unchanged
// site passes; and the same site loaded WITH no names compiles, which is why the
// check lives here and not only in the loader.)
func TestASiteStatusWithAConditionsIdIsRefusedAtTheSessionsContentCheck(t *testing.T) {
	raw, err := os.ReadFile(disadvantageSitePath)
	require.NoError(t, err)
	site := string(raw)
	compiled, err := dungeonspec.Load(raw)
	require.NoError(t, err)
	ok, err := session.CheckContent(&session.CheckContentInput{Dungeon: &compiled})
	require.NoError(t, err)
	require.Empty(t, ok.Refusals, "positive first: the site's own ids pass")

	for _, change := range [][2]string{
		{"  steady:\n    name: Steady\n", "  blessed:\n    name: Blessed (placeholder)\n"},
		{"apply_status: { status: steady, to: speaker }", "apply_status: { status: blessed, to: speaker }"},
	} {
		require.Contains(t, site, change[0])
		site = strings.Replace(site, change[0], change[1], 1)
	}
	clash, err := dungeonspec.Load([]byte(site))
	require.NoError(t, err, "a load handed no names compiles it")
	out, err := session.CheckContent(&session.CheckContentInput{Dungeon: &clash})
	require.NoError(t, err)
	require.Equal(t, []session.StatusRefusal{{
		StatusID: "blessed", Path: "statuses.blessed",
		Message: "`blessed` is a condition of the rules; a site's own status needs another id",
	}}, out.Refusals)
}

// THE MONSTER READ, through the same path: a creature of the site holds what
// the rulebook gives every combatant, and a site status given to it, and reads
// both. (Mutant, run: monsterHeldReads leaving HeldConditions unfilled fails
// this.)
func TestAMonstersConditionsAreReadToo(t *testing.T) {
	s := newDisScene(t, session.Pass{})
	facts := s.factsOf("guard-1")
	require.Contains(t, facts.HeldConditions, "opportunity_attack", "a monster holds the free reaction every combatant has: %v", facts.HeldConditions)
	require.Empty(t, facts.Statuses, "and is told no site status")
}
