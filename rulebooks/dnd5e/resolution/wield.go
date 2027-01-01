// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"errors"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/events"
	generic "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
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
// cannot be swung. Exactly one of the two is meaningful: Refused empty
// means Definition is wielded and Bonuses are what its rolls add; Refused
// set means the statuses refuse the swing, Definition is the one handed
// in, unchanged, so a host can still name the row it refuses, and Bonuses
// is empty.
type WieldedAttack struct {
	// Definition is the attack as the wielder's statuses wield it: the die
	// ([status.Use.DamageDice]), the ability and the attack bonus that
	// follows the ability's modifier ([wieldedAttack]). What statuses add
	// at the roll is not in it: that is Bonuses.
	Definition combatActions.Definition

	// Bonuses are what the wielder's own statuses add when this attack is
	// rolled, whatever the target and whatever the roll: Archery's +2 to
	// hit, Rage's and Dueling's +2 damage, Two-Weapon Fighting's off-hand
	// modifier. They are the row's promise before the roll, decided by
	// [heldBonuses]; the strike does not read them. At the roll the strike
	// adds what its own hearing fires, and the two agree because the same
	// effects are filled with the same numbers, not because one is a copy
	// of the other. What depends on the target or the roll (Sneak Attack,
	// a Dodging target, a critical) is never here: it is decided at the
	// strike. In the order the statuses are held.
	Bonuses []WieldedBonus

	// Refused is why the statuses refuse this attack, in the shape every
	// refused step is told in ([RefusedStep]: the held copy's title, the
	// step in words, why), one per held copy that refuses it, so a host
	// shows [RefusalWords], branches on RefusedFor, and parses no error. Three refusals land
	// here:
	//   - two statuses offering different abilities or dice
	//     ([status.ErrUseConflict]): one step per competing copy, each with
	//     the conflict as its why ("Martial Arts and Shillelagh both change
	//     how this weapon attacks; …");
	//   - a status reading a number the wielder does not have
	//     ([status.ErrNoNumber]): "Martial Arts …: cannot be used by this
	//     creature";
	//   - a status that cannot answer this attack because the attack does
	//     not carry a fact its when reads ([ErrStatusCannotAnswer]:
	//     Shillelagh, bound to a hand, asked about the Martial Arts bonus
	//     strike, which is made from no hand): why is the rulebook's words
	//     for the missing fact ([status.Game.WhyInWords]: "Depends on which
	//     hand holds the weapon").
	// They are the steps of the error a strike with this definition is
	// refused with. Empty when wielded.
	Refused []RefusedStep

	// RefusedFor is which refusal it is ([RefusalKind]), for a host to
	// branch on without parsing words; empty when Refused is.
	RefusedFor RefusalKind
}

// WieldedBonus is one bonus a held status adds at a wielded attack's roll.
type WieldedBonus struct {
	// Roll is the roll it is added to: [status.Attack], the attack roll,
	// or [status.Damage], the blow.
	Roll generic.Subject

	// Status is the id of the held status that adds it ("raging").
	Status string

	// Title is what a player is shown for that status ("Rage").
	Title string

	// Bonus is what it adds, its numbers filled: a flat Amount (Rage's
	// damage bonus, Two-Weapon Fighting's ability modifier), Dice, or a
	// typed part. A host shows it; [WieldedAttack.AttackBonus] and
	// [WieldedAttack.DamageBonus] total the flat amounts.
	Bonus status.Bonus
}

// AttackBonus is the attack roll's whole flat bonus as the strike adds it:
// the definition's, and every flat amount its Bonuses add to the attack
// roll. Dice a status adds (Bless's d4) are not in it; they are in Bonuses.
func (w WieldedAttack) AttackBonus() int {
	total := 0
	if w.Definition.Attack != nil {
		total = w.Definition.Attack.AttackBonus
	}
	return total + w.flat(status.Attack)
}

// DamageBonus is every flat amount the Bonuses add to the blow, typed or
// not, on top of the definition's own damage (the weapon's dice and the
// ability modifier the strike adds with them). Dice a status adds are not
// in it; they are in Bonuses.
func (w WieldedAttack) DamageBonus() int {
	return w.flat(status.Damage)
}

// flat is the flat amounts of w's Bonuses at roll, tallied as the strike
// tallies them ([status.Tally]).
func (w WieldedAttack) flat(roll generic.Subject) int {
	total := 0
	for _, b := range w.Bonuses {
		if b.Roll != roll {
			continue
		}
		t := status.Tally([]status.Bonus{b.Bonus})
		total += t.Amount
		for _, typed := range t.Typed {
			total += typed.Amount
		}
	}
	return total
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
// What the character's own statuses add at the roll whatever the target
// comes back with each attack ([WieldedAttack.Bonuses]); what depends on a
// target or on the roll stays with the strike (wield_bonus.go draws the
// line).
//
// It reads the sheet the way [ProjectCharacter] does, a cast of one with no
// world ([projectionCast]), changes nothing and writes nothing back.
//
// An attack the statuses refuse is not an error: it comes back with why on
// [WieldedAttack.Refused], so one refused attack never fails the caller's
// other rows.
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
		w, err := wieldOne(cast, ch.GetID(), definition)
		if err != nil {
			wieldErr = err
			break
		}
		out.Attacks = append(out.Attacks, w)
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
// that costs the attack and not the caller comes back as its steps
// ([refusalOf]), with definition handed back unchanged: a conflict
// between statuses over the swing ([status.ErrUseConflict]), a number the
// wielder does not have ([status.ErrNoNumber]), or a status that cannot
// answer this attack because the attack does not carry a fact its when
// reads ([ErrStatusCannotAnswer]). Each is about one attack, so one row's
// never fails another's; this is where that decision is made.
//
// Errors: any other refusal [wieldedAttack] makes.
func wieldOne(cast *Participants, wielder string, definition combatActions.Definition) (WieldedAttack, error) {
	if definition.Attack == nil {
		return WieldedAttack{Definition: definition}, nil
	}
	w, err := wieldedAttack(cast, wielder, definition)
	if kind, steps, refused := refusalOf(err); refused {
		return WieldedAttack{Definition: definition, RefusedFor: kind, Refused: steps}, nil
	}
	if err != nil {
		return WieldedAttack{}, err
	}
	definition.Attack = w.attack
	out := WieldedAttack{Definition: definition}
	for _, b := range w.held {
		bonus, _ := b.Source.Do.(status.Bonus)
		out.Bonuses = append(out.Bonuses, WieldedBonus{Roll: b.Roll, Status: b.Source.Status, Title: b.Source.Title, Bonus: bonus})
	}
	return out, nil
}
