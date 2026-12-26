// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"encoding/json"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/dice"
	generic "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/saves"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// broken_world_status_test.go is every courier door that gives a status,
// handed a world entry that does not compile (status.ErrBroken): each
// refuses the whole call with an error wrapping ErrBroken, in the
// compiler's words, and hands back no output, so nothing is spent, held
// or recorded. None reads the broken entry as nothing to give.

// brokenSaid is the compiler's words for brokenBlock.
const brokenSaid = "fly: not a change"

// brokenKeptBlock is brokenBlock kept by its giver: a broken entry keeps
// no record, so it is not read as kept and its giving fails.
const brokenKeptBlock = `{"name":"Broken","kept_by":"giver","changes":[{"fly":1}],"maintenance":[{"ends_on":"rest"}],"again":"refused"}`

// TestABrokenWorldStatusIsRefusedAtEveryGiving: a line's giving, a chosen
// one, a table's (no Source, only its origin), and a giving of a broken
// entry written as kept by its giver: each is refused with ErrBroken and
// the hero's record is untouched.
func (s *GiveStatusStatusesTestSuite) TestABrokenWorldStatusIsRefusedAtEveryGiving() {
	var site map[string]json.RawMessage
	s.Require().NoError(json.Unmarshal([]byte(castStatusSite), &site))
	written, err := json.Marshal(site)
	s.Require().NoError(err)
	for name, block := range map[string]string{"plain": brokenBlock, "kept": brokenKeptBlock} {
		s.scenes.game = s.scenes.worldGameOf(string(written), map[string]string{worldDazed: block})
		for _, chosen := range []bool{false, true} {
			party := s.party(nil)
			out, err := s.give(GiveStatusInput{Member: heroID, StatusID: worldDazed, ApplicationID: "dazed-1", Chosen: chosen}, party...)
			s.Require().ErrorIs(err, status.ErrBroken, "%s, chosen %v", name, chosen)
			s.ErrorContains(err, brokenSaid)
			s.Nil(out)
			s.Empty(party[0].Character.Statuses)

			out, err = s.giveFromNothing(GiveStatusInput{Member: heroID, StatusID: worldDazed, ApplicationID: "dazed-1", Chosen: chosen,
				From: status.OriginOfTable("cellar/liars-dice")}, party...)
			s.Require().ErrorIs(err, status.ErrBroken, "a table's, %s, chosen %v", name, chosen)
			s.ErrorContains(err, brokenSaid)
			s.Nil(out)
			s.Empty(party[0].Character.Statuses)
		}
	}
}

// TestACastOfABrokenWorldStatusIsRefused: a cast whose effect gives a
// broken world entry, and a cast whose place is one, are refused with
// ErrBroken and hand back nothing to charge.
func (s *CastStatusTestSuite) TestACastOfABrokenWorldStatusIsRefused() {
	s.scenes.game = s.scenes.worldGameOf(castStatusSite, map[string]string{worldDazed: brokenBlock})

	d := s.definition(spells.ShieldOfFaith)
	d.Cast.Effects[0].Status.ID, d.Cast.Effects[0].Status.With = worldDazed, nil
	out, err := s.castDefined(d, "faith-1", []string{allyID}, "", dice.NewRoller(), s.party(nil)...)
	s.Require().ErrorIs(err, status.ErrBroken, "an effect's")
	s.ErrorContains(err, brokenSaid)
	s.Nil(out)

	fog := s.definition(spells.FogCloud)
	fog.Cast.Area.Place.Status.ID, fog.Cast.Area.Place.Status.With = worldDazed, nil
	center := spatial.Position{X: 1, Y: 1}
	machine, err := NewAction(&ActionInput{ApplicationID: "fog-1", Definition: *fog, AttackerID: courierClericID, AreaCenter: &center, Roller: dice.NewRoller()})
	s.Require().NoError(err)
	out, err = s.scenes.resolveWith(machine, dice.NewRoller(), s.party(nil)...)
	s.Require().ErrorIs(err, status.ErrBroken, "a place's")
	s.ErrorContains(err, brokenSaid)
	s.Nil(out)
}

// TestAnOnHitBrokenWorldStatusIsRefused: a hit whose weapon gives a broken
// world entry is refused with ErrBroken; the swing hands back nothing.
func (s *StrikeCourierTestSuite) TestAnOnHitBrokenWorldStatusIsRefused() {
	s.game = s.worldGameOf(courierSite, map[string]string{worldDazed: brokenBlock})
	in := s.strike()
	in.Definition = gives(worldDazed, nil)
	s.roll(15, 3)
	out, err := s.run(NewStrike(in), s.three(nil, nil, nil)...)
	s.Require().ErrorIs(err, status.ErrBroken)
	s.ErrorContains(err, brokenSaid)
	s.Nil(out)
}

// TestAContestOverABrokenWorldStatusIsRefused: a contest whose failed save
// gives a broken world entry is refused with ErrBroken before a die.
func (s *ContestTestSuite) TestAContestOverABrokenWorldStatusIsRefused() {
	game, err := status.RulebookGame().WithWorld(map[string]json.RawMessage{worldDazed: json.RawMessage(brokenBlock)})
	s.Require().NoError(err)
	roller := &scriptedRoller{single: 1}
	gate := &saves.SaveGate{Abilities: []abilities.Ability{abilities.STR}, DC: saves.DCStatic(30), OnSuccess: saves.Negated, Recurrence: saves.RecurrenceNone}
	out, err := Resolve(s.ctx, &Input{Game: game, World: s.world(),
		Participants: []Participant{{Character: s.hero()}, {Monster: s.wolfData()}},
		Machine: NewContest(&ContestInput{Gate: gate, SaverID: heroID,
			Statuses: []combatActions.StatusGiving{{ID: worldDazed}}, Cause: mockedCause(), Roller: roller}),
		Capabilities: encounter.Capabilities{Initiative: orderAsGiven{}, Driver: passDriver{}, Participation: everyoneParticipates{},
			Sight: everyoneSeesTheWholeMap{}, Equipment: noHandsAreObserved{}, HeldStatuses: noHandsAreObserved{},
			Sheets: noSheetsAsked{}, Roller: dice.NewRoller(), Actors: Actors},
	})
	s.Require().ErrorIs(err, status.ErrBroken)
	s.ErrorContains(err, brokenSaid)
	s.Nil(out)
}

// TestAStatusStepGivingABrokenWorldStatusIsRefused: a site status whose
// step applies a broken world entry refuses the call with ErrBroken
// when it fires.
func (s *CourierTestSuite) TestAStatusStepGivingABrokenWorldStatusIsRefused() {
	site := strings.Replace(courierSite, `"watchful":`,
		`"applier": {"again": "replace", "effects": [{"on": ["rolled"], "do": [{"kind": "apply", "status": "`+worldDazed+`", "to": "holder"}]}]}, "watchful":`, 1)
	var written map[string]json.RawMessage
	s.Require().NoError(json.Unmarshal([]byte(site), &written))
	game, err := shapesGame(written, map[string]json.RawMessage{worldDazed: json.RawMessage(brokenBlock)})
	s.Require().NoError(err)
	s.game = game
	probe := &courierProbe{at: courierEvent{Holder: heroID, Event: generic.Event{Subject: status.Rolled}}}
	out, err := s.resolve(probe, s.member(heroID, status.Data{ID: "applier"}), s.member(allyID), s.member(courierClericID))
	s.Require().ErrorIs(err, status.ErrBroken)
	s.ErrorContains(err, brokenSaid)
	s.Nil(out)
}
