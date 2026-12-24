// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"encoding/json"

	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resources"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// castPriced is the cleric's cast of Bless under app, paid with its
// action and its slot on spell turn "turn-1", over cast, the cleric
// given a fresh turn's economy and two first-level slots to pay from.
func (s *CastStatusTestSuite) castPriced(app string, cast ...Participant) (*Output, error) {
	d := spells.CastDefinition(spells.CastDefinitionInput{Spell: spells.Bless, SpellSaveDC: castStatusDC, SpellAttackBonus: 5})
	s.Require().NotNil(d)
	machine, err := NewAction(&ActionInput{
		ApplicationID: app, Definition: *d, AttackerID: courierClericID,
		TargetIDs: []string{heroID, allyID}, Roller: dice.NewRoller(), StaleTargetPolicy: StaleTargetRefuse,
	})
	s.Require().NoError(err)
	for _, p := range cast {
		if p.Character != nil && p.Character.ID == courierClericID {
			p.Character.ActionEconomy = &character.ActionEconomyData{
				TurnNumber: 1, ActionsRemaining: 1, BonusActionsRemaining: 1, ReactionsRemaining: 1, MovementRemaining: 30,
			}
			p.Character.Resources = map[coreResources.ResourceKey]character.RecoverableResourceData{
				resources.SpellSlotLevel1: {Current: 2, Maximum: 2, ResetType: coreResources.ResetLongRest},
			}
		}
	}
	return Resolve(s.ctx, &Input{
		World: s.scenes.world(), Participants: cast, Machine: machine, Game: s.scenes.game,
		Cost: &Cost{PayerID: courierClericID, Profile: d.Cost, SpellTurn: "turn-1"},
		Capabilities: encounter.Capabilities{
			Initiative: orderAsGiven{}, Driver: passDriver{}, Participation: everyoneParticipates{},
			Sight: everyoneSeesTheWholeMap{}, Equipment: noHandsAreObserved{}, Conditions: noHandsAreObserved{},
			Sheets: noSheetsAsked{}, Roller: dice.NewRoller(), Actors: Actors,
		},
	})
}

// TestAnAsleepCasterCannotPayForACast: a cast's price is paid at its own
// door ([payForMachine]'s cast arm, through PaySpell), which asked nobody
// whether the caster can act: an asleep cleric cast Bless and spent her
// action. She is refused as any actor who cannot act is (ErrCannotPay,
// ErrCannotAct, naming asleep), before anything is spent; awake, the same
// priced cast goes through.
func (s *CastStatusTestSuite) TestAnAsleepCasterCannotPayForACast() {
	var site map[string]json.RawMessage
	s.Require().NoError(json.Unmarshal([]byte(castStatusSite), &site))
	compiled, err := status.CompileStatus(&status.CompileInput{ID: "asleep", Status: json.RawMessage(asleepSiteStatus)})
	s.Require().NoError(err)
	for id, raw := range compiled.Site {
		site[id] = raw
	}
	game, err := status.NewGame(&status.GameInput{Rulebook: status.Rulebook(), Site: site})
	s.Require().NoError(err)
	s.scenes.game = game

	asleep := []Participant{s.scenes.member(heroID), s.scenes.member(allyID),
		s.scenes.member(courierClericID, status.Data{ID: "marker"}, status.Data{ID: "asleep"})}
	out, err := s.castPriced("bless-1", asleep...)
	s.Require().ErrorIs(err, ErrCannotPay)
	s.Require().ErrorIs(err, ErrCannotAct)
	s.ErrorContains(err, "asleep")
	s.Nil(out)

	out, err = s.castPriced("bless-1", s.party(nil)...)
	s.Require().NoError(err, "awake, she casts and pays")
	s.blessHeld(out, true, "as cast awake")
}
