// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/ammunition"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/armor"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/currency"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/items"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/npcs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/packs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tools"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/weapons"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

const (
	lootSiteKey = "loot-lands-on-the-sheet"
	lootDoor    = lootSiteKey + "/store-door"
	lootSword   = "sword-on-the-floor"
	lootQuiver  = "quiver-on-the-floor"
)

func lootSiteSource(t *testing.T) string {
	t.Helper()
	raw, err := os.ReadFile("testdata/loot-lands-on-the-sheet.yaml")
	require.NoError(t, err)
	return string(raw)
}

func loadLootSite(source string, names dungeonspec.ItemNames) (dungeonspec.Compiled, error) {
	return dungeonspec.LoadWith(&dungeonspec.LoadInput{Raw: []byte(source), ItemNames: names})
}

type lootSiteRun struct {
	mgr   *session.Manager
	chars *fakeCharacters
	dice  *drawDice
	live  *actCapture
}

func newLootSiteRun(t *testing.T, withTools bool) lootSiteRun {
	t.Helper()
	dungeon, err := loadLootSite(lootSiteSource(t), session.ItemNames())
	require.NoError(t, err)
	alice := armedFighter("alice")
	alice.Inventory, alice.EquipmentSlots = nil, nil // everything tested is acquired in play except the lock tool
	if withTools {
		alice.Inventory = []character.InventoryItemData{{Type: shared.EquipmentTypeTool, ID: "thieves-tools", Quantity: 1}}
	}
	run := lootSiteRun{chars: newFakeCharacters(alice), dice: &drawDice{}, live: &actCapture{}}
	sessions := newFakeSessions()
	run.mgr, err = newTestManager(&session.Config{Record: session.DiscardRecord{}, Acts: session.Told(run.live), Seats: newFakeSeats(),
		CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{},
		Dice: run.dice, TurnDriver: session.Pass{}, Sessions: sessions,
		Encounters: newFakeEncounters(), Characters: run.chars,
	})
	require.NoError(t, err)
	_, err = hostLaunch(run.mgr, context.Background(), &session.LaunchInput{
		Session: "sess", DungeonKey: lootSiteKey, Dungeon: &dungeon, Party: []string{"alice"},
	})
	require.NoError(t, err)
	lookAgainLive(t, run.mgr, run.chars, sessions, "sess")
	return run
}

func (r lootSiteRun) loot(target string) (*session.LootOutput, error) {
	return r.mgr.Loot(context.Background(), &session.LootInput{Session: "sess", Member: "alice", Target: target})
}

func (r lootSiteRun) unlock() (*session.UnlockOutput, error) {
	return r.mgr.Unlock(context.Background(), &session.UnlockInput{Session: "sess", Member: "alice", Door: lootDoor})
}

func (r lootSiteRun) floor(t *testing.T) []string {
	t.Helper()
	ctx := context.Background()
	atlas, err := r.mgr.Atlas(ctx, &session.AtlasInput{Session: "sess", Member: "alice"})
	require.NoError(t, err)
	view, err := r.mgr.View(ctx, &session.ViewInput{Session: "sess", Member: "alice"})
	require.NoError(t, err)
	var ids []string
	for _, prop := range atlas.Placed {
		ids = append(ids, prop.ID)
	}
	for _, prop := range view.Props {
		if !prop.ObservedEmpty && prop.Placed != nil {
			ids = append(ids, prop.Placed.ID)
		}
	}
	return ids
}

func TestLootPlacedLongswordLandsOnTheSheet(t *testing.T) {
	run := newLootSiteRun(t, false)
	require.Contains(t, run.floor(t), lootSword)

	_, err := run.loot(lootSword)
	require.NoError(t, err)
	require.NotContains(t, run.floor(t), lootSword)
	require.Equal(t, []character.InventoryItemData{{Type: shared.EquipmentTypeWeapon, ID: "longsword", Quantity: 1}},
		run.chars.byID["alice"].Inventory)
}

func TestPlacedLootActNamesThePlacementToLooterAndWitness(t *testing.T) {
	run := newLootSiteRun(t, false)
	ctx := context.Background()
	require.NoError(t, run.chars.SaveCharacter(ctx, armedFighter("bob")))
	_, err := run.mgr.Join(ctx, &session.JoinInput{Session: "sess", Member: "bob", Position: spatial.Position{Y: -1}})
	require.NoError(t, err)

	_, err = run.loot(lootSword)
	require.NoError(t, err)

	want := session.LootAct{
		By:   session.Party{Kind: session.PartyMember, ID: "alice"},
		From: session.Party{Kind: session.PartyProp, ID: lootSword},
	}
	for _, recipient := range []string{"alice", "bob"} {
		t.Run(recipient, func(t *testing.T) {
			loot, _ := lootedBy(run.live.of(recipient))
			require.NotNil(t, loot, "receives the loot act live")
			require.Equal(t, want, *loot)
		})
	}
}

func TestLootPlacedQuiverLandsTwoOnTheSheet(t *testing.T) {
	run := newLootSiteRun(t, false)
	_, err := run.loot(lootQuiver)
	require.NoError(t, err)
	require.Equal(t, []character.InventoryItemData{{Type: shared.EquipmentTypeAmmunition, ID: "arrows-20", Quantity: 2}},
		run.chars.byID["alice"].Inventory)
}

func TestTradeSellsTheLootedLongsword(t *testing.T) {
	run := newLootSiteRun(t, false)
	ctx := context.Background()
	vendor, err := npcs.NewMerchant(nil) // same placed merchant as TradeTestSuite
	require.NoError(t, err)
	_, err = run.mgr.PlaceNPC(ctx, &session.PlaceNPCInput{
		Session: "sess", Member: "vendor", Position: spatial.Position{Y: -1}, NPC: vendor.NPC().ToData(),
	})
	require.NoError(t, err)
	before := run.chars.byID["alice"].Wallet.Copper
	_, err = run.loot(lootSword)
	require.NoError(t, err)
	_, err = run.mgr.Trade(ctx, &session.TradeInput{
		Session: "sess", Actor: "alice", Target: "vendor",
		Give: session.TradeOffer{Items: []session.TradeItem{
			{Type: shared.EquipmentTypeWeapon, ID: "longsword", Quantity: 1},
		}},
		Receive: session.TradeOffer{Currency: currency.FromGold(15)},
	})
	require.NoError(t, err)
	require.Greater(t, run.chars.byID["alice"].Wallet.Copper, before)
	require.Empty(t, run.chars.byID["alice"].Inventory)
}

func TestLootSiteDoorOpensForTheFullToolRef(t *testing.T) {
	run := newLootSiteRun(t, true)
	out, err := run.unlock()
	require.NoError(t, err)
	require.Equal(t, "open", out.Door.State)
	require.Equal(t, "dnd5e:tools:thieves-tools", out.Applied.Tool)
}

func TestLootSiteDoorRefusesWithoutTheNamedTool(t *testing.T) {
	run := newLootSiteRun(t, false)
	out, err := run.unlock()
	require.ErrorIs(t, err, session.ErrLockNeedsTool)
	require.ErrorContains(t, err, `picking the lock on "`+lootDoor+`" needs Thieves' Tools`)
	require.Nil(t, out)
	require.Zero(t, run.dice.count())
}

func TestLootUnknownTargetKeepsTheNoMemberRefusal(t *testing.T) {
	// No item catalogue or placed-thing delivery is needed to characterize this refusal.
	s := newToolScene(t, false, "")
	out, err := s.mgr.Loot(context.Background(), &session.LootInput{Session: "sess", Member: "alice", Target: "no-such-target"})
	require.ErrorIs(t, err, session.ErrNoMember)
	require.EqualError(t, err, "loot: no such member")
	require.Nil(t, out)
}

func TestItemNamesCoversTheEquipmentCatalogue(t *testing.T) {
	names := session.ItemNames()
	require.Equal(t, "Longsword", names["dnd5e:weapons:longsword"])
	require.NotEmpty(t, names["dnd5e:equipment:hempen-rope"])
	require.NotEmpty(t, names["dnd5e:equipment:arrows-20"])
	require.Equal(t, "Thieves' Tools", names["dnd5e:tools:thieves-tools"])
	require.Equal(t, "Thieves' Tools", names["dnd5e:equipment:thieves-tools"])
	require.NotContains(t, names, "dnd5e:weapons:thieves-tools")
	for key := range names {
		_, err := core.ParseString(key)
		require.NoError(t, err, key)
	}
	for id, row := range weapons.All {
		require.Equal(t, row.Name, names["dnd5e:weapons:"+id], id)
	}
	for id, row := range armor.All {
		require.Equal(t, row.Name, names["dnd5e:armor:"+id], id)
	}
	for id, row := range tools.All {
		require.Equal(t, row.Name, names["dnd5e:tools:"+id], id)
		require.Equal(t, row.Name, names["dnd5e:equipment:"+id], id)
	}
	for id, row := range packs.All {
		require.Equal(t, row.Name, names["dnd5e:equipment:"+id], id)
	}
	for id, row := range items.All {
		require.Equal(t, row.Name, names["dnd5e:equipment:"+id], id)
	}
	for id, row := range ammunition.StandardAmmunition {
		require.Equal(t, row.EquipmentName(), names["dnd5e:equipment:"+id], id)
	}
}

func TestToolNamesUsesOnlyFullToolRefs(t *testing.T) {
	names := session.ToolNames()
	require.Len(t, names, len(tools.All))
	for id, row := range tools.All {
		require.Equal(t, row.Name, names["dnd5e:tools:"+id], id)
	}
}

func TestLootSiteLoadRefusesAnUnknownRulebookRef(t *testing.T) {
	source := lootSiteSource(t)
	_, err := loadLootSite(source, session.ItemNames())
	require.NoError(t, err)

	unknown := strings.Replace(source, "dnd5e:weapons:longsword", "dnd5e:weapons:nosuch", 1)
	_, err = loadLootSite(unknown, session.ItemNames())
	var refusal *dungeonspec.ValidationError
	require.ErrorAs(t, err, &refusal)
	require.ErrorContains(t, err, "dnd5e:weapons:nosuch")
}

func TestCheckContentChecksARefRatherThanAnAuthoredBlock(t *testing.T) {
	source := lootSiteSource(t)
	// Hand in names independently of the session catalogue to exercise CheckContent,
	// including when a host's supplied names claim a nonexistent ref is valid.
	names := dungeonspec.ItemNames{
		"dnd5e:weapons:longsword": "Longsword", "dnd5e:equipment:arrows-20": "Arrows", "dnd5e:weapons:nosuch": "Unknown",
	}
	compiled, err := loadLootSite(source, names)
	require.NoError(t, err)
	checked, err := session.CheckContent(&session.CheckContentInput{Dungeon: &compiled, World: worldWordsOf(&compiled)})
	require.NoError(t, err)
	require.Empty(t, checked.Items, "rulebook grants do not carry authored blocks")

	compiled, err = loadLootSite(strings.Replace(source, "dnd5e:weapons:longsword", "dnd5e:weapons:nosuch", 1), names)
	require.NoError(t, err)
	checked, err = session.CheckContent(&session.CheckContentInput{Dungeon: &compiled, World: worldWordsOf(&compiled)})
	require.NoError(t, err)
	require.Len(t, checked.Items, 1)
	require.Equal(t, "dnd5e:weapons:nosuch", checked.Items[0].ItemID)
	require.Contains(t, checked.Items[0].Message, "dnd5e:weapons:nosuch")
}
