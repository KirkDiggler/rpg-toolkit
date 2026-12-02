// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

// one_inventory_test.go is rpg-project#1448's rule at the session: a
// character's sheet has ONE inventory list, a looted authored thing is a row
// of it stamped with where it was copied from, and the doors that move
// rulebook rows leave an authored row alone.

import (
	"context"
	"encoding/json"
	"regexp"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/currency"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/magicitems"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/packs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/weapons"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// 1. A looted authored item is ONE row of the one list, with its copy, and the
// stamp names the site, the item and the site's version the run launched from.
func TestALootedItemIsOneStampedRowOfTheOneInventory(t *testing.T) {
	s := newCloakScene(t, cloakSite(t), "alice")

	_, err := s.loot("alice")
	require.NoError(t, err)

	saved := s.stored("alice")
	require.Len(t, saved.Inventory, 2, "her longsword row and the cloak, on the one list")
	require.Nil(t, saved.Inventory[0].Authored, "the longsword is a rulebook row")
	require.Len(t, heldAuthored(saved), 1, "one authored row")
	row := saved.Inventory[1]
	require.NotNil(t, row.Authored, "an authored row")
	require.Empty(t, row.Type, "no rulebook type")
	require.Zero(t, row.Quantity, "no count: its own counts are in the copy")
	require.Equal(t, "Lieutenant's cloak", row.Authored.Description.Name)

	enc, err := s.mgr.LoadWorldForTest(context.Background(), "sess")
	require.NoError(t, err)
	version := string(enc.Site().Hash())
	require.Regexp(t, regexp.MustCompile(`^[0-9a-f]{64}$`), version, "the version is the site's content hash")
	require.Equal(t, magicitems.Stamp{Site: "cloak-site", Item: "lieutenants-cloak", Version: version}, row.Authored.From,
		"the site the run was launched under, the author's item id, and the site's content hash")
	require.Equal(t, magicitems.FormatCurrent, row.Authored.Format)

	raw, err := json.Marshal(saved)
	require.NoError(t, err)
	var shape map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(raw, &shape))
	require.Contains(t, shape, "inventory")
	require.NotContains(t, shape, "items", "a saved sheet has one list")
	pretty, err := json.MarshalIndent(json.RawMessage(shape["inventory"]), "", "  ")
	require.NoError(t, err)
	t.Logf("saved inventory:\n%s", pretty)
}

// 2. The looter holds the item by the stamp, and only for the site it came from.
func TestTheLooterHoldsTheItemOnlyForTheSiteItCameFrom(t *testing.T) {
	s := newCloakScene(t, cloakSite(t), "alice")
	_, err := s.loot("alice")
	require.NoError(t, err)

	sheet, err := character.Load(context.Background(), s.stored("alice"))
	require.NoError(t, err)
	holds := func(site, item string) bool {
		out, err := sheet.HoldsAuthoredItem(&character.HoldsAuthoredItemInput{Site: site, Item: item})
		require.NoError(t, err)
		return out.Holds
	}

	require.True(t, holds("cloak-site", "lieutenants-cloak"))
	require.False(t, holds("another-site", "lieutenants-cloak"), "the same item id from another site is another thing")
	require.False(t, holds("cloak-site", "another-item"))
}

// authoredRow is an authored cloak, stamped, as a sheet holds it.
func authoredRow(t *testing.T) character.InventoryItemData {
	t.Helper()
	item := cloakItem(t, "lieutenants-cloak-1")
	return character.InventoryItemData{Authored: &item}
}

// 4. Vendor buy adds a rulebook row and stacks, sell removes; neither touches
// an authored row on the same sheet.
func (s *TradeTestSuite) TestBuyAndSellLeaveAnAuthoredRowAlone() {
	s.placeVendor(spatial.Position{X: 1, Y: 0})
	cloak := authoredRow(s.T())
	want := *cloak.Authored
	alice := s.characters.byID["alice"]
	alice.Inventory = append(alice.Inventory, cloak)
	s.own(shared.EquipmentTypeWeapon, string(weapons.Longsword), 1)
	s.fund(currency.FromGold(15))

	_, err := s.mgr.Trade(context.Background(), &session.TradeInput{
		Session: "sess", Actor: "alice", Target: "vendor",
		Give: session.TradeOffer{Currency: currency.FromGold(15)},
		Receive: session.TradeOffer{Items: []session.TradeItem{
			{Type: shared.EquipmentTypeWeapon, ID: string(weapons.Longsword), Quantity: 1},
		}},
	})
	s.Require().NoError(err)
	rows := s.characters.byID["alice"].Inventory
	s.Require().Len(rows, 2, "the cloak and one stacked longsword row")
	s.Equal(2, rows[1].Quantity, "the bought sword stacks on the one she held")
	s.Equal(want, *rows[0].Authored, "the authored row is as it was")

	_, err = s.mgr.Trade(context.Background(), &session.TradeInput{
		Session: "sess", Actor: "alice", Target: "vendor",
		Give: session.TradeOffer{Items: []session.TradeItem{
			{Type: shared.EquipmentTypeWeapon, ID: string(weapons.Longsword), Quantity: 2},
		}},
		Receive: session.TradeOffer{Currency: currency.FromGold(30)},
	})
	s.Require().NoError(err)
	rows = s.characters.byID["alice"].Inventory
	s.Require().Len(rows, 1, "the sold swords left; the cloak stays")
	s.Equal(want, *rows[0].Authored, "the authored row is as it was")
}

// 5. Unpack turns a pack row into its contents on the one list and leaves an
// authored row alone.
func (s *UnpackTestSuite) TestUnpackLeavesAnAuthoredRowAlone() {
	cloak := authoredRow(s.T())
	want := *cloak.Authored
	alice := s.characters.byID["alice"]
	alice.Inventory = append(alice.Inventory, cloak)
	s.own(shared.EquipmentTypePack, string(packs.ExplorerPack), 1)

	_, err := s.mgr.Unpack(context.Background(), &session.UnpackInput{
		Session: "sess", Actor: "alice", ItemID: string(packs.ExplorerPack), Quantity: 1,
	})
	s.Require().NoError(err)

	saved := s.characters.byID["alice"].Inventory
	s.Require().Len(saved, 1+len(packs.All[packs.ExplorerPack].Contents), "the cloak and one row per content line")
	s.Require().NotNil(saved[0].Authored)
	s.Equal(want, *saved[0].Authored, "the authored row is as it was")
	for _, row := range saved[1:] {
		s.Nil(row.Authored, "the contents are rulebook rows")
	}
}

// 6. A status given by a line lands with an authored row on the receiver's sheet.
func (s *StateStatusSuite) TestAStatusLandsWithAnAuthoredRowOnTheReceiversSheet() {
	mgr := s.host([]string{"alice"})
	cloak := authoredRow(s.T())
	want := *cloak.Authored
	alice := s.characters.byID["alice"]
	alice.Inventory = append(alice.Inventory, cloak)

	s.comesInto(mgr, "alice", stateYardBeside, stateSeenCell)

	s.Equal(theMarch("alice"), shown(s.told(mgr, "alice"), "alice"), "the status landed")
	var kept *magicitems.Data
	for _, row := range s.characters.byID["alice"].Inventory {
		if row.Authored != nil {
			kept = row.Authored
		}
	}
	s.Require().NotNil(kept, "her authored row is still on the one list")
	s.Equal(want, *kept)
}
