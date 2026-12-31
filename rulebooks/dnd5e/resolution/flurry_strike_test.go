// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"encoding/json"
	"slices"

	"github.com/KirkDiggler/rpg-toolkit/dice"
	generic "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/capacity"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster/monsters"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/weapons"
)

// flurry_strike_test.go: a flurry strike is made through the strike door
// and says it is one (rpg-project#2060, resolution's half). The monk is
// made through the draft and advanced to level 2; her flurry strike is the
// row her sheet lists for a banked flurry strike, priced and assembled by
// the rulebook; the strike is paid at the cost door. What the strike
// spends is read from its price ([combatActions.Definition.SpentCapacity])
// and heard as the fact spends.

// flurrySites are a world's statuses that answer the spends fact:
// flurry_edge adds 1 to the damage of a flurry strike, and only of one, so
// the damage says whether the strike said it was one; spendless adds 1 to
// the damage of an attack that spends no banked capacity; swing_edge adds
// 10 to the damage of the Attack action's own swing; flurry_aim adds 1
// to a flurry strike's attack roll; bonus_ward makes its holder immune to
// the damage of a Martial Arts bonus attack, and asks again when hurt.
const flurrySites = `{
  "flurry_edge": {"again": "replace", "effects": [{"on": ["damage"], "when": [{"spends": ["flurry_strike"]}], "do": [{"kind": "bonus", "amount": 1}]}]},
  "spendless": {"again": "replace", "effects": [{"on": ["damage"], "when": [{"spends": ["none"]}], "do": [{"kind": "bonus", "amount": 1}]}]},
  "swing_edge": {"again": "replace", "effects": [{"on": ["damage"], "when": [{"spends": ["attack"]}], "do": [{"kind": "bonus", "amount": 10}]}]},
  "flurry_aim": {"again": "replace", "effects": [{"on": ["attack"], "when": [{"spends": ["flurry_strike"]}], "do": [{"kind": "bonus", "amount": 1}]}]},
  "bonus_ward": {"again": "replace", "effects": [
    {"on": ["damaged"], "when": [{"spends": ["martial_arts_bonus_attack"]}], "do": [{"kind": "immunity"}]},
    {"on": ["hurt"], "when": [{"spends": ["martial_arts_bonus_attack"]}], "do": [{"kind": "apply", "status": "spendless", "to": "attacker"}]}]}
}`

// flurryGame is the rulebook's statuses with [flurrySites] in them.
func (s *MartialArtsDieTestSuite) flurryGame() *status.Game {
	var shapes map[string]json.RawMessage
	s.Require().NoError(json.Unmarshal([]byte(flurrySites), &shapes))
	game, err := shapesGame(shapes, nil)
	s.Require().NoError(err)
	return game
}

// onTurn is record on turn 1 of a fight, empty-handed, with banked added to
// the turn's bank: what pressing Flurry of Blows leaves.
func (s *MartialArtsDieTestSuite) onTurn(record *character.Data, banked map[combat.CapacityType]int) *character.Data {
	record = holding(record, "", "")
	sheet, err := character.Load(s.ctx, record)
	s.Require().NoError(err)
	_, err = sheet.StartTurn(s.ctx, &character.StartTurnInput{TurnNumber: 1, Speed: 30})
	s.Require().NoError(err)
	for key, n := range banked {
		sheet.BankCapacity(key, n)
	}
	data, err := sheet.ToData()
	s.Require().NoError(err)
	return data
}

// row is the attack row record's sheet lists for the banked capacity key.
func (s *MartialArtsDieTestSuite) row(record *character.Data, key combat.CapacityType) combatActions.Definition {
	sheet, err := character.Load(s.ctx, record)
	s.Require().NoError(err)
	rows, err := sheet.AttackCapacityRows()
	s.Require().NoError(err)
	for _, row := range rows {
		if row.Capacity == key {
			return row.Definition
		}
	}
	s.FailNow("no row", "the sheet lists no row for %s: %+v", key, rows)
	return combatActions.Definition{}
}

// paidStrike swings definition from record, holding held, at a wolf (AC
// 13) in game, paid at the cost door in turn 1 with the definition's own
// price: a d20 of 18 hits and the Martial Arts d4 comes up 2. It is the
// strike's damage and the monk's sheet after it, without held.
func (s *MartialArtsDieTestSuite) paidStrike(
	game *status.Game, record *character.Data, definition combatActions.Definition, held ...status.Data,
) (int, *character.Data) {
	out, err := s.resolveStrike(game, record, definition, held...)
	s.Require().NoError(err)
	outcome, ok := out.Outcome.(StrikeOutcome)
	s.Require().True(ok)
	s.Require().True(outcome.Hit, "precondition: the scripted swing lands")
	after := record
	for _, dirty := range out.DirtyCharacters {
		if dirty.ID == heroID {
			after = dirty
		}
	}
	after.Statuses = slices.DeleteFunc(after.Statuses, func(d status.Data) bool {
		return slices.ContainsFunc(held, func(h status.Data) bool { return h.ID == d.ID })
	})
	return outcome.Damage, after
}

// resolveStrike is [MartialArtsDieTestSuite.paidStrike]'s strike, its
// output and error as Resolve returns them.
func (s *MartialArtsDieTestSuite) resolveStrike(
	game *status.Game, record *character.Data, definition combatActions.Definition, held ...status.Data,
) (*Output, error) {
	return s.resolveStrikeAt(game, record, definition, monsters.NewWolf(wolfID).ToData(), held...)
}

// resolveStrikeAt is [MartialArtsDieTestSuite.resolveStrike] at wolf.
func (s *MartialArtsDieTestSuite) resolveStrikeAt(
	game *status.Game, record *character.Data, definition combatActions.Definition, wolf *monster.Data, held ...status.Data,
) (*Output, error) {
	record = cloneData(s, record)
	record.Statuses = append(record.Statuses, held...)
	roller := &interactionRoller{script: []interactionRoll{
		{count: 1, sides: 20, faces: []int{18}},
		{count: 1, sides: 4, faces: []int{2}},
	}}
	return Resolve(s.ctx, &Input{Game: game,
		World:        actionWorld(s.T(), 2),
		Participants: []Participant{{Monster: wolf}, {Character: record}},
		Machine:      NewStrike(&StrikeInput{AttackerID: heroID, TargetID: wolfID, Definition: definition, Roller: roller}),
		Cost:         &Cost{PayerID: heroID, Profile: definition.Cost, Turn: &Turn{Number: 1, Speed: 30}},
		Capabilities: encounter.Capabilities{
			Initiative: orderAsGiven{}, Participation: everyoneParticipates{}, Sight: everyoneSeesTheWholeMap{},
			Equipment: noHandsAreObserved{}, HeldStatuses: noHandsAreObserved{}, Sheets: noSheetsAsked{},
			Driver: passDriver{}, Roller: roller, Actors: Actors,
		},
	})
}

// bankedOf is how many of key the record's turn has banked.
func bankedOf(record *character.Data, key combat.CapacityType) int {
	if record.ActionEconomy == nil {
		return 0
	}
	return record.ActionEconomy.Granted[character.GrantedActionKey(key)]
}

// Catches a flurry strike that does not say it is one, and a strike that
// says it spends what it does not: the monk's flurry-strike row, paid at
// the cost door, deals the d4's 2, her Dexterity's 3, and flurry_edge's 1;
// it spends one of her two banked flurry strikes and leaves her Martial
// Arts bonus attack banked. Her Martial Arts bonus attack, made from its
// own row, spends that one and is not a flurry strike: no flurry_edge.
func (s *MartialArtsDieTestSuite) TestAFlurryStrikeSaysItIsOne() {
	game := s.flurryGame()
	record := s.onTurn(s.monkAt(2),
		map[combat.CapacityType]int{capacity.FlurryStrike: 2, capacity.MartialArtsBonusAttack: 1})
	edge := status.Data{ID: "flurry_edge"}

	flurry := s.row(record, capacity.FlurryStrike)
	spent, err := flurry.SpentCapacity()
	s.Require().NoError(err)
	s.Require().Equal(capacity.FlurryStrike, spent, "precondition: the row's price spends a flurry strike")
	damage, after := s.paidStrike(game, record, flurry, edge)
	s.Equal(2+3+1, damage, "a flurry strike says it is one")
	s.Equal(1, bankedOf(after, capacity.FlurryStrike), "one of the two is spent")
	s.Equal(1, bankedOf(after, capacity.MartialArtsBonusAttack), "the Martial Arts bonus attack is not")

	damage, after = s.paidStrike(game, after, s.row(after, capacity.MartialArtsBonusAttack), edge)
	s.Equal(2+3, damage, "a Martial Arts bonus attack is not a flurry strike")
	s.Equal(1, bankedOf(after, capacity.FlurryStrike))
	s.Equal(0, bankedOf(after, capacity.MartialArtsBonusAttack))
}

// Catches "none" said of an attack that spends a capacity, and nothing said
// of one that spends none: an unarmed strike priced with nothing (a host
// that hands in no price) is answered by spendless, and the flurry strike
// is not.
func (s *MartialArtsDieTestSuite) TestAnAttackThatSpendsNothingSaysNone() {
	game := s.flurryGame()
	record := s.onTurn(s.monkAt(2), map[combat.CapacityType]int{capacity.FlurryStrike: 2})
	spendless := status.Data{ID: "spendless"}

	unpriced := s.row(record, capacity.FlurryStrike)
	unpriced.Cost = nil
	damage, _ := s.paidStrike(game, record, unpriced, spendless)
	s.Equal(2+3+1, damage, "an attack that spends no banked capacity says none")

	damage, _ = s.paidStrike(game, record, s.row(record, capacity.FlurryStrike), spendless)
	s.Equal(2+3, damage, "a flurry strike spends one")
}

// Catches a fact said falsely of a price that spends two banked capacities
// (no rulebook attack does; SpentCapacity names neither): the fact is left
// out. The strike is made and paid when nothing asks it; a status that
// asks it is refused rather than told something false.
func (s *MartialArtsDieTestSuite) TestAPriceOfTwoCapacitiesSaysNeither() {
	game := s.flurryGame()
	record := s.onTurn(s.monkAt(2),
		map[combat.CapacityType]int{capacity.FlurryStrike: 2, capacity.MartialArtsBonusAttack: 1})

	two := s.row(record, capacity.FlurryStrike)
	two.Cost = &combat.SpendProfile{Capacity: map[combat.CapacityType]int{capacity.FlurryStrike: 1, capacity.MartialArtsBonusAttack: 1}}
	_, err := two.SpentCapacity()
	s.Require().Error(err, "precondition: two banked capacities name none")
	damage, after := s.paidStrike(game, record, two)
	s.Equal(2+3, damage)
	s.Equal(1, bankedOf(after, capacity.FlurryStrike), "the price is paid")
	s.Equal(0, bankedOf(after, capacity.MartialArtsBonusAttack))

	_, err = s.resolveStrike(game, record, two, status.Data{ID: "flurry_edge"})
	s.Require().Error(err)
	s.Contains(err.Error(), "spends is missing")
}

// Catches a flurry strike that outlives its turn: the monk's next turn
// starts at the boundary with her flurry strikes gone, so no row is
// offered for one.
func (s *MartialArtsDieTestSuite) TestTheFlurryStrikesEndWithTheTurn() {
	record := s.onTurn(s.monkAt(2), map[combat.CapacityType]int{capacity.FlurryStrike: 2})
	s.Require().Equal(2, bankedOf(record, capacity.FlurryStrike))

	machine, err := NewBoundary(&BoundaryInput{
		Crossed:     []encounter.Boundary{{Kind: encounter.TurnStarted, Subject: heroID, Round: 2}},
		CombatTurns: map[string]int{heroID: 2},
	})
	s.Require().NoError(err)
	out, err := Resolve(s.ctx, &Input{Game: s.flurryGame(), World: actionWorld(s.T(), 2),
		Participants: []Participant{{Monster: monsters.NewWolf(wolfID).ToData()}, {Character: record}},
		Machine:      machine,
		Capabilities: encounter.Capabilities{
			Initiative: orderAsGiven{}, Participation: everyoneParticipates{}, Sight: everyoneSeesTheWholeMap{},
			Equipment: noHandsAreObserved{}, HeldStatuses: noHandsAreObserved{}, Sheets: noSheetsAsked{},
			Driver: passDriver{}, Roller: dice.NewRoller(), Actors: Actors,
		},
	})
	s.Require().NoError(err)
	var after *character.Data
	for _, dirty := range out.DirtyCharacters {
		if dirty.ID == heroID {
			after = dirty
		}
	}
	s.Require().NotNil(after, "her turn's start is written to her sheet")
	s.Equal(0, bankedOf(after, capacity.FlurryStrike))
	sheet, err := character.Load(s.ctx, after)
	s.Require().NoError(err)
	rows, err := sheet.AttackCapacityRows()
	s.Require().NoError(err)
	s.Empty(rows, "no flurry strike is offered on her next turn")
}

// Catches the spends fact missing from any event of an attack, or said
// where it is not known: every event an attack is heard by carries the
// input's spends; an input with none leaves it out; damage no attack dealt
// spends none.
func (s *StatusFactsTestSuite) TestEveryEventOfAnAttackSaysWhatItSpends() {
	hero := s.hero(weapons.Rapier, "", "")
	attack := s.mainHandAttack(hero)
	for _, spends := range []generic.Value{generic.Value(capacity.FlurryStrike), status.NoCapacity, ""} {
		in := &statusAttackInput{Frame: frame(heroID, wolfID, attack, duel()...), Attack: attack, Cast: s.cast(hero), Spends: spends}
		var got []generic.Event
		for _, build := range []func(*statusAttackInput) (generic.Event, error){
			statusDeclaresAttackEvent, statusAttackEvent, statusAttackedEvent, statusAttackProceedsEvent,
			func(in *statusAttackInput) (generic.Event, error) { return statusHitEvent(in, false) },
			func(in *statusAttackInput) (generic.Event, error) { return statusOtherAttackedEvent(in, allyID) },
		} {
			e, err := build(in)
			s.Require().NoError(err)
			got = append(got, e)
		}
		blow, _ := s.blow(false)
		blow.Spends = spends
		dealing, err := statusDamageEvent(blow)
		s.Require().NoError(err)
		damaged, err := statusDamagedEvents(blow)
		s.Require().NoError(err)
		hurt, err := statusHurtEvent(blow, 3)
		s.Require().NoError(err)
		got = append(append(got, dealing, hurt), damaged...)
		for _, e := range got {
			value, said := e.Facts[status.FacetSpends]
			if spends == "" {
				s.False(said, "%s: not known, left out", e.Subject)
				continue
			}
			s.Equal(spends, value, "%s", e.Subject)
		}
	}

	blow, _ := s.blow(false)
	blow.Attack = nil
	dealing, err := statusDamageEvent(blow)
	s.Require().NoError(err)
	s.Equal(status.NoCapacity, dealing.Facts[status.FacetSpends], "damage no attack dealt spends none")
}

// Catches an opportunity attack said to spend its definition's price: an
// opportunity attack spends the reaction, so even a flurry strike's
// definition, swung as one, spends none; swung as itself, flurry_strike.
func (s *MartialArtsDieTestSuite) TestAnOpportunityAttackSpendsNone() {
	flurry := s.row(s.onTurn(s.monkAt(2), map[combat.CapacityType]int{capacity.FlurryStrike: 2}), capacity.FlurryStrike)
	s.Equal(status.NoCapacity, (&strikeMachine{in: &StrikeInput{Definition: flurry, Opportunity: true}}).spends())
	s.Equal(generic.Value(capacity.FlurryStrike), (&strikeMachine{in: &StrikeInput{Definition: flurry}}).spends())
}

// Catches an event of the strike that does not carry spends, at the
// attacker or at the target: the monk holds flurry_aim (her attack) and
// the wolf bonus_ward (its damaged and its hurt); each asks spends, and a status asking
// a fact the event does not carry is refused. The flurry strike is made
// and the ward does not answer it (2 + 3); her Martial Arts bonus attack is
// warded (0).
func (s *MartialArtsDieTestSuite) TestEveryEventOfTheStrikeSaysWhatItSpends() {
	game := s.flurryGame()
	record := s.onTurn(s.monkAt(2),
		map[combat.CapacityType]int{capacity.FlurryStrike: 2, capacity.MartialArtsBonusAttack: 1})
	warded := monsters.NewWolf(wolfID).ToData()
	warded.Statuses = []status.Data{{ID: "bonus_ward"}}
	aim := status.Data{ID: "flurry_aim"}
	for _, c := range []struct {
		capacity combat.CapacityType
		damage   int
	}{{capacity.FlurryStrike, 2 + 3}, {capacity.MartialArtsBonusAttack, 0}} {
		out, err := s.resolveStrikeAt(game, record, s.row(record, c.capacity), warded, aim)
		s.Require().NoError(err, "%s", c.capacity)
		outcome, ok := out.Outcome.(StrikeOutcome)
		s.Require().True(ok)
		s.Require().True(outcome.Hit, "%s", c.capacity)
		s.Equal(c.damage, outcome.Damage, "%s", c.capacity)
	}
}

// Catches the Attack action's first swing saying it spends nothing
// (rpg-toolkit#3280's review; fixed in the rulebook, rpg-toolkit#3285): the
// monk's first swing of the turn, priced as session prices it (the Attack
// action and the strike as one, [character.CostOfSwing]) and paid at the
// cost door, says it spends an attack, so swing_edge answers it and
// spendless does not; the turn then holds the Martial Arts bonus attack and
// no attack left, as the action banked.
func (s *MartialArtsDieTestSuite) TestTheFirstSwingOfTheAttackActionSaysItSpendsAnAttack() {
	game := s.flurryGame()
	record := s.onTurn(s.monkAt(2), nil)
	sheet, err := character.Load(s.ctx, record)
	s.Require().NoError(err)
	price, err := character.CostOfSwing(sheet)
	s.Require().NoError(err)
	swing, err := character.AssembleAttack(sheet, &character.AssembleAttackInput{Slot: character.SlotMainHand, Cost: price})
	s.Require().NoError(err)
	s.Require().Equal(1, price.Slots["action"], "precondition: the first swing takes the Attack action")

	damage, after := s.paidStrike(game, record, swing, status.Data{ID: "swing_edge"}, status.Data{ID: "spendless"})
	s.Equal(2+3+10, damage, "the first swing spends an attack, not none")
	s.Equal(0, bankedOf(after, capacity.Attack), "its one attack spent")
	s.Equal(1, bankedOf(after, capacity.MartialArtsBonusAttack), "the Martial Arts bonus attack banked")
	s.Equal(1, bankedOf(after, capacity.AttackActionTaken), "and the Attack action recorded")
}
