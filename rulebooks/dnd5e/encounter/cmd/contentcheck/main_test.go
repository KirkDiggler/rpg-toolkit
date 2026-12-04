// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/suite"
)

const castle = "../../dungeonspec/testdata/world-builder-v4-castle.yaml"

type ContentCheckSuite struct{ suite.Suite }

func TestContentCheckSuite(t *testing.T) { suite.Run(t, new(ContentCheckSuite)) }

func (s *ContentCheckSuite) TestTheCastleCompiles() {
	var out, errOut bytes.Buffer
	s.Equal(0, run([]string{castle}, &out, &errOut))
	s.Equal("OK: the file compiles\n", out.String())
	s.Empty(errOut.String())
}

// TestAMisspeltTopicIsRefusedInTheCompilersWords: the gate guard's pass names
// `admited`, a topic nothing gives; the checker prints the compiler's own
// sentence at the path it refused, and exits 1.
func (s *ContentCheckSuite) TestAMisspeltTopicIsRefusedInTheCompilersWords() {
	raw, err := os.ReadFile(castle)
	s.Require().NoError(err)
	bad := strings.Replace(string(raw), "pass: { noted: admitted }", "pass: { noted: admited }", 1)
	s.Require().NotEqual(string(raw), bad)
	path := filepath.Join(s.T().TempDir(), "bad.yaml")
	s.Require().NoError(os.WriteFile(path, []byte(bad), 0o600))

	var out, errOut bytes.Buffer
	s.Equal(1, run([]string{path}, &out, &errOut))
	s.True(strings.HasPrefix(out.String(), "REFUSED: "), out.String())
	s.Contains(out.String(), "room.room.monsterBindings.gate-1.posts.alert.pass.noted: "+
		"\"admited\" is a topic no line's row and no routine's state gives, so nobody could ever have noted it about anyone")
}

// TestAThingUsedFromThePackCompilesAndASlotWithNoLetsIsRefused: the small site
// whose draught has lets and no slot compiles, and a copy of it whose cloak
// has a slot and no lets is refused in the compiler's own sentence.
func (s *ContentCheckSuite) TestAThingUsedFromThePackCompilesAndASlotWithNoLetsIsRefused() {
	const used = "../../castletest/testdata/a-thing-is-used-up-site.yaml"
	var out, errOut bytes.Buffer
	s.Equal(0, run([]string{used}, &out, &errOut))
	s.Equal("OK: the file compiles\n", out.String())

	raw, err := os.ReadFile(used)
	s.Require().NoError(err)
	const draught = "    charges: { max: 1 }\n    lets:\n      - use: second wind\n        with: { level: 1 }\n        cost: { charges: 1 }\n"
	s.Require().Equal(1, strings.Count(string(raw), draught))
	bad := strings.Replace(string(raw), draught, "    slot: cloak\n", 1)
	path := filepath.Join(s.T().TempDir(), "bad.yaml")
	s.Require().NoError(os.WriteFile(path, []byte(bad), 0o600))

	out.Reset()
	s.Equal(1, run([]string{path}, &out, &errOut))
	s.Contains(out.String(), "customItems.healing-draught.lets: a custom item needs lets as a non-empty list: "+
		"what it lets its holder do, which is what its charges are spent by and what a slot is for")
}

func (s *ContentCheckSuite) TestUsageAndUnreadable() {
	var out, errOut bytes.Buffer
	s.Equal(2, run(nil, &out, &errOut))
	s.Contains(errOut.String(), "usage: contentcheck <file>")
	errOut.Reset()
	s.Equal(2, run([]string{filepath.Join(s.T().TempDir(), "missing.yaml")}, &out, &errOut))
	s.Contains(errOut.String(), "contentcheck:")
	s.Empty(out.String())
}
