// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package dungeonspec_test

// areas_test.go pins a site's `areas:` (areas.go): written in both
// dialects, compiled to [encounter.PlaceInput] with the ref left for the host,
// and refused at the author's own path when it is written wrongly or when an
// `open_area:` or `close_area:` names no area.

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
)

type AreasSuite struct {
	suite.Suite
}

func TestAreasSuite(t *testing.T) { suite.Run(t, new(AreasSuite)) }

// roomAreas is the gate book site's areas: smoke over the whole room from
// the start, and a fire on two written cells that gate-1's line lights and
// its `admitted` state douses.
const roomAreas = `areas:
  - { id: smoke, name: Chapel smoke, region: room-1-region, holds: heavily-obscured, opens: launch }
  - id: fire
    name: Burning pit
    cells:
      - { r: 1, q: [[2, 3]] }
    holds: burning
    opens: named
    until: { rounds: 3 }
`

// gateSite is the gate book site with its areas and its lines, each
// fragment replaced once when old is non-empty.
func (s *AreasSuite) gateSite(edits ...string) string {
	raw, err := os.ReadFile("testdata/gate-book-site.yaml")
	s.Require().NoError(err)
	src := strings.Replace(string(raw), "behaviorDefinitions:\n", roomAreas+"behaviorDefinitions:\n", 1)
	src = strings.Replace(src,
		"        behaviors: [{ id: writer, use: gate-writer }]\n        options:\n          - { id: claim, say: \"We're expected.\", check: [{ ability: persuasion, dc: 10 }] }\n      gate-2:",
		"        behaviors: [{ id: writer, use: gate-writer }]\n        options:\n          - { id: claim, say: \"We're expected.\", check: [{ ability: persuasion, dc: 10 }] }\n"+
			"          - id: light\n            say: Light the pit.\n            success:\n              - { say: So be it., open_area: fire }\n      gate-2:", 1)
	src = strings.Replace(src, "        - { give: { topic: admitted, as: yes, to: itself, about: the_one_named } }\n",
		"        - { give: { topic: admitted, as: yes, to: itself, about: the_one_named } }\n        - { close_area: fire }\n", 1)
	for i := 0; i+1 < len(edits); i += 2 {
		s.Require().Equal(1, strings.Count(src, edits[i]), "the site says %q once", edits[i])
		src = strings.Replace(src, edits[i], edits[i+1], 1)
	}
	return src
}

func (s *AreasSuite) refusals(src string) []dungeonspec.FieldError {
	return refusals(s.T(), src)
}

func (s *AreasSuite) TestARoomsAreasCompile() {
	c := loadSource(s.T(), s.gateSite())

	s.Require().Len(c.Field.Places, 2)
	smoke, fire := c.Field.Places[0], c.Field.Places[1]
	var region []encounter.RegionInput
	for _, r := range c.Field.Regions {
		if r.ID == "room-1-region" {
			region = append(region, r)
		}
	}
	s.Require().Len(region, 1)
	s.Equal(encounter.PlaceInput{ID: "smoke", Name: "Chapel smoke", Cells: region[0].Cells, Holds: "heavily-obscured", Opens: encounter.PlaceOpensAtLaunch}, smoke,
		"a region's place takes the region's cells, and the ref is the host's to fill")
	s.Equal("fire", fire.ID)
	s.Len(fire.Cells, 2, "the two written cells")
	s.Equal(encounter.PlaceOpensWhenNamed, fire.Opens)
	s.Equal(3, fire.UntilRounds)
	s.Empty(fire.Ref)
}

// AN AREA NAMES THE STATUS IT HOLDS (rpg-project#1932): the compile names it
// at the area's `holds`. An area takes no `place`: it is a place already.
func (s *AreasSuite) TestAnAreaNamesWhatItHolds() {
	c := loadSource(s.T(), s.gateSite())
	s.Equal([]string{"areas[0].holds"}, namedAt(c, "heavily-obscured"))
	s.Equal([]string{"areas[1].holds"}, namedAt(c, "burning"))
	s.Equal([]dungeonspec.StatusGiving{{At: "areas[1].holds"}}, givingsOf(c, "burning"), "an area's holding gives it, naming no place")
}

func (s *AreasSuite) TestALinesRowAndAStateCompileTheirAreas() {
	c := loadSource(s.T(), s.gateSite())
	gate := monsterNamed(s.T(), c, "gate-1")

	var light *encounter.Option
	for i := range gate.Options {
		if gate.Options[i].ID == "light" {
			light = &gate.Options[i]
		}
	}
	s.Require().NotNil(light)
	s.Equal([]encounter.RowGrant{{Consequence: encounter.Consequence{OpenPlace: "fire"}}}, light.Grants)
	s.Contains(gate.Outcomes["admitted"], encounter.Consequence{ClosePlace: "fire"})
}

func (s *AreasSuite) TestAnAreaWrittenWronglyIsRefusedWhereItIsWritten() {
	smoke := "  - { id: smoke, name: Chapel smoke, region: room-1-region, holds: heavily-obscured, opens: launch }\n"
	for name, c := range map[string]struct{ replacement, path, words string }{
		"no id":          {"  - { name: Smoke, region: room-1-region, holds: x, opens: launch }\n", "areas[0].id", "required"},
		"two of one id":  {smoke + "  - { id: smoke, region: room-1-region, holds: x, opens: launch }\n", "areas[1].id", "duplicate"},
		"both footprint": {"  - { id: smoke, region: room-1-region, cells: [{ r: 0, q: [[0, 0]] }], holds: x, opens: launch }\n", "areas[0]", "not both"},
		"no footprint":   {"  - { id: smoke, holds: x, opens: launch }\n", "areas[0]", "region` or `cells"},
		"no region":      {"  - { id: smoke, region: crypt, holds: x, opens: launch }\n", "areas[0].region", "not a region"},
		"no status":      {"  - { id: smoke, region: room-1-region, opens: launch }\n", "areas[0].holds", "required"},
		"no opens word":  {"  - { id: smoke, region: room-1-region, holds: x, opens: later }\n", "areas[0].opens", "launch"},
		"a count of 0":   {"  - { id: smoke, region: room-1-region, holds: x, opens: launch, until: { rounds: 0 } }\n", "areas[0].until.rounds", "one round"},
		"off the floor":  {"  - { id: smoke, cells: [{ r: 9, q: [[0, 0]] }], holds: x, opens: launch }\n", "areas[0].cells", "not floor"},
	} {
		s.Run(name, func() {
			requireRefusedAt(s.T(), s.refusals(s.gateSite(smoke, c.replacement)), c.path, c.words)
		})
	}
}

func (s *AreasSuite) TestAConsequenceNamingNoAreaIsRefused() {
	s.Run("a row", func() {
		requireRefusedAt(s.T(), s.refusals(s.gateSite("open_area: fire }", "open_area: pyre }")),
			"room.room.monsterBindings.gate-1.options[1].success[0].open_area", `"pyre" is not an area`)
	})
	s.Run("a state", func() {
		requireRefusedAt(s.T(), s.refusals(s.gateSite("- { close_area: fire }", "- { close_area: pyre }")),
			"behaviorDefinitions.gate-writer.outcomes.admitted[2].close_area", `"pyre" is not an area`)
	})
}

func (s *AreasSuite) TestANamedAreaNothingOpensIsRefused() {
	requireRefusedAt(s.T(), s.refusals(s.gateSite("open_area: fire }", "close_area: fire }")), "areas[1].opens", "no `open_area:`")
}

func (s *AreasSuite) TestARowOpensOneAreaAndOnlyOnALinesRow() {
	s.Run("two kinds", func() {
		requireRefusedAt(s.T(), s.refusals(s.gateSite("open_area: fire }", "open_area: fire, tells: x }")),
			"room.room.monsterBindings.gate-1.options[1].success[0]", "one thing")
	})
	s.Run("a state's consequence is one kind", func() {
		requireRefusedAt(s.T(), s.refusals(s.gateSite("- { close_area: fire }", "- { close_area: fire, open_area: fire }")),
			"behaviorDefinitions.gate-writer.outcomes.admitted[2]", "one kind")
	})
}

// tombAreas is an area over the v2 reference tomb's hall from the start.
const tombAreas = "areas:\n  - { id: dust, name: Dust, region: hall, holds: misspelt-statuos-id, opens: launch }\n"

// tomb is the v2 reference tomb, with old replaced by replacement (once).
func (s *AreasSuite) tomb(old, replacement string) string {
	raw, err := os.ReadFile("testdata/reference-tomb.yaml")
	s.Require().NoError(err)
	src := string(raw)
	if old != "" {
		s.Require().Equal(1, strings.Count(src, old))
		src = strings.Replace(src, old, replacement, 1)
	}
	return src
}

// A VERSION 2 SITE HAS NO AREAS (review F1 on rpg-toolkit#3138): an area
// holds a status, a version 2 site names none (its rows are refused for
// naming one), and the host's one judge of a status ranges only what the
// site names. A v2 area used to compile with its `holds` named nowhere, so a
// misspelt id stood a place under a status no world has. Now the dialect
// answers once: `areas:` is refused by name, with the reason.
func (s *AreasSuite) TestAV2SitesAreasAreRefusedByName() {
	c := loadSource(s.T(), s.tomb("", ""))
	s.Empty(c.Field.Places, "positive first: the tomb without areas loads, and stands no place")
	s.Empty(c.Statuses, "and names no status")

	_, err := dungeonspec.Load([]byte(s.tomb("\nregions:\n", "\n"+tombAreas+"regions:\n")))
	s.Require().Error(err)
	s.Contains(err.Error(), "`areas`: an area holds a status, and a status is named only in a site of version 5, "+
		"whose host checks it against the world's list")
}

// A v2 row that opens or closes an area is refused at the row, in the same
// reason, rather than told to list the area under an `areas:` it may not
// write.
func (s *AreasSuite) TestAV2RowThatOpensAnAreaIsRefusedAtTheRow() {
	skeleton := `  - { ref: "dnd5e:monsters:skeleton", at: [11,3], targeting: lowest-health }` + "\n"
	row := func(word string) string {
		return `  - { id: bones, ref: "dnd5e:monsters:skeleton", at: [11,3], targeting: lowest-health,` +
			` options: [{ id: rattle, say: Rattle., success: [{ say: Clack., ` + word + `: draught }] }] }` + "\n"
	}
	s.Require().Empty(s.refusals(s.tomb(skeleton,
		`  - { id: bones, ref: "dnd5e:monsters:skeleton", at: [11,3], targeting: lowest-health,`+
			` options: [{ id: rattle, say: Rattle., success: [{ say: Clack. }] }] }`+"\n")),
		"positive first: the same row without the area loads")
	for _, word := range []string{"open_area", "close_area"} {
		requireRefusedAt(s.T(), s.refusals(s.tomb(skeleton, row(word))), "place[8].options[0].success[0]."+word,
			`"draught": an area holds a status, and a status is named only in a site of version 5`)
	}
}

// THE OLD WORDS ARE GONE, WITH NO ALIAS (rpg-project#1932, 2026-12-25): a
// site's list is `areas:` and a row opens one by `open_area:`. `places:`,
// `open_place:` and `close_place:` are refused as keys this build does not
// read, at the path they are written.
func (s *AreasSuite) TestTheOldWordsAreRefused() {
	s.Require().Empty(s.refusals(s.gateSite()), "positive first: the site written in the new words loads")
	for name, tc := range map[string]struct{ old, replacement, path string }{
		"places:": {roomAreas, strings.Replace(roomAreas, "areas:", "places:", 1), "places"},
		"open_place": {"open_area: fire }", "open_place: fire }",
			"room.room.monsterBindings.gate-1.options[1].success[0].open_place"},
		"close_place": {"- { close_area: fire }", "- { close_place: fire }",
			"behaviorDefinitions.gate-writer.outcomes.admitted[2].close_place"},
	} {
		s.Run(name, func() {
			requireRefusedAt(s.T(), s.refusals(s.gateSite(tc.old, tc.replacement)), tc.path, "not a key this build reads")
		})
	}
}
