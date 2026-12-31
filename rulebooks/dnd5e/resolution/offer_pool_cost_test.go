// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

	coreCombat "github.com/KirkDiggler/rpg-toolkit/core/combat"
	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/backgrounds"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character/choices"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/languages"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster/monsters"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/races"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resources"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/skills"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// OfferPoolCostSuite is an offer whose cost names a pool on the payer
// ([status.PoolCost], rpg-project#2002): the pool part goes into the
// stated price's [combat.SpendProfile.Pools] beside the turn part, so it
// is checked and paid from the payer's sheet in one payment, at the door.
// Every cleric here is a level 1 human cleric finalized through the draft
// (Wisdom 15, 16 with the human's +1: three uses), nothing seeded.
type OfferPoolCostSuite struct {
	suite.Suite
	ctx context.Context
}

func TestOfferPoolCostSuite(t *testing.T) { suite.Run(t, new(OfferPoolCostSuite)) }

func (s *OfferPoolCostSuite) SetupTest() { s.ctx = context.Background() }

// cleric is the hero as a drafted cleric of domain sub, in a turn with its
// reaction, its domain's pool full.
func (s *OfferPoolCostSuite) cleric(sub classes.Subclass) *character.Data {
	draft, err := character.NewDraft(&character.DraftConfig{ID: "pool-cost-draft", PlayerID: "player"})
	s.Require().NoError(err)
	s.Require().NoError(draft.SetName(&character.SetNameInput{Name: "Mercy"}))
	s.Require().NoError(draft.SetRace(&character.SetRaceInput{
		RaceID: races.Human, Choices: character.RaceChoices{Languages: []languages.Language{languages.Dwarvish}},
	}))
	s.Require().NoError(draft.SetClass(&character.SetClassInput{
		ClassID: classes.Cleric, SubclassID: sub,
		Choices: character.ClassChoices{
			Skills:   []skills.Skill{skills.Insight, skills.History},
			Cantrips: []spells.Spell{spells.SacredFlame, spells.Guidance, spells.Resistance},
			Spells:   []spells.Spell{spells.Bane, spells.Command, spells.HealingWord, spells.Sanctuary},
			Equipment: []character.EquipmentChoiceSelection{
				{ChoiceID: choices.ClericWeapons, OptionID: choices.ClericWeaponMace},
				// Scale mail: the Light domain gives no heavy armour, so creation
				// offers chain mail to it unavailable (rpg-project#2077); every
				// cleric wears medium.
				{ChoiceID: choices.ClericArmor, OptionID: choices.ClericArmorScale},
				{ChoiceID: choices.ClericSecondaryWeapon, OptionID: choices.ClericSecondaryShortbow},
				{ChoiceID: choices.ClericPack, OptionID: choices.ClericPackExplorer},
				{ChoiceID: choices.ClericHolySymbol, OptionID: choices.ClericHolyAmulet},
			},
		},
	}))
	s.Require().NoError(draft.SetBackground(&character.SetBackgroundInput{BackgroundID: backgrounds.Hermit}))
	s.Require().NoError(draft.SetAbilityScores(&character.SetAbilityScoresInput{
		Scores: shared.AbilityScores{
			abilities.STR: 14, abilities.DEX: 10, abilities.CON: 13,
			abilities.INT: 8, abilities.WIS: 15, abilities.CHA: 12,
		}, Method: "standard-array",
	}))
	ch, err := draft.ToCharacter(s.ctx, heroID, events.NewEventBus())
	s.Require().NoError(err)
	data, err := ch.ToData()
	s.Require().NoError(err)
	data.ActionEconomy = &character.ActionEconomyData{TurnNumber: 1, ReactionsRemaining: 1}
	s.Require().Equal(3, data.Resources[poolOfDomain[sub]].Current, "precondition: the domain's pool is full at three")
	return data
}

// poolOfDomain is the pool each reaction domain's row brings.
var poolOfDomain = map[classes.Subclass]coreResources.ResourceKey{
	classes.LightDomain:   resources.WardingFlare,
	classes.TempestDomain: resources.WrathOfTheStorm,
}

// price is one reaction and one of key from payer's sheet.
func price(payer string, key coreResources.ResourceKey) *Cost {
	return &Cost{PayerID: payer, Profile: &combat.SpendProfile{
		Slots: map[coreCombat.ActionType]int{coreCombat.ActionReaction: 1},
		Pools: map[coreResources.ResourceKey]int{key: 1},
	}}
}

// strikes runs machine over the wolf and hero in game.
func (s *OfferPoolCostSuite) strikes(game *status.Game, wolf *monster.Data, hero *character.Data, machine Machine) *Output {
	out, err := resolveOn(s.ctx, &Input{Game: game,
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

// wolfStrikes is the wolf's bite at hero, rolled by roller, under the
// rulebook's statuses.
func (s *OfferPoolCostSuite) wolfStrikes(hero *character.Data, roller dice.Roller) *Output {
	return s.strikes(rulebookGame(), monsters.NewWolf(wolfID).ToData(), hero, NewStrike(&StrikeInput{
		AttackerID: wolfID, TargetID: heroID, Definition: validMeleeDefinition(), Roller: roller,
	}))
}

// resume answers out's pause with a and runs it over hero.
func (s *OfferPoolCostSuite) resume(pause Pause, a Answer, roller dice.Roller, hero *character.Data) *Output {
	m, err := Resume(&ResumeInput{Pause: pause, Answer: a, Roller: roller})
	s.Require().NoError(err)
	return s.strikes(rulebookGame(), monsters.NewWolf(wolfID).ToData(), hero, m)
}

// sheetOf is what out wrote back of id, or nil.
func sheetOf(out *Output, id string) *character.Data {
	for _, sheet := range out.DirtyCharacters {
		if sheet.ID == id {
			return sheet
		}
	}
	return nil
}

// flareRoller is a bite scripted to hit on 15 and miss on the low die of
// a disadvantage pair.
func flareRoller() *actionRoller {
	return &actionRoller{singles: []int{15}, pairs: [][]int{{15, 2}}, damage: [][]int{{3}}}
}

// A Light cleric with a use and a reaction, attacked by a creature it can
// see, is asked; the stated price is a reaction and one warding_flare in
// Profile.Pools; nothing is spent at the pause; a yes spends both at the
// door, and the attack rolls at disadvantage.
func (s *OfferPoolCostSuite) TestALightClericIsAskedAndAYesPaysTheReactionAndAUseAtTheDoor() {
	hero := s.cleric(classes.LightDomain)
	roller := flareRoller()
	out := s.wolfStrikes(hero, roller)
	s.Require().NotNil(out.Posed, "the cleric is asked")
	s.Equal(PauseBeforeRoll, out.Posed.Kind)
	s.Equal(heroID, out.Posed.Ask.Audience)
	s.Equal(price(heroID, resources.WardingFlare), out.Posed.Cost, "a reaction and one warding_flare, from the sheet")
	if paused := sheetOf(out, heroID); paused != nil {
		s.Equal(3, paused.Resources[resources.WardingFlare].Current, "nothing is spent at the pause")
		s.Equal(1, paused.ActionEconomy.ReactionsRemaining, "nothing is spent at the pause")
	}

	resumed := s.resume(*out.Posed, Take(""), roller, hero)
	s.Require().Nil(resumed.Posed)
	paid := sheetOf(resumed, heroID)
	s.Require().NotNil(paid, "the cleric's sheet was charged")
	s.Equal(2, paid.Resources[resources.WardingFlare].Current, "one use, from the sheet")
	s.Equal(0, paid.ActionEconomy.ReactionsRemaining, "the reaction")
	for _, st := range paid.Statuses {
		if st.ID == "warding_flare" {
			s.Empty(st.Have, "the status holds no count")
		}
	}
	struck := resumed.Outcome.(StrikeOutcome)
	s.Equal(2, struck.Roll, "the low die of the pair")
	s.False(struck.Hit)
	keep := struck.Calculation.Components[0].Dice.Keep
	s.Require().NotNil(keep, "the attack rolled two dice")
	s.Len(keep.Imposed, 1, "disadvantage, imposed")
}

// A cleric at 0 uses is not asked, and nothing is spent; nor is one whose
// reaction is already spent.
func (s *OfferPoolCostSuite) TestAClericWhoCannotPayIsNotAsked() {
	for name, spend := range map[string]func(*character.Data){
		"no use left": func(d *character.Data) {
			d.Resources[resources.WardingFlare] = character.RecoverableResourceData{Current: 0, Maximum: 3}
		},
		"no reaction left": func(d *character.Data) { d.ActionEconomy.ReactionsRemaining = 0 },
	} {
		s.Run(name, func() {
			hero := s.cleric(classes.LightDomain)
			spend(hero)
			uses, reactions := hero.Resources[resources.WardingFlare].Current, hero.ActionEconomy.ReactionsRemaining
			roller := flareRoller()
			out := s.wolfStrikes(hero, roller)
			s.Nil(out.Posed, "not asked")
			s.Empty(out.Passed, "not passed over either: there was nothing to ask")
			struck := out.Outcome.(StrikeOutcome)
			s.Equal(15, struck.Roll, "the attack rolled its one die")
			if sheet := sheetOf(out, heroID); sheet != nil {
				s.Equal(uses, sheet.Resources[resources.WardingFlare].Current, "no use spent")
				s.Equal(reactions, sheet.ActionEconomy.ReactionsRemaining, "no reaction spent")
			}
		})
	}
}

// A decline spends nothing: neither the reaction nor the use.
func (s *OfferPoolCostSuite) TestADeclineSpendsNothing() {
	hero := s.cleric(classes.LightDomain)
	roller := flareRoller()
	out := s.wolfStrikes(hero, roller)
	s.Require().NotNil(out.Posed)

	resumed := s.resume(*out.Posed, Decline(), roller, hero)
	s.Require().Nil(resumed.Posed)
	struck := resumed.Outcome.(StrikeOutcome)
	s.Equal(15, struck.Roll, "the attack rolled its one die")
	if sheet := sheetOf(resumed, heroID); sheet != nil {
		s.Equal(3, sheet.Resources[resources.WardingFlare].Current, "no use spent")
		s.Equal(1, sheet.ActionEconomy.ReactionsRemaining, "no reaction spent")
	}
}

// A Tempest cleric hit by the wolf is asked once with two choices at one
// price; a yes to one spends one use and the reaction, and the other
// choice is not asked again.
func (s *OfferPoolCostSuite) TestATempestClericIsAskedOnceWithTwoChoicesAndOneYesSpendsOneUse() {
	hero := s.cleric(classes.TempestDomain)
	out := s.wolfStrikes(hero, &actionRoller{singles: []int{15}, damage: [][]int{{3}}})
	s.Require().NotNil(out.Posed, "the cleric is asked")
	s.Equal(PausePostHit, out.Posed.Kind)
	s.Len(out.Posed.Ask.Offer.Choices, 2, "lightning or thunder, one question")
	s.Equal(price(heroID, resources.WrathOfTheStorm), out.Posed.Cost, "a reaction and one wrath_of_the_storm, once")

	stung := sheetOf(out, heroID)
	s.Require().NotNil(stung, "the bite's damage is on the sheet")
	resumed := s.resume(*out.Posed, Take(stormThunder), &actionRoller{damage: [][]int{{5, 5}, {3}}, singles: []int{20}}, stung)
	s.Nil(resumed.Posed, "the other choice is not asked again")
	paid := sheetOf(resumed, heroID)
	s.Require().NotNil(paid)
	s.Equal(2, paid.Resources[resources.WrathOfTheStorm].Current, "one use, of three")
	s.Equal(0, paid.ActionEconomy.ReactionsRemaining, "the reaction")
	s.NotEmpty(resumed.Outcome.(StrikeOutcome).StatusDamage, "the storm struck back")
}

// A pause saved as JSON and read back charges the price it froze, the
// pool included; the same pause with the pool edited off its price is
// refused.
func (s *OfferPoolCostSuite) TestASavedPauseChargesTheFrozenPricePoolIncluded() {
	hero := s.cleric(classes.LightDomain)
	roller := flareRoller()
	out := s.wolfStrikes(hero, roller)
	s.Require().NotNil(out.Posed)
	saved, err := json.Marshal(out.Posed)
	s.Require().NoError(err)
	var restored Pause
	s.Require().NoError(json.Unmarshal(saved, &restored))
	s.Equal(price(heroID, resources.WardingFlare), restored.Cost, "the pool part survives the save")

	edited := restored
	edited.Cost = reactionCost(heroID)
	_, err = Resume(&ResumeInput{Pause: edited, Answer: Take(""), Roller: roller})
	s.ErrorIs(err, ErrBadFrozen, "a price with the pool edited off is not the frozen one")

	resumed := s.resume(restored, Take(""), roller, hero)
	paid := sheetOf(resumed, heroID)
	s.Require().NotNil(paid)
	s.Equal(2, paid.Resources[resources.WardingFlare].Current, "one use, from the sheet")
	s.Equal(0, paid.ActionEconomy.ReactionsRemaining)
}

// After the use is spent, this module's long rest fills the sheet's pool.
func (s *OfferPoolCostSuite) TestALongRestFillsTheSpentPool() {
	hero := s.cleric(classes.LightDomain)
	roller := flareRoller()
	out := s.wolfStrikes(hero, roller)
	s.Require().NotNil(out.Posed)
	paid := sheetOf(s.resume(*out.Posed, Take(""), roller, hero), heroID)
	s.Require().NotNil(paid)
	s.Require().Equal(2, paid.Resources[resources.WardingFlare].Current, "precondition: one use spent")

	rested, err := LongRest(s.ctx, &LongRestInput{Game: rulebookGame(), Character: paid})
	s.Require().NoError(err)
	s.Equal(3, rested.Character.Resources[resources.WardingFlare].Current, "the long rest fills it")
}

// A monster holding warding_flare, with its reaction, is not asked: it has
// no warding_flare pool, so combat.CanPay refuses the price (a monster's
// PoolLeft answers zero for a pool its kit does not declare).
func (s *OfferPoolCostSuite) TestAMonsterHoldingTheStatusIsNotAsked() {
	wolf := monsters.NewWolf(wolfID)
	s.False(combat.CanPay(wolf, price(wolfID, resources.WardingFlare).Profile), "a wolf cannot pay a warding_flare")
	s.True(combat.CanPay(wolf, reactionCost(wolfID).Profile), "precondition: the wolf has its reaction")

	data := wolf.ToData()
	data.Statuses = append(data.Statuses, status.Data{ID: "warding_flare"})
	machine, err := NewAction(&ActionInput{Definition: validMeleeDefinition(), AttackerID: heroID, TargetID: wolfID,
		Roller: &actionRoller{singles: []int{15}, pairs: [][]int{{15, 2}}, damage: [][]int{{3}}}})
	s.Require().NoError(err)
	hero := actionHero()
	out := s.strikes(rulebookGame(), data, hero, machine)
	s.Nil(out.Posed, "the wolf is not asked")
	s.Empty(out.Passed, "nor passed over")
	s.Equal(15, out.Outcome.(StrikeOutcome).Roll, "the hero's swing rolled its one die")
}

// pricedTwice is a status shape whose two offers on one attack share an
// audience and a turn part and differ in the pool they name.
const pricedTwice = `{"priced_twice": {"again": "replace", "effects": [
  {"on": ["attack_proceeds"], "do": [
    {"kind": "offer", "to": "holder", "for": "flare", "costs": {"turn": {"reaction": 1}, "pool": {"warding_flare": 1}}},
    {"kind": "offer", "to": "holder", "for": "storm", "costs": {"turn": {"reaction": 1}, "pool": {"wrath_of_the_storm": 1}}}]}]}}`

// Two offers of one status at the same turn part and different pools are
// not one question: the first is asked alone, at its own pool, and once it
// is declined the second is asked alone, at its own.
func (s *OfferPoolCostSuite) TestOffersAtDifferentPoolsAreNotOneQuestion() {
	world := map[string]json.RawMessage{}
	s.Require().NoError(json.Unmarshal([]byte(pricedTwice), &world))
	game, err := shapesGame(world, nil)
	s.Require().NoError(err)
	hero := actionHero()
	hero.ActionEconomy = &character.ActionEconomyData{TurnNumber: 1, ReactionsRemaining: 1}
	hero.Resources = map[coreResources.ResourceKey]character.RecoverableResourceData{
		resources.WardingFlare:    {Current: 1, Maximum: 1},
		resources.WrathOfTheStorm: {Current: 1, Maximum: 1},
	}
	hero.Statuses = []status.Data{{ID: "priced_twice"}}
	out := s.strikes(game, monsters.NewWolf(wolfID).ToData(), hero, NewStrike(&StrikeInput{
		AttackerID: wolfID, TargetID: heroID, Definition: validMeleeDefinition(), Roller: flareRoller(),
	}))
	s.Require().NotNil(out.Posed, "the hero is asked")
	s.Empty(out.Posed.Ask.Offer.Choices, "asked alone, not as one of two choices")
	s.Equal(price(heroID, resources.WardingFlare), out.Posed.Cost, "at the first offer's own pool")

	m, err := Resume(&ResumeInput{Pause: *out.Posed, Answer: Decline(), Roller: flareRoller()})
	s.Require().NoError(err)
	second := s.strikes(game, monsters.NewWolf(wolfID).ToData(), hero, m)
	s.Require().NotNil(second.Posed, "the second offer is asked")
	s.Empty(second.Posed.Ask.Offer.Choices, "asked alone too")
	s.Equal(price(heroID, resources.WrathOfTheStorm), second.Posed.Cost, "at the second offer's own pool")
}

// poolOnly is a status shape whose offer costs only one warding_flare on
// the payer's sheet, nothing of the turn.
const poolOnly = `{"pool_only": {"again": "replace", "effects": [
  {"on": ["attack_proceeds"], "do": [
    {"kind": "offer", "to": "holder", "for": "spend", "costs": {"pool": {"warding_flare": 1}}}]}]}}`

// An offer that costs only a pool is priced with the pool alone, asked of
// a holder who has a use and not of one who has none, and a yes spends the
// use at the door and no reaction.
func (s *OfferPoolCostSuite) TestAnOfferThatCostsOnlyAPoolIsPricedAndPaid() {
	shapes := map[string]json.RawMessage{}
	s.Require().NoError(json.Unmarshal([]byte(poolOnly), &shapes))
	game, err := shapesGame(shapes, nil)
	s.Require().NoError(err)
	holder := func(uses int) *character.Data {
		hero := actionHero()
		hero.ActionEconomy = &character.ActionEconomyData{TurnNumber: 1, ReactionsRemaining: 1}
		hero.Resources = map[coreResources.ResourceKey]character.RecoverableResourceData{
			resources.WardingFlare: {Current: uses, Maximum: 1},
		}
		hero.Statuses = []status.Data{{ID: "pool_only"}}
		return hero
	}
	bite := func(roller dice.Roller) Machine {
		return NewStrike(&StrikeInput{AttackerID: wolfID, TargetID: heroID, Definition: validMeleeDefinition(), Roller: roller})
	}

	none := s.strikes(game, monsters.NewWolf(wolfID).ToData(), holder(0), bite(flareRoller()))
	s.Nil(none.Posed, "no use, not asked")

	roller := flareRoller()
	out := s.strikes(game, monsters.NewWolf(wolfID).ToData(), holder(1), bite(roller))
	s.Require().NotNil(out.Posed, "a use, asked")
	s.Equal(&Cost{PayerID: heroID, Profile: &combat.SpendProfile{
		Pools: map[coreResources.ResourceKey]int{resources.WardingFlare: 1},
	}}, out.Posed.Cost, "the pool alone")

	m, err := Resume(&ResumeInput{Pause: *out.Posed, Answer: Take(""), Roller: roller})
	s.Require().NoError(err)
	paid := sheetOf(s.strikes(game, monsters.NewWolf(wolfID).ToData(), holder(1), m), heroID)
	s.Require().NotNil(paid)
	s.Equal(0, paid.Resources[resources.WardingFlare].Current, "the use")
	s.Equal(1, paid.ActionEconomy.ReactionsRemaining, "no reaction")
}

// The same Light cleric through the host's door: a chooser on the strike
// answers at once, so nothing pauses. A yes pays one warding_flare and the
// reaction at that door; a no pays neither.
func (s *OfferPoolCostSuite) TestAChooserAtTheHostsDoorPaysThePoolAndTheReaction() {
	for name, tc := range map[string]struct {
		chooser   StatusChooser
		uses      int
		reactions int
		roll      int
	}{
		"taken":    {takeEveryOffer{}, 2, 0, 2},
		"declined": {decliningChooser{}, 3, 1, 15},
	} {
		s.Run(name, func() {
			out := s.strikes(rulebookGame(), monsters.NewWolf(wolfID).ToData(), s.cleric(classes.LightDomain), NewStrike(&StrikeInput{
				AttackerID: wolfID, TargetID: heroID, Definition: validMeleeDefinition(), Roller: flareRoller(), Chooser: tc.chooser,
			}))
			s.Nil(out.Posed, "the chooser answered at once")
			s.Equal(tc.roll, out.Outcome.(StrikeOutcome).Roll)
			sheet := sheetOf(out, heroID)
			s.Require().NotNil(sheet, "the cleric's sheet is written back")
			s.Equal(tc.uses, sheet.Resources[resources.WardingFlare].Current, "warding_flare")
			s.Equal(tc.reactions, sheet.ActionEconomy.ReactionsRemaining, "the reaction")
		})
	}
}
