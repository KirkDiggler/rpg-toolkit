// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"context"
	"errors"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// table_fight.go is A FIGHT AT A TABLE (rpg-project#1617; ruling 32 on
// rpg-project#851): for now, when a fight breaks out at a table, everyone is
// kicked and refunded. The table stores nothing about it: whether a creature
// seated at a table is in a fight is asked of the encounter each time, so a
// save and a load in the middle of one change nothing.

// seatedInAFight is the members seated at the sitting, guards and players,
// whom the encounter has on a turn clock: in a fight. It is asked fresh every
// time and nothing of the answer is kept. A seat the encounter no longer knows
// (a creature that left the run) is in no fight. The members come in seat
// order, guards first, as [sittingMembers] reads them.
func seatedInAFight(enc *encounter.Encounter, sitting tableplay.SittingData) ([]string, error) {
	var fighting []string
	for _, member := range sittingMembers(sitting) {
		on, err := enc.ClockOf(&encounter.ClockOfInput{Member: encounter.MemberID(member)})
		if errors.Is(err, encounter.ErrNotMember) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("%w: %v", ErrInvalidSession, err)
		}
		if on.Kind == encounter.ClockTurn {
			fighting = append(fighting, member)
		}
	}

	return fighting, nil
}

// callOffTablesInFights IS THE ONE HOOK of ruling 32 (rpg-project#851), run in
// every commit beside the other settlements: for every table whose open hand
// has a seated creature in a fight, the hand is called off for the WHOLE table
// ([tableplay.CallOff]) and every seat that paid has its stake back (players'
// wallets, guards' monster sheets). The pot's carry from earlier hands stays
// as a call-off leaves it, every seat is told why, and nobody is unseated.
//
// DOORS LEFT OPEN ON PURPOSE, each a later rule that changes THIS one place:
// a steal in the confusion (a seat taking from the carry as the table breaks
// up), another way of refunding (an amount other than the stake, a seat that
// does not get it back), and a player choosing to leave rather than being
// pulled out of the hand. The carry is not touched here, and nobody is
// unseated here.
//
// It runs inside the verb that formed the fight, so nothing is half done: the
// changes are made in memory and the sheets are saved last, and a verb that
// fails never reaches this commit's save (a payment is provisional). A run
// that has closed is skipped: its players are put through [Manager.leaveTables]
// by the commit's departure, which settles every table.
func (m *Manager) callOffTablesInFights(ctx context.Context, scope *writeScope) error {
	status, err := scope.enc.Status()
	if err != nil {
		return translate(err)
	}
	if !status.Open {
		return nil
	}
	sheets, held := m.sheetsFor(scope), &pendingSheets{}
	for i := range scope.data.Tables {
		sitting := scope.data.Tables[i]
		if fromBeforeTheChange(sitting) {
			continue
		}
		view, err := tableplay.ViewFor(sitting, "", readHost())
		if err != nil {
			return fmt.Errorf("%w: %v", ErrInvalidSession, err)
		}
		if view.Hand == nil {
			continue
		}
		fighting, err := seatedInAFight(scope.enc, sitting)
		if err != nil {
			return err
		}
		if len(fighting) == 0 {
			continue
		}
		seams := m.tableSeamsFor(scope, sheets, held, sitting.Settings.ID)
		out, err := tableplay.CallOff(ctx, &tableplay.CallOffInput{Data: sitting, Host: seams.host})
		if err != nil {
			return fmt.Errorf("%w: %v", ErrInvalidSession, err)
		}
		for s := range out.Steps {
			if out.Steps[s].Kind == tableplay.StepCalledOff {
				out.Steps[s].Detail = []string{handCalledOffByAFightWords(sitting)}
			}
		}
		if err := applyWallets(ctx, scope, sheets, held, out.Wallets); err != nil {
			return fmt.Errorf("call off the hand at table %q: %w", sitting.Settings.ID, err)
		}
		scope.data.Tables[i] = out.Data
		scope.touched = true
		// The record names a member as the actor of a step, so the row carries the
		// table's first seat in seat order, whoever fights. The act never shows it:
		// [TableStepOfRecord] reads a called-off step as the world's doing, so a
		// seat out of sight of the fight learns nothing of who is in it.
		units, err := tableStepUnits(sitting.Settings.ID, sittingMembers(sitting)[0], out.Steps)
		if err != nil {
			return err
		}
		if _, err := scope.enc.RecordTrain(&encounter.RecordTrainInput{Units: units}); err != nil {
			return reportUnrecorded(scope, translate(err))
		}
	}
	for _, record := range held.ordered() {
		if err := sheets.save(ctx, record); err != nil {
			return err
		}
	}

	return nil
}
