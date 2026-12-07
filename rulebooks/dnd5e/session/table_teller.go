// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"context"
	"errors"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/mind/machine"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// tableTeller is tableplay's Teller over the encounter's door
// (rpg-project#1583, S6c): each telling to a guard's seat lands that moment on
// his own creature through [encounter.Encounter.Land]. His machine steps, and
// the row it picks comes back as the table's own answer bytes, unread here.
//
// THE DICE ARE THE VERB'S, the same stream the table's own rolls come from, so
// a replay of one save picks the same rows. The order is fixed and documented
// in tableplay: the table's roll, then each ask. A landing rolls only when a
// row is eligible.
//
// ASKING TELLS NOBODY. The landing's audience is nobody: the state change it
// causes and the entry it writes are record only, so no seat's, witness's or
// friend's story or view holds that a guard was asked, which state he is in or
// which row answered (rpg-project#1583, G3).
//
// A creature that cannot step (down, or in a fight and off the world's clock)
// is the answer `cannot act`, never an error: a downed guard must not fail the
// PLAYER's verb. Any other refusal ends the verb with the caller's data
// untouched.
type tableTeller struct {
	enc  *encounter.Encounter
	dice *diceSeam
}

var _ tableplay.Teller = tableTeller{}

// Tell lands the moment on the guard.
func (t tableTeller) Tell(_ context.Context, in *tableplay.Telling) (*tableplay.Told, error) {
	out, err := t.enc.Land(&encounter.LandInput{
		Creature: encounter.MemberID(in.Member), Sender: TableSender, Moment: machine.Beat(momentWord(in.Moment)),
		About: encounter.MemberID(in.About), Notices: in.Numbers, Die: t.dice,
	})
	if errors.Is(err, encounter.ErrCannotStep) {
		return &tableplay.Told{CannotAct: true}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("guard %s is told %s: %w", in.Member, in.Moment, err)
	}
	if !out.Answered {
		return &tableplay.Told{}, nil
	}

	return &tableplay.Told{Answer: out.Answer}, nil
}
