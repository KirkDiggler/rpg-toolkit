// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"github.com/KirkDiggler/rpg-toolkit/rpgerr"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// HeldStatusViewInput is the input to (*Character).HeldStatusView. It
// carries nothing today: the view reads only the sheet.
type HeldStatusViewInput struct{}

// HeldStatusViewOutput is the character's held statuses read out of play.
type HeldStatusViewOutput struct {
	// Statuses is one row per held status, in the order held
	// ([status.Game.View]): its ref ([status.RefOf], "dnd5e:statuses:<id>"), its
	// title and detail, its giver ("" for one given with none, such as a
	// class grant), what it has left, and what it does.
	Statuses []status.StatusRow

	// Sheet is what the held statuses say of the sheet ([status.ReadSheet]):
	// what they take away, how the character is seen, what compels it, and
	// its armor class with them.
	Sheet status.SheetRead
}

// HeldStatusView is the character's statuses as a player sees them, beside
// the condition rows of [Character.StatusView], which it does not change.
// It reads the sheet's saved statuses with its own facts
// ([Character.SheetFacts]) by the sheet's one rule, the rule of
// [Character.StatusLimits]: over the game the host gave the sheet
// ([Character.ReadStatusesIn], [status.Game.ReadSheetOf]), where a held
// status that cannot play there (a world status gone from its list,
// changed, broken or clashing) is an inert row saying why and adds
// nothing; with none, over the rulebook alone ([status.RulebookSheet]),
// which fails closed on a held status the rulebook does not have
// ([status.ErrNotInGame]): with no game there is no world's list to say
// whether it is a world status or a stale one.
//
// It changes nothing and never publishes. It fails, with no partial output,
// as that read does: also when a rulebook status does not load, or answers
// a sheet question with a fact the sheet does not give.
func (c *Character) HeldStatusView(_ *HeldStatusViewInput) (*HeldStatusViewOutput, error) {
	read, rows, err := c.readSheet()
	if err != nil {
		return nil, rpgerr.Wrap(err, "held status view")
	}
	return &HeldStatusViewOutput{Statuses: rows, Sheet: read}, nil
}

// readSheet is the sheet's statuses read with its facts, over the game the
// host gave it or, with none, the rulebook's alone.
func (c *Character) readSheet() (status.SheetRead, []status.StatusRow, error) {
	if c.statusGame == nil {
		return status.RulebookSheet(c.statuses, c.SheetFacts())
	}
	return c.statusGame.ReadSheetOf(c.statuses, c.SheetFacts())
}
