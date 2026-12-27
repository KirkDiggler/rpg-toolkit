// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
)

// status_region_check_test.go is A RELOCATE'S PLACE IS THE GIVING'S
// (rpg-project#1932; first written for rpg-project#1318, slice 6d3 of
// rpg-project#989). A world status that relocates writes `- relocate` alone,
// for its words live once, in the world's list, and cannot know a site. The
// giving names the place, `apply_status: { status, to, place: <region> }`,
// and the site's compiler checks it is a region of the site: the session
// asks no region of its own. The site is
// testdata/marched-to-the-cells-walk.yaml, its world beside it.

const marchSite = "testdata/marched-to-the-cells-walk.yaml"

func marchSource(t *testing.T) []byte {
	t.Helper()
	raw, err := os.ReadFile(marchSite)
	require.NoError(t, err)
	return raw
}

// replaceOnce swaps the one place old is written, and says so when it is not
// written exactly once.
func replaceOnce(t *testing.T, raw []byte, old, repl string) []byte {
	t.Helper()
	require.Equal(t, 1, bytes.Count(raw, []byte(old)), "precondition: %q is written once", old)
	return bytes.Replace(raw, []byte(old), []byte(repl), 1)
}

// checkSite is the content check of raw, which must compile, against the
// world's list world.
func checkSite(t *testing.T, raw []byte, world map[string]json.RawMessage) []session.StatusRefusal {
	t.Helper()
	compiled, err := dungeonspec.Load(raw)
	require.NoError(t, err, "the site compiles")
	checked, err := session.CheckContent(&session.CheckContentInput{Dungeon: &compiled, World: world})
	require.NoError(t, err)
	return checked.Refusals
}

// marchGiving is the march site's line giving marched-to-the-cells, the
// place on the giving.
const marchGiving = "apply_status: { status: marched-to-the-cells, to: speaker, place: region-cells }"

// Catches a check that refuses the site whose givings name its regions,
// over a world whose relocates are bare.
func TestStatusRegionRightSitePasses(t *testing.T) {
	require.Contains(t, worldText(marchSite), "      - relocate\n", "the world's relocate names no place")
	require.Empty(t, checkSite(t, marchSource(t), worldFile(marchSite)))
}

// Catches a giving's place that is no region going unrefused: the site's
// compiler refuses it at the giving's `place`, before the session is asked.
func TestStatusRegionMisspeltIsRefused(t *testing.T) {
	bad := replaceOnce(t, marchSource(t), marchGiving,
		"apply_status: { status: marched-to-the-cells, to: speaker, place: region-cels }")
	_, err := dungeonspec.Load(bad)
	require.Error(t, err, "the compiler checks the giving's place")
	require.ErrorContains(t, err, "region-cels")
}

// Catches the castle's march failing the check: its world status relocates
// with the bare word, and its giving names the cells.
func TestStatusRegionCastlePasses(t *testing.T) {
	require.Contains(t, string(castleSource(t)), "status: marched-to-the-cells, to: party_in_sight, place: region-cells")
	require.Empty(t, checkSite(t, castleSource(t), castleWorld))
}

// Catches launch refusing the site whose givings name its regions.
func TestStatusRegionLaunch(t *testing.T) {
	compiled, err := dungeonspec.Load(marchSource(t))
	require.NoError(t, err)
	characters := newFakeCharacters(armedFighter("alice"))
	mgr, err := newTestManager(&session.Config{Record: session.DiscardRecord{}, Acts: session.Told(session.DiscardActs{}), Seats: newFakeSeats(),
		CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{}, Dice: testDice{}, TurnDriver: session.Pass{},
		Sessions: newFakeSessions(), Encounters: newFakeEncounters(), Characters: characters,
	})
	require.NoError(t, err)
	_, err = hostLaunch(mgr, context.Background(), &session.LaunchInput{
		Session: "sess", Dungeon: withWorld(&compiled, worldFile(marchSite)), Party: []string{"alice"},
	})
	require.NoError(t, err, "the site launches")
}

// heldThenMarched is the site whose warden gives one world status,
// marched-to-the-cells, from two rows: `march` naming the cells and
// `march-to-the-closet` naming the closet.
const heldThenMarched = "testdata/held-then-marched-walk.yaml"

// Catches a giving of a relocating status with no place going unrefused,
// or refused somewhere other than that giving: of one status's two rows,
// the one that left out its place is refused at exactly its own path, in
// plain words; the row that names its place is not. Launch refuses the
// same site.
func TestStatusRegionAGivingWithNoPlaceIsRefusedAtItsPath(t *testing.T) {
	raw, err := os.ReadFile(heldThenMarched)
	require.NoError(t, err)
	world := worldFile(heldThenMarched)
	require.Empty(t, checkSite(t, raw, world), "positive first: both rows name their place")

	bad := replaceOnce(t, raw,
		"apply_status: { status: marched-to-the-cells, to: speaker, place: region-closet }",
		"apply_status: { status: marched-to-the-cells, to: speaker }")
	require.Equal(t, []session.StatusRefusal{{
		StatusID: "marched-to-the-cells",
		Path:     "room.room.monsterBindings.warden.options[1].success[0].apply_status.status",
		Message: `status "marched-to-the-cells" sets its holder down where its giving says, ` +
			"and this giving names no place: write `place: <region>` on it",
	}}, checkSite(t, bad, world), "only the row that left out its place, at its own path")

	compiled, err := dungeonspec.Load(bad)
	require.NoError(t, err)
	mgr, err := newTestManager(&session.Config{Record: session.DiscardRecord{}, Acts: session.Told(session.DiscardActs{}), Seats: newFakeSeats(),
		CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{}, Dice: testDice{}, TurnDriver: session.Pass{},
		Sessions: newFakeSessions(), Encounters: newFakeEncounters(), Characters: newFakeCharacters(armedFighter("alice")),
	})
	require.NoError(t, err)
	_, err = hostLaunch(mgr, context.Background(), &session.LaunchInput{
		Session: "sess", Dungeon: withWorld(&compiled, world), Party: []string{"alice"},
	})
	require.ErrorIs(t, err, session.ErrUnknownContent, "launch refuses the same site")
	require.ErrorContains(t, err, "warden.options[1].success[0].apply_status.status")
}

// Catches a giving that cannot name a place passing with a relocating
// status: a thing's `give` of marched-to-the-cells is refused at the
// thing's giving, saying it cannot name one.
func TestStatusRegionAGivingThatCannotNameAPlaceIsRefused(t *testing.T) {
	raw, err := os.ReadFile(statusSitePath)
	require.NoError(t, err)
	world := worldFile(statusSitePath)
	world["marched-to-the-cells"] = worldFile(heldThenMarched)["marched-to-the-cells"]
	bad := replaceOnce(t, raw, "- give: { status: bulls-strength, until: { rounds: 2 } }",
		"- give: { status: marched-to-the-cells, until: { rounds: 2 } }")
	refusals := checkSite(t, bad, world)
	require.Len(t, refusals, 1)
	require.Equal(t, "marched-to-the-cells", refusals[0].StatusID)
	require.Equal(t, "customItems.quick-tonic.lets[0].give.status", refusals[0].Path)
	require.Contains(t, refusals[0].Message, "this giving cannot name a place")
}
