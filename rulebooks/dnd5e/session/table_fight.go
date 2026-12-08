// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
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
