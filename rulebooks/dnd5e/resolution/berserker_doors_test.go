// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"fmt"
	"reflect"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/backgrounds"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/capacity"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character/choices"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/languages"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster/monsters"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/races"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resources"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/skills"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/weapons"
)

// berserker_doors_test.go: the Berserker's whole rule through the doors a
// game uses, with the rulebook's own Frenzy and frenzied (rpg-project#2016).
// The barbarian is created new and advanced to level 3 as a Berserker by a
// player's methods; every step is a real door: Resolve with her sheet's own
// description and the cost door, a boundary, a strike, a rest, a departure.
// Nothing here names frenzy in resolution: the rule is the rulebook's data.

// frenzyLink is the link the caller names for a Frenzy press.
const frenzyLink = "frenzy-1"

// BerserkerDoorsTestSuite drives a level-3 Berserker through resolution's
// doors on the rulebook game.
type BerserkerDoorsTestSuite struct {
	suite.Suite

	ctx    context.Context
	scenes *CourierTestSuite
}

func TestBerserkerDoorsSuite(t *testing.T) {
	suite.Run(t, new(BerserkerDoorsTestSuite))
}

func (s *BerserkerDoorsTestSuite) SetupTest() {
	s.ctx = context.Background()
	s.scenes = &CourierTestSuite{}
	s.scenes.SetT(s.T())
	s.scenes.SetupTest()
	s.scenes.game = rulebookGame()
}

// berserker is a barbarian created new (a draft takes level 1) and
// advanced by Advance to 2 and then to 3, choosing the Berserker, saved
// and loaded as the hero, mainHand in her main hand, in her first turn
// of a fight. Her kit is a greataxe, a shortbow and four javelins.
func (s *BerserkerDoorsTestSuite) berserker(mainHand string) *character.Data {
	draft, err := character.NewDraft(&character.DraftConfig{ID: "berserker-draft", PlayerID: "player-1"})
	s.Require().NoError(err)
	s.Require().NoError(draft.SetName(&character.SetNameInput{Name: "Brakka"}))
	s.Require().NoError(draft.SetRace(&character.SetRaceInput{
		RaceID: races.Human, Choices: character.RaceChoices{Languages: []languages.Language{languages.Dwarvish}},
	}))
	reqs := choices.GetClassRequirements(classes.Barbarian)
	s.Require().NotNil(reqs)
	answer := character.ClassChoices{
		Skills: append([]skills.Skill(nil), reqs.Skills.Options[:reqs.Skills.Count]...),
		Equipment: []character.EquipmentChoiceSelection{
			{ChoiceID: choices.BarbarianWeaponsPrimary, OptionID: choices.BarbarianWeaponGreataxe},
			{
				ChoiceID: choices.BarbarianWeaponsSecondary, OptionID: choices.BarbarianSecondarySimple,
				CategorySelections: []shared.EquipmentID{weapons.Shortbow},
			},
			{ChoiceID: choices.BarbarianPack, OptionID: choices.BarbarianPackExplorer},
		},
	}
	s.Require().NoError(draft.SetClass(&character.SetClassInput{ClassID: classes.Barbarian, Choices: answer}))
	s.Require().NoError(draft.SetBackground(&character.SetBackgroundInput{BackgroundID: backgrounds.Hermit}))
	s.Require().NoError(draft.SetAbilityScores(&character.SetAbilityScoresInput{
		Scores: shared.AbilityScores{
			abilities.STR: 15, abilities.DEX: 13, abilities.CON: 14,
			abilities.INT: 8, abilities.WIS: 12, abilities.CHA: 10,
		},
		Method: "standard-array",
	}))
	char, err := draft.ToCharacter(s.ctx, heroID, events.NewEventBus())
	s.Require().NoError(err)
	char = s.advance(char, 2, nil)
	char = s.advance(char, 3, []choices.ChoiceData{barbarianPath(classes.Berserker)})
	s.Require().NoError(char.EquipItem(character.SlotMainHand, mainHand))
	data, err := char.ToData()
	s.Require().NoError(err)
	data.ActionEconomy = &character.ActionEconomyData{
		TurnNumber: 1, ActionsRemaining: 1, BonusActionsRemaining: 1, ReactionsRemaining: 1, MovementRemaining: 30,
	}
	return data
}

// advance is char saved with the experience level needs, loaded, and
// advanced to it by Advance with picks.
func (s *BerserkerDoorsTestSuite) advance(char *character.Character, level int, picks []choices.ChoiceData) *character.Character {
	data, err := char.ToData()
	s.Require().NoError(err)
	data.Experience = character.ExperienceThresholdForLevel(level)
	loaded, err := character.LoadFromData(s.ctx, data, events.NewEventBus())
	s.Require().NoError(err)
	_, err = loaded.Advance(s.ctx, &character.AdvanceInput{
		ClassID: classes.Barbarian, HitPointMethod: character.HitPointMethodAverage, Choices: picks,
	})
	s.Require().NoError(err)
	s.Require().Equal(level, loaded.GetLevel())
	return loaded
}

// barbarianPath is the level-3 choice naming sub as the barbarian's Primal
// Path.
func barbarianPath(sub classes.Subclass) choices.ChoiceData {
	return choices.ChoiceData{
		Category: shared.ChoiceSubclass, Source: shared.SourceClass,
		ChoiceID:          choices.ChoiceID(classes.GetData(classes.Barbarian).SubclassChoiceID),
		SubclassSelection: &sub,
	}
}

// described is the hero's own sheet's description of ability.
func (s *BerserkerDoorsTestSuite) described(hero *character.Data, ability *core.Ref) *combatActions.Definition {
	sheet, err := character.Load(s.ctx, hero)
	s.Require().NoError(err)
	d, ok, err := sheet.AbilityDefinition(*ability)
	s.Require().NoError(err)
	s.Require().True(ok, "the Berserker's sheet describes %s", ability)
	return d
}

// cast is the hero holding what she holds, the ally and the cleric.
func (s *BerserkerDoorsTestSuite) cast(hero *character.Data) []Participant {
	return []Participant{{Character: hero}, s.scenes.member(allyID), s.scenes.member(courierClericID)}
}

// resolve resolves machine over cast with cost, on the rulebook game.
func (s *BerserkerDoorsTestSuite) resolve(machine Machine, roller dice.Roller, cost *Cost, cast ...Participant) (*Output, error) {
	return Resolve(s.ctx, &Input{
		World: s.scenes.world(), Participants: cast, Machine: machine, Game: s.scenes.game, Cost: cost,
		Capabilities: encounter.Capabilities{
			Initiative: orderAsGiven{}, Driver: passDriver{}, Participation: everyoneParticipates{},
			Sight: everyoneSeesTheWholeMap{}, Equipment: noHandsAreObserved{}, HeldStatuses: noHandsAreObserved{},
			Sheets: noSheetsAsked{}, Roller: roller, Actors: Actors,
		},
	})
}

// use is the hero using ability (her sheet's description: Rage or
// Frenzy) under link, paying its price at the cost door in turn.
func (s *BerserkerDoorsTestSuite) use(hero *character.Data, ability *core.Ref, link string, turn int) (*Output, error) {
	d := s.described(hero, ability)
	machine, err := NewAction(&ActionInput{Definition: *d, AttackerID: heroID, StatusApplicationID: link})
	s.Require().NoError(err)
	return s.resolve(machine, dice.NewRoller(),
		&Cost{PayerID: heroID, Profile: d.Cost, Turn: &Turn{Number: turn, Speed: 30}}, s.cast(hero)...)
}

// after is the hero as out wrote her back, or hero when out did not.
func after(out *Output, hero *character.Data) *character.Data {
	if sheet := sheetOf(out, heroID); sheet != nil {
		return sheet
	}
	return hero
}

// frenzied is a fresh Berserker, the greataxe in hand, who has pressed
// Frenzy under frenzyLink in her first turn: holding frenzied and its
// raging.
func (s *BerserkerDoorsTestSuite) frenzied() *character.Data {
	hero := s.berserker(string(weapons.Greataxe))
	out, err := s.use(hero, refs.Features.Frenzy(), frenzyLink, 1)
	s.Require().NoError(err)
	return after(out, hero)
}

// cross is one boundary of crossed and lapses over the hero, the ally and
// the cleric.
func (s *BerserkerDoorsTestSuite) cross(hero *character.Data, in *BoundaryInput) *Output {
	machine, err := NewBoundary(in)
	s.Require().NoError(err)
	out, err := s.resolve(machine, dice.NewRoller(), nil, s.cast(hero)...)
	s.Require().NoError(err)
	return out
}

// turnStart is the hero's turn starting in round, the host seeding her
// turn's economy for it (CombatTurns), as a fight's turn start is crossed.
func (s *BerserkerDoorsTestSuite) turnStart(hero *character.Data, round int) *Output {
	return s.cross(hero, &BoundaryInput{
		Crossed:     []encounter.Boundary{{Kind: encounter.TurnStarted, Subject: heroID, Round: round}},
		CombatTurns: map[string]int{heroID: round},
	})
}

// banked is how many bonus melee attacks hero's turn has banked.
func banked(hero *character.Data) int {
	if hero.ActionEconomy == nil {
		return 0
	}
	return hero.ActionEconomy.Granted[character.GrantedActionKey(capacity.BonusMeleeAttack)]
}

// bonusStrike is the hero's bonus melee attack at the ally beside her:
// priced by her sheet (CostOfBonusMeleeAttack), compiled by it
// (AssembleBonusMeleeAttack), and paid at the cost door in turn, rolling
// faces. The price's own refusal comes back as its error.
func (s *BerserkerDoorsTestSuite) bonusStrike(hero *character.Data, turn int, faces ...int) (*Output, error) {
	sheet, err := character.Load(s.ctx, hero)
	s.Require().NoError(err)
	price, err := character.CostOfBonusMeleeAttack(sheet)
	if err != nil {
		return nil, err
	}
	d, err := character.AssembleBonusMeleeAttack(sheet, &character.AssembleBonusMeleeAttackInput{Cost: price})
	s.Require().NoError(err)
	roller := &facesRoller{faces: faces}
	machine := NewStrike(&StrikeInput{AttackerID: heroID, TargetID: allyID, Definition: d, Chooser: takeEveryOffer{}, Roller: roller})
	return s.resolve(machine, roller, &Cost{PayerID: heroID, Profile: price, Turn: &Turn{Number: turn, Speed: 30}}, s.cast(hero)...)
}

// tellings is every status given that v tells, wherever in v it is told,
// as "holder status link from": the giving's cause is its From. Mirrors
// the told-once witness passes over are passed over here too, so a giving
// told twice reads twice.
func tellings(v any) []string {
	var got []string
	var walk func(reflect.Value)
	seen := map[uintptr]bool{}
	walk = func(v reflect.Value) {
		switch v.Kind() {
		case reflect.Pointer:
			if v.IsNil() || seen[v.Pointer()] {
				return
			}
			seen[v.Pointer()] = true
			walk(v.Elem())
		case reflect.Interface:
			if !v.IsNil() {
				walk(v.Elem())
			}
		case reflect.Slice, reflect.Array:
			for i := 0; i < v.Len(); i++ {
				walk(v.Index(i))
			}
		case reflect.Struct:
			switch e := v.Interface().(type) {
			case ImposedEffect:
				if e.Kind == ImposedStatusGiven {
					got = append(got, fmt.Sprintf("%s %s %s %s", e.Address.Holder, e.Address.Status, e.Address.Link, e.From.ID))
				}
				return
			case ActivationEffect:
				if e.Kind == EffectStatusGiven {
					got = append(got, fmt.Sprintf("%s %s %s %s", e.Address.Holder, e.Address.Status, e.Address.Link, e.From.ID))
				}
				return
			}
			for i := 0; i < v.NumField(); i++ {
				name := v.Type().Field(i).Name
				if !v.Type().Field(i).IsExported() || skipField[name] || name == knownMirror[v.Type()] {
					continue
				}
				walk(v.Field(i))
			}
		}
	}
	walk(reflect.ValueOf(v))
	return got
}

// endings is every status ending v tells, as "holder status reason".
func endings(v any) []string {
	return endedRows(v, func(e encounter.ActivationResult) string {
		return fmt.Sprintf("%s %s %s", e.Address.MemberID, e.Name, e.Reason)
	})
}

// endingWords is every member's status ending told anywhere in v, as
// "member Title: words", the words a player reads ([status.Game.EndedWords]).
func endingWords(v any) []string {
	return endedRows(v, func(e encounter.ActivationResult) string {
		return fmt.Sprintf("%s %s: %s", e.Address.MemberID, e.Name, e.Description)
	})
}

// endedRows is every member's status ending told anywhere in v, each as row
// writes it.
func endedRows(v any, row func(encounter.ActivationResult) string) []string {
	var got []string
	var walk func(reflect.Value)
	walk = func(v reflect.Value) {
		switch v.Kind() {
		case reflect.Pointer, reflect.Interface:
			if !v.IsNil() {
				walk(v.Elem())
			}
		case reflect.Slice, reflect.Array:
			for i := 0; i < v.Len(); i++ {
				walk(v.Index(i))
			}
		case reflect.Struct:
			if e, ok := v.Interface().(encounter.ActivationResult); ok {
				if e.Kind == encounter.ResultStatusEnded && e.Address != nil {
					got = append(got, row(e))
				}
				return
			}
			for i := 0; i < v.NumField(); i++ {
				if v.Type().Field(i).IsExported() && !skipField[v.Type().Field(i).Name] {
					walk(v.Field(i))
				}
			}
		}
	}
	walk(reflect.ValueOf(v))
	return got
}

// exhaustionFromFrenzied is the one telling of one level of exhaustion
// whose cause is frenzied.
var exhaustionFromFrenzied = []string{heroID + " exhaustion  dnd5e:statuses:frenzied"}

// --- The press ---

// Door: Resolve with her sheet's own description, paid at the cost door.
// One press gives frenzied and raging under the ONE link the caller names,
// spends one rage charge and the bonus action once, and tells each giving
// once with its cause: frenzied from Frenzy, raging from frenzied.
func (s *BerserkerDoorsTestSuite) TestThePressGivesFrenziedAndRagingUnderOneLink() {
	hero := s.berserker(string(weapons.Greataxe))
	s.Require().Equal(3, hero.Resources[resources.RageCharges].Current)

	out, err := s.use(hero, refs.Features.Frenzy(), frenzyLink, 1)

	s.Require().NoError(err)
	frenzied, ok := status.Find(statusesOf(out, heroID), "frenzied")
	s.Require().True(ok, "she is frenzied")
	raging, ok := status.Find(statusesOf(out, heroID), "raging")
	s.Require().True(ok, "and raging")
	s.Equal(frenzyLink, frenzied.Link)
	s.Equal(frenzyLink, raging.Link, "under the one link")
	sheet := dirty(out, heroID)
	s.Equal(2, sheet.Resources[resources.RageCharges].Current, "one charge is spent")
	s.Equal(0, sheet.ActionEconomy.BonusActionsRemaining, "and the bonus action")
	s.ElementsMatch([]string{
		heroID + " frenzied " + frenzyLink + " dnd5e:features:frenzy",
		heroID + " raging " + frenzyLink + " dnd5e:statuses:frenzied",
	}, tellings(out), "each told once, with its cause")
}

// --- The bonus melee attack ---

// Door: Boundary, then Resolve. Her turn started before she pressed, so
// frenzied was not held to hear it: nothing is banked this turn, and the
// bonus melee attack is refused at the cost door.
func (s *BerserkerDoorsTestSuite) TestNoBonusAttackOnTheTurnOfThePress() {
	hero := after(s.turnStart(s.berserker(string(weapons.Greataxe)), 1), s.berserker(string(weapons.Greataxe)))
	out, err := s.use(hero, refs.Features.Frenzy(), frenzyLink, 1)
	s.Require().NoError(err)
	hero = after(out, hero)

	s.Zero(banked(hero), "the press banks nothing")
	_, err = s.bonusStrike(hero, 1, 15, 6)
	s.Require().ErrorIs(err, ErrCannotPay)
}

// Door: Boundary, each later turn. Every turn start while frenzied banks
// one bonus melee attack: one, never two, since the turn's seed empties
// what the last turn left.
func (s *BerserkerDoorsTestSuite) TestEachLaterTurnBanksOneBonusAttack() {
	hero := s.frenzied()

	hero = after(s.turnStart(hero, 2), hero)
	s.Equal(1, banked(hero), "the next turn banks one")

	hero = after(s.turnStart(hero, 3), hero)
	s.Equal(1, banked(hero), "and the turn after, one again")
}

// Door: the cost door, then the strike. The banked attack is paid as a
// real strike: her sheet prices it (a bonus action and the banked attack)
// and compiles her greataxe, and the strike carries the rage's damage
// bonus, from the raging frenzied gave.
func (s *BerserkerDoorsTestSuite) TestTheBonusAttackIsARealStrikeWithTheRagesDamage() {
	hero := after(s.turnStart(s.frenzied(), 2), s.frenzied())

	out, err := s.bonusStrike(hero, 2, 15, 6)

	s.Require().NoError(err)
	strike, ok := out.Outcome.(StrikeOutcome)
	s.Require().True(ok, "a strike, got %T", out.Outcome)
	s.True(strike.Hit)
	s.Equal(11, strike.Damage, "the greataxe's 6, Strength's 3 and the rage's 2")
	var rage []string
	for _, c := range strike.DamageComponents {
		if c.Roll.Source.Ref.String() == "dnd5e:statuses:raging" {
			rage = append(rage, c.Roll.Source.Origin.ID)
		}
	}
	s.Equal([]string{"dnd5e:statuses:frenzied"}, rage, "the rage's bonus, from frenzied's raging")
	sheet := dirty(out, heroID)
	s.Zero(banked(sheet), "the banked attack is spent")
	s.Equal(0, sheet.ActionEconomy.BonusActionsRemaining, "and the bonus action")
}

// Door: Activation, then the strike. Reckless Attack is open on the bonus
// attack: a reckless melee swing keeps the higher die.
func (s *BerserkerDoorsTestSuite) TestRecklessAttackRidesTheBonusAttack() {
	hero := after(s.turnStart(s.frenzied(), 2), s.frenzied())
	reckless, err := NewActivation(&ActivationInput{
		MemberID: heroID, Ability: refs.Features.RecklessAttack(), Roller: dice.NewRoller(), ApplicationID: "reckless-1",
	})
	s.Require().NoError(err)
	out, err := s.resolve(reckless, dice.NewRoller(), nil, s.cast(hero)...)
	s.Require().NoError(err)
	hero = after(out, hero)
	_, held := status.Find(hero.Statuses, "reckless_attack")
	s.Require().True(held, "she is reckless")

	out, err = s.bonusStrike(hero, 2, 4, 16, 6)

	s.Require().NoError(err)
	strike, ok := out.Outcome.(StrikeOutcome)
	s.Require().True(ok)
	s.Equal(16, strike.Roll, "the higher die")
}

// Door: the price, then the cost door. The bonus attack is refused when
// none is banked (a Berserker who never pressed, in a fresh turn with her
// bonus action), when her main hand is ranged (the sheet will not price
// it), and when this turn's has been spent.
func (s *BerserkerDoorsTestSuite) TestTheBonusAttackIsRefusedWhenItIsNotThere() {
	plain := after(s.turnStart(s.berserker(string(weapons.Greataxe)), 2), s.berserker(string(weapons.Greataxe)))
	s.Require().Equal(1, plain.ActionEconomy.BonusActionsRemaining)
	_, err := s.bonusStrike(plain, 2, 15, 6)
	s.Require().ErrorIs(err, ErrCannotPay, "none banked")
	s.Contains(err.Error(), "bonus_melee_attack: 1 needed, 0 left")

	archer := s.berserker(string(weapons.Shortbow))
	_, err = s.use(archer, refs.Features.Frenzy(), frenzyLink, 1)
	s.Require().NoError(err)
	_, err = s.bonusStrike(archer, 1, 15, 6)
	s.Require().Error(err, "a ranged main hand")
	s.Contains(err.Error(), "melee")

	hero := after(s.turnStart(s.frenzied(), 2), s.frenzied())
	out, err := s.bonusStrike(hero, 2, 15, 6)
	s.Require().NoError(err)
	hero = after(out, hero)
	s.Zero(banked(hero))
	_, err = s.bonusStrike(hero, 2, 15, 6)
	// Spending it spends the bonus action with it, so the door names the
	// bonus action first: both are gone.
	s.Require().ErrorIs(err, ErrCannotPay, "this turn's is spent")
}

// --- Every ending ---

// wordsFrenzied is frenzied ending with its raging, in the words a player
// reads: raging's line for why, and frenzied's own line for its link
// emptied ([status.Game.EndedWords]).
func wordsFrenzied(words string) []string {
	return []string{heroID + " Raging: " + words, heroID + " Frenzied: the rage it came with ended"}
}

// endedFrenzied is frenzied ending with its raging: raging for why, and
// frenzied after it, for its link emptied.
func endedFrenzied(why string) []string {
	return []string{heroID + " Raging " + why, heroID + " Frenzied members_empty"}
}

// Door: each way a rage ends. Every one ends frenzied with the rage and
// tells exactly one level of exhaustion, from frenzied, and her sheet holds
// it. Each ending is told in the rulebook's words for it
// ([status.Game.EndedWords]), one row per door.
func (s *BerserkerDoorsTestSuite) TestEveryEndingEndsFrenziedAndTellsOneExhaustion() {
	type ended struct {
		told  any
		sheet *character.Data
	}
	for _, c := range []struct {
		name  string
		end   func(hero *character.Data) ended
		ended []string
		words []string
	}{
		{"the rage lapses", func(hero *character.Data) ended {
			out := s.cross(hero, &BoundaryInput{Lapses: []Lapse{{Member: heroID, ApplicationID: frenzyLink, CountName: "rage"}}})
			return ended{out, after(out, hero)}
		}, endedFrenzied(string(status.ReasonExpired)), wordsFrenzied("its time ran out")},
		{"a turn ends with no combat activity", func(hero *character.Data) ended {
			out := s.cross(hero, &BoundaryInput{Crossed: []encounter.Boundary{{Kind: encounter.TurnEnded, Subject: heroID, Round: 1}}})
			s.Empty(endings(out), "the turn she pressed in is spared")
			hero = after(out, hero)
			out = s.cross(hero, &BoundaryInput{Crossed: []encounter.Boundary{{Kind: encounter.TurnEnded, Subject: heroID, Round: 2}}})
			return ended{out, after(out, hero)}
		}, endedFrenzied(string(status.ReasonNoCombatActivity)),
			wordsFrenzied("its holder neither attacked nor was hurt since their last turn")},
		{"the fight ends", func(hero *character.Data) ended {
			out := s.cross(hero, &BoundaryInput{Crossed: []encounter.Boundary{turn(encounter.CombatEnded, heroID)}})
			return ended{out, after(out, hero)}
		}, endedFrenzied(string(status.ReasonFightEnded)), wordsFrenzied("the fight ended")},
		{"a real strike drops her to 0", func(hero *character.Data) ended {
			hero.HitPoints = 1
			roller := &facesRoller{faces: []int{15, 3}}
			out, err := s.resolve(NewStrike(&StrikeInput{
				AttackerID: allyID, TargetID: heroID, Definition: dagger(), Chooser: takeEveryOffer{}, Roller: roller,
			}), roller, nil, s.cast(hero)...)
			s.Require().NoError(err)
			s.Require().Zero(dirty(out, heroID).HitPoints, "she drops")
			return ended{out, after(out, hero)}
		}, endedFrenzied(string(status.ReasonDroppedToZero)), wordsFrenzied("its holder dropped to 0 hit points")},
		{"a short rest", func(hero *character.Data) ended {
			out, err := ShortRest(s.ctx, &ShortRestInput{Character: hero, Game: s.scenes.game})
			s.Require().NoError(err)
			return ended{out, out.Character}
		}, endedFrenzied(string(status.ReasonRested)), wordsFrenzied("a rest ended it")},
		{"departure", func(hero *character.Data) ended {
			out, err := Depart(s.ctx, &DepartInput{Character: hero, Game: s.scenes.game})
			s.Require().NoError(err)
			return ended{out, out.Character}
		}, []string{heroID + " Frenzied " + string(status.ReasonDeparted), heroID + " Raging " + string(status.ReasonDeparted)},
			[]string{heroID + " Frenzied: the one holding or keeping it left the run", heroID + " Raging: the one holding or keeping it left the run"}},
	} {
		s.Run(c.name, func() {
			got := c.end(s.frenzied())
			s.ElementsMatch(c.ended, endings(got.told), "frenzied ends with the rage")
			s.ElementsMatch(c.words, endingWords(got.told), "each ending told in its words")
			s.Equal(exhaustionFromFrenzied, tellings(got.told), "one exhaustion is told, from frenzied")
			s.Equal([]int{1}, exhaustionLevels(got.sheet.Statuses), "and she holds one level")
		})
	}
}

// Door: LongRest. The rest ends frenzied, which gives one exhaustion, and
// finishing it takes one level away (rpg-project#2048): the rest passing is
// heard first, with frenzied's ending and its level carried, then the
// finish. She leaves the rest at 0, as the rule leaves her, with the level
// told from frenzied and ended as rested.
func (s *BerserkerDoorsTestSuite) TestALongRestWhileFrenziedEndsAtNoExhaustion() {
	out, err := LongRest(s.ctx, &LongRestInput{Character: s.frenzied(), Game: s.scenes.game})

	s.Require().NoError(err)
	s.ElementsMatch(append(endedFrenzied(string(status.ReasonRested)), heroID+" Exhaustion "+string(status.ReasonRested)),
		endings(out), "the rage, frenzied, then the level the finish takes")
	s.Equal(exhaustionFromFrenzied, tellings(out))
	s.ElementsMatch(append(wordsFrenzied("a rest ended it"), heroID+" Exhaustion: a rest ended it"), endingWords(out),
		"a long rest's endings told in their words")
	s.Empty(exhaustionLevels(out.Character.Statuses), "0 → 0")
}

// Door: Boundary. A second frenzy deepens the exhaustion the first left
// to 2, told once as a deepening.
func (s *BerserkerDoorsTestSuite) TestASecondFrenzyDeepensExhaustionToTwo() {
	hero := s.frenzied()
	hero = after(s.cross(hero, &BoundaryInput{Lapses: []Lapse{{Member: heroID, ApplicationID: frenzyLink, CountName: "rage"}}}), hero)
	s.Require().Equal([]int{1}, exhaustionLevels(hero.Statuses))
	hero = after(s.turnStart(hero, 2), hero)
	out, err := s.use(hero, refs.Features.Frenzy(), "frenzy-2", 2)
	s.Require().NoError(err)
	hero = after(out, hero)

	out = s.cross(hero, &BoundaryInput{Lapses: []Lapse{{Member: heroID, ApplicationID: "frenzy-2", CountName: "rage"}}})

	s.Equal(exhaustionFromFrenzied, tellings(out))
	given := out.Outcome.(BoundaryOutcome).Given
	s.Require().Len(given, 1)
	s.Require().NotNil(given[0].Deepened, "told as a deepening")
	s.Equal([]int{2}, exhaustionLevels(statusesOf(out, heroID)), "she is at 2")
}

// Door: Boundary. A plain rage running out gives no exhaustion.
func (s *BerserkerDoorsTestSuite) TestAPlainRageGivesNoExhaustion() {
	hero := s.berserker(string(weapons.Greataxe))
	out, err := s.use(hero, refs.Features.Rage(), "rage-1", 1)
	s.Require().NoError(err)

	out = s.cross(after(out, hero), &BoundaryInput{Lapses: []Lapse{{Member: heroID, ApplicationID: "rage-1", CountName: "rage"}}})

	s.Equal([]string{heroID + " Raging expired"}, endings(out))
	s.Empty(tellings(out))
	s.Empty(exhaustionLevels(statusesOf(out, heroID)))
}

// --- The words ---

// Door: Boundary. What frenzied's ending tells a reader: its name, the
// reason's id, "members_empty", and beside it the rulebook's words for it
// ([status.Game.EndedWords]), frenzied's own line, so no reader writes
// them from the id.
func (s *BerserkerDoorsTestSuite) TestFrenziedsEndingIsToldInItsOwnWords() {
	out := s.cross(s.frenzied(), &BoundaryInput{Lapses: []Lapse{{Member: heroID, ApplicationID: frenzyLink, CountName: "rage"}}})

	var told *encounter.ActivationResult
	for i, e := range out.Outcome.(BoundaryOutcome).Ended {
		if e.Name == "Frenzied" {
			told = &out.Outcome.(BoundaryOutcome).Ended[i]
		}
	}
	s.Require().NotNil(told, "frenzied's ending is told")
	s.Equal(string(status.ReasonMembersEmpty), told.Reason, "an id")
	s.Equal("the rage it came with ended", told.Description, "its own words beside it")
	s.Empty(told.Detail)
}

// --- A refused grant ---

// Door: Boundary. frenzied's turn-start grant is the holder's sheet's to
// bank: a monster's sheet refuses it, and a character out of a fight has
// no turn to bank it in. Each refusal is told on Output.Refused, named by
// the held copy's title, and the turn still starts.
func (s *BerserkerDoorsTestSuite) TestARefusedGrantIsToldOnRefused() {
	held := s.frenzied().Statuses
	var frenzy []status.Data
	for _, d := range held {
		if d.ID == "frenzied" || d.ID == "raging" {
			frenzy = append(frenzy, d)
		}
	}

	wolf := monsters.NewWolf(heroID).ToData()
	wolf.Statuses = frenzy
	machine, err := NewBoundary(&BoundaryInput{
		Crossed: []encounter.Boundary{{Kind: encounter.TurnStarted, Subject: heroID, Round: 2}},
	})
	s.Require().NoError(err)
	out, err := s.resolve(machine, dice.NewRoller(), nil, Participant{Monster: wolf}, s.scenes.member(allyID), s.scenes.member(courierClericID))
	s.Require().NoError(err, "a refused grant does not fail the turn start")
	s.Require().Len(out.Refused, 1, "a monster holder")
	s.Equal(heroID, out.Refused[0].Holder)
	s.Equal("frenzied", out.Refused[0].Status)
	s.Equal("Frenzied", out.Refused[0].Name, "named by the copy's title, for a reader to show")

	resting := s.frenzied()
	resting.ActionEconomy = nil
	out = s.cross(resting, &BoundaryInput{Crossed: []encounter.Boundary{{Kind: encounter.TurnStarted, Subject: heroID, Round: 2}}})
	s.Require().Len(out.Refused, 1, "out of a fight")
	s.Equal("frenzied", out.Refused[0].Status)
	s.Equal("Frenzied", out.Refused[0].Name)
	s.Contains(out.Refused[0].Why, "has no turn")
}
