// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/mind/machine"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	dndevents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

func keptStatusFacts(t *testing.T, s keptRun, member string) []string {
	t.Helper()
	facts, err := session.SheetFactsForTest(context.Background(), s.mgr, "sess", member)
	require.NoError(t, err)
	return facts.Statuses
}

// storedHeldRecords is a test-only observation of the provider's stored
// shape. The seam under test uses the public facts, not these record roles.
func storedHeldRecords(t *testing.T, s keptRun, member string) []conditions.LinkedRole {
	t.Helper()
	// Read from statuses, a kept giving's records are the statuses saved
	// under its link: the receiver's status, and the giver's record of it
	// (<id>-kept, [status.KeptSuffix]).
	if held := heldOf(t, s.mgr, "sess", member); held.Statuses {
		var roles []conditions.LinkedRole
		for _, saved := range held.Saved {
			switch saved.ID {
			case "held" + status.KeptSuffix:
				roles = append(roles, conditions.LinkedCoordinator)
			case "held":
				roles = append(roles, conditions.LinkedRecipient)
			}
		}
		return roles
	}
	var blobs []json.RawMessage
	if member == "cook" {
		for _, npc := range s.sessions.byID["sess"].NPCs {
			if npc.ID == member {
				blobs = npc.Conditions
				break
			}
		}
	} else {
		sheet, err := s.characters.GetCharacter(context.Background(), member)
		require.NoError(t, err)
		blobs = sheet.Conditions
	}
	var roles []conditions.LinkedRole
	for _, blob := range blobs {
		record, err := conditions.LoadJSON(blob)
		require.NoError(t, err)
		provider, ok := record.(dndevents.ConditionOriginProvider)
		if !ok {
			continue
		}
		origin := provider.ConditionOrigin()
		if origin.Ref.String() != "site:statuses:held" {
			continue
		}
		linked, ok := record.(*conditions.LinkedCondition)
		require.True(t, ok, "the provider stored a linked record")
		info := linked.LinkedApplicationInfo()
		t.Logf("%s: ref=%s origin=%+v role=%s carriesParts=%t", member, record.Ref(), origin, info.Role, linked.CarriesParts())
		roles = append(roles, info.Role)
	}
	return roles
}

func TestKeptStatusHolderFactsDoNotCountKeeping(t *testing.T) {
	const mark = `{"name":"Held","maintenance":[{"ends_on":"run"}]}`
	for _, tc := range []struct {
		name       string
		definition string
		to         string
		members    []string
		roles      []conditions.LinkedRole
	}{
		// The two ordinary controls claim the legacy shape: an ordinary
		// giving seats a coordinator record, which statuses do not have.
		{"ordinary receiver control", heldStatus, "speaker", []string{"alice"}, []conditions.LinkedRole{conditions.LinkedCoordinator, conditions.LinkedRecipient}},
		{"mark holder control", mark, "speaker", []string{"alice"}, []conditions.LinkedRole{conditions.LinkedCoordinator, conditions.LinkedRecipient}},
		{"kept receivers control", keptDamaged, "party_in_sight", []string{"alice", "bob"}, []conditions.LinkedRole{conditions.LinkedRecipient}},
		{"keeper also receives control", keptDamaged, "spoken_to", []string{"cook"}, []conditions.LinkedRole{conditions.LinkedCoordinator, conditions.LinkedRecipient}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := launchKeptRun(t, tc.definition, tc.to, 0)
			for _, member := range tc.members {
				require.Empty(t, keptStatusFacts(t, s, member), "positive control starts without a status")
			}
			require.NoError(t, s.speak())
			for _, member := range tc.members {
				require.ElementsMatch(t, tc.roles, storedHeldRecords(t, s, member))
				require.Equal(t, []string{"held"}, keptStatusFacts(t, s, member), member)
			}
		})
	}
	t.Run("keeper only", func(t *testing.T) {
		s := launchKeptRun(t, keptDamaged, "speaker", 0)
		require.Empty(t, keptStatusFacts(t, s, "cook"))
		require.NoError(t, s.speak())
		require.Equal(t, []string{"held"}, keptStatusFacts(t, s, "alice"), "the benefit landed")
		require.Equal(t, []conditions.LinkedRole{conditions.LinkedCoordinator}, storedHeldRecords(t, s, "cook"), "the keeper record really is present")
		require.Empty(t, keptStatusFacts(t, s, "cook"), "keeping is not holding")
	})
}

func TestKeptStatusFactsReopenStoredHolderAndKeeperSheets(t *testing.T) {
	s := launchKeptRun(t, keptDamaged, "speaker", 0)
	require.NoError(t, s.speak())
	// Both stored sheets really carry records. A new manager never saw this
	// landing and has only the persisted sheets when it answers facts.
	require.Equal(t, []conditions.LinkedRole{conditions.LinkedRecipient}, storedHeldRecords(t, s, "alice"))
	require.Equal(t, []conditions.LinkedRole{conditions.LinkedCoordinator}, storedHeldRecords(t, s, "cook"))
	reopened, err := session.NewManager(&session.Config{StatusesLive: true,
		Record: session.DiscardRecord{}, Acts: session.Told(session.DiscardActs{}), Seats: newFakeSeats(),
		CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{}, Dice: keptDice{},
		TurnDriver: session.Pass{}, Sessions: s.sessions, Encounters: s.encounters, Characters: s.characters,
	})
	require.NoError(t, err)
	s.mgr = reopened
	require.Equal(t, []string{"held"}, keptStatusFacts(t, s, "alice"))
	require.Empty(t, keptStatusFacts(t, s, "cook"))
}

func keeperCookState(t *testing.T, s keptRun) string {
	t.Helper()
	world, err := s.mgr.LoadWorldForTest(context.Background(), "sess")
	require.NoError(t, err)
	return stateOf(t, world, "cook")
}

func TestKeptStatusGuardReadsOnlyAHolder(t *testing.T) {
	watch := func(sc *scene) {
		cook := &sc.Monsters[0]
		cook.Behaviors = ordinaryBehavior(fixtureCombatTable())
		cook.Behaviors.Instances[0].Instance.Recipe.States = map[string]machine.State{
			"ready": {Transitions: []machine.Transition{{On: "time", To: "guard-passed", When: &machine.Guard{
				Fact: &machine.FactLeaf{Name: encounter.MachineStatus("held"), Op: machine.OpEq, Value: true},
			}}}},
			"guard-passed": {},
		}
	}
	t.Run("holder control", func(t *testing.T) {
		s := launchKeptRunWithDriver(t, session.Driver(), keptDamaged, "spoken_to", 0, watch)
		require.NoError(t, s.wait())
		require.Equal(t, "ready", keeperCookState(t, s))
		require.NoError(t, s.speak())
		require.NoError(t, s.wait())
		require.Equal(t, "guard-passed", keeperCookState(t, s))
	})
	s := launchKeptRunWithDriver(t, session.Driver(), keptDamaged, "speaker", 0, watch)
	require.NoError(t, s.speak())
	require.NoError(t, s.wait())
	require.Equal(t, "ready", keeperCookState(t, s), "status:held must not pass on a keeper-only record")
}

func TestKeptStatusLandingsReachOnlyAHolder(t *testing.T) {
	listen := func(sc *scene) {
		cook := &sc.Monsters[0]
		cook.Behaviors = ordinaryBehavior(fixtureCombatTable())
		ended := machine.Transition{On: encounter.StatusEndedBeat + "held", To: "heard-ended"}
		cook.Behaviors.Instances[0].Instance.Recipe.States = map[string]machine.State{
			"ready":       {Transitions: []machine.Transition{{On: encounter.StatusGivenBeat + "held", To: "heard-given"}, ended}},
			"heard-given": {Transitions: []machine.Transition{ended}},
			"heard-ended": {},
		}
	}
	t.Run("holder control", func(t *testing.T) {
		s := launchKeptRunWithDriver(t, session.Driver(), keptDamaged, "spoken_to", 1, listen)
		require.Equal(t, "ready", keeperCookState(t, s))
		require.NoError(t, s.speak())
		require.Equal(t, "heard-given", keeperCookState(t, s))
		require.NoError(t, s.wait())
		require.Equal(t, "heard-ended", keeperCookState(t, s))
	})
	s := launchKeptRunWithDriver(t, session.Driver(), keptDamaged, "speaker", 1, listen)
	require.Equal(t, "ready", keeperCookState(t, s))
	require.NoError(t, s.speak())
	t.Run("no given moment", func(t *testing.T) {
		require.Equal(t, "ready", keeperCookState(t, s))
	})
	require.NoError(t, s.wait())
	require.Empty(t, keptStatusFacts(t, s, "alice"), "the lapse actually ended the benefit")
	t.Run("no ended moment", func(t *testing.T) {
		require.Equal(t, "ready", keeperCookState(t, s))
	})
}
