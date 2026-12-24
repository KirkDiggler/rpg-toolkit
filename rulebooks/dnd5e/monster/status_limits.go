// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package monster

import (
	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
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
// the rulebook does not have fails closed ([status.ErrNotInGame]).
func (m *Monster) ReadStatusesIn(g *status.Game) {
	m.statusGame = g
}

// statusLimits is the one choice of system every limit on this sheet
// makes: its statuses when it holds no condition (live or carried, its
// traits among them) and holds statuses, read over the game the host gave
// it ([Monster.ReadStatusesIn]) or the rulebook's; its conditions
// otherwise. reads is false when the conditions are the system read. err
// wraps [status.ErrNotInGame] when a held status is not the reading
// game's.
func (m *Monster) statusLimits() (limits status.Limits, reads bool, err error) {
	if len(m.conditions)+len(m.traitData) > 0 || len(m.statuses) == 0 {
		return status.Limits{}, false, nil
	}
	game := m.statusGame
	if game == nil {
		game = status.RulebookGame()
	}
	limits, err = game.ReadLimits(m.statuses, m.Numbers())
	return limits, true, err
}

// statusCannot is what the held statuses take away of what, by title, in
// the order held: the statuses' half of a Cannot… answer.
func statusCannot(limits status.Limits, what effects.Value) []string {
	var titles []string
	for _, id := range limits.Cannot[what] {
		titles = append(titles, limits.Titles[id])
	}
	return titles
}

// cannotMoveOf, cannotActOf, cannotNoticeOf and cannotSpeakOf build each
// answer from the statuses' limits, in the conditions' shape.
func cannotMoveOf(limits status.Limits) *conditions.CannotMoveOutput {
	by := statusCannot(limits, status.CanMove)
	return &conditions.CannotMoveOutput{CannotMove: len(by) > 0, Sources: by}
}

func cannotActOf(limits status.Limits) *conditions.CannotActOutput {
	by := statusCannot(limits, status.CanAct)
	return &conditions.CannotActOutput{CannotAct: len(by) > 0, Sources: by}
}

func cannotNoticeOf(limits status.Limits) *conditions.CannotNoticeOutput {
	by := statusCannot(limits, status.CanNotice)
	return &conditions.CannotNoticeOutput{CannotNotice: len(by) > 0, Sources: by}
}

func cannotSpeakOf(limits status.Limits) *conditions.CannotSpeakOutput {
	by := statusCannot(limits, status.CanSpeak)
	return &conditions.CannotSpeakOutput{CannotSpeak: len(by) > 0, Sources: by}
}
