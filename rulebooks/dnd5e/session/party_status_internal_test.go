// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"context"
	"encoding/json"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// party_status_internal_test.go is SEVERAL RECEIVERS, ALL OR NOTHING
// (rpg-project#990) at the one place a session gives a row's statuses
// ([Manager.giveStatuses]), on a plain store, where a landed sheet is saved
// at once. Through Speak, a receiver the rules have no sheet for is refused
// earlier, by the verb's own sight (party_status_test.go); this pins the
// give itself, so a later route that reaches it cannot keep half a line.

// heldEntry is the hold as a site writes it.
var heldEntry = json.RawMessage(`{"name":"Held","changes":[{"cannot":["move"]}],` +
	`"maintenance":[{"ends_on":"fight starts"},{"ends_on":"run"}],"again":"refused"}`)

// heldGrant is the hold, given to who by the cook's line, the origin the
// encounter names for it.
func heldGrant(who encounter.MemberID) encounter.GrantedStatus {
	return encounter.GrantedStatus{Member: who, Grant: encounter.StatusGrant{ID: "held", To: "party_in_sight",
		Status: heldEntry}, From: encounter.StatusOrigin{Kind: encounter.StatusOriginMember, ID: "cook"}}
}

// givingParty launches two fighters beside a cook on a plain store and opens
// a write scope over the run.
func givingParty(t *testing.T) (*Manager, *strikeCharacters, *writeScope) {
	t.Helper()
	ctx := context.Background()
	sessions := &strikeSessions{byID: map[string]*SessionData{}}
	chars := &strikeCharacters{byID: map[string]*character.Data{
		"alice": strikeFixtureFighter("alice"), "bob": strikeFixtureFighter("bob"),
	}}
	mgr, err := NewManager(&Config{Record: DiscardRecord{}, Acts: Told(DiscardActs{}), Seats: newFakeSeats(), CharacterConfig: newFakeCharacterConfig(),
		PresentationIDs: testPresentationIDs{}, Dice: &scriptedDice{rolls: []int{10, 10, 10, 10, 10, 10}}, TurnDriver: Pass{},
		Sessions:   sessions,
		Encounters: &strikeEncounters{byID: map[string]*encounter.EncounterData{}},
		Characters: chars,
	})
	require.NoError(t, err)
	cook := monsterAt("cook", refs.Monsters.Goblin().String(), 4, 0)
	cook.Faction = "kitchen"
	launchScene(t, mgr, scene{
		Field: encounter.FieldInput{
			Canvas: pointyCanvas(), Regions: []encounter.RegionInput{rectRegion("kitchen", 0, 0, 8, 4)},
			Factions:     []encounter.FactionInput{{ID: "kitchen"}},
			Dispositions: []encounter.DispositionInput{{Between: [2]encounter.FactionID{"kitchen", encounter.FactionParty}, Stance: encounter.StanceNeutral}},
		},
		Endings:  []encounter.EndingInput{{Key: "withdraw", Trigger: encounter.TriggerExternal{}}},
		Party:    []sceneSeat{seatAt("alice", 2, 0), seatAt("bob", 3, 1)},
		Monsters: []dungeonspec.MonsterPlacement{cook},
	})
	// Held is the world's, as a site writing it makes it, and every sheet is
	// on its statuses.
	mgr.worldStatuses = fixedWorldStatuses{"sess": {"held": heldEntry}}
	onStatusesInternal(chars.byID, sessions, "sess")
	scope, err := mgr.openForChange(ctx, "speak", "sess")
	require.NoError(t, err)
	return mgr, chars, scope
}

// Catches a partial give on a plain store: alice's give is asked and good,
// the next receiver's is refused, and alice's sheet was never saved.
func TestARefusedReceiverSavesNoSheetOfTheLine(t *testing.T) {
	mgr, chars, scope := givingParty(t)
	saves := chars.saves
	err := mgr.giveStatuses(context.Background(), scope, "cook",
		[]encounter.GrantedStatus{heldGrant("alice"), heldGrant("nobody")})
	require.ErrorContains(t, err, `"nobody" is not in the run`)
	require.Equal(t, saves, chars.saves, "no sheet of the line was saved")
}

// And the good case: each receiver is given it, and each sheet is saved once.
func TestEveryReceiverIsGivenItOnce(t *testing.T) {
	mgr, chars, scope := givingParty(t)
	saves := chars.saves
	require.NoError(t, mgr.giveStatuses(context.Background(), scope, "cook",
		[]encounter.GrantedStatus{heldGrant("alice"), heldGrant("bob")}))
	require.Equal(t, saves+2, chars.saves, "alice's and bob's sheets, each saved once")
	for _, who := range []string{"alice", "bob"} {
		require.True(t, slices.ContainsFunc(chars.byID[who].Statuses, func(d status.Data) bool { return d.ID == "held" }), "%s holds it", who)
	}
}
