// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"encoding/json"
	"maps"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// withAuthored is the boundary site with authored statuses compiled in:
// each cursed-<ending> titled "Cursed" and ending as its name says, a
// "Staggered" given for 2 rounds, a "Fogged" with disadvantage on saves
// asking a Con save at its holder's turn end and given for 2 rounds, and
// "Steady", ended by nothing a boundary or a rest crosses.
func (s *BoundaryStatusesTestSuite) withAuthored() {
	var site map[string]json.RawMessage
	s.Require().NoError(json.Unmarshal([]byte(boundarySite), &site))
	compile := func(id, words string, until *status.Until) {
		out, err := status.CompileStatus(&status.CompileInput{ID: id, Status: json.RawMessage(words), Until: until, AllowUnreleased: true})
		s.Require().NoError(err)
		maps.Copy(site, out.Statuses)
	}
	for id, ending := range map[string]string{
		"cursed-fight": "fight starts", "cursed-turn": "next turn", "cursed-moved": "relocated",
		"cursed-rest": "rest", "cursed-run": "run",
	} {
		compile(id, `{"name":"Cursed","changes":[{"advantage":"saves"}],"maintenance":[{"ends_on":"`+ending+`"}],"again":"refused"}`, nil)
	}
	compile("staggered", `{"name":"Staggered","changes":[{"advantage":"saves"}],"maintenance":[{"ends_on":"rest"}],"again":"refused"}`, &status.Until{Rounds: 2})
	compile("fogged", `{"name":"Fogged","changes":[{"disadvantage":"saves"}],`+
		`"maintenance":[{"save_when":{"on":"turn ends","ability":"constitution","dc":30,"ends_on":"success"}}],"again":"refused"}`, &status.Until{Rounds: 2})
	compile("steady", `{"name":"Steady","changes":[{"advantage":"saves"}],"maintenance":[{"ends_on":"dropped to zero"}],"again":"refused"}`, nil)
	game, err := shapesGame(site, nil)
	s.Require().NoError(err)
	s.scenes.game = game
}

// outcomeOf is out's boundary outcome.
func (s *BoundaryStatusesTestSuite) outcomeOf(out *Output) BoundaryOutcome {
	boundary, ok := out.Outcome.(BoundaryOutcome)
	s.Require().True(ok, "a boundary's outcome")
	return boundary
}

// Gap 1: a status that ends on a fight start, the next turn, or being
// relocated, crossed for its holder, is told once on the outcome under
// its authored title, with the matching reason, and is gone.
func (s *BoundaryStatusesTestSuite) TestAnAuthoredEndingIsToldOnceByItsTitle() {
	s.withAuthored()
	for _, tc := range []struct {
		id     string
		kind   encounter.BoundaryKind
		reason string
	}{
		{"cursed-fight", combatStarted, string(status.ReasonFightStarted)},
		{"cursed-turn", encounter.TurnStarted, "next_turn"},
		{"cursed-moved", relocated, "relocated"},
	} {
		s.Run(tc.id, func() {
			out, err := s.cross(&BoundaryInput{Crossed: []encounter.Boundary{turn(tc.kind, heroID)}},
				s.scenes.member(heroID, status.Data{ID: tc.id, Link: "c-1"}))
			s.Require().NoError(err)
			ended := s.outcomeOf(out).Ended
			s.Require().Len(ended, 1)
			s.Equal("Cursed", ended[0].Name)
			s.Equal(tc.reason, ended[0].Reason)
			s.Equal(encounter.MemberID(heroID), ended[0].Address.MemberID)
			s.NotContains(links(statusesOf(out, heroID)), tc.id)
		})
	}
}

// Gap 2: a lapse of a held status's count is told once, as a removal,
// under the status's authored title.
func (s *BoundaryStatusesTestSuite) TestALapseIsToldAsARemovalByItsTitle() {
	s.withAuthored()
	out, err := s.cross(&BoundaryInput{Lapses: []Lapse{{Member: heroID, ApplicationID: "s-1", CountName: "rounds"}}},
		s.scenes.member(heroID, status.Data{ID: "staggered", Link: "s-1"}))
	s.Require().NoError(err)
	ended := s.outcomeOf(out).Ended
	s.Require().Len(ended, 1)
	s.Equal(encounter.ResultConditionRemoved, ended[0].Kind)
	s.Equal("Staggered", ended[0].Name)
	s.Equal(string(status.ReasonExpired), ended[0].Reason)
}

// Gap 3: one boundary with a fight end for each of two holders ends each
// one's raging, one row apiece, and both sheets drop it.
func (s *BoundaryStatusesTestSuite) TestAFightEndForTwoHoldersEndsEachOnce() {
	out, err := s.cross(&BoundaryInput{Crossed: []encounter.Boundary{turn(encounter.CombatEnded, heroID), turn(encounter.CombatEnded, allyID)}},
		s.scenes.member(heroID, raging("rage-1")), s.scenes.member(allyID, raging("rage-2")))
	s.Require().NoError(err)
	s.ElementsMatch([][3]string{
		{heroID, ref("raging"), string(status.ReasonFightEnded)},
		{allyID, ref("raging"), string(status.ReasonFightEnded)},
	}, boundaryEnded(out))
	s.NotContains(held(out, heroID), "raging")
	s.NotContains(held(out, allyID), "raging")
}

// Gap 4: a lapse naming a link nobody holds ends nothing and writes no
// sheet back.
func (s *BoundaryStatusesTestSuite) TestALapseOfNoHeldLinkWritesNothing() {
	out, err := s.cross(&BoundaryInput{Lapses: []Lapse{{Member: heroID, ApplicationID: "nobody", CountName: "rage"}}},
		s.scenes.member(heroID, raging("rage-1")), s.scenes.member(allyID))
	s.Require().NoError(err)
	s.Empty(out.DirtyCharacters)
	s.Empty(s.outcomeOf(out).Ended)
}

// Gap 9: a relocation of the hero ends her own relocation-ending status,
// and only it: the ally's copy and her fight-start status stay.
func (s *BoundaryStatusesTestSuite) TestARelocationEndsOnlyItsSubjectsRelocationEnding() {
	s.withAuthored()
	out, err := s.cross(&BoundaryInput{Crossed: []encounter.Boundary{turn(relocated, heroID)}},
		s.scenes.member(heroID, status.Data{ID: "cursed-moved", Link: "m-1"}, status.Data{ID: "cursed-fight", Link: "f-1"}),
		s.scenes.member(allyID, status.Data{ID: "cursed-moved", Link: "m-2"}))
	s.Require().NoError(err)
	s.Equal([][3]string{{heroID, ref("cursed-moved"), "relocated"}}, boundaryEnded(out))
	s.Equal(map[string]string{"cursed-fight": "f-1"}, links(statusesOf(out, heroID)))
	s.Nil(statusesOf(out, allyID), "the ally's copy is untouched")
}

// Gap 29: a fight end for the holder of a next-turn status re-arms its
// one-round count inside the world; the same crossing for another member
// re-arms nothing.
func (s *BoundaryStatusesTestSuite) TestAFightEndRearmsANextTurnCount() {
	s.withAuthored()
	cast := []Participant{s.scenes.member(heroID, status.Data{ID: "cursed-turn", Link: "t-1"}), s.scenes.member(allyID)}
	out, err := s.cross(&BoundaryInput{Crossed: []encounter.Boundary{turn(encounter.CombatEnded, heroID)}}, cast...)
	s.Require().NoError(err)
	s.Equal([]StatusRoundCountChange{{Member: heroID, ApplicationID: "t-1", CountName: "ends-0", Rounds: 1}}, out.StatusRoundCountChanges)

	out, err = s.cross(&BoundaryInput{Crossed: []encounter.Boundary{turn(encounter.CombatEnded, allyID)}}, cast...)
	s.Require().NoError(err)
	s.Empty(out.StatusRoundCountChanges)
}

// Gap 36: a holder with disadvantage on saves rolls her turn-end save on
// two d20s and keeps the lower; another's turn end asks her nothing; and
// when her count lapses at that turn end the status ends expired and no
// save is asked.
func (s *BoundaryStatusesTestSuite) TestATurnEndSaveUnderDisadvantage() {
	s.withAuthored()
	fogged := func() Participant { return s.scenes.member(heroID, status.Data{ID: "fogged", Link: "f-1"}) }
	end := []encounter.Boundary{turn(encounter.TurnEnded, heroID)}

	out, err := s.cross(&BoundaryInput{Crossed: end, Roller: &sequenceRoller{pair: []int{17, 4}}}, fogged())
	s.Require().NoError(err)
	saved := s.outcomeOf(out).Saved
	s.Require().Len(saved, 1, "told on the boundary's outcome")
	save := saved[0].Save
	s.Equal(4, save.Roll, "the lower of two d20s")
	s.Require().NotNil(save.Calculation)
	s.Greater(save.Total, save.Roll, "the Con modifier and proficiency are added")

	out, err = s.cross(&BoundaryInput{Crossed: []encounter.Boundary{turn(encounter.TurnEnded, allyID)}, Roller: &sequenceRoller{}},
		fogged(), s.scenes.member(allyID))
	s.Require().NoError(err)
	s.Empty(s.outcomeOf(out).Saved, "another's turn end asks her nothing")
}

// Gap 36, last claim: when the holder's count lapses at the same turn end
// that asks her save, the status ends expired and no save is asked.
// FINDING while red: the turn end is heard before the lapse, so the save
// of a status about to lapse is still asked (and rolled).
func (s *BoundaryStatusesTestSuite) TestALapseAtTheTurnEndAsksNoSave() {
	s.withAuthored()
	end := []encounter.Boundary{turn(encounter.TurnEnded, heroID)}
	out, err := s.cross(&BoundaryInput{
		Crossed: end, Lapses: []Lapse{{Member: heroID, ApplicationID: "f-1", CountName: "rounds"}}, Roller: &sequenceRoller{},
	}, s.scenes.member(heroID, status.Data{ID: "fogged", Link: "f-1"}))
	s.Require().NoError(err)
	s.Equal([][3]string{{heroID, ref("fogged"), string(status.ReasonExpired)}}, boundaryEnded(out))
	s.Empty(s.outcomeOf(out).Saved, "an ended status asks no save")
}

// Gaps 34 and 28: a rest tells a rest-ending authored status once under
// its title, as rested, and nothing for a status no rest ends; a departure
// tells a run-ending one as run_ended.
func (s *BoundaryStatusesTestSuite) TestRestsAndDepartureTellAnAuthoredEndingByItsTitle() {
	s.withAuthored()
	holds := func() Participant {
		return s.scenes.member(heroID, status.Data{ID: "cursed-rest", Link: "r-1"}, status.Data{ID: "steady", Link: "s-1"})
	}
	short, err := ShortRest(s.ctx, &ShortRestInput{Character: holds().Character, Game: s.scenes.game})
	s.Require().NoError(err)
	long, err := LongRest(s.ctx, &LongRestInput{Character: holds().Character, Game: s.scenes.game})
	s.Require().NoError(err)
	for name, ended := range map[string][]encounter.ActivationResult{"short": short.Ended, "long": long.Ended} {
		s.Require().Len(ended, 1, name)
		s.Equal("Cursed", ended[0].Name, name)
		s.Equal(encounter.MemberID(heroID), ended[0].Address.MemberID, name)
		s.Equal(string(status.ReasonRested), ended[0].Reason, name)
	}
	s.Equal(map[string]string{"steady": "s-1"}, links(short.Character.Statuses))

	left, err := Depart(s.ctx, &DepartInput{Character: s.scenes.member(heroID, status.Data{ID: "cursed-run", Link: "u-1"}).Character, Game: s.scenes.game})
	s.Require().NoError(err)
	s.Require().Len(left.Ended, 1)
	s.Equal("Cursed", left.Ended[0].Name)
	s.Equal(encounter.MemberID(heroID), left.Ended[0].Address.MemberID)
	s.Equal(string(status.ReasonRunEnded), left.Ended[0].Reason)
}
