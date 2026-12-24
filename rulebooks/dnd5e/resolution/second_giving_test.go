// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"encoding/json"
	"maps"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/features"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/magicitems"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// second_giving_test.go: what a second giving of a site status does is the
// status's own again, read from the game (status.Game.AgainOf,
// status.Game.RefusesGiving), never the giving's. Each again is a raise of
// the maximum hit points by 2, so what counts is read off the sheet.

// toughenedID is the site status given twice.
const toughenedID = "toughened"

// toughenedBlock is Toughened (+2 maximum hit points) with again.
func toughenedBlock(again string) string {
	return `{"name":"Toughened","changes":[{"max_hit_points":2}],"maintenance":[{"ends_on":"rest"}],"again":"` + again + `"}`
}

// toughenedKeptBlock is Toughened kept by its giver, which a line gives to
// several receivers at once.
func toughenedKeptBlock(again string) string {
	return `{"name":"Toughened","kept_by":"giver","changes":[{"max_hit_points":2}],"maintenance":[{"ends_on":"rest"}],"again":"` + again + `"}`
}

// toughenedGame is the cast site with Toughened compiled from block.
func (s *GiveStatusStatusesTestSuite) toughenedGame(block string) *status.Game {
	var site map[string]json.RawMessage
	s.Require().NoError(json.Unmarshal([]byte(castStatusSite), &site))
	maps.Copy(site, s.compiled(toughenedID, block))
	game, err := status.NewGame(&status.GameInput{Rulebook: status.Rulebook(), Site: site})
	s.Require().NoError(err)
	s.scenes.game = game
	return game
}

// maximumOf is member's maximum hit points with what they hold in game.
func (s *GiveStatusStatusesTestSuite) maximumOf(out *Output, member string, game *status.Game) int {
	sheet := dirty(out, member)
	s.Require().NotNil(sheet)
	loaded, err := character.Load(s.ctx, sheet)
	s.Require().NoError(err)
	loaded.ReadStatusesIn(game)
	return loaded.GetMaxHitPoints()
}

// TestALineGivesAStackingOrOneAppliesStatusTwice: the cleric and the ally
// each give the hero Toughened under their own giving, on lines she chose.
// Neither again refuses, so both givings are held; "stacks" counts both
// (+4), "one applies" counts one (+2).
func (s *GiveStatusStatusesTestSuite) TestALineGivesAStackingOrOneAppliesStatusTwice() {
	for again, raise := range map[string]int{"stacks": 4, "one applies": 2} {
		s.Run(again, func() {
			game := s.toughenedGame(toughenedBlock(again))
			party := s.party(nil)
			base := party[0].Character.MaxHitPoints

			first, err := s.give(GiveStatusInput{Member: heroID, StatusID: toughenedID, ApplicationID: "tough-cleric", Chosen: true}, party...)
			s.Require().NoError(err)
			second, err := s.give(GiveStatusInput{
				Member: heroID, StatusID: toughenedID, ApplicationID: "tough-ally", SourceID: allyID, Chosen: true,
			}, s.party(first.Resolved)...)
			s.Require().NoError(err)

			s.False(second.AlreadyHeld, "a second giver's giving is a giving")
			s.Equal(map[string]string{toughenedID: "tough-cleric"}, links(statusesOf(first.Resolved, heroID)))
			s.Len(statusesOf(second.Resolved, heroID), 2, "both givings are held")
			s.Equal(base+raise, s.maximumOf(second.Resolved, heroID, game))
		})
	}
}

// TestALineRefusesARefusedStatusInTheReadersWords: the hero holds Toughened
// from the cleric; the ally's line, which she chose, gives it again. Its
// again is "refused", so the line is refused before anything is given, in
// the rulebook reader's words, and nothing comes back.
func (s *GiveStatusStatusesTestSuite) TestALineRefusesARefusedStatusInTheReadersWords() {
	s.toughenedGame(toughenedBlock("refused"))
	first, err := s.give(GiveStatusInput{Member: heroID, StatusID: toughenedID, ApplicationID: "tough-cleric", Chosen: true}, s.party(nil)...)
	s.Require().NoError(err)

	out, err := s.give(GiveStatusInput{
		Member: heroID, StatusID: toughenedID, ApplicationID: "tough-ally", SourceID: allyID, Chosen: true,
	}, s.party(first.Resolved)...)

	s.Require().ErrorIs(err, ErrSecondGivingRefused)
	s.ErrorContains(err, "already holding Toughened")
	s.Nil(out)
}

// TestAGivingNobodyChoseNeverAsks: the same second giving of a refused
// Toughened, from a giving nobody chose (a state's status): nothing is
// asked and nothing is refused; the leaf gives her nothing new, and she
// holds the one Toughened.
func (s *GiveStatusStatusesTestSuite) TestAGivingNobodyChoseNeverAsks() {
	s.toughenedGame(toughenedBlock("refused"))
	first, err := s.give(GiveStatusInput{Member: heroID, StatusID: toughenedID, ApplicationID: "tough-cleric"}, s.party(nil)...)
	s.Require().NoError(err)

	out, err := s.give(GiveStatusInput{
		Member: heroID, StatusID: toughenedID, ApplicationID: "tough-ally", SourceID: allyID,
	}, s.party(first.Resolved)...)

	s.Require().NoError(err)
	held := statusesOf(first.Resolved, heroID)
	if sheet := dirty(out.Resolved, heroID); sheet != nil {
		held = sheet.Statuses
	}
	s.Equal(map[string]string{toughenedID: "tough-cleric"}, links(held), "still the first giving alone")
}

// TestALineToSeveralSkipsTheHolders: the hero holds a refused, kept
// Toughened from the cleric's first giving; the cleric's second line gives
// it to the hero and the ally. Not every receiver would refuse it, so the
// line is not refused: the hero is answered already holding it and given
// nothing, the ally is given it.
func (s *GiveStatusStatusesTestSuite) TestALineToSeveralSkipsTheHolders() {
	s.toughenedGame(toughenedKeptBlock("refused"))
	first, err := s.give(GiveStatusInput{Members: []string{heroID}, StatusID: toughenedID, ApplicationID: "tough-1", Chosen: true}, s.party(nil)...)
	s.Require().NoError(err)

	out, err := s.give(GiveStatusInput{
		Members: []string{heroID, allyID}, StatusID: toughenedID, ApplicationID: "tough-2", Chosen: true,
	}, s.party(first.Resolved)...)

	s.Require().NoError(err)
	s.Require().Len(out.Receivers, 2)
	s.Equal(heroID, out.Receivers[0].Member)
	s.True(out.Receivers[0].AlreadyHeld, "the holder is skipped")
	s.Empty(out.Receivers[0].Address.SourceID, "and given nothing")
	s.Equal(allyID, out.Receivers[1].Member)
	s.False(out.Receivers[1].AlreadyHeld)
	s.Equal("tough-2", out.Receivers[1].Address.SourceID, "the ally is given it")
	s.Equal("tough-2", links(statusesOf(out.Resolved, allyID))[toughenedID])
	s.Nil(dirty(out.Resolved, heroID), "nothing of the hero's changed")
}

// TestALineToSeveralWhoAllHoldItIsRefused: both receivers already hold the
// refused, kept Toughened; a line to both is refused in the reader's words.
func (s *GiveStatusStatusesTestSuite) TestALineToSeveralWhoAllHoldItIsRefused() {
	s.toughenedGame(toughenedKeptBlock("refused"))
	first, err := s.give(GiveStatusInput{Members: []string{heroID, allyID}, StatusID: toughenedID, ApplicationID: "tough-1", Chosen: true}, s.party(nil)...)
	s.Require().NoError(err)

	out, err := s.give(GiveStatusInput{
		Members: []string{heroID, allyID}, StatusID: toughenedID, ApplicationID: "tough-2", Chosen: true,
	}, s.party(first.Resolved)...)

	s.Require().ErrorIs(err, ErrSecondGivingRefused)
	s.ErrorContains(err, "already holding Toughened")
	s.Nil(out)
}

// toughTonic is a one-charge thing whose grant gives Toughened (the block)
// to its user.
func (s *EffectGiveRoundsTestSuite) toughTonic(itemID, block string) magicitems.Data {
	given, err := features.GiveStatus(&features.GiveStatusInput{
		ID: bullsID, Defined: json.RawMessage(block), Action: features.HealActionBonus,
	})
	s.Require().NoError(err)
	return s.fixtures.ownedThing(itemID, magicitems.Description{
		Ref: core.Ref{Module: "site", Type: "items", ID: itemID}, Name: "Tough tonic",
		Pools: map[string]magicitems.Pool{"charges": {Maximum: 1}},
		Grants: map[string]magicitems.Grant{
			bullsGrant: {Ability: given.Ability, Parameters: given.Parameters, Pool: "charges", Uses: 1},
		},
	})
}

// toughHolder is the fighter holding two tough tonics, written with
// written, and the game block compiles to. The root's thing door compiles
// a thing's block with the conditions library's compiler, which refuses
// "stacks" and "one applies"; a test of those writes the tonics with
// another again and puts block in the description it uses ([toughUse]).
func (s *EffectGiveRoundsTestSuite) toughHolder(written, block string) (*character.Data, *status.Game) {
	compiled, err := status.CompileStatus(&status.CompileInput{ID: bullsID, Status: json.RawMessage(block), AllowUnreleased: true})
	s.Require().NoError(err)
	site, err := json.Marshal(compiled.Site)
	s.Require().NoError(err)
	s.scenes.game = s.scenes.gameOf(string(site))
	data := s.fixtures.holder(s.toughTonic("tonic-a", written), s.toughTonic("tonic-b", written))
	data.Conditions = nil
	return data, s.scenes.game
}

// toughUse is the description of using itemID's grant as data describes
// it, its status's block put as block.
func (s *EffectGiveRoundsTestSuite) toughUse(data *character.Data, itemID, block string) *combatActions.Definition {
	definition := s.fixtures.statusDefinition(data, itemID)
	s.Require().NotNil(definition.Effect)
	s.Require().NotNil(definition.Effect.Status)
	definition.Effect.Status.Defined = json.RawMessage(block)
	return definition
}

// useOn is the fighter using definition under link on turn, on the
// statuses path.
func (s *EffectGiveRoundsTestSuite) useOn(data *character.Data, definition *combatActions.Definition, link string, turn int) (*Output, error) {
	machine, err := NewAction(&ActionInput{Definition: *definition, AttackerID: activationFighterID, StatusApplicationID: link})
	s.Require().NoError(err)
	out, err := Resolve(s.ctx, &Input{
		World: s.fixtures.fighterOnlyWorld(), Participants: []Participant{{Character: data}}, Machine: machine,
		Game:         s.scenes.game,
		Cost:         &Cost{PayerID: activationFighterID, Profile: definition.Cost, Turn: &Turn{Number: turn, Speed: 30}},
		Capabilities: s.fixtures.statusCapabilities(),
	})
	if err != nil {
		return nil, err
	}
	return s.scenes.recordable(out, nil)
}

// TestAThingGivesAStackingOrOneAppliesStatusTwice: the fighter drinks two
// tonics, each giving her Toughened under its own giving. Neither again
// refuses, so the door asks and lets both through: "stacks" counts both
// (+4), "one applies" counts one (+2).
func (s *EffectGiveRoundsTestSuite) TestAThingGivesAStackingOrOneAppliesStatusTwice() {
	for again, raise := range map[string]int{"stacks": 4, "one applies": 2} {
		s.Run(again, func() {
			block := toughenedBlock(again)
			data, game := s.toughHolder(toughenedBlock("starts over"), block)
			base := data.MaxHitPoints

			first, err := s.useOn(data, s.toughUse(data, "tonic-a", block), "tough-a", 1)
			s.Require().NoError(err)
			sheet := dirty(first, activationFighterID)
			s.Require().NotNil(sheet)
			second, err := s.useOn(sheet, s.toughUse(sheet, "tonic-b", block), "tough-b", 2)
			s.Require().NoError(err, "a second giving that is a giving is not refused")

			after := dirty(second, activationFighterID)
			s.Require().NotNil(after)
			s.Len(statusesOf(second, activationFighterID), 2, "both givings are held")
			loaded, err := character.Load(s.ctx, after)
			s.Require().NoError(err)
			loaded.ReadStatusesIn(game)
			s.Equal(base+raise, loaded.GetMaxHitPoints())
		})
	}
}

// TestAThingRefusesARefusedStatusBeforePaying: the fighter holds Toughened
// from one tonic and drinks the other, described before she held it (the
// sheet's own describing refuses it after). Its again is "refused", so the
// door refuses the use before it charges, in the reader's words, and the
// second tonic keeps its charge.
func (s *EffectGiveRoundsTestSuite) TestAThingRefusesARefusedStatusBeforePaying() {
	block := toughenedBlock("refused")
	data, _ := s.toughHolder(block, block)
	second := s.toughUse(data, "tonic-b", block)
	first, err := s.useOn(data, s.toughUse(data, "tonic-a", block), "tough-a", 1)
	s.Require().NoError(err)
	sheet := dirty(first, activationFighterID)
	s.Require().NotNil(sheet)

	out, err := s.useOn(sheet, second, "tough-b", 2)

	s.Require().ErrorIs(err, ErrActivationRefused)
	s.ErrorContains(err, "already holding Toughened")
	s.Nil(out)
	left, listed := chargesLeft(sheet, "tonic-b")
	s.Require().True(listed)
	s.Equal(1, left, "nothing was paid")
}
