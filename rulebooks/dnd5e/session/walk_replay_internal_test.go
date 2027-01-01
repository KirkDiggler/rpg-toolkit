// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/play/record"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

func TestStandaloneWalkReplayRequiresRecipientEvidence(t *testing.T) {
	const act = "move:real"
	moved := record.Entry{Seq: 10, Audience: []core.EntityID{"alice", "bob"}, Payload: []byte(`{"beat":"moved","member":"alice","position":{"x":-5,"y":12}}`), Tags: map[string]string{encounter.ActTag: act}}
	own := record.Entry{Seq: 11, Payload: []byte(`{"schema":1,"recipient":"alice","source_seq":10,"mover":"alice","from":{"x":-4,"y":11},"to":{"x":-5,"y":12},"own":true,"visible":[{"x":-5,"y":12}]}`), Tags: map[string]string{encounter.ActTag: act, "tag": "walk_replay_cut"}}
	peer := record.Entry{Seq: 12, Payload: []byte(`{"schema":1,"recipient":"bob","source_seq":10,"mover":"alice","from":{"x":-4,"y":11},"to":{"x":-5,"y":12},"own":false,"sight":{"seen":{"state":"known","x":-5,"y":12,"down":false,"dead":false,"blocks_movement":false},"confirmed_at":0,"current_via":["sight"]}}`), Tags: map[string]string{encounter.ActTag: act, "tag": "walk_replay_cut"}}
	bob, err := readStandaloneWalk(walkReplayInput{recipient: "bob", source: moved, entries: []record.Entry{own, peer}})
	require.NoError(t, err)
	require.Equal(t, spatial.Position{X: -4, Y: 11}, bob.from)
	require.Equal(t, spatial.Position{X: -5, Y: 12}, bob.to)
	require.NotNil(t, bob.sight)
	require.False(t, bob.own)

	duplicate := peer
	duplicate.Seq++
	notTold := moved
	notTold.Audience = []core.EntityID{"alice"}
	for _, tc := range []struct {
		name string
		in   walkReplayInput
	}{
		{name: "another recipient's receipt", in: walkReplayInput{recipient: "bob", source: moved, entries: []record.Entry{own}}},
		{name: "relayed landing", in: walkReplayInput{recipient: "carol", source: moved, entries: []record.Entry{own, peer}}},
		{name: "duplicate receipt", in: walkReplayInput{recipient: "bob", source: moved, entries: []record.Entry{own, peer, duplicate}}},
		{name: "receipt recipient outside audience", in: walkReplayInput{recipient: "alice", source: notTold, entries: []record.Entry{own, peer}}},
		{name: "additional action effect", in: walkReplayInput{recipient: "bob", source: moved, entries: []record.Entry{own, peer, {Seq: 13, Payload: []byte(`{"beat":"tick","tick":1}`)}}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := readStandaloneWalk(tc.in)
			require.Error(t, err)
			require.Nil(t, got)
		})
	}
}
