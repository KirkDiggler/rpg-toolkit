// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package castletest

// castle_king_vouch_test.go holds the castle suite's shared scene plumbing:
// TestMain, the fixture stand-in for a test, and loading a stored scene back.

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
)

// TestMain builds the passage scene before any test runs, when the run's
// -run pattern can select one of [passageSceneTests].
func TestMain(m *testing.M) {
	flag.Parse()
	pattern := flag.Lookup("test.run").Value.String()
	re, err := regexp.Compile(strings.SplitN(pattern, "/", 2)[0])
	if pattern == "" || err != nil || slices.ContainsFunc(passageSceneTests, re.MatchString) {
		passageScene.once.Do(buildThePassageScene)
	}
	os.Exit(m.Run())
}

// fixtureTB is the scene builder's stand-in for a test before any test
// exists: a failed requirement is recorded and unwinds the build.
type fixtureTB struct {
	testing.TB
	failed string
}

type fixtureFailed struct{}

func (f *fixtureTB) Helper()                        {}
func (f *fixtureTB) Name() string                   { return "castle-scene" }
func (f *fixtureTB) Logf(string, ...any)            {}
func (f *fixtureTB) Errorf(format string, a ...any) { f.failed += fmt.Sprintf(format, a...) }
func (f *fixtureTB) FailNow()                       { panic(fixtureFailed{}) }
func (f *fixtureTB) Fatalf(format string, a ...any) {
	f.Errorf(format, a...)
	f.FailNow()
}

// loadTheSceneOn loads one stored moment of a scene played on host.
func loadTheSceneOn(t testing.TB, blob []byte, compiled dungeonspec.Compiled, host castleHost) *kingScene {
	t.Helper()
	var data encounter.EncounterData
	require.NoError(t, json.Unmarshal(blob, &data))
	s := &kingScene{
		t: t, compiled: compiled, host: host,
		strikes: &[]cellsStrike{}, standing: &castleStanding{down: map[encounter.MemberID]bool{}},
	}
	enc, err := encounter.LoadEncounter(&encounter.LoadEncounterInput{
		Data: data, Capabilities: s.host.capabilities(s.strikes, s.standing),
	})
	require.NoError(t, err)
	s.enc = enc
	return s
}
