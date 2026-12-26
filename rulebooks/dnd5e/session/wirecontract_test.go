// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// TestFalseIsAnAnswerOnTheWire pins that a blocking flag which is FALSE still
// appears in the JSON.
//
// # Why this needs a test of its own
//
// `omitempty` on a bool drops the key when the value is false, and the case
// that breaks is the one this seam exists to express: a pile of bones is walked
// THROUGH and seen OVER, so both of its answers are false, and with omitempty
// it serialises as a ref and a cell and nothing else. A non-Go client cannot
// tell that from a prop nobody declared blocking for — which is precisely the
// ambiguity the composition spends a *bool to prevent one layer down
// (rpg-toolkit#1033), arriving back at the wire.
//
// Found by Copilot on rpg-toolkit#1136. The fix shipped UNPINNED: putting
// omitempty back passed the entire suite, so this asserts the bytes rather than
// the Go value, because the Go value is identical either way.
func TestFalseIsAnAnswerOnTheWire(t *testing.T) {
	atlas := session.Atlas{
		Props: []session.AtlasProp{{
			Ref:               "bones",
			At:                spatial.Position{X: 1, Y: 2},
			BlocksMovement:    false,
			BlocksLineOfSight: false,
		}},
		Boundaries: []session.AtlasBoundary{{
			From:              spatial.Position{X: 0, Y: 0},
			To:                spatial.Position{X: 1, Y: 0},
			BlocksMovement:    false,
			BlocksLineOfSight: false,
		}},
		// A curtain is walked through, seen through, not holdable, and not
		// lootable. The placement has to say all four.
		Placed: []session.AtlasPlacedProp{{
			ID:                "curtain",
			Placement:         session.FootprintPlacement{Width: 5, Depth: 0.5},
			BlocksMovement:    false,
			BlocksLineOfSight: false,
			Holdable:          false,
		}},
	}

	raw, err := json.Marshal(atlas)
	require.NoError(t, err)

	// Decoded generically, the way a client that is not this package sees it.
	var wire struct {
		Props  []map[string]json.RawMessage `json:"props"`
		Walls  []map[string]json.RawMessage `json:"boundaries"`
		Placed []map[string]json.RawMessage `json:"placed"`
	}
	require.NoError(t, json.Unmarshal(raw, &wire))
	require.Len(t, wire.Props, 1)
	require.Len(t, wire.Walls, 1)
	require.Len(t, wire.Placed, 1)

	for _, field := range []string{"blocks_movement", "blocks_line_of_sight"} {
		require.Contains(t, wire.Props[0], field,
			"a prop that blocks neither must still SAY it blocks neither: %s", raw)
		require.Equal(t, "false", string(wire.Props[0][field]))

		require.Contains(t, wire.Walls[0], field,
			"and so must a boundary: %s", raw)
		require.Equal(t, "false", string(wire.Walls[0][field]))

		require.Contains(t, wire.Placed[0], field,
			"and so must a placement, which answers the same two questions: %s", raw)
		require.Equal(t, "false", string(wire.Placed[0][field]))
	}

	for _, field := range []string{"holdable", "lootable"} {
		require.Contains(t, wire.Placed[0], field,
			"a rectangle without this affordance must SAY so: %s", raw)
		require.Equal(t, "false", string(wire.Placed[0][field]))
	}
}

// TestWallHeightOmitemptyIsDeliberateOnTheWire pins the height field's BYTES
// both ways, because its contract is the opposite of its two bool siblings
// above: for blocks_movement/blocks_line_of_sight, false must be SAID; for
// height, zero must be UNSAID. That asymmetry is safe only because 0 is
// unauthorable (the YAML bounds are [1,3], raise-only — rpg-project#273), so
// an absent key can only ever mean "not authored, render the standard
// height". A nonzero authored multiplier must be emitted verbatim, and the
// default case must omit the key — a tag regression in either direction
// passes every Go-value test, so this asserts the bytes.
func TestWallHeightOmitemptyIsDeliberateOnTheWire(t *testing.T) {
	atlas := session.Atlas{
		Boundaries: []session.AtlasBoundary{
			{From: spatial.Position{X: 0, Y: 0}, To: spatial.Position{X: 1, Y: 0},
				BlocksMovement: true, BlocksLineOfSight: true, Height: 2.5},
			{From: spatial.Position{X: 0, Y: 1}, To: spatial.Position{X: 1, Y: 1},
				BlocksMovement: true, BlocksLineOfSight: true},
		},
	}

	raw, err := json.Marshal(atlas)
	require.NoError(t, err)

	var wire struct {
		Walls []map[string]json.RawMessage `json:"boundaries"`
	}
	require.NoError(t, json.Unmarshal(raw, &wire))
	require.Len(t, wire.Walls, 2)

	require.Contains(t, wire.Walls[0], "height", "an authored multiplier is emitted: %s", raw)
	require.Equal(t, "2.5", string(wire.Walls[0]["height"]), "verbatim, never rescaled")
	require.NotContains(t, wire.Walls[1], "height",
		"no authored height omits the key — a reader maps absence to the standard height: %s", raw)
}

// TestEmptyDeclarationsIsAnAnswerOnTheWire is TestFalseIsAnAnswerOnTheWire's
// own claim asked of a list rather than a bool. An explicitly empty list
// marshals as [] rather than a missing entry or null. The fixture tests the
// wire shape, not which declarations free roam offers.
func TestEmptyDeclarationsIsAnAnswerOnTheWire(t *testing.T) {
	out := session.AffordOutput{Clock: session.ClockWorld, Declarations: []session.Declaration{}}

	raw, err := json.Marshal(out)
	require.NoError(t, err)

	var wire map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(raw, &wire))
	require.Contains(t, wire, "declarations",
		"an empty answer must still be a key on the wire: %s", raw)
	require.JSONEq(t, "[]", string(wire["declarations"]))
}

// TestTheHoldingsWireNamesMatchTheContract pins the JSON names of the atlas
// shapes rpg-project#368 added to this seam.
//
// # Why the bytes rather than the Go values
//
// A tag regression is INVISIBLE to every other test in this package: the Go
// field keeps its name, every scene keeps passing, and the only thing that
// changes is what a host reading these as JSON sees. The names here are the
// proto's names — `id`, `at`, `holdable` — and a key that silently stopped
// matching would leave the map undecodable on the far side while the whole
// suite stayed green.
//
// `holdable` must be SAID when false, on AtlasProp's own stated rule — a
// thing nobody declared holdable is scenery, and a client reading a missing
// key cannot tell that from an older server.
func TestTheHoldingsWireNamesMatchTheContract(t *testing.T) {
	keys := func(v any) map[string]json.RawMessage {
		raw, err := json.Marshal(v)
		require.NoError(t, err)
		var out map[string]json.RawMessage
		require.NoError(t, json.Unmarshal(raw, &out))
		return out
	}

	t.Run("an exit on the map", func(t *testing.T) {
		exit := keys(session.AtlasExit{ID: "front-gate", At: spatial.Position{X: 1, Y: 1}})
		require.Equal(t, `"front-gate"`, string(exit["id"]))
		require.Contains(t, exit, "at")
	})

	t.Run("a prop that cannot be picked up still says so", func(t *testing.T) {
		scenery := keys(session.AtlasProp{Ref: "pillar", Holdable: false})
		require.Contains(t, scenery, "holdable",
			"false is the ANSWER — a thing nobody declared holdable IS scenery — and a "+
				"client reading a missing key cannot tell that from an older server")
		require.Equal(t, "false", string(scenery["holdable"]))
		require.NotContains(t, scenery, "id",
			"but an unnamed placement spends no key: most props have no author's name, "+
				"and empty and absent are the same fact")

		named := keys(session.AtlasProp{Ref: "reliquary", ID: "heirloom", Holdable: true})
		require.Equal(t, `"heirloom"`, string(named["id"]))
		require.Equal(t, "true", string(named["holdable"]))
	})
}

// TestTheStatusPreviewRowWireNamesMatchTheContract pins the JSON names of
// the status rows a declaration and its candidates carry (rpg-project#520,
// session-plan P5) — `status_rows`, and on each row `id`, `holder`, `ref`,
// `title`, `detail`, `state`, `does`, `to`, `participation`, `why`,
// `from_kind` and `from_id` — and their enum values' bytes. The legacy
// effect rows (`effects`, `held_effects`) are retired: no declaration or
// candidate spends either key.
//
// The words a row may lack (`detail`, `does`, `to`, `why`, the origin) are
// OMITTED when empty: a row with no line and a row whose line is empty are
// the same fact. `status_rows` is omitted on a declaration that carries
// none, because a repeated field has no presence to preserve.
func TestTheStatusPreviewRowWireNamesMatchTheContract(t *testing.T) {
	keys := func(v any) map[string]json.RawMessage {
		raw, err := json.Marshal(v)
		require.NoError(t, err)
		var out map[string]json.RawMessage
		require.NoError(t, json.Unmarshal(raw, &out))
		return out
	}

	row := keys(session.StatusPreviewRow{
		ID: "alice:raging@rage-1:hits harder", Holder: "alice", Ref: "dnd5e:statuses:raging", Title: "Raging",
		Detail: "what it is", State: session.EffectApplies, Does: "+2", To: "damage",
		Participation: session.ContributesNow, Why: "why here", FromKind: "ref", FromID: "dnd5e:features:rage",
		Giver: "alice",
	})
	for key, want := range map[string]string{
		"id": `"alice:raging@rage-1:hits harder"`, "holder": `"alice"`, "ref": `"dnd5e:statuses:raging"`,
		"title": `"Raging"`, "detail": `"what it is"`, "state": `"applies"`, "does": `"+2"`, "to": `"damage"`,
		"participation": `"contributes_now"`, "why": `"why here"`, "from_kind": `"ref"`, "from_id": `"dnd5e:features:rage"`,
		"giver": `"alice"`,
	} {
		require.Equal(t, want, string(row[key]), key)
	}

	for state, want := range map[session.EffectState]string{
		session.EffectApplies: `"applies"`, session.EffectDoesNotApply: `"does_not_apply"`,
		session.EffectDepends: `"depends"`, session.EffectNotBearing: `"not_bearing"`,
	} {
		require.Equal(t, want, string(keys(session.StatusPreviewRow{State: state})["state"]))
	}
	require.Equal(t, `"later_choice"`, string(keys(session.StatusPreviewRow{Participation: session.LaterChoice})["participation"]))
	require.Equal(t, `"unknown"`, string(keys(session.StatusPreviewRow{Participation: session.ParticipationUnknown})["participation"]))

	bare := keys(session.StatusPreviewRow{ID: "x", State: session.EffectNotBearing, Participation: session.ContributesNow})
	for _, key := range []string{"detail", "does", "to", "why", "from_kind", "from_id", "giver"} {
		require.NotContains(t, bare, key, "an empty %s spends no key", key)
	}

	carried := keys(session.Declaration{
		StatusRows: []session.StatusPreviewRow{{ID: "a"}},
		Candidates: []session.TargetCandidate{{Member: "g", StatusRows: []session.StatusPreviewRow{{ID: "a"}}}},
	})
	require.Contains(t, carried, "status_rows")
	require.NotContains(t, carried, "effects", "the legacy rows are retired")
	var candidates []map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(carried["candidates"], &candidates))
	require.Contains(t, candidates[0], "status_rows")
	require.NotContains(t, candidates[0], "effects")
	require.NotContains(t, candidates[0], "held_effects")

	bareDeclaration := keys(session.Declaration{Candidates: []session.TargetCandidate{{Member: "g"}}})
	require.NotContains(t, bareDeclaration, "status_rows", "a declaration with no rows spends no key")
	var bareCandidates []map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(bareDeclaration["candidates"], &bareCandidates))
	require.NotContains(t, bareCandidates[0], "status_rows", "nor does a candidate that answers as declared")
}

// TestTheApproachWireNameMatchesTheContract pins TargetCandidate's
// `approach` (rpg-project#872 D4, rpg-api-protos#420's field 6): the cell
// when a walk this turn reaches the candidate, and no key at all when none
// is named.
func TestTheApproachWireNameMatchesTheContract(t *testing.T) {
	keys := func(v any) map[string]json.RawMessage {
		raw, err := json.Marshal(v)
		require.NoError(t, err)
		var out map[string]json.RawMessage
		require.NoError(t, json.Unmarshal(raw, &out))
		return out
	}
	cell := spatial.Position{X: -3, Y: 8}
	named := keys(session.TargetCandidate{Member: "gate-1", Approach: &cell})
	require.Contains(t, named, "approach")
	var got spatial.Position
	require.NoError(t, json.Unmarshal(named["approach"], &got))
	require.Equal(t, cell, got)
	require.NotContains(t, keys(session.TargetCandidate{Member: "gate-1"}), "approach", "no cell spends no key")
}
