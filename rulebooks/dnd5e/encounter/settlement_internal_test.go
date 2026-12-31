// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/play/record"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// A down beat told before beats carried the fallen member's kind is still a
// fall, and its kind comes from the roster. White-box because no verb writes
// the old shape any more: the beat is appended as a saved world would hold it.
func TestAnOldDownBeatTakesItsKindFromTheRoster(t *testing.T) {
	enc := settlementPair(t)
	baseline, err := enc.NextStorySeq()
	require.NoError(t, err)

	_, err = enc.appendBeat(&record.AppendInput{
		Audience: enc.rosterIDs(), Tags: map[string]string{"tag": "outcome"},
		Payload: []byte(`{"beat":"down","member":"goblin"}`),
	})
	require.NoError(t, err)

	settled, err := enc.Settlement(&SettlementInput{FromSeq: baseline})
	require.NoError(t, err)
	require.Len(t, settled.Falls, 1)
	require.Equal(t, MemberID("goblin"), settled.Falls[0].Member)
	require.Equal(t, KindMonster, settled.Falls[0].Kind, "the roster answers the kind the old beat did not carry")
}

// A transferred beat that does not say who moved, or names no clock it could
// move to, is refused: a settlement that skipped it would say nobody left a
// fight when the record says somebody moved (rpg-project#2074). White-box
// because no verb writes either shape.
func TestATransferBeatThatDoesNotSayWhatItMustIsRefused(t *testing.T) {
	for name, payload := range map[string]string{
		"no member":   `{"beat":"transferred","to":"world"}`,
		"no clock":    `{"beat":"transferred","member":"goblin"}`,
		"lunch clock": `{"beat":"transferred","member":"goblin","to":"lunch"}`,
		"bad round":   `{"beat":"transferred","member":"goblin","to":"turn","round":"one"}`,
	} {
		t.Run(name, func(t *testing.T) {
			enc := settlementPair(t)
			baseline, err := enc.NextStorySeq()
			require.NoError(t, err)
			_, err = enc.appendBeat(&record.AppendInput{
				Audience: enc.rosterIDs(), Tags: map[string]string{"tag": "clock"},
				Payload: []byte(payload),
			})
			require.NoError(t, err)

			_, err = enc.Settlement(&SettlementInput{FromSeq: baseline})
			require.ErrorIs(t, err, ErrInvalidData)
		})
	}
}

// settlementPair is alice and a goblin in plain sight, with nobody down.
func settlementPair(t *testing.T) *Encounter {
	t.Helper()
	enc, err := NewEncounter(&SetupInput{
		Field: FieldInput{Canvas: openAir(), Regions: []RegionInput{rectRegion("crypt", 0, 0, 12, 12)}},
		Members: []MemberInput{
			{ID: "alice", Kind: KindPlayer, Position: spatial.Position{X: 0, Y: 2}},
			{ID: "goblin", Kind: KindMonster, Position: spatial.Position{X: 0, Y: 10}},
		},
		Endings: []EndingInput{{Key: "called", Trigger: TriggerExternal{}}},
		Capabilities: Capabilities{
			Sight:         everyoneSeesTheWholeMap{},
			Equipment:     UnobservedEquipment{},
			HeldStatuses:  UnobservedEquipment{},
			Sheets:        zeroSheets{},
			Participation: everyoneStanding{},
			Initiative:    orderAsGiven{},
			Driver:        passDriver{},
			Actors: Actors{
				Striker:   passStriker{},
				Mover:     quietMover{},
				Announcer: quietAnnouncer{},
			},
		},
	})
	require.NoError(t, err)
	return enc
}
