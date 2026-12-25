// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"encoding/json"
	"os"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// findingNoGiverReader: session may parse no status (the lead's ruling), so
// it cannot see the giver a party member's linked copy names until the root
// exports a reader beside status.ReachOf.
const findingNoGiverReader = "root finding: no reader names a linked copy's giver (beside status.ReachOf)"

// TestALaunchedMemberCarryingACopyFromOutsideTheRunIsRefused: Launch places
// nothing, so it makes no reach; a party member can only arrive holding a
// linked copy whose giver is outside the run if a departure failed to settle
// it, which is a broken invariant. Alice arrives blessed by zed, who is not
// in the party and still concentrating on that Bless. The launch is refused
// by name before resolution is asked, and nothing is written: neither
// alice's copy nor zed's concentration changes.
//
// Today the first-admission long rest takes alice's copy off and leaves zed
// concentrating on a Bless that reaches no one, told to nobody: this test
// fails on findingNoGiverReader until the root's reader lets session refuse.
func TestALaunchedMemberCarryingACopyFromOutsideTheRunIsRefused(t *testing.T) {
	alice := fighter("alice", 40)
	blessed := session.GivenStatusesForTest(classes.StatusRef{ID: refs.Conditions.Blessed().ID,
		With: map[string]any{status.GiverHole: "zed"}})[0]
	blessed.Link = "bless-1"
	alice.Statuses = append(alice.Statuses, blessed)
	zed := fighter("zed", 40)
	zed.Statuses = append(zed.Statuses,
		status.Data{ID: status.ConcentratingID, Link: "bless-1", With: map[string]any{
			status.LinkHole: "bless-1", "ability": "con",
			status.ConcentratingSpellRef: refs.Spells.Bless().String(), status.ConcentratingSpellName: "Bless",
		}},
		status.Data{ID: status.SpellLastingID, Link: "bless-1", With: map[string]any{status.LinkHole: "bless-1", "turn_ends": 10}},
	)
	chars := newFakeCharacters(alice, zed)
	before, err := json.Marshal(map[string]any{"alice": chars.byID["alice"].Statuses, "zed": chars.byID["zed"].Statuses})
	require.NoError(t, err)
	mgr, err := session.NewManager(&session.Config{
		Record: session.DiscardRecord{}, Acts: session.Told(&actCapture{}), Seats: newFakeSeats(),
		CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{}, Dice: &queueDice{},
		TurnDriver: session.Pass{}, Sessions: newFakeSessions(), Encounters: newFakeEncounters(), Characters: chars,
	})
	require.NoError(t, err)
	raw, err := os.ReadFile(statusGivenSitePath)
	require.NoError(t, err)
	compiled, err := dungeonspec.Load(raw)
	require.NoError(t, err)

	_, err = mgr.Launch(context.Background(), &session.LaunchInput{
		Session: "sess", DungeonKey: "given-site", Dungeon: &compiled, Party: []string{"alice"},
	})

	require.ErrorIs(t, err, session.ErrInvalidSession, findingNoGiverReader)
	require.Contains(t, err.Error(), `"zed"`, "the giver outside the run is named")
	after, err := json.Marshal(map[string]any{"alice": chars.byID["alice"].Statuses, "zed": chars.byID["zed"].Statuses})
	require.NoError(t, err)
	require.JSONEq(t, string(before), string(after), "nothing is written")
}
