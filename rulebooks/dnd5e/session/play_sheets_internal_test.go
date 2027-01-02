// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"context"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// mustStatusesGame is the game a verb over data hands its sheets
// ([Manager.statusesGame]), for an internal test that calls a loader
// directly.
func mustStatusesGame(t *testing.T, mgr *Manager, data *SessionData) *status.Game {
	t.Helper()
	game, err := mgr.statusesGame(context.Background(), data)
	require.NoError(t, err)
	return game
}

// PlayLoaderSuite holds the package to its one loader of a sheet for play
// (play_sheets.go).
type PlayLoaderSuite struct {
	suite.Suite
}

func TestPlayLoaderSuite(t *testing.T) { suite.Run(t, new(PlayLoaderSuite)) }

// notPlay are the files whose loads are not play reads: the next level's
// preview reads the record to preview it, and a concealment's check only
// asks that the record loads. Their sheets answer nothing about what a
// creature can do now. A level-up is not here: the rulebook reads its
// maximum hit points, so it loads through [playCharacter] (rpg-project#2020).
var notPlay = map[string]bool{"conceal.go": true, "next_level.go": true}

// directLoads are the calls that build a live sheet without the game:
// every one outside play_sheets.go and notPlay is a play load that bypassed
// [playCharacter] / [playMonster].
var directLoads = map[string]map[string]bool{
	"character":     {"Load": true},
	"monster":       {"Load": true},
	"monstertraits": {"LoadMonster": true},
}

// TestPlayLoadsGoThroughTheOneLoader parses every non-test source file of
// the package and fails on a direct load (character.Load, monster.Load,
// monstertraits.LoadMonster, or the loadMonsterForSheet hook) outside the
// loader and the reads that are not play.
func (s *PlayLoaderSuite) TestPlayLoadsGoThroughTheOneLoader() {
	files, err := filepath.Glob("*.go")
	s.Require().NoError(err)
	s.Require().NotEmpty(files)

	var bypasses []string
	sawLoader := false
	for _, name := range files {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		src, err := os.ReadFile(name)
		s.Require().NoError(err)
		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, name, src, 0)
		s.Require().NoError(err)
		ast.Inspect(file, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			direct := false
			switch fn := call.Fun.(type) {
			case *ast.SelectorExpr:
				if pkg, ok := fn.X.(*ast.Ident); ok {
					direct = directLoads[pkg.Name][fn.Sel.Name]
				}
			case *ast.Ident:
				direct = fn.Name == "loadMonsterForSheet"
			}
			if !direct {
				return true
			}
			if name == "play_sheets.go" {
				sawLoader = true
				return true
			}
			if !notPlay[name] {
				bypasses = append(bypasses, fset.Position(call.Pos()).String())
			}
			return true
		})
	}
	s.True(sawLoader, "the guard must see the loader's own loads, or it is reading nothing")
	s.Empty(bypasses, "a play load must go through playCharacter or playMonster, which hand the sheet its game")
}
