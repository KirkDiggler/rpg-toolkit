// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/core"
	coreCombat "github.com/KirkDiggler/rpg-toolkit/core/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/armor"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/features"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster/monsters"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/skills"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// effect_check_test.go: a described effect with a check gate makes its
// check on the courier's test road before it lands (rpg-project#2025).
// Door: Resolve, with a hand-built description carrying the gate and the
// payment a session sends. The world is the placed room; with pack set,
// the hero and the cleric are monsters of one faction, hostile to the ally.
//
// Sheets: every member is the test barbarian (Dexterity 14, so Stealth +2;
// no skill proficiencies). A watcher's Wisdom is set to give its passive
// Perception: 14 is passive 12, 20 is passive 15.

// gateSite holds a marker, so a call is on the statuses path.
const gateSite = `{"marker": {"again": "stack"},
  "sure": {"again": "replace", "effects": [{"on": ["check"], "do": [{"kind": "mode", "toward": "advantage"}]}]},
  "doomed": {"again": "replace", "effects": [{"on": ["check"], "do": [{"kind": "auto_fail"}]}]}}`

// asleepDoc is a world status that takes noticing away.
const asleepDoc = `{"name":"Asleep","changes":[{"cannot":["move","act","notice","speak"]}],"maintenance":[{"ends_on":"rest"}],"again":"refused"}`

// hideLink is the application a hide's hidden is given under.
const hideLink = "hide-1"

// CheckGateTestSuite runs gated descriptions through the effect door.
type CheckGateTestSuite struct {
	strikeScenes
	// wall, when set, is authored into the placed room.
	wall *encounter.BoundaryData
	// places stand in the call, on areas standing in the room.
	places []Place
	areas  []encounter.SightAreaData
	// sight is how the members see; the whole map unless a test says.
	sight encounter.Sight
}

// lightPlacesSee is everyone seeing the whole map through every place: a
// host whose places only lightly obscure, so none takes sight away
// ([encounter.Veils]).
type lightPlacesSee struct{ everyoneSeesTheWholeMap }

func (lightPlacesSee) Veils(_ []encounter.MemberID, places []string) (map[string]encounter.PlaceVeil, error) {
	out := make(map[string]encounter.PlaceVeil, len(places))
	for _, p := range places {
		out[p] = encounter.PlaceVeil{}
	}
	return out, nil
}

func TestCheckGateSuite(t *testing.T) {
	suite.Run(t, new(CheckGateTestSuite))
}

func (s *CheckGateTestSuite) SetupTest() {
	s.strikeScenes.SetupTest()
	s.game = s.worldGameOf(gateSite, map[string]string{"asleep": asleepDoc,
		thinSmokeID: `{"name":"Thin smoke","obscures":"light","maintenance":[{"ends_on":"doused"}]}`})
	s.wall = nil
	s.places = nil
	s.areas = nil
	s.sight = everyoneSeesTheWholeMap{}
}

// hideAgainst is a Hide-shaped description: a bonus action; Stealth
// against against; hidden on its user on a pass.
func hideAgainst(against combatActions.CheckAgainst) *combatActions.Definition {
	return &combatActions.Definition{
		Ref:  core.Ref{Module: "example", Type: "features", ID: "hide"},
		Name: "Hide",
		Cost: &combat.SpendProfile{Slots: map[coreCombat.ActionType]int{coreCombat.ActionBonus: 1}},
		Effect: &combatActions.EffectProfile{
			To:     combatActions.EffectSelf,
			Status: &combatActions.StatusGiving{ID: "hidden"},
			Test:   &combatActions.EffectTest{Check: &combatActions.CheckGate{Skill: skills.Stealth, Against: against}},
		},
	}
}

// againstWatchers is a passive Perception of everyone watching.
func againstWatchers() combatActions.CheckAgainst {
	return combatActions.CheckAgainst{Passive: &combatActions.PassiveScore{Skill: skills.Perception, Of: combatActions.CheckOfWatchers}}
}

// watcher is id as a member whose Wisdom is wis, holding held.
func (s *CheckGateTestSuite) watcher(id string, wis int, held ...status.Data) Participant {
	p := s.member(id, append([]status.Data{{ID: "marker"}}, held...)...)
	p.Character.AbilityScores[abilities.WIS] = wis
	return p
}

// fighting is p in its first turn of a fight, a fresh economy to pay from.
func fighting(p Participant) Participant {
	p.Character.ActionEconomy = &character.ActionEconomyData{
		TurnNumber: 1, ActionsRemaining: 1, BonusActionsRemaining: 1, ReactionsRemaining: 1, MovementRemaining: 30,
	}
	return p
}

// world is the placed room, with s.wall authored into it when set.
func (s *CheckGateTestSuite) world() encounter.EncounterData {
	w := s.placedWorld()
	if s.wall != nil {
		withWall(s.T(), &w, *s.wall)
	}
	w.SightAreas = s.areas
	return w
}

// use resolves d used by actor over cast, the roller scripted with faces,
// paid with d's price by actor, chooser answering its offers.
func (s *CheckGateTestSuite) use(d *combatActions.Definition, actor string, faces []int, chooser StatusChooser, cast ...Participant) (*Output, error) {
	s.roller.faces = faces
	machine, err := NewAction(&ActionInput{Definition: *d, AttackerID: actor, StatusApplicationID: hideLink, Roller: s.roller, Chooser: chooser})
	if err != nil {
		return nil, err
	}
	return s.addressed(cast)(Resolve(s.ctx, &Input{
		World: s.world(), Participants: cast, Places: s.places, Machine: machine, Game: s.game,
		Cost: &Cost{PayerID: actor, Profile: combatActions.CloneSpendProfile(d.Cost), Turn: &Turn{Number: 1, Speed: 30}},
		Capabilities: encounter.Capabilities{
			Initiative: orderAsGiven{}, Driver: passDriver{}, Participation: everyoneParticipates{},
			Sight: s.sight, Equipment: noHandsAreObserved{}, HeldStatuses: noHandsAreObserved{},
			Sheets: noSheetsAsked{}, Roller: s.roller, Actors: Actors,
		},
	}))
}

// watched is the ally hiding from the hero (passive 12) and the cleric
// (passive 15), both off its side (hostile) and in sight.
func (s *CheckGateTestSuite) watched() []Participant {
	s.pack = true
	return []Participant{fighting(s.member(allyID, status.Data{ID: "marker"})), s.watcher(heroID, 14), s.watcher(courierClericID, 20)}
}

// made is out's check, required.
func (s *CheckGateTestSuite) made(out *Output) *CheckMade {
	o, ok := out.Outcome.(ActivationOutcome)
	s.Require().True(ok, "an activation outcome, not %T", out.Outcome)
	s.Require().NotNil(o.Check, "the gate's check is told")
	return o.Check
}

// verdicts is each verdict as watcher → [dc, beaten (1/0)].
func verdicts(m *CheckMade) [][3]any {
	var out [][3]any
	for _, v := range m.Against {
		out = append(out, [3]any{v.Watcher, v.DC, v.Beaten})
	}
	return out
}

// TestAGatedHideBeatsEveryWatcherAndGivesHidden: 15 + 2 = 17 beats both
// watchers (12 and 15): hidden is given, two verdicts beaten, the bonus
// action spent.
func (s *CheckGateTestSuite) TestAGatedHideBeatsEveryWatcherAndGivesHidden() {
	out, err := s.use(hideAgainst(againstWatchers()), allyID, []int{15}, nil, s.watched()...)
	s.Require().NoError(err)
	m := s.made(out)
	s.Equal(allyID, m.Checker)
	s.Equal(skills.Stealth, m.Skill)
	s.Equal(15, m.Roll)
	s.Equal(17, m.Total)
	s.Equal([][3]any{{courierClericID, 15, true}, {heroID, 12, true}}, verdicts(m), "sorted by id")
	s.True(m.Passed)
	s.Contains(heldIDs(out, allyID), "hidden")
	s.Equal(0, sheetOf(out, allyID).ActionEconomy.BonusActionsRemaining, "the bonus action is spent")
}

// TestAGatedHideThatMissesOneWatcherGivesNothingAndStillCosts: 12 + 2 = 14
// beats 12 and not 15. Nothing is given, the price is spent.
func (s *CheckGateTestSuite) TestAGatedHideThatMissesOneWatcherGivesNothingAndStillCosts() {
	out, err := s.use(hideAgainst(againstWatchers()), allyID, []int{12}, nil, s.watched()...)
	s.Require().NoError(err)
	m := s.made(out)
	s.Equal(14, m.Total)
	s.Equal([][3]any{{courierClericID, 15, false}, {heroID, 12, true}}, verdicts(m))
	s.False(m.Passed)
	s.NotContains(heldIDs(out, allyID), "hidden", "a fail gives nothing")
	s.Equal(0, sheetOf(out, allyID).ActionEconomy.BonusActionsRemaining, "the price is spent either way")
	o := out.Outcome.(ActivationOutcome)
	s.Empty(o.Effects, "nothing landed")
}

// TestAWatcherMeetingTheTotalIsBeaten: 13 + 2 = 15 meets passive 15.
func (s *CheckGateTestSuite) TestAWatcherMeetingTheTotalIsBeaten() {
	out, err := s.use(hideAgainst(againstWatchers()), allyID, []int{13}, nil, s.watched()...)
	s.Require().NoError(err)
	m := s.made(out)
	s.Equal([][3]any{{courierClericID, 15, true}, {heroID, 12, true}}, verdicts(m))
	s.True(m.Passed)
}

// TestAWatcherIsOffTheUsersSideAndSeesTheUser: the hero hides, the cleric
// beside her (her packmate, on her side, who sees her) and the ally (not on
// her side). The ally in sight is the one watcher; the cleric is no
// watcher, nor is the hero; with a wall between the hero and the ally,
// nobody watches.
func (s *CheckGateTestSuite) TestAWatcherIsOffTheUsersSideAndSeesTheUser() {
	s.pack = true
	cast := func() []Participant {
		return []Participant{fighting(s.member(heroID, status.Data{ID: "marker"})), s.watcher(allyID, 14), s.watcher(courierClericID, 20)}
	}
	out, err := s.use(hideAgainst(againstWatchers()), heroID, []int{10}, nil, cast()...)
	s.Require().NoError(err)
	s.Equal([][3]any{{allyID, 12, true}}, verdicts(s.made(out)), "the one off her side in sight, alone")

	s.wall = &encounter.BoundaryData{
		From: encounter.PositionData{X: 1, Y: 1}, To: encounter.PositionData{X: 1, Y: 2},
		BlocksMovement: true, BlocksLineOfSight: true,
	}
	out, err = s.use(hideAgainst(againstWatchers()), heroID, []int{10}, nil, cast()...)
	s.Require().NoError(err)
	m := s.made(out)
	s.Empty(m.Against, "the wall hides her from the ally")
	s.True(m.Passed)
}

// TestNoWatchersStillRollsAndPasses: everyone is on the ally's side (one
// party), so nobody watches. The check is still
// rolled and its total told (the record a later search reads), and hidden
// is given.
func (s *CheckGateTestSuite) TestNoWatchersStillRollsAndPasses() {
	cast := []Participant{fighting(s.member(allyID, status.Data{ID: "marker"})), s.watcher(heroID, 14), s.watcher(courierClericID, 20)}
	out, err := s.use(hideAgainst(againstWatchers()), allyID, []int{3}, nil, cast...)
	s.Require().NoError(err)
	m := s.made(out)
	s.Equal(5, m.Total)
	s.Empty(m.Against)
	s.True(m.Passed)
	s.Contains(heldIDs(out, allyID), "hidden")
}

// TestAGateAgainstADCPassesAtTheDC: against DC 15, 12 + 2 = 14 fails and
// gives nothing; 13 + 2 = 15 passes and gives. The DC is told; there are
// no verdicts.
func (s *CheckGateTestSuite) TestAGateAgainstADCPassesAtTheDC() {
	d := hideAgainst(combatActions.CheckAgainst{DC: 15})
	for _, tc := range []struct {
		face   int
		passed bool
	}{{12, false}, {13, true}} {
		cast := []Participant{fighting(s.member(allyID, status.Data{ID: "marker"})), s.member(heroID), s.member(courierClericID)}
		out, err := s.use(d, allyID, []int{tc.face}, nil, cast...)
		s.Require().NoError(err)
		m := s.made(out)
		s.Equal(15, m.DC)
		s.Empty(m.Against)
		s.Equal(tc.passed, m.Passed, "face %d", tc.face)
		if tc.passed {
			s.Contains(heldIDs(out, allyID), "hidden")
		} else {
			s.NotContains(heldIDs(out, allyID), "hidden")
		}
	}
}

// TestAWatcherWhoCannotNoticeHasNoPassive: the cleric holds asleep,
// which takes noticing away: her passive Perception is 0, as her statuses
// leave it, and 2 + 2 = 4 beats her.
func (s *CheckGateTestSuite) TestAWatcherWhoCannotNoticeHasNoPassive() {
	s.pack = true
	cast := []Participant{fighting(s.member(allyID, status.Data{ID: "marker"})), s.watcher(heroID, 14), s.watcher(courierClericID, 20, status.Data{ID: "asleep"})}
	out, err := s.use(hideAgainst(againstWatchers()), allyID, []int{2}, nil, cast...)
	s.Require().NoError(err)
	m := s.made(out)
	s.Require().Len(m.Against, 2)
	s.Equal(CheckVerdict{Watcher: courierClericID, DC: 0, Beaten: true}, m.Against[0])
}

// TestGuidanceIsOfferedOnAGatedCheck: the ally holds a Guidance die. Taken,
// its d4 (3) joins 12 + 2 and 17 beats both watchers; hidden is given. With
// nobody to answer, the offer is passed over and told, and 14 misses the
// cleric. The gate throws on the one road.
func (s *CheckGateTestSuite) TestGuidanceIsOfferedOnAGatedCheck() {
	guided := status.Data{ID: "guided"}
	cast := func() []Participant {
		c := s.watched()
		c[0] = fighting(s.member(allyID, status.Data{ID: "marker"}, guided))
		return c
	}
	out, err := s.use(hideAgainst(againstWatchers()), allyID, []int{12, 3}, takesTheChoice{}, cast()...)
	s.Require().NoError(err)
	m := s.made(out)
	s.Equal(17, m.Total, "the die joined")
	s.True(m.Passed)
	s.Contains(heldIDs(out, allyID), "hidden")

	out, err = s.use(hideAgainst(againstWatchers()), allyID, []int{12}, nil, cast()...)
	s.Require().NoError(err)
	s.Require().Len(out.Passed, 1, "the offer nobody answered is told as passed")
	s.False(s.made(out).Passed)
}

// TestTheDieIsNamedAsStealth: the d20's source is the Stealth skill, with
// the checker as its source id, as the check door names it.
func (s *CheckGateTestSuite) TestTheDieIsNamedAsStealth() {
	out, err := s.use(hideAgainst(againstWatchers()), allyID, []int{15}, nil, s.watched()...)
	s.Require().NoError(err)
	m := s.made(out)
	s.Require().NotNil(m.Calculation)
	s.Require().NotEmpty(m.Calculation.Components)
	die := m.Calculation.Components[0].Source
	s.Equal(refs.Skills.Stealth().String(), die.Ref.String())
	s.Equal(allyID, die.SourceID)
}

// TestAGateRefusedBeforeTheChargeSpendsNothing: a gate against a passive
// score other than Perception is not read yet, and a watcher off the map
// cannot be asked whether it watches. Each is refused before the door
// charges: the bonus action is kept.
func (s *CheckGateTestSuite) TestAGateRefusedBeforeTheChargeSpendsNothing() {
	insight := hideAgainst(combatActions.CheckAgainst{Passive: &combatActions.PassiveScore{Skill: skills.Insight, Of: combatActions.CheckOfWatchers}})
	cast := s.watched()
	out, err := s.use(insight, allyID, []int{15}, nil, cast...)
	s.Require().ErrorIs(err, ErrBadAction)
	s.Contains(err.Error(), "passive")
	s.Nil(out)
	s.Equal(1, cast[0].Character.ActionEconomy.BonusActionsRemaining, "nothing is charged")

	s.off[heroID] = true
	cast = s.watched()
	out, err = s.use(hideAgainst(againstWatchers()), allyID, []int{15}, nil, cast...)
	s.Require().ErrorIs(err, ErrBadWorld, "a member the world cannot be asked about refuses the use")
	s.Contains(err.Error(), "the world cannot tell whether")
	s.Nil(out)
	s.Equal(1, cast[0].Character.ActionEconomy.BonusActionsRemaining, "nothing is charged")
}

// TestANamedAbilityCarryingATestIsRunWithItsCheck: Second Wind as the
// rulebook describes it (DescribeFromRef), given a check against DC 15 the
// rulebook does not yet hand out. It is run with its check, never without:
// a fail heals nothing, a pass heals.
func (s *CheckGateTestSuite) TestANamedAbilityCarryingATestIsRunWithItsCheck() {
	d, err := features.DescribeFromRef(&features.DescribeFromRefInput{
		Ref: *refs.Features.SecondWind(), Parameters: json.RawMessage(`{"level": 1}`),
		Giver: dnd5eEvents.RollSource{
			Ref: &core.Ref{Module: "example", Type: "items", ID: "second_wind_ring"}, Name: "Second Wind ring", Label: "Ring level", SourceID: "ring-17",
		},
	})
	s.Require().NoError(err)
	s.Require().NotNil(d.Effect)
	s.Require().NotNil(d.Effect.Healing)
	d.Effect.Test = &combatActions.EffectTest{Check: &combatActions.CheckGate{Skill: skills.Athletics, Against: combatActions.CheckAgainst{DC: 15}}}
	for _, tc := range []struct {
		faces  []int
		passed bool
	}{{[]int{2}, false}, {[]int{15, 4}, true}} {
		hurt := fighting(s.member(allyID, status.Data{ID: "marker"}))
		hurt.Character.HitPoints = 5
		hurt.Character.Resources = nil
		cost := combatActions.CloneSpendProfile(d.Cost)
		cost.Pools = nil
		free := *d
		free.Cost = cost
		out, err := s.use(&free, allyID, tc.faces, nil, hurt, s.member(heroID), s.member(courierClericID))
		s.Require().NoError(err)
		s.Equal(tc.passed, s.made(out).Passed)
		if tc.passed {
			s.Greater(sheetOf(out, allyID).HitPoints, 5, "a pass heals")
		} else {
			s.Equal(5, sheetOf(out, allyID).HitPoints, "a fail heals nothing")
		}
	}
}

// TestTheRunnerReadsOnlyThePartsItKnows: the guard walks an effect's parts
// and refuses one it was not taught, by name, so a part the rulebook adds
// later fails closed. A test with no arm the runner reads is refused too.
func TestTheRunnerReadsOnlyThePartsItKnows(t *testing.T) {
	require.NoError(t, readsEffectParts(combatActions.EffectProfile{
		To: combatActions.EffectSelf, Status: &combatActions.StatusGiving{ID: "hidden"},
		Test: &combatActions.EffectTest{Check: &combatActions.CheckGate{Skill: skills.Stealth, Against: combatActions.CheckAgainst{DC: 10}}},
	}, []combatActions.EffectPart{combatActions.EffectPartStatus, combatActions.EffectPartTest}))

	err := readsEffectParts(combatActions.EffectProfile{To: combatActions.EffectSelf}, []combatActions.EffectPart{"aura"})
	require.ErrorIs(t, err, ErrBadAction)
	require.Contains(t, err.Error(), `"aura"`)

	err = readsEffectParts(combatActions.EffectProfile{To: combatActions.EffectSelf, Test: &combatActions.EffectTest{}},
		[]combatActions.EffectPart{combatActions.EffectPartTest})
	require.ErrorIs(t, err, ErrBadAction)
}

// TestThinSmokeDimsEveryWatchersNotice: the ally hides standing in thin
// smoke, which takes nobody's sight (the host's veils say so). Each watcher's passive notice of her is dimmed by the rulebook's
// shift (12 and 15 fall to 7 and 10), and each verdict names the smoke: 8 +
// 2 = 10 beats both. The sneak's rule ([noticeDimmed]), reused.
func (s *CheckGateTestSuite) TestThinSmokeDimsEveryWatchersNotice() {
	s.areas = []encounter.SightAreaData{circleArea(encounter.SightAreaInput{ID: hazeID, SourceID: hazeID, Name: "Haze",
		Cells: []spatial.Position{{X: 0, Y: 2}}})}
	s.places = []Place{smokePlace(hazeID, thinSmokeID)}
	s.sight = lightPlacesSee{}
	out, err := s.use(hideAgainst(againstWatchers()), allyID, []int{8}, nil, s.watched()...)
	s.Require().NoError(err)
	m := s.made(out)
	s.Require().Len(m.Against, 2)
	for i, dc := range []int{10, 7} {
		v := m.Against[i]
		s.Equal(dc, v.DC, v.Watcher)
		s.Require().NotNil(v.Dimmed, v.Watcher)
		s.Equal("Thin smoke", v.Dimmed.Source.Name)
		s.True(v.Beaten)
	}
	s.True(m.Passed)
}

// TestHideInPlateIsAtDisadvantageNamingTheArmour: plate imposes
// disadvantage on Stealth (rpg-project#2043, the sheet's CheckImposed). The
// ally in plate hides with faces 15 then 3, keeps the lower: 3 + 2 = 5,
// which beats neither watcher, so no hidden; the plate is named on the
// die. Catches: the sheet's answer not asked on the gate's road.
func (s *CheckGateTestSuite) TestHideInPlateIsAtDisadvantageNamingTheArmour() {
	cast := s.watched()
	armorWearing(cast[0].Character, armor.Plate)
	out, err := s.use(hideAgainst(againstWatchers()), allyID, []int{15, 3}, nil, cast...)
	s.Require().NoError(err)
	s.Equal(armor.Plate, sheetOf(out, allyID).EquipmentSlots[character.SlotArmor], "precondition: the ally wears plate")
	m := s.made(out)
	s.Equal(3, m.Roll, "two d20s, the lower kept")
	s.Equal(5, m.Total)
	s.False(m.Passed)
	s.NotContains(heldIDs(out, allyID), "hidden", "a fail gives no hidden")
	keep := keepOf(s.T(), m.Calculation)
	s.Require().NotNil(keep)
	s.Equal(dnd5eEvents.KeepDisadvantage, keep.Rule)
	s.Require().Len(keep.Imposed, 1)
	s.Equal("Plate Armor", keep.Imposed[0].Name)
}

// TestAdvantageOnTheCheckCancelsThePlate: the ally in plate also holds
// sure-footed (advantage on its checks); one source each way rolls one
// die, 15 + 2 = 17, and hidden is given.
func (s *CheckGateTestSuite) TestAdvantageOnTheCheckCancelsThePlate() {
	sure := s.watched()
	sure[0].Character.Statuses = append(sure[0].Character.Statuses, status.Data{ID: "sure"})
	alone, err := s.use(hideAgainst(againstWatchers()), allyID, []int{3, 15}, nil, sure...)
	s.Require().NoError(err)
	s.Require().Equal(15, s.made(alone).Roll, "precondition: sure alone rolls two and keeps the higher")

	cast := s.watched()
	armorWearing(cast[0].Character, armor.Plate)
	cast[0].Character.Statuses = append(cast[0].Character.Statuses, status.Data{ID: "sure"})
	out, err := s.use(hideAgainst(againstWatchers()), allyID, []int{15, 3}, nil, cast...)
	s.Require().NoError(err)
	m := s.made(out)
	s.Equal(15, m.Roll, "advantage and disadvantage cancel: one die")
	s.True(m.Passed)
	s.Contains(heldIDs(out, allyID), "hidden")
}

// TestASecondOfferIsPutWhileTheHighestWatcherIsNotBeaten: the ally holds
// Guidance and Bardic Inspiration, and a chooser takes every offer. 10 + 2
// = 12; Guidance's 1 makes 13, short of the cleric's 15, so Inspiration is
// still put and its 6 makes 19, beating both. Catches: the test's DC not
// the highest watcher's, which reads 13 as past it and never puts the
// second offer.
func (s *CheckGateTestSuite) TestASecondOfferIsPutWhileTheHighestWatcherIsNotBeaten() {
	cast := s.watched()
	cast[0] = fighting(s.member(allyID, status.Data{ID: "marker"}, status.Data{ID: "guided"},
		status.Data{ID: "inspired", With: map[string]any{"die": "1d6"}}))
	out, err := s.use(hideAgainst(againstWatchers()), allyID, []int{10, 1, 6}, takeEveryOffer{}, cast...)
	s.Require().NoError(err)
	m := s.made(out)
	s.Equal(19, m.Total, "both dice joined")
	s.True(m.Passed)
	s.Contains(heldIDs(out, allyID), "hidden")
}

// TestANeutralWhoSeesTheUserIsAWatcher: the operator's ruling
// (rpg-project#2051, item 1): anyone not on the hider's side who sees it
// watches, not only the hostile. The ally hides as one of the thieves; the
// hero, of the watch (neutral to the thieves), sees it; the cleric, a
// thief, is on its side and does not watch. Catches: watchers read as the
// hostile only, which leaves nobody watching and passes on any roll.
func (s *CheckGateTestSuite) TestANeutralWhoSeesTheUserIsAWatcher() {
	s.faction = map[string]encounter.FactionID{allyID: "thieves", heroID: "watch", courierClericID: "thieves"}
	cast := []Participant{fighting(s.member(allyID, status.Data{ID: "marker"})), s.watcher(heroID, 14), s.watcher(courierClericID, 20)}
	out, err := s.use(hideAgainst(againstWatchers()), allyID, []int{9}, nil, cast...)
	s.Require().NoError(err)
	m := s.made(out)
	s.Equal(11, m.Total)
	s.Equal([][3]any{{heroID, 12, false}}, verdicts(m), "the neutral hero watches; the thief cleric does not")
	s.False(m.Passed)
}

// TestAMonsterWatchersPassiveIsItsStatBlocks: a wolf (a real stat block,
// passive Perception 13) watches the ally. 10 + 2 = 12 does not beat it;
// 11 + 2 = 13 does. Catches: a monster watcher's sheet not read.
func (s *CheckGateTestSuite) TestAMonsterWatchersPassiveIsItsStatBlocks() {
	s.pack = true
	s.off[courierClericID] = true
	wolf := monsters.NewWolf(heroID)
	s.Require().Equal(13, wolf.PassivePerception(), "precondition: the wolf's passive Perception")
	for face, beaten := range map[int]bool{10: false, 11: true} {
		out, err := s.use(hideAgainst(againstWatchers()), allyID, []int{face}, nil,
			fighting(s.member(allyID, status.Data{ID: "marker"})), Participant{Monster: wolf.ToData()})
		s.Require().NoError(err)
		m := s.made(out)
		s.Equal([][3]any{{heroID, 13, beaten}}, verdicts(m), "face %d", face)
		s.Equal(beaten, m.Passed)
	}
}

// TestAnAutoFailFailsTheCheckOnEitherArm: the ally holds doomed (it fails
// every check). A natural 20 (22) beats both watchers' passives and DC 10,
// and still fails on both arms, beating nobody and giving nothing.
// Catches: a status's auto fail ignored on either arm.
func (s *CheckGateTestSuite) TestAnAutoFailFailsTheCheckOnEitherArm() {
	doomed := func() []Participant {
		c := s.watched()
		c[0] = fighting(s.member(allyID, status.Data{ID: "marker"}, status.Data{ID: "doomed"}))
		return c
	}
	out, err := s.use(hideAgainst(againstWatchers()), allyID, []int{20}, nil, doomed()...)
	s.Require().NoError(err)
	m := s.made(out)
	s.Equal(22, m.Total)
	s.Equal([][3]any{{courierClericID, 15, false}, {heroID, 12, false}}, verdicts(m))
	s.False(m.Passed)
	s.NotContains(heldIDs(out, allyID), "hidden")

	out, err = s.use(hideAgainst(combatActions.CheckAgainst{DC: 10}), allyID, []int{20}, nil, doomed()...)
	s.Require().NoError(err)
	s.False(s.made(out).Passed, "against a DC too")
	s.NotContains(heldIDs(out, allyID), "hidden")
}

// TestAGatedHealIsCheckedAgainstItsWatchers: a heal gated on Stealth
// against the watchers: 12 + 2 = 14 misses the cleric's 15, so it heals
// nothing. Catches: watchers worked out only for a status's gate, which
// leaves a heal's check with nobody to beat.
func (s *CheckGateTestSuite) TestAGatedHealIsCheckedAgainstItsWatchers() {
	d, err := features.DescribeFromRef(&features.DescribeFromRefInput{
		Ref: *refs.Features.SecondWind(), Parameters: json.RawMessage(`{"level": 1}`),
		Giver: dnd5eEvents.RollSource{
			Ref: &core.Ref{Module: "example", Type: "items", ID: "second_wind_ring"}, Name: "Second Wind ring", Label: "Ring level", SourceID: "ring-17",
		},
	})
	s.Require().NoError(err)
	d.Effect.Test = &combatActions.EffectTest{Check: &combatActions.CheckGate{Skill: skills.Stealth, Against: againstWatchers()}}
	cost := combatActions.CloneSpendProfile(d.Cost)
	cost.Pools = nil
	free := *d
	free.Cost = cost
	cast := s.watched()
	cast[0].Character.HitPoints = 5
	cast[0].Character.Resources = nil
	out, err := s.use(&free, allyID, []int{12}, nil, cast...)
	s.Require().NoError(err)
	m := s.made(out)
	s.Equal([][3]any{{courierClericID, 15, false}, {heroID, 12, true}}, verdicts(m))
	s.False(m.Passed)
	s.Equal(5, sheetOf(out, allyID).HitPoints, "a fail heals nothing")
}

// TestTheActivationPathReadsOnlyAStatus: the old activation path gives a
// status and runs no check, so a giving that waits on a test, or carries a
// heal, is refused by name before anything is given (review Minor 4 on
// rpg-toolkit#3214). Catches: a second reader of an effect that never asks
// its parts, landing a tested status unchecked.
func TestTheActivationPathReadsOnlyAStatus(t *testing.T) {
	ref := refs.Features.SecondWind()
	status := &combatActions.StatusGiving{ID: "hidden"}
	if err := activationReadsParts(ref, combatActions.EffectProfile{Status: status}); err != nil {
		t.Fatalf("a status alone is read: %v", err)
	}
	tested := combatActions.EffectProfile{Status: status,
		Test: &combatActions.EffectTest{Check: &combatActions.CheckGate{Skill: skills.Stealth, Against: combatActions.CheckAgainst{DC: 10}}}}
	err := activationReadsParts(ref, tested)
	if !errors.Is(err, ErrBadActivation) || !strings.Contains(err.Error(), string(combatActions.EffectPartTest)) {
		t.Fatalf("a tested giving is refused by its part: %v", err)
	}
}

// TestAMonsterHidesWithItsStatBlocksStealth: a wolf (a real stat block)
// hides from the ally: its die adds the stat block's Stealth. Catches: a
// monster user's sheet not read for its check.
func (s *CheckGateTestSuite) TestAMonsterHidesWithItsStatBlocksStealth() {
	s.pack = true
	s.off[courierClericID] = true
	wolf := monsters.NewWolf(heroID)
	stealth := wolf.GetSkillModifier(skills.Stealth)
	s.Require().NotZero(stealth, "precondition: the wolf has a Stealth modifier")
	out, err := s.use(hideAgainst(againstWatchers()), heroID, []int{10}, nil, Participant{Monster: wolf.ToData()}, s.watcher(allyID, 14))
	s.Require().NoError(err)
	m := s.made(out)
	s.Equal(heroID, m.Checker)
	s.Equal(10+stealth, m.Total)
}

// TestAGateTheRulebookRefusesIsRefusedBeforeTheCharge: gates built in Go
// that hold nothing valid (against nothing, against both arms, against the
// passive scores of an unknown Of word) never reach the check: the
// definition is refused at the door, the bonus action kept. Catches: a
// gate the rulebook would refuse being run.
func (s *CheckGateTestSuite) TestAGateTheRulebookRefusesIsRefusedBeforeTheCharge() {
	for name, against := range unreadableGates() {
		cast := s.watched()
		out, err := s.use(hideAgainst(against), allyID, []int{20}, nil, cast...)
		s.Require().ErrorIs(err, ErrBadAction, name)
		s.Nil(out, name)
		s.Equal(1, cast[0].Character.ActionEconomy.BonusActionsRemaining, "%s: nothing is charged", name)
	}
}

// unreadableGates are gates built in Go that hold nothing valid, by name.
func unreadableGates() map[string]combatActions.CheckAgainst {
	both := againstWatchers()
	both.DC = 10
	return map[string]combatActions.CheckAgainst{
		"nothing": {},
		"both":    both,
		"target":  {Passive: &combatActions.PassiveScore{Skill: skills.Perception, Of: "target"}},
	}
}

// TestTheRunnerSwitchesOnTheArmAndTheWordAndRefusesTheRest: the runner's
// own reads, behind the rulebook's validation, refuse what they do not read
// by name (review Important I on rpg-toolkit#3214): the arm through
// [combatActions.CheckAgainst.Arm] (a gate with no passive score is not, by
// that alone, a DC), and the Of word in the one resolver [watchersOf]
// (any word but watchers is never read as watchers). Both refuse in
// preflight, before the door charges. Catches: a nil passive read as a DC;
// any Of read as watchers.
func TestTheRunnerSwitchesOnTheArmAndTheWordAndRefusesTheRest(t *testing.T) {
	gates := unreadableGates()
	for name, says := range map[string]string{"nothing": "against nothing", "both": "both a DC and a passive score"} {
		m := &effectMachine{definition: hideAgainst(gates[name]), gate: &combatActions.CheckGate{Skill: skills.Stealth, Against: gates[name]}}
		_, _, err := m.watchers(context.Background(), nil)
		if !errors.Is(err, ErrBadAction) || !strings.Contains(err.Error(), says) {
			t.Fatalf("%s: the arm is refused by name: %v", name, err)
		}
	}
	_, err := watchersOf(nil, nil, "target", allyID, "example:features:hide")
	if !errors.Is(err, ErrBadAction) || !strings.Contains(err.Error(), `"target", which this runner does not read`) {
		t.Fatalf("an Of word the runner does not read is refused by name: %v", err)
	}
}

// blindHost is a host whose sight cannot be asked: the world cannot say
// who sees whom.
type blindHost struct{}

// Sight refuses every question.
func (blindHost) Sight([]encounter.MemberID) (map[encounter.MemberID]int, error) {
	return nil, errors.New("the host cannot say how far anyone sees")
}

// TestAWorldThatCannotSayWhoSeesRefusesBeforeTheCharge: the hero watches
// the ally (off its side), and the host cannot say whether he sees her.
// The Hide is refused as the world's (ErrBadWorld, naming the pair), not as
// a bad definition, with the bonus action kept and nothing given. Catches:
// an unknown sight read as unseen, which gives hidden with nobody to beat
// (rpg-project#2050 makes this the refusal that carries the load).
func (s *CheckGateTestSuite) TestAWorldThatCannotSayWhoSeesRefusesBeforeTheCharge() {
	s.sight = blindHost{}
	cast := s.watched()
	out, err := s.use(hideAgainst(againstWatchers()), allyID, []int{20}, nil, cast...)
	s.Require().ErrorIs(err, ErrBadWorld)
	s.NotErrorIs(err, ErrBadAction, "the definition is fine")
	s.Contains(err.Error(), "the world cannot tell whether")
	s.Nil(out)
	s.Equal(1, cast[0].Character.ActionEconomy.BonusActionsRemaining, "nothing is charged")
}

// TestBothActivationReadersOfAGivingAskItsParts: the old activation path
// reads a giving twice, before the price ([activationMachine.givingFirst])
// and at the giving ([activationMachine.statusGive]); each refuses a
// tested giving by name before anything else. No ability the rulebook
// hands out gives a tested status on this path (its givings are fixed
// profiles), so the two readers are asked directly rather than through a
// door (review of rpg-toolkit#3214). Catches: either reader dropping the
// guard.
func TestBothActivationReadersOfAGivingAskItsParts(t *testing.T) {
	m := &activationMachine{ability: refs.Features.SecondWind(), member: heroID}
	tested := combatActions.EffectProfile{Status: &combatActions.StatusGiving{ID: "hidden"},
		Test: &combatActions.EffectTest{Check: &combatActions.CheckGate{Skill: skills.Stealth, Against: combatActions.CheckAgainst{DC: 10}}}}
	if err := m.givingFirst(nil, tested); !errors.Is(err, ErrBadActivation) || !strings.Contains(err.Error(), string(combatActions.EffectPartTest)) {
		t.Fatalf("before the price: %v", err)
	}
	if _, err := m.statusGive(context.Background(), tested); !errors.Is(err, ErrBadActivation) || !strings.Contains(err.Error(), string(combatActions.EffectPartTest)) {
		t.Fatalf("at the giving: %v", err)
	}
}
