package dungeonspec

import (
	"fmt"
	"strings"
	"testing"
)

// siteWithCreatures builds a v5 single-room site with n skeletons on distinct
// cells, all bound to the neutral faction `watch`. The surrounding shape is
// cut down from testdata/facing-site.yaml.
func siteWithCreatures(n int) string {
	var b strings.Builder
	b.WriteString(`version: 5
key: floor-built-once
play:
  void: transparent
  lighting: bright
  standing: centre-covered
factions:
  - id: watch
dispositions:
  - between:
      - watch
      - party
    stance: neutral
room:
  version: 3
  id: room-1
  name: Floor Built Once
  coordinateFrame:
    horizontalPlane: world-xz
    verticalAxis: world-y-up
    distanceUnit: world-scene-unit
    hexRadius: 1
    footprintFrame: owner-local-xz
  scene:
    version: 1
    id: scene-1
    name: Floor Built Once
    items: []
    groups: []
  room:
    implicitRegionId: room-1-region
    regions:
      - id: room-1-region
        name: Floor Built Once
        lighting: {intensity: 1}
        cells:
          - r: -5
            q: [[0, 5]]
          - r: -4
            q: [[-1, 5]]
          - r: -3
            q: [[-2, 5]]
          - r: -2
            q: [[-3, 5]]
          - r: -1
            q: [[-4, 5]]
          - r: 0
            q: [[-5, 5]]
          - r: 1
            q: [[-5, 4]]
          - r: 2
            q: [[-5, 3]]
    propDeclarations: {}
    arrangementDeclarations: {}
    monsterDeclarations:
`)
	// Distinct cells: row r=0 (q -5..5) then row r=1 (q -5..4).
	for i := 0; i < n; i++ {
		q, r := i-5, 0
		if i > 10 {
			q, r = i-11-5, 1
		}
		fmt.Fprintf(&b, "      - id: skel-%d\n        ref: dnd5e:monsters:skeleton\n        startingCell:\n          location:\n            q: %d\n            r: %d\n", i, q, r)
	}
	b.WriteString("    partyStart:\n      q: 0\n      r: -5\n    monsterBindings:\n")
	for i := 0; i < n; i++ {
		fmt.Fprintf(&b, "      skel-%d:\n        faction: watch\n", i)
	}
	return b.String()
}

// The floor is a fact of the site, not of each creature: compiling builds it a
// fixed number of times however many creatures the site places.
func TestCompile_TheFloorIsBuiltAsOftenForTwentyCreaturesAsForTwo(t *testing.T) {
	built := func(n int) int {
		roomCellsBuilt.Store(0)
		compiled, err := Load([]byte(siteWithCreatures(n)))
		if err != nil {
			t.Fatalf("n=%d: %v", n, err)
		}
		// Positive first: the site really compiled n placements, so an early
		// error cannot make the counts equal.
		if got := len(compiled.Monsters); got != n {
			t.Fatalf("n=%d: compiled %d creature placements", n, got)
		}
		return int(roomCellsBuilt.Load())
	}
	two, twenty := built(2), built(20)
	t.Logf("roomCellsBuilt: n=2 -> %d, n=20 -> %d", two, twenty)
	if two == 0 {
		t.Fatal("the floor was never built; the counter pins nothing")
	}
	if two != twenty {
		t.Errorf("floor built %d times for 2 creatures but %d for 20", two, twenty)
	}
}
