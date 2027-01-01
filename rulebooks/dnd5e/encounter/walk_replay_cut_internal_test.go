// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

func TestWalkReplayCutRequiresWitnessOfBothEnds(t *testing.T) {
	for _, tc := range []struct {
		name                                  string
		origin, landing, ownerCut, witnessCut bool
	}{
		{name: "continuous", origin: true, landing: true, ownerCut: true, witnessCut: true},
		{name: "unseen", ownerCut: true},
		{name: "landing alone", landing: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			light := &lightsUp{seeing: map[MemberID]bool{"alice": true, "bob": tc.origin}}
			in := postedSetup(light,
				MemberInput{ID: "bob", Kind: KindPlayer, Position: spatial.Position{X: 2, Y: 1}})
			from, to := spatial.Position{X: 1, Y: 1}, spatial.Position{X: 1, Y: 2}
			in.Members[0].Position = from
			e, err := NewEncounter(in)
			require.NoError(t, err)
			light.seeing["bob"] = tc.landing
			act, err := e.OpenAct(&OpenActInput{Verb: "move"})
			require.NoError(t, err)
			step, err := e.Step(&StepInput{Member: "alice", To: to, EndWalk: true, RetainWalkCut: true})
			require.NoError(t, err)
			require.Nil(t, step.Stopped)
			require.NoError(t, e.CloseAct())
			read, err := e.ReadRecord(&ReadRecordInput{})
			require.NoError(t, err)
			observed := map[MemberID]bool{}
			for _, e := range read.Entries {
				if e.Seq == step.Seq {
					require.Equal(t, tc.landing, slices.Contains(e.Audience, "bob"), "legacy landing witness is unchanged")
				}
				if e.Tags["tag"] != "walk_replay_cut" {
					continue
				}
				require.Empty(t, e.Audience)
				require.Equal(t, act.Act, e.Tags[ActTag])
				cut, err := ReadWalkReplayCut(e)
				require.NoError(t, err)
				require.Equal(t, step.Seq, cut.Source)
				require.Equal(t, from, cut.From)
				require.Equal(t, to, cut.To)
				observed[cut.Recipient] = true
			}
			require.Equal(t, tc.ownerCut, observed["alice"], "owner's step is complete only without unsupported consequences")
			require.Equal(t, tc.witnessCut, observed["bob"], "a landing alone cannot authorize the origin or a direct walk")
		})
	}
}

func TestWalkReplayRejectsRememberedOrigin(t *testing.T) {
	light := &lightsUp{seeing: map[MemberID]bool{"alice": true, "bob": true}}
	in := postedSetup(light, MemberInput{ID: "bob", Kind: KindPlayer, Position: spatial.Position{X: 2, Y: 1}})
	from, to := spatial.Position{X: 1, Y: 1}, spatial.Position{X: 1, Y: 2}
	in.Members[0].Position = from
	e, err := NewEncounter(in)
	require.NoError(t, err)
	old, err := e.intelLog.On(sightMember("bob"), sightMember("alice"))
	require.NoError(t, err)
	_, err = e.OpenAct(&OpenActInput{Verb: "move"})
	require.NoError(t, err)
	_, err = e.Step(&StepInput{Member: "alice", To: to, EndWalk: true, RetainWalkCut: true})
	require.NoError(t, err)
	landing, err := e.intelLog.On(sightMember("bob"), sightMember("alice"))
	require.NoError(t, err)
	action := executedAction{from: from, to: to}
	require.True(t, continuousWalkSight(old, landing, action))
	old.CurrentVia = nil // retain the valid origin payload, but only as memory
	require.False(t, continuousWalkSight(old, landing, action))
}
