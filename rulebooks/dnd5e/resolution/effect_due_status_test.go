// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"encoding/json"

	"github.com/KirkDiggler/rpg-toolkit/core"
	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/features"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/magicitems"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// An ability whose effect is a status an author defined is paid like any
// ability, refused while its user holds that status, and gives NOTHING itself:
// the output says the status is due, and the session gives it later
// (rpg-project#1448, #1555).
//
// The tonic is the one of rpg-project#1552: carried with no slot, `give:
// {status, until: 10 rounds, defined}` costing a charge and a bonus action.
// Every sheet below is the activation fighter owning it, built before the first
// door; after a door the sheet is the one the door handed back.

// bullsBlock is the tonic's `defined`, as the author wrote it.
const bullsBlock = `{"name":"Bull's strength","changes":[{"advantage":"checks","when":{"ability":"strength"}}],` +
	`"maintenance":[{"ends_on":"rest"}],"again":"refused"}`

const (
	bullsID         = "bulls-strength"
	bullsName       = "Bull's strength"
	bullsGrant      = "bulls-strength"
	firstRun        = "status:run-1:bulls-strength:" + activationFighterID
	secondRun       = "status:run-2:bulls-strength:" + activationFighterID
	tonicItem       = "tonic-1"
	bullsRounds     = 10
	tonicWords      = "Bull's tonic"
	heldRefusal     = "already holding Bull's strength" // the reader's words (status.Game.RefusesGiving)
	missingAppWords = "names no application to give it under"
)

// tonicDescription is the thing with `charges` charges that gives the status
// for a bonus action and one charge. It refills on the rests named. The test
// that owns it plays in a world whose list has Bull's strength
// ([ActivationTestSuite.bullsGame]).
func (s *ActivationTestSuite) tonicDescription(
	id, name string, charges int, refillOn ...coreResources.ResetType,
) magicitems.Description {
	s.game = s.bullsGame()
	given, err := features.GiveStatus(&features.GiveStatusInput{
		ID: bullsID, Defined: json.RawMessage(bullsBlock), Rounds: bullsRounds, Action: features.HealActionBonus,
	})
	s.Require().NoError(err)

	return magicitems.Description{
		Ref:  core.Ref{Module: "site", Type: "items", ID: core.ID(id)},
		Name: name,
		Pools: map[string]magicitems.Pool{
			"charges": {Maximum: charges, RestoreOn: refillOn},
		},
		Grants: map[string]magicitems.Grant{
			bullsGrant: {Ability: given.Ability, Parameters: given.Parameters, Pool: "charges", Uses: 1},
		},
	}
}

// bullsGame is the rulebook's game beside a world's list naming Bull's
// strength in the author's words.
func (s *ActivationTestSuite) bullsGame() *status.Game {
	game, err := status.NewGame(&status.GameInput{
		Rulebook: status.Rulebook(), World: map[string]json.RawMessage{bullsID: json.RawMessage(bullsBlock)},
	})
	s.Require().NoError(err)
	return game
}

func (s *ActivationTestSuite) tonic(itemID string, charges int, refillOn ...coreResources.ResetType) magicitems.Data {
	return s.ownedThing(itemID, s.tonicDescription("bulls-tonic", tonicWords, charges, refillOn...))
}

// tonicCloak is the same gift on a worn thing: a slot, a charge, refilled by
// both rests.
func (s *ActivationTestSuite) tonicCloak(itemID string) magicitems.Data {
	d := s.tonicDescription("bulls-cloak", "Bull's cloak", 1, coreResources.ResetShortRest, coreResources.ResetLongRest)
	d.Slots = []string{"cloak"}

	return s.ownedThing(itemID, d)
}

// statusDefinition is the definition the sheet offers for the item's grant.
func (s *ActivationTestSuite) statusDefinition(data *character.Data, itemID string) *combatActions.Definition {
	sheet, err := character.Load(s.ctx, data)
	s.Require().NoError(err)
	granted, err := sheet.GrantedAbility(&character.GrantedAbilityInput{ItemID: itemID, Grant: bullsGrant})
	s.Require().NoError(err)

	return granted.Definition
}

// statusInput is the action of using the item's grant, the application handed in.
func (s *ActivationTestSuite) statusInput(
	data *character.Data, itemID, application string,
) (*ActionInput, *combatActions.Definition) {
	definition := s.statusDefinition(data, itemID)

	return &ActionInput{
		Definition: *definition, AttackerID: activationFighterID, StatusApplicationID: application,
	}, definition
}

func (s *ActivationTestSuite) fighterOnlyWorld() encounter.EncounterData {
	return s.world(encounter.MemberInput{ID: activationFighterID, Kind: encounter.KindPlayer,
		Position: spatial.Position{X: 1, Y: 1}})
}

// useStatus uses the item's grant once, through the one door, on a turn: the
// error is the building's or the door's.
func (s *ActivationTestSuite) useStatus(
	data *character.Data, itemID, application string, turn int,
) (*Output, error) {
	in, definition := s.statusInput(data, itemID, application)
	machine, err := NewAction(in)
	if err != nil {
		return nil, err
	}

	return s.resolveOnBus(events.NewEventBus(), machine, s.fighterOnlyWorld(),
		[]Participant{{Character: data}},
		&Cost{PayerID: activationFighterID, Profile: definition.Cost, Turn: &Turn{Number: turn, Speed: 30}})
}

// paidStatus is useStatus that must have been paid.
func (s *ActivationTestSuite) paidStatus(data *character.Data, itemID, application string, turn int) *Output {
	out, err := s.useStatus(data, itemID, application, turn)
	s.Require().NoError(err)

	return out
}

// giveBulls gives the fighter the status through this module's own door, under
// the application, and returns the sheet that comes back.
func (s *ActivationTestSuite) giveBulls(data *character.Data, application string) *character.Data {
	out, err := GiveStatus(s.ctx, &GiveStatusInput{
		Interaction: &Input{Game: s.theGame(),
			World:        s.fighterOnlyWorld(),
			Participants: []Participant{{Character: data}},
			Capabilities: s.statusCapabilities(),
		},
		Member: activationFighterID, StatusID: bullsID,
		SourceID: activationFighterID, Source: *refs.Actions.Status(), ApplicationID: application,
	})
	s.Require().NoError(err)
	s.Require().False(out.AlreadyHeld)
	sheet := dirty(out.Resolved, activationFighterID)
	s.Require().NotNil(sheet)

	return sheet
}

func (s *ActivationTestSuite) statusCapabilities() encounter.Capabilities {
	return encounter.Capabilities{
		Initiative:    orderAsGiven{},
		Driver:        passDriver{},
		Participation: everyoneParticipates{},
		Sight:         everyoneSeesTheWholeMap{},
		Equipment:     noHandsAreObserved{},
		Conditions:    noHandsAreObserved{},
		Sheets:        noSheetsAsked{},
		Roller:        dice.NewRoller(),
		Actors:        Actors,
	}
}

// dueOf reads what an output says is due; a use that returned no output says
// nothing is.
func dueOf(out *Output) []DueStatus {
	if out == nil {
		return nil
	}

	return out.DueStatuses
}

// effectsOf reads the facts an activation's outcome carries.
func effectsOf(out *Output) []ActivationEffect {
	outcome, ok := out.Outcome.(ActivationOutcome)
	if !ok {
		return nil
	}

	return outcome.Effects
}

func (s *ActivationTestSuite) dueBulls(application string) DueStatus {
	return DueStatus{
		CharacterID: activationFighterID, ID: bullsID, Defined: json.RawMessage(bullsBlock),
		Rounds: bullsRounds, ApplicationID: application, Name: bullsName,
	}
}

func (s *ActivationTestSuite) statusResolveInput(data *character.Data) *Input {
	action, definition := s.statusInput(data, tonicItem, firstRun)
	machine, err := NewAction(action)
	s.Require().NoError(err)

	return &Input{Game: s.theGame(),
		World:        s.fighterOnlyWorld(),
		Participants: []Participant{{Character: data}},
		Machine:      machine,
		Cost:         &Cost{PayerID: activationFighterID, Profile: definition.Cost, Turn: &Turn{Number: 1, Speed: 30}},
		Capabilities: s.statusCapabilities(),
	}
}
