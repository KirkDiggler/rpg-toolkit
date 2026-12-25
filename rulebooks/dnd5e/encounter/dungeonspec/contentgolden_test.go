// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package dungeonspec_test

// contentgolden_test.go is THE WHOLE PICTURE, COMMITTED: every content file
// this repository ships, compiled, in one reviewable file each.
//
// It began as ACCEPTANCE A1 for the scenery slice — every content file
// compiles to the atlas it already compiled to — against a golden captured
// before scenery existed. Scenery was additive and that claim was exactly
// right for it. THE WALL SLICE IS NOT ADDITIVE (rpg-project#360): the pair
// form is deleted and every fixture is re-authored as lines, so byte-identity
// is not something the new dialect could honestly promise. The design says so
// itself — A6 "is the forcing case and the regression net that replaces
// byte-identity."
//
// So these goldens were regenerated once, on this branch, and what they are
// now is a CHARACTERIZATION: any later change to the compiler shows up here as
// a diff a reviewer reads, rather than as a surprise in the game. That is
// worth having and it is not proof of anything on its own — a golden a feature
// wrote about itself proves only that the feature agrees with itself. The
// independent claim lives next door in golden_test.go, against the atlas
// version 1 produced before any of this existed.
//
// It covers more than golden_test.go's does, deliberately. That one is the
// version-1 atlas — cells, walls, doorways, props — and stops where version 1
// stopped. This one carries the regions with their archetypes and lighting,
// the party's seats in their computed order, the monsters with their derived
// regions, and the canvas's two declarations: everything [dungeonspec.Load]
// produces that a host can observe.

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// contentGolden is everything a compile of one content file produces that a
// host can observe, in concrete types: [encounter.Atlas] holds its orientation
// behind an interface that marshals to `{}`, so the two declarations are
// carried as the words they are.
type contentGolden struct {
	Orientation string                         `json:"orientation"`
	Void        string                         `json:"void"`
	Cells       []spatial.Position             `json:"cells"`
	Regions     []encounter.AtlasRegion        `json:"regions"`
	Props       []encounter.AtlasProp          `json:"props"`
	Boundaries  []encounter.AtlasBoundary      `json:"boundaries"`
	Doorways    []encounter.AtlasDoorway       `json:"doorways"`
	Exits       []encounter.AtlasExit          `json:"exits"`
	Start       *encounter.AtlasStart          `json:"start"`
	PartyStart  []dungeonspec.Seat             `json:"party_start"`
	Monsters    []dungeonspec.MonsterPlacement `json:"monsters"`

	// Placed and Doors are THE TWO GEOMETRIES A FOOTPRINT CAN BE
	// (rpg-project#485, rpg-toolkit#1850). Both were invisible in this
	// picture before, which meant a change to how a footprint compiles — or
	// to what state a door starts in — showed up in no golden at all.
	//
	// OMITTED WHEN EMPTY, so a file that authors neither writes exactly the
	// bytes it wrote before they were pictured.
	Placed []encounter.AtlasPlacedProp `json:"placed,omitempty"`
	Doors  []goldenDoor                `json:"doors,omitempty"`

	// StructuralWalls and StructuralDoors are THE FIXED LAYOUT the placed
	// spans were carved from (rpg-project#169). They were invisible in this
	// picture before, which meant a change to how a wall's line, dimensions or
	// an attached door's opening resolves showed up in no golden at all.
	//
	// OMITTED WHEN EMPTY, so a file that authors no walls writes exactly the
	// bytes it wrote before they were pictured.
	StructuralWalls []encounter.AtlasStructuralWall `json:"structural_walls,omitempty"`
	StructuralDoors []encounter.AtlasStructuralDoor `json:"structural_doors,omitempty"`

	// Scenarios is what this slice added that a host can observe and the
	// atlas does not carry (rpg-project#368). Exits, prop ids and
	// holdability all ride in the atlas above, which is already here.
	Intel     []encounter.IntelRecord      `json:"intel"`
	Scenarios map[string]map[string]string `json:"scenarios"`

	// Concealments is what the document HIDES, lowered from whichever
	// dialect's words said so (rpg-project#490). It was invisible in this
	// picture before — the region's flag rode Regions and the door's rode
	// Doors — so a change to how a secret lowers now shows up here as a diff
	// a reviewer reads. OMITTED WHEN EMPTY, so a file that hides nothing
	// writes exactly the bytes it wrote before this line existed.
	Concealments []encounter.ConcealmentInput `json:"concealments,omitempty"`

	// Endings is the other half of what a document says about its own run,
	// and it was invisible here — like [contentGolden.Placed] and
	// [contentGolden.Doors] before rpg-project#485 — which meant a change to
	// how an authored `when` compiles showed up in no golden at all. A
	// trigger marshals as the concrete struct it is, and the four forms are
	// told apart by the field each one carries.
	//
	// OMITTED WHEN EMPTY, so every file that authors no ending writes exactly
	// the bytes it wrote before this line existed.
	Endings []encounter.EndingInput `json:"endings,omitempty"`

	// Factions and Dispositions are the sides (rpg-project#375). Omitted
	// when a file declares none, so the four dungeons authored before
	// factions existed picture byte-identically.
	Factions     []encounter.FactionInput     `json:"factions,omitempty"`
	Dispositions []encounter.DispositionInput `json:"dispositions,omitempty"`

	// Templates are the stat blocks a document authored, carried as the
	// strings they were written as (rpg-project#555). OMITTED WHEN EMPTY,
	// so every file authored before templates existed pictures
	// byte-identically.
	Templates map[string]dungeonspec.TemplateSpec `json:"templates,omitempty"`

	// Statuses are the site's listed statuses, the one copy every grant names
	// by id: without them, a status block moving off the grants would show up
	// in no golden at all.
	Statuses map[string]json.RawMessage `json:"statuses,omitempty"`
}

// goldenDoor is one compiled door in the committed picture: what it is
// called, the state it was AUTHORED in, and the one geometry it stands in.
//
// The state is carried as the WORD it is, for the reason the void and the
// orientation are: [encounter.DoorState] is an interface and would marshal to
// `{}`, which is a picture that shows nothing.
type goldenDoor struct {
	ID        string                      `json:"id"`
	State     string                      `json:"state"`
	Lock      []encounter.CheckApproach   `json:"lock,omitempty"`
	Edges     []encounter.DoorEdge        `json:"edges,omitempty"`
	Placement *spatial.FootprintPlacement `json:"placement,omitempty"`
	Opened    encounter.FactID            `json:"opened,omitempty"`
}

// goldenDoorsOf renders the compiled doors for the picture, in the order the
// field carries them.
func goldenDoorsOf(doors []encounter.DoorInput) []goldenDoor {
	out := make([]goldenDoor, 0, len(doors))
	for _, d := range doors {
		g := goldenDoor{
			ID:        d.ID,
			State:     string(d.State.Kind()),
			Edges:     d.Edges,
			Placement: d.Placement,
			Opened:    d.Opened,
		}
		if lock, locked := d.State.Lock(); locked {
			g.Lock = lock.Approaches
		}
		out = append(out, g)
	}

	return out
}

func contentGoldenOf(t *testing.T, path string) contentGolden {
	t.Helper()
	compiled, atlas := compiledAtlas(t, path)
	return contentGolden{
		Orientation:     string(atlas.Orientation.Kind()),
		Void:            string(compiled.Field.Canvas.Void.Kind()),
		Cells:           atlas.Cells,
		Regions:         atlas.Regions,
		Props:           atlas.Props,
		Boundaries:      atlas.Boundaries,
		Doorways:        atlas.Doorways,
		Exits:           atlas.Exits,
		Start:           atlas.Start,
		PartyStart:      compiled.PartyStart,
		Monsters:        compiled.Monsters,
		Intel:           compiled.Intel,
		Concealments:    compiled.Concealments,
		Scenarios:       compiled.Scenarios,
		Endings:         compiled.Endings,
		Factions:        compiled.Factions,
		Dispositions:    compiled.Dispositions,
		Placed:          atlas.Placed,
		Doors:           goldenDoorsOf(compiled.Field.Doors),
		StructuralWalls: atlas.StructuralWalls,
		StructuralDoors: atlas.StructuralDoors,
		Templates:       compiled.Templates,
		Statuses:        compiled.Statuses,
	}
}

// TestEveryContentFileCompilesToItsCommittedPicture walks every authored
// dungeon in testdata and compares the whole compile against the picture
// committed beside it.
//
// Regenerate deliberately, never reflexively: `CONTENT_GOLDEN=write go test
// ./dungeonspec/ -run TestEveryContentFile`, then READ THE DIFF. A golden that
// is rewritten whenever it disagrees is a test that cannot fail.
//
// rpg-project#1845: the castle, castle-cells, castle-kitchen, front-room,
// site and truce pictures differ from the base only in weapon keys.
func TestEveryContentFileCompilesToItsCommittedPicture(t *testing.T) {
	files, err := filepath.Glob("testdata/*.yaml")
	require.NoError(t, err)
	// THE SINGLE-ROOM FIXTURES ARE IN THE NET NOW (rpg-toolkit#1826, the gap
	// PR #1824's review deferred here). They compile through [dungeonspec.Load]
	// like every other content file, and the v3 one is the evidence the site
	// keys changed nothing: its picture was captured from the compiler BEFORE
	// `factions`, `faction` and `monsterBindings` existed, and it is unchanged
	// after them.
	//
	// THE SET, NOT THE COUNT. A length pin is a line somebody bumps when a
	// fixture arrives; naming the files says which dungeons this package
	// ships, so a deleted one fails as loudly as a new one.
	//
	// THE RAIDER LETTER IS IN THE SET NOW (rpg-toolkit#1854). It lived under
	// testdata/decode-only/ while `propBindings` decoded and was refused at
	// compile; a placed footprint can be held and can arrive, so it compiles
	// like every other dungeon here and has a picture committed beside it.
	// prop_bindings_test.go reads it by name for the equivalence claim.
	names := make([]string, 0, len(files))
	for _, path := range files {
		names = append(names, filepath.Base(path))
	}
	require.ElementsMatch(t, []string{
		"behavior-patrol-consumer.yaml",
		"cone-site.yaml",
		"facing-site.yaml",
		"gate-book-site.yaml",
		"hail-site.yaml",
		"pause-facing-site.yaml",
		"pursuit-hall.yaml",
		"reference-raider-camp.yaml",
		"reference-tomb-heirloom.yaml",
		"reference-tomb.yaml",
		"sneak-site.yaml",
		"tomb-faced-props.yaml",
		"tomb-second-skeleton.yaml",
		"world-builder-v3.yaml",
		"world-builder-v4-site.yaml",
		"world-builder-v4-castle-kitchen.yaml",
		"world-builder-v4-castle.yaml",
		"world-builder-v4-castle-cells.yaml",
		"world-builder-v4-front-room.yaml",
		"world-builder-v4-patrols.yaml",
		"world-builder-v4-raider-camp.yaml",
		"world-builder-v4-raider-letter.yaml",
		"world-builder-v4-truce.yaml",
		"world-builder-v4-tomb-heirloom.yaml",
		"world-builder-v4-tomb-vault.yaml",
		"world-builder-v4-wall-doors.yaml",
		"world-builder-v4-walls.yaml",
		"zone-site.yaml",
	}, names, "the authored dungeons this package ships")

	for _, path := range files {
		t.Run(filepath.Base(path), func(t *testing.T) {
			goldenPath := strings.TrimSuffix(path, ".yaml") + ".compiled.json"

			got, err := json.Marshal(contentGoldenOf(t, path))
			require.NoError(t, err)
			if os.Getenv("CONTENT_GOLDEN") == "write" {
				require.NoError(t, os.WriteFile(goldenPath, got, 0o600))
				t.Log("golden rewritten — read the diff before committing it")
				return
			}

			want, err := os.ReadFile(goldenPath)
			require.NoError(t, err, "the compiled picture is committed beside the file")

			require.JSONEq(t, string(want), string(got),
				"%s compiles to a different world than the picture committed beside it", path)
		})
	}
}
