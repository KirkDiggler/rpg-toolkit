// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package monster

import (
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// ReadStatusesIn gives the live monster the game its statuses were given
// in, so the sheet can answer for them itself: whether it may act, move,
// notice and speak ([Monster.CannotAct] and the rest), and so its action
// slots ([Monster.SlotsLeft]), and its maximum hit points. A site's status
// (asleep, say) only that game can read.
//
// The host that loads the sheet for play sets it, right after the load
// and before anything asks the sheet: the session, from the game it holds
// for the run, and the courier for every sheet it builds. It is runtime
// only: never saved ([Monster.ToData] does not carry it), not part of what
// the sheet is, and gone after a load until the host sets it again. A copy
// of the Monster value carries it. nil takes it away. With none set the
// sheet reads its statuses over [status.RulebookGame], and a held status
// the rulebook does not have fails closed ([status.ErrNotInGame]). With
// one set, a held status that cannot play in it (gone from the world's
// list, changed, broken or clashing) is inert and adds nothing
// ([status.Game.ReadLimits]).
func (m *Monster) ReadStatusesIn(g *status.Game) {
	m.statusGame = g
}

// StatusLimits is every limit this sheet's statuses put on it ([limitsOf]),
// over the game the host gave it ([Monster.ReadStatusesIn]). Each read
// loads every held status, so a caller asking several limits at once asks
// this once and reads each from it ([status.CannotMoveOf] and the rest)
// rather than asking [Monster.CannotMove] and the rest, each of which reads
// them all again. Nothing is kept between asks.
func (m *Monster) StatusLimits() (status.Limits, error) {
	return limitsOf(m.statuses, m.statusGame, m.Numbers())
}

// limitsOf is every limit a monster's statuses put on it, live or saved,
// read over game, or the rulebook's when game is nil. Over game a held
// status that cannot play there is inert and adds nothing; with no game
// err wraps [status.ErrNotInGame] when a held status is not the
// rulebook's ([status.RulebookLimits]).
func limitsOf(saved []status.Data, game *status.Game, numbers map[string]int) (status.Limits, error) {
	if game == nil {
		return status.RulebookLimits(saved, numbers)
	}
	return game.ReadLimits(saved, numbers)
}

// ReadStatusesIn gives a saved monster sheet the game its statuses were
// given in, for [Data.SlotsLeft] and [Data.CapacityLeft], as
// [Monster.ReadStatusesIn] does a live one: runtime only, never written to
// JSON (the field is unexported), and gone when the Data is decoded again.
// The host that reads a saved sheet's slots for play (the NPC drive, the
// session's own reads) sets it first. nil takes it away.
func (d *Data) ReadStatusesIn(g *status.Game) {
	d.statusGame = g
}

// cannotActSaved is whether a saved sheet's holder cannot act, by its
// statuses ([limitsOf]); a sheet holding a condition blob (which no load
// reads) or an unreadable status is cannot.
func (d *Data) cannotActSaved() bool {
	if len(d.savedConditions) > 0 {
		return true
	}
	limits, err := limitsOf(d.Statuses, d.statusGame,
		numbersOf(d.AbilityScores, proficiencyBonusOf(d.ProficiencyBonus)))
	return err != nil || len(limits.Cannot[status.CanAct]) > 0
}
