// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"encoding/json"
	"maps"
	"os"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
)

// content_no_world_yet_test.go is A SITE THAT BELONGS TO NO WORLD YET
// (rpg-project#1932: custom statuses are a world's own data, and nothing
// ships in the server). A shipped site is loaded at the server's boot, when
// no world is known; it names world statuses by id. The host says so
// (CheckContentInput.NoWorldYet): every check runs except world-list
// membership and what needs a world status's words, and Launch still judges
// the site against the world it is launched in.

// castleStatuses are the five world statuses the castle names.
var castleStatuses = slices.Sorted(maps.Keys(castleWorld))

// checkCastle is the content check of the castle as the input says.
func checkCastle(t *testing.T, in session.CheckContentInput) *session.CheckContentOutput {
	t.Helper()
	compiled, err := dungeonspec.Load(castleSource(t))
	require.NoError(t, err)
	in.Dungeon = &compiled
	out, err := session.CheckContent(&in)
	require.NoError(t, err)
	return out
}

// Catches a shipped site that cannot load at boot: the castle, naming five
// world statuses, checks clean when the host says no world is known yet.
func TestASiteOfNoWorldYetChecksClean(t *testing.T) {
	require.Equal(t, &session.CheckContentOutput{}, checkCastle(t, session.CheckContentInput{NoWorldYet: true}))
}

// Catches the skip widening to a world that is known: the same castle,
// checked in an empty world or with nothing said (a nil World), is refused
// naming each of its five statuses. Failing closed is the default.
func TestASiteCheckedInAWorldLackingItsStatusesIsRefusedNamingEach(t *testing.T) {
	for name, world := range map[string]map[string]json.RawMessage{"an empty world": {}, "nothing said": nil} {
		t.Run(name, func(t *testing.T) {
			out := checkCastle(t, session.CheckContentInput{World: world})
			var refused []string
			for _, r := range out.Refusals {
				refused = append(refused, r.StatusID)
				require.Contains(t, r.Message, "there is no status", r.StatusID)
			}
			slices.Sort(refused)
			require.Equal(t, castleStatuses, slices.Compact(refused), "each id, at its first path")
		})
	}
}

// Catches a world and "no world yet" said at once: a refusal, never a skip.
func TestNoWorldYetWithAWorldIsRefused(t *testing.T) {
	compiled, err := dungeonspec.Load(castleSource(t))
	require.NoError(t, err)
	_, err = session.CheckContent(&session.CheckContentInput{Dungeon: &compiled, World: castleWorld, NoWorldYet: true})
	require.ErrorIs(t, err, session.ErrInvalidWorld)
}

// Catches the skip hiding a real defect: with no world known, a custom item
// the rules refuse is still refused (its `lets` name no use the rules have),
// beside a line naming a world status that is left to launch; and a giving
// whose `place` is no region of the site is refused by the site's compiler.
func TestASiteOfNoWorldYetKeepsItsRealDefects(t *testing.T) {
	raw, err := os.ReadFile(givenSitePath)
	require.NoError(t, err)
	bad := replaceOnce(t, raw, "      - use: second wind\n", "      - use: second wnd\n")
	bad = replaceOnce(t, bad, "              - { item: brass-key, to: speaker }\n      # A row gives coins",
		"              - { item: brass-key, to: speaker }\n              - { item: lieutenants-cloak, to: speaker }\n"+
			"          - say: And a prayer.\n            apply_status: { status: prayed, to: speaker }\n      # A row gives coins")
	compiled, err := dungeonspec.Load(bad)
	require.NoError(t, err)
	out, err := session.CheckContent(&session.CheckContentInput{Dungeon: &compiled, NoWorldYet: true})
	require.NoError(t, err)
	require.Empty(t, out.Refusals, "the world status is left to launch")
	closed, err := session.CheckContent(&session.CheckContentInput{Dungeon: &compiled})
	require.NoError(t, err)
	require.True(t, slices.ContainsFunc(closed.Refusals, func(r session.StatusRefusal) bool { return r.StatusID == "prayed" }),
		"positive first: with nothing said, the world status is refused")
	require.Len(t, out.Items, 1, "the bad item is refused")
	require.Equal(t, "lieutenants-cloak", out.Items[0].ItemID)

	misspelt := replaceOnce(t, castleSource(t), "status: marched-to-the-cells, to: party_in_sight, place: region-cells",
		"status: marched-to-the-cells, to: party_in_sight, place: region-cels")
	_, err = dungeonspec.Load(misspelt)
	require.ErrorContains(t, err, "region-cels", "the site's compiler refuses a place that is no region")
}

// Catches Launch taking "no world yet" for leave: the castle launched in a
// world lacking its march is refused, naming it (ErrNotOnWorldList).
func TestASiteOfNoWorldYetIsJudgedAtLaunch(t *testing.T) {
	compiled, err := dungeonspec.Load(castleSource(t))
	require.NoError(t, err)
	world := maps.Clone(castleWorld)
	delete(world, "marched-to-the-cells")
	c := &freeRoamCastle{live: &actCapture{}, characters: newFakeCharacters(armedFighter("alice")), encounters: newFakeEncounters(),
		dice: &castleDice{d20s: []int{18}}, sessions: newFakeSessions(), seats: newFakeSeats()}
	_, err = hostLaunch(c.manager(t), context.Background(), &session.LaunchInput{
		Session: "sess", Dungeon: withWorld(&compiled, world), Party: []string{"alice"},
	})
	require.ErrorIs(t, err, session.ErrNotOnWorldList)
	require.ErrorContains(t, err, `status "marched-to-the-cells"`)
}
