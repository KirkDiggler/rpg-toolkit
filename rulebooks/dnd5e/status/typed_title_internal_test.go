// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status

import (
	"testing"

	"github.com/stretchr/testify/suite"
)

type typedTitleSuite struct{ suite.Suite }

func TestTypedTitleSuite(t *testing.T) { suite.Run(t, new(typedTitleSuite)) }

// statusDoing is a status titled title whose one effect does dos.
func statusDoing(title string, dos ...Do) Status {
	return Status{Name: "x", Title: title, Effects: []Effect{{Name: "e", Do: dos}}}
}

// Only the generic damage titles are typed, only by one type, and only by
// their own kind; every other title stands.
func (s *typedTitleSuite) TestOnlyAGenericTitleOfOneTypeIsTyped() {
	s.Equal("Fire Resistance", typedTitle(statusDoing("Damage Resistance", Resistance{Type: Fire})))
	s.Equal("Fire Resistance", typedTitle(statusDoing("Damage Resistance", Resistance{Type: Fire}, Resistance{Type: Fire})), "the same type twice")
	s.Equal("Damage Resistance", typedTitle(statusDoing("Damage Resistance", Resistance{})), "no type given")
	s.Equal("Damage Resistance", typedTitle(statusDoing("Damage Resistance", Resistance{Type: Fire}, Resistance{Type: Cold})), "more than one type")
	s.Equal("Damage Resistance", typedTitle(statusDoing("Damage Resistance", Immunity{Type: Fire})), "another kind")
	s.Equal("Stoneskin", typedTitle(statusDoing("Stoneskin", Resistance{Type: Fire})), "an author's own title stands")
}
