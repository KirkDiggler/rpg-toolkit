// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"errors"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// WieldAttacksInput is a character's saved sheet and the attack definitions
// a host holds for it, to be wielded the way a strike will wield them.
type WieldAttacksInput struct {
	// Character is the sheet as the host stored it, the one whose statuses
	// wield the attacks. A record, as [ProjectCharacterInput.Character] is.
	Character *character.Data

	// Game is the game's statuses, built by the host's session. REQUIRED: a
	// call with none is refused ([ErrNoGame]).
	Game *status.Game

	// Definitions are the attacks to wield, any the host holds for this
	// character: a hand's ([character.AssembleAttack]), a granted attack's
	// (the Martial Arts bonus strike, Frenzy's bonus attack, a capacity
	// row's), each as its own assembly compiled it. Not slots: a granted
	// attack has no slot to name. A definition with no attack is handed
	// back as it came.
	Definitions []combatActions.Definition
}

// WieldedAttack is one definition as the strike will roll it, or why it
// cannot be swung. Exactly one of the two is meaningful: Refused nil means
// Definition is wielded; Refused set means the statuses refuse the swing
// and Definition is the one handed in, unchanged, so a host can still name
// the row it refuses.
type WieldedAttack struct {
	// Definition is the attack as the wielder's statuses wield it: the die
	// ([status.Use.DamageDice]), the ability and the bonus that follows it,
	// the same answer a strike swings ([wieldedAttack]).
	Definition combatActions.Definition

	// Refused is why the statuses refuse this attack, in the refusal's own
	// words: two statuses offering different abilities or dice
	// ([status.ErrUseConflict]), or a status reading a number the wielder
	// does not have ([status.ErrNoNumber]). The same error a strike with
	// this definition is refused with. Nil when wielded.
	Refused error
}

// WieldAttacksOutput is every definition handed in, wielded or refused, in
// the order handed in.
type WieldAttacksOutput struct {
	// Attacks has one entry per [WieldAttacksInput.Definitions], in order.
	Attacks []WieldedAttack
}

// WieldAttacks wields each definition the way a strike will
// (rpg-project#2061): the character's held statuses are asked Wield for it
// and what they answer changes its die, ability and bonus. It is the one
// decision a host describes an attack from, so the row a player reads, the
// sheet's weapon line ([ProjectCharacterOutput.Equipment]) and the dice a
// strike rolls cannot disagree: all of them read [wieldedAttack]. A host
// describes from the result and derives nothing.
//
// It reads the sheet the way [ProjectCharacter] does, a cast of one with no
// world ([projectionCast]), changes nothing and writes nothing back.
//
// An attack the statuses refuse is not an error: it comes back with its
// reason on [WieldedAttack.Refused], so one refused attack never fails the
// caller's other rows.
//
// Errors: [ErrNilInput]; what [ProjectCharacter] refuses of the record and
// the game; any other refusal [wieldedAttack] makes (a Use naming an
// ability the wielder has no modifier for, dice the rulebook cannot read).
func WieldAttacks(ctx context.Context, in *WieldAttacksInput) (*WieldAttacksOutput, error) {
	if in == nil {
		return nil, ErrNilInput
	}
	surf := newSurface(events.NewEventBus())
	ctx, cast, ch, err := projectionCast(ctx, surf, in.Game, in.Character)
	if err != nil {
		return nil, err
	}
	out := &WieldAttacksOutput{Attacks: make([]WieldedAttack, 0, len(in.Definitions))}
	var wieldErr error
	for _, definition := range in.Definitions {
		wielded, refused, err := wieldOne(cast, ch.GetID(), definition)
		if err != nil {
			wieldErr = err
			break
		}
		out.Attacks = append(out.Attacks, WieldedAttack{Definition: wielded, Refused: refused})
	}
	if tearErr := surf.teardown(ctx); tearErr != nil {
		return nil, errors.Join(wieldErr, fmt.Errorf("resolution: teardown: %w", tearErr))
	}
	if wieldErr != nil {
		return nil, fmt.Errorf("resolution: wield attacks for %q: %w", ch.GetID(), wieldErr)
	}
	return out, nil
}

// wieldOne is definition as wielder's statuses wield it ([wieldedAttack]),
// the one function the projection's actions ([wieldAll]), its weapon line
// and [WieldAttacks] read, beside the strike that calls [wieldedAttack]
// itself. A definition with no attack comes back as it came. A refusal
// that costs the attack and not the caller (a conflict between statuses
// over the swing, [status.ErrUseConflict], or a number the wielder does not
// have, [status.ErrNoNumber]) is refused, with definition handed back
// unchanged; this is where that decision is made, and the error only names
// the fact.
//
// Errors: any other refusal [wieldedAttack] makes.
func wieldOne(
	cast *Participants, wielder string, definition combatActions.Definition,
) (wielded combatActions.Definition, refused, err error) {
	if definition.Attack == nil {
		return definition, nil, nil
	}
	attack, err := wieldedAttack(cast, wielder, definition)
	if errors.Is(err, status.ErrUseConflict) || errors.Is(err, status.ErrNoNumber) {
		return definition, err, nil
	}
	if err != nil {
		return combatActions.Definition{}, nil, err
	}
	definition.Attack = attack
	return definition, nil, nil
}
