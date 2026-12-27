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

// toughenedKeptBlock is Toughened kept by its giver, which one giving gives to
// several receivers at once.
func toughenedKeptBlock(again string) string {
	return `{"name":"Toughened","kept_by":"giver","changes":[{"max_hit_points":2}],"maintenance":[{"ends_on":"rest"}],"again":"` + again + `"}`
}

// toughenedGame is the cast site with Toughened compiled from block.
func (s *GiveStatusStatusesTestSuite) toughenedGame(block string) *status.Game {
	var site map[string]json.RawMessage
	s.Require().NoError(json.Unmarshal([]byte(castStatusSite), &site))
	maps.Copy(site, s.compiled(toughenedID, block))
	game, err := shapesGame(site, nil)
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

// TestASecondGiverGivesAStackingOrOneAppliesStatus: the cleric and the
// ally each give the hero Toughened under their own giving, on lines.
// Neither again refuses, so both givings are held; "stacks" counts both
// (+4), "one applies" counts one (+2).
func (s *GiveStatusStatusesTestSuite) TestASecondGiverGivesAStackingOrOneAppliesStatus() {
	for again, raise := range map[string]int{"stacks": 4, "one applies": 2} {
		s.Run(again, func() {
			game := s.toughenedGame(toughenedBlock(again))
			party := s.party(nil)
			base := party[0].Character.MaxHitPoints

			first, err := s.give(GiveStatusInput{Member: heroID, StatusID: toughenedID, ApplicationID: "tough-cleric"}, party...)
			s.Require().NoError(err)
			second, err := s.give(GiveStatusInput{
				Member: heroID, StatusID: toughenedID, ApplicationID: "tough-ally", SourceID: allyID,
			}, s.party(first.Resolved)...)
			s.Require().NoError(err)

			s.False(second.AlreadyHeld, "a second giver's giving is a giving")
			s.Equal(map[string]string{toughenedID: "tough-cleric"}, links(statusesOf(first.Resolved, heroID)))
			s.Len(statusesOf(second.Resolved, heroID), 2, "both givings are held")
			s.Equal(base+raise, s.maximumOf(second.Resolved, heroID, game))
		})
	}
}

// TestALineFromASecondGiverOfARefusedStatusIsNotGiven: the hero holds a
// refused Toughened (kept by its giver, or not) from the cleric; the
// ally's line, which nobody chose, gives it again. It is not refused, and
// the hero is answered already holding it, not given it: no fresh
// giving's answer: its address names the cleric's copy she holds (the
// record a telling names for her, as held after the give), nothing new is
// on her sheet, and no keeper's record for the ally, whose giving did not
// land.
func (s *GiveStatusStatusesTestSuite) TestALineFromASecondGiverOfARefusedStatusIsNotGiven() {
	for name, block := range map[string]string{"kept": toughenedKeptBlock("refused"), "not kept": toughenedBlock("refused")} {
		s.Run(name, func() {
			s.toughenedGame(block)
			first, err := s.give(GiveStatusInput{Members: []string{heroID}, StatusID: toughenedID, ApplicationID: "tough-cleric"}, s.party(nil)...)
			s.Require().NoError(err)

			out, err := s.give(GiveStatusInput{
				Members: []string{heroID}, StatusID: toughenedID, ApplicationID: "tough-ally", SourceID: allyID,
			}, s.party(first.Resolved)...)

			s.Require().NoError(err, "a line nobody chose is never refused")
			s.Require().Len(out.Receivers, 1)
			answer := out.Receivers[0]
			s.True(answer.AlreadyHeld, "she already holds it: not given")
			s.True(out.AlreadyHeld)
			s.False(answer.NotGivenGivingStands)
			s.False(answer.StartedOver)
			s.Equal("tough-cleric", answer.Address.Link, "the address names the copy she holds, not the ally's giving")
			s.Nil(dirty(out.Resolved, heroID), "nothing of the hero's changed")
			s.Nil(dirty(out.Resolved, allyID), "the ally keeps no record of a giving that did not land")
		})
	}
}

// TestAChosenGivingRefusesARefusedStatusInTheReadersWords: the hero holds
// Toughened from the cleric; a chosen giving from the ally gives it again.
// Its again is "refused", so the giving is refused before anything is
// given, in the reader's words, and nothing comes back.
func (s *GiveStatusStatusesTestSuite) TestAChosenGivingRefusesARefusedStatusInTheReadersWords() {
	s.toughenedGame(toughenedBlock("refused"))
	first, err := s.give(GiveStatusInput{Member: heroID, StatusID: toughenedID, ApplicationID: "tough-cleric"}, s.party(nil)...)
	s.Require().NoError(err)

	out, err := s.give(GiveStatusInput{
		Member: heroID, StatusID: toughenedID, ApplicationID: "tough-ally", SourceID: allyID, Chosen: true,
	}, s.party(first.Resolved)...)

	s.Require().ErrorIs(err, ErrSecondGivingRefused)
	var refused *SecondGivingRefusedError
	s.Require().ErrorAs(err, &refused, "the words are read, not cut out of the text")
	s.Contains(refused.Words, "already holding Toughened")
	s.NotContains(refused.Words, "resolution:", "the words are the reader's alone")
	s.Nil(out)
}

// TestAGivingToSeveralSkipsTheHolders: the hero holds a refused, kept
// Toughened from the cleric's first giving; a second giving goes to the
// hero and the ally. Chosen or not, it is not refused (not every receiver
// holds it): the hero is answered already holding it and given nothing —
// her address names the first giving's record she holds — and the ally is
// given it.
func (s *GiveStatusStatusesTestSuite) TestAGivingToSeveralSkipsTheHolders() {
	for _, chosen := range []bool{true, false} {
		s.Run(map[bool]string{true: "chosen", false: "a line"}[chosen], func() {
			s.toughenedGame(toughenedKeptBlock("refused"))
			first, err := s.give(GiveStatusInput{Members: []string{heroID}, StatusID: toughenedID, ApplicationID: "tough-1"}, s.party(nil)...)
			s.Require().NoError(err)

			out, err := s.give(GiveStatusInput{
				Members: []string{heroID, allyID}, StatusID: toughenedID, ApplicationID: "tough-2", Chosen: chosen,
			}, s.party(first.Resolved)...)

			s.Require().NoError(err)
			s.Require().Len(out.Receivers, 2)
			s.Equal(heroID, out.Receivers[0].Member)
			s.True(out.Receivers[0].AlreadyHeld, "the holder is skipped")
			s.Equal("tough-1", out.Receivers[0].Address.Link, "given nothing: her address is the record she holds")
			s.Equal(allyID, out.Receivers[1].Member)
			s.False(out.Receivers[1].AlreadyHeld)
			s.Equal("tough-2", out.Receivers[1].Address.Link, "the ally is given it")
			s.Equal("tough-2", links(statusesOf(out.Resolved, allyID))[toughenedID])
			s.Nil(dirty(out.Resolved, heroID), "nothing of the hero's changed")
		})
	}
}

// TestAChosenGivingToSeveralWhoAllHoldItIsRefused: both receivers already
// hold the refused, kept Toughened; a chosen giving to both is refused in
// the reader's words. A line to both gives nothing and answers both
// already holding it.
func (s *GiveStatusStatusesTestSuite) TestAChosenGivingToSeveralWhoAllHoldItIsRefused() {
	s.toughenedGame(toughenedKeptBlock("refused"))
	first, err := s.give(GiveStatusInput{Members: []string{heroID, allyID}, StatusID: toughenedID, ApplicationID: "tough-1"}, s.party(nil)...)
	s.Require().NoError(err)
	again := GiveStatusInput{Members: []string{heroID, allyID}, StatusID: toughenedID, ApplicationID: "tough-2", Chosen: true}

	out, err := s.give(again, s.party(first.Resolved)...)
	s.Require().ErrorIs(err, ErrSecondGivingRefused)
	s.ErrorContains(err, "already holding Toughened")
	s.Nil(out)

	again.Chosen = false
	line, err := s.give(again, s.party(first.Resolved)...)
	s.Require().NoError(err)
	s.Require().Len(line.Receivers, 2)
	s.True(line.Receivers[0].AlreadyHeld)
	s.True(line.Receivers[1].AlreadyHeld)
	s.Empty(line.Resolved.DirtyCharacters, "nothing is given, and nothing is kept")
}

// toughTonic is a one-charge thing whose grant gives Toughened, by id in
// the scene's game, to its user.
func (s *EffectGiveRoundsTestSuite) toughTonic(itemID string) magicitems.Data {
	given, err := features.GiveStatus(&features.GiveStatusInput{
		ID: bullsID, Statuses: s.scenes.game, Action: features.HealActionBonus,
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

// toughHolder is the fighter holding two tough tonics, each giving
// Toughened by id, in the game block compiles to.
func (s *EffectGiveRoundsTestSuite) toughHolder(block string) (*character.Data, *status.Game) {
	compiled, err := status.CompileStatus(&status.CompileInput{ID: bullsID, Status: json.RawMessage(block), AllowUnreleased: true})
	s.Require().NoError(err)
	site, err := json.Marshal(compiled.Statuses)
	s.Require().NoError(err)
	s.scenes.game = s.scenes.gameOf(string(site))
	s.fixtures.game = s.scenes.game
	data := s.fixtures.holder(s.toughTonic("tonic-a"), s.toughTonic("tonic-b"))
	return data, s.scenes.game
}

// toughUse is the description of using itemID's grant as data describes
// it.
func (s *EffectGiveRoundsTestSuite) toughUse(data *character.Data, itemID string) *combatActions.Definition {
	definition := s.fixtures.statusDefinition(data, itemID)
	s.Require().NotNil(definition.Effect)
	s.Require().NotNil(definition.Effect.Status)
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
			data, game := s.toughHolder(block)
			base := data.MaxHitPoints

			first, err := s.useOn(data, s.toughUse(data, "tonic-a"), "tough-a", 1)
			s.Require().NoError(err)
			sheet := dirty(first, activationFighterID)
			s.Require().NotNil(sheet)
			second, err := s.useOn(sheet, s.toughUse(sheet, "tonic-b"), "tough-b", 2)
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
	data, _ := s.toughHolder(block)
	second := s.toughUse(data, "tonic-b")
	first, err := s.useOn(data, s.toughUse(data, "tonic-a"), "tough-a", 1)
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

// TestAThingGivingAWorldStatusItsUserHoldsAsksInTheWorld: two tonics whose
// grants name Toughened on the world's list, by id; the fighter drinks
// one. A second tonic described before she held it is asked by the door
// in the call's game, the world's: "refused" refuses before paying, in
// the status's words, and "stacks" gives it again. Described after, the
// sheet asks in its own game: "stacks" describes and gives, and "refused"
// is refused at the describing.
func (s *EffectGiveRoundsTestSuite) TestAThingGivingAWorldStatusItsUserHoldsAsksInTheWorld() {
	for _, again := range []string{"refused", "stacks"} {
		s.Run(again, func() {
			game, err := status.RulebookGame().WithWorld(map[string]json.RawMessage{worldToughened: json.RawMessage(toughenedBlock(again))})
			s.Require().NoError(err)
			s.scenes.game, s.fixtures.game = game, game
			tonic := func(itemID string) magicitems.Data {
				given, err := features.GiveStatus(&features.GiveStatusInput{ID: worldToughened, Statuses: game, Action: features.HealActionBonus})
				s.Require().NoError(err)
				return s.fixtures.ownedThing(itemID, magicitems.Description{
					Ref: core.Ref{Module: "site", Type: "items", ID: core.ID(itemID)}, Name: "World tonic",
					Pools:  map[string]magicitems.Pool{"charges": {Maximum: 1}},
					Grants: map[string]magicitems.Grant{bullsGrant: {Ability: given.Ability, Parameters: given.Parameters, Pool: "charges", Uses: 1}},
				})
			}
			data := s.fixtures.holder(tonic("tonic-a"), tonic("tonic-b"), tonic("tonic-c"))
			before := s.toughUse(data, "tonic-b")
			first, err := s.useOn(data, s.toughUse(data, "tonic-a"), "tough-a", 1)
			s.Require().NoError(err)
			sheet := dirty(first, activationFighterID)
			s.Require().NotNil(sheet)
			s.Contains(links(statusesOf(first, activationFighterID)), worldToughened)

			second, err := s.useOn(sheet, before, "tough-b", 2)
			if again == "refused" {
				s.Require().ErrorIs(err, ErrActivationRefused, "the door asks in the world's game")
				s.ErrorContains(err, "already holding Toughened")
				s.Nil(second)
				left, listed := chargesLeft(sheet, "tonic-b")
				s.Require().True(listed)
				s.Equal(1, left, "nothing was paid")

				loaded, err := character.Load(s.ctx, sheet)
				s.Require().NoError(err)
				loaded.ReadStatusesIn(game)
				_, err = loaded.GrantedAbility(&character.GrantedAbilityInput{ItemID: "tonic-c", Grant: bullsGrant})
				s.Require().Error(err, "the sheet asks in its own game")
				s.ErrorContains(err, "already holding Toughened")
				return
			}
			s.Require().NoError(err, "a second giving that is a giving is not refused")
			after := dirty(second, activationFighterID)
			s.Require().NotNil(after)
			s.Len(statusesOf(second, activationFighterID), 2)
			third, err := s.useOn(after, s.toughUse(after, "tonic-c"), "tough-c", 3)
			s.Require().NoError(err, "described after she holds it, in the sheet's game")
			s.Len(statusesOf(third, activationFighterID), 3)
		})
	}
}
