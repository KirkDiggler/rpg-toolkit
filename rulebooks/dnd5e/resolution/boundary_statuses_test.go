// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// boundarySite is the site the boundary's statuses path is tested with,
// beside the rulebook (raging, guiding_bolt, sanctuary_immune, sneak_attack,
// guided, inspired come from there).
//
//	rager      when doused, gives raging under link rage-1 (its count is asked)
//	counter    a count on a status with no link
//	lapsing    ends on a lapsed "spell" count
//	turnsaver  asks its holder a Con save at the holder's turn end
//	failsaver  asks its holder a Con save at the holder's turn end; ends on a failure
//	turnoffer  offers its holder something at the holder's turn end
//	lapseoffer offers its holder something when a count of its link lapses
//	reactoffer offers its holder something for a reaction at its turn end
//	otherwatch says "watched" when another's turn ends
//	arrived    says "arrived" when relocated, "fight" when a fight starts
//	runner     ends when the run ends
//	halvable   its "spell" count is halved by a giving of dispel; halved away
//	           it ends "given", run out "expired"
//	selfdispel when doused, gives its holder dispel
const boundarySite = `{
  "rager": {"again": "replace", "effects": [{"on": ["doused"], "do": [
    {"kind": "apply", "status": "raging", "to": "holder", "link": "rage-1", "with": {"damage_bonus": 2}}]}]},
  "counter": {"again": "replace", "effects": [{"on": ["doused"], "do": [{"kind": "count", "name": "x", "rounds": 3}]}]},
  "lapsing": {"again": "stack", "ends": [{"on": ["lapsed"], "when": [{"count": ["spell"]}], "why": "expired"}]},
  "turnsaver": {"again": "replace", "effects": [
    {"on": ["turn_end"], "do": [{"kind": "save", "to": "holder", "ability": "con", "dc": 10, "for": "shake"}]},
    {"on": ["save_result"], "when": [{"for": ["shake"], "save": ["passed"]}], "do": [{"kind": "show", "words": "shaken off"}]}]},
  "failsaver": {"again": "replace",
    "ends": [{"on": ["save_result"], "when": [{"for": ["hold"], "save": ["failed"]}]}],
    "effects": [{"on": ["turn_end"], "do": [{"kind": "save", "to": "holder", "ability": "con", "dc": 10, "for": "hold"}]}]},
  "turnoffer": {"again": "replace", "effects": [{"on": ["turn_end"], "do": [{"kind": "offer", "to": "holder", "for": "go"}]}]},
  "reactoffer": {"again": "replace", "effects": [{"on": ["turn_end"], "do": [
    {"kind": "offer", "to": "holder", "for": "go", "costs": {"turn": {"reaction": 1}}}]}]},
  "otherwatch": {"again": "replace", "effects": [{"on": ["other_turn_end"], "do": [{"kind": "show", "words": "watched"}]}]},
  "lapseoffer": {"again": "stack", "effects": [{"on": ["lapsed"], "do": [{"kind": "offer", "to": "holder", "for": "go"}]}]},
  "arrived": {"again": "replace", "effects": [
    {"on": ["relocated"], "do": [{"kind": "show", "words": "arrived"}]},
    {"on": ["fight_start"], "do": [{"kind": "show", "words": "fight"}]}]},
  "runner": {"again": "replace", "ends": [{"on": ["run_end"], "why": "run_ended"}]},
  "halvable": {"again": "stack",
    "ends": [
      {"name": "halved away", "on": ["lapsed"], "when": [{"count": ["spell"], "halved": ["yes"]}], "why": "given"},
      {"name": "ran out", "on": ["lapsed"], "when": [{"count": ["spell"]}], "why": "expired"}],
    "effects": [{"on": ["given"], "when": [{"status": ["dispel"]}], "do": [{"kind": "count", "name": "spell", "halve": true}]}]},
  "selfdispel": {"again": "replace", "effects": [{"on": ["doused"], "do": [{"kind": "apply", "status": "dispel", "to": "holder"}]}]},
  "dispel": {"again": "replace"}
}`

// BoundaryStatusesTestSuite drives the boundaries, the rests and the
// departure on the statuses path, through their real entries.
type BoundaryStatusesTestSuite struct {
	suite.Suite

	ctx    context.Context
	scenes *CourierTestSuite
}

func TestBoundaryStatusesSuite(t *testing.T) {
	suite.Run(t, new(BoundaryStatusesTestSuite))
}

func (s *BoundaryStatusesTestSuite) SetupTest() {
	s.ctx = context.Background()
	s.scenes = &CourierTestSuite{}
	s.scenes.SetT(s.T())
	s.scenes.SetupTest()
	s.scenes.game = s.scenes.gameOf(boundarySite)
}

// cross resolves one boundary of crossed and lapses over cast.
func (s *BoundaryStatusesTestSuite) cross(in *BoundaryInput, cast ...Participant) (*Output, error) {
	machine, err := NewBoundary(in)
	s.Require().NoError(err)
	return s.scenes.resolve(machine, cast...)
}

// turn is a crossing of kind for subject in round 1.
func turn(kind encounter.BoundaryKind, subject string) encounter.Boundary {
	return encounter.Boundary{Kind: kind, Subject: encounter.MemberID(subject), Round: 1}
}

// guidingBolt is guiding bolt as given by giver, with both its pools full.
func guidingBolt(giver string) status.Data {
	return status.Data{
		ID: "guiding_bolt", Link: "bolt-1", With: map[string]any{status.GiverHole: giver},
		Have: map[string]int{"uses": 1, "turns": 2},
	}
}

// raging is raging given with a damage bonus of 2 under link.
func raging(link string) status.Data {
	return status.Data{ID: "raging", Link: link, With: map[string]any{"damage_bonus": 2}}
}

// held is what out wrote back for id, by id and what each resource has.
func held(out *Output, id string) map[string]map[string]int {
	got := map[string]map[string]int{}
	for _, d := range statusesOf(out, id) {
		got[d.ID] = d.Have
	}
	return got
}

// boundaryEnded is each of out's boundary endings as member, ref, reason.
func boundaryEnded(out *Output) [][3]string {
	boundary, _ := out.Outcome.(BoundaryOutcome)
	var got [][3]string
	for _, e := range boundary.Ended {
		got = append(got, [3]string{string(e.Address.MemberID), e.Address.StatusRef, e.Reason})
	}
	return got
}

// ref is a status's ref as an ending names it.
func ref(id string) string { return status.RefOf(id).String() }

func (s *BoundaryStatusesTestSuite) TestOtherTurnEndCountsTheCastersTurns() {
	cast := []Participant{s.scenes.member(heroID, guidingBolt(courierClericID)), s.scenes.member(courierClericID), s.scenes.member(allyID)}

	out, err := s.cross(&BoundaryInput{Crossed: []encounter.Boundary{turn(encounter.TurnEnded, allyID)}}, cast...)
	s.Require().NoError(err)
	s.Empty(statusesOf(out, heroID), "another creature's turn end counts nothing")

	out, err = s.cross(&BoundaryInput{Crossed: []encounter.Boundary{turn(encounter.TurnEnded, courierClericID)}}, cast...)
	s.Require().NoError(err)
	s.Equal(map[string]map[string]int{"guiding_bolt": {"uses": 1, "turns": 1}}, held(out, heroID), "the caster's turn end counts one")

	two := []encounter.Boundary{turn(encounter.TurnEnded, courierClericID), turn(encounter.TurnEnded, courierClericID)}
	out, err = s.cross(&BoundaryInput{Crossed: two}, cast...)
	s.Require().NoError(err)
	s.Equal([][3]string{{heroID, ref("guiding_bolt"), "emptied"}}, boundaryEnded(out), "two of the caster's turn ends end it")
	s.Empty(endedReasons(out), "the boundary's endings are told on its outcome, not twice")
}

func (s *BoundaryStatusesTestSuite) TestRageSurvivesItsFirstTurnEnd() {
	given, err := s.scenes.resolve(&courierProbe{at: doused(heroID)}, s.scenes.member(heroID, status.Data{ID: "rager"}))
	s.Require().NoError(err)
	end := &BoundaryInput{Crossed: []encounter.Boundary{turn(encounter.TurnEnded, heroID)}}

	out, err := s.cross(end, s.scenes.member(heroID, statusesOf(given, heroID)...))
	s.Require().NoError(err)
	s.Empty(boundaryEnded(out), "the first turn end after the giving is the grace")
	s.Contains(held(out, heroID), "raging")

	out, err = s.cross(end, s.scenes.member(heroID, statusesOf(out, heroID)...))
	s.Require().NoError(err)
	s.Equal([][3]string{{heroID, ref("raging"), string(status.ReasonNoCombatActivity)}}, boundaryEnded(out),
		"a second turn end with no attack and no hurt ends it")
}

func (s *BoundaryStatusesTestSuite) TestRageLapsesAfterTenRounds() {
	probe := &courierProbe{at: doused(heroID)}
	out, err := s.scenes.resolve(probe, s.scenes.member(heroID, status.Data{ID: "rager"}))
	s.Require().NoError(err)
	s.Equal([]StatusRoundCountChange{{Member: heroID, ApplicationID: "rage-1", CountName: "rage", Rounds: 10}},
		out.StatusRoundCountChanges, "the giving asks the host for ten rounds, by link and name")

	out, err = s.cross(&BoundaryInput{Lapses: []Lapse{{Member: heroID, ApplicationID: "rage-1", CountName: "rage"}}},
		s.scenes.member(heroID, statusesOf(out, heroID)...))
	s.Require().NoError(err)
	s.Equal([][3]string{{heroID, ref("raging"), string(status.ReasonExpired)}}, boundaryEnded(out))
	s.Equal(map[string]map[string]int{"rager": nil}, held(out, heroID))
}

// TestBardicInspirationLapsesOnItsCount: Bardic Inspiration's ten minutes
// are its "inspiration" count, of the link it was given with; that count
// lapsing ends it, expired, and another count's lapse or another link's
// does not. Catches: inspiration read as ending with the fight (no count
// to lapse), or a lapse that reaches it by name alone.
func (s *BoundaryStatusesTestSuite) TestBardicInspirationLapsesOnItsCount() {
	inspired := status.Data{ID: "inspired", Link: "song-1", With: map[string]any{"die": "1d6", status.GiverHole: allyID}}
	cast := []Participant{s.scenes.member(heroID, inspired), s.scenes.member(allyID)}

	for name, lapse := range map[string]Lapse{
		"another count": {Member: heroID, ApplicationID: "song-1", CountName: "rage"},
		"another link":  {Member: heroID, ApplicationID: "song-2", CountName: "inspiration"},
	} {
		s.Run(name, func() {
			out, err := s.cross(&BoundaryInput{Lapses: []Lapse{lapse}}, cast...)
			s.Require().NoError(err)
			s.Empty(boundaryEnded(out))
		})
	}

	out, err := s.cross(&BoundaryInput{Lapses: []Lapse{{Member: heroID, ApplicationID: "song-1", CountName: "inspiration"}}}, cast...)
	s.Require().NoError(err)
	s.Equal([][3]string{{heroID, ref("inspired"), string(status.ReasonExpired)}}, boundaryEnded(out))
}

func (s *BoundaryStatusesTestSuite) TestACountChangeIsReportedByLink() {
	probe := &courierProbe{at: doused(heroID)}
	_, err := s.scenes.resolve(probe, s.scenes.member(heroID, status.Data{ID: "counter"}))
	s.Require().ErrorIs(err, ErrBadStep, "a count on a status with no link could never be lapsed")
	s.Contains(err.Error(), "counter")

	_, err = s.scenes.resolve(probe, s.scenes.member(heroID, status.Data{ID: "counter", Link: "c-1"}))
	s.Require().NoError(err)
}

func (s *BoundaryStatusesTestSuite) TestLapsedReachesOnlyTheStatusOfThatLink() {
	cast := []Participant{
		s.scenes.member(heroID, status.Data{ID: "lapsing", Link: "a"}, status.Data{ID: "lapsing", Link: "b"}),
		s.scenes.member(allyID, status.Data{ID: "lapsing", Link: "a"}),
	}
	out, err := s.cross(&BoundaryInput{Lapses: []Lapse{{Member: heroID, ApplicationID: "a", CountName: "spell"}}}, cast...)
	s.Require().NoError(err)
	s.Equal([][3]string{{heroID, ref("lapsing"), "expired"}}, boundaryEnded(out))
	saved := statusesOf(out, heroID)
	s.Require().Len(saved, 1)
	s.Equal("b", saved[0].Link, "the other link is untouched")
	s.Nil(statusesOf(out, allyID), "the same link on another member is not that member's count")

	out, err = s.cross(&BoundaryInput{Lapses: []Lapse{{Member: heroID, ApplicationID: "a", CountName: "other"}}}, cast...)
	s.Require().NoError(err)
	s.Empty(boundaryEnded(out), "another count's name ends nothing")

	out, err = s.cross(&BoundaryInput{Lapses: []Lapse{{Member: heroID, ApplicationID: "gone", CountName: "spell"}}}, cast...)
	s.Require().NoError(err)
	s.Empty(boundaryEnded(out), "a count whose status is gone ends nothing")
}

func (s *BoundaryStatusesTestSuite) TestABoundaryIsRaisedOnlyAtItsHolder() {
	for _, tc := range []struct {
		name     string
		crossing encounter.Boundary
		holds    status.Data
		reason   string
	}{
		{"fight end ends raging", turn(encounter.CombatEnded, heroID), raging("r"), string(status.ReasonFightEnded)},
		{"fight end ends sanctuary_immune", turn(encounter.CombatEnded, heroID), status.Data{ID: "sanctuary_immune"}, string(status.ReasonFightEnded)},
		// Bardic Inspiration lasts ten minutes, as 2014 has it (rpg-project#1949):
		// a fight's end leaves it; its count lapsing ends it
		// (TestBardicInspirationLapsesOnItsCount).
		{"fight end leaves inspired", turn(encounter.CombatEnded, heroID), status.Data{ID: "inspired", With: map[string]any{"die": "d6", status.GiverHole: allyID}}, ""},
		{"a fight start ends nothing it does not name", turn(combatStarted, heroID), raging("r"), ""},
	} {
		s.Run(tc.name, func() {
			other := []encounter.Boundary{tc.crossing}
			other[0].Subject = allyID
			out, err := s.cross(&BoundaryInput{Crossed: other}, s.scenes.member(heroID, tc.holds), s.scenes.member(allyID))
			s.Require().NoError(err)
			s.Empty(boundaryEnded(out), "somebody else's boundary leaves it")

			out, err = s.cross(&BoundaryInput{Crossed: []encounter.Boundary{tc.crossing}}, s.scenes.member(heroID, tc.holds), s.scenes.member(allyID))
			s.Require().NoError(err)
			if tc.reason == "" {
				s.Empty(boundaryEnded(out))
				return
			}
			s.Equal([][3]string{{heroID, ref(tc.holds.ID), tc.reason}}, boundaryEnded(out))
		})
	}
}

func (s *BoundaryStatusesTestSuite) TestFightStartAndRelocationAreHeardByTheirSubject() {
	cast := []Participant{s.scenes.member(heroID, status.Data{ID: "arrived"}), s.scenes.member(allyID, status.Data{ID: "arrived"})}
	out, err := s.cross(&BoundaryInput{Crossed: []encounter.Boundary{turn(relocated, heroID), turn(combatStarted, allyID)}}, cast...)
	s.Require().NoError(err)
	s.Equal([]StatusAct{
		{Holder: heroID, Status: "arrived", Done: WhenGivenDone{Kind: status.WhenGivenWords, Text: "arrived", ForCaller: true}},
		{Holder: allyID, Status: "arrived", Done: WhenGivenDone{Kind: status.WhenGivenWords, Text: "fight", ForCaller: true}},
	}, out.Acts)
}

func (s *BoundaryStatusesTestSuite) TestATurnEndSaveIsRolledWithTheBoundarysRoller() {
	roller := &sequenceRoller{singles: []int{19}}
	out, err := s.cross(&BoundaryInput{Crossed: []encounter.Boundary{turn(encounter.TurnEnded, heroID)}, Roller: roller},
		s.scenes.member(heroID, status.Data{ID: "turnsaver"}))
	s.Require().NoError(err)
	s.Equal([]string{"shaken off"}, words(out))

	_, err = s.cross(&BoundaryInput{Crossed: []encounter.Boundary{turn(encounter.TurnEnded, heroID)}},
		s.scenes.member(heroID, status.Data{ID: "turnsaver"}))
	s.Require().ErrorIs(err, ErrNoRoller, "no roller refuses, never rolls with hidden randomness")
}

func (s *BoundaryStatusesTestSuite) TestACastHoldingNoStatusesCrossesQuietly() {
	out, err := s.cross(&BoundaryInput{Crossed: []encounter.Boundary{turn(encounter.TurnEnded, heroID)}}, s.scenes.member(heroID))
	s.Require().NoError(err)
	s.Equal(BoundaryOutcome{Announced: 1}, out.Outcome)
}

func (s *BoundaryStatusesTestSuite) TestSneakAttacksOncePerTurnResetsOnItsHoldersLongRest() {
	used := status.Data{ID: "sneak_attack", Marks: []string{"once sneak attack"}}

	short, err := ShortRest(s.ctx, &ShortRestInput{Character: s.scenes.member(heroID, used).Character, Game: s.scenes.game})
	s.Require().NoError(err)
	s.Equal([]status.Data{used}, short.Character.Statuses, "a short rest does not reset it")

	long, err := LongRest(s.ctx, &LongRestInput{
		Character: s.scenes.member(heroID, used).Character, Game: s.scenes.game,
		Others: []Participant{s.scenes.member(allyID, used)},
	})
	s.Require().NoError(err)
	s.Equal([]status.Data{{ID: "sneak_attack"}}, long.Character.Statuses, "its holder's long rest resets it")
	s.Empty(long.DirtyCharacters, "somebody else's long rest leaves theirs")
}

func (s *BoundaryStatusesTestSuite) TestARestEndsWhatEndsOnARest() {
	short, err := ShortRest(s.ctx, &ShortRestInput{
		Character: s.scenes.member(heroID, raging("rage-1")).Character, Game: s.scenes.game,
		Others: []Participant{s.scenes.member(allyID, raging("rage-2"))},
	})
	s.Require().NoError(err)
	s.Empty(short.Character.Statuses)
	s.Require().Len(short.Ended, 1)
	s.Equal(ref("raging"), short.Ended[0].Address.StatusRef)
	s.Equal(string(status.ReasonRested), short.Ended[0].Reason)
	s.Empty(short.DirtyCharacters, "somebody else's rest leaves their rage")
}

func (s *BoundaryStatusesTestSuite) TestTheRunEndingIsHeardByTheLeaver() {
	out, err := Depart(s.ctx, &DepartInput{
		Character: s.scenes.member(heroID, status.Data{ID: "runner"}, status.Data{ID: "arrived"}).Character,
		Others:    []Participant{s.scenes.member(allyID, status.Data{ID: "runner"})},
		Game:      s.scenes.game,
	})
	s.Require().NoError(err)
	s.Equal([]status.Data{{ID: "arrived"}}, out.Character.Statuses)
	s.Require().Len(out.Ended, 1)
	s.Equal("run_ended", out.Ended[0].Reason)
	s.Empty(out.DirtyCharacters, "the others' runs go on")
}

func (s *BoundaryStatusesTestSuite) TestAGivingHalvesTheCountAndAHalvedLapseSaysSo() {
	cast := s.scenes.member(heroID, status.Data{ID: "halvable", Link: "h-1"}, status.Data{ID: "selfdispel"})
	out, err := s.scenes.resolve(&courierProbe{at: doused(heroID)}, cast)
	s.Require().NoError(err)
	s.Equal([]StatusRoundCountChange{{
		Member: heroID, ApplicationID: "h-1", CountName: "spell",
		Numerator: 1, Denominator: 2, RoundDown: true, Cause: "dispel",
	}}, out.StatusRoundCountChanges, "the host halves the count it runs, rounding down, caused by the giving")

	halvable := s.scenes.member(heroID, status.Data{ID: "halvable", Link: "h-1"})
	out, err = s.cross(&BoundaryInput{Lapses: []Lapse{{Member: heroID, ApplicationID: "h-1", CountName: "spell", Cause: "dispel"}}}, halvable)
	s.Require().NoError(err)
	s.Equal([][3]string{{heroID, ref("halvable"), "given"}}, boundaryEnded(out), "halved to nothing: halved yes")

	out, err = s.cross(&BoundaryInput{Lapses: []Lapse{{Member: heroID, ApplicationID: "h-1", CountName: "spell"}}}, halvable)
	s.Require().NoError(err)
	s.Equal([][3]string{{heroID, ref("halvable"), "expired"}}, boundaryEnded(out), "run out on its own: halved no")
}

func (s *BoundaryStatusesTestSuite) TestACreatureHoldingAStatusLoadsAtARest() {
	runner := status.Data{ID: "runner"}
	short, err := ShortRest(s.ctx, &ShortRestInput{
		Character: s.scenes.member(heroID, runner).Character, Game: s.scenes.game,
		Others: []Participant{s.scenes.member(allyID, runner)},
	})
	s.Require().NoError(err, "the rest hands its game to the attach, so held statuses load")
	s.Equal([]status.Data{runner}, short.Character.Statuses, "a status no rest ends is kept")

	long, err := LongRest(s.ctx, &LongRestInput{
		Character: s.scenes.member(heroID, runner).Character, Game: s.scenes.game,
		Others: []Participant{s.scenes.member(allyID, runner)},
	})
	s.Require().NoError(err)
	s.Equal([]status.Data{runner}, long.Character.Statuses)

	_, err = ShortRest(s.ctx, &ShortRestInput{Character: s.scenes.member(heroID, runner).Character})
	s.Require().ErrorIs(err, ErrNoGame, "a rest with no game is refused")
}

func (s *BoundaryStatusesTestSuite) TestAFailedTurnEndSaveEndsItsStatus() {
	cast := s.scenes.member(heroID, status.Data{ID: "failsaver"})
	end := []encounter.Boundary{turn(encounter.TurnEnded, heroID)}

	out, err := s.cross(&BoundaryInput{Crossed: end, Roller: &sequenceRoller{singles: []int{1}}}, cast)
	s.Require().NoError(err)
	s.Equal([][3]string{{heroID, ref("failsaver"), "rule"}}, boundaryEnded(out), "a natural 1 fails DC 10 and ends it")
	s.Empty(held(out, heroID))

	out, err = s.cross(&BoundaryInput{Crossed: end, Roller: &sequenceRoller{singles: []int{19}}}, cast)
	s.Require().NoError(err)
	s.Empty(boundaryEnded(out), "a pass keeps it")
}

// TestOneUnseededTurnStartRefusesTheWholeBoundary (rpg-project#2039): the
// cleric's turn end would empty the hero's guiding bolt, and the ally's
// turn starts after it unseeded (the ally holds an economy, and has no
// round in CombatTurns). The whole boundary is refused: the bolt is not
// emptied, nothing is told. Seeded, the same boundary empties it.
func (s *BoundaryStatusesTestSuite) TestOneUnseededTurnStartRefusesTheWholeBoundary() {
	bolt := guidingBolt(courierClericID)
	bolt.Have["turns"] = 1
	ally := s.scenes.member(allyID)
	ally.Character.ActionEconomy = &character.ActionEconomyData{
		TurnNumber: 1, ActionsRemaining: 1, BonusActionsRemaining: 1, ReactionsRemaining: 1, MovementRemaining: 30,
	}
	cast := []Participant{s.scenes.member(heroID, bolt), s.scenes.member(courierClericID), ally}
	crossed := []encounter.Boundary{turn(encounter.TurnEnded, courierClericID), turn(encounter.TurnStarted, allyID)}

	out, err := s.cross(&BoundaryInput{Crossed: crossed}, cast...)
	s.Require().ErrorIs(err, ErrBadBoundary)
	s.ErrorContains(err, "the host did not seed this turn")
	s.Nil(out, "the cleric's turn end is not heard either: nothing ends, nothing is told")

	out, err = s.cross(&BoundaryInput{Crossed: crossed, CombatTurns: map[string]int{allyID: 1}}, cast...)
	s.Require().NoError(err)
	s.Equal([][3]string{{heroID, ref("guiding_bolt"), "emptied"}}, boundaryEnded(out), "seeded, the turn end empties the bolt")
}
