package encounter

import (
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
	"testing"
)

func TestSightAreaSegmentCrossing(t *testing.T) {
	grid := spatial.NewHexGrid(spatial.HexGridConfig{Width: 100, Height: 100})
	a := SightArea{Cells: cellsWithin(grid, spatial.Position{X: 0, Y: 0}, 20)}
	if !areaCrosses(a, spatial.Position{X: -30, Y: 0}, spatial.Position{X: 30, Y: 0}, grid) {
		t.Fatal("line through area should be blocked")
	}
	if areaCrosses(a, spatial.Position{X: -30, Y: 30}, spatial.Position{X: 30, Y: 30}, grid) {
		t.Fatal("same-side line should remain clear")
	}
}

func TestSightAreaLoadValidation(t *testing.T) {
	if err := validateSightAreasData([]SightAreaData{{ID: "a", SourceID: "x", Cells: []PositionData{{}}}, {ID: "a", SourceID: "y", Cells: []PositionData{{}}}}); err == nil {
		t.Fatal("duplicate persisted IDs must be rejected")
	}
}
