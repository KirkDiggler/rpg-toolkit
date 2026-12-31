// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/dice"
	generic "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/damage"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// castStatusSite is the site the statuses-path casts are tested with,
// beside the rulebook (every spell's status comes from there).
//
//	marker   held so a call is on the statuses path; does nothing
//	breaker  when doused, ends its holder's concentrating
//	letgo    when its holder makes a save, ends its holder's concentrating
const castStatusSite = `{
  "marker": {"again": "stack"},
  "breaker": {"again": "replace", "effects": [{"on": ["doused"], "do": [
    {"kind": "end", "status": "concentrating", "to": "holder"}]}]},
  "letgo": {"again": "replace", "effects": [{"on": ["save"], "do": [
    {"kind": "end", "status": "concentrating", "to": "holder"}]}]}
}`

// castStatusDC is the caster's spell save DC in every scene.
const castStatusDC = 13

// CastStatusTestSuite drives casts on the statuses path: the cleric casts,
// the hero and the ally receive.
type CastStatusTestSuite struct {
	suite.Suite

	ctx    context.Context
	scenes *CourierTestSuite
}

func TestCastStatusSuite(t *testing.T) {
	suite.Run(t, new(CastStatusTestSuite))
}

func (s *CastStatusTestSuite) SetupTest() {
	s.ctx = context.Background()
	s.scenes = &CourierTestSuite{}
	s.scenes.SetT(s.T())
	s.scenes.SetupTest()
	s.scenes.game = s.scenes.gameOf(castStatusSite)
}

// castIn is one cast of spell by the cleric under app, at targets with
// option, rolled with roller, over cast.
func (s *CastStatusTestSuite) castIn(
	spell spells.Spell, app string, targets []string, option string, roller dice.Roller, cast ...Participant,
) (*Output, error) {
	return s.castDefined(s.definition(spell), app, targets, option, roller, cast...)
}

// definition is spell's cast content as the cleric casts it, for a test
// to change before [CastStatusTestSuite.castDefined] casts it.
func (s *CastStatusTestSuite) definition(spell spells.Spell) *combatActions.Definition {
	d := spells.CastDefinition(spells.CastDefinitionInput{Spell: spell, SpellSaveDC: castStatusDC, SpellAttackBonus: 5})
	s.Require().NotNil(d, "%s has cast content", spell)
	return d
}

// castDefined is castIn with the content d given whole.
func (s *CastStatusTestSuite) castDefined(
	d *combatActions.Definition, app string, targets []string, option string, roller dice.Roller, cast ...Participant,
) (*Output, error) {
	machine, err := NewAction(&ActionInput{
		ApplicationID: app, Definition: *d, AttackerID: courierClericID,
		TargetIDs: targets, Option: option, Roller: roller, StaleTargetPolicy: StaleTargetRefuse,
	})
	if err != nil {
		return nil, err
	}
	return s.scenes.resolveWith(machine, roller, cast...)
}

// party is the hero, the ally and the cleric, each holding what the
// scene's last output wrote back for them (or what saved says), and the
// cleric holding marker so the call is on the statuses path.
func (s *CastStatusTestSuite) party(out *Output) []Participant {
	cleric := []status.Data{{ID: "marker"}}
	var hero, ally []status.Data
	if out != nil {
		hero, ally, cleric = s.keep(out, heroID, nil), s.keep(out, allyID, nil), s.keep(out, courierClericID, cleric)
	}
	return []Participant{s.scenes.member(heroID, hero...), s.scenes.member(allyID, ally...), caster(s.scenes.member(courierClericID, cleric...))}
}

// keep is what out wrote back for id, or before when it wrote nothing.
func (s *CastStatusTestSuite) keep(out *Output, id string, before []status.Data) []status.Data {
	for _, ch := range out.DirtyCharacters {
		if ch.ID == id {
			return ch.Statuses
		}
	}
	return before
}

// links is id → link of every status held, as written back.
func links(saved []status.Data) map[string]string {
	got := map[string]string{}
	for _, d := range saved {
		got[d.ID] = d.Link
	}
	return got
}

// castOf is out's cast outcome.
func (s *CastStatusTestSuite) castOf(out *Output) CastOutcome {
	cast, ok := out.Outcome.(CastOutcome)
	s.Require().True(ok, "a cast outcome, not %T", out.Outcome)
	return cast
}

// appliedIDs is every status the outcome says landed, by recipient.
func appliedIDs(cast CastOutcome) map[string][]string {
	got := map[string][]string{}
	for _, t := range cast.Targets {
		for _, a := range t.Applied {
			got[a.RecipientID] = append(got[a.RecipientID], a.Ref.ID)
		}
	}
	return got
}

func (s *CastStatusTestSuite) TestBlessGivesThreeTargetsOneLinkAndConcentrationEndsThemAll() {
	out, err := s.castIn(spells.Bless, "bless-1", []string{heroID, allyID, courierClericID}, "", dice.NewRoller(), s.party(nil)...)
	s.Require().NoError(err)

	s.Equal(map[string]string{"blessed": "bless-1"}, links(statusesOf(out, heroID)))
	s.Equal(map[string]string{"blessed": "bless-1"}, links(statusesOf(out, allyID)))
	cleric := statusesOf(out, courierClericID)
	s.Equal(map[string]string{"marker": "", "blessed": "bless-1", status.ConcentratingID: "bless-1", status.SpellLastingID: "bless-1"}, links(cleric))
	s.Equal(status.ConcentratingID, cleric[len(cleric)-1].ID, "concentrating is given last")
	s.Equal(courierClericID, cleric[len(cleric)-1].With[status.GiverHole], "the caster is its giver")
	s.Equal(map[string][]string{heroID: {"blessed"}, allyID: {"blessed"}, courierClericID: {"blessed"}}, appliedIDs(s.castOf(out)))
	for _, d := range statusesOf(out, heroID) {
		s.Equal(courierClericID, d.With[status.GiverHole], "the courier fills the giver")
	}

	party := s.party(out)
	party[2].Character.Statuses = append(party[2].Character.Statuses, status.Data{ID: "breaker"})
	ended, err := s.scenes.resolve(&courierProbe{at: doused(courierClericID)}, party...)
	s.Require().NoError(err)
	s.Empty(links(statusesOf(ended, heroID)), "the hero's blessing ends with the concentration")
	s.Empty(links(statusesOf(ended, allyID)), "and the ally's")
	s.Equal(map[string]string{"marker": "", "breaker": ""}, links(statusesOf(ended, courierClericID)), "and the cleric's own")
}

// held is the With of the status id out wrote back for member, or nil.
func (s *CastStatusTestSuite) with(out *Output, member, id string) map[string]any {
	found, ok := status.Find(statusesOf(out, member), id)
	s.Require().True(ok, "%s holds %s", member, id)
	return found.With
}

// have is what member's id holds in out, its pools.
func (s *CastStatusTestSuite) have(out *Output, member, id string) map[string]int {
	found, ok := status.Find(statusesOf(out, member), id)
	s.Require().True(ok, "%s holds %s", member, id)
	return found.Have
}

func (s *CastStatusTestSuite) TestASecondConcentrationSpellEndsTheFirst() {
	blessed, err := s.castIn(spells.Bless, "bless-1", []string{heroID, allyID}, "", dice.NewRoller(), s.party(nil)...)
	s.Require().NoError(err)

	out, err := s.castIn(spells.ShieldOfFaith, "faith-1", []string{heroID}, "", dice.NewRoller(), s.party(blessed)...)
	s.Require().NoError(err)
	s.Equal(map[string]string{"shield_of_faith": "faith-1"}, links(statusesOf(out, heroID)), "the hero's blessing is gone, the shield stands")
	s.Empty(links(statusesOf(out, allyID)), "the ally's blessing is gone")
	s.Equal(map[string]string{"marker": "", status.ConcentratingID: "faith-1", status.SpellLastingID: "faith-1"}, links(statusesOf(out, courierClericID)),
		"one concentration at a time: the new one replaced the first")
	s.Require().Len(out.ConcentrationBreaks, 1, "the first hold's break is told")
	s.Equal("recast", out.ConcentrationBreaks[0].Reason)
	s.Contains(breakRemoved(out), [3]string{allyID, ref("blessed"), string(status.ReasonConcentrationBroken)},
		"the ally's blessing is told under the break with its own reason: the cast ends the cleric's concentrating, and it lets its link go")
	s.False(endedHas(out, allyID, ref("blessed")), "told once, under the break, not on Ended as well")
}

func (s *CastStatusTestSuite) TestShieldOfFaithLandsOnTheTarget() {
	out, err := s.castIn(spells.ShieldOfFaith, "faith-1", []string{allyID}, "", dice.NewRoller(), s.party(nil)...)
	s.Require().NoError(err)
	s.Equal(map[string]string{"shield_of_faith": "faith-1"}, links(statusesOf(out, allyID)))
	s.Equal(map[string][]string{allyID: {"shield_of_faith"}}, appliedIDs(s.castOf(out)))
}

func (s *CastStatusTestSuite) TestFaerieFireOutlinesWhoFailsTheDexteritySave() {
	d := spells.CastDefinition(spells.CastDefinitionInput{Spell: spells.FaerieFire, SpellSaveDC: castStatusDC})
	machine, err := NewAction(&ActionInput{ApplicationID: "fire-1", Definition: *d, AttackerID: courierClericID,
		AreaMembers: []string{heroID, allyID}, Roller: facedRoller{d20: 2, other: 1}})
	s.Require().NoError(err)
	out, err := s.scenes.resolveWith(machine, facedRoller{d20: 2, other: 1}, s.party(nil)...)
	s.Require().NoError(err)

	s.Equal(map[string]string{"faerie_fire": "fire-1"}, links(statusesOf(out, heroID)))
	s.Equal(map[string]string{"faerie_fire": "fire-1"}, links(statusesOf(out, allyID)))
	cast := s.castOf(out)
	s.Require().NotNil(cast.Targets[0].Save)
	s.False(cast.Targets[0].Save.Succeeded)
	s.Equal(castStatusDC, cast.Targets[0].Save.DC)
	s.Equal("fire-1", links(statusesOf(out, courierClericID))[status.ConcentratingID])
}

func (s *CastStatusTestSuite) TestBaneTakesHoldOnlyOnAFailedSave() {
	out, err := s.castIn(spells.Bane, "bane-1", []string{heroID}, "", facedRoller{d20: 2, other: 1}, s.party(nil)...)
	s.Require().NoError(err)
	s.Equal(map[string]string{"baned": "bane-1"}, links(statusesOf(out, heroID)), "a 2 fails the Charisma save")
	s.Equal("bane-1", links(statusesOf(out, courierClericID))[status.ConcentratingID])

	out, err = s.castIn(spells.Bane, "bane-2", []string{heroID}, "", facedRoller{d20: 20, other: 1}, s.party(nil)...)
	s.Require().NoError(err)
	s.Empty(links(statusesOf(out, heroID)), "a 20 passes it")
	cast := s.castOf(out)
	s.Require().NotNil(cast.Targets[0].Save)
	s.True(cast.Targets[0].Save.Succeeded)
	s.NotContains(links(statusesOf(out, courierClericID)), status.ConcentratingID, "nothing landed, so nothing is kept up")
}

// TestSanctuaryCarriesTheCastersDCThenItsImmunityStopsTheNext: the
// cleric's Sanctuary on the hero lands with her DC and its cooldown; cast
// on her again it is refused before payment in the cooldown's words
// ([status.Game.RefusesGiving]: a held status that stops the giving),
// while a clean ally in the same cast still takes it.
func (s *CastStatusTestSuite) TestSanctuaryCarriesTheCastersDCThenItsImmunityStopsTheNext() {
	out, err := s.castIn(spells.Sanctuary, "sanc-1", []string{heroID}, "", dice.NewRoller(), s.party(nil)...)
	s.Require().NoError(err)
	s.Equal(map[string]string{"sanctuary": "sanc-1", "sanctuary_immune": ""}, links(statusesOf(out, heroID)),
		"the ward under the cast's link, the cooldown outside it")
	s.EqualValues(castStatusDC, s.with(out, heroID, "sanctuary")[status.NumberCasterSaveDC])
	s.Equal(map[string][]string{heroID: {"sanctuary", "sanctuary_immune"}}, appliedIDs(s.castOf(out)), "given in the order written")

	again, err := s.castIn(spells.Sanctuary, "sanc-2", []string{heroID}, "", dice.NewRoller(), s.party(out)...)
	s.Require().ErrorIs(err, ErrSecondGivingRefused, "the cooldown refuses the cast whole, before anything is paid")
	s.ErrorContains(err, "cannot receive another Sanctuary yet", "in the cooldown's own words")
	s.Nil(again, "a refused cast returns nothing to save: no slot, no action, no ward")

	wide, err := s.castWide(spells.Sanctuary, "sanc-3", []string{heroID, allyID}, s.party(out)...)
	s.Require().NoError(err, "a clean recipient takes it")
	s.Equal("sanc-3", links(statusesOf(wide, allyID))["sanctuary"])
	s.NotEqual("sanc-3", links(s.keep(wide, heroID, statusesOf(out, heroID)))["sanctuary"], "the hero on cooldown is skipped")
}

func (s *CastStatusTestSuite) TestGuidingBoltsGlowIsSpentOnTheNextAttackThatProceeds() {
	roller := facedRoller{d20: 19, other: 1}
	out, err := s.castIn(spells.GuidingBolt, "bolt-1", []string{allyID}, "", roller, s.party(nil)...)
	s.Require().NoError(err)
	cast := s.castOf(out)
	s.Require().NotNil(cast.Targets[0].Attack)
	s.True(cast.Targets[0].Attack.Hit)
	s.Equal(map[string]string{"guiding_bolt": "bolt-1"}, links(statusesOf(out, allyID)), "the hit leaves the glow")

	// The strike at this pin raises no attack_proceeds (the spine's, R6);
	// the target hearing it is what spends the glow.
	proceeds := courierEvent{Holder: allyID, Event: generic.Event{Subject: status.AttackProceeds}}
	spent, err := s.scenes.resolve(&courierProbe{at: proceeds}, s.party(out)...)
	s.Require().NoError(err)
	s.NotContains(links(s.keep(spent, allyID, statusesOf(out, allyID))), "guiding_bolt", "the attack that proceeds spends it")
	s.Contains(endedWho(spent), [2]string{allyID, ref("guiding_bolt")}, "and the ending is told")
}

func (s *CastStatusTestSuite) TestCommandGivesEachWord() {
	for _, word := range []string{spells.CommandWordApproach, spells.CommandWordFlee, spells.CommandWordGrovel} {
		s.Run(word, func() {
			out, err := s.castIn(spells.Command, "command-1", []string{heroID}, word, facedRoller{d20: 2, other: 1}, s.party(nil)...)
			s.Require().NoError(err)
			s.Equal(word, s.with(out, heroID, "commanded")[spells.CommandWordParameter])
			s.EqualValues(spells.CommandTurnEnds, s.with(out, heroID, "commanded")[status.NumberTurnEnds],
				"the effect's own with stands beside the word's")
			s.Equal("command-1", links(statusesOf(out, heroID))["commanded"])
			var details []string
			for _, t := range s.castOf(out).Targets {
				for _, a := range t.Applied {
					if a.Ref.ID == "commanded" {
						details = append(details, a.Detail)
					}
				}
			}
			s.Equal([]string{word}, details, "the Commanded result says the word, as the legacy instance detail did")
		})
	}
}

func (s *CastStatusTestSuite) TestBladeWardIsTheCastersOwn() {
	out, err := s.castIn(spells.BladeWard, "ward-1", nil, "", dice.NewRoller(), s.party(nil)...)
	s.Require().NoError(err)
	s.Equal("ward-1", links(statusesOf(out, courierClericID))["blade_ward"])
	s.Equal(map[string][]string{courierClericID: {"blade_ward"}}, appliedIDs(s.castOf(out)))
}

func (s *CastStatusTestSuite) TestTrueStrikeIsKeyedToItsTarget() {
	out, err := s.castIn(spells.TrueStrike, "ts-1", []string{heroID}, "", dice.NewRoller(), s.party(nil)...)
	s.Require().NoError(err)
	s.Equal(heroID, s.with(out, courierClericID, "true_strike")["target"], "the counterpart fills the status's target")
	s.Equal(map[string]string{"marker": "", "true_strike": "ts-1", status.ConcentratingID: "ts-1"}, links(statusesOf(out, courierClericID)),
		"no spell_lasting: true strike's own status carries its turns")
	s.Nil(statusesOf(out, heroID), "the target holds nothing")
	s.Equal(map[string]int{"turns": 2, "uses": 1}, s.have(out, courierClericID, "true_strike"),
		"two of the caster's turn ends, sized by the giving's turn_ends")
	s.Equal([]StatusRoundCountChange{{
		Member: courierClericID, ApplicationID: "ts-1", CountName: "outside a fight", Rounds: 1, OutsideFight: true,
	}}, out.StatusRoundCountChanges, "the one-round count for a caster outside a fight, carried for the host to arm")
}

func (s *CastStatusTestSuite) TestACastThatGivesStatusesNamesItsLink() {
	_, err := s.castIn(spells.Bless, "", []string{heroID}, "", dice.NewRoller(), s.party(nil)...)
	s.Require().ErrorIs(err, ErrBadAction)
}

// endedWho is each ended result's member and status ref.
func endedWho(out *Output) [][2]string {
	var got [][2]string
	for _, e := range endedReasons(out) {
		got = append(got, [2]string{e[0], e[1]})
	}
	return got
}

// TestACastsChooserAnswersItsTargetsOffer: the chooser the host gives
// [NewAction] answers the offers a cast's saves make. Bane's target holds
// Resistance: with a chooser that takes, the cast does not pause and the
// die is spent; with one that declines, the die is kept. With none, the
// cast pauses at the save's offer ([PauseStatusOffer]); the host says who
// chooses.
func (s *CastStatusTestSuite) TestACastsChooserAnswersItsTargetsOffer() {
	d := spells.CastDefinition(spells.CastDefinitionInput{Spell: spells.Bane, SpellSaveDC: castStatusDC})
	cast := func(chooser StatusChooser) (*Output, error) {
		machine, err := NewAction(&ActionInput{ApplicationID: "bane-1", Definition: *d, AttackerID: courierClericID,
			TargetIDs: []string{heroID}, Roller: facedRoller{d20: 2, other: 1}, Chooser: chooser})
		s.Require().NoError(err)
		party := s.party(nil)
		party[0] = s.scenes.member(heroID, status.Data{ID: "resistance"})
		return s.scenes.resolveWith(machine, facedRoller{d20: 2, other: 1}, party...)
	}

	out, err := cast(takeEveryOffer{})
	s.Require().NoError(err)
	s.Nil(out.Posed, "the chooser answered Resistance's offer")
	s.NotContains(links(statusesOf(out, heroID)), "resistance", "the die is spent")

	out, err = cast(decliningChooser{})
	s.Require().NoError(err)
	s.Nil(out.Posed)
	s.Contains(links(statusesOf(out, heroID)), "resistance", "declined, the die is kept")

	out, err = cast(nil)
	s.Require().NoError(err)
	s.Require().NotNil(out.Posed, "with no chooser the cast pauses at the save's offer")
	s.Equal(PauseSaveRoll, out.Posed.Kind)
}

// TestResistanceOnACastsSavePausesThenTakesOrDeclines: Bane at a hero
// holding Resistance, cast with no chooser, pauses at the hero's save after
// its die; the answer resumes the cast from the frozen save. Taken, the
// d4 joins the save and the die is spent; declined, it is kept; either way
// the cast lands Bane on the hero and the cleric concentrates.
func (s *CastStatusTestSuite) TestResistanceOnACastsSavePausesThenTakesOrDeclines() {
	d := spells.CastDefinition(spells.CastDefinitionInput{Spell: spells.Bane, SpellSaveDC: castStatusDC})
	roller := facedRoller{d20: 2, other: 1}
	party := func() []Participant {
		party := s.party(nil)
		party[0] = s.scenes.member(heroID, status.Data{ID: "resistance"})
		return party
	}
	pause := func() *Output {
		machine, err := NewAction(&ActionInput{ApplicationID: "bane-1", Definition: *d, AttackerID: courierClericID,
			TargetIDs: []string{heroID}, Roller: roller})
		s.Require().NoError(err)
		out, err := s.scenes.resolveWith(machine, roller, party()...)
		s.Require().NoError(err)
		s.Require().NotNil(out.Posed, "the save's offer pauses the cast")
		s.Equal(PauseSaveRoll, out.Posed.Kind)
		s.Equal(heroID, out.Posed.Ask.Audience, "the saver is asked")
		s.Equal(2, out.Posed.Ask.Roll)
		s.Require().NotNil(out.Posed.Ask.Calculation, "a posed roll shows its arithmetic")
		s.Equal(out.Posed.Ask.Total, out.Posed.Ask.Calculation.Total)
		s.Empty(out.Saved, "nothing is told while the save is open")
		h, err := readFrozen(out.Posed.Frozen)
		s.Require().NoError(err)
		var f frozenCastStatus
		s.Require().NoError(decodeState(h, &f))
		s.Equal(castPhaseSave, f.Phase, "frozen at the save, the die thrown")
		s.Require().NotNil(f.Save)
		s.Equal(stageRolled, f.Save.Stage)
		return out
	}
	answer := func(a Answer) (*Output, *ContestOutcome) {
		machine, err := Resume(&ResumeInput{Pause: *pause().Posed, Answer: a, Roller: roller})
		s.Require().NoError(err)
		out, err := s.scenes.resolveWith(machine, roller, party()...)
		s.Require().NoError(err)
		s.Require().Nil(out.Posed)
		outcome, ok := out.Outcome.(CastOutcome)
		s.Require().True(ok)
		s.Require().Len(outcome.Targets, 1)
		s.Require().NotNil(outcome.Targets[0].Save)
		return out, outcome.Targets[0].Save
	}

	taken, takenSave := answer(Take(""))
	s.Equal(2, takenSave.Save.Result.Roll, "the frozen die is not thrown again")
	s.Contains(refsOf(takenSave.Save.Result.Calculation), status.RefOf("resistance").String(), "the d4 joins")
	s.NotContains(links(statusesOf(taken, heroID)), "resistance", "the die is spent")
	s.Contains(links(statusesOf(taken, heroID)), "baned")

	declined, declinedSave := answer(Decline())
	s.Equal(takenSave.Save.Result.Total-1, declinedSave.Save.Result.Total, "declined, the d4 does not join")
	s.NotContains(refsOf(declinedSave.Save.Result.Calculation), status.RefOf("resistance").String())
	s.Contains(links(statusesOf(declined, heroID)), "resistance", "the die is kept")
	s.Contains(links(statusesOf(declined, heroID)), "baned")
	s.Contains(links(statusesOf(declined, courierClericID)), status.ConcentratingID)
}

// everyoneSeesThroughEveryPlace is [everyoneSeesTheWholeMap] with a say
// about every place: none veils anyone. A host with no say leaves a place
// unsaid, and a rule across an unsaid place cannot answer
// (rpg-project#2050), so a test about something else that stands an area
// in the world says what its host would.
type everyoneSeesThroughEveryPlace struct{ everyoneSeesTheWholeMap }

func (everyoneSeesThroughEveryPlace) Veils(_ []encounter.MemberID, places []string) (map[string]encounter.PlaceVeil, error) {
	out := make(map[string]encounter.PlaceVeil, len(places))
	for _, place := range places {
		out[place] = encounter.PlaceVeil{}
	}
	return out, nil
}

// TestABrokenConcentrationClosesItsCastersArea: an area the cleric's
// concentration keeps up stands in the world (the statuses path opens none
// yet, cast_status.go); the cleric keeps Bless up. A blow that fails the
// concentration save ends concentrating, and the cleric's area is closed
// with it ([Output.ClosedAreas]), as the legacy path closes it (the blessed
// hero swings: d20, Bless's d4, the dagger's d4, the save). A made save
// closes nothing. Its host says the fog veils no one, so the blow is
// rolled ([everyoneSeesThroughEveryPlace]).
func (s *CastStatusTestSuite) TestABrokenConcentrationClosesItsCastersArea() {
	cast, err := s.castIn(spells.Bless, "bless-1", []string{heroID}, "", dice.NewRoller(), s.party(nil)...)
	s.Require().NoError(err)
	s.Require().Contains(links(statusesOf(cast, courierClericID)), status.ConcentratingID)

	blow := func(faces ...int) *Output {
		world := s.scenes.world()
		world.SightAreas = []encounter.SightAreaData{fogCloudArea(courierClericID)}
		roller := &facesRoller{faces: faces}
		out, err := Resolve(s.ctx, &Input{
			World: world, Participants: s.party(cast), Game: s.scenes.game,
			Machine: NewStrike(&StrikeInput{
				AttackerID: heroID, TargetID: courierClericID, Definition: dagger(), Chooser: takeEveryOffer{}, Roller: roller,
			}),
			Capabilities: encounter.Capabilities{
				Initiative: orderAsGiven{}, Driver: passDriver{}, Participation: everyoneParticipates{},
				Sight: everyoneSeesThroughEveryPlace{}, Equipment: noHandsAreObserved{}, HeldStatuses: noHandsAreObserved{},
				Sheets: noSheetsAsked{}, Roller: roller, Actors: Actors,
			},
		})
		s.Require().NoError(err)
		s.Empty(roller.faces, "the script is spent")
		return out
	}

	out := blow(18, 1, 3, 1)
	s.NotContains(links(statusesOf(out, courierClericID)), status.ConcentratingID, "the failed save ends it")
	s.Equal([]string{courierClericID}, out.ClosedAreas, "and the area it kept up closes")

	out = blow(18, 1, 3, 20)
	s.Empty(out.ClosedAreas, "a made save keeps the area")
}

// TestAResumedCastsChooserAnswersTheOffersAfterTheAnswer: Bane at the hero
// and the ally, each holding Resistance, cast with no chooser, pauses at
// the hero's save. Resumed with a chooser ([ResumeInput.Chooser]), the
// ally's offer, which arises after the answer, is taken by it and the cast
// finishes; resumed with none, the cast pauses again at the ally's save.
func (s *CastStatusTestSuite) TestAResumedCastsChooserAnswersTheOffersAfterTheAnswer() {
	d := spells.CastDefinition(spells.CastDefinitionInput{Spell: spells.Bane, SpellSaveDC: castStatusDC})
	roller := facedRoller{d20: 2, other: 1}
	party := func() []Participant {
		return []Participant{
			s.scenes.member(heroID, status.Data{ID: "resistance"}),
			s.scenes.member(allyID, status.Data{ID: "resistance"}),
			caster(s.scenes.member(courierClericID, status.Data{ID: "marker"})),
		}
	}
	machine, err := NewAction(&ActionInput{ApplicationID: "bane-1", Definition: *d, AttackerID: courierClericID,
		TargetIDs: []string{heroID, allyID}, Roller: roller})
	s.Require().NoError(err)
	paused, err := s.scenes.resolveWith(machine, roller, party()...)
	s.Require().NoError(err)
	s.Require().NotNil(paused.Posed)
	s.Equal(heroID, paused.Posed.Ask.Audience, "the first target's save asks first")

	resume := func(chooser StatusChooser) *Output {
		m, err := Resume(&ResumeInput{Pause: *paused.Posed, Answer: Decline(), Roller: roller, Chooser: chooser})
		s.Require().NoError(err)
		out, err := s.scenes.resolveWith(m, roller, party()...)
		s.Require().NoError(err)
		return out
	}

	chosen := resume(takeEveryOffer{})
	s.Require().Nil(chosen.Posed, "the resume's chooser answered the ally's offer")
	s.Contains(links(statusesOf(chosen, heroID)), "resistance", "the hero declined and kept the die")
	s.NotContains(links(statusesOf(chosen, allyID)), "resistance", "the chooser took the ally's die")

	again := resume(nil)
	s.Require().NotNil(again.Posed, "with no chooser the ally's offer pauses again")
	s.Equal(PauseSaveRoll, again.Posed.Kind)
	s.Equal(allyID, again.Posed.Ask.Audience)
}

// TestAResistanceTakenOnASaveIsTold: Bane's target holds Resistance and the
// cast's chooser takes it on her save; the call's acts tell it once, and a
// declined one tells nothing.
func (s *CastStatusTestSuite) TestAResistanceTakenOnASaveIsTold() {
	d := spells.CastDefinition(spells.CastDefinitionInput{Spell: spells.Bane, SpellSaveDC: castStatusDC})
	cast := func(chooser StatusChooser) *Output {
		machine, err := NewAction(&ActionInput{ApplicationID: "bane-1", Definition: *d, AttackerID: courierClericID,
			TargetIDs: []string{heroID}, Roller: facedRoller{d20: 2, other: 1}, Chooser: chooser})
		s.Require().NoError(err)
		party := s.party(nil)
		party[0] = s.scenes.member(heroID, status.Data{ID: "resistance"})
		out, err := s.scenes.resolveWith(machine, facedRoller{d20: 2, other: 1}, party...)
		s.Require().NoError(err)
		return out
	}

	var taken []string
	for _, act := range cast(takeEveryOffer{}).Acts {
		if act.Taken != nil {
			taken = append(taken, act.Taken.By+" "+act.Taken.Ref+" "+act.Taken.Label)
		}
	}
	s.Equal([]string{heroID + " " + status.RefOf("resistance").String() + " Resistance"}, taken)
	for _, act := range cast(decliningChooser{}).Acts {
		s.Nil(act.Taken, "a declined offer is no act")
	}
}

// TestTheCastDoorRefusesWhatItCannotDeliver: content the statuses path
// does not carry is refused at the door, before anything is charged or
// rolled, each in words that say what content got wrong
// ([castMachine.statusCarried]). Catches: a refusal dropped, so the door
// widens to content no customer has (a save's status landing on the
// caster, or a second status riding one save).
func (s *CastStatusTestSuite) TestTheCastDoorRefusesWhatItCannotDeliver() {
	for _, tc := range []struct {
		name   string
		spell  spells.Spell
		option string
		change func(*combatActions.Definition)
		words  string
	}{
		{"a save's status delivered to its caster", spells.Command, spells.CommandWordFlee, func(d *combatActions.Definition) {
			d.Cast.Effects[0].Recipient = combatActions.CastRecipientCaster
		}, "contests a save and delivers to its caster, which no contest can do"},
		{"two effects on one save", spells.Command, spells.CommandWordFlee, func(d *combatActions.Definition) {
			d.Cast.Effects = append(d.Cast.Effects, d.Cast.Effects[0])
		}, "declares 2 effects on one save, and a contest delivers one"},
		{"a save's effect that gives no status", spells.Command, spells.CommandWordFlee, func(d *combatActions.Definition) {
			d.Cast.Effects = []combatActions.CastEffect{{Recipient: combatActions.CastRecipientTarget}}
		}, ""},
		{"undefended damage", spells.TrueStrike, "", func(d *combatActions.Definition) {
			d.Cast.Damage = []damage.Damage{{Dice: "1d4", Type: damage.Psychic}}
		}, "deals damage with no save"},
	} {
		s.Run(tc.name, func() {
			d := s.definition(tc.spell)
			tc.change(d)
			roller := &countingCastRoller{}
			out, err := s.castDefined(d, "refused", []string{heroID}, tc.option, roller, s.party(nil)...)
			s.Require().ErrorIs(err, ErrBadAction)
			s.Contains(err.Error(), tc.words)
			s.Nil(out, "nothing is charged, given or told")
			s.Zero(roller.calls, "nothing is rolled")
		})
	}
}

// TestASavesCounterpartHoleNamesTheCaster: an effect given on a failed
// save that names a CounterpartHole has the caster written there, the
// caster being the saver's other party. Command's save carries True
// Strike's status to the saver, its target hole the counterpart. Catches:
// the hole left empty, or the saver written into its own hole.
func (s *CastStatusTestSuite) TestASavesCounterpartHoleNamesTheCaster() {
	d := s.definition(spells.Command)
	effect := s.definition(spells.TrueStrike).Cast.Effects[0]
	s.Require().Equal(spells.TrueStrikeTargetHole, effect.CounterpartHole)
	effect.Recipient = combatActions.CastRecipientTarget
	d.Cast.Effects, d.Cast.Options = []combatActions.CastEffect{effect}, nil
	out, err := s.castDefined(d, "command-1", []string{heroID}, "", facedRoller{d20: 2, other: 1}, s.party(nil)...)
	s.Require().NoError(err)
	s.Equal(courierClericID, s.with(out, heroID, "true_strike")[spells.TrueStrikeTargetHole])
}
