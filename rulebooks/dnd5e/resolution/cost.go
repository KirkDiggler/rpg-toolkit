// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"fmt"
	"maps"
	"slices"

	coreCombat "github.com/KirkDiggler/rpg-toolkit/core/combat"
	generic "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster"
)

// Cost is what an interaction costs the actor who declared it, compiled.
//
// It is DATA, and under R2 that is what lets it exist at all. A gate resolution
// consulted would be the first capability this package reads rather than
// carries; a price it is handed is a struct field, and the difference is the
// whole reason the economy needed no vocabulary change to arrive
// (docs/ideas/session-sdk/economy-gate.md).
//
// The price is compiled ABOVE this package, by whoever knows what a fighter is
// — character.CostOfAttack and character.CostOfStrike today. By the time a
// profile reaches the door the class table is gone, and a level-5 fighter's
// Attack action is indistinguishable from a level-1 fighter's except in the
// number it banks.
//
// A nil *Cost is a free action: nothing is looked up, nothing is refreshed, and
// nothing is charged. That is the shipped semantics of the gate one layer down
// ("a machine maybe doesn't have a cost and that's okay"), and it is what every
// Resolve in this package did before the door existed. A machine held to a
// description's price that charges something is the exception: sent nil, it
// is refused ([Input.validateDescribedPrice], rpg-project#2035), since free
// would be its price unchecked.
type Cost struct {
	// PayerID names the participant whose sheet is charged. REQUIRED whenever a
	// cost is present — a price nobody pays is a free action wearing a cost's
	// clothes, and nothing downstream would ever say so.
	//
	// It names a CHARACTER in the cast or a MONSTER, and each is charged through
	// its own sheet by the one gate (combat.Pay): a monster's sheet holds an
	// action, a bonus action and a reaction for its turn, and the price is paid
	// from them all or none. A monster has no pools, so a price naming one is
	// refused whole unless a second budget owns it. Changed 2026-11-26 with
	// rpg-project#1131 (an NPC's turn is owned by its sheet, as a player's is):
	// the door used to charge a monster one reaction and nothing else.
	PayerID string `json:"payer_id"`

	// Profile is the price, compiled. Nil charges a character or a monster
	// nothing.
	Profile *combat.SpendProfile `json:"profile"`

	// SpellTurn identifies the active creature's turn for a costed cast, even
	// when Profile is nil (a free spell). Required for casts; unused by other
	// machines. It must distinguish encounters and successive creature turns.
	// This does not refresh resources: Turn separately controls that operation.
	//
	// Never marshalled: a pause's price never refreshes a turn.
	SpellTurn string `json:"-"`

	// Turn is the turn the payer is acting in, so a bank left over from an
	// earlier one can be refilled before it is charged. Nil refreshes nothing
	// and charges the bank exactly as it was stored.
	//
	// Nil is a legal statement rather than a missing capability, and the
	// difference from rpg-toolkit#1033's roller is that nil INVENTS nothing.
	// THE FAILURE DIRECTION IS THE WHOLE ARGUMENT FOR ALLOWING IT: forgetting
	// this field yields refusals, never free actions. A caller who omits it
	// gets the bank exactly as stored, and once that bank is empty every ask is
	// refused — loudly, and pointing at the missing wiring. #1033's nil failed
	// the other way, quietly becoming real randomness that looked like a
	// working capability.
	//
	// What this package will not do is guess a turn — see [Turn] for why
	// neither half of one is derivable here.
	//
	// Never marshalled: a pause's price never refreshes a turn.
	Turn *Turn `json:"-"`

	// Uses is what a status's offer spends from the statuses its payer
	// holds (a status that keeps its own count), stated so a host can show
	// the whole price beside the reaction. It is stated only. The pause
	// fills it from the offer's held-status part and the resume compares it
	// with the frozen price ([samePrice]), so a use edited on the pause is
	// refused; the use itself is paid by the status's own taking, never by
	// [payAtTheDoor]. A use of a pool on the payer's own sheet (the cleric's
	// warding_flare, [status.PoolCost]) is not here: it is in
	// Profile.Pools, checked and paid at the door with the reaction.
	Uses []StatusUse `json:"uses,omitempty"`
}

// StatusUse is N of one resource of one status Holder holds, as a
// [Cost] states it.
type StatusUse struct {
	// Holder is the member who holds the status and pays the use.
	Holder string `json:"holder"`
	// Status is the status's id.
	Status string `json:"status"`
	// Resource is the status's resource spent ("uses").
	Resource string `json:"resource"`
	// N is how much of it.
	N int `json:"n"`
}

// statusUses is pool, an offer's pool half paid from holder's statuses,
// as uses in a stable order (status, then resource); nil for none.
func statusUses(holder string, pool generic.Cost) []StatusUse {
	var out []StatusUse
	for _, name := range slices.Sorted(maps.Keys(pool)) {
		for _, resource := range slices.Sorted(maps.Keys(pool[name])) {
			out = append(out, StatusUse{Holder: holder, Status: name, Resource: resource, N: pool[name][resource]})
		}
	}
	return out
}

// withUses is cost stated with uses: a copy of cost carrying them, or,
// for an offer with no turn part, a price payer pays nothing at the door
// but the uses it states. A nil cost with no uses stays nil.
func withUses(cost *Cost, payer string, uses []StatusUse) *Cost {
	if len(uses) == 0 {
		return cost
	}
	stated := &Cost{PayerID: payer}
	if cost != nil {
		copied := *cost
		stated = &copied
	}
	stated.Uses = uses
	return stated
}

// reactionCost is the one reaction price table: one reaction. What an
// offer spends of a status's own count is stated beside the price
// ([Cost.Uses]); what it spends of a pool on the payer's sheet is in the
// price's Profile.Pools ([offerCost]). Every reaction a machine takes
// without asking comes from here — the price stays resolution's rule.
func reactionCost(payer string) *Cost {
	return &Cost{PayerID: payer, Profile: &combat.SpendProfile{Slots: map[coreCombat.ActionType]int{coreCombat.ActionReaction: 1}}}
}

// Turn is which turn the payer is acting in, and what a fresh one grants them.
//
// It is not initiative order and not the encounter's clock: it is the marker
// character.RefreshForTurn compares against the economy stored on the sheet.
// An economy filed under any other number is stale and gets replaced with a
// full one; filed under this one it is left exactly as it is, so a second swing
// cannot refill what the first spent. That is what makes the refresh safe to
// ask for at every door rather than exactly once at a turn boundary nobody
// announces.
//
// BOTH HALVES ARE SUPPLIED BECAUSE NEITHER IS DERIVABLE HERE, and the
// derivations that look available are wrong:
//
//   - The world carries no per-character turn number. [Input.World] holds
//     per-bubble rounds (clock.TurnData's Order, ActiveIdx and Round), and a
//     member on the world clock has no bubble at all. Turning that into a turn
//     number would be this package deciding what a turn is.
//   - character.Character's own speed accessor answers the BASE walking speed,
//     before conditions have their say, while the refresh wants the speed a
//     turn actually seeds. Reading it here would put a right-looking wrong
//     number on every hasted, slowed or unarmored-moving sheet — the shape of
//     failure rpg-toolkit#1033 exists to remember.
type Turn struct {
	// Number is the turn being acted in. An economy stored under any other
	// number is stale.
	Number int

	// Speed is the movement a fresh turn seeds, in feet — the payer's speed
	// after whatever conditions have to say about it, which the caller computes.
	//
	// The turns this package seeds itself (a turn start and a fight's
	// entrant, [NewBoundary]) read the speed the statuses give
	// ([Participants.speed]). A turn seeded through Speed takes the caller's
	// number, and the session supplies the race's: the two disagree for an
	// exhausted or unarmored-moving sheet until Speed is filled at the door
	// from the same read (rpg-project#2072).
	Speed int
}

// validate reports whether this cost names a price somebody could be charged.
//
// It runs with the rest of [Input.Validate], before the world is loaded and
// before a sheet is attached, because a malformed price is a caller or a
// content defect rather than an actor who ran out — and the two must not reach
// a client as the same refusal.
//
// What it deliberately does not require is a price at all. A nil cost reaches
// this method and leaves it legal, and so does a nil profile: both are free
// actions, which is the gate's shipped semantics one layer down rather than a
// default invented at this seam.
func (c *Cost) validate() error {
	if c == nil {
		return nil
	}

	if c.PayerID == "" {
		return fmt.Errorf("%w: no payer named", ErrBadCost)
	}

	if err := c.Profile.Validate(); err != nil {
		// Both are wrapped: this package's sentinel is what a caller matches on,
		// and the gate's own structured error is what says which key was wrong.
		return fmt.Errorf("%w: %w", ErrBadCost, err)
	}

	return nil
}

// payAtTheDoor charges the actor after pure machine preflight and before the
// first yielded step runs.
//
// This is the runner's enforcement point. Machine.Start has already validated
// the interaction without publishing, rolling, spending, or mutating; every
// executable step runs only after this payment and is never told whether the
// swing cost an action or nothing. That preserves the ignorance the ruling asks
// for because price was answered by whoever compiled the profile one layer up.
//
// The order inside is not arbitrary:
//
//   - The payer is found FIRST. A cost naming somebody who cannot be charged is
//     a caller defect, and it should not refill anybody's bank on its way to
//     being refused.
//   - The refresh comes NEXT, for a character only, because a bank left over from an earlier turn has
//     to be full before it is asked to pay. It is safe to ask at every door: an
//     economy already filed under this turn is left exactly as it is, so a
//     second swing cannot refill what the first one spent.
//   - The charge comes LAST, and it is all-or-none by the gate's own
//     construction — a bonus strike that needs a bonus action and a ki point
//     cannot take the action and then discover there is no ki.
func payAtTheDoor(ctx context.Context, cost *Cost, cast *Participants) error {
	return payAtTheDoorFrom(ctx, cost, nil, cast)
}

// payAtTheDoorFrom is payAtTheDoor with a second budget the payer does not
// own: the pools the budget owns are paid from it and everything else from the
// payer, in one payment. A nil budget is exactly payAtTheDoor. Only the
// opening payment of an interaction passes one; a frozen reaction's cost, a
// movement, an equip and a contest's reaction never do.
func payAtTheDoorFrom(ctx context.Context, cost *Cost, budget combat.PoolSource, cast *Participants) error {
	if cost == nil {
		return nil
	}

	ch, mon, err := payerFor(cast, cost.PayerID)
	if err != nil {
		return err
	}
	if err := cannotAct(cast, cost); err != nil {
		return err
	}

	if mon != nil {
		// A monster is charged through the same gate a character is: its own
		// sheet pays its action, bonus action or reaction, all of a profile or
		// none, and a second budget pays the pools it owns. A nil profile
		// charges nothing.
		//
		// NO REFRESH HERE. Cost.Turn is a character's marker, compared with the
		// number its sheet is filed under. A monster's sheet gives its turn
		// back at its own turn start, so a Turn on a monster's cost is ignored
		// rather than refilling what the monster spent.
		if payErr := combat.Pay(combat.WithPools(mon, budget), cost.Profile); payErr != nil {
			return fmt.Errorf("%w: %q: %w", ErrCannotPay, cost.PayerID, payErr)
		}
		cast.paid = cost.Profile

		return nil
	}

	if cost.Turn != nil {
		if _, refreshErr := ch.RefreshForTurn(ctx, &character.RefreshForTurnInput{
			TurnNumber: cost.Turn.Number,
			Speed:      cost.Turn.Speed,
		}); refreshErr != nil {
			return fmt.Errorf("resolution: refresh %q for turn %d: %w",
				cost.PayerID, cost.Turn.Number, refreshErr)
		}
	}

	profile, err := measuredAtSpeed(cast, cost)
	if err != nil {
		return err
	}

	// One payment: the budget pays the pools it owns, the character the rest,
	// and the gate checks every part before it spends any.
	if err := combat.Pay(combat.WithPools(ch, budget), profile); err != nil {
		return fmt.Errorf("%w: %q: %w", ErrCannotPay, cost.PayerID, err)
	}
	cast.paid = profile

	return nil
}

// payForMachine enforces casting rules at the runner's payment boundary.
// Both arms ask whether the payer can act ([cannotAct]) before anything is
// spent: any machine's through [payAtTheDoorFrom], a cast's on its own,
// ahead of its refresh and [character.Character.PaySpell].
// Classification comes from the machine's cloned definition, never from a
// second caller-authored copy in the price. Nil Cost retains the explicitly
// ungated mechanical-resolution API; a free combat spell supplies a Cost with
// a nil Profile so that its casting history is still recorded.
func payForMachine(
	ctx context.Context, cost *Cost, budget combat.PoolSource, machine Machine, cast *Participants,
) error {
	spell, ok := machine.(*castMachine)
	if !ok || cost == nil {
		return payAtTheDoorFrom(ctx, cost, budget, cast)
	}
	if budget != nil {
		return fmt.Errorf("%w: a spell's cost cannot be paid from a second budget", ErrBadCost)
	}
	if spell.profile.Casting == nil {
		return fmt.Errorf("%w: spell casting classification is required", ErrBadCost)
	}
	// Check declaration completeness before refreshing any economy.
	if _, err := (combat.SpellTurnState{}).AfterCast(cost.SpellTurn, *spell.profile.Casting); err != nil {
		return fmt.Errorf("%w: %w", ErrBadCost, err)
	}
	payer, mon, err := payerFor(cast, cost.PayerID)
	if err != nil {
		return err
	}
	if mon != nil {
		return fmt.Errorf("%w: %q is a monster, and a monster's casts are not priced at this door",
			ErrNoPayer, cost.PayerID)
	}
	// The cast's own door asks what every door asks of a price that acts.
	if err := cannotAct(cast, cost); err != nil {
		return err
	}
	if cost.Turn != nil {
		if _, err := payer.RefreshForTurn(ctx, &character.RefreshForTurnInput{
			TurnNumber: cost.Turn.Number, Speed: cost.Turn.Speed,
		}); err != nil {
			return err
		}
	}
	if err := payer.PaySpell(character.SpellPayment{
		Turn: cost.SpellTurn, Casting: *spell.profile.Casting, Price: cost.Profile,
	}); err != nil {
		return fmt.Errorf("%w: %q: %w", ErrCannotPay, cost.PayerID, err)
	}
	return nil
}

// payerFor finds the sheet a cost is charged to: a character or a monster,
// both of which answer the gate as a [combat.Ledger].
//
// The concrete character comes back rather than a combat.Ledger, and both
// reasons matter: the refresh is a character's own verb, and a nil *Character
// inside a non-nil interface would sail past the gate's nil check as a ledger
// that exists and answers nothing. Exactly one of the two sheets is non-nil
// on success.
func payerFor(cast *Participants, id string) (*character.Character, *monster.Monster, error) {
	if ch, ok := cast.Character(id); ok {
		return ch, nil, nil
	}

	if mon, ok := cast.Monster(id); ok {
		return nil, mon, nil
	}

	return nil, nil, fmt.Errorf("%w: %q was not passed in", ErrNoPayer, id)
}

// checkBudgetHasCost is the one refusal of a second budget with no cost to
// pay: [Input.Validate] and [Pay] both call it, so they cannot drift.
func checkBudgetHasCost(cost *Cost, budget combat.PoolSource) error {
	// A budget pays part of a cost; with no cost it would be silently ignored.
	if budget != nil && cost == nil {
		return fmt.Errorf("%w: a budget was named with no cost to pay", ErrBadCost)
	}

	return nil
}

// measuredAtSpeed is cost's price with what it banks measured in speeds
// ([combat.SpendProfile.GrantsInSpeeds], a Dash's one speed of movement)
// filled from its character payer's speed now: the speed its statuses give
// ([Participants.speed]: Unarmored Movement, an exhaustion's halving), the
// same read a turn's movement is seeded from (rpg-project#2072). A price
// measured in nothing is returned as it is. A monster's price is never
// filled here: its movement is not on its sheet, and the gate refuses a
// measure nobody filled.
//
// Errors: a speed that cannot be read ([ErrBadStep]), nothing paid.
func measuredAtSpeed(cast *Participants, cost *Cost) (*combat.SpendProfile, error) {
	if cost.Profile == nil || len(cost.Profile.GrantsInSpeeds) == 0 {
		return cost.Profile, nil
	}
	speed, err := cast.speed(cost.PayerID)
	if err != nil {
		return nil, fmt.Errorf("resolution: %q's price banks its speed: %w", cost.PayerID, err)
	}
	measured, err := cost.Profile.AtSpeed(speed.Feet)
	if err != nil {
		return nil, fmt.Errorf("%w: %q: %w", ErrCannotPay, cost.PayerID, err)
	}
	return measured, nil
}
