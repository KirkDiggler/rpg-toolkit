// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// veiledSight sees the whole map and answers Veils from a table: veiled
// places, and how many feet each observer sees through each. err, when
// set, is its answer instead; skip leaves those places out of it.
type veiledSight struct {
	everyoneSeesTheWholeMap
	veiled map[string]bool
	feet   map[encounter.MemberID]int
	asked  *[][]string
	skip   map[string]bool
	err    error
}

func (v veiledSight) Veils(members []encounter.MemberID, places []string) (map[string]encounter.PlaceVeil, error) {
	if v.asked != nil {
		*v.asked = append(*v.asked, places)
	}
	if v.err != nil {
		return nil, v.err
	}
	out := map[string]encounter.PlaceVeil{}
	for _, p := range places {
		if v.skip[p] {
			continue
		}
		feet := map[encounter.MemberID]int{}
		for _, m := range members {
			if f, ok := v.feet[m]; ok {
				feet[m] = f
			}
		}
		out[p] = encounter.PlaceVeil{Veiled: v.veiled[p], Feet: feet}
	}
	return out, nil
}

// VeilsSuite holds a place's veil to its per-observer answer.
type VeilsSuite struct {
	suite.Suite
}

func TestVeilsSuite(t *testing.T) {
	suite.Run(t, new(VeilsSuite))
}

// The field: a row of floor, a fog at (5,1) one cell round, the goblin in
// it, and three observers to its west: keen and dull three cells off,
// far four cells off.
func (s *VeilsSuite) load(sight encounter.Sight, goblin spatial.Position) *encounter.Encounter {
	s.T().Helper()
	f := validLoadFixture()
	f.Field.Regions = []encounter.RegionData{rectRegionData("r1", 0, 0, 10, 4)}
	f.Members = []encounter.MemberData{
		{ID: "keen", Kind: encounter.KindPlayer, Cell: &encounter.PositionData{X: 2, Y: 1}},
		{ID: "dull", Kind: encounter.KindPlayer, Cell: &encounter.PositionData{X: 2, Y: 2}},
		{ID: "far", Kind: encounter.KindPlayer, Cell: &encounter.PositionData{X: 1, Y: 1}},
		{ID: "goblin", Kind: encounter.KindPlayer, Cell: &encounter.PositionData{X: goblin.X, Y: goblin.Y}},
	}
	f.EverMembers = []encounter.MemberID{"keen", "dull", "far", "goblin"}
	data := withDefaultSite(f.Field, f.EncounterData)
	enc, err := encounter.LoadEncounter(&encounter.LoadEncounterInput{Data: data, Capabilities: encounter.Capabilities{
		Sight: sight, Equipment: encounter.UnobservedEquipment{}, Conditions: encounter.UnobservedEquipment{},
		Sheets: zeroSheets{}, Participation: everyoneStanding{}, Initiative: orderAsGiven{}, Driver: passDriver{},
		Actors: encounter.Actors{Striker: passStriker{}, Mover: quietMover{}, Announcer: quietAnnouncer{}},
	}})
	s.Require().NoError(err)
	s.Require().NoError(enc.AddSightArea(&encounter.SightAreaInput{
		ID: "fog", SourceID: "caster", Ref: "dnd5e:spells:fog-cloud", Told: "In Fog", Center: spatial.Position{X: 5, Y: 1}, RadiusFeet: 5,
	}))
	return enc
}

// sees is whether observer sees the goblin.
func sees(enc *encounter.Encounter, observer encounter.MemberID) bool {
	seen, _ := enc.SeesWithin(observer, "goblin", 1000)
	return seen
}

// TestAnObserverSeesThroughAPlaceOnlyAsFarAsItsAnswer: keen sees 15 feet
// (three cells) through the fog; the goblin three cells off is seen, and
// from four cells off it is not. Dull, answered nothing, sees nothing
// through it.
func (s *VeilsSuite) TestAnObserverSeesThroughAPlaceOnlyAsFarAsItsAnswer() {
	goblin := spatial.Position{X: 5, Y: 1}
	enc := s.load(veiledSight{veiled: map[string]bool{"fog": true}, feet: map[encounter.MemberID]int{"keen": 15, "far": 15}}, goblin)
	s.Require().Equal(3.0, enc.Distance(spatial.Position{X: 2, Y: 1}, goblin))
	s.Require().Equal(4.0, enc.Distance(spatial.Position{X: 1, Y: 1}, goblin))
	s.True(sees(enc, "keen"), "a lane of 3 cells is within 15 feet")
	s.False(sees(enc, "far"), "a lane of 4 cells is beyond 15 feet")
	s.False(sees(enc, "dull"), "an observer the answer does not name sees nothing through it")

	feet := map[encounter.MemberID]int{"keen": 19}
	enc = s.load(veiledSight{veiled: map[string]bool{"fog": true}, feet: feet}, goblin)
	s.True(sees(enc, "keen"), "feet become whole cells: 19 feet is 3 cells")
	feet["keen"] = 14
	enc = s.load(veiledSight{veiled: map[string]bool{"fog": true}, feet: feet}, goblin)
	s.False(sees(enc, "keen"), "14 feet is 2 cells")
}

// TestAPlaceThatVeilsNothingBlocksNobody: the same place, answered not
// veiled (a burning floor), blocks no lane, whatever feet say.
func (s *VeilsSuite) TestAPlaceThatVeilsNothingBlocksNobody() {
	enc := s.load(veiledSight{veiled: map[string]bool{}}, spatial.Position{X: 5, Y: 1})
	for _, observer := range []encounter.MemberID{"keen", "dull", "far"} {
		s.True(sees(enc, observer), string(observer))
	}
}

// TestAHostWithNoSayVeilsEveryoneEntirely: a Sight that does not answer
// Veils (legacy) leaves every place veiling every observer's sight, as it
// did before places were asked: fail closed.
func (s *VeilsSuite) TestAHostWithNoSayVeilsEveryoneEntirely() {
	enc := s.load(everyoneSeesTheWholeMap{}, spatial.Position{X: 5, Y: 1})
	for _, observer := range []encounter.MemberID{"keen", "dull", "far"} {
		s.False(sees(enc, observer), string(observer))
	}
}

// TestVeilsAreAskedOnlyWhileAPlaceStands: nothing is asked of a host while
// no place stands; once one does, it is asked by id.
func (s *VeilsSuite) TestVeilsAreAskedOnlyWhileAPlaceStands() {
	var asked [][]string
	enc := s.load(veiledSight{veiled: map[string]bool{"fog": true}, asked: &asked}, spatial.Position{X: 5, Y: 1})
	s.Require().NotEmpty(asked, "asked once the fog stands")
	for _, places := range asked {
		s.Equal([]string{"fog"}, places)
	}
	removed, err := enc.RemoveSightArea(&encounter.RemoveSightAreaInput{SourceID: "caster"})
	s.Require().NoError(err)
	s.Require().True(removed)
	asked = nil
	s.True(sees(enc, "dull"))
	s.Empty(asked, "no place stands, so nothing is asked")
}

// TestADefectiveVeilsAnswerIsRefused: a host's error, or an answer that
// skips a place, fails the read closed rather than letting sight through.
func (s *VeilsSuite) TestADefectiveVeilsAnswerIsRefused() {
	enc := s.load(veiledSight{veiled: map[string]bool{"fog": true}, feet: map[encounter.MemberID]int{"keen": 100}}, spatial.Position{X: 7, Y: 1})
	_, err := enc.VisibleCellsFor(&encounter.VisibleCellsInput{Member: "keen"})
	s.Require().NoError(err)

	broken := veiledSight{err: errors.New("no store")}
	skipping := veiledSight{veiled: map[string]bool{"fog": true}, skip: map[string]bool{"fog": true}}
	for name, sight := range map[string]encounter.Sight{"error": broken, "skipped": skipping} {
		s.Run(name, func() {
			enc := s.load(sight, spatial.Position{X: 7, Y: 1})
			_, err := enc.VisibleCellsFor(&encounter.VisibleCellsInput{Member: "keen"})
			s.Require().Error(err)
			s.ErrorContains(err, "veils")
			seen, _ := enc.SeesWithin("keen", "goblin", 1000)
			s.False(seen, "a read that cannot ask fails closed")
		})
	}
}

// TestTheToldAudienceFollowsEachObserversAnswer: the goblin walks from
// beyond the fog into it, then back out. Keen sees 20 feet (four cells)
// through the fog: five cells off it was hidden, four cells off in the fog
// it is seen, so keen hears it enter by what it sees after the step, and
// leave by what it saw before. Dull, seeing nothing through the fog, hears
// neither.
func (s *VeilsSuite) TestTheToldAudienceFollowsEachObserversAnswer() {
	enc := s.load(veiledSight{veiled: map[string]bool{"fog": true}, feet: map[encounter.MemberID]int{"keen": 20}}, spatial.Position{X: 7, Y: 1})
	s.Empty(enc.PlacesAt("goblin"), "it starts beyond the fog")
	s.False(sees(enc, "keen"), "five cells off, across the fog")
	_, err := enc.Step(&encounter.StepInput{Member: "goblin", To: spatial.Position{X: 6, Y: 1}})
	s.Require().NoError(err)
	s.Equal([]string{"fog"}, enc.PlacesAt("goblin"), "it stands in the fog, on its edge")
	s.True(sees(enc, "keen"), "four cells off, in the fog")
	_, err = enc.Step(&encounter.StepInput{Member: "goblin", To: spatial.Position{X: 7, Y: 1}})
	s.Require().NoError(err)

	told := func(observer encounter.MemberID) []string {
		story, err := enc.Story(&encounter.StoryInput{Audience: observer})
		s.Require().NoError(err)
		var kinds []string
		for _, entry := range story {
			raw := string(entry.Payload)
			if strings.Contains(raw, `"In Fog"`) && strings.Contains(raw, `"goblin"`) {
				for _, kind := range []encounter.ActivationResultKind{encounter.ResultConditionApplied, encounter.ResultConditionRemoved} {
					if strings.Contains(raw, `"`+string(kind)+`"`) {
						kinds = append(kinds, string(kind))
					}
				}
			}
		}
		return kinds
	}
	both := []string{string(encounter.ResultConditionApplied), string(encounter.ResultConditionRemoved)}
	s.Equal(both, told("goblin"))
	s.Equal(both, told("keen"), "keen sees it in the fog, so hears it enter and leave")
	s.Empty(told("dull"), "dull sees nothing through the fog")
}
