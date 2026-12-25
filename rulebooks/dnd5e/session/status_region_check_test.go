// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"bytes"
	"context"
	"os"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
)

// status_region_check_test.go is A STATUS THAT RELOCATES NAMES A REGION OF ITS
// SITE, CHECKED AT A SAVE AND AT LAUNCH (rpg-project#1318, slice 6d3 of
// rpg-project#989). The site is testdata/marched-to-the-cells-walk.yaml, with
// one line changed where a test needs a wrong one.
//
// In that site `marched-to-the-cells` lists fade_out, words, rounds, relocate,
// fade_in, so its relocate is when_given[3]; `marched-late` lists fade_out,
// relocate, rounds, words, fade_in, so its relocate is when_given[1].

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

func checkSite(t *testing.T, raw []byte) []session.StatusRefusal {
	t.Helper()
	compiled, err := dungeonspec.Load(raw)
	require.NoError(t, err, "the site compiles: the places inside a status are the host's to judge")
	checked, err := session.CheckContent(&session.CheckContentInput{Dungeon: &compiled})
	require.NoError(t, err)
	return checked.Refusals
}

const (
	marchPiece = "      - words: The guards march you to the cells.\n      - rounds: 5\n      - relocate: region-cells\n      - fade_in\n  marched-late:"
	latePiece  = "      - fade_out\n      - relocate: region-cells\n      - rounds: 2\n"
)

// Catches a check that refuses a status whose region IS the site's.
func TestStatusRegionRightSitePasses(t *testing.T) {
	require.Empty(t, checkSite(t, marchSource(t)))
}

// Catches a misspelt region going unrefused, and the message losing the
// piece's place or the text written.
func TestStatusRegionMisspeltIsRefused(t *testing.T) {
	bad := replaceOnce(t, marchSource(t), marchPiece, "      - words: The guards march you to the cells.\n      - rounds: 5\n      - relocate: region-cels\n      - fade_in\n  marched-late:")
	got := checkSite(t, bad)
	require.Equal(t, []session.StatusRefusal{{
		StatusID: "marched-to-the-cells",
		Path:     "statuses.marched-to-the-cells",
		Message:  `when_given[3].relocate: "region-cels" is not a region of this site`,
	}}, got)
}

// Catches a check that stops at a status's first bad region, and one that
// loses status id order.
func TestStatusRegionTwoInOneStatusAndTwoStatuses(t *testing.T) {
	raw := marchSource(t)
	two := replaceOnce(t, raw, marchPiece, "      - words: The guards march you to the cells.\n      - rounds: 5\n      - relocate: region-x\n      - relocate: region-y\n      - fade_in\n  marched-late:")
	require.Equal(t, []session.StatusRefusal{
		{StatusID: "marched-to-the-cells", Path: "statuses.marched-to-the-cells", Message: `when_given[3].relocate: "region-x" is not a region of this site`},
		{StatusID: "marched-to-the-cells", Path: "statuses.marched-to-the-cells", Message: `when_given[4].relocate: "region-y" is not a region of this site`},
	}, checkSite(t, two), "two in one status: two refusals, in the order written")

	both := replaceOnce(t, two, "      - relocate: region-y\n", "")
	both = replaceOnce(t, both, latePiece, "      - fade_out\n      - relocate: region-z\n      - rounds: 2\n")
	require.Equal(t, []session.StatusRefusal{
		{StatusID: "marched-late", Path: "statuses.marched-late", Message: `when_given[1].relocate: "region-z" is not a region of this site`},
		{StatusID: "marched-to-the-cells", Path: "statuses.marched-to-the-cells", Message: `when_given[3].relocate: "region-x" is not a region of this site`},
	}, checkSite(t, both), "two statuses: status id order")
}

// Catches a status the rules refuse also being asked about its region: it has
// one refusal, the rules', and none about a place.
func TestStatusRegionNotAskedOfAStatusThatDoesNotCompile(t *testing.T) {
	bad := replaceOnce(t, marchSource(t), latePiece, "      - fade_out\n      - relocate: region-nowhere\n      - rounds: 0\n")
	got := checkSite(t, bad)
	require.Len(t, got, 1)
	require.Equal(t, "marched-late", got[0].StatusID)
	require.Contains(t, got[0].Message, "rounds")
	require.NotContains(t, got[0].Message, "region")
}

// Catches the new check asking a status that writes no relocate: the castle's
// statuses pass exactly as before.
func TestStatusRegionCastlePasses(t *testing.T) {
	require.Empty(t, checkSite(t, castleSource(t)))
}

// Catches launch not refusing what the content check refuses, and launching
// a right site.
func TestStatusRegionLaunch(t *testing.T) {
	launch := func(raw []byte) error {
		compiled, err := dungeonspec.Load(raw)
		require.NoError(t, err)
		characters := newFakeCharacters(armedFighter("alice"))
		sessions := newFakeSessions()
		mgr, err := session.NewManager(&session.Config{StatusesLive: true, Record: session.DiscardRecord{}, Acts: session.Told(session.DiscardActs{}), Seats: newFakeSeats(),
			CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{}, Dice: testDice{}, TurnDriver: session.Pass{},
			Sessions: sessions, Encounters: newFakeEncounters(), Characters: characters,
		})
		require.NoError(t, err)
		_, err = mgr.Launch(context.Background(), &session.LaunchInput{Session: "sess", Dungeon: &compiled, Party: []string{"alice"}})
		return err
	}
	require.NoError(t, launch(marchSource(t)), "the right site launches")
	bad := replaceOnce(t, marchSource(t), marchPiece, "      - words: The guards march you to the cells.\n      - rounds: 5\n      - relocate: region-cels\n      - fade_in\n  marched-late:")
	err := launch(bad)
	require.ErrorIs(t, err, session.ErrUnknownContent)
	require.ErrorContains(t, err, `when_given[3].relocate: "region-cels" is not a region of this site`)
}
