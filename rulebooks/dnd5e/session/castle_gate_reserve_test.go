// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

// castle_gate_reserve_test.go holds the test binary's TestMain: it builds the
// castle scenes the remaining castle tests start from.

import (
	"flag"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// TestMain builds each castle scene before any test runs, when the run's
// -run pattern selects one of that scene's tests: the CI test budget
// is judged per top-level test, and a build inside the first test to need
// it would put the castle's launch on that one test's clock. A pattern this
// cannot read builds anyway.
func TestMain(m *testing.M) {
	flag.Parse()
	pattern := flag.Lookup("test.run").Value.String()
	if wantedBy(pattern, passagePlayTests) {
		passagePlay.once.Do(buildThePassagePlay)
	}
	if wantedBy(pattern, roadCastleTests) {
		roadCastles.once.Do(buildTheRoadCastles)
	}
	if wantedBy(pattern, kitchenPlayTests) {
		kitchenPlay.once.Do(buildTheKitchenPlay)
	}
	if wantedBy(pattern, hallHoldTests) {
		hallHold.once.Do(buildTheHallHold)
	}
	os.Exit(m.Run())
}

// wantedBy reports whether a -run pattern can select one of tests.
func wantedBy(pattern string, tests []string) bool {
	if pattern == "" {
		return true
	}
	top := strings.SplitN(pattern, "/", 2)[0]
	re, err := regexp.Compile(top)
	if err != nil {
		return true
	}
	return slices.ContainsFunc(tests, re.MatchString)
}
