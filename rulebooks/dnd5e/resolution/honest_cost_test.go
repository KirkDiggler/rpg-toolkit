// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
)

// honest_cost_test.go: the one fixture that pays a priced description's
// price for a scene that is about something else (rpg-project#2035). A
// description whose price charges something is refused with no cost, so a
// scene that casts Bless to test what Bless gives pays for Bless the way a
// session door does: its actor names itself payer, the payment is the
// description's own price, and the actor's sheet holds what that price
// spends. Scenes that test the payment itself build their cost by hand and
// are left alone.

// resolvePaid is [Resolve] for a scene: in with [paidHonestly] applied.
func resolvePaid(ctx context.Context, in *Input) (*Output, error) {
	return Resolve(ctx, paidHonestly(in))
}

// paidHonestly is in, paid for when it would otherwise be refused for
// carrying no payment: a machine held to a description's price that
// charges something, sent no cost. The cost names the machine's actor as
// payer and is a copy of the price; for a cast it names the actor's first
// turn ([Cost.SpellTurn]). The actor's sheet is made able to pay and no
// more: an actor out of a fight is put in its first turn with a fresh
// action economy, and for each pool the price spends that it holds too
// little of, it gains exactly enough. A scene's own economy and resources
// are kept where they suffice. Any other input is
// returned as it is.
func paidHonestly(in *Input) *Input {
	if in == nil || in.Cost != nil {
		return in
	}
	priced, ok := in.Machine.(describedPriced)
	if !ok {
		return in
	}
	_, price, held := priced.describedPrice()
	if !held || !chargesSomething(price) {
		return in
	}
	payer, spellTurn := describedActor(in.Machine)
	sheet := characterIn(in.Participants, payer)
	if sheet == nil {
		return in
	}
	for key, n := range price.Pools {
		have := sheet.Resources[key]
		if have.Current >= n {
			continue
		}
		if sheet.Resources == nil {
			sheet.Resources = map[coreResources.ResourceKey]character.RecoverableResourceData{}
		}
		sheet.Resources[key] = character.RecoverableResourceData{Current: n, Maximum: max(n, have.Maximum)}
	}
	if sheet.ActionEconomy == nil {
		sheet.ActionEconomy = &character.ActionEconomyData{
			TurnNumber: 1, ActionsRemaining: 1, BonusActionsRemaining: 1, ReactionsRemaining: 1, MovementRemaining: 30,
		}
	}
	paid := *in
	paid.Cost = &Cost{PayerID: payer, Profile: combatActions.CloneSpendProfile(price)}
	if spellTurn {
		paid.Cost.SpellTurn = "run/1/" + payer
	}
	return &paid
}

// describedActor is who uses a priced machine, and whether it is a cast
// (whose payment names its turn).
func describedActor(m Machine) (string, bool) {
	switch m := m.(type) {
	case *castMachine:
		return m.casterID, true
	case *effectMachine:
		return m.actorID, false
	case *giftMachine:
		return m.actorID, false
	}
	return "", false
}

// characterIn is id's sheet among cast, or nil.
func characterIn(cast []Participant, id string) *character.Data {
	for _, p := range cast {
		if p.Character != nil && p.Character.ID == id {
			return p.Character
		}
	}
	return nil
}

// TestPaidHonestlyPaysOnlyAPriceNobodyPaid: the fixture adds a cost only
// where the door would refuse the call for carrying none, and the cost it
// adds is the price exactly, paid by the actor. Catches: the fixture
// paying for calls that carry their own cost or for a free description,
// or paying another price.
func TestPaidHonestlyPaysOnlyAPriceNobodyPaid(t *testing.T) {
	d := spells.CastDefinition(spells.CastDefinitionInput{Spell: spells.Bless})
	require.NotEmpty(t, d.Cost.Pools, "Bless spends a slot")
	machine, err := NewAction(&ActionInput{ApplicationID: "bless-1", Definition: *d, AttackerID: courierClericID, TargetIDs: []string{heroID},
		StaleTargetPolicy: StaleTargetRefuse})
	require.NoError(t, err)
	cleric := &character.Data{ID: courierClericID}
	in := &Input{Machine: machine, Participants: []Participant{{Character: cleric}}}

	paid := paidHonestly(in)
	require.NotSame(t, in, paid, "a priced cast sent nothing is paid for")
	require.Nil(t, in.Cost, "the caller's input is not changed")
	require.Equal(t, courierClericID, paid.Cost.PayerID)
	require.Empty(t, d.Cost.Differs(paid.Cost.Profile), "the payment is the price")
	require.Equal(t, "run/1/"+courierClericID, paid.Cost.SpellTurn)
	require.NotNil(t, cleric.ActionEconomy, "the caster is put in a turn to pay from")
	for key, n := range d.Cost.Pools {
		require.Equal(t, n, cleric.Resources[key].Current, "the caster holds what the price spends")
	}

	own := &Input{Machine: machine, Participants: in.Participants, Cost: &Cost{PayerID: heroID, Profile: &combat.SpendProfile{}}}
	require.Same(t, own, paidHonestly(own), "a call carrying its own cost is left alone")

	free := *d
	free.Cost = &combat.SpendProfile{}
	freeMachine, err := NewAction(&ActionInput{ApplicationID: "bless-2", Definition: free, AttackerID: courierClericID,
		TargetIDs: []string{heroID}, StaleTargetPolicy: StaleTargetRefuse})
	require.NoError(t, err)
	unpaid := &Input{Machine: freeMachine, Participants: in.Participants}
	require.Same(t, unpaid, paidHonestly(unpaid), "a description whose price charges nothing runs with none")
}
