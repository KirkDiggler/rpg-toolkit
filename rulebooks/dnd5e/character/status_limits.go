// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// ReadStatusesIn gives the live character the game its statuses were
// given in, so the sheet can answer for them itself: whether it may act,
// move, notice and speak ([Character.CannotAct] and the rest), and so its
// action slots ([Character.SlotsLeft]), its maximum hit points
// ([Character.StatusView]) and its held statuses' rows
// ([Character.HeldStatusView]). A site's status (asleep, say) only that
// game can read. A host reading a sheet outside a session call sets it
// too: the game of the world the character plays in, or the rulebook's
// ([status.RulebookGame]) when it has none, so a world status reads inert
// rather than failing.
//
// The host that loads the sheet for play sets it, right after the load
// and before anything asks the sheet: the session, from the game it holds
// for the run, and the courier for every sheet it builds. It is runtime
// only: never saved ([Character.ToData] does not carry it), not part of
// what the sheet is, and gone after a load until the host sets it again.
// A copy of the Character value carries it. nil takes it away. With none
// set the sheet reads its statuses over [status.RulebookGame], and a held
// status the rulebook does not have fails closed ([status.ErrNotInGame]).
// With one set, a held status that cannot play in it (gone from the
// world's list, changed, broken or clashing) is inert and adds nothing
// ([status.Game.ReadLimits]).
func (c *Character) ReadStatusesIn(g *status.Game) {
	c.statusGame = g
}

// gameOfStatuses is the game the host gave the sheet
// ([Character.ReadStatusesIn]), or the rulebook's when it gave none: where
// a thing's given status is found by id.
func (c *Character) gameOfStatuses() *status.Game {
	if c.statusGame == nil {
		return status.RulebookGame()
	}
	return c.statusGame
}

// StatusLimits is every limit this sheet's statuses put on it, read over
// the game the host gave it ([Character.ReadStatusesIn]) or the rulebook's.
// Each read loads every held status, so a caller asking several limits at
// once (moving, speaking, acting and noticing for one view) asks this once
// and reads each from it ([status.CannotMoveOf], [status.CannotActOf],
// [status.CannotNoticeOf], [status.CannotSpeakOf], [status.InitiativeOf])
// rather than asking [Character.CannotMove] and the rest, each of which
// reads them all again. Nothing is kept between asks: the sheet's statuses
// change as play goes on.
// In its game a held status that cannot play there is inert and adds
// nothing; with no game err wraps [status.ErrNotInGame] when a held status
// is not the rulebook's ([status.RulebookLimits]).
func (c *Character) StatusLimits() (status.Limits, error) {
	return c.limitsOf(c.statuses, c.Numbers())
}

// limitsOf is [Character.StatusLimits] for held and numbers, which a level
// not yet committed reads as the sheet it will make
// ([Character.maximumOf]).
func (c *Character) limitsOf(held []status.Data, numbers map[string]int) (status.Limits, error) {
	if c.statusGame == nil {
		return status.RulebookLimits(held, numbers)
	}
	return c.statusGame.ReadLimits(held, numbers)
}
