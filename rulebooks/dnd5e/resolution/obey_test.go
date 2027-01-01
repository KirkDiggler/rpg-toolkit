// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"testing"

	generic "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// ObeyTestSuite drives the compelled turn: a creature under an order, and what
// the order makes of its turn.
//
// Two of the three words describe a walk and nothing here computes a cell; the
// third applies a condition, which this package finishes rather than describes.
type ObeyTestSuite struct {
	suite.Suite

	ctx context.Context
}

func TestObeySuite(t *testing.T) {
	suite.Run(t, new(ObeyTestSuite))
}

func (s *ObeyTestSuite) SetupTest() {
	s.ctx = context.Background()
}

func (s *ObeyTestSuite) fixtures() *ContestDamageTestSuite {
	fixtures := &ContestDamageTestSuite{}
	fixtures.SetT(s.T())
	fixtures.ctx = s.ctx

	return fixtures
}

// interaction is the cast, world and seams a verb would build, with no machine
// — Obey supplies that.
func (s *ObeyTestSuite) interaction(fixtures *ContestDamageTestSuite, participants ...Participant) *Input {
	return &Input{Game: rulebookGame(),
		World:        fixtures.world(),
		Participants: participants,
		Capabilities: encounter.Capabilities{
			Initiative:    orderAsGiven{},
			Driver:        passDriver{},
			Participation: everyoneParticipates{},
			Sight:         everyoneSeesTheWholeMap{},
			Equipment:     noHandsAreObserved{},
			HeldStatuses:  noHandsAreObserved{},
			Sheets:        noSheetsAsked{},
			Roller:        dice.NewRoller(),
			Actors:        Actors,
		},
	}
}

func commandedRef() core.Ref { return *refs.Statuses.Commanded() }

// A COMPELLED WALK DESCRIBES AND MOVES NOBODY, exactly as a shove does. The
// policy and the anchor are the whole of what the rules say; which cells those
// are is read off the field by whoever owns the board.
func (s *ObeyTestSuite) TestACompelledWalkDescribesTheWalkAndWalksNobody() {
	for _, tc := range []struct {
		name       string
		compulsion func() status.Compelled
		source     core.Ref
		policy     combatActions.MovePolicy
		reads      string
	}{
		{"approach", func() status.Compelled { return s.commanded(spells.CommandWordApproach) }, commandedRef(),
			combatActions.MoveToward, "a toward move of their own turn's movement"},
		{"flee", func() status.Compelled { return s.commanded(spells.CommandWordFlee) }, commandedRef(),
			combatActions.MoveAway, "an away move of their own turn's movement, dashing"},
		{"turned", func() status.Compelled { return s.heldCompulsion(rulebookGame(), "turned", nil) }, *status.RefOf("turned"),
			combatActions.MoveAway, "an away move of their own turn's movement, dashing"},
	} {
		s.Run(tc.name, func() {
			fixtures := s.fixtures()
			out, err := Obey(s.ctx, &ObeyInput{
				Interaction: s.interaction(fixtures,
					Participant{Character: fixtures.saver(14)}, Participant{Character: fixtures.bard(1)}),
				Member: heroID, Compulsion: tc.compulsion(), Source: tc.source,
			})
			s.Require().NoError(err)

			s.Require().Len(out.Effects, 1, "a compelled walk imposes the walk and nothing else")
			moved := out.Effects[0]
			s.Equal(ImposedMove, moved.Kind)
			s.Equal(heroID, moved.RecipientID)
			s.Equal(tc.source, *moved.Ref, "the compulsion is what caused it")
			s.Require().NotNil(moved.Move)
			s.Equal(tc.policy, moved.Move.Policy)
			s.Equal(bardID, moved.Move.AnchorID, "measured from whoever gave the order")
			s.True(moved.Move.Turn)
			s.Zero(moved.Move.Cells)
			s.False(moved.Move.Speed, "exactly one budget, and it is the turn")
			s.Equal(combatActions.PaysNothing, moved.Move.Pays, "the turn IS the price")
			s.True(moved.Move.Provokes, "the creature is walking out on its own legs")
			s.Equal(tc.reads, moved.Description)
		})
	}
}

// GROVEL IS APPLIED, NOT DESCRIBED, and the source is the compulsion rather
// than the spell: the order is what put the creature on the floor, and the
// spell that chose the word may have ended a turn ago.
func (s *ObeyTestSuite) TestGrovelPutsTheCreatureProne() {
	fixtures := s.fixtures()
	bus := events.NewEventBus()

	machine, err := newObey(&ObeyInput{
		Interaction: &Input{Game: rulebookGame()}, Member: heroID,
		Compulsion: status.Compelled{Word: status.CompelGrovel, By: bardID}, Source: commandedRef(),
	})
	s.Require().NoError(err)
	interaction := s.interaction(fixtures,
		Participant{Character: fixtures.saver(14)}, Participant{Character: fixtures.bard(1)})
	interaction.Machine = machine
	out, err := resolveOn(s.ctx, interaction, newSurface(bus))
	s.Require().NoError(err)

	outcome, ok := out.Outcome.(ObeyOutcome)
	s.Require().True(ok, "an obeyed word produces an ObeyOutcome")
	s.Require().Len(outcome.Effects, 1)
	s.Equal(ImposedStatusGiven, outcome.Effects[0].Kind)
	s.Equal(status.RefOf("prone").String(), outcome.Effects[0].Ref.String())
	s.Equal(heroID, outcome.Effects[0].RecipientID)

	s.Equal(1, s.countProne(fixtures.sheet(out, heroID).Statuses),
		"the creature came back to be saved on the floor")
}

func (s *ObeyTestSuite) countProne(held []status.Data) int {
	return len(twinHeld(held, "prone"))
}

// lyingDown is the fixtures' saver already holding Prone.
func (s *ObeyTestSuite) lyingDown(fixtures *ContestDamageTestSuite) *character.Data {
	saver := fixtures.saver(14)
	saver.Statuses = []status.Data{{ID: "prone"}}

	return saver
}

// A creature already on the floor is not knocked down twice: grovel goes
// through the same giving every status goes through, so it inherits the
// replacement rather than restating it — the old Prone told removed by its
// name, for "replaced", before the new one lands.
func (s *ObeyTestSuite) TestGrovellingWhileAlreadyProneLeavesOneProne() {
	fixtures := s.fixtures()
	out, err := Obey(s.ctx, &ObeyInput{
		Interaction: s.interaction(fixtures,
			Participant{Character: s.lyingDown(fixtures)}, Participant{Character: fixtures.bard(1)}),
		Member: heroID, Compulsion: status.Compelled{Word: status.CompelGrovel, By: bardID}, Source: commandedRef(),
	})
	s.Require().NoError(err)

	s.Equal([]ImposedEffectKind{ImposedStatusEnded, ImposedStatusGiven}, kindsOf(out.Effects),
		"the one they were carrying comes off before the new one lands")
	removed := out.Effects[0]
	s.Require().NotNil(removed.Ref)
	s.Equal(status.RefOf("prone").String(), removed.Ref.String())
	s.Equal("Prone", removed.Name, "the removal names the status by its title")
	s.Equal(string(generic.Replaced), removed.Reason, "and says it was replaced")
	s.Equal(heroID, removed.RecipientID)
	s.Equal(1, s.countProne(fixtures.sheet(out.Resolved, heroID).Statuses))
}

// Door: Obey, on the other side of the line from a refused shape. A CALLER'S
// mistake is a real error and still fails the verb, before any interaction
// opens: no input, no interaction, a machine already chosen, nobody
// compelled, no cause or a cause that is not a ref (the stand is told under
// the cause, so a compulsion that cannot stand cannot be told either). A
// compulsion's own shape is the other side: it stands, told why
// (TestACompulsionThatCannotBeObeyedIsRefusedInWords). Catches: a caller's
// bug answered as a stand, which would hide it in the story.
func (s *ObeyTestSuite) TestAnOrderNothingKnowsHowToObeyIsRefused() {
	flee := status.Compelled{Word: "flee", By: bardID, Direction: status.CompelAway, Pace: status.PaceDash, Cornered: status.CorneredStand}
	for _, tc := range []struct {
		name     string
		in       *ObeyInput
		contains string
	}{
		{"nobody compelled", &ObeyInput{
			Interaction: &Input{Game: rulebookGame()}, Compulsion: flee, Source: commandedRef(),
		}, "nobody was compelled"},
		{"no cause", &ObeyInput{
			Interaction: &Input{Game: rulebookGame()}, Member: heroID, Compulsion: flee,
		}, "names no cause: the held status that compels it is its source"},
		{"a cause that is no ref", &ObeyInput{
			Interaction: &Input{Game: rulebookGame()}, Member: heroID, Compulsion: flee, Source: core.Ref{ID: "commanded"},
		}, "names a cause that is not a ref"},
		{"a cause with no shape to stand on", &ObeyInput{
			Interaction: &Input{Game: rulebookGame()}, Member: heroID, Compulsion: status.Compelled{Word: "$word"},
		}, "names no cause"},
		{"a machine somebody else chose", &ObeyInput{
			Interaction: &Input{Game: rulebookGame(), Machine: NewSave(&SaveInput{})}, Member: heroID,
			Compulsion: flee, Source: commandedRef(),
		}, "its own machine"},
	} {
		s.Run(tc.name, func() {
			out, err := Obey(s.ctx, tc.in)
			s.Require().ErrorIs(err, ErrBadAction)
			s.Require().Contains(err.Error(), tc.contains)
			s.Nil(out)
		})
	}

	s.Run("no input at all", func() {
		_, err := Obey(s.ctx, nil)
		s.Require().ErrorIs(err, ErrNilInput)
	})

	s.Run("no interaction to obey inside", func() {
		_, err := Obey(s.ctx, &ObeyInput{Member: heroID, Compulsion: flee, Source: commandedRef()})
		s.Require().ErrorIs(err, ErrNilInput)
	})
}

// The menu content authors and the arms this package holds are two lists that
// have to agree, and nothing in the type system makes them. This is what makes
// a disagreement loud: the failure otherwise is a creature standing still under
// an order nobody could execute.
//
// It runs OBEY rather than newObey, because the vocabulary is written twice —
// the door's refusal and the machine's switch — and a word admitted by one and
// unhandled by the other is exactly the drift this is for. Each option is
// given as a cast gives it, its word and its data, and read off the sheet.
func (s *ObeyTestSuite) TestEveryWordOnCommandsMenuIsAWordThisPackageObeys() {
	definition := spells.CastDefinition(spells.CastDefinitionInput{Spell: spells.Command, SpellSaveDC: 13})
	s.Require().NotNil(definition)
	s.Require().NotEmpty(definition.Cast.Options, "Command is the spell with a menu")

	for _, option := range definition.Cast.Options {
		s.Run(option.ID, func() {
			fixtures := s.fixtures()
			out, err := Obey(s.ctx, &ObeyInput{
				Interaction: s.interaction(fixtures,
					Participant{Character: fixtures.saver(14)}, Participant{Character: fixtures.bard(1)}),
				Member: heroID, Compulsion: s.commanded(option.ID), Source: commandedRef(),
			})
			s.Require().NoError(err, "content offers %q and this package has no arm for it", option.ID)
			s.NotEmpty(out.Effects, "and every word imposes something")
		})
	}
}

// The turn budget travels the same road the other two do: content validates
// what may be declared, this layer adds the anchor, and a directive carrying it
// is accepted rather than refused by a validator that had not heard of it.
func (s *ObeyTestSuite) TestTheTurnBudgetSurvivesTheDirectiveValidator() {
	s.Require().NoError(validateMove(&MoveDirective{
		Policy: combatActions.MoveToward, AnchorID: bardID, Turn: true,
	}))

	s.Require().Error(validateMove(&MoveDirective{
		Policy: combatActions.MoveToward, AnchorID: bardID, Turn: true, Speed: true,
	}), "exactly one budget, and content is the one that says so")

	s.Require().ErrorIs(validateMove(&MoveDirective{
		Policy: combatActions.MoveToward, Turn: true,
	}), ErrBadAction, "the anchor is this layer's own field")
}
