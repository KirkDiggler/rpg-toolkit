// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"encoding/json"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/dice"
	generic "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/skills"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// doors_deepen_test.go: exhaustion given again deepens the copy already
// held, through every door that gives a status (rpg-project#1999). Each
// test names its door and goes through it on the rulebook game; none acts
// out the courier's order by hand. Exhaustion is the rulebook's one
// deepening status (Again generic.Deepen on its level, by 1, up to 6).

// exhaustionID is the rulebook's exhaustion.
const exhaustionID = "exhaustion"

// exhaustedAt is exhaustion held at level under link, as a sheet saves it.
func exhaustedAt(level int, link string) status.Data {
	return status.Data{ID: exhaustionID, Link: link, Have: map[string]int{status.ExhaustionLevel: level}}
}

// exhaustionLevels is the level of each copy of exhaustion in saved, in
// order: one entry per copy held.
func exhaustionLevels(saved []status.Data) []int {
	var levels []int
	for _, d := range saved {
		if d.ID == exhaustionID {
			levels = append(levels, d.Have[status.ExhaustionLevel])
		}
	}
	return levels
}

// deepened is the leaf's report of a giving that took exhaustion held under
// link from before to after.
func deepened(link string, before, after int) *generic.Deepened {
	return &generic.Deepened{
		Status: exhaustionID, Link: link, Resource: status.ExhaustionLevel,
		Before: before, After: after, Max: status.ExhaustionMaxLevel,
	}
}

// heldAfter is what out wrote back for id, or before when out wrote
// nothing of id's (a giving that changed nothing).
func heldAfter(out *Output, id string, before []status.Data) []status.Data {
	if sheet := dirty(out, id); sheet != nil {
		return sheet.Statuses
	}
	return before
}

// tirelessShape is a site status that stops exhaustion being given: an
// immunity, whose Stop the rulebook reads before a giving
// ([status.Game.RefusesGiving]) and the courier asks at one.
const tirelessShape = `{"title": "Tireless", "again": "ignore", "effects": [` +
	`{"on": ["given"], "when": [{"status": ["exhaustion"]}], "do": [{"kind": "cancel"}]}]}`

// wearyingShape is a site status whose own step gives its holder
// exhaustion each time the holder rolls a d20: the courier's apply step.
const wearyingShape = `{"title": "Wearying", "again": "stack", "effects": [` +
	`{"on": ["rolled"], "do": [{"kind": "apply", "status": "exhaustion", "to": "holder"}]}]}`

// --- GiveStatus ---

// exhaust is GiveStatus of exhaustion from the cleric to the hero under
// app, the hero holding held.
func (s *GiveStatusStatusesTestSuite) exhaust(app string, held ...status.Data) *GiveStatusOutput {
	out, err := s.give(GiveStatusInput{Member: heroID, StatusID: exhaustionID, ApplicationID: app}, s.heroHolding(held...)...)
	s.Require().NoError(err)
	s.Require().Len(out.Receivers, 1)
	return out
}

// heroHolding is the party with the hero holding held.
func (s *GiveStatusStatusesTestSuite) heroHolding(held ...status.Data) []Participant {
	return []Participant{s.scenes.member(heroID, held...), s.scenes.member(allyID), caster(s.scenes.member(courierClericID, status.Data{ID: "marker"}))}
}

// Door: GiveStatus. Seven givings under seven applications read 1 to 6,
// then 6, with one copy held under the first giving's application. From
// the second giving the answer is deepened (not already held), its
// address is the held copy's, and the giving is told with the count; at
// the seventh it is at Max and unchanged.
func (s *GiveStatusStatusesTestSuite) TestGiveStatusDeepensExhaustionUnderNewApplications() {
	var held []status.Data
	for i, want := range []int{1, 2, 3, 4, 5, 6, 6} {
		app := fmt.Sprintf("dose-%d", i)
		out := s.exhaust(app, held...)
		held = heldAfter(out.Resolved, heroID, held)

		s.Equal([]int{want}, exhaustionLevels(held), "giving %d: one copy, at %d", i+1, want)
		s.Equal(map[string]string{exhaustionID: "dose-0"}, links(held), "the copy keeps the first giving's application")
		answer := out.Receivers[0]
		s.False(answer.AlreadyHeld, "giving %d is a giving", i+1)
		s.False(out.AlreadyHeld)
		s.False(answer.StartedOver)
		s.Equal(status.Address{Holder: heroID, Status: exhaustionID, Link: "dose-0"}, answer.Address, "the held copy's address")
		if i == 0 {
			s.Nil(answer.Deepened, "a first giving puts the copy on")
			s.Nil(out.Deepened)
			continue
		}
		before := min(i, status.ExhaustionMaxLevel)
		report := deepened("dose-0", before, want)
		s.Equal(report, answer.Deepened, "giving %d", i+1)
		s.Equal(report, out.Deepened)
		s.Empty(answer.WhenGiven, "no copy was taken")
		s.Equal(want == status.ExhaustionMaxLevel && before < want, answer.Deepened.Reached(), "giving %d reaches Max", i+1)
		s.Equal(before == want, answer.Deepened.Unchanged(), "giving %d changes nothing", i+1)

		s.Require().Len(out.Effects, 1, "the giving is told")
		told := out.Effects[0]
		s.Equal(ImposedStatusGiven, told.Kind)
		s.Equal(status.Address{Holder: heroID, Status: exhaustionID, Link: "dose-0"}, told.Address, "told at the held copy, never the giving's link")
		s.Equal(courierClericID, told.GiverID, "the table hears who deepened it")
		s.Equal(report, told.Deepened)
		s.Equal("Exhaustion", told.Description)
		key, err := status.GivenKey(held[0].With)
		s.Require().NoError(err)
		s.Equal(key, told.Given, "what the held copy was given with: the sighting row the address names")
	}
}

// Door: GiveStatus. The same application three times is one giving: level
// 1, answered already held from the second, and nothing is deepened (no
// retry is remembered; the id names the giving).
func (s *GiveStatusStatusesTestSuite) TestGiveStatusRepeatedApplicationIsTheSameGiving() {
	var held []status.Data
	for i := range 3 {
		out := s.exhaust("dose-0", held...)
		held = heldAfter(out.Resolved, heroID, held)
		s.Equal([]int{1}, exhaustionLevels(held))
		s.Equal(i > 0, out.Receivers[0].AlreadyHeld, "giving %d", i+1)
		s.Nil(out.Receivers[0].Deepened)
		s.Nil(out.Deepened)
		if i > 0 {
			s.Empty(out.Effects, "already held: nothing told")
		}
	}
}

// Door: GiveStatus. Today's behaviour, pinned for rpg-project#2000's
// per-occurrence call: nothing remembers a giving. Only an id equal to the
// held copy's link is recognised, so a retry under an id that already
// deepened the copy once deepens it again. Ids dose-0, dose-1, dose-1,
// dose-1, dose-0 read 1, 2, 3, 4, then 4 already held.
func (s *GiveStatusStatusesTestSuite) TestARetryUnderAnIDThatDeepenedOnceDeepensAgain() {
	var held []status.Data
	for i, step := range []struct {
		app         string
		level       int
		alreadyHeld bool
	}{
		{"dose-0", 1, false},
		{"dose-1", 2, false},
		{"dose-1", 3, false},
		{"dose-1", 4, false},
		{"dose-0", 4, true},
	} {
		out := s.exhaust(step.app, held...)
		held = heldAfter(out.Resolved, heroID, held)
		s.Equal([]int{step.level}, exhaustionLevels(held), "giving %d under %s", i+1, step.app)
		s.Equal(step.alreadyHeld, out.Receivers[0].AlreadyHeld, "giving %d under %s", i+1, step.app)
		if i > 0 && !step.alreadyHeld {
			s.Equal(deepened("dose-0", step.level-1, step.level), out.Deepened, "giving %d deepens again", i+1)
		}
	}
}

// Door: GiveStatus, two givers. The first dose from the ally, the second
// from the cleric: the telling names the cleric as its giver and the held
// copy's given key, which carries the ally (the sighting row the address
// names), never a key from the second giving that nothing holds.
func (s *GiveStatusStatusesTestSuite) TestADeepeningFromAnotherGiverIsToldWithTheHeldCopysKey() {
	first, err := s.give(GiveStatusInput{Member: heroID, StatusID: exhaustionID, ApplicationID: "dose-0", SourceID: allyID}, s.heroHolding()...)
	s.Require().NoError(err)
	held := heldAfter(first.Resolved, heroID, nil)

	out := s.exhaust("dose-1", held...)
	held = heldAfter(out.Resolved, heroID, held)

	s.Equal([]int{2}, exhaustionLevels(held))
	s.Require().Len(out.Effects, 1)
	told := out.Effects[0]
	s.Equal(courierClericID, told.GiverID, "this giving's giver")
	key, err := status.GivenKey(held[0].With)
	s.Require().NoError(err)
	s.Equal(key, told.Given, "the held copy's key")
	s.Contains(told.Given, allyID, "the key carries the first giver")
	s.NotContains(told.Given, courierClericID, "never the second giving's key")
}

// dreadShape is a site status that deepens and says a compelled word: its
// level rises by one each giving, up to 3, and it compels its holder to
// grovel (an act: a word with no direction, answering its giver; a walk
// word with no direction is refused since rulebook v0.349.4).
const dreadShape = `{"title": "Dread", "again": "deepen", "deepens": {"resource": "level", "by": 1},` +
	` "resources": {"level": {"max": 3, "start": 1}},` +
	` "effects": [{"on": ["sheet"], "do": [{"kind": "compelled", "word": "grovel", "by": "$giver"}]}]}`

// Door: GiveStatus. A deepening status that says a compelled word is told
// with it: the word is read of the held copy, at its link, never the
// giving's link nothing holds.
func (s *GiveStatusStatusesTestSuite) TestADeepeningSiteStatusIsToldWithItsCompelledWord() {
	game, err := s.scenes.game.WithShapes(map[string]json.RawMessage{"dread": json.RawMessage(dreadShape)})
	s.Require().NoError(err)
	s.scenes.game = game

	var held []status.Data
	for i, app := range []string{"d-0", "d-1"} {
		out, err := s.give(GiveStatusInput{Member: heroID, StatusID: "dread", ApplicationID: app}, s.heroHolding(held...)...)
		s.Require().NoError(err)
		held = heldAfter(out.Resolved, heroID, held)
		s.Require().Len(out.Effects, 1, "giving %d is told", i+1)
		s.Equal("grovel", out.Effects[0].Detail, "giving %d says its word", i+1)
		if i == 1 {
			s.Require().NotNil(out.Effects[0].Deepened, "the second giving deepens")
			s.Equal(2, out.Effects[0].Deepened.After)
		}
	}
}

// Door: GiveStatus, after a save and a load. A level saved at 4 is loaded
// at 4 and one more giving makes it 5.
func (s *GiveStatusStatusesTestSuite) TestExhaustionSavedAtFourLoadsAndDeepensToFive() {
	out := s.exhaust("dose-4", exhaustedAt(4, "dose-0"))
	s.Equal([]int{5}, exhaustionLevels(statusesOf(out.Resolved, heroID)))
	s.Equal(deepened("dose-0", 4, 5), out.Deepened)
}

// Door: GiveStatus. A holder at 2 holding a status that stops exhaustion
// being given is still refused it: answered already held, as any giving a
// held status refuses, left at 2, and no deepening is told.
func (s *GiveStatusStatusesTestSuite) TestAnImmunityStillStopsADeepeningGiving() {
	game, err := s.scenes.game.WithShapes(map[string]json.RawMessage{"tireless": json.RawMessage(tirelessShape)})
	s.Require().NoError(err)
	s.scenes.game = game

	out := s.exhaust("dose-1", exhaustedAt(2, "dose-0"), status.Data{ID: "tireless", Title: "Tireless"})

	s.True(out.Receivers[0].AlreadyHeld, "refused, as a held status's Stop refuses")
	s.Nil(out.Receivers[0].Deepened)
	s.Empty(out.Effects)
	s.Nil(dirty(out.Resolved, heroID), "nothing of the hero's changed: still 2")
}

// Door: GiveStatus. A status whose Again is not Deepen behaves as before:
// a second giving under a new application starts over (Replace), adds a
// copy (Stack, Overlap) or is answered already held (Ignore), and no
// answer or telling carries a deepening.
func (s *GiveStatusStatusesTestSuite) TestASecondGivingThatDoesNotDeepenIsToldAsBefore() {
	for _, tc := range []struct {
		again       string
		copies      int
		alreadyHeld bool
	}{
		{again: "starts over", copies: 1},
		{again: "stacks", copies: 2},
		{again: "one applies", copies: 2},
		{again: "refused", copies: 1, alreadyHeld: true},
	} {
		s.Run(tc.again, func() {
			s.toughenedGame(toughenedBlock(tc.again))
			first, err := s.give(GiveStatusInput{Member: heroID, StatusID: toughenedID, ApplicationID: "tough-1"}, s.party(nil)...)
			s.Require().NoError(err)
			second, err := s.give(GiveStatusInput{Member: heroID, StatusID: toughenedID, ApplicationID: "tough-2"}, s.party(first.Resolved)...)
			s.Require().NoError(err)

			held := heldAfter(second.Resolved, heroID, statusesOf(first.Resolved, heroID))
			s.Len(held, tc.copies)
			s.Equal(tc.alreadyHeld, second.AlreadyHeld)
			s.Nil(second.Deepened)
			s.Nil(second.Receivers[0].Deepened)
			for _, e := range second.Effects {
				s.Nil(e.Deepened, "%s is told as before", e.Kind)
			}
		})
	}
}

// --- a cast ---

// exhaustingBless is Bless as the cleric casts it, its blessing swapped
// for exhaustion: a concentration spell whose one effect gives its
// targets exhaustion under the cast's link.
func (s *CastStatusTestSuite) exhaustingBless() *combatActions.Definition {
	d := s.definition(spells.Bless)
	s.Require().NotEmpty(d.Cast.Effects)
	for i := range d.Cast.Effects {
		d.Cast.Effects[i].Status.ID, d.Cast.Effects[i].Status.With, d.Cast.Effects[i].WithByOption = exhaustionID, nil, nil
	}
	return d
}

// castAtHero casts d at the hero under app, the hero holding held.
func (s *CastStatusTestSuite) castAtHero(d *combatActions.Definition, app string, held []status.Data, cleric ...status.Data) *Output {
	cast := []Participant{s.scenes.member(heroID, held...), s.scenes.member(allyID), caster(s.scenes.member(courierClericID, append([]status.Data{{ID: "marker"}}, cleric...)...))}
	out, err := s.castDefined(d, app, []string{heroID}, "", dice.NewRoller(), cast...)
	s.Require().NoError(err)
	return out
}

// Door: a cast. The hero holds exhaustion at 2 from the road; a cast that
// gives exhaustion leaves it at 3 and tells it deepened at the road's
// copy, given by the cleric. At 6 it says so and changes nothing.
func (s *CastStatusTestSuite) TestACastDeepensExhaustion() {
	for _, tc := range []struct{ from, to int }{{2, 3}, {6, 6}} {
		s.Run(fmt.Sprintf("from %d", tc.from), func() {
			held := []status.Data{exhaustedAt(tc.from, "road")}
			out := s.castAtHero(s.exhaustingBless(), "bless-1", held)

			s.Equal([]int{tc.to}, exhaustionLevels(heldAfter(out, heroID, held)))
			cast := s.castOf(out)
			s.Require().Len(cast.Targets, 1)
			s.Require().Len(cast.Targets[0].Applied, 1)
			told := cast.Targets[0].Applied[0]
			s.Equal(ImposedStatusGiven, told.Kind)
			s.Equal(status.Address{Holder: heroID, Status: exhaustionID, Link: "road"}, told.Address)
			s.Equal(courierClericID, told.GiverID)
			s.Equal(deepened("road", tc.from, tc.to), told.Deepened)
		})
	}
}

// Door: a cast, then a second concentration cast. What ending by link
// does to a deepened copy today, pinned by name. The copy keeps the first
// giving's link, so:
//   - the spell gives 1, the road deepens it to 2: when the spell's
//     concentration ends, its link ends the whole status, the road's level
//     included;
//   - the road gives 1, the spell deepens it to 2: when the spell's
//     concentration ends, nothing is held under its link, so its level
//     stays.
//
// Each link's share of a deepened count (Sickening Radiance: "levels
// caused by this spell go away when it ends") is a later opt-in, neither
// built nor ruled out (rpg-project#1999).
func (s *CastStatusTestSuite) TestEndingByLinkTakesBackNoShareOfADeepenedCount() {
	recast := func(held []status.Data, cleric []status.Data) []status.Data {
		out := s.castAtHero(s.definition(spells.Bless), "bless-2", held, cleric...)
		return heldAfter(out, heroID, held)
	}

	s.Run("the spell first", func() {
		out := s.castAtHero(s.exhaustingBless(), "bless-1", nil)
		held, cleric := statusesOf(out, heroID), statusesOf(out, courierClericID)
		s.Require().Equal([]int{1}, exhaustionLevels(held))
		s.Require().Equal("bless-1", links(cleric)[status.ConcentratingID], "the cleric concentrates on it")
		road := s.road(held)
		s.Require().Equal([]int{2}, exhaustionLevels(road))

		after := recast(road, withoutMarker(cleric))
		s.Empty(exhaustionLevels(after), "ending the spell's link ends every level, the road's too")
	})
	s.Run("the road first", func() {
		road := s.road(nil)
		s.Require().Equal([]int{1}, exhaustionLevels(road))
		out := s.castAtHero(s.exhaustingBless(), "bless-1", road)
		held, cleric := heldAfter(out, heroID, road), statusesOf(out, courierClericID)
		s.Require().Equal([]int{2}, exhaustionLevels(held))
		s.Require().Equal("bless-1", links(cleric)[status.ConcentratingID], "the spell's giving landed, so she concentrates on it")

		after := recast(held, withoutMarker(cleric))
		s.Equal([]int{2}, exhaustionLevels(after), "ending the spell's link takes back none of its level")
	})
}

// road is GiveStatus of exhaustion to the hero holding held, from the
// ally, under "road": the road's giving.
func (s *CastStatusTestSuite) road(held []status.Data) []status.Data {
	cast := []Participant{s.scenes.member(heroID, held...), s.scenes.member(allyID), caster(s.scenes.member(courierClericID, status.Data{ID: "marker"}))}
	out, err := GiveStatus(s.ctx, &GiveStatusInput{
		Member: heroID, StatusID: exhaustionID, ApplicationID: "road", SourceID: allyID, Source: cookRef(),
		Interaction: &Input{
			World: s.scenes.world(), Participants: cast, Game: s.scenes.game,
			Capabilities: encounter.Capabilities{
				Initiative: orderAsGiven{}, Driver: passDriver{}, Participation: everyoneParticipates{},
				Sight: everyoneSeesTheWholeMap{}, Equipment: noHandsAreObserved{}, HeldStatuses: noHandsAreObserved{},
				Sheets: noSheetsAsked{}, Roller: dice.NewRoller(), Actors: Actors,
			},
		},
	})
	s.Require().NoError(err)
	return heldAfter(out.Resolved, heroID, held)
}

// withoutMarker is saved without the marker castAtHero adds back.
func withoutMarker(saved []status.Data) []status.Data {
	var out []status.Data
	for _, d := range saved {
		if d.ID != "marker" {
			out = append(out, d)
		}
	}
	return out
}

// --- a failed save in a contest ---

// Door: a failed save. A contest whose failure gives exhaustion, against a
// saver at 2, leaves 3 and tells it deepened at the held copy, given by
// the instigator. At 6 it says so and changes nothing.
func (s *ContestDamageTestSuite) TestAFailedSaveDeepensExhaustion() {
	for _, tc := range []struct{ from, to int }{{2, 3}, {6, 6}} {
		s.Run(fmt.Sprintf("from %d", tc.from), func() {
			saver := s.saver(14)
			saver.Statuses = []status.Data{exhaustedAt(tc.from, "road")}
			out, err := s.resolve(saver, mock(nil, []combatActions.StatusGiving{{ID: exhaustionID}}, straightRoll), nil, nil)
			s.Require().NoError(err)

			outcome := s.outcome(out)
			s.Require().False(outcome.Succeeded)
			s.Require().Len(outcome.Imposed, 1)
			told := outcome.Imposed[0]
			s.Equal(ImposedStatusGiven, told.Kind)
			s.Equal(status.Address{Holder: heroID, Status: exhaustionID, Link: "road"}, told.Address)
			s.Equal(bardID, told.GiverID)
			s.Equal(deepened("road", tc.from, tc.to), told.Deepened)
			s.Equal([]int{tc.to}, exhaustionLevels(heldAfter(out, heroID, saver.Statuses)))
		})
	}
}

// --- a strike's hit ---

// Door: a hit. A dagger whose hit gives exhaustion, against the ally at 2,
// leaves 3 and tells it deepened. At 6 it says so and changes nothing.
func (s *StrikeCourierTestSuite) TestAHitDeepensExhaustion() {
	for _, tc := range []struct{ from, to int }{{2, 3}, {6, 6}} {
		s.Run(fmt.Sprintf("from %d", tc.from), func() {
			held := []status.Data{exhaustedAt(tc.from, "road")}
			in := s.strike()
			in.Definition = gives(exhaustionID, nil)
			s.roll(15, 3)
			o, out := s.strikeAt(in, s.three(nil, held, nil)...)
			s.Require().True(o.Hit)
			s.Require().Len(o.Statuses, 1)
			told := o.Statuses[0]
			s.True(told.Given, "a deepening is a giving")
			s.Require().Len(told.Imposed, 1)
			s.Equal(status.Address{Holder: allyID, Status: exhaustionID, Link: "road"}, told.Imposed[0].Address)
			s.Equal(heroID, told.Imposed[0].GiverID)
			s.Equal(deepened("road", tc.from, tc.to), told.Imposed[0].Deepened)
			s.Equal([]int{tc.to}, exhaustionLevels(heldAfter(out, allyID, held)))
		})
	}
}

// --- an activation: a thing's use ---

// drainingDraught is a thing whose use gives its user exhaustion.
func drainingDraught() *combatActions.Definition {
	return &combatActions.Definition{
		Ref:  core.Ref{Module: "site", Type: "items", ID: "draining-draught"},
		Name: "Draining draught",
		Effect: &combatActions.EffectProfile{
			To: combatActions.EffectSelf, Status: &combatActions.StatusGiving{ID: exhaustionID},
		},
	}
}

// Door: an activation (a thing's use, the description path a feature's use
// takes). The hero holds exhaustion at 2 from a first draught; a second
// draught leaves 3, and the activation's effect tells it deepened. At 6 it
// says so and changes nothing.
func (s *ActivateStatusTestSuite) TestAnActivationDeepensExhaustion() {
	for _, tc := range []struct{ from, to int }{{2, 3}, {6, 6}} {
		s.Run(fmt.Sprintf("from %d", tc.from), func() {
			held := exhaustedAt(tc.from, "draught-1")
			machine, err := NewAction(&ActionInput{Definition: *drainingDraught(), AttackerID: heroID, StatusApplicationID: "draught-2"})
			s.Require().NoError(err)
			out, err := s.resolve(machine, dice.NewRoller(), nil, s.scene(s.fixtures.barbarian(2), held)...)
			s.Require().NoError(err)

			s.Equal([]int{tc.to}, exhaustionLevels(heldAfter(out, heroID, []status.Data{held})))
			outcome, ok := out.Outcome.(ActivationOutcome)
			s.Require().True(ok)
			s.False(outcome.StartedOver)
			s.Require().Len(outcome.Effects, 1)
			told := outcome.Effects[0]
			s.Equal(EffectStatusGiven, told.Kind)
			s.Equal(status.Address{Holder: heroID, Status: exhaustionID, Link: "draught-1"}, told.Address)
			s.Equal(deepened("draught-1", tc.from, tc.to), told.Deepened)
		})
	}
}

// --- a status's own apply step ---

// wearyingCheck is the hero's Perception check holding held, on the
// rulebook game with wearying (and tireless) beside it: each d20 she rolls
// makes wearying's apply step give her exhaustion.
func (s *CheckCourierTestSuite) wearyingCheck(held ...status.Data) *CheckOutput {
	if !s.h.game.Has("wearying") {
		game, err := s.h.game.WithShapes(map[string]json.RawMessage{
			"wearying": json.RawMessage(wearyingShape), "tireless": json.RawMessage(tirelessShape),
		})
		s.Require().NoError(err)
		s.h.game = game
	}
	out, err := s.check(route(skills.Perception, 10), &d20Script{d20s: []int{8, 8}, other: 1}, takeEveryOffer{}, held...)
	s.Require().NoError(err)
	return out
}

// Door: a status's own apply step, fired by a real door (MakeCheck's
// rolled). Seven checks read 1 to 6, then 6: one level per giving, never
// two (the rulebook's Given fill is gone; the leaf deepens alone).
func (s *CheckCourierTestSuite) TestAStatusApplyStepDeepensExhaustionOncePerGiving() {
	held := []status.Data{{ID: "wearying"}}
	for i, want := range []int{1, 2, 3, 4, 5, 6, 6} {
		out := s.wearyingCheck(held...)
		if out.DirtyCharacter != nil {
			held = out.DirtyCharacter.Statuses
		}
		s.Equal([]int{want}, exhaustionLevels(held), "check %d", i+1)
		if want > i { // a giving that deepened, not one past the ceiling
			s.Require().Len(out.Given, 1, "check %d: the check tells its giving", i+1)
			s.Equal(heroID, out.Given[0].RecipientID, "check %d", i+1)
		}
	}
}

// Door: a status's own apply step. A holder at 2 holding tireless is
// asked Given, stops it, and is left at 2: the courier records the giving
// stopped, and nothing deepens.
func (s *CheckCourierTestSuite) TestAnImmunityStillStopsADeepeningApplyStep() {
	held := []status.Data{{ID: "wearying"}, {ID: "tireless"}, exhaustedAt(2, "road")}
	out := s.wearyingCheck(held...)
	after := held
	if out.DirtyCharacter != nil {
		after = out.DirtyCharacter.Statuses
	}
	s.Equal([]int{2}, exhaustionLevels(after))
}

// Door: a cast that pauses. The cast deepens the ally's exhaustion, then
// pauses on the hero's offer; its frozen outcome carries the deepening,
// told at the road's copy, not under the cast's link. The resume accepts
// it (a deepening's address names the held copy, which no cast link
// names) and finishes the cast: the ally at 3, the hero ducked.
func (s *CastStatusTestSuite) TestACastPausedAfterADeepeningResumes() {
	s.scenes.game = s.scenes.gameOf(castPoseSite)
	road := []status.Data{exhaustedAt(2, "road")}
	cast := func(out *Output) []Participant {
		hero := []status.Data{{ID: "ducker"}}
		ally := road
		cleric := []status.Data{{ID: "marker"}}
		if out != nil {
			hero, ally, cleric = heldAfter(out, heroID, hero), heldAfter(out, allyID, ally), heldAfter(out, courierClericID, cleric)
		}
		return []Participant{s.scenes.member(heroID, hero...), s.scenes.member(allyID, ally...), caster(s.scenes.member(courierClericID, cleric...))}
	}
	out, err := s.castDefined(s.exhaustingBless(), "bless-1", []string{allyID, heroID}, "", dice.NewRoller(), cast(nil)...)
	s.Require().NoError(err)
	s.Require().NotNil(out.Posed, "the hero is asked when targeted")

	done, err := s.resumeCast(out, Take(""), dice.NewRoller(), cast(out)...)
	s.Require().NoError(err, "the frozen deepening is told at the held copy, and the resume takes it")
	s.Nil(done.Posed)
	told := s.castOf(done)
	s.Require().Len(told.Targets, 2)
	s.Require().Len(told.Targets[0].Applied, 1)
	s.Equal(deepened("road", 2, 3), told.Targets[0].Applied[0].Deepened)
	s.Equal([]int{3}, exhaustionLevels(heldAfter(done, allyID, heldAfter(out, allyID, road))))
	s.NotNil(told.Targets[1].Warded)
}

// Door: an activation whose thing gives for a count of rounds. A first
// giving arms the count under the giving's link; a giving that deepens a
// copy already held arms none, since its link names nothing held and a
// lapse under it would end nothing. Its rounds are the giving's share of
// the count, which is the per-link gap (rpg-project#1999), not built.
func (s *ActivateStatusTestSuite) TestADeepeningGivingForRoundsArmsNoCount() {
	timed := drainingDraught()
	timed.Effect.Status.Rounds = 10
	use := func(held ...status.Data) *Output {
		machine, err := NewAction(&ActionInput{Definition: *timed, AttackerID: heroID, StatusApplicationID: "draught-2"})
		s.Require().NoError(err)
		out, err := s.resolve(machine, dice.NewRoller(), nil, s.scene(s.fixtures.barbarian(2), held...)...)
		s.Require().NoError(err)
		return out
	}

	first := use()
	s.Require().Len(first.StatusRoundCountChanges, 1, "a first giving counts its rounds")
	s.Equal("draught-2", first.StatusRoundCountChanges[0].ApplicationID)

	again := use(exhaustedAt(2, "draught-1"))
	s.Equal([]int{3}, exhaustionLevels(heldAfter(again, heroID, nil)))
	s.Empty(again.StatusRoundCountChanges, "a deepening arms no count under a link nothing holds")
}
