// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"reflect"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// RefsAreStatusesSuite holds refs.Statuses to the statuses the rulebook
// plays: a ref with no status is a promise the game cannot keep.
type RefsAreStatusesSuite struct {
	suite.Suite
}

func TestRefsAreStatusesSuite(t *testing.T) { suite.Run(t, new(RefsAreStatusesSuite)) }

// Every refs.Statuses entry is a status in the rulebook's game, and is the
// ref status.RefOf makes for its id.
func (s *RefsAreStatusesSuite) TestEveryRefNamesARulebookStatus() {
	ns := reflect.ValueOf(refs.Statuses)
	s.Require().Positive(ns.NumMethod())
	for i := range ns.NumMethod() {
		name := ns.Type().Method(i).Name
		ref, ok := ns.Method(i).Call(nil)[0].Interface().(*core.Ref)
		s.Require().True(ok, name)
		_, err := status.RulebookGame().AgainOf(ref.ID)
		s.NoError(err, "refs.Statuses.%s names %q, which the rulebook does not play", name, ref.ID)
		s.Equal(*status.RefOf(ref.ID), *ref, name)
	}
}
