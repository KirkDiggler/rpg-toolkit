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
	// ([status.View]): its ref ([status.RefOf], "dnd5e:statuses:<id>"), its
	// title and detail, its giver ("" for one given with none, such as a
	// class grant), what it has left, and what it does.
	Statuses []status.StatusRow

	// Sheet is what the held statuses say of the sheet ([status.ReadSheet]):
	// what they take away, how the character is seen, what compels it, and
	// its armor class with them.
	Sheet status.SheetRead
}

// HeldStatusView is the character's statuses as a player sees them outside a
// game, beside the condition rows of [Character.StatusView], which it does
// not change. It reads the sheet's saved statuses with its own facts
// ([Character.SheetFacts]) through [status.RulebookSheet]: out of play there
// is no game but the rulebook's. A host in play reads the same rows from the
// game it holds ([status.View]).
//
// It changes nothing and never publishes. It fails, with no partial output,
// when a held status is not the rulebook's (a site's, which only its game
// can read), does not load, or answers a sheet question with a fact the
// sheet does not give.
func (c *Character) HeldStatusView(_ *HeldStatusViewInput) (*HeldStatusViewOutput, error) {
	read, rows, err := status.RulebookSheet(c.statuses, c.SheetFacts())
	if err != nil {
		return nil, rpgerr.Wrap(err, "held status view")
	}
	return &HeldStatusViewOutput{Statuses: rows, Sheet: read}, nil
}
