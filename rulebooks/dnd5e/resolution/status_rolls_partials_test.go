// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"encoding/json"
	"maps"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster/monsters"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// StatusRollsTestSuite holds the roll claims of the gap list (lines 22,
// 31, 32, 35) on the statuses path: authored statuses reaching a check, a
// table save, an attack against their holder, and a save asked on every
// hit.
type StatusRollsTestSuite struct {
	suite.Suite
	ctx  context.Context
	game *status.Game
}

func TestStatusRollsSuite(t *testing.T) { suite.Run(t, new(StatusRollsTestSuite)) }

// SetupTest compiles steady (advantage on saves), shrouded (attacks
// against its holder have disadvantage, given for 2 rounds) and the site's
// jolted (a Con save asked each time its holder is hurt) beside the
// rulebook.
func (s *StatusRollsTestSuite) SetupTest() {
	s.ctx = context.Background()
	site := map[string]json.RawMessage{
		"jolted": json.RawMessage(`{"again":"replace","effects":[{"on":["hurt"],"do":[{"kind":"save","to":"holder","ability":"con","dc":10,"for":"jolt"}]}]}`),
	}
	for id, tc := range map[string]struct {
		words string
		until *status.Until
	}{
		"steady":   {`{"name":"Steady","changes":[{"advantage":"saves"}],"maintenance":[{"ends_on":"rest"}],"again":"refused"}`, nil},
		"shrouded": {`{"name":"Shrouded","changes":[{"disadvantage":"attacks against you"}],"maintenance":[{"ends_on":"rest"}],"again":"refused"}`, &status.Until{Rounds: 2}},
	} {
		out, err := status.CompileStatus(&status.CompileInput{ID: id, Status: json.RawMessage(tc.words), Until: tc.until, AllowUnreleased: true})
		s.Require().NoError(err)
		maps.Copy(site, out.Statuses)
	}
	game, err := shapesGame(site, nil)
	s.Require().NoError(err)
	s.game = game
}

// fight resolves machine between the wolf and the hero in the action world.
func (s *StatusRollsTestSuite) fight(machine Machine, wolf *monster.Data, hero *character.Data) *Output {
	out, err := resolveOn(s.ctx, &Input{Game: s.game,
		World:        actionWorld(s.T(), 2),
		Participants: []Participant{{Monster: wolf}, {Character: hero}},
		Machine:      machine,
		Capabilities: encounter.Capabilities{
			Initiative: orderAsGiven{}, Participation: everyoneParticipates{}, Sight: everyoneSeesTheWholeMap{},
			Equipment: noHandsAreObserved{}, HeldStatuses: noHandsAreObserved{}, Sheets: noSheetsAsked{},
			Driver: passDriver{}, Roller: dice.NewRoller(), Actors: Actors,
		},
	}, newSurface(events.NewEventBus()))
	s.Require().NoError(err)
	return out
}

// strikeOf is out's strike outcome.
func (s *StatusRollsTestSuite) strikeOf(out *Output) StrikeOutcome {
	struck, ok := out.Outcome.(StrikeOutcome)
	s.Require().True(ok, "a strike's outcome: %T", out.Outcome)
	return struck
}

// Gap 22: raging reaches a Strength check named by the short or the long
// word, and not a Dexterity one.
func (s *StatusRollsTestSuite) TestRagingReachesAStrengthCheckByEitherName() {
	h := statusSuite(s.T())
	for _, tc := range []struct {
		ability string
		want    int
	}{{"str", 17}, {"strength", 17}, {"dex", 3}} {
		s.Run(tc.ability, func() {
			out, err := MakeCheck(s.ctx, &CheckInput{
				Character: h.member(heroID, raging("")).Character, Approaches: []encounter.CheckApproach{route(tc.ability, 10)},
				Roller: &d20Script{d20s: []int{3, 17}}, Game: h.game,
			})
			s.Require().NoError(err)
			s.Equal(tc.want, out.Result.Roll)
		})
	}
}

// Gaps 22 and 31: a monster's table save hears what it holds, and a
// table save under an authored advantage keeps the higher of two d20s
// with the keep naming the status.
func (s *StatusRollsTestSuite) TestATableSaveUnderAnAuthoredAdvantageNamesIt() {
	wolf := monsters.NewWolf(wolfID).ToData()
	wolf.Statuses = []status.Data{{ID: "steady"}}
	out, err := RollSave(s.ctx, &SaveRollInput{Monster: wolf, Ability: abilities.WIS, Roller: &d20Script{d20s: []int{5, 17}, other: 1}, Game: s.game})
	s.Require().NoError(err)
	s.Equal(17, out.Roll, "the wolf's save hears its steady")

	h := statusSuite(s.T())
	hero := h.member(heroID).Character
	hero.Statuses = []status.Data{{ID: "steady"}}
	out, err = RollSave(s.ctx, &SaveRollInput{Character: hero, Ability: abilities.WIS, Roller: &d20Script{d20s: []int{5, 17}, other: 1}, Game: s.game})
	s.Require().NoError(err)
	die := dieOf(s.T(), out.Calculation)
	s.Equal([]int{5, 17}, die.FinalRolls, "two d20s")
	s.Require().NotNil(die.Keep)
	s.Equal(dnd5eEvents.KeepAdvantage, die.Keep.Rule)
	s.Require().Len(die.Keep.Granted, 1)
	s.Equal("Steady", die.Keep.Granted[0].Name)
}

// Gap 35: an attack at the holder of "disadvantage: attacks against you"
// keeps the lower of two d20s, the wolf's at the hero and the hero's at
// the wolf alike; once a boundary lapses its count, the next attack rolls
// one d20.
func (s *StatusRollsTestSuite) TestAttacksAgainstAShroudedHolderKeepTheLower() {
	shrouded := status.Data{ID: "shrouded", Link: "sh-1"}
	hero := actionHero()
	hero.Statuses = []status.Data{shrouded}
	out := s.fight(NewStrike(&StrikeInput{AttackerID: wolfID, TargetID: heroID, Definition: claw("1d6"),
		Roller: &facesRoller{faces: []int{17, 4, 3}}}), monsters.NewWolf(wolfID).ToData(), hero)
	s.Equal(4, s.strikeOf(out).Roll, "the wolf keeps the lower")

	wolf := monsters.NewWolf(wolfID).ToData()
	wolf.Statuses = []status.Data{shrouded}
	out = s.fight(NewStrike(&StrikeInput{AttackerID: heroID, TargetID: wolfID, Definition: dagger(),
		Roller: &facesRoller{faces: []int{17, 4, 3}}}), wolf, actionHero())
	s.Equal(4, s.strikeOf(out).Roll, "the hero keeps the lower")

	machine, err := NewBoundary(&BoundaryInput{Lapses: []Lapse{{Member: heroID, ApplicationID: "sh-1", CountName: "rounds"}}})
	s.Require().NoError(err)
	hero = actionHero()
	hero.Statuses = []status.Data{shrouded}
	lapsed := s.fight(machine, monsters.NewWolf(wolfID).ToData(), hero)
	after := dirty(lapsed, heroID)
	s.Require().NotNil(after, "the lapse wrote her sheet")
	s.Empty(after.Statuses, "the count lapsed and the status ended")
	out = s.fight(NewStrike(&StrikeInput{AttackerID: wolfID, TargetID: heroID, Definition: claw("1d6"),
		Roller: &facesRoller{faces: []int{17, 3}}}), monsters.NewWolf(wolfID).ToData(), after)
	s.Equal(17, s.strikeOf(out).Roll, "one d20 once it has lapsed")
}

// Gap 32: a two-claw multiattack at the holder of a status asking a save
// each time she is hurt tells two saves, in strike order.
func (s *StatusRollsTestSuite) TestEachHitOfASequenceTellsItsSaveInOrder() {
	hero := actionHero()
	hero.HitPoints, hero.MaxHitPoints = 40, 40
	hero.Statuses = []status.Data{{ID: "jolted"}}
	machine, err := NewAction(&ActionInput{
		Definition: twoClawSequence, AttackerID: wolfID, TargetID: heroID,
		Components: []combatActions.Definition{twoClawSequence, claw("1d6")},
		Roller:     &facesRoller{faces: []int{15, 3, 5, 15, 3, 12}},
	})
	s.Require().NoError(err)
	out := s.fight(machine, monsters.NewWolf(wolfID).ToData(), hero)
	s.Require().Len(out.Saved, 2, "one save per hit")
	s.Equal([2]int{5, 12}, [2]int{out.Saved[0].Save.Roll, out.Saved[1].Save.Roll}, "in strike order")
	for _, told := range out.Saved {
		s.Equal(status.RefOf("jolted").String(), told.Source.Ref)
		s.Equal(encounter.MemberID(heroID), told.Save.Saver)
	}
}

// Gap 32, the movement reaction: the wolf's opportunity attack hitting the
// holder of a status asking a save each time she is hurt tells that save
// once, on the movement's output.
func (s *StatusRollsTestSuite) TestAnOpportunityAttacksHitTellsItsSaveOnce() {
	hero := actionHero()
	hero.HitPoints, hero.MaxHitPoints = 40, 40
	hero.Statuses = []status.Data{{ID: "jolted"}}
	wolf := monsters.NewWolf(wolfID).ToData()
	wolf.Statuses = append(wolf.Statuses, status.FreeReactions()...)
	out := s.fight(heroStep(s.T(), &everyoneSwings{}, &facesRoller{faces: []int{15, 3, 3, 13, 14, 15, 16}}), wolf, hero)
	moved, ok := out.Outcome.(MovementOutcome)
	s.Require().True(ok, "a movement's outcome: %T", out.Outcome)
	s.Require().Len(moved.Reactions, 1, "the wolf swings once")
	var jolts []SaveToTell
	for _, told := range out.Saved {
		if told.Source.Ref == status.RefOf("jolted").String() {
			jolts = append(jolts, told)
		}
	}
	s.Require().Len(jolts, 1, "one save for the one hit, told once: %+v", out.Saved)
	s.Equal(encounter.MemberID(heroID), jolts[0].Save.Saver)
}
