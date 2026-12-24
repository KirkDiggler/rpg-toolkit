// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// status_origin_internal_test.go: a granted status names what gave it
// (rpg-project#1932): a line's owner, the prop or the creature it was said
// to or done to; a state's creature (state_status_test.go and the role and
// sighting tests pin that one).

// TestALinesStatusComesFromTheCreatureItWasSaidTo: alice's line to the
// guard gives her Held, from the guard.
func TestALinesStatusComesFromTheCreatureItWasSaidTo(t *testing.T) {
	enc := receiverHall(t, 2, []Option{holdLine("hold-speaker", string(RecognitionSpeaker))})
	out := sayTo(t, enc, "hold-speaker")
	require.Len(t, out.Statuses, 1)
	require.Equal(t, StatusOrigin{Kind: StatusOriginMember, ID: string(postedGuard)}, out.Statuses[0].From)
	require.Equal(t, "member:"+string(postedGuard), out.Statuses[0].From.String())
}

// TestADeedsStatusComesFromThePropItWasDoneTo: alice rings a bell whose
// deed blesses her; Blessed is from the bell, its id verbatim, however it
// is spelled.
func TestADeedsStatusComesFromThePropItWasDoneTo(t *testing.T) {
	const bell PropID = "the-mad-king/chapel-bell"
	no := false
	g := soListener(t, tkGuard, 2, 1, soRecipe(t), nil)
	in := postedSetup(everyoneSeesTheWholeMap{}, g, spPerson("bob", 4))
	in.Field.Props = []PropInput{{
		ID: bell, Ref: "dnd5e:props:test:bell", At: spatial.Position{X: 1, Y: 2},
		BlocksMovement: &no, BlocksLineOfSight: &no,
		Options: []Option{{
			ID: "ring", Do: "You ring the bell.", Success: []Answer{{Weight: 1}},
			Grants: []RowGrant{{Row: 0, Consequence: Consequence{ApplyStatus: &StatusGrant{
				ID: "blessed", Status: json.RawMessage(`{"name":"Blessed"}`), To: "speaker",
			}}}},
		}},
	}}
	enc, err := NewEncounter(in)
	require.NoError(t, err)

	out, err := enc.Interact(&InteractInput{Range: rsReach, Actor: "alice", Prop: bell, OptionID: "ring", Roller: wakeRollsOne{}})
	require.NoError(t, err)
	require.Len(t, out.Statuses, 1)
	require.Equal(t, StatusOrigin{Kind: StatusOriginProp, ID: string(bell)}, out.Statuses[0].From)
	require.Equal(t, "prop:the-mad-king/chapel-bell", out.Statuses[0].From.String())
}
