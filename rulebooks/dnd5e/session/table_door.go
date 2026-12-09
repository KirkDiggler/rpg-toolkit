// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"context"
	"errors"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resolution"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// tableDoor is the session's side of every payment a table asks for: the
// table's Door over [resolution.Pay] and the verb's own pending sheets.
//
// COIN IS PAID AT THE DOOR (rpg-project#1616, design R18, R29). A seat pays
// the way anyone pays out of a fight: the cost names only coin, so the gate
// pays it with no turn. A seated player is therefore not lent a round and is
// never stamped an action economy; a cost that named an action is refused
// whole by the same gate, with the coin unspent.
//
// A PAYMENT IS PROVISIONAL, as tableplay.Door says. A guard's changed sheet goes
// through [writeScope.replaceMonsterSheet] into the scope this verb works
// on, and a player's through the verb's [pendingSheets]; the verb saves
// neither until it returns nil, and a refused verb drops both, so nobody's
// coin changes and nothing is saved for any cause.
type tableDoor struct {
	scope  *writeScope
	sheets sheetStore
	held   *pendingSheets
	// refused is what this door refused, by member, so the verb that ends in
	// that refusal can tell it in figures (see [doorRefusals]).
	refused doorRefusals
	// others is every other sheet of the run, read now, for a payer whose status
	// or spell is kept up by another member: resolution refuses the payer unless
	// that member is in the cast (rpg-toolkit#2897). Nil hands in none.
	others func(ctx context.Context, payer string) ([]resolution.Participant, error)
}

var _ tableplay.Door = &tableDoor{}

// doorRefusal is what the door could not pay, in the figures a sentence needs:
// who, what the game called the cost (the key of the ask), and for a coin cost
// the copper asked and the copper held.
type doorRefusal struct {
	member string
	// key is the ask's own key: "stake", "fine", or a cheat's name.
	key string
	// coin is whether the cost named coin; otherwise it was a cheat's use.
	coin bool
	// needed and held are copper, for a coin cost.
	needed, held int
}

// doorRefusals is the refusals one verb's door gave, by member, the newest of
// each. A verb that ends in a refusal reads its reason here, never from the
// words a refusal carries.
type doorRefusals map[string]doorRefusal

// payer is the sheet a member pays from: a guard's monster sheet from the
// session record, or a character's from the verb's holder.
func (d *tableDoor) payer(ctx context.Context, member string) (*character.Data, *monster.Data, error) {
	if sheet, ok := npcSheet(d.scope.data, member); ok {
		return nil, sheet, nil
	}
	record, err := d.held.load(ctx, d.sheets, "table seat", member)
	if err != nil {
		return nil, nil, err
	}

	return record, nil, nil
}

// input is one ask as resolution's payment, for the sheet it names.
func (d *tableDoor) input(ctx context.Context, in *tableplay.PayAsk) (*resolution.PayInput, error) {
	if in == nil {
		return nil, fmt.Errorf("%w: the table asked the door for nothing", ErrInvalidSession)
	}
	record, sheet, err := d.payer(ctx, in.Member)
	if err != nil {
		return nil, err
	}

	var others []resolution.Participant
	if d.others != nil {
		if others, err = d.others(ctx, in.Member); err != nil {
			return nil, err
		}
	}

	return &resolution.PayInput{
		Character: record, Monster: sheet, Others: others,
		Cost:   &resolution.Cost{PayerID: in.Member, Profile: in.Profile},
		Budget: in.Budget,
	}, nil
}

// CanPay asks resolution whether the payment would be paid, and changes nothing.
func (d *tableDoor) CanPay(ctx context.Context, in *tableplay.PayAsk) (bool, error) {
	pay, err := d.input(ctx, in)
	if err != nil {
		return false, err
	}

	can, err := resolution.CanPay(ctx, pay)
	if err != nil {
		return false, err
	}
	if !can {
		d.refuse(pay, in)
	}

	return can, nil
}

// refuse keeps what a member could not pay, in the figures a sentence needs,
// and returns the sentence the door answers with.
func (d *tableDoor) refuse(pay *resolution.PayInput, in *tableplay.PayAsk) string {
	refusal := doorRefusal{member: in.Member, key: in.Key}
	if in.Profile != nil {
		if needed, coin := in.Profile.Pools[combat.CoinPool]; coin {
			refusal.coin, refusal.needed = true, needed
		}
	}
	switch {
	case pay.Character != nil:
		refusal.held = pay.Character.Wallet.Copper
	case pay.Monster != nil:
		refusal.held = pay.Monster.Wallet.Copper
	}
	if d.refused == nil {
		d.refused = doorRefusals{}
	}
	d.refused[in.Member] = refusal

	return refusalWords(refusal)
}

// Pay takes the cost through resolution. What it changed is held, not saved:
// a character's sheet by the verb's holder, a guard's by the verb's scope. A
// refusal is an answer (S8b gives it words); anything else is an error.
func (d *tableDoor) Pay(ctx context.Context, in *tableplay.PayAsk) (*tableplay.Paid, error) {
	pay, err := d.input(ctx, in)
	if err != nil {
		return nil, err
	}
	out, err := resolution.Pay(ctx, pay)
	if err != nil {
		if errors.Is(err, resolution.ErrCannotPay) {
			return &tableplay.Paid{Refused: d.refuse(pay, in)}, nil
		}

		return nil, err
	}
	for _, dirty := range out.DirtyCharacters {
		d.held.hold(dirty)
	}
	for _, dirty := range out.DirtyMonsters {
		d.scope.replaceMonsterSheet(dirty)
	}

	return &tableplay.Paid{}, nil
}

// Holds is each guard's coin, in copper, from his monster sheet. A player is
// left out: his coin is his wallet, which the door pays from and never reports.
func (d *tableDoor) Holds(_ context.Context, in *tableplay.HoldsAsk) (*tableplay.Holdings, error) {
	if in == nil {
		return &tableplay.Holdings{}, nil
	}
	coin := make(map[string]int, len(in.Members))
	for _, member := range in.Members {
		if sheet, ok := npcSheet(d.scope.data, member); ok {
			coin[member] = sheet.Wallet.Copper
		}
	}

	return &tableplay.Holdings{Coin: coin}, nil
}
