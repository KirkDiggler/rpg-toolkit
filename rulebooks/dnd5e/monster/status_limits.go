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
// the rulebook does not have fails closed ([status.ErrNotInGame]). With
// one set, a held status that cannot play in it (gone from the world's
// list, changed, broken or clashing) is inert and adds nothing
// ([status.Game.ReadLimits]).
func (m *Monster) ReadStatusesIn(g *status.Game) {
	m.statusGame = g
}

// statusLimits is the one choice of system every limit on this sheet
// makes ([limitsOf]): its conditions, live or carried (its traits among
// them), or its statuses over the game the host gave it
// ([Monster.ReadStatusesIn]).
func (m *Monster) statusLimits() (limits status.Limits, reads bool, err error) {
	return limitsOf(len(m.conditions)+len(m.traitData) > 0, m.statuses, m.statusGame, m.Numbers())
}

// limitsOf is the one choice of system a monster's limits make, live or
// saved: its statuses when it holds no condition and holds statuses, read
// over game, or the rulebook's when game is nil; its conditions otherwise.
// reads is false when the conditions are the system read. Over game a held
// status that cannot play there is inert and adds nothing; with no game
// err wraps [status.ErrNotInGame] when a held status is not the
// rulebook's ([status.RulebookLimits]).
func limitsOf(holdsCondition bool, saved []status.Data, game *status.Game, numbers map[string]int) (status.Limits, bool, error) {
	if holdsCondition || len(saved) == 0 {
		return status.Limits{}, false, nil
	}
	if game == nil {
		limits, err := status.RulebookLimits(saved, numbers)
		return limits, true, err
	}
	limits, err := game.ReadLimits(saved, numbers)
	return limits, true, err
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

// cannotActSaved is whether a saved sheet's holder cannot act, by the one
// choice of system [limitsOf] makes; an unreadable condition or status is
// cannot.
func (d *Data) cannotActSaved() bool {
	limits, reads, err := limitsOf(len(d.Conditions) > 0, d.Statuses, d.statusGame,
		numbersOf(d.AbilityScores, proficiencyBonusOf(d.ProficiencyBonus)))
	if reads {
		return err != nil || len(limits.Cannot[status.CanAct]) > 0
	}
	cannot, err := cannotActFromConditions(nil, d.Conditions)
	return err != nil || cannot.CannotAct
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
