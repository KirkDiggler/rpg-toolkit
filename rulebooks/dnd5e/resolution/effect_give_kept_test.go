// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"encoding/json"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/features"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/magicitems"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// keptBullsBlock is the quick tonic's Bull's strength: kept by its giver.
const keptBullsBlock = `{"name":"Bull's strength","kept_by":"giver","changes":[{"advantage":"checks","when":{"ability":"strength"}}],` +
	`"maintenance":[{"ends_on":"rest"}],"again":"refused"}`

// keptHeldBullsBlock is the same, kept up by its giver's concentration.
const keptHeldBullsBlock = `{"name":"Bull's strength","kept_by":"giver","changes":[{"advantage":"checks","when":{"ability":"strength"}}],` +
	`"maintenance":[{"concentration":"constitution"},{"ends_on":"rest"}],"again":"refused"}`

// keptTonic is the fighter holding a one-charge tonic giving block for ten
// rounds, the game compiled from the same block.
func (s *EffectGiveRoundsTestSuite) keptTonic(block string) *character.Data {
	compiled, err := status.CompileStatus(&status.CompileInput{ID: bullsID, Status: json.RawMessage(block), AllowUnreleased: true})
	s.Require().NoError(err)
	site, err := json.Marshal(compiled.Statuses)
	s.Require().NoError(err)
	s.scenes.game = s.scenes.gameOf(string(site))
	s.fixtures.game = s.scenes.game
	given, err := features.GiveStatus(&features.GiveStatusInput{
		ID: bullsID, Statuses: s.scenes.game, Rounds: bullsRounds, Action: features.HealActionBonus,
	})
	s.Require().NoError(err)
	data := s.fixtures.holder(s.fixtures.ownedThing(tonicItem, magicitems.Description{
		Ref: core.Ref{Module: "site", Type: "items", ID: "quick-tonic"}, Name: tonicWords,
		Pools: map[string]magicitems.Pool{"charges": {Maximum: 1}},
		Grants: map[string]magicitems.Grant{
			bullsGrant: {Ability: given.Ability, Parameters: given.Parameters, Pool: "charges", Uses: 1},
		},
	}))
	return data
}

// TestAThingsKeptStatusIsKeptByItsUserAndEndsWhenItsCountLapses: the quick
// tonic gives Bull's strength, kept by its giver. Its user is keeper and
// receiver: she holds the status and the keeper's record under the
// giving's link, as a line's giving of it gives her. The record carries
// the giving's rounds, so when the count the host keeps lapses the record
// ends and the status with it; the status is told expired, the reason the
// record ran out with ([status.WhyAsKeptEnded]), and the record,
// bookkeeping, is not told.
func (s *EffectGiveRoundsTestSuite) TestAThingsKeptStatusIsKeptByItsUserAndEndsWhenItsCountLapses() {
	out := s.use(s.keptTonic(keptBullsBlock))

	s.Equal(map[string]string{bullsID: tonicLink, bullsID + status.KeptSuffix: tonicLink},
		links(statusesOf(out, activationFighterID)), "she holds the status and keeps its record")
	s.Contains(out.StatusRoundCountChanges,
		StatusRoundCountChange{Member: activationFighterID, ApplicationID: tonicLink, CountName: status.CountRounds, Rounds: bullsRounds},
		"the thing's rounds are counted under the giving's link")

	ended := s.lapse(status.CountRounds, statusesOf(out, activationFighterID))

	s.Equal([][3]string{{activationFighterID, ref(bullsID), string(status.ReasonExpired)}}, boundaryEnded(ended),
		"the count lapses: the record passes its own reason on, told once; the record is not told")
	s.Empty(statusesOf(ended, activationFighterID), "nothing is held after")
}

// TestAThingsKeptStatusThatAsksForConcentrationIsTheKeepers: the tonic's
// status is kept up by its giver's concentration. The keeper, its user,
// concentrates on it under the giving's link, on the record's taking.
func (s *EffectGiveRoundsTestSuite) TestAThingsKeptStatusThatAsksForConcentrationIsTheKeepers() {
	out := s.use(s.keptTonic(keptHeldBullsBlock))

	held := links(statusesOf(out, activationFighterID))
	s.Equal(tonicLink, held[bullsID+status.KeptSuffix], "she keeps the record")
	s.Equal(tonicLink, held[status.ConcentratingID], "and concentrates on it, under the giving's link")
}

// TestAKeptStatusGivenUnderNoLinkIsRefused: a door that gives under no
// link (a hit's statuses) cannot keep a status kept by its giver: its
// record could be neither counted nor emptied, so the status would be held
// for ever. The giving is refused, naming the status, and nothing is held.
func (s *EffectGiveRoundsTestSuite) TestAKeptStatusGivenUnderNoLinkIsRefused() {
	data := s.keptTonic(keptBullsBlock)
	ch, err := character.Load(s.ctx, data)
	s.Require().NoError(err)
	cast := &Participants{characters: map[string]*character.Character{data.ID: ch}, order: []string{data.ID}}
	s.Require().NoError(loadCourier(cast, s.scenes.game))
	c := cast.courier
	s.Require().NotNil(c)

	_, err = c.giveOne(s.ctx, sourced{Holder: data.ID, Status: "bite"},
		status.Apply{Status: bullsID, To: data.ID}, courierEvent{Holder: data.ID})

	s.Require().ErrorIs(err, ErrBadAction)
	s.Contains(err.Error(), bullsID)
	s.Empty(c.heldBy(data.ID), "nothing is given")
}

// TestAThingsKeptStatusIsAppliedOnceToItsUser: the quick tonic's Bull's
// strength lands on its user, who also keeps its record. The activation's
// effects name the status applied once; the keeper's record is bookkeeping
// ([status.IsBookkeeping]) and is never told as a status given.
func (s *EffectGiveRoundsTestSuite) TestAThingsKeptStatusIsAppliedOnceToItsUser() {
	out := s.use(s.keptTonic(keptBullsBlock))

	outcome, ok := out.Outcome.(ActivationOutcome)
	s.Require().True(ok)
	var applied []string
	for _, e := range outcome.Effects {
		if e.Kind == EffectConditionApplied {
			applied = append(applied, e.TargetID+" "+e.Ref)
		}
	}
	s.Equal([]string{activationFighterID + " " + status.RefOf(bullsID).String()}, applied,
		"Bull's strength is applied once; its record is not a second one")
}
