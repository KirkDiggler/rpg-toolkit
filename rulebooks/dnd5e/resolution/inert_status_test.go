// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"encoding/json"

	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// A held world status loads INERT when its entry is gone from the world's
// list, does not compile, or no longer fits what it was saved with
// (status.Game.Load): it answers nothing and hears nothing, and the
// courier carries it back to its sheet as it was saved. These tests hold
// one in a strike, a cast and a boundary, and give one again.

const (
	// worldDazed is Dazed on a world's list: disadvantage on its holder's
	// attacks, so a strike by her takes the lower die.
	worldDazed      = "dazed"
	worldDazedBlock = `{"name":"Dazed","changes":[{"disadvantage":"attacks"}],"maintenance":[{"ends_on":"rest"}],"again":"refused"}`
	// worldMoved is a world status that ends when its holder is relocated.
	worldMoved      = "moved"
	worldMovedBlock = `{"name":"Moved","changes":[{"advantage":"saves"}],"maintenance":[{"ends_on":"relocated"}],"again":"refused"}`
	// brokenBlock is an entry that does not compile.
	brokenBlock = `{"name":"Broken","changes":[{"fly":1}],"maintenance":[{"ends_on":"rest"}],"again":"refused"}`
)

// staleCount is a saved count for a resource no world entry here
// declares: a status saved with it no longer fits, and loads inert
// (status.InertChanged).
var staleCount = map[string]int{"stale": 1}

// worldGameOf is site's game, beside the rulebook, with world as the
// world's list.
func (s *courierScenes) worldGameOf(site string, world map[string]string) *status.Game {
	var written map[string]json.RawMessage
	s.Require().NoError(json.Unmarshal([]byte(site), &written))
	list := map[string]json.RawMessage{}
	for id, block := range world {
		list[id] = json.RawMessage(block)
	}
	game, err := shapesGame(written, list)
	s.Require().NoError(err)
	return game
}

// blockName is a world entry's name: the title a held copy of it was saved
// under (status.Data.Title), which a changed inert copy keeps.
func blockName(block string) string {
	var named struct {
		Name string `json:"name"`
	}
	if err := json.Unmarshal([]byte(block), &named); err != nil {
		panic(err)
	}
	return named.Name
}

// inertCase is one way a held world status id loads: its list, and what
// it was saved with.
type inertCase struct {
	world map[string]string
	saved status.Data
}

// inertCases are id's inert loads, by reason, given block as the entry
// that plays: gone, broken and changed; and a clash, a held copy of a
// world entry whose name the rulebook has since taken (blessed) that does
// not fit the rulebook's.
func inertCases(id, block string) map[status.InertReason]inertCase {
	return map[status.InertReason]inertCase{
		status.InertGone:    {world: map[string]string{}, saved: status.Data{ID: id}},
		status.InertBroken:  {world: map[string]string{id: brokenBlock}, saved: status.Data{ID: id}},
		status.InertChanged: {world: map[string]string{id: block}, saved: status.Data{ID: id, Have: staleCount, Title: blockName(block)}},
		status.InertClash:   {world: map[string]string{"blessed": block}, saved: status.Data{ID: "blessed", Have: staleCount}},
	}
}

// TestAnInertWorldStatusAnswersNoStrike: the hero, Dazed from the world's
// list, strikes with the lower die while her entry plays; held inert, she
// strikes with the first die, the strike goes through, and her status is
// left on her sheet as it was saved.
func (s *StrikeCourierTestSuite) TestAnInertWorldStatusAnswersNoStrike() {
	s.game = s.worldGameOf(courierSite, map[string]string{worldDazed: worldDazedBlock})
	s.roll(16, 4)
	o, _ := s.strikeAt(s.strike(), s.three([]status.Data{{ID: worldDazed}}, nil, nil)...)
	s.Equal(4, o.Roll, "while her entry plays, Dazed takes the lower die")

	for why, c := range inertCases(worldDazed, worldDazedBlock) {
		s.Run(string(why), func() {
			s.game = s.worldGameOf(courierSite, c.world)
			s.roll(16, 4)
			o, out := s.strikeAt(s.strike(), s.three([]status.Data{c.saved}, nil, nil)...)
			s.Equal(16, o.Roll, "an inert status answers nothing")
			s.Nil(dirty(out, heroID), "her inert status is left as it was saved")
		})
	}
}

// TestACastByAHolderOfAnInertWorldStatusKeepsIt: the cleric, holding a
// world status that loads inert, casts Shield of Faith on the ally; the
// cast lands and the cleric's inert status is written back as it was
// saved.
func (s *CastStatusTestSuite) TestACastByAHolderOfAnInertWorldStatusKeepsIt() {
	for why, c := range inertCases(worldDazed, worldDazedBlock) {
		s.Run(string(why), func() {
			var site map[string]json.RawMessage
			s.Require().NoError(json.Unmarshal([]byte(castStatusSite), &site))
			written, err := json.Marshal(site)
			s.Require().NoError(err)
			s.scenes.game = s.scenes.worldGameOf(string(written), c.world)
			cast := []Participant{s.scenes.member(heroID), s.scenes.member(allyID), caster(s.scenes.member(courierClericID, status.Data{ID: "marker"}, c.saved))}

			out, err := s.castIn(spells.ShieldOfFaith, "faith-1", []string{allyID}, "", dice.NewRoller(), cast...)
			s.Require().NoError(err)
			s.Contains(links(statusesOf(out, allyID)), "shield_of_faith", "the cast lands")
			s.Contains(s.keep(out, courierClericID, []status.Data{{ID: "marker"}, c.saved}), c.saved,
				"the cleric's inert status is kept as it was saved")
		})
	}
}

// TestAnInertWorldStatusIsNotEndedByItsBoundary: Moved ends when its
// holder is relocated while its entry plays; held inert it hears nothing,
// so the relocation ends nothing and her sheet is left alone.
func (s *BoundaryStatusesTestSuite) TestAnInertWorldStatusIsNotEndedByItsBoundary() {
	moved := &BoundaryInput{Crossed: []encounter.Boundary{turn(relocated, heroID)}}
	s.scenes.game = s.scenes.worldGameOf(boundarySite, map[string]string{worldMoved: worldMovedBlock})
	out, err := s.cross(moved, s.scenes.member(heroID, status.Data{ID: worldMoved}))
	s.Require().NoError(err)
	s.Equal([][3]string{{heroID, ref(worldMoved), string(status.ReasonRelocated)}}, boundaryEnded(out),
		"while its entry plays, the relocation ends it")

	for why, c := range inertCases(worldMoved, worldMovedBlock) {
		s.Run(string(why), func() {
			s.scenes.game = s.scenes.worldGameOf(boundarySite, c.world)
			out, err := s.cross(moved, s.scenes.member(heroID, c.saved))
			s.Require().NoError(err)
			s.Empty(boundaryEnded(out), "an inert status hears nothing")
			s.Nil(dirty(out, heroID), "her inert status is left as it was saved")
		})
	}
}

// TestAGivingOfAGoneOrBrokenWorldStatusIsRefusedInItsWords: a giving of a
// world id gone from the list is refused as gone, in the list's words; a
// giving of an entry that does not compile is refused in the compiler's.
// Chosen or not, nothing is given.
func (s *GiveStatusStatusesTestSuite) TestAGivingOfAGoneOrBrokenWorldStatusIsRefusedInItsWords() {
	var site map[string]json.RawMessage
	s.Require().NoError(json.Unmarshal([]byte(castStatusSite), &site))
	written, err := json.Marshal(site)
	s.Require().NoError(err)
	for _, chosen := range []bool{false, true} {
		s.scenes.game = s.scenes.worldGameOf(string(written), nil)
		_, err := s.give(GiveStatusInput{Member: heroID, StatusID: worldDazed, ApplicationID: "dazed-1", Chosen: chosen}, s.party(nil)...)
		s.Require().ErrorIs(err, ErrUnknownStatus)
		s.Require().ErrorIs(err, status.ErrNotInGame)
		s.ErrorContains(err, `no status called "dazed" on the world's list`)

		s.scenes.game = s.scenes.worldGameOf(string(written), map[string]string{worldDazed: brokenBlock})
		_, err = s.give(GiveStatusInput{Member: heroID, StatusID: worldDazed, ApplicationID: "dazed-1", Chosen: chosen}, s.party(nil)...)
		s.Require().ErrorIs(err, ErrBadAction)
		s.Require().ErrorIs(err, status.ErrBroken)
		s.ErrorContains(err, "fly: not a change")
	}
}

// TestAGivingBesideAChangedInertCopy: the hero holds Toughened inert, its
// entry changed since. A refused entry counts the inert copy as held: a
// line answers it held and gives nothing, a chosen giving is refused in
// the reader's words. A stacking entry is given beside the inert copy.
func (s *GiveStatusStatusesTestSuite) TestAGivingBesideAChangedInertCopy() {
	var site map[string]json.RawMessage
	s.Require().NoError(json.Unmarshal([]byte(castStatusSite), &site))
	written, err := json.Marshal(site)
	s.Require().NoError(err)
	inert := status.Data{ID: worldToughened, Have: staleCount, Title: "Toughened"}
	cast := s.party(nil)
	cast[0] = s.scenes.member(heroID, inert)

	s.scenes.game = s.scenes.worldGameOf(string(written), map[string]string{worldToughened: toughenedBlock("refused")})
	out, err := s.give(GiveStatusInput{Member: heroID, StatusID: worldToughened, ApplicationID: "tough-2"}, cast...)
	s.Require().NoError(err)
	s.True(out.AlreadyHeld, "the inert copy counts as held")
	s.Empty(statusesOf(out.Resolved, heroID), "nothing is given, and her sheet is left alone")

	_, err = s.give(GiveStatusInput{Member: heroID, StatusID: worldToughened, ApplicationID: "tough-2", Chosen: true}, cast...)
	s.Require().ErrorIs(err, ErrSecondGivingRefused)
	s.ErrorContains(err, "already holding Toughened")

	s.scenes.game = s.scenes.worldGameOf(string(written), map[string]string{worldToughened: toughenedBlock("stacks")})
	out, err = s.give(GiveStatusInput{Member: heroID, StatusID: worldToughened, ApplicationID: "tough-2"}, cast...)
	s.Require().NoError(err)
	s.False(out.AlreadyHeld)
	held := statusesOf(out.Resolved, heroID)
	s.Contains(held, inert, "the inert copy is kept as it was saved")
	s.Len(held, 2, "the giving lands beside it")
}

// TestAThingNamingAGoneOrBrokenWorldStatusIsRefused: a thing whose grant
// names a world id gone from the list is refused as gone, in the list's
// words; one whose entry does not compile, in the compiler's. Either way
// the use comes to nothing, so nothing is paid.
func (s *EffectGiveRoundsTestSuite) TestAThingNamingAGoneOrBrokenWorldStatusIsRefused() {
	block := toughenedBlock("refused")
	for name, c := range map[string]struct {
		world map[string]json.RawMessage
		want  string
	}{
		"gone":   {world: nil, want: `no status called "toughened" on the world's list`},
		"broken": {world: map[string]json.RawMessage{worldToughened: json.RawMessage(brokenBlock)}, want: "fly: not a change"},
	} {
		s.Run(name, func() {
			data, _ := s.toughHolder(block)
			game, err := status.RulebookGame().WithWorld(c.world)
			s.Require().NoError(err)
			s.scenes.game = game
			use := s.toughUse(data, "tonic-a")
			use.Effect.Status.ID = worldToughened

			out, err := s.useOn(data, use, "tough-a", 1)
			s.Require().Error(err)
			s.ErrorContains(err, c.want)
			if name == "gone" {
				s.ErrorIs(err, status.ErrNotInGame)
			} else {
				s.ErrorIs(err, status.ErrBroken)
			}
			s.Nil(out)
		})
	}
}
