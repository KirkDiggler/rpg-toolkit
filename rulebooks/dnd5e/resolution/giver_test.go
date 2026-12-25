// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"github.com/KirkDiggler/rpg-toolkit/dice"
	generic "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// giver_test.go: every status the courier tells as applied names its giver
// beside its address. The address's source is the giving's link; the giver
// is who the status was given with as its giver ([status.GiverHole]).

// proxySite holds proxy, which on doused gives bound to the targets with
// the giver its own With names as patron, so the giver differs from the
// holder of the status that gives.
const proxySite = `{
  "bound": {"again": "stack"},
  "proxy": {"again": "replace", "effects": [{"on": ["doused"], "do": [
    {"kind": "apply", "status": "bound", "to": "targets", "with": {"giver": "$patron"}}]}]}
}`

// TestAGivingIsToldWithTheGiverItWasGivenWith: the cleric's proxy gives
// bound to the hero in the ally's name. Both lists of what was applied
// name the ally as its giver, beside an address whose source is the link.
func (s *CourierTestSuite) TestAGivingIsToldWithTheGiverItWasGivenWith() {
	s.game = s.gameOf(proxySite)
	proxy := status.Data{ID: "proxy", With: map[string]any{"patron": allyID}}
	probe := &courierProbe{at: courierEvent{Holder: courierClericID, Event: generic.Event{Subject: status.Doused},
		Parts: map[string][]string{"targets": {heroID}}}}
	_, err := s.resolve(probe, s.member(heroID), s.member(courierClericID, proxy), s.member(allyID))
	s.Require().NoError(err)

	imposed := appliedStatuses(probe.courier, 0)
	s.Require().Len(imposed, 1)
	s.Equal(allyID, imposed[0].GiverID, "the giver it was given with, not the proxy's holder")
	s.Equal(heroID, imposed[0].Address.MemberID)

	activated := givenEffects(probe.courier, 0)
	s.Require().Len(activated, 1)
	s.Equal(allyID, activated[0].GiverID)
}

// TestACastStatusIsToldWithItsCasterBesideItsLink: the cleric's Guidance on
// the hero is applied under the cast's link, and the applied effect names
// the cleric as its giver.
func (s *CastStatusTestSuite) TestACastStatusIsToldWithItsCasterBesideItsLink() {
	out, err := s.castIn(spells.Guidance, "guide-1", []string{heroID}, "", dice.NewRoller(), s.party(nil)...)
	s.Require().NoError(err)
	cast := s.castOf(out)
	s.Require().Len(cast.Targets, 1)
	s.Require().Len(cast.Targets[0].Applied, 1)
	applied := cast.Targets[0].Applied[0]
	s.Equal(courierClericID, applied.GiverID, "the caster gave it")
	s.NotEqual(courierClericID, applied.Address.SourceID, "the address's source is the link, not the caster")
	s.Equal(links(statusesOf(out, heroID))["guided"], applied.Address.SourceID)
}

// TestHelpIsToldWithTheHelperAsItsGiver: the hero helps the ally; the
// activation's applied effect names the hero as its giver, beside the
// caller's link.
func (s *ActivateStatusTestSuite) TestHelpIsToldWithTheHelperAsItsGiver() {
	out, err := s.activate(refs.CombatAbilities.Help(), allyID, dice.NewRoller(), s.scene(s.fixtures.barbarian(2))...)
	s.Require().NoError(err)
	outcome, ok := out.Outcome.(ActivationOutcome)
	s.Require().True(ok)
	var applied []ActivationEffect
	for _, e := range outcome.Effects {
		if e.Kind == EffectConditionApplied {
			applied = append(applied, e)
		}
	}
	s.Require().Len(applied, 1)
	s.Equal(heroID, applied[0].GiverID)
	s.Equal(allyID, applied[0].TargetID)
	s.Equal(useLink, applied[0].Address.SourceID)
}

// TestTwoCopiesEndingTogetherAreToldApart: the hero holds bound twice under
// link L, given by the cleric and by the ally (both handed in, so each
// giver can be told); the ender ends link L. Both
// endings are told, one per copy, each naming its giver and what it was
// given with, so a reader can tell which copy each is.
func (s *CourierTestSuite) TestTwoCopiesEndingTogetherAreToldApart() {
	mine := status.Data{ID: "bound", Link: "L", With: map[string]any{status.GiverHole: courierClericID}}
	theirs := status.Data{ID: "bound", Link: "L", With: map[string]any{status.GiverHole: allyID}}
	out, err := s.resolve(&courierProbe{at: doused(heroID)},
		s.member(heroID, status.Data{ID: "ender"}, mine, theirs), s.member(allyID), s.member(courierClericID))
	s.Require().NoError(err)
	s.Require().Len(out.Ended, 2, "both copies are told")
	key := func(with map[string]any) string {
		k, err := status.GivenKey(with)
		s.Require().NoError(err)
		return k
	}
	s.Equal(out.Ended[0].Address, out.Ended[1].Address, "one address")
	s.ElementsMatch([]string{courierClericID, allyID}, []string{out.Ended[0].Giver, out.Ended[1].Giver})
	s.ElementsMatch([]string{key(mine.With), key(theirs.With)}, []string{out.Ended[0].Given, out.Ended[1].Given})
}

// TestAnAppliedStatusCarriesWhatItWasGivenWith: the proxy's giving is told
// with what bound was given with, as a sighting of it would carry it.
func (s *CourierTestSuite) TestAnAppliedStatusCarriesWhatItWasGivenWith() {
	s.game = s.gameOf(proxySite)
	proxy := status.Data{ID: "proxy", With: map[string]any{"patron": allyID}}
	probe := &courierProbe{at: courierEvent{Holder: courierClericID, Event: generic.Event{Subject: status.Doused},
		Parts: map[string][]string{"targets": {heroID}}}}
	out, err := s.resolve(probe, s.member(heroID), s.member(courierClericID, proxy), s.member(allyID))
	s.Require().NoError(err)
	held := statusesOf(out, heroID)
	s.Require().Len(held, 1)
	want, err := status.GivenKey(held[0].With)
	s.Require().NoError(err)
	s.NotEmpty(want)
	s.Equal(want, appliedStatuses(probe.courier, 0)[0].Given)
	s.Equal(want, givenEffects(probe.courier, 0)[0].Given)
}
