// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

// condition_reads_test.go is THE SESSION FILLS WHAT THE `status` WORD READS OF
// A RULEBOOK CONDITION (rpg-project#1654, ruling 37): READING IS NOT TELLING.
// The sheet seam fills [encounter.SheetFacts.HeldStatuses], which a guard's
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
	require.NotContains(t, s.factsOf("alice").HeldStatuses, "blessed", "positive first: unblessed, she does not read it")

	blessed, carol := blessedSheets(t, "alice")
	s.chars.byID["alice"], s.chars.byID["carol"] = blessed, carol
	facts := s.factsOf("alice")
	require.Contains(t, facts.HeldStatuses, "blessed", "blessed, she reads it")
	require.Empty(t, facts.Statuses, "but she is not TOLD it as a site status")
	require.NotContains(t, s.factsOf("bob").HeldStatuses, "blessed", "bob beside her is not blessed")

	// The blessing ends (the stored sheet is the unblessed one again: a rest
	// through the Rest door needs the cleric in the run, which this small
	// scene does not seat). The read follows the sheet, never a memory.
	s.chars.byID["alice"] = talkingFighter("alice")
	require.NotContains(t, s.factsOf("alice").HeldStatuses, "blessed", "once it ends, she reads it no more")
}

// A CONDITION EVERYONE CARRIES IS READ AS HELD, once: opportunity_attack is
// the free reaction every combatant has, a rulebook condition like any.
func TestAnEverydayConditionIsReadOnceAndNotTold(t *testing.T) {
	s := newDisScene(t, session.Pass{})
	facts := s.factsOf("alice")
	count := 0
	for _, id := range facts.HeldStatuses {
		if id == "opportunity_attack" {
			count++
		}
	}
	require.Equal(t, 1, count, "held once: %v", facts.HeldStatuses)
	require.Empty(t, facts.Statuses, "the told list is the site's alone")
}

// A SITE STATUS IS STILL TOLD AND READ BY ITS SITE ID, never as the carrier.
func TestASiteStatusIsStillToldByItsSiteIdBesideTheConditions(t *testing.T) {
	s := newDisScene(t, session.Pass{})
	s.say("alice", "curse-me")
	facts := s.factsOf("alice")
	require.Equal(t, []string{"cursed"}, facts.Statuses)
	require.NotContains(t, facts.HeldStatuses, "linked-effects")
	require.NotContains(t, facts.HeldStatuses, "cursed")
}

// THE NAMES A HOST PASSES are a read of the registry: each rulebook status
// by the name players see, and no inner carrier.
func TestTheNamesAHostPassesAreTheRulebooks(t *testing.T) {
	names := session.RulebookStatusNames()
	require.Equal(t, "Blessed", names["blessed"])
	require.NotContains(t, names, "linked-effects")
}

// A SITE NAMING A RULEBOOK STATUS names the rules' own: a site writes no
// status words (rpg-project#1932), so there is no site status to clash with
// a rulebook id. The content check refuses a site naming a status neither
// the rulebook nor the world's list has, at the first path it names it, and
// passes the same site naming the rulebook's `blessed` there instead.
func TestASiteNamingARulebookStatusNamesTheRules(t *testing.T) {
	raw, err := os.ReadFile(disadvantageSitePath)
	require.NoError(t, err)
	site := string(raw)
	compiled, err := dungeonspec.Load(raw)
	require.NoError(t, err)
	// The site's world with steady taken off its list.
	world := worldFile(disadvantageSitePath)
	require.Contains(t, world, "steady", "positive first: the site's world lists steady")
	delete(world, "steady")
	unlisted, err := session.CheckContent(&session.CheckContentInput{Dungeon: &compiled, World: world})
	require.NoError(t, err)
	require.Len(t, unlisted.Refusals, 1, "steady is on no list")
	require.Equal(t, "steady", unlisted.Refusals[0].StatusID)
	require.Equal(t, "there is no status \"steady\" in the rulebook or the world's list; the host writes its words there before the site can launch",
		unlisted.Refusals[0].Message)

	change := [2]string{"apply_status: { status: steady, to: speaker }", "apply_status: { status: blessed, to: speaker }"}
	require.Contains(t, site, change[0])
	site = strings.Replace(site, change[0], change[1], 1)
	rules, err := dungeonspec.Load([]byte(site))
	require.NoError(t, err)
	out, err := session.CheckContent(&session.CheckContentInput{Dungeon: &rules, World: world})
	require.NoError(t, err)
	require.Empty(t, out.Refusals, "blessed is the rulebook's")
}

// THE MONSTER READ, through the same path: a creature of the site holds what
// the rulebook gives every combatant, and a site status given to it, and reads
// both. (Mutant, run: monsterHeldReads leaving HeldStatuses unfilled fails
// this.)
func TestAMonstersConditionsAreReadToo(t *testing.T) {
	s := newDisScene(t, session.Pass{})
	facts := s.factsOf("guard-1")
	require.Contains(t, facts.HeldStatuses, "opportunity_attack", "a monster holds the free reaction every combatant has: %v", facts.HeldStatuses)
	require.Empty(t, facts.Statuses, "and is told no site status")
}
