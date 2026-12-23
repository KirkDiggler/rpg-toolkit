// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

// table_retired_internal_test.go pins rpg-toolkit#3120: a member holds no
// table of its own, so the run never writes one, yet a blob that still
// carries one — on a seated member or on one waiting in reserve — is REFUSED
// on load, never loaded with the policy silently dropped.

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// tableRetiredBlob is a saved run with alice seated and a goblin waiting in
// reserve, as bytes.
func tableRetiredBlob(t *testing.T) string {
	t.Helper()
	enc, err := NewEncounter(&SetupInput{
		Field:        FieldInput{Canvas: openAir(), Regions: []RegionInput{rectRegion("hall", 0, 0, 10, 10)}},
		Members:      []MemberInput{{ID: "alice", Kind: KindPlayer, Position: spatial.Position{X: 1, Y: 1}}},
		Endings:      []EndingInput{{Key: "called", Trigger: TriggerExternal{}}},
		Capabilities: appearanceTestCapabilities(),
	})
	require.NoError(t, err)
	_, err = enc.Join(&JoinInput{
		Member: "goblin", Kind: KindMonster, Cell: spatial.Position{X: 3, Y: 1}, Arrives: TriggerRound{Round: 99},
	})
	require.NoError(t, err)
	raw, err := json.Marshal(enc.ToData())
	require.NoError(t, err)
	require.NotContains(t, string(raw), `"table"`, "the run writes no table, seated or reserved")

	return string(raw)
}

func loadTableRetiredBlob(t *testing.T, blob string) error {
	t.Helper()
	var data EncounterData
	require.NoError(t, json.Unmarshal([]byte(blob), &data))
	_, err := LoadEncounter(&LoadEncounterInput{Data: data, Capabilities: appearanceTestCapabilities()})

	return err
}

const retiredTableKey = `"table":{"time":[{"weight":1,"hold":true}]},`

func TestASavedRunWithNoTableLoads(t *testing.T) {
	require.NoError(t, loadTableRetiredBlob(t, tableRetiredBlob(t)))
}

func TestASeatedMemberCarryingATableIsRefusedOnLoad(t *testing.T) {
	clean := tableRetiredBlob(t)
	edited := strings.Replace(clean, `"id":"alice",`, `"id":"alice",`+retiredTableKey, 1)
	require.NotEqual(t, clean, edited, "precondition: the key really is in the bytes")

	err := loadTableRetiredBlob(t, edited)
	require.ErrorIs(t, err, ErrInvalidData)
	require.ErrorContains(t, err, "alice")
}

func TestAReservedMemberCarryingATableIsRefusedOnLoad(t *testing.T) {
	clean := tableRetiredBlob(t)
	edited := strings.Replace(clean, `"id":"goblin",`, `"id":"goblin",`+retiredTableKey, 1)
	require.NotEqual(t, clean, edited, "precondition: the key really is in the bytes")

	err := loadTableRetiredBlob(t, edited)
	require.ErrorIs(t, err, ErrInvalidData)
	require.ErrorIs(t, err, ErrBadMember)
	require.ErrorContains(t, err, "goblin")
}

func TestAnEmptyTableKeyStillLoads(t *testing.T) {
	clean := tableRetiredBlob(t)
	edited := strings.Replace(clean, `"id":"alice",`, `"id":"alice","table":{},`, 1)
	require.NotEqual(t, clean, edited, "precondition: the key really is in the bytes")

	require.NoError(t, loadTableRetiredBlob(t, edited), "an empty table described no policy, as before")

	reserved := strings.Replace(clean, `"id":"goblin",`, `"id":"goblin","table":{},`, 1)
	require.NotEqual(t, clean, reserved, "precondition: the key really is in the reserve entry's bytes")
	require.NoError(t, loadTableRetiredBlob(t, reserved), "nor did an empty table on a reserved member")
}

func TestAJoinerCarryingATableIsRefused(t *testing.T) {
	enc, err := NewEncounter(&SetupInput{
		Field:        FieldInput{Canvas: openAir(), Regions: []RegionInput{rectRegion("hall", 0, 0, 10, 10)}},
		Members:      []MemberInput{{ID: "alice", Kind: KindPlayer, Position: spatial.Position{X: 1, Y: 1}}},
		Endings:      []EndingInput{{Key: "called", Trigger: TriggerExternal{}}},
		Capabilities: appearanceTestCapabilities(),
	})
	require.NoError(t, err)
	table := Table{AnswerTime: {{Weight: 1, Hold: true}}}
	for _, arrives := range []Trigger{nil, TriggerRound{Round: 99}} {
		_, err = enc.Join(&JoinInput{
			Member: "goblin", Kind: KindMonster, Cell: spatial.Position{X: 3, Y: 1}, Table: table, Arrives: arrives,
		})
		require.ErrorIs(t, err, ErrBadMember, "seated or reserved, a joiner's table is refused at the door")
	}
}
