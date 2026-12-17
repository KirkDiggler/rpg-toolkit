// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"context"
	"fmt"
	"slices"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
)

// LootPreviewInput names a member and the loot target they want to inspect.
type LootPreviewInput struct {
	// Session is the session to read.
	Session string

	// Member is who looks. THE HOST MUST BIND Member TO THE AUTHENTICATED
	// CALLER, just as for [LootInput]: this package takes IDs, not identities.
	Member string

	// Target is a downed member ID or placed item ID.
	Target string

	// Range is the maximum distance in cells, with the rules of [LootInput.Range].
	Range int
}

// LootPreviewOutput is a private answer for the looker, never a public act.
type LootPreviewOutput struct {
	// Items has one row per item grant ID, including items the looker owns.
	Items []LootPreviewItem `json:"items,omitempty"`

	// Held lists the target's held props. Loot moves them whole.
	Held []LootPreviewHeld `json:"held,omitempty"`
}

// LootPreviewItem describes an item available from the target before taking it.
type LootPreviewItem struct {
	// ID is the grant's full rulebook ref or site item ID, unchanged.
	ID string `json:"id"`
	// Name is the grant's display name.
	Name string `json:"name"`
	// Count is the sum across grants for this ID, treating an omitted count as one.
	Count int `json:"count"`
	// Owned reports whether the looker already owns this site's one-per-character
	// item. On a body, this is why Loot leaves the item automatically.
	Owned bool `json:"owned"`
}

// LootPreviewHeld describes a prop the target holds and Loot moves whole.
type LootPreviewHeld struct {
	// ID is the prop's ID.
	ID string `json:"id"`
	// Words is the prop's display label.
	Words string `json:"words"`
}

// LootPreview reads the grants and held props a looter can inspect off a body
// or placed item, without saving, writing a record, or delivering an event.
// It uses [Manager.Loot]'s encounter gates and refusal sentinels, except that
// looking does not require the member's turn or an unfrozen run.
// Participation checks can read the roster's sheets just as for Loot; only
// the looker's sheet is used to mark which items they already own.
func (m *Manager) LootPreview(ctx context.Context, in *LootPreviewInput) (*LootPreviewOutput, error) {
	if in == nil {
		return nil, fmt.Errorf("loot preview: %w", ErrNilInput)
	}
	release, lockErr := m.acquireSession(ctx, in.Session)
	if lockErr != nil {
		return nil, lockErr
	}
	defer release()
	if in.Member == "" || in.Target == "" {
		return nil, fmt.Errorf("loot preview: %w", ErrNoMemberID)
	}
	enc, data, err := m.openWithRecord(ctx, in.Session)
	if err != nil {
		return nil, fmt.Errorf("loot preview: %w", err)
	}
	preview, err := enc.LootPreview(&encounter.LootPreviewInput{
		Member: encounter.MemberID(in.Member), Target: encounter.MemberID(in.Target), Range: in.Range,
	})
	if err != nil {
		return nil, fmt.Errorf("loot preview: %w", translate(err))
	}

	out := &LootPreviewOutput{}
	if len(preview.Items) > 0 {
		sheet, sheetErr := m.loadLooter(ctx, in.Member)
		if sheetErr != nil {
			return nil, fmt.Errorf("loot preview: %w", sheetErr)
		}
		out.Items = lootPreviewItems(preview.Items, lootLeave(data.Dungeon, sheet, nil))
	}
	for _, held := range preview.Held {
		out.Held = append(out.Held, LootPreviewHeld{ID: held.Key, Words: held.Label})
	}
	return out, nil
}

// lootPreviewItems preserves the grant IDs and first occurrence order while
// projecting the total at each ID. owned is the effective leave list with no
// caller choices, so the marking cannot drift from what Loot leaves by default.
func lootPreviewItems(grants []encounter.ItemGrant, owned []string) []LootPreviewItem {
	rows := make([]LootPreviewItem, 0, len(grants))
	byID := make(map[string]int, len(grants))
	for _, grant := range grants {
		count := grant.Count
		if count == 0 {
			count = 1
		}
		if index, exists := byID[grant.ID]; exists {
			rows[index].Count += count
			continue
		}
		byID[grant.ID] = len(rows)
		rows = append(rows, LootPreviewItem{
			ID: grant.ID, Name: grant.Name, Count: count, Owned: slices.Contains(owned, grant.ID),
		})
	}
	return rows
}
