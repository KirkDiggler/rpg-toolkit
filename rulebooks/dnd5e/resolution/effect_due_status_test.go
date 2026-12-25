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

// bullsLibrary is what the session makes of bullsBlock: the status compiled
// into the conditions library GiveStatus takes.
const bullsLibrary = `{
 "parts":{
  "str-checks":{"kind":"advantage","params":{"on":"ability_check"},"when":{"fact":{"name":"action.ability","op":"eq","value":"str"}}},
  "rest-end":{"kind":"end_on","params":{"beat":"run_end","reason":"run_ended"}}
 },
 "benefit_sets":{"bull":["str-checks"]},
 "definitions":{
  "bulls-strength":{"name":"Bull's strength","coordinator":"recipient","maintenance":[{"key":"rest-end","part":"rest-end"}],"benefits":[{"key":"bull","set":"bull"}]}
 }
}`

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
// for a bonus action and one charge. It refills on the rests named.
func (s *ActivationTestSuite) tonicDescription(
	id, name string, charges int, refillOn ...coreResources.ResetType,
) magicitems.Description {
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
		Interaction: &Input{Game: rulebookGame(),
			World:        s.fighterOnlyWorld(),
			Participants: []Participant{{Character: data}},
			Capabilities: s.statusCapabilities(),
		},
		Member: activationFighterID, Library: json.RawMessage(bullsLibrary), StatusID: bullsID,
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

// TEST 1. The tonic is used: its charge and the bonus action are spent, and the
// output holds the one status that is due, as the definition carried it.
func (s *ActivationTestSuite) TestAUsedTonicIsPaidAndSaysItsStatusIsDue() {
	data := s.holder(s.tonic(tonicItem, 2))
	left, listed := chargesLeft(data, tonicItem)
	s.Require().True(listed)
	s.Require().Equal(2, left, "two charges before the use")

	out := s.paidStatus(data, tonicItem, firstRun, 1)

	left, listed = chargesLeft(dirty(out, activationFighterID), tonicItem)
	s.Require().True(listed, "the sheet still lists the tonic")
	s.Equal(1, left, "one charge was spent")
	s.Equal(0, dirty(out, activationFighterID).ActionEconomy.BonusActionsRemaining, "the bonus action was spent")
	s.Equal([]DueStatus{s.dueBulls(firstRun)}, out.DueStatuses)
}

// TEST 2. The use gives nothing itself: after a status given through the door
// shows the sheet's conditions hold something, the use adds none.
func (s *ActivationTestSuite) TestAUsedTonicPutsNoConditionOnItsUser() {
	data := s.holder(s.tonic(tonicItem, 2))
	given := s.giveBulls(data, firstRun)
	before := savedConditions(given)
	s.Require().NotEmpty(before, "the status given through the door is on the sheet")

	out := s.paidStatus(given, tonicItem, secondRun, 1)

	s.Require().Len(out.DueStatuses, 1, "the use ran and says its status is due")
	s.Equal(before, savedConditions(dirty(out, activationFighterID)), "the use added no condition")
}

// TEST 2b. The outcome carries the ability and no effect that claims the status
// was given: a heal's outcome carries its effect, and the due status's carries
// none.
func (s *ActivationTestSuite) TestADueStatusOutcomeNamesTheAbilityAndClaimsNoEffect() {
	data := s.holder(s.draught("draught-1"), s.tonic(tonicItem, 2))

	healed := s.resolveGrant(data, "draught-1", 1)
	s.Require().Len(effectsOf(healed), 1, "a heal's outcome carries its healing effect")

	out := s.paidStatus(dirty(healed, activationFighterID), tonicItem, firstRun, 2)

	outcome, ok := out.Outcome.(ActivationOutcome)
	s.Require().True(ok, "the use reports an activation outcome")
	s.Equal(refs.Actions.Status().String(), outcome.Ability)
	s.Empty(effectsOf(out), "no effect claims the status was given")
}

// TEST 3. A use is refused while its user holds the status under that
// application, before anything is charged.
func (s *ActivationTestSuite) TestAHeldStatusRefusesTheUseAndChargesNothing() {
	data := s.holder(s.tonic(tonicItem, 2))
	first := s.paidStatus(data, tonicItem, firstRun, 1)
	s.Require().Len(dueOf(first), 1, "a paid use is due")
	spent := dirty(first, activationFighterID)
	left, listed := chargesLeft(spent, tonicItem)
	s.Require().True(listed)
	s.Require().Equal(1, left, "the first use spent a charge")
	holding := s.giveBulls(spent, secondRun)

	out, err := s.useStatus(holding, tonicItem, secondRun, 2)

	s.Require().ErrorIs(err, ErrActivationRefused)
	s.Contains(err.Error(), heldRefusal)
	s.Nil(out, "a refused use returns nothing, as the paid one returned an output")
	left, listed = chargesLeft(holding, tonicItem)
	s.Require().True(listed)
	s.Equal(1, left, "no charge was taken")
	s.Empty(dueOf(out), "nothing is due")
}

// TEST 4. A status held under another run's application does not refuse the use.
func (s *ActivationTestSuite) TestAStatusHeldUnderAnotherApplicationDoesNotRefuseTheUse() {
	data := s.holder(s.tonic(tonicItem, 2))
	holding := s.giveBulls(data, firstRun)

	out, err := s.useStatus(holding, tonicItem, secondRun, 1)

	s.Require().NoError(err)
	s.Equal([]DueStatus{s.dueBulls(secondRun)}, out.DueStatuses)
}

// TEST 5. A status effect with no application handed in is refused when it is
// built, and nothing is charged.
func (s *ActivationTestSuite) TestAStatusEffectWithNoApplicationIsRefusedAndNothingIsCharged() {
	data := s.holder(s.tonic(tonicItem, 2))
	first := s.paidStatus(data, tonicItem, firstRun, 1)
	spent := dirty(first, activationFighterID)
	left, listed := chargesLeft(spent, tonicItem)
	s.Require().True(listed)
	s.Require().Equal(1, left, "a paid use spends a charge")

	out, err := s.useStatus(spent, tonicItem, "", 2)

	s.Require().ErrorIs(err, ErrBadAction)
	s.Contains(err.Error(), missingAppWords)
	s.Nil(out)
	left, listed = chargesLeft(spent, tonicItem)
	s.Require().True(listed)
	s.Equal(1, left, "nothing was charged")
}

// TEST 6. A one-charge tonic with no slot: it is used up and its status is due,
// both in one output.
func (s *ActivationTestSuite) TestAOneChargeTonicIsUsedUpAndItsStatusIsDue() {
	data := s.holder(s.tonic(tonicItem, 1))

	out := s.paidStatus(data, tonicItem, firstRun, 1)

	s.Equal([]UsedUpItem{{CharacterID: activationFighterID, ItemID: tonicItem, Name: tonicWords}}, out.UsedUp)
	s.Equal([]DueStatus{s.dueBulls(firstRun)}, out.DueStatuses)
}

// TEST 7. A worn cloak that refills gives its status without being used up.
func (s *ActivationTestSuite) TestAWornCloaksStatusIsDueAndTheCloakIsNotUsedUp() {
	data := s.holderWearingTheCloak(s.tonic(tonicItem, 1), s.tonicCloak("cloak-1"))
	first := s.paidStatus(data, tonicItem, firstRun, 1)
	s.Require().Len(first.UsedUp, 1, "the tonic that never refills is used up")
	full, listed := chargesLeft(dirty(first, activationFighterID), "cloak-1")
	s.Require().True(listed)
	s.Require().Equal(1, full, "the cloak holds its charge before it is used")

	second := s.paidStatus(dirty(first, activationFighterID), "cloak-1", secondRun, 2)

	s.Equal([]DueStatus{s.dueBulls(secondRun)}, second.DueStatuses)
	left, listed := chargesLeft(dirty(second, activationFighterID), "cloak-1")
	s.True(listed, "the cloak is still on the sheet")
	s.Zero(left, "its charge is spent")
	s.Empty(second.UsedUp, "the cloak is not named used up")
}

// TEST 8a. A bonus action already spent: refused as any unpayable ability is,
// and nothing is due.
func (s *ActivationTestSuite) TestAUseWhoseBonusActionIsSpentIsRefusedAndNothingIsDue() {
	data := s.holder(s.tonic(tonicItem, 2))
	first := s.paidStatus(data, tonicItem, firstRun, 1)
	s.Require().Len(dueOf(first), 1, "the first use of the turn is due")

	out, err := s.useStatus(dirty(first, activationFighterID), tonicItem, secondRun, 1)

	s.Require().ErrorIs(err, ErrCannotPay)
	s.Nil(out)
	s.Empty(dueOf(out), "nothing is due")
}

// TEST 8b. No charge left: refused as any unpayable ability is, and nothing is
// due.
func (s *ActivationTestSuite) TestAUseWhoseChargesAreSpentIsRefusedAndNothingIsDue() {
	data := s.holder(s.tonic(tonicItem, 1, coreResources.ResetLongRest))
	first := s.paidStatus(data, tonicItem, firstRun, 1)
	s.Require().Len(dueOf(first), 1, "the one charge buys a due status")

	out, err := s.useStatus(dirty(first, activationFighterID), tonicItem, secondRun, 2)

	s.Require().ErrorIs(err, ErrCannotPay)
	s.Nil(out)
	s.Empty(dueOf(out), "nothing is due")
}

// TEST 10. Every door that runs an effect says what is due: Resolve over the
// stored world, Resolve over a world the host lends, and the module's own
// resolveOn those tests stand on (TEST 1).
func (s *ActivationTestSuite) TestEveryDoorThatRunsAnEffectSaysWhatIsDue() {
	s.Run("Resolve over the stored world", func() {
		data := s.holder(s.tonic(tonicItem, 2))
		in := s.statusResolveInput(data)

		out, err := Resolve(s.ctx, in)

		s.Require().NoError(err)
		s.Equal([]DueStatus{s.dueBulls(firstRun)}, out.DueStatuses)
	})

	s.Run("Resolve over a lent encounter", func() {
		data := s.holder(s.tonic(tonicItem, 2))
		in := s.statusResolveInput(data)
		live, err := encounter.LoadEncounter(&encounter.LoadEncounterInput{Data: in.World, Capabilities: in.Capabilities})
		s.Require().NoError(err)
		in.World = encounter.EncounterData{}
		in.Live = live

		out, err := Resolve(s.ctx, in)

		s.Require().NoError(err)
		s.Equal([]DueStatus{s.dueBulls(firstRun)}, out.DueStatuses)
	})
}

func (s *ActivationTestSuite) statusResolveInput(data *character.Data) *Input {
	action, definition := s.statusInput(data, tonicItem, firstRun)
	machine, err := NewAction(action)
	s.Require().NoError(err)

	return &Input{Game: rulebookGame(),
		World:        s.fighterOnlyWorld(),
		Participants: []Participant{{Character: data}},
		Machine:      machine,
		Cost:         &Cost{PayerID: activationFighterID, Profile: definition.Cost, Turn: &Turn{Number: 1, Speed: 30}},
		Capabilities: s.statusCapabilities(),
	}
}

// A status is due only to somebody in the run: nobody who is not in it is told
// a status is owed.
func (s *ActivationTestSuite) TestAStatusIsNotDueToSomeoneWhoIsNotInTheRun() {
	data := s.holder(s.tonic(tonicItem, 2))
	in := s.statusResolveInput(data)
	paid, err := Resolve(s.ctx, in)
	s.Require().NoError(err)
	s.Require().Len(dueOf(paid), 1, "the user in the run is owed the status")

	action, _ := s.statusInput(data, tonicItem, firstRun)
	action.AttackerID = "nobody-here"
	machine, err := NewAction(action)
	s.Require().NoError(err)
	in = s.statusResolveInput(data)
	in.Machine = machine
	in.Cost = nil

	out, err := Resolve(s.ctx, in)

	s.Require().ErrorIs(err, ErrBadAction)
	s.Nil(out)
	s.Empty(dueOf(out))
}
