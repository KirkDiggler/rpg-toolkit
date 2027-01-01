// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/armor"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/saves"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// reacting_taken_away_test.go proves the reaction offers ask "react"
// (rpg-toolkit#3302's hard condition): a holder of a status that takes
// reacting away, and leaves acting, is offered no reaction and pays none
// at any door. The status is the rulebook's turned (the cleric's Turn
// Undead), the only one that says so today; nothing here is named for it.

// turnedBy is turned as giver gives it.
func turnedBy(giver string) status.Data {
	return status.Data{ID: "turned", Link: "turn-1", With: map[string]any{status.GiverHole: giver}}
}

// TestATurnedReactorIsOfferedNoOpportunityAttack: the ally, one reaction
// left, holds turned; the hero leaves its reach. The opportunity attack's
// offer is put to nobody and the ally's reaction is untouched. Catches:
// the reaction price asking only "act" (the offer is put and taken).
func (s *MoveStatusTestSuite) TestATurnedReactorIsOfferedNoOpportunityAttack() {
	swings := &everyoneSwings{}
	cast := s.cast()
	cast[1] = s.fighting(allyID, 1, turnedBy(courierClericID))
	out, err := s.run(s.step(swings), cast...)
	s.Require().NoError(err)

	s.Empty(swings.asked, "a creature that cannot react is asked nothing")
	s.Empty(s.moved(out).Reactions)
	s.Equal(-1, reactionsOf(out, allyID), "the ally's sheet was not touched")
}

// TestATurnedProtectorImposesNothing: Protection is a reaction offer; its
// holder, beside the target and holding turned, is not offered it, so the
// attack keeps its one die and the protector its reaction. Catches: a
// status reaction offer priced without asking "react".
func (s *StrikeCourierTestSuite) TestATurnedProtectorImposesNothing() {
	protector := s.reacting(courierClericID, status.Data{ID: "fighting_style_protection"}, turnedBy(allyID))
	protector.Character.Inventory = []character.InventoryItemData{{Type: shared.EquipmentTypeArmor, ID: armor.Shield, Quantity: 1}}
	protector.Character.EquipmentSlots = character.EquipmentSlots{character.SlotOffHand: armor.Shield}
	s.at[courierClericID] = spatial.Position{X: 2, Y: 2}

	s.roll(16, 1)
	o, out := s.strikeAt(s.strike(), s.member(heroID), s.member(allyID), protector)
	s.Equal(16, o.Roll, "not offered: no lower die")
	s.NotEqual(0, reactionsOf(out, courierClericID), "nor its reaction spent")
}

// TestATurnedFlarerIsNotOffered: Warding Flare, five cells off with a use
// left, is not offered to its holder while it holds turned. Catches: the
// same, for an offer that also spends a pool.
func (s *StrikeCourierTestSuite) TestATurnedFlarerIsNotOffered() {
	in := s.strike()
	in.Definition = javelin()
	s.at[heroID] = spatial.Position{X: 6, Y: 2}
	s.roll(16, 1)
	flarer := pooled(s.reacting(allyID, status.Data{ID: "warding_flare"}, turnedBy(courierClericID)), flareUses, 1)
	o, out := s.strikeAt(in, s.member(heroID), flarer, s.member(courierClericID))
	s.Equal(16, o.Roll, "not offered")
	s.NotEqual(0, reactionsOf(out, allyID), "nor its reaction spent")
}

// TestATurnedTargetDoesNotPayAMovesReaction: Dissonant Whispers' flight
// costs the target its reaction; a target holding turned, a reaction slot
// left, cannot pay it, so the move is described and not taken and the
// slot is kept. The spell's damage is swapped for a harmless giving: turned ends
// when its holder is hurt, so the real spell's damage frees it before the
// flight (which then pays, rightly). Catches: the cast's move reading only
// the sheet's slot (it then charges the reaction at the door).
func (s *CastStatusTestSuite) TestATurnedTargetDoesNotPayAMovesReaction() {
	party := s.party(nil)
	party[0].Character.ActionEconomy = &character.ActionEconomyData{TurnNumber: 1, ReactionsRemaining: 1}
	party[0].Character.Statuses = append(party[0].Character.Statuses, turnedBy(courierClericID))
	d := s.definition(spells.DissonantWhispers)
	d.Cast.Damage = nil
	d.Cast.Save.OnSuccess = saves.Negated
	d.Cast.Effects = append(d.Cast.Effects, combatActions.CastEffect{
		Recipient: combatActions.CastRecipientTarget, Status: &combatActions.StatusGiving{ID: "marker"},
	})
	out, err := s.castDefined(d, "whisper-1", []string{heroID}, "", facedRoller{d20: 2, other: 1}, party...)
	s.Require().NoError(err)
	target := s.castOf(out).Targets[0]
	var moves []ImposedEffect
	for _, a := range target.Applied {
		if a.Kind == ImposedMove {
			moves = append(moves, a)
		}
	}
	s.Require().NotEmpty(moves, "the flight is described")
	s.Equal(combatActions.PaysReaction, moves[0].Move.Pays)
	s.Equal(noReactionToSpend, moves[0].NotTaken)
	if sheet := s.sheetOf(out, heroID); sheet != nil && sheet.ActionEconomy != nil {
		s.Equal(1, sheet.ActionEconomy.ReactionsRemaining, "the slot is kept")
	}
}

// TestATurnedSaverDoesNotPayAContestsMove: a contest with no damage (it
// gives prone) whose failed save moves the saver away at a reaction's price; the saver holds
// turned and a reaction slot, so the move is recorded as not taken and the
// slot kept. Catches: the contest's price reading only the sheet's slot
// (it then charges the reaction at the door and the whole contest fails).
func (s *ContestDamageTestSuite) TestATurnedSaverDoesNotPayAContestsMove() {
	saver := s.saver(14)
	saver.ActionEconomy = reacting(1)
	saver.Statuses = append(saver.Statuses, turnedBy(bardID))
	machine := NewContest(&ContestInput{
		Gate: mockeryGate(), SaverID: heroID, Cause: mockedCause(), SourceName: mockeryName,
		Roller: facedRoller{d20: straightRoll, other: psychicFace}, Statuses: prone(),
		Move: &MoveDirective{Policy: combatActions.MoveAway, AnchorID: bardID, Speed: true, Pays: combatActions.PaysReaction},
	})
	out, err := s.resolve(saver, machine, nil, nil)
	s.Require().NoError(err)

	outcome := s.outcome(out)
	s.Require().False(outcome.Succeeded)
	var moves []ImposedEffect
	for _, a := range outcome.Imposed {
		if a.Kind == ImposedMove {
			moves = append(moves, a)
		}
	}
	s.Require().NotEmpty(moves, "the move is recorded")
	s.Equal(noReactionToSpend, moves[0].NotTaken)
}

// TestATurnedHeroStillActs: turned takes reacting away and leaves acting,
// so Rage's bonus action is paid and she rages. Catches: reacting asked of
// every acting price, or a Cannot react read as a Cannot act.
func (s *ActivateStatusTestSuite) TestATurnedHeroStillActs() {
	out, err := s.rage(s.fixtures.barbarian(2), "rage-1", turnedBy(courierClericID))
	s.Require().NoError(err)
	s.Contains(s.holds(out, heroID), "raging")
}

// doorProbe pays cost at the one door and is done.
type doorProbe struct{ cost *Cost }

func (p doorProbe) Start(ctx context.Context, cast *Participants) (Step, error) {
	if err := payAtTheDoor(ctx, p.cost, cast); err != nil {
		return nil, err
	}
	return Done{Outcome: captureOutcome{}}, nil
}

// TestAReactionPriceIsRefusedAtTheDoorByName: the one door's refusal of a
// reaction to a creature that cannot react names the status, wrapped as
// every payment refusal is, and not as acting. Catches: a refusal that
// loses its reason, or reads reacting as acting.
func (s *CourierTestSuite) TestAReactionPriceIsRefusedAtTheDoorByName() {
	hero := s.member(heroID, turnedBy(courierClericID))
	hero.Character.ActionEconomy = &character.ActionEconomyData{TurnNumber: 1, ActionsRemaining: 1, ReactionsRemaining: 1}
	_, err := s.resolve(doorProbe{cost: reactionCost(heroID)}, hero, s.member(allyID), s.member(courierClericID))
	s.Require().ErrorIs(err, ErrCannotPay)
	s.Require().ErrorIs(err, ErrCannotReact)
	s.NotErrorIs(err, ErrCannotAct)
	s.ErrorContains(err, "turned")
}
