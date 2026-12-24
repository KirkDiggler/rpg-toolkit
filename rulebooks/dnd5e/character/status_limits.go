// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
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

// statusCannot is what the held statuses take away of what, by title, in
// the order held: the statuses' half of a Cannot… answer.
func statusCannot(limits status.Limits, what effects.Value) []string {
	var titles []string
	for _, id := range limits.Cannot[what] {
		titles = append(titles, limits.Titles[id])
	}
	return titles
}

// cannotMoveOf, cannotActOf, cannotNoticeOf and cannotSpeakOf build each answer
// from the statuses' limits, in the conditions' shape.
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

// withStatusInitiative is own, the rules' initiative, with each held
// status's flat bonus ([status.Limits].Initiative) after the rules, by the
// status's ref and title, and the total with them.
func withStatusInitiative(own *conditions.InitiativeOutput, limits status.Limits) *conditions.InitiativeOutput {
	for _, bonus := range limits.Initiative {
		own.Contributions = append(own.Contributions, conditions.InitiativeContribution{
			Ref: status.RefOf(bonus.Status), Source: bonus.Title, Amount: bonus.Amount})
		own.Total += bonus.Amount
	}
	return own
}
