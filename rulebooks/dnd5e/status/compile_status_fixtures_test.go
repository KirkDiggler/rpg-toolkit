// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"encoding/json"
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// CompileStatusFixturesSuite runs every author's status the package's tests
// write through CompileStatus: each is refused as the author's error, or is a
// word the new shape cannot yet say, or is written as site statuses a game
// takes and checks clean.
type CompileStatusFixturesSuite struct {
	suite.Suite
	fixtures []compileStatusFixture
}

// compileStatusFixture is one author's status a test file writes.
type compileStatusFixture struct {
	at   string
	text string
}

func TestCompileStatusFixturesSuite(t *testing.T) { suite.Run(t, new(CompileStatusFixturesSuite)) }

// SetupSuite reads every raw string in the package's test files that looks
// like an author's status: any object. Those that are not statuses in the
// author's words are refused by both compilers alike.
func (s *CompileStatusFixturesSuite) SetupSuite() {
	files, err := filepath.Glob("*_test.go")
	s.Require().NoError(err)
	fset := token.NewFileSet()
	for _, file := range files {
		if strings.HasPrefix(file, "compile_status_") {
			continue
		}
		src, err := os.ReadFile(file)
		s.Require().NoError(err)
		parsed, err := parser.ParseFile(fset, file, src, 0)
		s.Require().NoError(err)
		ast.Inspect(parsed, func(n ast.Node) bool {
			lit, ok := n.(*ast.BasicLit)
			if !ok || lit.Kind != token.STRING {
				return true
			}
			text, err := strconv.Unquote(lit.Value)
			if err != nil || !strings.HasPrefix(strings.TrimSpace(text), "{") {
				return true
			}
			s.fixtures = append(s.fixtures, compileStatusFixture{at: fset.Position(lit.Pos()).String(), text: text})
			return true
		})
	}
	s.Require().NotEmpty(s.fixtures)
}

// compileStatusUntils is each length a giving may give a status, nil first.
func compileStatusUntils() []*status.Until {
	two := 2
	return []*status.Until{
		nil,
		{Rounds: 3},
		{Turns: &two},
		{Save: &status.UntilSave{Ability: "constitution", DC: 13}},
		{Rounds: 3, Turns: &two, Save: &status.UntilSave{Ability: "wisdom", DC: 11}},
	}
}

func (s *CompileStatusFixturesSuite) TestEveryFixtureAgrees() {
	compiled, gaps, refused := 0, 0, 0
	for _, f := range s.fixtures {
		for _, allow := range []bool{false, true} {
			for _, until := range compileStatusUntils() {
				in := &status.CompileInput{ID: "authored", Status: json.RawMessage(f.text), Until: until, AllowUnreleased: allow}
				got, err := status.CompileStatus(in)
				if errors.Is(err, status.ErrStatusGap) {
					gaps++
					continue
				}
				if err != nil {
					var refusal *status.Refusal
					s.Require().ErrorAs(err, &refusal, f.at)
					s.ErrorIs(err, status.ErrBadStatus, f.at)
					refused++
					continue
				}
				s.NotEmpty(got.Name, f.at)
				// CompileStatus builds its site beside the rulebook and checks
				// it, refusing what the rules refuse, so an output is a game's.
				s.NotEmpty(got.Statuses, f.at)
				compiled++
			}
		}
	}
	s.Positive(compiled)
	s.T().Logf("%d fixtures: %d compiled, %d gaps, %d refused",
		len(s.fixtures), compiled, gaps, refused)
}
