// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// FootprintSuite pins the one footprint shape: a set of cells, written
// outright or as a circle turned into its cells when the area opens.
type FootprintSuite struct {
	suite.Suite
	grid spatial.Grid
}

func TestFootprintSuite(t *testing.T) { suite.Run(t, new(FootprintSuite)) }

func (s *FootprintSuite) SetupTest() {
	s.grid = spatial.NewHexGrid(spatial.HexGridConfig{Width: 100, Height: 100})
}

// A circle's cells are exactly the cells the circle held before footprints
// were cells: every cell within the radius by grid distance, and no other.
func (s *FootprintSuite) TestACircleHoldsTheCellsWithinItsRadius() {
	center := spatial.Position{X: 10, Y: 10}
	cells := cellsWithin(s.grid, center, 10)
	area := SightArea{Cells: cells}
	for y := 0.0; y <= 20; y++ {
		for x := 0.0; x <= 20; x++ {
			cell := spatial.Position{X: x, Y: y}
			within := s.grid.Distance(center, cell) <= 2
			s.Equal(within, area.holdsCell(cell), "cell %v", cell)
		}
	}
	s.Len(cells, 19, "a two-cell hex radius is nineteen cells")
}

// Cells written outright are kept sorted and once each, whatever order and
// repeats they were written in.
func (s *FootprintSuite) TestWrittenCellsAreKeptOnceInOrder() {
	in := &SightAreaInput{ID: "pit", SourceID: "pit", Cells: []spatial.Position{{X: 3, Y: 5}, {X: 1, Y: 4}, {X: 3, Y: 5}, {X: 2, Y: 4}}}
	area, err := in.area(s.grid)
	s.Require().NoError(err)
	s.Equal([]spatial.Position{{X: 1, Y: 4}, {X: 2, Y: 4}, {X: 3, Y: 5}}, area.Cells)
	s.True(area.holdsCell(spatial.Position{X: 3, Y: 5}))
	s.False(area.holdsCell(spatial.Position{X: 3, Y: 4}))
}

// A footprint is written one way: both ways, or neither, is refused.
func (s *FootprintSuite) TestAFootprintIsWrittenExactlyOneWay() {
	both := &SightAreaInput{ID: "a", SourceID: "a", Cells: []spatial.Position{{X: 1, Y: 1}}, RadiusFeet: 5}
	_, err := both.area(s.grid)
	s.ErrorIs(err, ErrInvalidData)
	neither := &SightAreaInput{ID: "a", SourceID: "a"}
	_, err = neither.area(s.grid)
	s.ErrorIs(err, ErrInvalidData)
}

// A lane crosses an area when any cell of its ray is one of the area's cells,
// and not when the ray passes beside them.
func (s *FootprintSuite) TestALaneCrossesWhenItsRayTouchesACell() {
	area := SightArea{Cells: []spatial.Position{{X: 5, Y: 0}}}
	s.True(areaCrosses(area, spatial.Position{X: 0, Y: 0}, spatial.Position{X: 10, Y: 0}, s.grid))
	s.False(areaCrosses(area, spatial.Position{X: 0, Y: 3}, spatial.Position{X: 10, Y: 3}, s.grid))
}

// The saved form keeps the cells, and loads them back as they were.
func (s *FootprintSuite) TestTheCellsSurviveTheSavedForm() {
	area := SightArea{ID: "a", SourceKind: AreaSourceMember, SourceID: "b", Name: "Smoke", Ref: "smoke", Told: "In smoke",
		Cells: cellsWithin(s.grid, spatial.Position{X: 4, Y: 4}, 5)}
	data := sightAreasDataFrom(map[string]SightArea{"a": area})
	s.Require().NoError(validateSightAreasData(data))
	back := sightAreasFromData(data)
	s.True(sameSightArea(area, back["a"]))
}

// A saved area with no cells is refused on load.
func (s *FootprintSuite) TestASavedAreaWithNoCellsIsRefused() {
	s.ErrorIs(validateSightAreasData([]SightAreaData{{ID: "a", SourceID: "b"}}), ErrInvalidData)
}
