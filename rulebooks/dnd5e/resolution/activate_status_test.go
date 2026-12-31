// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/core"
	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/features"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resources"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// ActivateStatusTestSuite drives activations and an effect on its user on
// the statuses path: the hero uses something, the ally may receive it, and
// the cleric holds marker so every call is on the statuses path.
type ActivateStatusTestSuite struct {
	suite.Suite

	ctx      context.Context
	scenes   *CourierTestSuite
	fixtures *ActivationTestSuite
}

func TestActivateStatusSuite(t *testing.T) {
	suite.Run(t, new(ActivateStatusTestSuite))
}

func (s *ActivateStatusTestSuite) SetupTest() {
	s.ctx = context.Background()
	s.scenes = &CourierTestSuite{}
	s.scenes.SetT(s.T())
	s.scenes.SetupTest()
	s.scenes.game = s.scenes.gameOf(castStatusSite)
	s.fixtures = &ActivationTestSuite{}
	s.fixtures.SetT(s.T())
	s.fixtures.SetupTest()
}

// scene is hero (the sheet given, holding held), the ally and the cleric
// holding marker.
func (s *ActivateStatusTestSuite) scene(hero *character.Data, held ...status.Data) []Participant {
	hero.Statuses = held
	return []Participant{{Character: hero}, s.scenes.member(allyID), s.scenes.member(courierClericID, status.Data{ID: "marker"})}
}

// resolve resolves machine over cast with roller and cost, the courier
// suite's capabilities and game.
func (s *ActivateStatusTestSuite) resolve(machine Machine, roller dice.Roller, cost *Cost, cast ...Participant) (*Output, error) {
	return Resolve(s.ctx, &Input{
		World: s.scenes.world(), Participants: cast, Machine: machine, Game: s.scenes.game, Cost: cost,
		Capabilities: encounter.Capabilities{
			Initiative: orderAsGiven{}, Driver: passDriver{}, Participation: everyoneParticipates{},
			Sight: everyoneSeesTheWholeMap{}, Equipment: noHandsAreObserved{}, HeldStatuses: noHandsAreObserved{},
			Sheets: noSheetsAsked{}, Roller: roller, Actors: Actors,
		},
	})
}

// activate is one activation of ability by the hero, at target.
func (s *ActivateStatusTestSuite) activate(ability *core.Ref, target string, roller dice.Roller, cast ...Participant) (*Output, error) {
	ref := *ability
	machine, err := NewActivation(&ActivationInput{MemberID: heroID, Ability: &ref, TargetID: target, Roller: roller,
		ApplicationID: useLink})
	s.Require().NoError(err)
	return s.resolve(machine, roller, nil, cast...)
}

// useLink is the link the caller names for an activation's giving.
const useLink = "use-1"

// holds is what out wrote back for id, by status id → link.
func (s *ActivateStatusTestSuite) holds(out *Output, id string) map[string]string {
	return links(statusesOf(out, id))
}

func (s *ActivateStatusTestSuite) TestDodgeAndDisengageGiveTheirStatusAndNoCondition() {
	for _, use := range []struct {
		ability *core.Ref
		want    string
	}{
		{refs.CombatAbilities.Dodge(), "dodging"}, {refs.CombatAbilities.Disengage(), "disengaging"},
	} {
		ability, want := use.ability, use.want
		s.Run(want, func() {
			out, err := s.activate(ability, "", facedRoller{d20: 20, other: 1}, s.scene(s.fixtures.barbarian(2))...)
			s.Require().NoError(err)
			s.Equal(map[string]string{want: useLink}, s.holds(out, heroID))
			sheet := dirty(out, heroID)
			s.Require().NotNil(sheet)
			s.Equal(0, sheet.ActionEconomy.ActionsRemaining, "the action is paid from the sheet's economy")
			outcome, ok := out.Outcome.(ActivationOutcome)
			s.Require().True(ok)
			s.Contains(appliedRefs(outcome), status.RefOf(want).String(), "the outcome tells the status given")
		})
	}
}

// TestTheBaseHideIsRefusedOnTheActivationPath: the Hide action's giving
// carries Hide's check (rpg-project#2027), a part this path does not read,
// so the base Hide is refused by name before the charge, nothing spent,
// rather than given unchecked; it is used from its description, where the
// effect machine makes the check (rpg-project#2033).
func (s *ActivateStatusTestSuite) TestTheBaseHideIsRefusedOnTheActivationPath() {
	roller := facedRoller{d20: 20, other: 1}
	machine, err := NewActivation(&ActivationInput{MemberID: heroID, Ability: refs.CombatAbilities.Hide(),
		ObserverPassivePerceptions: []int{30}, Roller: roller})
	s.Require().NoError(err)

	cast := s.scene(s.fixtures.barbarian(2))
	before := *cast[0].Character.ActionEconomy

	out, err := s.resolve(machine, roller, nil, cast...)

	s.Require().ErrorIs(err, ErrBadActivation)
	s.Contains(err.Error(), `the part "test", which the activation path does not read`)
	s.Nil(out, "nothing is written")
	s.Equal(before, *cast[0].Character.ActionEconomy, "nothing is charged")
}

func (s *ActivateStatusTestSuite) TestHelpLandsOnTheAllyTheHeroHelps() {
	out, err := s.activate(refs.CombatAbilities.Help(), allyID, dice.NewRoller(), s.scene(s.fixtures.barbarian(2))...)
	s.Require().NoError(err)
	s.Equal(map[string]string{"helped": useLink}, s.holds(out, allyID))
	found, ok := status.Find(statusesOf(out, allyID), "helped")
	s.Require().True(ok)
	s.Equal(heroID, found.With[status.GiverHole], "the helper is its giver")
}

func (s *ActivateStatusTestSuite) TestRecklessAttackIsItsUsersOwn() {
	hero := s.fixtures.barbarian(2)
	reckless, err := json.Marshal(features.RecklessAttackData{
		Ref: refs.Features.RecklessAttack(), ID: heroID + "-reckless", Name: "Reckless Attack", CharacterID: heroID,
	})
	s.Require().NoError(err)
	hero.Features = append(hero.Features, reckless)
	out, err := s.activate(refs.Features.RecklessAttack(), "", dice.NewRoller(), s.scene(hero)...)
	s.Require().NoError(err)
	s.Equal(map[string]string{"reckless_attack": useLink}, s.holds(out, heroID))
}

// TestPatientDefenseSpendsKiAndGivesDodging: Patient Defense runs its own
// activate on the feature path: a ki point and the bonus action are spent
// on the sheet, and dodging lands on its user under the link.
func (s *ActivateStatusTestSuite) TestPatientDefenseSpendsKiAndGivesDodging() {
	out, err := s.activate(refs.Features.PatientDefense(), "", dice.NewRoller(), s.scene(s.fixtures.monk(2))...)
	s.Require().NoError(err)
	s.Equal(map[string]string{"dodging": useLink}, s.holds(out, heroID))
	sheet := dirty(out, heroID)
	s.Equal(1, sheet.Resources[resources.Ki].Current, "the ki point is spent")
	s.Equal(0, sheet.ActionEconomy.BonusActionsRemaining, "and the bonus action")
}

// TestStepOfTheWindsDisengageIsPaidAtTheDoorAndGivesDisengaging: Step of
// the Wind is used from its option (rpg-toolkit#3171). The monk's sheet
// compiles its Disengage option; resolved at the door, the ki point and the
// bonus action are paid there and disengaging lands on her under the link.
// The feature path refuses it (TestTheFeaturePathRefusesStepOfTheWind).
func (s *ActivateStatusTestSuite) TestStepOfTheWindsDisengageIsPaidAtTheDoorAndGivesDisengaging() {
	monk := s.fixtures.monk(2)
	sheet, err := character.Load(s.ctx, monk)
	s.Require().NoError(err)
	option, err := sheet.AbilityOptionDefinition(&character.AbilityOptionInput{
		Ref: *refs.Features.StepOfTheWind(), Option: "disengage",
	})
	s.Require().NoError(err)
	machine, err := NewAction(&ActionInput{Definition: *option.Definition, AttackerID: heroID, StatusApplicationID: useLink})
	s.Require().NoError(err)
	cost := &Cost{PayerID: heroID, Profile: option.Definition.Cost, Turn: &Turn{Number: 1, Speed: 30}}

	out, err := s.resolve(machine, dice.NewRoller(), cost, s.scene(monk)...)
	s.Require().NoError(err)
	s.Equal(map[string]string{"disengaging": useLink}, s.holds(out, heroID))
	paid := dirty(out, heroID)
	s.Equal(1, paid.Resources[resources.Ki].Current, "the ki point is spent at the door")
	s.Equal(0, paid.ActionEconomy.BonusActionsRemaining, "and the bonus action")
}

// TestTheFeaturePathRefusesStepOfTheWind: asked to run itself, Step of the
// Wind refuses in the rulebook's words, and nothing is spent or given.
func (s *ActivateStatusTestSuite) TestTheFeaturePathRefusesStepOfTheWind() {
	monk := s.fixtures.monk(2)
	out, err := s.activate(refs.Features.StepOfTheWind(), "", dice.NewRoller(), s.scene(monk)...)
	s.Require().ErrorIs(err, ErrActivationRefused)
	s.Contains(err.Error(), "this ability is used from its description")
	s.Nil(out, "nothing comes back to save")
	s.Equal(2, monk.Resources[resources.Ki].Current, "the ki is untouched")
}

// bard is the hero as a bard with Bardic Inspiration and two uses of it. Her
// Charisma is 14, so the rulebook's row sizes the pool at two (its modifier,
// at least one) and the saved count is hers.
func (s *ActivateStatusTestSuite) bard() *character.Data {
	bard := s.fixtures.barbarian(0)
	bard.ClassID = classes.Bard
	bard.AbilityScores[abilities.CHA] = 14
	inspiration, err := json.Marshal(features.BardicInspirationData{
		Ref: refs.Features.BardicInspiration(), ID: heroID + "-inspiration", Name: "Bardic Inspiration",
	})
	s.Require().NoError(err)
	bard.Features = []json.RawMessage{inspiration}
	bard.Resources = map[coreResources.ResourceKey]character.RecoverableResourceData{
		resources.Inspiration: {Current: 2, Maximum: 2},
	}
	return bard
}

// TestASecondBardicInspirationToAnInspiredCreatureIsRefusedBeforeItIsPaid:
// the ally still holds the bard's first inspiration; a second giving to
// her is refused in the rulebook's words, "already inspired", before the
// bard pays: nothing is written back, so no use and no bonus action is
// spent. Another inspired by someone else is refused alike: whoever gave
// it.
func (s *ActivateStatusTestSuite) TestASecondBardicInspirationToAnInspiredCreatureIsRefusedBeforeItIsPaid() {
	first, err := s.activate(refs.Features.BardicInspiration(), allyID, dice.NewRoller(), s.scene(s.bard())...)
	s.Require().NoError(err)
	inspired, ok := status.Find(statusesOf(first, allyID), "inspired")
	s.Require().True(ok)

	for _, held := range []status.Data{inspired, {ID: "inspired", Link: "other-1", With: map[string]any{
		status.GiverHole: courierClericID, "die": inspired.With["die"],
	}}} {
		cast := s.scene(s.bard())
		cast[1] = s.scenes.member(allyID, held)
		out, err := s.activate(refs.Features.BardicInspiration(), allyID, dice.NewRoller(), cast...)
		s.Require().ErrorIs(err, ErrActivationRefused)
		s.ErrorContains(err, "already inspired")
		s.Nil(out, "refused before the bard pays: nothing is written back")
	}
}

func (s *ActivateStatusTestSuite) TestBardicInspirationLandsOnAnotherCreatureWithItsDie() {
	bard := s.bard()
	out, err := s.activate(refs.Features.BardicInspiration(), allyID, dice.NewRoller(), s.scene(bard)...)
	s.Require().NoError(err)
	s.Equal(map[string]string{"inspired": useLink}, s.holds(out, allyID), "the creature inspired holds it, never the bard")
	s.NotContains(s.holds(out, heroID), "inspired")
	found, ok := status.Find(statusesOf(out, allyID), "inspired")
	s.Require().True(ok)
	s.Equal(heroID, found.With[status.GiverHole])
	s.NotEmpty(found.With["die"], "with its die")
	s.Equal(1, dirty(out, heroID).Resources[resources.Inspiration].Current, "a use is spent")
}

// rage is the hero's own Rage from her sheet, at the door, under link.
func (s *ActivateStatusTestSuite) rage(hero *character.Data, link string, held ...status.Data) (*Output, error) {
	definition := s.fixtures.herRageDescription(hero)
	machine, err := NewAction(&ActionInput{Definition: *definition, AttackerID: heroID, StatusApplicationID: link})
	if err != nil {
		return nil, err
	}
	cost := &Cost{PayerID: heroID, Profile: definition.Cost, Turn: &Turn{Number: 1, Speed: 30}}
	return s.resolve(machine, dice.NewRoller(), cost, s.scene(hero, held...)...)
}

func (s *ActivateStatusTestSuite) TestRageGivesRagingUnderItsLinkAndIsRefusedWhileRaging() {
	out, err := s.rage(s.fixtures.barbarian(2), "rage-1")
	s.Require().NoError(err)
	s.Equal(map[string]string{"raging": "rage-1"}, s.holds(out, heroID))
	sheet := dirty(out, heroID)
	s.Equal(1, sheet.Resources[resources.RageCharges].Current, "a charge is spent at the door")
	s.Equal(0, sheet.ActionEconomy.BonusActionsRemaining, "and the bonus action")
	s.Empty(out.DueStatuses, "the courier gave it; nothing is owed")
	found, _ := status.Find(statusesOf(out, heroID), "raging")
	s.EqualValues(2, found.With["damage_bonus"])

	_, err = s.rage(s.fixtures.barbarian(2), "rage-2", statusesOf(out, heroID)...)
	s.Require().ErrorIs(err, ErrActivationRefused, "refused while raging")
	s.Contains(err.Error(), "already raging", "the rulebook's own words (features.RefuseHeldStatuses)")
}

func (s *ActivateStatusTestSuite) TestRageNamesItsLink() {
	_, err := s.rage(s.fixtures.barbarian(2), "")
	s.Require().ErrorIs(err, ErrBadAction)
}

// appliedRefs is the ref of every condition-applied effect outcome tells.
func appliedRefs(outcome ActivationOutcome) []string {
	var got []string
	for _, e := range outcome.Effects {
		if e.Kind == EffectStatusGiven {
			got = append(got, e.Ref)
		}
	}
	return got
}

func (s *ActivateStatusTestSuite) TestAnActivationGivesUnderTheLinkItNames() {
	machine, err := NewActivation(&ActivationInput{
		MemberID: heroID, Ability: refs.CombatAbilities.Dodge(), Roller: dice.NewRoller(), ApplicationID: "dodge-1",
	})
	s.Require().NoError(err)
	out, err := s.resolve(machine, dice.NewRoller(), nil, s.scene(s.fixtures.barbarian(2))...)
	s.Require().NoError(err)
	s.Equal(map[string]string{"dodging": "dodge-1"}, s.holds(out, heroID))
}
