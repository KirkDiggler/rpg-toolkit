// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// ReadStatusesIn gives the live character the game its statuses were
// given in, so the sheet can answer for them itself: whether it may act,
// move, notice and speak ([Character.CannotAct] and the rest), and so its
// action slots ([Character.SlotsLeft]), and its maximum hit points. A
// site's status (asleep, say) only that game can read.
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

// statusLimits is the one choice of system every limit on this sheet
// makes: its statuses when it holds no condition and holds statuses, read
// over the game the host gave it ([Character.ReadStatusesIn]) or the
// rulebook's; its conditions otherwise. reads is false when the conditions
// are the system read. In its game a held status that cannot play there
// is inert and adds nothing; with no game err wraps [status.ErrNotInGame]
// when a held status is not the rulebook's ([status.RulebookLimits]).
func (c *Character) statusLimits() (limits status.Limits, reads bool, err error) {
	if len(c.conditions) > 0 || len(c.statuses) == 0 {
		return status.Limits{}, false, nil
	}
	if c.statusGame == nil {
		limits, err = status.RulebookLimits(c.statuses, c.Numbers())
		return limits, true, err
	}
	limits, err = c.statusGame.ReadLimits(c.statuses, c.Numbers())
	return limits, true, err
}
