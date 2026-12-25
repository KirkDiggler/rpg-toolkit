// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// inFog is the membership label Fog Cloud's area carries. No sheet may ever
// hold it: membership is the encounter's answer, asked at use.
var inFog = refs.Conditions.InFog().String()

// fogCloudArea is the area a bard's Fog Cloud stands as, centred on the hero.
func fogCloudArea(casterID string) encounter.SightAreaData {
	id := casterID + "/concentration"
	return encounter.SightAreaData{
		ID: id, SourceID: casterID, Name: "Fog Cloud", Ref: refs.Spells.FogCloud().String(),
		Center: encounter.PositionData{X: 1, Y: 1}, RadiusFeet: 20, Told: "In Fog",
	}
}

// noSheetHoldsAMembership fails if any sheet the interaction handed back
// carries the area's membership label as a condition.
func (s *ConcentrationTestSuite) noSheetHoldsAMembership(out *Output) {
	for _, data := range out.DirtyCharacters {
		s.NotContains(storedRefs(s.T(), data.Conditions), inFog, "%s holds no membership", data.ID)
	}
	for _, data := range out.DirtyMonsters {
		s.NotContains(storedRefs(s.T(), data.Conditions), inFog, "%s holds no membership", data.ID)
	}
}

// A Fog Cloud cast reports the one area it opens, for the host to open on the
// live encounter, and writes no condition on any sheet — though every member
// on the board stands inside it. Resolution does not open it itself: the world
// it hands back carries the area set it was handed.
func (s *ConcentrationTestSuite) TestAFogCloudReportsOneOpenedAreaAndWritesNoSheet() {
	definition := spells.CastDefinition(spells.CastDefinitionInput{Spell: spells.FogCloud, SpellSaveDC: spellSaveDC})
	s.Require().NotNil(definition)
	center := spatial.Position{X: 1, Y: 1}
	application := testApplicationID(s.T())
	machine, err := NewAction(&ActionInput{ApplicationID: application,
		Definition: *definition, AttackerID: bardID, AreaCenter: &center,
		Roller: facedRoller{d20: straightRoll, other: psychicFace},
	})
	s.Require().NoError(err)

	fixtures := s.fixtures()
	out, err := Resolve(s.ctx, &Input{Game: rulebookGame(),
		World:   fixtures.world(),
		Machine: machine,
		Cost:    castCost(),
		Participants: []Participant{
			{Character: fixtures.saver(14)}, {Monster: fixtures.wolfData()}, {Character: baneCaster(1)},
		},
		Capabilities: encounter.Capabilities{
			Initiative:    orderAsGiven{},
			Driver:        passDriver{},
			Participation: everyoneParticipates{},
			Sight:         everyoneSeesTheWholeMap{},
			Equipment:     noHandsAreObserved{},
			Conditions:    noHandsAreObserved{},
			Sheets:        noSheetsAsked{},
			Roller:        dice.NewRoller(),
			Actors:        Actors,
		},
	})
	s.Require().NoError(err)

	s.Require().Len(out.OpenedAreas, 1, "one cast, one area")
	opened := out.OpenedAreas[0]
	s.Equal(application, opened.SourceID, "the area is the place the cast's link opened")
	s.Equal(center, opened.Center)
	s.Equal(20, opened.RadiusFeet)
	s.Equal("In Fog", opened.Told, "the words are content's, carried by the area")
	s.Empty(out.ClosedAreas, "nothing was concentrating before")
	s.Empty(out.World.SightAreas, "the host opens it through the encounter's verb; resolution does not")
	s.noSheetHoldsAMembership(out)
}

// Known-creature targeting decides from the encounter's believed-aim answer
// alone: the targeting code measures nothing and decodes no payload, and no
// production file in this module decodes a sight testimony at all.
func (s *ConcentrationTestSuite) TestKnownTargetingAsksTheEncounterAndDecodesNothing() {
	fset := token.NewFileSet()
	entries, err := os.ReadDir(".")
	s.Require().NoError(err)

	measuring := map[string]bool{
		"Distance": true, "IsLineOfSightBlocked": true, "GetEntityPosition": true,
		"GetGrid": true, "CellsFromFeet": true, "View": true,
	}
	var offenders []string
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fset, name, nil, 0)
		s.Require().NoError(err)
		ast.Inspect(file, func(n ast.Node) bool {
			sel, ok := n.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			if sel.Sel.Name == "DecodeSightTestimony" || (name == "known_targets.go" && measuring[sel.Sel.Name]) {
				offenders = append(offenders, fset.Position(sel.Pos()).String()+": "+sel.Sel.Name)
			}
			return true
		})
	}
	s.Empty(offenders, "the believed point, its range and its path are encounter.BelievedAim's answer")
}
