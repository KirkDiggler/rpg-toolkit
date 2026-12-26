// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"github.com/KirkDiggler/rpg-toolkit/events"
	generic "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// blinded sees the whole map but for the members it names, who see nothing.
type blinded map[encounter.MemberID]bool

// Sight answers each member's sight: none for the blinded, unlimited for
// the rest.
func (b blinded) Sight(members []encounter.MemberID) (map[encounter.MemberID]int, error) {
	out := make(map[encounter.MemberID]int, len(members))
	for _, id := range members {
		out[id] = unlimitedSight
		if b[id] {
			out[id] = 0
		}
	}
	return out, nil
}

// TestTheStrikesSightReadsBothDirections restores the claim that the
// execution frame carries sight from the attacker to the target AND back,
// the strike's sight rule reading both: the rogue stabbing the scout rolls
// with disadvantage when she is blind, with advantage when the scout is,
// and once when both are (the two cancel). The d20s asked say which.
func (s *FrameTestSuite) TestTheStrikesSightReadsBothDirections() {
	for name, tc := range map[string]struct {
		blind blinded
		d20s  int
	}{
		"the attacker cannot see the target": {blinded{holdOutRogue: true}, 2},
		"the target cannot see the attacker": {blinded{holdOutScout: true}, 2},
		"neither sees the other":             {blinded{holdOutRogue: true, holdOutScout: true}, 1},
		"both see":                           {blinded{}, 1},
	} {
		s.Run(name, func() {
			faces := []int{15}
			if tc.d20s == 2 {
				faces = []int{15, 15}
			}
			roller := &interactionRoller{script: []interactionRoll{
				{count: tc.d20s, sides: 20, faces: faces},
				{count: 1, sides: 4, faces: []int{3}},
				{count: 1, sides: 6, faces: []int{5}},
			}}
			camp := s.holdOut()
			_, err := resolveOn(s.ctx, &Input{Game: rulebookGame(),
				World: camp.camp().ToData(),
				Participants: []Participant{
					{Character: camp.rogue()}, {Character: camp.ally()},
					{Monster: camp.raider(holdOutScout)}, {Monster: camp.raider(holdOutChief)},
				},
				Machine: NewStrike(&StrikeInput{AttackerID: holdOutRogue, TargetID: holdOutScout, Definition: dagger(), Roller: roller}),
				Capabilities: encounter.Capabilities{
					Initiative: orderAsGiven{}, Participation: everyoneParticipates{}, Sight: tc.blind,
					Equipment: noHandsAreObserved{}, HeldStatuses: noHandsAreObserved{}, Sheets: noSheetsAsked{},
					Driver: passDriver{}, Roller: roller, Actors: Actors,
				},
			}, newSurface(events.NewEventBus()))
			s.Require().NoError(err)
			s.Require().NotEmpty(roller.calls)
			if tc.d20s == 2 {
				s.Equal("RollN(2,d20)", roller.calls[0], "%v", roller.calls)
			} else {
				s.Equal("Roll(d20)", roller.calls[0], "%v", roller.calls)
			}
		})
	}
}

// TestAMemberWithNoFactionIsNoSideToTheRowAndTheStrike restores the claim
// that a placed member with no faction is a known no side, never unknown,
// and that the row and the swing agree on it: a shopkeeper (no faction)
// stands beside the scout and the fighter is across the yard, so the
// rogue's Sneak Attack has no ally beside it. The inform row says it does not apply, and the strike — answering,
// not refusing — rolls no Sneak Attack.
func (s *FrameTestSuite) TestAMemberWithNoFactionIsNoSideToTheRowAndTheStrike() {
	const shopkeeper = "shopkeeper"
	enc, err := encounter.NewEncounter(&encounter.SetupInput{
		Field: encounter.FieldInput{
			Canvas: hexCanvas(), Regions: []encounter.RegionInput{rectRegion("yard", 0, 8, 4)},
			Intel:    []encounter.IntelRecord{{ID: holdOutRecord, Reveals: encounter.RevealTargets{Fact: holdOutFact}}},
			Factions: []encounter.FactionInput{{ID: holdOutCamp, Mind: holdOutScout}},
			Dispositions: []encounter.DispositionInput{{
				Between: [2]encounter.FactionID{holdOutCamp, encounter.FactionParty},
				Stance:  encounter.StanceHostile, Until: []encounter.UntilStep{{When: encounter.TriggerFact{Fact: holdOutFact}}},
			}},
		},
		Members: []encounter.MemberInput{
			{ID: holdOutAlly, Kind: encounter.KindPlayer, Position: spatial.Position{X: 7, Y: 3}},
			{ID: holdOutRogue, Kind: encounter.KindPlayer, Position: spatial.Position{X: 3, Y: 1}},
			{ID: shopkeeper, Kind: encounter.KindWorld, Position: spatial.Position{X: 1, Y: 1}},
			{ID: holdOutScout, Kind: encounter.KindMonster, Position: spatial.Position{X: 2, Y: 1}, Faction: holdOutCamp},
		},
		Endings: []encounter.EndingInput{{Key: "done", Trigger: encounter.TriggerExternal{}}},
		Capabilities: encounter.Capabilities{
			Initiative: orderAsGiven{}, Driver: passDriver{}, Participation: everyoneParticipates{},
			Sight: everyoneSeesTheWholeMap{}, Equipment: noHandsAreObserved{}, HeldStatuses: noHandsAreObserved{},
			Sheets: noSheetsAsked{},
			Actors: encounter.Actors{Striker: noAttacksExpected{}, Mover: encounter.RefusingMover{}, Announcer: quietAnnouncer{}},
		},
	})
	s.Require().NoError(err)
	camp := s.holdOut()

	observed, err := enc.ObservedContext(&encounter.ViewInput{Member: holdOutRogue})
	s.Require().NoError(err)
	sheet, err := character.Load(s.ctx, camp.rogue())
	s.Require().NoError(err)
	informed, err := InformAttack(&InformAttackInput{
		Observed: observed, Actor: sheet, Attack: dagger().Attack, Targets: []string{holdOutScout}, Game: rulebookGame(),
	})
	s.Require().NoError(err)
	var row *status.Row
	for i, r := range informed.StatusRowsByTarget[holdOutScout] {
		if r.Status == "sneak_attack" {
			row = &informed.StatusRowsByTarget[holdOutScout][i]
		}
	}
	s.Require().NotNil(row, "the row is shown: %+v", informed.StatusRowsByTarget[holdOutScout])
	s.Equal(generic.Depends, row.State, row.Why)
	s.Equal("Depends on whether the attack has advantage", row.Why,
		"no ally beside the scout is known, so only advantage is left to decide it")

	roller := &interactionRoller{script: []interactionRoll{
		{count: 1, sides: 20, faces: []int{15}},
		{count: 1, sides: 4, faces: []int{3}},
	}}
	out, err := resolveOn(s.ctx, &Input{Game: rulebookGame(),
		World: enc.ToData(),
		Participants: []Participant{
			{Character: camp.rogue()}, {Character: camp.ally()},
			{Monster: camp.raider(holdOutScout)}, {Monster: camp.raider(shopkeeper)},
		},
		Machine: NewStrike(&StrikeInput{AttackerID: holdOutRogue, TargetID: holdOutScout, Definition: dagger(), Roller: roller}),
		Capabilities: encounter.Capabilities{
			Initiative: orderAsGiven{}, Participation: everyoneParticipates{}, Sight: everyoneSeesTheWholeMap{},
			Equipment: noHandsAreObserved{}, HeldStatuses: noHandsAreObserved{}, Sheets: noSheetsAsked{},
			Driver: passDriver{}, Roller: roller, Actors: Actors,
		},
	}, newSurface(events.NewEventBus()))
	s.Require().NoError(err, "a known no side answers; only an unknown one refuses")
	outcome, ok := out.Outcome.(StrikeOutcome)
	s.Require().True(ok)
	s.Require().True(outcome.Hit)
	s.False(sneakAttackFired(outcome), "the swing agrees with the row: %+v", outcome.DamageComponents)
	s.Empty(roller.script, "no Sneak Attack die was asked: %v", roller.calls)
}
