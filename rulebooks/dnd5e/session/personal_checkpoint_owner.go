// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"context"
	"fmt"
	"slices"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/currency"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/equipment"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resolution"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// PersonalOwnerSnapshot reports only the authenticated owner's current sheet.
// It carries no live authority, NPC internals or other members' sheets.
type PersonalOwnerSnapshot struct {
	Member, ArmorNote, MainHandDamage string
	HP, MaxHP, ArmorClass, Experience int
	Level, SpeedFeet, Proficiency     int
	Life                              LifeState
	Standing                          Standing
	DeathSaves                        *DeathSaveProgress
	Concentrating                     bool
	Statuses                          []StatusRow
	Features                          []PersonalOwnerFeature
	Pools                             []PersonalOwnerPool
	Items                             []PersonalOwnerItem
	Slots                             []PersonalOwnerSlot
	Equipped                          map[string]string
	Wallet                            currency.Money
}

// PersonalOwnerFeature is a feature and its optional link to an owned pool.
type PersonalOwnerFeature struct{ Ref, Name, Detail, Pool string }

// PersonalOwnerPool is a disclosed resource balance, keyed by item instance
// and pool name or by the character's own resource key.
type PersonalOwnerPool struct {
	Instance, Key, Name string
	Current, Maximum    int
}

// PersonalOwnerItem contains a display projection and a content ref separate
// from the inventory identity that is used by slot occupancy.
type PersonalOwnerItem struct {
	ID, Ref, Name, Kind, EquipmentType, StatLine string
	Slots                                        []string
	Quantity                                     int
	Price                                        *currency.Money
}

// PersonalOwnerSlot describes an equipment slot displayed on the sheet.
type PersonalOwnerSlot struct {
	Key, Label string
	Accepts    []string
}

func (m *Manager) capturePersonalOwner(ctx context.Context, data *SessionData, stored *character.Data) (*PersonalOwnerSnapshot, error) {
	game, err := m.statusesGame(ctx, data)
	if err != nil {
		return nil, err
	}
	sheet, err := playCharacter(ctx, stored, game)
	if err != nil {
		return nil, fmt.Errorf("personal checkpoint owner: %w: %v", ErrBadCharacter, err)
	}
	if sheet.GetActionEconomy() != nil {
		return nil, fmt.Errorf("%w: nonempty turn budget on the world clock", ErrUnavailablePersonalCheckpoint)
	}
	report, err := sheet.StatusView(&character.StatusViewInput{})
	if err != nil {
		return nil, fmt.Errorf("personal checkpoint owner: %w", err)
	}
	view := report.View
	rows, err := sheetStatusRows(game, sheet.Statuses())
	if err != nil {
		return nil, err
	}
	projected, err := resolution.ProjectCharacter(ctx, &resolution.ProjectCharacterInput{Character: stored, Game: game})
	if err != nil {
		return nil, fmt.Errorf("personal checkpoint equipment: %w", err)
	}
	out := &PersonalOwnerSnapshot{
		Member: stored.ID, HP: view.HitPoints.Current, MaxHP: view.HitPoints.Maximum,
		Life: LifeState(view.LifeState), Standing: StandingUp, DeathSaves: projectDeathSaveProgress(view.DeathSaves),
		Concentrating: slices.ContainsFunc(stored.Statuses, func(d status.Data) bool { return d.ID == status.ConcentratingID }),
		Statuses:      rows, Wallet: stored.Wallet, Experience: sheet.Experience(),
		Level: view.Level, SpeedFeet: view.BaseSpeedFeet, Proficiency: sheet.ProficiencyBonus(),
	}
	if combat.ParticipationFor(view.LifeState).Down {
		out.Standing = StandingDowned
	}
	for _, feat := range view.Features {
		f := PersonalOwnerFeature{Ref: feat.Ref.String(), Name: feat.Name, Detail: feat.Detail}
		if feat.ResourceKey != nil {
			f.Pool = string(*feat.ResourceKey)
		}
		out.Features = append(out.Features, f)
	}
	out.Pools = projectPersonalPools(sheet, view.Resources)
	if err := fillPersonalInventory(out, sheet, projected.Equipment); err != nil {
		return nil, err
	}
	return out, nil
}

func projectPersonalPools(sheet *character.Character, rows []character.ResourceView) []PersonalOwnerPool {
	byKey := make(map[string]PersonalOwnerPool)
	for _, item := range sheet.Items() {
		for name := range item.Description.Pools {
			byKey[string(character.ItemPoolKey(item.ID, name))] = PersonalOwnerPool{Instance: item.ID, Key: name}
		}
	}
	out := make([]PersonalOwnerPool, 0, len(rows))
	for _, row := range rows {
		pool, item := byKey[string(row.Key)]
		if !item {
			pool.Key = string(row.Key)
		}
		pool.Name, pool.Current, pool.Maximum = row.Name, row.Current, row.Maximum
		out = append(out, pool)
	}
	return out
}

func fillPersonalInventory(out *PersonalOwnerSnapshot, sheet *character.Character, view *character.EquipmentView) error {
	if view == nil {
		return fmt.Errorf("%w: equipment view is absent", ErrUnavailablePersonalCheckpoint)
	}
	refsByID := make(map[string]core.Ref)
	for _, item := range sheet.Items() {
		refsByID[item.ID] = item.Description.Ref
	}
	seen := make(map[string]bool)
	for _, item := range view.Items {
		if item.ItemID == "" || item.Quantity < 1 || seen[item.ItemID] {
			return fmt.Errorf("personal checkpoint equipment: invalid inventory row: %w", ErrBadCharacter)
		}
		seen[item.ItemID] = true
		row := PersonalOwnerItem{ID: item.ItemID, Name: item.Name, Kind: item.Kind, StatLine: item.StatLine,
			Slots: slices.Clone(item.SlotKeys), Quantity: item.Quantity}
		ref := refsByID[item.ItemID]
		if !item.Custom {
			detail := equipment.ResolveEquipmentDetail(item.ItemID)
			kinds := equipmentRefTypes[detail.Type]
			if len(kinds) == 0 {
				return fmt.Errorf("%w: no catalogue ref for item", ErrUnavailablePersonalCheckpoint)
			}
			ref = core.Ref{Module: refs.Module, Type: kinds[len(kinds)-1], ID: item.ItemID}
			price, err := equipment.PriceOf(item.ItemID)
			if err != nil {
				return fmt.Errorf("personal checkpoint equipment price: %w", err)
			}
			row.EquipmentType, row.Price = string(detail.Type), &price
		}
		if ref.IsValid() != nil {
			return fmt.Errorf("%w: unavailable item ref", ErrUnavailablePersonalCheckpoint)
		}
		row.Ref = ref.String()
		out.Items = append(out.Items, row)
	}
	out.Equipped = make(map[string]string, len(view.Equipped))
	for slot, id := range view.Equipped {
		if !seen[id] {
			return fmt.Errorf("personal checkpoint equipment: occupied slot names an unowned item: %w", ErrBadCharacter)
		}
		out.Equipped[string(slot)] = id
	}
	for _, slot := range view.Slots {
		out.Slots = append(out.Slots, PersonalOwnerSlot{Key: slot.Key, Label: slot.DisplayLabel, Accepts: slices.Clone(slot.Accepts)})
	}
	out.ArmorClass, out.ArmorNote, out.MainHandDamage = view.ACTotal, view.ACNote, view.MainHandDamage
	return nil
}
