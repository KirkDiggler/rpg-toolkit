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
// write through both compilers: whatever Compile refuses, CompileStatus
// refuses with the same words, and whatever Compile accepts, CompileStatus
// writes as site statuses a game takes and checks clean, unless the status
// uses a word the new shape cannot yet say.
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
	compiled, gaps, refused, engine := 0, 0, 0, 0
	for _, f := range s.fixtures {
		for _, allow := range []bool{false, true} {
			for _, until := range compileStatusUntils() {
				in := &status.CompileInput{ID: "authored", Status: json.RawMessage(f.text), Until: until, AllowUnreleased: allow}
				old, oldErr := status.Compile(in)
				got, err := status.CompileStatus(in)
				if errors.Is(oldErr, status.ErrStatusGap) {
					// The conditions library cannot carry "stacks" or "one
					// applies"; the statuses path can.
					s.Require().NoError(err, "%s: CompileStatus carries what only Compile leaves out", f.at)
					compiled++
					continue
				}
				if oldErr != nil {
					var refusal *status.Refusal
					s.Require().ErrorAs(oldErr, &refusal, f.at)
					if strings.Contains(refusal.Says, "compiles to a definition the engine refuses") {
						engine++
						continue
					}
					refused++
					s.Require().Error(err, "%s: Compile refused %q", f.at, oldErr)
					s.Equal(oldErr.Error(), err.Error(), f.at)
					s.ErrorIs(err, status.ErrBadStatus, f.at)
					continue
				}
				if errors.Is(err, status.ErrStatusGap) {
					gaps++
					continue
				}
				s.Require().NoError(err, f.at)
				s.Equal(old.Name, got.Name, f.at)
				// CompileStatus builds its site beside the rulebook and checks
				// it, refusing what the rules refuse, so an output is a game's.
				s.NotEmpty(got.Statuses, f.at)
				compiled++
			}
		}
	}
	s.Positive(compiled)
	s.T().Logf("%d fixtures: %d compiled, %d gaps, %d refused alike, %d refused by the old engine only",
		len(s.fixtures), compiled, gaps, refused, engine)
}
