// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// downParticipation reports the members named down, and nobody else.
type downParticipation struct{ down []MemberID }

func (downParticipation) Standing([]MemberID) ([]MemberID, error) { return nil, nil }

func (d downParticipation) Assess(members []MemberID) (*ParticipationAssessment, error) {
	return testAssessmentFromDown(members, d.down), nil
}

// TestWhyAWriterCannotWriteInAThing is the three conditions a routine writes
// in a thing under (rpg-project#1409): the thing is on the floor, within the
// writer's reach, and the writer is up. A routine can be stepped by a beat only
// while its creature is up, so the down case is asked of the one door every
// write goes through rather than through a scene.
func TestWhyAWriterCannotWriteInAThing(t *testing.T) {
	no := false
	open := func(down ...MemberID) *Encounter {
		caps := journalTestCapabilities()
		caps.Participation = downParticipation{down: down}
		enc, err := NewEncounter(&SetupInput{
			Field: FieldInput{
				Canvas:  openAir(),
				Regions: []RegionInput{rectRegion("hall", 0, 0, 10, 10)},
				Props: []PropInput{{
					ID: "book", Holdable: true, Ref: "test:props:book", At: spatial.Position{X: 2, Y: 1},
					BlocksMovement: &no, BlocksLineOfSight: &no,
				}},
			},
			Members: []MemberInput{
				{ID: "near", Kind: KindMonster, Position: spatial.Position{X: 3, Y: 1}},
				{ID: "far", Kind: KindMonster, Position: spatial.Position{X: 8, Y: 8}},
				{ID: "alice", Kind: KindPlayer, Position: spatial.Position{X: 1, Y: 1}},
			},
			Endings:      []EndingInput{{Key: "called", Trigger: TriggerExternal{}}},
			Capabilities: caps,
		})
		require.NoError(t, err)
		return enc
	}
	why := func(enc *Encounter, member MemberID) string {
		t.Helper()
		reason, err := enc.whyNotWritable(member, "book")
		require.NoError(t, err)
		return reason
	}

	enc := open()
	require.Empty(t, why(enc, "near"), "up, beside a thing on the floor: nothing is in the way")
	require.Equal(t, "the thing is out of reach", why(enc, "far"))
	require.Equal(t, "the writer is down", why(open("near"), "near"))

	_, err := enc.Hold(&HoldInput{Member: "alice", Target: "book", Range: 5})
	require.NoError(t, err)
	require.Equal(t, "the thing is carried by alice", why(enc, "near"), "carried is asked before reach")
}
