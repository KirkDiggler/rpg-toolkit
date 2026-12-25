// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

const (
	previewRun    = "look-before-loot"
	previewBody   = "lieutenant"
	previewCloak  = "watch-cloak"
	previewShirt  = "dnd5e:armor:chain-shirt"
	previewSword  = "dnd5e:weapons:longsword"
	previewArrows = "dnd5e:equipment:arrows-20"
)

type lootPreviewCharacters struct {
	*fakeCharacters
	bobErr error
}

func (c *lootPreviewCharacters) GetCharacter(ctx context.Context, id string) (*character.Data, error) {
	if id == "bob" && c.bobErr != nil {
		return nil, c.bobErr
	}
	return c.fakeCharacters.GetCharacter(ctx, id)
}

type lootPreviewScene struct {
	mgr        *session.Manager
	chars      *fakeCharacters
	sheetRepo  *lootPreviewCharacters
	sessions   *fakeSessions
	encounters *fakeEncounters
	acts       *actCapture
	record     *recordCapture
}

func launchLootPreview(t *testing.T) lootPreviewScene {
	t.Helper()
	raw, err := os.ReadFile("testdata/loot-preview.yaml")
	require.NoError(t, err)
	dungeon, err := loadLootSite(string(raw), session.ItemNames())
	require.NoError(t, err)
	alice := armedFighter("alice")
	alice.Inventory[0].ID = "club"
	alice.EquipmentSlots[character.SlotMainHand] = "club"
	s := lootPreviewScene{
		chars:    newFakeCharacters(alice, armedFighter("bob")),
		sessions: newFakeSessions(), encounters: newFakeEncounters(), acts: &actCapture{}, record: &recordCapture{},
	}
	s.sheetRepo = &lootPreviewCharacters{fakeCharacters: s.chars}
	s.mgr, err = session.NewManager(&session.Config{StatusesLive: true,
		Record: s.record, Acts: session.Told(s.acts), Seats: newFakeSeats(),
		CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{},
		Dice: testDice{}, TurnDriver: session.Pass{}, Sessions: s.sessions, Encounters: s.encounters, Characters: s.sheetRepo,
	})
	require.NoError(t, err)
	_, err = s.mgr.Launch(t.Context(), &session.LaunchInput{
		Session: previewRun, DungeonKey: dungeon.Key, Dungeon: &dungeon, Party: []string{"alice", "bob"},
	})
	require.NoError(t, err)
	lookAgainLive(t, s.mgr, s.sheetRepo.fakeCharacters, s.sessions, previewRun)
	return s
}

func (s lootPreviewScene) storedRun(t *testing.T) *session.SessionData {
	t.Helper()
	run, err := s.sessions.GetSession(t.Context(), previewRun)
	require.NoError(t, err)
	return run
}

func (s lootPreviewScene) storedWorld(t *testing.T) *encounter.EncounterData {
	t.Helper()
	world, err := s.encounters.GetEncounter(t.Context(), s.storedRun(t).Encounter)
	require.NoError(t, err)
	return world
}

func (s lootPreviewScene) down(t *testing.T, target string) {
	t.Helper()
	run := s.storedRun(t)
	for i := range run.NPCs {
		if run.NPCs[i].ID == target {
			run.NPCs[i].HitPoints = 0
			require.NoError(t, s.sessions.SaveSession(t.Context(), run))
			return
		}
	}
	t.Fatalf("no creature %q in the stored run", target)
}

func (s lootPreviewScene) prepareOwnedBody(t *testing.T) {
	t.Helper()
	s.down(t, "watchman")
	_, err := s.mgr.Loot(t.Context(), &session.LootInput{Session: previewRun, Member: "alice", Target: "watchman"})
	require.NoError(t, err)
	require.Len(t, heldAuthored(storedSheet(t, s.chars, "alice")), 1, "Alice already took a cloak in this site")
	s.down(t, previewBody)
}

func (s lootPreviewScene) look(t *testing.T, member, target string, reach int) *session.LootPreviewOutput {
	t.Helper()
	out, err := s.mgr.LootPreview(t.Context(), &session.LootPreviewInput{
		Session: previewRun, Member: member, Target: target, Range: reach,
	})
	require.NoError(t, err)
	return out
}

func TestLootPreviewListsBodyWithoutSavingOrTelling(t *testing.T) {
	s := launchLootPreview(t)
	s.prepareOwnedBody(t)
	// Snapshot detached values, including the stored encounter's story log.
	sheet, err := copyOf(storedSheet(t, s.chars, "alice"))
	require.NoError(t, err)
	run, world := s.storedRun(t), s.storedWorld(t)
	sheetSaves, runSaves, worldSaves := s.chars.saves, s.sessions.saves, s.encounters.saves
	acts, records := len(s.acts.acts), len(s.record.events)

	out := s.look(t, "alice", previewBody, 3)

	require.ElementsMatch(t, []session.LootPreviewItem{
		{ID: previewShirt, Name: "Chain Shirt", Count: 1},
		{ID: previewSword, Name: "Longsword", Count: 1},
		{ID: previewCloak, Name: "Watch cloak", Count: 1, Owned: true},
	}, out.Items)
	require.Equal(t, []session.LootPreviewHeld{{ID: "brass-key", Words: "Brass key"}}, out.Held)
	require.Equal(t, sheetSaves, s.chars.saves, "the read never saves a sheet")
	require.Equal(t, runSaves, s.sessions.saves, "the read never saves a run")
	require.Equal(t, worldSaves, s.encounters.saves, "even an unchanged encounter is not saved")
	after, err := copyOf(storedSheet(t, s.chars, "alice"))
	require.NoError(t, err)
	require.Equal(t, sheet, after)
	require.Equal(t, run, s.storedRun(t))
	require.Equal(t, world, s.storedWorld(t))
	require.Len(t, s.acts.acts, acts, "no act delivered to any recipient")
	require.Len(t, s.record.events, records, "no record delivered to any recipient")
}

func TestLootLeavesChosenAndOwnedItemsForTheNextLooker(t *testing.T) {
	s := launchLootPreview(t)
	s.prepareOwnedBody(t)
	before := storedSheet(t, s.chars, "alice").Inventory

	_, err := s.mgr.Loot(t.Context(), &session.LootInput{
		Session: previewRun, Member: "alice", Target: previewBody, Range: 3,
		Leave: []string{previewShirt, "not-on-this-body"},
	})
	require.NoError(t, err)
	require.ElementsMatch(t, append(before, character.InventoryItemData{Type: shared.EquipmentTypeWeapon, ID: "longsword", Quantity: 1}),
		storedSheet(t, s.chars, "alice").Inventory, "Alice gains only the sword")

	alice := s.look(t, "alice", previewBody, 3)
	require.ElementsMatch(t, []session.LootPreviewItem{
		{ID: previewShirt, Name: "Chain Shirt", Count: 1},
		{ID: previewCloak, Name: "Watch cloak", Count: 1, Owned: true},
	}, alice.Items)
	require.Empty(t, alice.Held, "the key moved whole despite the leave list")
	bob := s.look(t, "bob", previewBody, 3)
	require.ElementsMatch(t, []session.LootPreviewItem{
		{ID: previewShirt, Name: "Chain Shirt", Count: 1},
		{ID: previewCloak, Name: "Watch cloak", Count: 1},
	}, bob.Items, "ownership belongs to the current looker, not the last looter")
}

func TestLootPreviewReadsAStackAndLeaveKeepsItWhole(t *testing.T) {
	s := launchLootPreview(t)
	s.down(t, "archer")
	// The encounter only loads one grant per ID on a body. Seat two arrow
	// bundles as a counted grant in the stored roster; the preview still
	// goes through the real session and encounter loaders.
	grants := []encounter.ItemGrant{{ID: previewArrows, Name: "Arrows", Count: 2}}
	world := s.storedWorld(t)
	for i := range world.Members {
		if world.Members[i].ID == "archer" {
			world.Members[i].Equipment = grants
		}
	}
	require.NoError(t, s.encounters.SaveEncounter(t.Context(), s.storedRun(t).Encounter, world))

	t.Run("one row", func(t *testing.T) {
		out := s.look(t, "alice", "archer", 3)
		require.Equal(t, []session.LootPreviewItem{{ID: previewArrows, Name: "Arrows", Count: 2}}, out.Items)
	})
	t.Run("both bundles stay", func(t *testing.T) {
		before := storedSheet(t, s.chars, "alice").Inventory
		_, err := s.mgr.Loot(t.Context(), &session.LootInput{
			Session: previewRun, Member: "alice", Target: "archer", Range: 3, Leave: []string{previewArrows},
		})
		require.NoError(t, err)
		require.Equal(t, before, storedSheet(t, s.chars, "alice").Inventory)
		for _, member := range s.storedWorld(t).Members {
			if member.ID == "archer" {
				require.Equal(t, grants, member.Equipment)
				return
			}
		}
		t.Fatal("no archer in the stored encounter")
	})
}

func TestLootPreviewOfAPlacedItemThenTake(t *testing.T) {
	s := launchLootPreview(t)
	before := storedSheet(t, s.chars, "alice").Inventory
	out := s.look(t, "alice", lootSword, 0)
	require.Equal(t, []session.LootPreviewItem{{ID: previewSword, Name: "Longsword", Count: 1}}, out.Items)
	require.Empty(t, out.Held)

	_, err := s.mgr.Loot(t.Context(), &session.LootInput{Session: previewRun, Member: "alice", Target: lootSword})
	require.NoError(t, err)
	require.ElementsMatch(t, append(before, character.InventoryItemData{Type: shared.EquipmentTypeWeapon, ID: "longsword", Quantity: 1}),
		storedSheet(t, s.chars, "alice").Inventory)
	_, err = s.mgr.LootPreview(t.Context(), &session.LootPreviewInput{Session: previewRun, Member: "alice", Target: lootSword})
	require.ErrorIs(t, err, session.ErrAlreadyHeld, "the placement was taken")
}

func TestLootPreviewMarksAnOwnedPlacedItemAndLootStillRefusesIt(t *testing.T) {
	const placed = "cloak-on-the-floor"
	s := launchLootPreview(t)
	s.prepareOwnedBody(t)
	sheet := storedSheet(t, s.chars, "alice")
	world := s.storedWorld(t)
	owned := heldAuthored(sheet)[0]

	_, err := s.mgr.Loot(t.Context(), &session.LootInput{Session: previewRun, Member: "alice", Target: placed, Range: 3})
	require.EqualError(t, err, fmt.Sprintf("loot: item %q taken from %q: item %q is already owned", previewCloak, placed, owned.ID))
	t.Log(err)
	require.Equal(t, sheet, storedSheet(t, s.chars, "alice"))
	require.Equal(t, world, s.storedWorld(t), "the refused delivery does not remove the placement")

	out := s.look(t, "alice", placed, 3)
	require.Equal(t, []session.LootPreviewItem{{ID: previewCloak, Name: "Watch cloak", Count: 1, Owned: true}}, out.Items)
}

func TestLootPreviewRefusesWithLootSentinels(t *testing.T) {
	check := func(t *testing.T, mgr *session.Manager, run, member, target string, want error) {
		t.Helper()
		_, err := mgr.Loot(t.Context(), &session.LootInput{Session: run, Member: member, Target: target})
		require.ErrorIs(t, err, want, "Loot control")
		_, err = mgr.LootPreview(t.Context(), &session.LootPreviewInput{Session: run, Member: member, Target: target})
		require.ErrorIs(t, err, want, "preview keeps the same refusal")
	}
	t.Run("standing", func(t *testing.T) {
		s := launchLootPreview(t)
		check(t, s.mgr, previewRun, "alice", previewBody, session.ErrNotDown)
	})
	t.Run("out of reach", func(t *testing.T) {
		s := launchLootPreview(t)
		s.down(t, "archer")
		check(t, s.mgr, previewRun, "alice", "archer", session.ErrOutOfRange)
	})
	t.Run("unshown placement", func(t *testing.T) {
		mgr, _ := launchLootableSite(t)
		_, err := mgr.Join(t.Context(), &session.JoinInput{Session: "sess", Member: "bob", Position: spatial.Position{Y: 2}})
		require.NoError(t, err)
		check(t, mgr, "sess", "bob", lootSword, session.ErrNoMember)
		check(t, mgr, "sess", "bob", "no-such-placement", session.ErrNoMember)
	})
}

func TestLootPreviewAndLootShareTheRosterReadFailure(t *testing.T) {
	s := launchLootPreview(t)
	s.down(t, previewBody)
	unavailable := errors.New("Bob's sheet store is down")
	s.sheetRepo.bobErr = unavailable
	_, takeErr := s.mgr.Loot(t.Context(), &session.LootInput{Session: previewRun, Member: "alice", Target: previewBody, Range: 3})
	require.ErrorIs(t, takeErr, unavailable)
	_, lookErr := s.mgr.LootPreview(t.Context(), &session.LootPreviewInput{Session: previewRun, Member: "alice", Target: previewBody, Range: 3})
	require.ErrorIs(t, lookErr, unavailable, "both verbs surface the same host error")
}

func TestLootPreviewCreatureLookerSeesPropsButNoItems(t *testing.T) {
	s := launchLootPreview(t)
	s.down(t, previewBody)
	out := s.look(t, "watchman", previewBody, 3)
	require.Empty(t, out.Items)
	require.Equal(t, []session.LootPreviewHeld{{ID: "brass-key", Words: "Brass key"}}, out.Held)
}
