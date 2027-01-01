// Copyright (C) 2027 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"encoding/json"

	"github.com/KirkDiggler/rpg-toolkit/core"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// The compulsion is data (rpg-project#1949, call 21b): Obey reads the
// compulsion's Direction, Pace and Cornered off what the holder's sheet
// holds, and keeps a word only for an act. These tests give each
// compulsion the way play gives it (the rulebook's own status, through its
// holes) and read it off the sheet, so what Obey is handed is what session
// reads.

// commandOption is Command's option for word: its word and its
// compulsion's data, as a cast writes them into the commanded status's
// holes.
func commandOption(word string) map[string]any {
	definition := spells.CastDefinition(spells.CastDefinitionInput{Spell: spells.Command, SpellSaveDC: 13})
	return definition.Cast.Effects[0].WithByOption[word]
}

// heldCompulsion gives the status id from g, by the bard, with with, and
// reads the compulsion it puts on its holder's sheet.
func (s *ObeyTestSuite) heldCompulsion(g *status.Game, id string, with map[string]any) status.Compelled {
	given := map[string]any{status.GiverHole: bardID}
	for k, v := range with {
		given[k] = v
	}
	out, err := g.Give(&status.GiveInput{ID: id, With: given})
	s.Require().NoError(err)
	read, err := status.ReadSheet(status.Held{out.Status}, status.SheetFacts{})
	s.Require().NoError(err)
	s.Require().NotNil(read.Compelled, "%s compels its holder", id)
	return *read.Compelled
}

// commanded is the compulsion Command's option word leaves on its target.
func (s *ObeyTestSuite) commanded(word string) status.Compelled {
	with := map[string]any{status.NumberTurnEnds: spells.CommandTurnEnds}
	for k, v := range commandOption(word) {
		with[k] = v
	}
	return s.heldCompulsion(rulebookGame(), "commanded", with)
}

// cowed is an author's own compulsion, no word at all, compiled below the
// held-back line the way the rulebook's own test builds it
// (TestAnAuthorsCowedReadsBackAsData): away from the one who gave it,
// walking, standing when cornered.
func (s *ObeyTestSuite) cowed() status.Compelled {
	doc := json.RawMessage(`{"name": "Cowed", "changes": [{"compelled": {"moves": "away", "pace": "walk", "cornered": "stand"}}],
	  "maintenance": [{"ends_on": "next turn"}], "again": "starts over"}`)
	out, err := status.CompileStatus(&status.CompileInput{ID: "cowed", Status: doc, AllowUnreleased: true})
	s.Require().NoError(err)
	g, err := rulebookGame().WithShapes(out.Statuses)
	s.Require().NoError(err)
	return s.heldCompulsion(g, "cowed", map[string]any{status.LinkHole: "giving#1"})
}

// obeyed runs Obey on the fixtures' saver (the hero) under compulsion, with
// source as its cause, and returns the one move it describes.
func (s *ObeyTestSuite) obeyed(compulsion status.Compelled, source core.Ref) ImposedEffect {
	fixtures := s.fixtures()
	out, err := Obey(s.ctx, &ObeyInput{
		Interaction: s.interaction(fixtures,
			Participant{Character: fixtures.saver(14)}, Participant{Character: fixtures.bard(1)}),
		Member: heroID, Compulsion: compulsion, Source: source,
	})
	s.Require().NoError(err)
	s.Require().Len(out.Effects, 1, "a compelled walk imposes the walk and nothing else")
	s.Require().NotNil(out.Effects[0].Move)
	return out.Effects[0]
}

// Door: Obey, under a held turned (2014 Turn Undead). The move says away
// from whom (its giver), that it RUNS (Dash), and what it does when it can
// get no farther (Dodge), as data for the encounter; its cause is turned's
// own ref, not Command's. Catches: the pace dropped on the way to the
// board, a turned walk narrated "Commanded", or cornered decided here.
func (s *ObeyTestSuite) TestATurnedHolderRunsFromItsGiverAndDodgesWhenCornered() {
	turned := s.heldCompulsion(rulebookGame(), "turned", nil)
	moved := s.obeyed(turned, *status.RefOf("turned"))

	s.Equal(heroID, moved.RecipientID)
	s.Equal(status.RefOf("turned").String(), moved.Ref.String(), "the cause is the held status's own")
	s.Equal(combatActions.MoveAway, moved.Move.Policy)
	s.Equal(bardID, moved.Move.AnchorID, "away from its giver")
	s.True(moved.Move.Turn, "the budget is the turn")
	s.True(moved.Move.Dash, "it runs: the encounter charges the Dash and routes for it")
	s.Equal(status.CorneredDodge, moved.Move.Cornered, "with nowhere farther, it Dodges")
	s.True(moved.Move.Provokes)
	s.Equal(combatActions.PaysNothing, moved.Move.Pays)
	s.Equal("an away move of their own turn's movement, dashing", moved.Description)
}

// Door: Obey, under Command's approach, read as data. The walk is today's:
// toward the caster, walking, on the turn's movement, provoking, the same
// words; and it now says it stands when it can get no nearer. Catches: the
// walking word's walk changed by reading its data.
func (s *ObeyTestSuite) TestCommandsApproachWalksTowardAsBeforeAndStandsWhenCornered() {
	moved := s.obeyed(s.commanded(spells.CommandWordApproach), commandedRef())

	s.Equal(refs.Statuses.Commanded().String(), moved.Ref.String())
	s.Equal(combatActions.MoveToward, moved.Move.Policy)
	s.Equal(bardID, moved.Move.AnchorID)
	s.True(moved.Move.Turn)
	s.False(moved.Move.Dash, "approach walks")
	s.Equal(status.CorneredStand, moved.Move.Cornered)
	s.Equal(combatActions.PaysNothing, moved.Move.Pays)
	s.True(moved.Move.Provokes)
	s.Equal("a toward move of their own turn's movement", moved.Description, "the words are today's")
}

// Door: Obey, under Command's flee, read as data. It now asks for a run:
// the rules reading recorded on the story (2014 "moves away from you by the
// fastest available means", rpg-project#1949 comment 8290048814), standing
// when cornered. Catches: flee's dash carried on the status and dropped
// here.
func (s *ObeyTestSuite) TestCommandsFleeRunsAwayAndStandsWhenCornered() {
	moved := s.obeyed(s.commanded(spells.CommandWordFlee), commandedRef())

	s.Equal(combatActions.MoveAway, moved.Move.Policy)
	s.Equal(bardID, moved.Move.AnchorID)
	s.True(moved.Move.Dash, "by the fastest available means: a run")
	s.Equal(status.CorneredStand, moved.Move.Cornered)
	s.Equal("an away move of their own turn's movement, dashing", moved.Description)
}

// Door: Obey, under an author's own compulsion with no word at all. It is
// obeyed from its data, not refused as "not a word": away from the one who
// gave it, walking, standing when cornered, its cause the author's status.
// Catches: a wordless compulsion refused, which would stop its holder's
// turn the day the world word is released.
func (s *ObeyTestSuite) TestAnAuthorsWordlessCompulsionIsObeyedFromItsData() {
	cowed := s.cowed()
	s.Require().Empty(cowed.Word, "the author wrote no word")
	moved := s.obeyed(cowed, *status.RefOf("cowed"))

	s.Equal(status.RefOf("cowed").String(), moved.Ref.String())
	s.Equal(combatActions.MoveAway, moved.Move.Policy)
	s.Equal(bardID, moved.Move.AnchorID)
	s.False(moved.Move.Dash)
	s.Equal(status.CorneredStand, moved.Move.Cornered)
}

// Door: Obey, under Command's grovel as the option gives it: an act word
// and no way. It is today's: prone given, nothing walked. Catches: an act
// read as a walk because its data holes are present and empty.
func (s *ObeyTestSuite) TestCommandsGrovelIsStillAnActAndWalksNobody() {
	grovel := s.commanded(spells.CommandWordGrovel)
	s.Require().Empty(grovel.Direction)
	fixtures := s.fixtures()
	out, err := Obey(s.ctx, &ObeyInput{
		Interaction: s.interaction(fixtures,
			Participant{Character: fixtures.saver(14)}, Participant{Character: fixtures.bard(1)}),
		Member: heroID, Compulsion: grovel, Source: commandedRef(),
	})
	s.Require().NoError(err)
	s.Equal([]ImposedEffectKind{ImposedStatusGiven}, kindsOf(out.Effects))
	s.Equal(status.RefOf("prone").String(), out.Effects[0].Ref.String())
	s.Equal(1, s.countProne(fixtures.sheet(out.Resolved, heroID).Statuses))
}

// Door: Obey's refusal, before any interaction opens. The rulebook's one
// rule ([status.Compelled.Check]) refuses these at the giving and the load;
// Obey calls the same rule on what it is handed, because a compulsion may
// come from anywhere, and refuses a hole Check lets through. A Direction drives the
// turn and without one the Word is an act, so each is refused in words: a
// walk word whose data goes the other way; an act beside a way; a walk
// word with no data (the word switch keeps only acts); a way with no pace
// or no cornered; a pace or cornered with no way; a word outside a set; a
// way from nobody; a compulsion of nothing; and no cause. Catches: a
// contradiction obeyed by whichever half happened to be read, or a
// compelled turn narrated with no cause.
func (s *ObeyTestSuite) TestACompulsionThatCannotBeObeyedIsRefusedInWords() {
	for _, tc := range []struct {
		name       string
		compulsion status.Compelled
		source     core.Ref
		contains   string
	}{
		{"approach going away", status.Compelled{Word: "approach", By: bardID, Direction: status.CompelAway, Pace: status.PaceWalk, Cornered: status.CorneredStand},
			commandedRef(), `compelled's word "approach" goes toward and its direction says away: the word and the data must agree`},
		{"flee going toward", status.Compelled{Word: "flee", By: bardID, Direction: status.CompelToward, Pace: status.PaceDash, Cornered: status.CorneredStand},
			commandedRef(), `compelled's word "flee" goes away and its direction says toward`},
		{"turned going toward", status.Compelled{Word: "turned", By: bardID, Direction: status.CompelToward, Pace: status.PaceDash, Cornered: status.CorneredDodge},
			*status.RefOf("turned"), `compelled's word "turned" goes away and its direction says toward`},
		{"grovel with a way", status.Compelled{Word: "grovel", By: bardID, Direction: status.CompelAway, Pace: status.PaceWalk, Cornered: status.CorneredStand},
			commandedRef(), `compelled's word "grovel" is an act and it also goes away: a direction drives the turn, so an act takes none`},
		{"a walk word with no data", status.Compelled{Word: "approach", By: bardID},
			commandedRef(), `compelled's word "approach" is a walk and it says no direction`},
		{"an unknown word", status.Compelled{Word: "halt", By: bardID},
			commandedRef(), `compelled's word "halt" is not an act this rulebook carries out`},
		{"a way with no pace", status.Compelled{By: bardID, Direction: status.CompelAway, Cornered: status.CorneredStand},
			commandedRef(), `goes away and does not say both its pace ("") and what it does cornered ("stand")`},
		{"a way with no cornered", status.Compelled{By: bardID, Direction: status.CompelAway, Pace: status.PaceDash},
			commandedRef(), `goes away and does not say both its pace ("dash") and what it does cornered ("")`},
		{"a pace with no way", status.Compelled{Word: "grovel", By: bardID, Pace: status.PaceDash},
			commandedRef(), `says a pace ("dash") or what it does cornered ("") and no direction to go in`},
		{"sideways", status.Compelled{By: bardID, Direction: "sideways", Pace: status.PaceWalk, Cornered: status.CorneredStand},
			commandedRef(), `direction cannot be "sideways": toward or away`},
		{"a crawl", status.Compelled{By: bardID, Direction: status.CompelAway, Pace: "crawl", Cornered: status.CorneredStand},
			commandedRef(), `pace cannot be "crawl": walk or dash`},
		{"a weep", status.Compelled{By: bardID, Direction: status.CompelAway, Pace: status.PaceWalk, Cornered: "weep"},
			commandedRef(), `cornered cannot be "weep": dodge or stand`},
		{"from nobody", status.Compelled{Direction: status.CompelAway, Pace: status.PaceWalk, Cornered: status.CorneredStand},
			commandedRef(), `compelled goes away nobody: it names no one to measure from`},
		{"nothing", status.Compelled{By: bardID},
			commandedRef(), `compels nothing: it names no word and no direction`},
		{"no cause", status.Compelled{By: bardID, Direction: status.CompelAway, Pace: status.PaceWalk, Cornered: status.CorneredStand},
			core.Ref{}, `names no cause: the held status that compels it is its source`},
		{"an act by nobody", status.Compelled{Word: "grovel"},
			commandedRef(), `compelled to grovel by nobody`},
		// Check passes a hole as open (a giving fills it); Obey is handed
		// what a sheet holds, so a hole there is never filled and is refused.
		{"a word hole", status.Compelled{Word: "$word", By: bardID},
			commandedRef(), `its word is still the hole "$word": a giving fills a hole, and this one was never filled`},
		{"a whom hole", status.Compelled{By: "$giver", Direction: status.CompelAway, Pace: status.PaceWalk, Cornered: status.CorneredStand},
			commandedRef(), `its by is still the hole "$giver"`},
		{"a direction hole", status.Compelled{By: bardID, Direction: "$direction", Pace: status.PaceWalk, Cornered: status.CorneredStand},
			commandedRef(), `its direction is still the hole "$direction"`},
		{"a pace hole", status.Compelled{By: bardID, Direction: status.CompelAway, Pace: "$pace", Cornered: status.CorneredStand},
			commandedRef(), `its pace is still the hole "$pace"`},
		{"a cornered hole", status.Compelled{By: bardID, Direction: status.CompelAway, Pace: status.PaceWalk, Cornered: "$cornered"},
			commandedRef(), `its cornered is still the hole "$cornered"`},
	} {
		s.Run(tc.name, func() {
			out, err := Obey(s.ctx, &ObeyInput{
				Interaction: &Input{Game: rulebookGame()}, Member: heroID, Compulsion: tc.compulsion, Source: tc.source,
			})
			s.Require().ErrorIs(err, ErrBadAction)
			s.Require().Contains(err.Error(), tc.contains)
			s.Nil(out)
		})
	}
}

// Door: the move validator. A run and a cornered answer belong to a walk
// that IS the turn: a push (a fixed budget, or the mover's speed) refuses
// them, and a cornered answer outside its set is refused. Catches: a
// pushed creature handed a Dash nobody pays for.
func (s *ObeyTestSuite) TestARunAndACorneredAnswerAreOnlyATurnsWalk() {
	s.Require().NoError(validateMove(&MoveDirective{
		Policy: combatActions.MoveAway, AnchorID: bardID, Turn: true, Dash: true, Cornered: status.CorneredDodge,
	}))
	s.Require().ErrorContains(validateMove(&MoveDirective{
		Policy: combatActions.MoveAway, AnchorID: bardID, Cells: 2, Dash: true,
	}), "a run or a cornered answer is a compelled turn's walk, not a push")
	s.Require().ErrorContains(validateMove(&MoveDirective{
		Policy: combatActions.MoveAway, AnchorID: bardID, Speed: true, Cornered: status.CorneredStand,
	}), "a run or a cornered answer is a compelled turn's walk, not a push")
	s.Require().ErrorContains(validateMove(&MoveDirective{
		Policy: combatActions.MoveAway, AnchorID: bardID, Turn: true, Cornered: "weep",
	}), `cornered cannot be "weep": dodge or stand`)
}
