// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

type scriptedParticipation struct {
	members       map[encounter.MemberID]encounter.MemberParticipation
	partyDefeated bool
	keepTurnOrder bool
	assessment    *encounter.ParticipationAssessment
	returnNil     bool
	err           error
	questions     [][]encounter.MemberID
}

func (s *scriptedParticipation) Assess(members []encounter.MemberID) (*encounter.ParticipationAssessment, error) {
	s.questions = append(s.questions, append([]encounter.MemberID(nil), members...))
	if s.err != nil {
		return nil, s.err
	}
	if s.returnNil {
		return nil, nil
	}
	if s.assessment != nil {
		return s.assessment, nil
	}

	out := &encounter.ParticipationAssessment{
		PartyDefeated: s.partyDefeated,
		KeepTurnOrder: s.keepTurnOrder,
	}
	for _, id := range members {
		member, ok := s.members[id]
		if !ok {
			member = encounter.MemberParticipation{
				Member: id, Contact: true, Conscious: true, Turn: encounter.TurnParticipationWait,
			}
		}
		member.Member = id
		out.Members = append(out.Members, member)
	}
	return out, nil
}

type waitingAfterStrike struct {
	participation *scriptedParticipation
	member        encounter.MemberID
	calls         int
}

func (s *waitingAfterStrike) Strike(
	_ context.Context,
	enc *encounter.Encounter,
	attacker encounter.MemberID,
	target encounter.MemberID,
	_ core.Ref,
) error {
	s.calls++
	s.participation.members[s.member] = encounter.MemberParticipation{
		Contact: true, Conscious: true, Turn: encounter.TurnParticipationWait,
	}
	_, err := recordOne(enc, &encounter.RecordInput{
		Kind: encounter.OutcomeMissed, Actor: attacker, Targets: []encounter.MemberID{target},
	})
	return err
}

func participationSetup(capability encounter.Participation, members ...encounter.MemberInput) *encounter.SetupInput {
	return &encounter.SetupInput{
		Retention: encounter.RetentionUnbounded,
		Field: encounter.FieldInput{
			Canvas: openAir(),
			Regions: []encounter.RegionInput{
				rectRegion("participation-yard", 0, 0, 12, 12),
			},
		},
		Members: members,
		Endings: []encounter.EndingInput{
			{Key: "withdrawn", Trigger: encounter.TriggerExternal{}},
		},
		Capabilities: encounter.Capabilities{
			Initiative:    orderAsGiven{},
			Participation: capability,
			Sight:         everyoneSeesTheWholeMap{},
			Equipment:     encounter.UnobservedEquipment{},
			HeldStatuses:  encounter.UnobservedEquipment{},
			Sheets:        zeroSheets{},
			Driver:        passDriver{},
			Actors: encounter.Actors{
				Striker:   passStriker{},
				Mover:     quietMover{},
				Announcer: quietAnnouncer{},
			},
		},
	}
}

func participationTrio(t *testing.T, capability encounter.Participation) *encounter.Encounter {
	t.Helper()
	enc, err := encounter.NewEncounter(participationSetup(capability,
		encounter.MemberInput{ID: alice, Kind: encounter.KindPlayer, Position: spatial.Position{X: 0, Y: 2}},
		encounter.MemberInput{ID: bob, Kind: encounter.KindPlayer, Position: spatial.Position{X: 1, Y: 2}},
		encounter.MemberInput{ID: goblin, Kind: encounter.KindMonster, Position: spatial.Position{X: 0, Y: 10}},
	))
	require.NoError(t, err)
	return enc
}

func clockState(t *testing.T, enc *encounter.Encounter, member encounter.MemberID) *encounter.ClockOfOutput {
	t.Helper()
	out, err := enc.ClockOf(&encounter.ClockOfInput{Member: member})
	require.NoError(t, err)
	return out
}

func storyBeats(t *testing.T, enc *encounter.Encounter, member encounter.MemberID) []map[string]any {
	t.Helper()
	entries, err := enc.Story(&encounter.StoryInput{Audience: member})
	require.NoError(t, err)
	beats := make([]map[string]any, 0, len(entries))
	for _, entry := range entries {
		var beat map[string]any
		require.NoError(t, json.Unmarshal(entry.Payload, &beat))
		beats = append(beats, beat)
	}
	return beats
}

func TestParticipationQuestionAndAnswerContract(t *testing.T) {
	// Stable and complete every time it is asked — not "asked only once".
	// rpg-toolkit#1697 retired the "once per pass" reading of C8: first light
	// now asks once from rebuildPercepts, to snapshot standing into the
	// percept, and once more from noticeDown a moment later, to narrate a
	// down beat and drive initiative. Both questions carry the identical
	// sorted roster, which is the property worth pinning — a capability
	// handed a differently-ordered roster on its second ask could legally
	// answer differently, and nothing here would catch it.
	t.Run("stable complete question every time it is asked", func(t *testing.T) {
		capability := &scriptedParticipation{}
		_, err := encounter.NewEncounter(participationSetup(capability,
			encounter.MemberInput{ID: "zara", Kind: encounter.KindPlayer, Position: spatial.Position{X: 0, Y: 2}},
			encounter.MemberInput{ID: "alice", Kind: encounter.KindPlayer, Position: spatial.Position{X: 1, Y: 2}},
		))
		require.NoError(t, err)
		require.Equal(t, [][]encounter.MemberID{{"alice", "zara"}, {"alice", "zara"}}, capability.questions)
	})

	for _, tc := range []struct {
		name       string
		assessment *encounter.ParticipationAssessment
		sentinel   error
	}{
		{name: "nil assessment", assessment: nil, sentinel: encounter.ErrInvalidData},
		{name: "missing member", assessment: &encounter.ParticipationAssessment{}, sentinel: encounter.ErrInvalidData},
		{name: "duplicate member", assessment: &encounter.ParticipationAssessment{Members: []encounter.MemberParticipation{
			{Member: alice, Contact: true, Conscious: true, Turn: encounter.TurnParticipationWait},
			{Member: alice, Contact: true, Conscious: true, Turn: encounter.TurnParticipationWait},
		}}, sentinel: encounter.ErrInvalidData},
		{name: "foreign member", assessment: &encounter.ParticipationAssessment{Members: []encounter.MemberParticipation{
			{Member: "ghost", Contact: true, Conscious: true, Turn: encounter.TurnParticipationWait},
		}}, sentinel: encounter.ErrNotMember},
		{name: "unknown turn", assessment: &encounter.ParticipationAssessment{Members: []encounter.MemberParticipation{
			{Member: alice, Contact: true, Conscious: true, Turn: encounter.TurnParticipation("delay")},
		}}, sentinel: encounter.ErrInvalidData},
		{name: "remove member still claims contact", assessment: &encounter.ParticipationAssessment{Members: []encounter.MemberParticipation{
			{Member: alice, Contact: true, Turn: encounter.TurnParticipationRemove},
		}}, sentinel: encounter.ErrInvalidData},
	} {
		t.Run(tc.name, func(t *testing.T) {
			capability := &scriptedParticipation{assessment: tc.assessment, returnNil: tc.name == "nil assessment"}
			_, err := encounter.NewEncounter(participationSetup(capability,
				encounter.MemberInput{ID: alice, Kind: encounter.KindPlayer, Position: spatial.Position{X: 0, Y: 2}},
			))
			require.ErrorIs(t, err, tc.sentinel)
		})
	}
}

func TestContactRatherThanDownDecidesEncounterSides(t *testing.T) {
	t.Run("down member can still be supplied on a contact side", func(t *testing.T) {
		capability := &scriptedParticipation{members: map[encounter.MemberID]encounter.MemberParticipation{
			goblin: {Down: true, Contact: true, Turn: encounter.TurnParticipationWait},
		}}
		enc := participationTrio(t, capability)
		require.Equal(t, encounter.ClockTurn, clockState(t, enc, goblin).Kind)
	})

	t.Run("not-down member can be absent from contact", func(t *testing.T) {
		capability := &scriptedParticipation{members: map[encounter.MemberID]encounter.MemberParticipation{
			goblin: {Turn: encounter.TurnParticipationWait},
		}}
		enc := participationTrio(t, capability)
		require.Equal(t, encounter.ClockWorld, clockState(t, enc, goblin).Kind)
		require.Equal(t, encounter.ClockWorld, clockState(t, enc, alice).Kind)
	})
}

func TestDyingRetainsItsExactInitiativeSlotAndCanBecomeActive(t *testing.T) {
	capability := &scriptedParticipation{}
	enc := participationTrio(t, capability)

	capability.members = map[encounter.MemberID]encounter.MemberParticipation{
		bob: {Down: true, Turn: encounter.TurnParticipationWait},
	}
	require.Equal(t, []encounter.MemberID{alice, bob, goblin}, clockState(t, enc, alice).Order)

	_, err := enc.EndTurn(&encounter.EndTurnInput{Member: alice})
	require.NoError(t, err)
	state := clockState(t, enc, bob)
	require.Equal(t, bob, state.Active)
	require.Equal(t, []encounter.MemberID{alice, bob, goblin}, state.Order)
}

func TestDriveReassessesAfterStrikeBeforeUsingTheNextSlotsTurnAnswer(t *testing.T) {
	const zara encounter.MemberID = "zara"
	capability := &scriptedParticipation{}
	driver := &scriptedDriver{intents: []encounter.TurnIntent{
		encounter.Attack{Target: alice, Action: testMeleeAction},
		encounter.Pass{},
	}}
	striker := &waitingAfterStrike{participation: capability, member: zara}
	setup := participationSetup(capability,
		encounter.MemberInput{ID: alice, Kind: encounter.KindPlayer, Position: spatial.Position{X: 2, Y: 2}},
		encounter.MemberInput{
			ID: goblin, Kind: encounter.KindMonster, Position: spatial.Position{X: 3, Y: 2},
		},
		encounter.MemberInput{ID: zara, Kind: encounter.KindPlayer, Position: spatial.Position{X: 4, Y: 2}},
	)
	setup.Sheets = sheetFacts{goblin: {SpeedFeet: 30,
		Actions: []encounter.ActionView{{Ref: testMeleeAction, Name: "Test Strike", RangeFeet: 5, Kind: "melee"}}}, alice: {}, zara: {}}
	setup.Driver = driver
	setup.Striker = striker
	enc, err := encounter.NewEncounter(setup)
	require.NoError(t, err)

	capability.members = map[encounter.MemberID]encounter.MemberParticipation{
		zara: {Contact: true, Conscious: false, Turn: encounter.TurnParticipationAutoPass},
	}
	out, err := enc.EndTurn(&encounter.EndTurnInput{Member: alice})
	require.NoError(t, err)
	require.Equal(t, zara, out.Next)
	require.Equal(t, zara, clockState(t, enc, zara).Active,
		"the fresh Wait answer after the strike wins over the stale AutoPass answer")
	require.Equal(t, 1, striker.calls)
	require.Len(t, driver.calls, 2, "the driven monster attacks once and then passes")
	// THE REASSESSMENT IS PROVED BY ITS ANSWER, not by counting questions:
	// zara active above is the fresh Wait winning over the stale AutoPass.
	// A count of every participation question pinned how many refreshes a
	// turn happened to run, and broke when an attack began turning its
	// attacker (rpg-project#582), whose refresh is one more question and no
	// change to the answer.

	for _, beat := range storyBeats(t, enc, zara) {
		require.False(t, beat["beat"] == "turn-ended" && beat["member"] == string(zara),
			"fresh Wait must not be auto-passed")
	}
}

func TestStabilizedAutoPassesInPlaceAndOrdinaryWaitReturnsWithoutReinsertion(t *testing.T) {
	capability := &scriptedParticipation{}
	enc := participationTrio(t, capability)

	capability.members = map[encounter.MemberID]encounter.MemberParticipation{
		bob: {Down: true, Turn: encounter.TurnParticipationAutoPass},
	}
	_, err := aRound(enc)
	require.NoError(t, err)
	require.Equal(t, []encounter.MemberID{alice, bob, goblin}, clockState(t, enc, alice).Order)

	_, err = enc.EndTurn(&encounter.EndTurnInput{Member: alice})
	require.NoError(t, err)
	state := clockState(t, enc, alice)
	require.Equal(t, alice, state.Active, "bob auto-passes and the unplayed goblin is driven normally")
	require.Equal(t, []encounter.MemberID{alice, bob, goblin}, state.Order, "auto-pass retains the slot")

	capability.members[bob] = encounter.MemberParticipation{Turn: encounter.TurnParticipationWait}
	_, err = enc.EndTurn(&encounter.EndTurnInput{Member: alice})
	require.NoError(t, err)
	state = clockState(t, enc, bob)
	require.Equal(t, bob, state.Active)
	require.Equal(t, []encounter.MemberID{alice, bob, goblin}, state.Order, "the same slot becomes controlled")
}

func TestMidTurnStabilizedDeathSaveDoesNotAutoPassAlreadyActiveSlot(t *testing.T) {
	capability := &scriptedParticipation{}
	enc := participationTrio(t, capability)
	capability.members = map[encounter.MemberID]encounter.MemberParticipation{
		alice: {Down: true, Turn: encounter.TurnParticipationAutoPass},
	}
	callsBefore := len(capability.questions)

	_, err := recordOne(enc, &encounter.RecordInput{
		Kind: encounter.OutcomeDeathSave, Actor: alice,
		DeathSave: &encounter.DeathSaveDetail{
			Roll: 10, Outcome: "stabilized", SuccessesAdded: 1, Successes: 3,
			FailuresRemaining: 3, Stabilized: true, Continuation: "end_turn", PresentationID: "death-save",
		},
	})
	require.NoError(t, err)
	require.Len(t, capability.questions, callsBefore+2, "settlement plus witnessed standing refresh")
	require.Equal(t, alice, clockState(t, enc, alice).Active,
		"Record settles facts inside the current turn; it does not create a new active slot")
	for _, beat := range storyBeats(t, enc, alice) {
		require.False(t, beat["beat"] == "turn-ended" && beat["member"] == string(alice),
			"the stabilized result does not end its own already-active turn")
	}

	_, err = enc.EndTurn(&encounter.EndTurnInput{Member: alice})
	require.NoError(t, err)
	require.Equal(t, bob, clockState(t, enc, bob).Active,
		"the later explicit continuation advances through EndTurn")
}

func TestConsecutiveStabilizedMembersAdvanceIteratively(t *testing.T) {
	capability := &scriptedParticipation{}
	enc, err := encounter.NewEncounter(participationSetup(capability,
		encounter.MemberInput{ID: alice, Kind: encounter.KindPlayer, Position: spatial.Position{X: 0, Y: 2}},
		encounter.MemberInput{ID: bob, Kind: encounter.KindPlayer, Position: spatial.Position{X: 1, Y: 2}},
		encounter.MemberInput{ID: "carl", Kind: encounter.KindPlayer, Position: spatial.Position{X: 2, Y: 2}},
		encounter.MemberInput{ID: goblin, Kind: encounter.KindMonster, Position: spatial.Position{X: 0, Y: 10}},
	))
	require.NoError(t, err)
	capability.members = map[encounter.MemberID]encounter.MemberParticipation{
		bob:    {Down: true, Turn: encounter.TurnParticipationAutoPass},
		"carl": {Down: true, Turn: encounter.TurnParticipationAutoPass},
	}

	_, err = enc.EndTurn(&encounter.EndTurnInput{Member: alice})
	require.NoError(t, err)
	require.Equal(t, alice, clockState(t, enc, alice).Active)
	require.Equal(t, []encounter.MemberID{alice, bob, "carl", goblin}, clockState(t, enc, alice).Order)
}

func TestRemoveLeavesInitiativeButKeepsMapAndRoster(t *testing.T) {
	capability := &scriptedParticipation{}
	enc := participationTrio(t, capability)
	capability.members = map[encounter.MemberID]encounter.MemberParticipation{
		bob: {Down: true, Turn: encounter.TurnParticipationRemove},
	}

	_, err := aRound(enc)
	require.NoError(t, err)
	require.Equal(t, []encounter.MemberID{alice, goblin}, clockState(t, enc, alice).Order)
	require.Equal(t, encounter.ClockWorld, clockState(t, enc, bob).Kind)
	members, err := enc.Members()
	require.NoError(t, err)
	require.Len(t, members, 3)
	require.Equal(t, cellAt(1, 2), members[1].Position)
}

func TestRemoveWithContactTrueIsRefusedBeforeDefeatConsequences(t *testing.T) {
	capability := &scriptedParticipation{}
	enc := participationTrio(t, capability)
	require.Equal(t, encounter.ClockTurn, clockState(t, enc, alice).Kind)
	callsBefore := len(capability.questions)

	capability.members = map[encounter.MemberID]encounter.MemberParticipation{
		goblin: {Down: true, Contact: true, Turn: encounter.TurnParticipationRemove},
	}
	_, err := recordOne(enc, &encounter.RecordInput{
		Kind: encounter.OutcomeMissed, Actor: alice, Targets: []encounter.MemberID{goblin},
	})
	require.ErrorIs(t, err, encounter.ErrInvalidData)
	require.Len(t, capability.questions, callsBefore+1)
	require.Equal(t, []encounter.MemberID{alice, bob, goblin}, clockState(t, enc, alice).Order,
		"an incoherent answer cannot splice or dissolve the bubble")
	for _, beat := range storyBeats(t, enc, alice) {
		require.NotEqual(t, "down", beat["beat"], "validation precedes down narration")
		require.NotEqual(t, "bubble-dissolved", beat["beat"], "validation precedes defeat consequences")
	}
}

func TestRemoveWithContactTrueCannotFormAtFirstLightOrJoinAtATrigger(t *testing.T) {
	t.Run("first light", func(t *testing.T) {
		capability := &scriptedParticipation{members: map[encounter.MemberID]encounter.MemberParticipation{
			goblin: {Contact: true, Turn: encounter.TurnParticipationRemove},
		}}
		_, err := encounter.NewEncounter(participationSetup(capability,
			encounter.MemberInput{ID: alice, Kind: encounter.KindPlayer, Position: spatial.Position{X: 0, Y: 2}},
			encounter.MemberInput{ID: goblin, Kind: encounter.KindMonster, Position: spatial.Position{X: 0, Y: 10}},
		))
		require.ErrorIs(t, err, encounter.ErrInvalidData)
	})

	t.Run("join trigger", func(t *testing.T) {
		capability := &scriptedParticipation{}
		enc := participationTrio(t, capability)
		capability.members = map[encounter.MemberID]encounter.MemberParticipation{
			wolf: {Contact: true, Turn: encounter.TurnParticipationRemove},
		}

		_, err := enc.Join(&encounter.JoinInput{
			Member: wolf, Kind: encounter.KindMonster, Cell: cellAt(2, 10),
		})
		require.ErrorIs(t, err, encounter.ErrInvalidData)
		require.Equal(t, []encounter.MemberID{alice, bob, goblin}, clockState(t, enc, alice).Order,
			"the invalid newcomer never joins the running bubble")
		require.Equal(t, encounter.ClockWorld, clockState(t, enc, wolf).Kind)
	})
}

func TestRemovingTheActiveMemberAdvancesExactlyOnce(t *testing.T) {
	capability := &scriptedParticipation{}
	enc := participationTrio(t, capability)
	_, err := enc.EndTurn(&encounter.EndTurnInput{Member: alice})
	require.NoError(t, err)
	require.Equal(t, bob, clockState(t, enc, bob).Active)

	capability.members = map[encounter.MemberID]encounter.MemberParticipation{
		bob: {Down: true, Turn: encounter.TurnParticipationRemove},
	}
	_, err = aRound(enc)
	require.NoError(t, err)
	require.Equal(t, alice, clockState(t, enc, alice).Active)

	endedByGoblin := 0
	for _, beat := range storyBeats(t, enc, alice) {
		if beat["beat"] == "turn-ended" && beat["member"] == "goblin" {
			endedByGoblin++
		}
	}
	require.Equal(t, 1, endedByGoblin)
}

func TestSuppliedPartyDefeatClosesAfterItsCausalBeats(t *testing.T) {
	capability := &scriptedParticipation{}
	enc := participationTrio(t, capability)
	capability.members = map[encounter.MemberID]encounter.MemberParticipation{
		alice: {Down: true, Turn: encounter.TurnParticipationWait},
		bob:   {Down: true, Turn: encounter.TurnParticipationWait},
	}
	capability.partyDefeated = true
	capability.keepTurnOrder = true

	_, err := recordOne(enc, &encounter.RecordInput{
		Kind:  encounter.OutcomeDeathSave,
		Actor: alice,
		DeathSave: &encounter.DeathSaveDetail{
			Roll: 9, Outcome: "dead", FailuresAdded: 1, Failures: 3,
			FailuresRemaining: 0, Dead: true, Continuation: "already_advanced", PresentationID: "death-save",
		},
	})
	require.NoError(t, err)

	status, err := enc.Status()
	require.NoError(t, err)
	require.False(t, status.Open)
	require.Equal(t, "party_defeated", status.Outcome.Ending)

	beats := storyBeats(t, enc, alice)
	require.GreaterOrEqual(t, len(beats), 4)
	require.Equal(t, "death_save", beats[len(beats)-4]["beat"])
	require.Equal(t, "down", beats[len(beats)-3]["beat"])
	require.Equal(t, "down", beats[len(beats)-2]["beat"])
	require.Equal(t, "ended", beats[len(beats)-1]["beat"])

	reloaded, err := encounter.LoadEncounter(&encounter.LoadEncounterInput{
		Data: enc.ToData(),
		Capabilities: encounter.Capabilities{
			Initiative:    orderAsGiven{},
			Participation: capability,
			Sight:         everyoneSeesTheWholeMap{},
			Equipment:     encounter.UnobservedEquipment{},
			HeldStatuses:  encounter.UnobservedEquipment{},
			Sheets:        zeroSheets{},
			Driver:        passDriver{},
			Actors: encounter.Actors{
				Striker:   passStriker{},
				Mover:     quietMover{},
				Announcer: quietAnnouncer{},
			},
		},
	})
	require.NoError(t, err)
	reloadedStatus, err := reloaded.Status()
	require.NoError(t, err)
	require.Equal(t, "party_defeated", reloadedStatus.Outcome.Ending)
}

func prepareDyingVictory(
	t *testing.T,
) (*encounter.Encounter, *scriptedParticipation) {
	t.Helper()
	capability := &scriptedParticipation{keepTurnOrder: true}
	enc := participationTrio(t, capability)
	capability.members = map[encounter.MemberID]encounter.MemberParticipation{
		bob: {Down: true, Turn: encounter.TurnParticipationWait},
	}
	_, err := enc.EndTurn(&encounter.EndTurnInput{Member: alice})
	require.NoError(t, err)
	require.Equal(t, bob, clockState(t, enc, bob).Active)

	capability.members[goblin] = encounter.MemberParticipation{
		Down: true, Turn: encounter.TurnParticipationRemove,
	}
	_, err = recordOne(enc, &encounter.RecordInput{
		Kind: encounter.OutcomeMissed, Actor: bob, Targets: []encounter.MemberID{goblin},
	})
	require.NoError(t, err)
	require.Equal(t, encounter.ClockWorld, clockState(t, enc, goblin).Kind)
	require.Equal(t, []encounter.MemberID{alice, bob}, clockState(t, enc, bob).Order)
	require.Equal(t, bob, clockState(t, enc, bob).Active,
		"KeepTurnOrder preserves the dying member's save turn after victory")
	return enc, capability
}

func TestKeepTurnOrderCarriesTheDyingVictoryJourney(t *testing.T) {
	t.Run("ordinary and third success", func(t *testing.T) {
		enc, capability := prepareDyingVictory(t)

		_, err := recordOne(enc, &encounter.RecordInput{
			Kind: encounter.OutcomeDeathSave, Actor: bob,
			DeathSave: &encounter.DeathSaveDetail{
				Roll: 10, Outcome: "success", SuccessesAdded: 1, Successes: 1,
				SuccessesNeeded: 2, FailuresRemaining: 3,
				Continuation: "end_turn", PresentationID: "death-save",
			},
		})
		require.NoError(t, err)
		require.Equal(t, bob, clockState(t, enc, bob).Active,
			"an ordinary save leaves the dying turn waiting")

		capability.keepTurnOrder = false
		capability.members[bob] = encounter.MemberParticipation{
			Down: true, Turn: encounter.TurnParticipationAutoPass,
		}
		turnEndsBefore := countTurnEndedBy(t, enc, bob)
		_, err = recordOne(enc, &encounter.RecordInput{
			Kind: encounter.OutcomeDeathSave, Actor: bob,
			DeathSave: &encounter.DeathSaveDetail{
				Roll: 10, Outcome: "stabilized", SuccessesAdded: 1, Successes: 3,
				FailuresRemaining: 3, Stabilized: true,
				Continuation: "end_turn", PresentationID: "death-save",
			},
		})
		require.NoError(t, err)
		require.Equal(t, bob, clockState(t, enc, bob).Active,
			"the mid-turn terminal save defers auto-pass and one-sided reconciliation")
		require.Equal(t, turnEndsBefore, countTurnEndedBy(t, enc, bob),
			"Record does not append a turn-ended beat for an already-active slot")

		_, err = enc.EndTurn(&encounter.EndTurnInput{Member: bob})
		require.NoError(t, err)
		require.Empty(t, enc.ToData().Bubbles,
			"post-settlement EndTurn reconciles and dissolves the one-sided fight")
		for _, id := range []encounter.MemberID{alice, bob, goblin} {
			require.Equal(t, encounter.ClockWorld, clockState(t, enc, id).Kind)
		}
	})

	t.Run("natural 20 keeps the current turn", func(t *testing.T) {
		enc, capability := prepareDyingVictory(t)
		capability.keepTurnOrder = false
		capability.members[bob] = encounter.MemberParticipation{
			Contact: true, Conscious: true, Turn: encounter.TurnParticipationWait,
		}
		turnEndsBefore := countTurnEndedBy(t, enc, bob)
		_, err := recordOne(enc, &encounter.RecordInput{
			Kind: encounter.OutcomeDeathSave, Actor: bob,
			DeathSave: &encounter.DeathSaveDetail{
				Roll: 20, Outcome: "recovered", Recovered: true, HPRestored: 1,
				SuccessesNeeded: 3, FailuresRemaining: 3,
				Continuation: "keep_turn", PresentationID: "natural-20",
			},
		})
		require.NoError(t, err)
		require.Equal(t, bob, clockState(t, enc, bob).Active,
			"natural-20 continuation keeps the already-active turn")
		require.Equal(t, []encounter.MemberID{alice, bob}, clockState(t, enc, bob).Order)
		require.Equal(t, turnEndsBefore, countTurnEndedBy(t, enc, bob))
	})
}

func countTurnEndedBy(t *testing.T, enc *encounter.Encounter, member encounter.MemberID) int {
	t.Helper()
	count := 0
	for _, beat := range storyBeats(t, enc, member) {
		if beat["beat"] == "turn-ended" && beat["member"] == string(member) {
			count++
		}
	}
	return count
}

func TestPartyDefeatedFalseWithDyingAndConsciousAlliesKeepsFightOpen(t *testing.T) {
	capability := &scriptedParticipation{}
	enc := participationTrio(t, capability)
	capability.members = map[encounter.MemberID]encounter.MemberParticipation{
		alice: {Down: true, Turn: encounter.TurnParticipationWait},
		bob:   {Contact: true, Conscious: true, Turn: encounter.TurnParticipationWait},
	}

	_, err := aRound(enc)
	require.NoError(t, err)
	status, err := enc.Status()
	require.NoError(t, err)
	require.True(t, status.Open)
	require.Equal(t, encounter.ClockTurn, clockState(t, enc, bob).Kind)
	require.Equal(t, []encounter.MemberID{alice, bob, goblin}, clockState(t, enc, bob).Order)
}

func TestRecoveredDeathSaveClearsStoryDownLedgerForASecondFall(t *testing.T) {
	capability := &scriptedParticipation{keepTurnOrder: true}
	enc := participationTrio(t, capability)
	capability.members = map[encounter.MemberID]encounter.MemberParticipation{
		alice: {Down: true, Turn: encounter.TurnParticipationWait},
	}

	_, err := recordOne(enc, &encounter.RecordInput{
		Kind: encounter.OutcomeMissed, Actor: goblin, Targets: []encounter.MemberID{alice},
	})
	require.NoError(t, err)

	capability.members[alice] = encounter.MemberParticipation{
		Contact: true, Conscious: true, Turn: encounter.TurnParticipationWait,
	}
	_, err = recordOne(enc, &encounter.RecordInput{
		Kind: encounter.OutcomeDeathSave, Actor: alice,
		DeathSave: &encounter.DeathSaveDetail{
			Roll: 20, Outcome: "recovered", Recovered: true, HPRestored: 1,
			SuccessesNeeded: 3, FailuresRemaining: 3,
			Continuation: "keep_turn", PresentationID: "natural-20",
		},
	})
	require.NoError(t, err)

	capability.members[alice] = encounter.MemberParticipation{
		Down: true, Turn: encounter.TurnParticipationWait,
	}
	_, err = recordOne(enc, &encounter.RecordInput{
		Kind: encounter.OutcomeMissed, Actor: goblin, Targets: []encounter.MemberID{alice},
	})
	require.NoError(t, err)

	downBeats, upBeats := 0, 0
	for _, beat := range storyBeats(t, enc, alice) {
		switch beat["beat"] {
		case "down":
			downBeats++
		case "up":
			upBeats++
		}
	}
	require.Equal(t, 2, downBeats, "recovery clears toldness so the second fall is news")
	require.Zero(t, upBeats, "recovery is already closed DeathSave detail, not a second Up beat")
}

func TestDeathSaveDetailRoundTripsEveryPrimitiveAndRejectsMismatches(t *testing.T) {
	capability := &scriptedParticipation{}
	enc := participationTrio(t, capability)
	detail := &encounter.DeathSaveDetail{
		Roll: 20, Outcome: "recovered", SuccessesAdded: 1, FailuresAdded: 2,
		Successes: 3, Failures: 2, SuccessesNeeded: 0, FailuresRemaining: 1,
		Stabilized: true, Dead: true, Recovered: true, HPRestored: 1,
		Continuation: "keep_turn", PresentationID: "natural-20",
	}
	_, err := recordOne(enc, &encounter.RecordInput{Kind: encounter.OutcomeDeathSave, Actor: alice, DeathSave: detail})
	require.NoError(t, err)

	reloaded, err := encounter.LoadEncounter(&encounter.LoadEncounterInput{
		Data: enc.ToData(),
		Capabilities: encounter.Capabilities{
			Initiative:    orderAsGiven{},
			Participation: capability,
			Sight:         everyoneSeesTheWholeMap{},
			Equipment:     encounter.UnobservedEquipment{},
			HeldStatuses:  encounter.UnobservedEquipment{},
			Sheets:        zeroSheets{},
			Driver:        passDriver{},
			Actors: encounter.Actors{
				Striker:   passStriker{},
				Mover:     quietMover{},
				Announcer: quietAnnouncer{},
			},
		},
	})
	require.NoError(t, err)
	beats := storyBeats(t, reloaded, alice)
	raw, err := json.Marshal(beats[len(beats)-1]["death_save"])
	require.NoError(t, err)
	var got encounter.DeathSaveDetail
	require.NoError(t, json.Unmarshal(raw, &got))
	require.Equal(t, *detail, got)
	require.Equal(t, []string{
		"Roll", "Outcome", "SuccessesAdded", "FailuresAdded", "Successes", "Failures",
		"SuccessesNeeded", "FailuresRemaining", "Stabilized", "Dead", "Recovered",
		"HPRestored", "Continuation", "PresentationID", "Calculation",
	}, structFieldNames(encounter.DeathSaveDetail{}), "closed detail has no caller prose field")

	_, err = recordOne(participationTrio(t, &scriptedParticipation{}), &encounter.RecordInput{
		Kind: encounter.OutcomeDeathSave, Actor: alice,
	})
	require.ErrorIs(t, err, encounter.ErrInvalidData)

	_, err = recordOne(participationTrio(t, &scriptedParticipation{}), &encounter.RecordInput{
		Kind: encounter.OutcomeMissed, Actor: alice, DeathSave: detail,
	})
	require.ErrorIs(t, err, encounter.ErrInvalidData)
}

func TestNextStorySeqIsAReadAndEqualsTheNextSuccessfulRecord(t *testing.T) {
	enc := participationTrio(t, &scriptedParticipation{})
	before := storyBeats(t, enc, alice)
	next, err := enc.NextStorySeq()
	require.NoError(t, err)
	require.Equal(t, before, storyBeats(t, enc, alice), "reading the sequence does not append")

	_, err = recordOne(enc, &encounter.RecordInput{Kind: encounter.OutcomeDeathSave, Actor: alice})
	require.ErrorIs(t, err, encounter.ErrInvalidData)
	afterRejected, err := enc.NextStorySeq()
	require.NoError(t, err)
	require.Equal(t, next, afterRejected, "a rejected append does not reserve a sequence")

	out, err := recordOne(enc, &encounter.RecordInput{
		Kind: encounter.OutcomeDeathSave, Actor: alice,
		DeathSave: &encounter.DeathSaveDetail{Roll: 10, Outcome: "success", SuccessesAdded: 1,
			Successes: 1, SuccessesNeeded: 2, FailuresRemaining: 3,
			Continuation: "end_turn", PresentationID: "death-save"},
	})
	require.NoError(t, err)
	require.Equal(t, next, out.Seq)

	after, err := enc.NextStorySeq()
	require.NoError(t, err)
	require.Equal(t, next+1, after)
}

// drivenScene is the floor the three Driven tests share: two players and a
// monster in a line, close enough that the fight forms at construction.
//
// bob is the one whose participation the test changes, and he is a PLAYER on
// purpose — a monster answering Driven would be indistinguishable from the
// Wait it already gets.
func drivenScene(
	t *testing.T, capability encounter.Participation, driver encounter.Driver,
) *encounter.Encounter {
	t.Helper()
	setup := participationSetup(capability,
		encounter.MemberInput{ID: alice, Kind: encounter.KindPlayer, Position: spatial.Position{X: 2, Y: 2}},
		encounter.MemberInput{ID: bob, Kind: encounter.KindPlayer, Position: spatial.Position{X: 3, Y: 2}},
		encounter.MemberInput{
			ID: goblin, Kind: encounter.KindMonster, Position: spatial.Position{X: 4, Y: 2},
		},
	)
	setup.Sheets = sheetFacts{goblin: {SpeedFeet: 30,
		Actions: []encounter.ActionView{{Ref: testMeleeAction, Name: "Test Strike", RangeFeet: 5, Kind: "melee"}}}, alice: {}, bob: {}}
	setup.Driver = driver
	enc, err := encounter.NewEncounter(setup)
	require.NoError(t, err)
	return enc
}

// viewsOf is which of a scripted driver's Act calls were asked about one
// member — the question "was this member driven, and how many times".
func viewsOf(driver *scriptedDriver, member encounter.MemberID) []encounter.MonsterView {
	var mine []encounter.MonsterView
	for _, view := range driver.calls {
		if view.Self == member {
			mine = append(mine, view)
		}
	}
	return mine
}

// turnEndedFor reports whether the story says this member's turn ended.
func turnEndedFor(t *testing.T, enc *encounter.Encounter, member encounter.MemberID) bool {
	t.Helper()
	for _, beat := range storyBeats(t, enc, member) {
		if beat["beat"] == "turn-ended" && beat["member"] == string(member) {
			return true
		}
	}
	return false
}

// TestADrivenPlayerIsDrivenLikeAMonster is the whole of Driven in one scene:
// the clock reaches a PLAYER, nobody is asked for input, the supplied
// Driver answers for them, and the turn ends like any other driven one.
//
// The contrast is the same member one participation answer over
// (TestAWaitingPlayerStillStopsTheDrive): identical floor, identical driver,
// and the drive stops dead on him. Only the word changed.
func TestADrivenPlayerIsDrivenLikeAMonster(t *testing.T) {
	capability := &scriptedParticipation{}
	driver := &scriptedDriver{}
	enc := drivenScene(t, capability, driver)

	capability.members = map[encounter.MemberID]encounter.MemberParticipation{
		bob: {Contact: true, Conscious: true, Turn: encounter.TurnParticipationDriven},
	}

	out, err := enc.EndTurn(&encounter.EndTurnInput{Member: alice})
	require.NoError(t, err)

	require.Len(t, viewsOf(driver, bob), 1, "the compelled player's own driver call")
	require.True(t, turnEndedFor(t, enc, bob), "and his turn ended")
	require.Equal(t, alice, out.Next, "the clock ran past him to the next player who is waited for")
	require.Equal(t, []encounter.MemberID{alice, bob, goblin}, clockState(t, enc, bob).Order,
		"Driven retains the slot, exactly as Wait and AutoPass do")
}

// TestAWaitingPlayerStillStopsTheDrive pins the half that must not change: a
// Wait player is the one thing that stops a drive, and adding a fourth
// participation word must not make every player drivable.
func TestAWaitingPlayerStillStopsTheDrive(t *testing.T) {
	capability := &scriptedParticipation{}
	driver := &scriptedDriver{}
	enc := drivenScene(t, capability, driver)

	capability.members = map[encounter.MemberID]encounter.MemberParticipation{
		bob: {Contact: true, Conscious: true, Turn: encounter.TurnParticipationWait},
	}

	out, err := enc.EndTurn(&encounter.EndTurnInput{Member: alice})
	require.NoError(t, err)

	require.Equal(t, bob, out.Next, "the clock rests on the player it is waiting for")
	require.Empty(t, viewsOf(driver, bob), "and nobody answered for him")
	require.False(t, turnEndedFor(t, enc, bob))
}

// TestDrivenIsAParticipationWordAndAnUnknownOneIsNot is the validation half:
// participationNow's switch learned exactly one new word, and is no more
// permissive than it was about any other.
func TestDrivenIsAParticipationWordAndAnUnknownOneIsNot(t *testing.T) {
	driven := &scriptedParticipation{assessment: &encounter.ParticipationAssessment{
		Members: []encounter.MemberParticipation{
			{Member: alice, Contact: true, Conscious: true, Turn: encounter.TurnParticipationDriven},
		},
	}}
	_, err := encounter.NewEncounter(participationSetup(driven,
		encounter.MemberInput{ID: alice, Kind: encounter.KindPlayer, Position: spatial.Position{X: 0, Y: 2}},
	))
	require.NoError(t, err, "driven is a word this composition knows")

	compelled := &scriptedParticipation{assessment: &encounter.ParticipationAssessment{
		Members: []encounter.MemberParticipation{
			{Member: alice, Contact: true, Conscious: true, Turn: encounter.TurnParticipation("compelled")},
		},
	}}
	_, err = encounter.NewEncounter(participationSetup(compelled,
		encounter.MemberInput{ID: alice, Kind: encounter.KindPlayer, Position: spatial.Position{X: 0, Y: 2}},
	))
	require.ErrorIs(t, err, encounter.ErrInvalidData, "a word nobody wrote is still refused")
}

func TestObservedRecoveryKeepsTurnWithAnotherStabilizedAlly(t *testing.T) {
	enc, capability := prepareDyingVictory(t)
	capability.members[alice] = encounter.MemberParticipation{Down: true, Turn: encounter.TurnParticipationAutoPass}
	_, err := enc.Recheck(&encounter.RecheckInput{Members: []encounter.MemberID{alice}})
	require.NoError(t, err)
	require.Equal(t, bob, clockState(t, enc, bob).Active)
	capability.keepTurnOrder = false
	capability.members[bob] = encounter.MemberParticipation{Contact: true, Conscious: true, Turn: encounter.TurnParticipationWait}
	_, err = recordOne(enc, &encounter.RecordInput{
		Kind: encounter.OutcomeDeathSave, Actor: bob,
		DeathSave: &encounter.DeathSaveDetail{Roll: 20, Outcome: "recovered", Recovered: true, HPRestored: 1, SuccessesNeeded: 3, FailuresRemaining: 3, Continuation: "keep_turn", PresentationID: "natural-20"},
	})
	require.NoError(t, err)
	require.Equal(t, encounter.ClockTurn, clockState(t, enc, bob).Kind, "natural20 must retain its explicit current-turn continuation")
	require.Equal(t, bob, clockState(t, enc, bob).Active)
}

// Door: a participation pass, with the turn order kept. Every member left
// in a kept one-sided fight is reported for removal: the last one's removal
// would empty the fight, and a fight with no members has ended. It ends by
// defeat — its members went down — through the dissolve path, the last
// member named on the ending (rpg-project#2074).
func TestAPassThatRemovesTheLastMemberOfAKeptFightEndsItByDefeat(t *testing.T) {
	enc, capability := prepareDyingVictory(t)
	from, err := enc.NextStorySeq()
	require.NoError(t, err)

	capability.members[alice] = encounter.MemberParticipation{Down: true, Turn: encounter.TurnParticipationRemove}
	capability.members[bob] = encounter.MemberParticipation{Down: true, Turn: encounter.TurnParticipationRemove}
	_, err = recordOne(enc, &encounter.RecordInput{
		Kind: encounter.OutcomeMissed, Actor: bob, Targets: []encounter.MemberID{alice},
	})
	require.NoError(t, err)

	require.Empty(t, enc.ToData().Bubbles, "the fight is gone")
	settled, err := enc.Settlement(&encounter.SettlementInput{FromSeq: from})
	require.NoError(t, err)
	require.Len(t, settled.FightsEnded, 1, "and it ended, once, out loud")
	require.Equal(t, encounter.DissolveByDefeat, settled.FightsEnded[0].Cause)
	require.Len(t, settled.FightsEnded[0].Members, 1, "the last member is named on the ending")
	require.Len(t, settled.LeftFights, 1, "the other left a fight that went on")
	require.NotEqual(t, settled.LeftFights[0].Member, settled.FightsEnded[0].Members[0])
}
