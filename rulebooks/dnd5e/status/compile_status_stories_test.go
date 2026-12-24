// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// CompileStatusStoriesSuite tells each story under testdata/stories again
// with the statuses CompileStatus writes, at the status level: the bench
// gives, raises and carries steps as the game's courier would, and each
// test asserts what its story's first line says. A story whose status uses
// a word the new shape cannot yet say asserts the gap instead
// (TestGapStories). Stories that give only the rulebook's own conditions
// (poisoned_and_its_cure, poisoned_and_its_turns_run_out,
// poisoned_kept_through_save, counts_itself) compile no author's status;
// an_antidote_that_holds_nothing_still_cures is told here with its
// antidote, a mark, raising Given.
type CompileStatusStoriesSuite struct {
	suite.Suite
}

func TestCompileStatusStoriesSuite(t *testing.T) { suite.Run(t, new(CompileStatusStoriesSuite)) }

// bench is a bench with these statuses.
func (s *CompileStatusStoriesSuite) bench(authored ...compileStatusAuthored) *compileStatusBench {
	return newCompileStatusBench(s.Require(), authored...)
}

// compileStatusTurns is a pointer to n, for an Until's Turns.
func compileStatusTurns(n int) *int { return &n }

// compileStatusMarched is the castle's march to the cells, as the story
// acts_once writes it.
const compileStatusMarched = `{"name":"Marched to the cells","when_given":["fade_out",{"words":"The guards march you to the cells."},{"rounds":5},{"relocate":"the cells"},"fade_in"]}`

// compileStatusShakenToZero is the story damaged's status.
const compileStatusShakenToZero = `{"name":"Shaken","changes":[{"disadvantage":"attacks"}],"maintenance":[{"ends_on":"dropped to zero"}],"again":"refused"}`

func (s *CompileStatusStoriesSuite) TestRoundsEndIt() {
	b := s.bench(compileStatusAuthored{id: "drunk", doc: drunk, until: &status.Until{Rounds: 3}})
	b.give("Alice", "Alice", "drunk")
	s.Equal([]status.Count{{Name: status.CountRounds, Rounds: 3}}, b.counts["Alice"], "world time is asked to count three rounds")
	s.Equal(status.ModeDisadvantage, b.mode("Alice", status.Attack))
	b.hear("Alice", status.Lapsed, effects.Facts{status.FacetCount: "other"}, nil)
	s.Equal([]string{"drunk"}, b.names("Alice"))
	b.hear("Alice", status.Lapsed, effects.Facts{status.FacetCount: status.CountRounds}, nil)
	s.Empty(b.names("Alice"))
	s.Equal(status.ReasonExpired, b.whys("Alice")["drunk"])
}

func (s *CompileStatusStoriesSuite) TestRestEndsIt() {
	b := s.bench(compileStatusAuthored{id: "drunk", doc: drunk, until: &status.Until{Rounds: 3}})
	b.give("Alice", "Alice", "drunk")
	b.hear("Alice", status.ShortRest, nil, nil)
	s.Empty(b.names("Alice"))
	s.Equal(status.ReasonRested, b.whys("Alice")["drunk"])
}

func (s *CompileStatusStoriesSuite) TestAMark() {
	b := s.bench(compileStatusAuthored{id: "marked", doc: `{"name":"Marked","maintenance":[{"ends_on":"fight ends"}]}`})
	b.give("Alice", "Alice", "marked")
	s.Equal([]string{"marked"}, b.names("Alice"), "a mark is held")
	s.Empty(b.held["Alice"][0].Effects, "and changes nothing")
	b.hear("Alice", status.FightEnd, nil, nil)
	s.Empty(b.names("Alice"))
	s.Equal(status.ReasonFightEnded, b.whys("Alice")["marked"])
}

func (s *CompileStatusStoriesSuite) TestActsOnce() {
	b := s.bench(compileStatusAuthored{id: "marched", doc: compileStatusMarched})
	b.give("Alice", "Alice", "marched")
	s.Equal([]status.Do{
		status.Show{Screen: status.ScreenFadeOut},
		status.Show{Screen: status.ScreenWords, Words: "The guards march you to the cells."},
		status.Pass{Rounds: 5},
		status.Relocate{To: "the cells"},
		status.Show{Screen: status.ScreenFadeIn},
	}, b.acts["Alice"], "it acts once, in the author's order")
	s.Empty(b.names("Alice"), "and nothing is held")
}

func (s *CompileStatusStoriesSuite) TestTwoHolders() {
	b := s.bench(compileStatusAuthored{id: "drunk", doc: drunk})
	b.give("Alice", "Alice", "drunk")
	b.give("Bob", "Bob", "drunk")
	b.hear("Bob", status.LongRest, nil, nil)
	s.Empty(b.names("Bob"))
	s.Equal([]string{"drunk"}, b.names("Alice"), "only Bob's ends")
}

func (s *CompileStatusStoriesSuite) TestDamaged() {
	b := s.bench(compileStatusAuthored{id: "shaken", doc: compileStatusShakenToZero})
	b.give("Alice", "Alice", "shaken")
	b.hurt("Alice", 8, false)
	s.Equal([]string{"shaken"}, b.names("Alice"), "a hit that leaves hit points ends nothing")
	b.hurt("Alice", 12, true)
	s.Empty(b.names("Alice"))
	s.Equal(status.ReasonDroppedToZero, b.whys("Alice")["shaken"])
}

// turnEnds is who's turn ending n times.
func (b *compileStatusBench) turnEnds(who string, n int) {
	for range n {
		b.hear(who, status.TurnEnd, nil, nil)
	}
}

func (s *CompileStatusStoriesSuite) TestDrunkSixTurns() {
	b := s.bench(compileStatusAuthored{id: "drunk", doc: drunk, until: &status.Until{Turns: compileStatusTurns(6)}})
	b.give("Alice", "Alice", "drunk")
	b.held["Bob"] = nil
	b.turnEnds("Bob", 1)
	s.Equal(6, b.held["Alice"][0].Resources["turns"].Have, "only Alice's turns count")
	b.turnEnds("Alice", 5)
	s.Equal(1, b.held["Alice"][0].Resources["turns"].Have)
	b.turnEnds("Alice", 1)
	s.Empty(b.names("Alice"), "its turns ran out")
	s.Equal(status.ReasonExpired, b.whys("Alice")["drunk"], "the word's reason, not the leaf's emptied")
}

func (s *CompileStatusStoriesSuite) TestTurnsRestEndsItFirst() {
	b := s.bench(compileStatusAuthored{id: "drunk", doc: drunk, until: &status.Until{Turns: compileStatusTurns(6)}})
	b.give("Alice", "Alice", "drunk")
	b.turnEnds("Alice", 2)
	b.hear("Alice", status.LongRest, nil, nil)
	s.Empty(b.names("Alice"))
	s.Equal(status.ReasonRested, b.whys("Alice")["drunk"])
}

func (s *CompileStatusStoriesSuite) TestTurnsCountKeptThroughSave() {
	b := s.bench(compileStatusAuthored{id: "drunk", doc: drunk, until: &status.Until{Turns: compileStatusTurns(6)}})
	b.give("Alice", "Alice", "drunk")
	b.turnEnds("Alice", 2)
	b.reload("Alice")
	s.Equal(4, b.held["Alice"][0].Resources["turns"].Have, "the turns left are the same")
	b.turnEnds("Alice", 4)
	s.Empty(b.names("Alice"))
}

func (s *CompileStatusStoriesSuite) TestTurnsAndRounds() {
	b := s.bench(compileStatusAuthored{id: "drunk", doc: drunk, until: &status.Until{Rounds: 3, Turns: compileStatusTurns(6)}})
	b.give("Alice", "Alice", "drunk")
	b.turnEnds("Alice", 3)
	b.hear("Alice", status.Lapsed, effects.Facts{status.FacetCount: status.CountRounds}, nil)
	s.Empty(b.names("Alice"), "the rounds run out first")
	s.Equal(status.ReasonExpired, b.whys("Alice")["drunk"])
}

func (s *CompileStatusStoriesSuite) TestFourTurnsAfterCoffee() {
	b := s.bench(compileStatusAuthored{id: "drunk", doc: drunkAfterCoffee}, compileStatusAuthored{id: "coffee", doc: coffee})
	b.give("Alice", "Alice", "drunk")
	b.turnEnds("Alice", 3)
	s.Equal([]string{"drunk"}, b.names("Alice"), "nothing counts until the coffee")
	b.give("Alice", "Alice", "coffee")
	b.held["Bob"] = nil
	b.turnEnds("Bob", 4)
	b.turnEnds("Alice", 3)
	s.Contains(b.names("Alice"), "drunk", "only her own turns count")
	b.turnEnds("Alice", 1)
	s.NotContains(b.names("Alice"), "drunk")
	s.Contains(b.names("Alice"), "coffee")
}

func (s *CompileStatusStoriesSuite) TestTheCoffeeNeverComes() {
	b := s.bench(compileStatusAuthored{id: "drunk", doc: drunkAfterCoffee})
	b.give("Alice", "Alice", "drunk")
	b.turnEnds("Alice", 10)
	s.Equal([]string{"drunk"}, b.names("Alice"))
	b.hear("Alice", status.ShortRest, nil, nil)
	s.Empty(b.names("Alice"))
}

func (s *CompileStatusStoriesSuite) TestASecondCupChangesNothing() {
	b := s.bench(compileStatusAuthored{id: "drunk", doc: drunkAfterCoffee}, compileStatusAuthored{id: "coffee", doc: coffee})
	b.give("Alice", "Alice", "drunk")
	b.give("Alice", "Alice", "coffee")
	b.turnEnds("Alice", 2)
	b.give("Alice", "Alice", "coffee")
	s.Equal(2, b.held["Alice"][0].Resources["after-given"].Have, "the count runs on from the first cup")
	b.turnEnds("Alice", 2)
	s.NotContains(b.names("Alice"), "drunk")
}

func (s *CompileStatusStoriesSuite) TestAfterGivenKeptThroughSave() {
	b := s.bench(compileStatusAuthored{id: "drunk", doc: drunkAfterCoffee}, compileStatusAuthored{id: "coffee", doc: coffee})
	b.give("Alice", "Alice", "drunk")
	b.reload("Alice")
	b.turnEnds("Alice", 2)
	s.Equal([]string{"drunk"}, b.names("Alice"), "still waiting")
	b.give("Alice", "Alice", "coffee")
	b.turnEnds("Alice", 1)
	b.reload("Alice")
	b.turnEnds("Alice", 2)
	s.Contains(b.names("Alice"), "drunk")
	b.turnEnds("Alice", 1)
	s.NotContains(b.names("Alice"), "drunk")
}

func (s *CompileStatusStoriesSuite) TestDrunkComposed() {
	b := s.bench(compileStatusAuthored{id: "drunk", doc: drunkComposed, until: &status.Until{Turns: compileStatusTurns(6)}},
		compileStatusAuthored{id: "coffee", doc: coffee})
	b.give("Alice", "Alice", "drunk")
	s.Equal(status.ModeDisadvantage, b.mode("Alice", status.Save))
	s.Equal(status.ModeDisadvantage, b.mode("Alice", status.Attack))
	b.turnEnds("Alice", 4)
	b.give("Alice", "Alice", "coffee")
	b.turnEnds("Alice", 1)
	s.Contains(b.names("Alice"), "drunk")
	b.turnEnds("Alice", 1)
	s.NotContains(b.names("Alice"), "drunk", "the six run out before the four")
}

func (s *CompileStatusStoriesSuite) TestFourRoundsAfterCoffee() {
	b := s.bench(compileStatusAuthored{id: "drunk", doc: drunkAfterRounds}, compileStatusAuthored{id: "coffee", doc: coffee})
	b.give("Alice", "Alice", "drunk")
	b.turnEnds("Alice", 5)
	s.Empty(b.counts["Alice"], "no count before the coffee")
	b.give("Alice", "Alice", "coffee")
	s.Equal([]status.Count{{Name: "after-given", Rounds: 4}}, b.counts["Alice"])
	b.hear("Alice", status.Lapsed, effects.Facts{status.FacetCount: "after-given"}, nil)
	s.NotContains(b.names("Alice"), "drunk")
	s.Equal(status.ReasonExpired, b.whys("Alice")["drunk"])
}

func (s *CompileStatusStoriesSuite) TestASecondCupDoesNotRestartRounds() {
	b := s.bench(compileStatusAuthored{id: "drunk", doc: drunkAfterRounds}, compileStatusAuthored{id: "coffee", doc: coffee})
	b.give("Alice", "Alice", "drunk")
	b.give("Alice", "Alice", "coffee")
	b.give("Alice", "Alice", "coffee")
	s.Equal([]status.Count{{Name: "after-given", Rounds: 4}}, b.counts["Alice"], "one count, from the first cup")
}

func (s *CompileStatusStoriesSuite) TestNoCoffeeNoRoundCount() {
	b := s.bench(compileStatusAuthored{id: "drunk", doc: drunkAfterRounds})
	b.give("Alice", "Alice", "drunk")
	s.Empty(b.counts["Alice"])
	b.hear("Alice", status.LongRest, nil, nil)
	s.Empty(b.names("Alice"))
}

func (s *CompileStatusStoriesSuite) TestRoundsAfterCoffeeThroughSave() {
	b := s.bench(compileStatusAuthored{id: "drunk", doc: drunkAfterRounds}, compileStatusAuthored{id: "coffee", doc: coffee})
	b.give("Alice", "Alice", "drunk")
	b.reload("Alice")
	b.give("Alice", "Alice", "coffee")
	b.reload("Alice")
	b.give("Alice", "Alice", "coffee")
	s.Len(b.counts["Alice"], 1, "a load does not start the count again")
	b.hear("Alice", status.Lapsed, effects.Facts{status.FacetCount: "after-given"}, nil)
	s.NotContains(b.names("Alice"), "drunk")
}

func (s *CompileStatusStoriesSuite) TestTheKeeperStartsTheRoundCount() {
	kept := `{"name":"Drunk","kept_by":"giver","changes":[{"disadvantage":"saves"}],"maintenance":[{"ends_on":"rest"},{"ends_after_given":{"status":"coffee","rounds":4}}],"again":"refused"}`
	b := s.bench(compileStatusAuthored{id: "drunk", doc: kept}, compileStatusAuthored{id: "coffee", doc: coffee})
	b.give("Alice", "Bob", "drunk")
	b.give("Bob", "Bob", "coffee")
	s.Empty(b.counts["Bob"], "the receiver's coffee starts nothing")
	s.Empty(b.counts["Alice"])
	b.give("Alice", "Alice", "coffee")
	s.Equal([]status.Count{{Name: "after-given", Rounds: 4}}, b.counts["Alice"], "the keeper's coffee does")
	b.hear("Alice", status.Lapsed, effects.Facts{status.FacetCount: "after-given"}, nil)
	s.NotContains(b.names("Bob"), "drunk", "and its lapse ends it for the receiver")
}

func (s *CompileStatusStoriesSuite) TestDamagedEndsIt() {
	b := s.bench(compileStatusAuthored{id: "dazed", doc: dazed})
	b.give("Alice", "Alice", "dazed")
	b.held["Bob"] = nil
	b.hurt("Bob", 5, false)
	s.Equal([]string{"dazed"}, b.names("Alice"), "another's damage leaves it")
	b.hurt("Alice", 5, false)
	s.Empty(b.names("Alice"))
	s.Equal(status.ReasonDamaged, b.whys("Alice")["dazed"])
}

func (s *CompileStatusStoriesSuite) TestAsleepUntilDamagedOrShaken() {
	b := s.bench(compileStatusAuthored{id: "asleep", doc: asleep}, compileStatusAuthored{id: "shaken", doc: shaken})
	b.give("Alice", "Alice", "asleep")
	b.give("Bob", "Bob", "asleep")
	b.give("Alice", "Alice", "shaken")
	s.Equal([]string{"shaken"}, b.names("Alice"), "being given shaken ends it")
	b.hurt("Bob", 3, false)
	s.Empty(b.names("Bob"), "and so does damage")
}

func (s *CompileStatusStoriesSuite) TestAsleepComposed() {
	b := s.bench(compileStatusAuthored{id: "asleep", doc: asleepComposed}, compileStatusAuthored{id: "shaken", doc: shaken})
	b.give("Alice", "Alice", "asleep")
	cannot := status.Of[status.Cannot](asked(b.held["Alice"], event(status.Can, nil)))
	s.Equal([]status.Cannot{{What: []effects.Value{"move", "act", "notice", "speak"}}}, cannot)
	b.give("Alice", "Alice", "shaken")
	s.NotContains(b.names("Alice"), "asleep")
}

func (s *CompileStatusStoriesSuite) TestAStatusThatOnlySilences() {
	b := s.bench(compileStatusAuthored{id: "hushed", doc: hushed})
	b.give("Alice", "Alice", "hushed")
	cannot := status.Of[status.Cannot](asked(b.held["Alice"], event(status.Can, nil)))
	s.Equal([]status.Cannot{{What: []effects.Value{"speak"}}}, cannot)
	b.hear("Alice", status.LongRest, nil, nil)
	s.Empty(b.names("Alice"))
}

func (s *CompileStatusStoriesSuite) TestNextTurnAwaitsItsOwnCount() {
	b := s.bench(compileStatusAuthored{id: "shaken", doc: shaken})
	b.give("Alice", "Alice", "shaken")
	s.Equal([]status.Count{{Name: "ends-0", Rounds: 1, OutsideFight: true}}, b.counts["Alice"], "one world round, for a holder outside a fight")
	b.hear("Alice", status.Lapsed, effects.Facts{status.FacetCount: "ends-0"}, nil)
	s.Empty(b.names("Alice"))
	s.Equal(status.ReasonNextTurn, b.whys("Alice")["shaken"])

	b.give("Alice", "Alice", "shaken")
	b.hear("Alice", status.TurnStart, nil, nil)
	s.Empty(b.names("Alice"), "or its holder's next turn")
}

func (s *CompileStatusStoriesSuite) TestCurseLiftedByBlessing() {
	b := s.bench(compileStatusAuthored{id: "cursed", doc: cursed}, compileStatusAuthored{id: "blessing-of-kathy", doc: kathysBlessing})
	b.give("Alice", "Alice", "cursed")
	b.hear("Alice", status.LongRest, nil, nil)
	b.hear("Alice", status.FightEnd, nil, nil)
	s.Equal([]string{"cursed"}, b.names("Alice"), "a rest and a fight's end do not lift it")
	b.give("Kathy", "Alice", "blessing-of-kathy")
	s.Equal([]string{"blessing-of-kathy"}, b.names("Alice"))
	s.Equal(status.ReasonGiven, b.whys("Alice")["cursed"])
}

func (s *CompileStatusStoriesSuite) TestBlessingFirst() {
	b := s.bench(compileStatusAuthored{id: "cursed", doc: cursed}, compileStatusAuthored{id: "blessing-of-kathy", doc: kathysBlessing})
	b.give("Kathy", "Alice", "blessing-of-kathy")
	b.give("Alice", "Alice", "cursed")
	s.Equal([]string{"blessing-of-kathy", "cursed"}, b.names("Alice"))
}

func (s *CompileStatusStoriesSuite) TestCurseLiftedForItsHolderOnly() {
	b := s.bench(compileStatusAuthored{id: "cursed", doc: cursed}, compileStatusAuthored{id: "blessing-of-kathy", doc: kathysBlessing})
	b.give("Alice", "Alice", "cursed")
	b.give("Bob", "Bob", "cursed")
	b.give("Kathy", "Bob", "blessing-of-kathy")
	s.Equal([]string{"cursed"}, b.names("Alice"))
	s.Equal([]string{"blessing-of-kathy"}, b.names("Bob"))
}

func (s *CompileStatusStoriesSuite) TestCurseLiftedAfterASave() {
	b := s.bench(compileStatusAuthored{id: "cursed", doc: cursed}, compileStatusAuthored{id: "blessing-of-kathy", doc: kathysBlessing})
	b.give("Alice", "Alice", "cursed")
	b.reload("Alice")
	b.give("Kathy", "Alice", "blessing-of-kathy")
	s.Equal([]string{"blessing-of-kathy"}, b.names("Alice"))
}

func (s *CompileStatusStoriesSuite) TestCurseLiftedByARulebookCondition() {
	b := s.bench(compileStatusAuthored{id: "cursed", doc: cursedUntilProne})
	b.give("Alice", "Alice", "cursed")
	b.hear("Alice", status.Given, effects.Facts{status.FacetStatus: "prone"}, nil)
	s.Empty(b.names("Alice"), "the rules' prone lifts it: a game's statuses are one namespace")
}

func (s *CompileStatusStoriesSuite) TestAnAntidoteThatHoldsNothingStillCures() {
	b := s.bench(compileStatusAuthored{id: "antidote", doc: antidote})
	b.give("Alice", "Alice", "poisoned")
	s.Equal([]string{"poisoned"}, b.names("Alice"), "the rulebook's poisoned")
	b.give("Alice", "Alice", "antidote")
	s.NotContains(b.names("Alice"), "poisoned", "being given the antidote cures")
	s.Equal(status.ReasonCured, b.whys("Alice")["poisoned"])
}

func (s *CompileStatusStoriesSuite) TestKathyKeepsABlessingUpForAlice() {
	b := s.bench(compileStatusAuthored{id: "kathys-blessing", doc: keptBlessingDoc})
	b.give("Kathy", "Alice", "kathys-blessing")
	s.Equal([]string{"kathys-blessing"}, b.names("Alice"))
	s.Equal([]string{"kathys-blessing" + status.KeptSuffix}, b.names("Kathy"), "Kathy keeps the record")
	s.Equal(status.ModeAdvantage, b.mode("Alice", status.Save))
	s.Equal(status.ModeNormal, b.mode("Kathy", status.Save), "the keeper is not blessed")
	b.hurt("Alice", 5, false)
	s.Equal([]string{"kathys-blessing"}, b.names("Alice"), "Alice's damage does not end it")
	b.hurt("Kathy", 5, false)
	s.Empty(b.names("Alice"), "Kathy's does")
	s.Empty(b.names("Kathy"))
	s.Equal(status.ReasonDamaged, b.whys("Kathy")["kathys-blessing"+status.KeptSuffix])
}

func (s *CompileStatusStoriesSuite) TestTheKeeperRests() {
	b := s.bench(compileStatusAuthored{id: "kathys-blessing", doc: keptBlessingDoc})
	b.give("Kathy", "Alice", "kathys-blessing")
	b.hear("Alice", status.LongRest, nil, nil)
	s.Equal([]string{"kathys-blessing"}, b.names("Alice"), "Alice resting does not end it")
	b.hear("Kathy", status.LongRest, nil, nil)
	s.Empty(b.names("Alice"), "Kathy resting does")
}

func (s *CompileStatusStoriesSuite) TestAKeeperIsNotGivenWhatSheKeeps() {
	b := s.bench(compileStatusAuthored{id: "cursed", doc: cursedByKathysBlessing}, compileStatusAuthored{id: "kathys-blessing", doc: keptBlessingDoc})
	b.give("Kathy", "Kathy", "cursed")
	b.give("Kathy", "Alice", "kathys-blessing")
	s.Contains(b.names("Kathy"), "cursed", "keeping it is not being given it")
	b.give("Bob", "Kathy", "kathys-blessing")
	s.NotContains(b.names("Kathy"), "cursed", "being given it lifts the curse")
}

func (s *CompileStatusStoriesSuite) TestAKeptStatusIsKeptThroughASaveAndALoad() {
	for _, order := range [][]string{{"Kathy", "Alice"}, {"Alice", "Kathy"}} {
		b := s.bench(compileStatusAuthored{id: "kathys-blessing", doc: keptBlessingDoc})
		b.give("Kathy", "Alice", "kathys-blessing")
		b.reload(order[0])
		b.reload(order[1])
		b.hurt("Kathy", 5, false)
		s.Empty(b.names("Alice"), "loaded %v", order)
	}
}

func (s *CompileStatusStoriesSuite) TestKathyConcentratesOnABlessingForAlice() {
	b := s.bench(compileStatusAuthored{id: "kathys-blessing", doc: concentrationBlessingDoc})
	b.give("Kathy", "Alice", "kathys-blessing")
	s.ElementsMatch([]string{"kathys-blessing" + status.KeptSuffix, status.ConcentratingID}, b.names("Kathy"))
	b.hurt("Alice", 8, false)
	s.Empty(b.asked["Alice"], "Alice taking damage asks nothing")
	b.rolls["Kathy"] = []int{14, 9}
	b.hurt("Kathy", 8, false)
	s.Equal(10, b.asked["Kathy"][0].DC, "10 or half the damage, the higher")
	s.Equal(effects.Value("con"), b.asked["Kathy"][0].Ability)
	s.Equal([]string{"kathys-blessing"}, b.names("Alice"), "a 14 holds it")
	b.hurt("Kathy", 30, false)
	s.Equal(15, b.asked["Kathy"][1].DC)
	s.Empty(b.names("Alice"), "a 9 against 15 loses it")
	s.Empty(b.names("Kathy"))
}

func (s *CompileStatusStoriesSuite) TestTheKeeperGoesDown() {
	b := s.bench(compileStatusAuthored{id: "kathys-blessing", doc: concentrationBlessingDoc})
	b.give("Kathy", "Alice", "kathys-blessing")
	b.hurt("Kathy", 60, true)
	s.Empty(b.names("Alice"))
	s.Empty(b.asked["Kathy"], "no saving throw is asked for that hit")
}

func (s *CompileStatusStoriesSuite) TestOneAtATime() {
	b := s.bench(compileStatusAuthored{id: "kathys-blessing", doc: concentrationBlessingDoc}, compileStatusAuthored{id: "kathys-ward", doc: kathysWard})
	b.give("Kathy", "Alice", "kathys-blessing")
	b.give("Kathy", "Bob", "kathys-ward")
	s.Empty(b.names("Alice"), "the second concentration ends the first")
	s.Equal([]string{"kathys-ward"}, b.names("Bob"))
	s.ElementsMatch([]string{"kathys-ward" + status.KeptSuffix, status.ConcentratingID}, b.names("Kathy"))
}

func (s *CompileStatusStoriesSuite) TestTwoKeepersDoNotCompete() {
	b := s.bench(compileStatusAuthored{id: "kathys-blessing", doc: concentrationBlessingDoc}, compileStatusAuthored{id: "bobs-blessing", doc: bobsBlessing})
	b.give("Kathy", "Alice", "kathys-blessing")
	b.give("Bob", "Kathy", "bobs-blessing")
	s.Equal([]string{"kathys-blessing"}, b.names("Alice"))
	s.Contains(b.names("Kathy"), "bobs-blessing")
}

func (s *CompileStatusStoriesSuite) TestSheConcentratesOnHerOwn() {
	b := s.bench(compileStatusAuthored{id: "focus", doc: focusDoc})
	b.give("Alice", "Alice", "focus")
	s.ElementsMatch([]string{"focus", status.ConcentratingID}, b.names("Alice"))
	b.rolls["Alice"] = []int{3}
	b.hurt("Alice", 4, false)
	s.Empty(b.names("Alice"), "a failed save ends it")
}

func (s *CompileStatusStoriesSuite) TestConcentrationIsKeptThroughASaveAndALoad() {
	b := s.bench(compileStatusAuthored{id: "kathys-blessing", doc: concentrationBlessingDoc})
	b.give("Kathy", "Alice", "kathys-blessing")
	b.reload("Kathy")
	b.reload("Alice")
	b.rolls["Kathy"] = []int{2}
	b.hurt("Kathy", 4, false)
	s.Len(b.asked["Kathy"], 1, "Kathy is still asked")
	s.Empty(b.names("Alice"), "and still loses it")
}

func (s *CompileStatusStoriesSuite) TestAPrayerKeptOnAWisdomSave() {
	b := s.bench(compileStatusAuthored{id: "kathys-prayer", doc: prayerDoc})
	b.give("Kathy", "Alice", "kathys-prayer")
	b.rolls["Kathy"] = []int{4}
	b.hurt("Kathy", 4, false)
	s.Equal(effects.Value("wis"), b.asked["Kathy"][0].Ability)
	s.Empty(b.names("Alice"))
}

func (s *CompileStatusStoriesSuite) TestAnotherSaveIsStillOneAtATime() {
	b := s.bench(compileStatusAuthored{id: "kathys-blessing", doc: concentrationBlessingDoc}, compileStatusAuthored{id: "kathys-prayer", doc: prayerDoc})
	b.give("Kathy", "Alice", "kathys-blessing")
	b.give("Kathy", "Bob", "kathys-prayer")
	s.Empty(b.names("Alice"))
	s.Equal([]string{"kathys-prayer"}, b.names("Bob"))
	b.rolls["Kathy"] = []int{20}
	b.hurt("Kathy", 4, false)
	s.Equal(effects.Value("wis"), b.asked["Kathy"][0].Ability, "the standing concentration's save")
}

func (s *CompileStatusStoriesSuite) TestAFearThrownOffWhenStruck() {
	b := s.bench(compileStatusAuthored{id: "fear", doc: fearDoc})
	b.give("Alice", "Alice", "fear")
	b.rolls["Alice"] = []int{11, 12}
	b.hurt("Alice", 3, false)
	s.Equal(12, b.asked["Alice"][0].DC)
	s.Equal([]string{"fear"}, b.names("Alice"), "an 11 fails, and a failure ends nothing")
	b.hurt("Alice", 3, false)
	s.Empty(b.names("Alice"), "a success shakes it off")
}

func (s *CompileStatusStoriesSuite) TestATipsyGuardSways() {
	b := s.bench(compileStatusAuthored{id: "tipsy", doc: tipsyDoc})
	b.give("Bob", "Bob", "tipsy")
	seen := status.SeenFrom(b.held["Bob"].Ask(event(status.Appearance, nil)))
	s.Equal([]status.SeenDoing{{Activity: "dnd5e:activities:drunken-sway", Status: "tipsy"}}, seen.Body)
	b.hear("Bob", status.LongRest, nil, nil)
	s.Empty(status.SeenFrom(b.held["Bob"].Ask(event(status.Appearance, nil))).Body)
}

func (s *CompileStatusStoriesSuite) TestDrunkAndOnFire() {
	b := s.bench(compileStatusAuthored{id: "tipsy", doc: tipsyDoc}, compileStatusAuthored{id: "on-fire", doc: burningDoc})
	b.give("Alice", "Alice", "tipsy")
	b.give("Alice", "Alice", "on-fire")
	seen := status.SeenFrom(b.held["Alice"].Ask(event(status.Appearance, nil)))
	s.Equal([]status.SeenDoing{{Activity: "dnd5e:activities:drunken-sway", Status: "tipsy"}}, seen.Body)
	s.Equal([]status.SeenDrawn{{Visual: "dnd5e:visuals:flames", Statuses: []string{"on-fire"}}}, seen.Drawn)
}

func (s *CompileStatusStoriesSuite) TestOnFireAndPoisoned() {
	b := s.bench(compileStatusAuthored{id: "on-fire", doc: burningDoc}, compileStatusAuthored{id: "bubbles", doc: bubblesDoc})
	b.give("Alice", "Alice", "on-fire")
	b.give("Alice", "Alice", "bubbles")
	s.Len(status.SeenFrom(b.held["Alice"].Ask(event(status.Appearance, nil))).Drawn, 2)
	b.hear("Alice", status.FightEnd, nil, nil)
	s.Equal([]status.SeenDrawn{{Visual: "dnd5e:visuals:green-bubbles", Statuses: []string{"bubbles"}}},
		status.SeenFrom(b.held["Alice"].Ask(event(status.Appearance, nil))).Drawn)
}

func (s *CompileStatusStoriesSuite) TestOneThingAtATimeForTheBody() {
	b := s.bench(compileStatusAuthored{id: "tipsy", doc: tipsyDoc}, compileStatusAuthored{id: "slumped", doc: slumpedUntilNextTurn})
	b.give("Alice", "Alice", "tipsy")
	b.give("Alice", "Alice", "slumped")
	body := status.SeenFrom(b.held["Alice"].Ask(event(status.Appearance, nil))).Body
	s.Equal("dnd5e:activities:slumped", body[0].Activity, "the one given last plays")
	b.hear("Alice", status.TurnStart, nil, nil)
	body = status.SeenFrom(b.held["Alice"].Ask(event(status.Appearance, nil))).Body
	s.Equal([]status.SeenDoing{{Activity: "dnd5e:activities:drunken-sway", Status: "tipsy"}}, body, "the sway plays again")
}

func (s *CompileStatusStoriesSuite) TestOnTheOneWhoReceivedIt() {
	b := s.bench(compileStatusAuthored{id: "trance", doc: tranceDoc})
	b.give("Kathy", "Alice", "trance")
	s.Len(status.SeenFrom(b.held["Alice"].Ask(event(status.Appearance, nil))).Body, 1)
	s.Empty(status.SeenFrom(b.held["Kathy"].Ask(event(status.Appearance, nil))).Body, "the keeper is seen as nothing")
}

func (s *CompileStatusStoriesSuite) TestSheThrowsItOff() {
	b := s.bench(compileStatusAuthored{id: "held-fast", doc: heldFastDoc, until: &status.Until{Save: &conSave13}})
	b.give("Alice", "Alice", "held-fast")
	b.rolls["Alice"] = []int{9, 15}
	b.held["Bob"] = nil
	b.turnEnds("Bob", 1)
	s.Empty(b.asked["Bob"], "nothing is asked of Bob")
	b.turnEnds("Alice", 1)
	s.Equal([]string{"held-fast"}, b.names("Alice"), "a 9 fails")
	b.turnEnds("Alice", 1)
	s.Empty(b.names("Alice"), "a 15 throws it off")
	s.Equal(status.AskSave{To: "holder", Ability: "con", DC: 13, For: status.ForThrowOff}, b.asked["Alice"][0])
}

func (s *CompileStatusStoriesSuite) TestTheCountRunsOutFirst() {
	b := s.bench(compileStatusAuthored{id: "held-fast", doc: heldFastDoc, until: &status.Until{Turns: compileStatusTurns(2), Save: &conSave13}})
	b.give("Alice", "Alice", "held-fast")
	b.rolls["Alice"] = []int{9}
	b.turnEnds("Alice", 1)
	s.Len(b.asked["Alice"], 1)
	b.turnEnds("Alice", 1)
	s.Empty(b.names("Alice"))
	s.Len(b.asked["Alice"], 1, "the count ran out first, so nothing was left to ask")
}

func (s *CompileStatusStoriesSuite) TestTheSaveIsKeptThroughASaveAndALoad() {
	b := s.bench(compileStatusAuthored{id: "held-fast", doc: heldFastDoc, until: &status.Until{Save: &conSave13}})
	b.give("Alice", "Alice", "held-fast")
	b.reload("Alice")
	b.rolls["Alice"] = []int{15}
	b.turnEnds("Alice", 1)
	s.Empty(b.names("Alice"))
}

// TestGapStories is every story whose status writes a word the new shape
// cannot yet say: CompileStatus refuses it with the gap, at the word. Only
// turns_halve_when_given is left; it waits on the leaf's halving amount.
func (s *CompileStatusStoriesSuite) TestGapStories() {
	for _, tc := range []struct {
		stories []string
		until   *status.Until
		doc     string
		path    string
	}{
		{[]string{"coffee_halves_what_is_left", "every_cup_halves_again", "coffee_on_the_last_turn",
			"halved_count_kept_through_save", "given_until_a_rest_nothing_to_halve"}, &status.Until{Turns: compileStatusTurns(8)}, drunkHalvesDoc, "maintenance[1]"},
		{[]string{"drunk_both_coffees"}, &status.Until{Turns: compileStatusTurns(8)}, drunkBothCoffees, "maintenance[2]"},
		{[]string{"a_mark_halves_the_turns_once"}, &status.Until{Turns: compileStatusTurns(8)}, drunkHalvedByTea, "maintenance[1]"},
		{[]string{"a_rulebook_condition_halves_the_turns_once"}, &status.Until{Turns: compileStatusTurns(8)}, drunkHalvedByProne, "maintenance[1]"},
	} {
		_, err := status.CompileStatus(&status.CompileInput{ID: "authored", Status: json.RawMessage(tc.doc), Until: tc.until, AllowUnreleased: true})
		s.ErrorIs(err, status.ErrStatusGap, "%v", tc.stories)
		s.ErrorIs(err, status.ErrBadStatus, "%v", tc.stories)
		var refusal *status.Refusal
		s.Require().ErrorAs(err, &refusal)
		if tc.path != "" {
			s.Equal(tc.path, refusal.Path, "%v", tc.stories)
		}
		_, err = status.Compile(&status.CompileInput{ID: "authored", Status: json.RawMessage(tc.doc), Until: tc.until, AllowUnreleased: true})
		s.NoError(err, "Compile takes it: %v", tc.stories)
	}
}

// one_song_at_a_time: a second song of Kathy's ends the first, on Alice,
// and Bob's stands.
func (s *CompileStatusStoriesSuite) TestOneSongAtATime() {
	b := s.bench(compileStatusAuthored{id: "kathys-song", doc: kathysSong}, compileStatusAuthored{id: "kathys-second-song", doc: bobsSong})
	b.give("Kathy", "Alice", "kathys-song")
	s.ElementsMatch([]string{"kathys-song" + status.KeptSuffix, status.GroupPrefix + "song"}, b.names("Kathy"))
	b.give("Kathy", "Bob", "kathys-second-song")
	s.Empty(b.names("Alice"), "the second song of the group ends the first")
	s.Equal(effects.Ended, b.whys("Alice")["kathys-song"], "its keeper ended it")
	s.Equal([]string{"kathys-second-song"}, b.names("Bob"))
	s.ElementsMatch([]string{"kathys-second-song" + status.KeptSuffix, status.GroupPrefix + "song"}, b.names("Kathy"))
}

// two_singers: each keeper keeps one of the group, and both stand.
func (s *CompileStatusStoriesSuite) TestTwoSingers() {
	b := s.bench(compileStatusAuthored{id: "kathys-song", doc: kathysSong}, compileStatusAuthored{id: "bobs-song", doc: bobsSong})
	b.give("Kathy", "Alice", "kathys-song")
	b.give("Bob", "Kathy", "bobs-song")
	s.Equal([]string{"kathys-song"}, b.names("Alice"))
	s.Contains(b.names("Kathy"), "bobs-song")
	s.Contains(b.names("Kathy"), status.GroupPrefix+"song", "Kathy's own group status")
	s.Contains(b.names("Bob"), status.GroupPrefix+"song", "and Bob's")
}

// a_song_is_kept_through_a_save_and_a_load: after a save and a load a
// second song still replaces the first.
func (s *CompileStatusStoriesSuite) TestASongIsKeptThroughASaveAndALoad() {
	b := s.bench(compileStatusAuthored{id: "kathys-song", doc: kathysSong}, compileStatusAuthored{id: "kathys-second-song", doc: bobsSong})
	b.give("Kathy", "Alice", "kathys-song")
	for _, m := range b.members() {
		b.reload(m)
	}
	b.give("Kathy", "Bob", "kathys-second-song")
	s.Empty(b.names("Alice"))
	s.Equal([]string{"kathys-second-song"}, b.names("Bob"))
}

// a_song_and_a_spell_together: a song and a concentration are different
// groups, so both stand; a second concentration ends the blessing only.
func (s *CompileStatusStoriesSuite) TestASongAndASpellTogether() {
	b := s.bench(compileStatusAuthored{id: "kathys-song", doc: kathysSong},
		compileStatusAuthored{id: "kathys-blessing", doc: concentrationBlessingDoc}, compileStatusAuthored{id: "kathys-ward", doc: kathysWard})
	b.give("Kathy", "Alice", "kathys-song")
	b.give("Kathy", "Bob", "kathys-blessing")
	s.Equal([]string{"kathys-song"}, b.names("Alice"))
	s.Equal([]string{"kathys-blessing"}, b.names("Bob"))
	b.give("Kathy", "Carol", "kathys-ward")
	s.Empty(b.names("Bob"), "the second concentration ends the blessing")
	s.Equal([]string{"kathys-song"}, b.names("Alice"), "and the song stands")
	s.Equal([]string{"kathys-ward"}, b.names("Carol"))
}

// a_song_a_hit_may_break: Kathy hurt is asked a Charisma save of 10 or
// half the damage; a failure ends the song for Alice.
func (s *CompileStatusStoriesSuite) TestASongAHitMayBreak() {
	b := s.bench(compileStatusAuthored{id: "kathys-song", doc: bardsSongDoc})
	b.give("Kathy", "Alice", "kathys-song")
	b.rolls["Kathy"] = []int{12, 9}
	b.hurt("Kathy", 8, false)
	s.Equal(effects.Value("cha"), b.asked["Kathy"][0].Ability)
	s.Equal([]string{"kathys-song"}, b.names("Alice"), "a 12 holds it")
	b.hurt("Kathy", 30, false)
	s.Equal(15, b.asked["Kathy"][1].DC)
	s.Empty(b.names("Alice"), "a 9 against 15 breaks it")
	s.Empty(b.names("Kathy"), "nothing of it is left on its keeper")
}

// she_sings_and_concentrates: one hit asks two saves, the song's first,
// then the blessing's.
func (s *CompileStatusStoriesSuite) TestSheSingsAndConcentrates() {
	b := s.bench(compileStatusAuthored{id: "kathys-song", doc: bardsSongDoc}, compileStatusAuthored{id: "kathys-blessing", doc: concentrationBlessingDoc})
	b.give("Kathy", "Alice", "kathys-song")
	b.give("Kathy", "Bob", "kathys-blessing")
	b.rolls["Kathy"] = []int{20, 20}
	b.hurt("Kathy", 8, false)
	s.Require().Len(b.asked["Kathy"], 2)
	s.Equal([]effects.Value{"cha", "con"}, []effects.Value{b.asked["Kathy"][0].Ability, b.asked["Kathy"][1].Ability})
	s.Equal([]string{"kathys-song"}, b.names("Alice"))
	s.Equal([]string{"kathys-blessing"}, b.names("Bob"))
}

// each_cup_halves_the_rounds_again: 8, 4, 2, 1, then none, and the last
// cup ends it with the giving's reason.
func (s *CompileStatusStoriesSuite) TestEachCupHalvesTheRoundsAgain() {
	b := s.bench(compileStatusAuthored{id: "drunk", doc: drunkHalvesRounds, until: &status.Until{Rounds: 8}}, compileStatusAuthored{id: "coffee", doc: coffee})
	b.give("Alice", "Alice", "drunk")
	for _, left := range []int{4, 2, 1} {
		b.give("Alice", "Alice", "coffee")
		s.Equal(left, b.running["Alice"][status.CountRounds])
		s.Contains(b.names("Alice"), "drunk")
	}
	b.reload("Alice")
	b.give("Alice", "Alice", "coffee")
	s.NotContains(b.names("Alice"), "drunk", "halved to nothing")
	s.Equal(status.ReasonGiven, b.whys("Alice")["drunk"], "its holder was given coffee")
}

// a_second_cup_of_coffee_still_held_halves_again: coffee still held, a
// second cup halves again.
func (s *CompileStatusStoriesSuite) TestASecondCupStillHeldHalvesAgain() {
	b := s.bench(compileStatusAuthored{id: "drunk", doc: drunkHalvesRounds, until: &status.Until{Rounds: 8}}, compileStatusAuthored{id: "coffee", doc: coffee})
	b.give("Alice", "Alice", "drunk")
	b.give("Alice", "Alice", "coffee")
	s.Contains(b.names("Alice"), "coffee")
	b.give("Alice", "Alice", "coffee")
	s.Equal(2, b.running["Alice"][status.CountRounds])
	b.hear("Alice", status.Lapsed, effects.Facts{status.FacetCount: status.CountRounds, status.FacetHalved: status.No}, nil)
	s.NotContains(b.names("Alice"), "drunk")
	s.Equal(status.ReasonExpired, b.whys("Alice")["drunk"], "run out, not halved away")
}

// no_rounds_to_halve: with no rounds set, coffee has nothing to halve.
func (s *CompileStatusStoriesSuite) TestNoRoundsToHalve() {
	b := s.bench(compileStatusAuthored{id: "drunk", doc: drunkHalvesRounds}, compileStatusAuthored{id: "coffee", doc: coffee})
	b.give("Alice", "Alice", "drunk")
	b.give("Alice", "Alice", "coffee")
	s.Equal([]status.Count{{Name: status.CountRounds, Halve: true}}, b.counts["Alice"], "the coffee asks a halving")
	s.Empty(b.running["Alice"], "and with no count started, none is halved")
	s.Contains(b.names("Alice"), "drunk")
	b.hear("Alice", status.LongRest, nil, nil)
	s.NotContains(b.names("Alice"), "drunk")
}

// drunk_both_round_counts: the coffee starts four rounds and halves the
// five left of the giving's count; the two counts are separate.
func (s *CompileStatusStoriesSuite) TestDrunkBothRoundCounts() {
	b := s.bench(compileStatusAuthored{id: "drunk", doc: drunkBothRounds, until: &status.Until{Rounds: 5}}, compileStatusAuthored{id: "coffee", doc: coffee})
	b.give("Alice", "Alice", "drunk")
	b.give("Alice", "Alice", "coffee")
	s.Equal(map[string]int{status.CountRounds: 2, "after-given": 4}, b.running["Alice"])
	b.hear("Alice", status.Lapsed, effects.Facts{status.FacetCount: status.CountRounds, status.FacetHalved: status.No}, nil)
	s.NotContains(b.names("Alice"), "drunk", "the giving's two rounds ran out first")
	s.Equal(status.ReasonExpired, b.whys("Alice")["drunk"])
}
