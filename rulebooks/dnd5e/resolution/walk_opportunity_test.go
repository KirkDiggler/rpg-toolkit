// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster/monsters"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// swingsWith answers every reactor with one definition, asked to swing.
type swingsWith struct {
	definition combatActions.Definition
	asked      []string
}

func (w *swingsWith) AttackFor(reactorID string) (combatActions.Definition, ReactionAnswer) {
	w.asked = append(w.asked, reactorID)
	return w.definition, ReactionSwing
}

// TestAFinalizedFightersOpportunityAttackIsOfferedAndResolves: the dueling
// fighter, finalized through the draft, holds opportunity_attack because
// creation gave it. The catalog skeleton steps from beside her, (2,1), to
// (5,1), out of her reach: the opportunity attack is offered, taken, paid
// with her reaction, and her warhammer swings as an opportunity attack
// that hits and destroys the skeleton.
func (s *WalkTestSuite) TestAFinalizedFightersOpportunityAttackIsOfferedAndResolves() {
	fighter := s.duelingFighter()
	fighterData, err := fighter.ToData()
	s.Require().NoError(err)
	skeleton := monsters.NewSkeleton(walkSkeletonID).ToData()
	s.holdNoCondition(fighterData, skeleton)
	_, held := status.Find(fighterData.Statuses, "opportunity_attack")
	s.Require().True(held, "creation gives the reaction as a status")
	fighterData.ActionEconomy = &character.ActionEconomyData{
		TurnNumber: 1, ActionsRemaining: 1, BonusActionsRemaining: 1, ReactionsRemaining: 1, MovementRemaining: 30,
	}
	stripped, err := character.Load(s.ctx, fighterData)
	s.Require().NoError(err)
	swing, err := character.AssembleAttack(stripped, &character.AssembleAttackInput{Slot: character.SlotMainHand})
	s.Require().NoError(err)

	reactions := &swingsWith{definition: swing}
	s.roller.faces = []int{10, 5}
	machine, err := NewMovement(&MovementInput{
		Mover: walkSkeletonID, MoverKind: "monster",
		From: spatial.Position{X: 2, Y: 1}, To: spatial.Position{X: 5, Y: 1},
		Reactions: reactions, Roller: s.roller,
	})
	s.Require().NoError(err)
	out, err := Resolve(s.ctx, &Input{
		World: s.walkScene(previewSeen{}).ToData(), Game: s.game,
		Participants: []Participant{{Character: fighterData}, {Monster: skeleton}},
		Machine:      machine,
		Capabilities: encounter.Capabilities{
			Initiative: orderAsGiven{}, Driver: passDriver{}, Participation: everyoneParticipates{},
			Sight: everyoneSeesTheWholeMap{}, Equipment: noHandsAreObserved{}, Conditions: noHandsAreObserved{},
			Sheets: noSheetsAsked{}, Roller: s.roller, Actors: Actors,
		},
	})
	s.Require().NoError(err)
	s.Empty(s.roller.faces, "one d20 and one d8")
	s.Empty(unrecordable(out), "every roll the step handed back is one encounter records")

	s.Equal([]string{walkFighterID}, reactions.asked, "the fighter, whose reach is left, is asked")
	moved, ok := out.Outcome.(MovementOutcome)
	s.Require().True(ok)
	s.Require().Len(moved.Reactions, 1)
	got := moved.Reactions[0]
	s.Equal(walkFighterID, got.ReactorID)
	s.Equal(walkSkeletonID, got.Against)
	s.Equal(status.RefOf("opportunity_attack").String(), got.ConditionRef)
	s.True(got.Struck.Hit)
	s.Equal(20, got.Struck.Damage, "(5 + 3 + 2) doubled by the skeleton's vulnerability")

	var spent *character.Data
	for _, ch := range out.DirtyCharacters {
		if ch.ID == walkFighterID {
			spent = ch
		}
	}
	s.Require().NotNil(spent, "the fighter's sheet is written back")
	s.Require().NotNil(spent.ActionEconomy)
	s.Equal(0, spent.ActionEconomy.ReactionsRemaining, "the reaction is the offer's cost")
}
