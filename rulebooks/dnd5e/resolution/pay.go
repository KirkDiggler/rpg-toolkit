// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"errors"
	"fmt"

	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// PayInput is one cost charged to one character or monster, with no machine.
type PayInput struct {
	// Character is the payer's sheet as the host stored it, when the payer is a
	// character. Exactly one of Character and Monster is set; both, or neither,
	// is refused (ErrBadParticipant).
	Character *character.Data

	// Monster is the payer when it is a monster.
	Monster *monster.Data

	// Others are the other participants of the scene, as [CheckInput.Others]:
	// whoever keeps up a status or spell on the payer (the cleric whose Bless
	// the payer carries) must stand here, or the status has no live owner and
	// the payment is refused (ErrBadParticipant). [CanPay] takes the same.
	//
	// There is no NotHandedIn beside it, as there is on every door that can
	// end a link ([Input.NotHandedIn]): a payment spends the sheet's slots
	// and pools and the Budget ([combat.Pay]), never a status's own counts,
	// and asks the statuses nothing, so no status ends in it and no reach is
	// released.
	Others []Participant

	// Cost is the price, compiled above this package exactly as the door's.
	// Nil is free. Its PayerID must name the one sheet above (ErrNoPayer
	// otherwise).
	Cost *Cost

	// Budget is a second budget that owns some of the cost's pools, as
	// [Input.Budget]: an item's or a game's own count. Nil pays from the sheet
	// alone.
	Budget combat.PoolSource

	// Game is the game's statuses, built by the host's session: what every
	// participant holds is loaded from it. REQUIRED: a call with none is
	// refused ([ErrNoGame]).
	Game *status.Game
}

// PayOutput is what a payment changed.
type PayOutput struct {
	// DirtyCharacters is every character sheet the payment changed.
	DirtyCharacters []*character.Data

	// DirtyMonsters is every monster sheet the payment changed.
	DirtyMonsters []*monster.Data

	// UsedUp is every thing the payment used up, as [Output.UsedUp]: an item
	// whose last charge was paid and never refills is gone from the dirty
	// sheet, and this is where it is named.
	UsedUp []UsedUpItem
}

// Pay charges a cost to one character or monster, with no machine to run
// after it. It is the door's own charge ([payAtTheDoorFrom]) and nothing
// else: the same refresh, the same all-or-none gate, the same refusals, and
// nobody is told what the payment was for. It is not a second way to price;
// the cost is compiled above this package as it is for [Resolve].
//
// A refused payment (ErrCannotPay) returns no output: nothing was spent, and
// no sheet comes back dirty. A nil Cost is free: nothing is charged and
// nothing is dirty.
func Pay(ctx context.Context, in *PayInput) (*PayOutput, error) {
	if in == nil {
		return nil, ErrNilInput
	}
	if err := checkBudgetHasCost(in.Cost, in.Budget); err != nil {
		return nil, err
	}
	if err := in.Cost.validate(); err != nil {
		return nil, err
	}
	surf := newSurface(events.NewEventBus())
	// The same attach every roll of a skill starts from: the payer, and
	// whoever is handed in beside them.
	attached, err := attachChecker(ctx, surf, in.Character, in.Monster, in.Others, in.Game, nil, nil)
	if err != nil {
		return nil, err
	}
	cast := attached.cast

	if payErr := payAtTheDoorFrom(ctx, in.Cost, in.Budget, cast); payErr != nil {
		return nil, errors.Join(payErr, surf.teardown(ctx))
	}
	if tearErr := surf.teardown(ctx); tearErr != nil {
		return nil, fmt.Errorf("resolution: teardown: %w", tearErr)
	}

	out := &PayOutput{DirtyMonsters: dirtyMonsters(cast)}
	out.DirtyCharacters, err = dirtyCharacters(cast)
	if err != nil {
		return nil, err
	}
	out.UsedUp, err = usedUpItems(cast)
	if err != nil {
		return nil, err
	}

	return out, nil
}

// CanPay reports whether [Pay] would succeed right now, and changes nothing:
// not the sheets handed in and not the Budget. It runs the same payment on a
// throwaway load of the sheet, against a shadow of the budget, so the answer
// comes from the very code that charges and cannot drift from it.
//
// A cost the payer cannot cover is an answer (false, nil). A malformed ask,
// a nil input, a bad participant or a bad cost, is an error.
func CanPay(ctx context.Context, in *PayInput) (bool, error) {
	if in == nil {
		return false, ErrNilInput
	}

	probe := *in
	if in.Budget != nil {
		probe.Budget = &shadowBudget{real: in.Budget, spent: map[coreResources.ResourceKey]int{}}
	}

	if _, err := Pay(ctx, &probe); err != nil {
		if errors.Is(err, ErrCannotPay) {
			return false, nil
		}

		return false, err
	}

	return true, nil
}

// shadowBudget answers from a real budget and records its debits locally, so a
// payment rehearsed against it leaves the real one untouched.
type shadowBudget struct {
	real  combat.PoolSource
	spent map[coreResources.ResourceKey]int
}

func (b *shadowBudget) HasPool(key coreResources.ResourceKey) bool { return b.real.HasPool(key) }

func (b *shadowBudget) PoolLeft(key coreResources.ResourceKey) int {
	return b.real.PoolLeft(key) - b.spent[key]
}

func (b *shadowBudget) SpendPool(key coreResources.ResourceKey, n int) { b.spent[key] += n }
