package resolution

import (
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/dice"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// rebukeSite is the places' site beside rebuke, which, hurt, marks its
// holder's attacker rebuked: whoever the damage names as its dealer takes
// the mark.
var rebukeSite = strings.TrimSuffix(strings.TrimSpace(placesSite), "}") + `,
  "rebuke": {"again": "replace", "effects": [{"on": ["hurt"], "do": [{"kind": "apply", "status": "rebuked", "to": "attacker"}]}]},
  "rebuked": {"again": "ignore"}
}`

// The cast floor is Fog Cloud's, twenty feet about the floor's centre:
// (0,5) stands outside it and (1,5) inside.
var (
	farOff     = spatial.Position{X: 0, Y: 5}
	intoTheFog = spatial.Position{X: 1, Y: 5}
)

// castFloor is the cleric's Fog Cloud given the burning floor (2d6 at DC
// 13 for 3 rounds) in fog_cloud's stead, cast on the floor's centre: the
// place it opens, the areas standing after, and what the cleric holds.
func (s *PlacesTestSuite) castFloor() ([]Place, []encounter.SightAreaData, []status.Data) {
	d := spells.CastDefinition(spells.CastDefinitionInput{Spell: spells.FogCloud, SpellSaveDC: castStatusDC})
	s.Require().NotNil(d)
	d.Cast.Area.Place.Status = combatActions.StatusGiving{ID: "burning_floor", With: map[string]any{"dice": "2d6", "dc": 13, "rounds": 3}}
	machine, err := NewAction(&ActionInput{ApplicationID: "fog-1", Definition: *d, AttackerID: courierClericID,
		AreaCenter: &floorCentre, Roller: dice.NewRoller(), StaleTargetPolicy: StaleTargetRefuse})
	s.Require().NoError(err)
	cast, err := s.run(machine, dice.NewRoller(), s.placesWorld(outside), nil, s.party(nil, nil, nil)...)
	s.Require().NoError(err)
	return placesAfter(nil, cast), areasOf(nil, cast), statusesOf(cast, courierClericID)[1:]
}

// dealtBy is the source id out's one status damage names, and the source
// id the save before it names.
func (s *PlacesTestSuite) dealtBy(out *Output) (damage, save string) {
	s.Require().Len(out.Acts, 1, "the floor's scorch deals once")
	s.Require().NotNil(out.Acts[0].Damage)
	s.Require().NotNil(out.Acts[0].Damage.Calculation)
	s.Require().NotEmpty(out.Acts[0].Damage.Calculation.Components)
	s.Require().Len(out.Saved, 1, "the scorch's save is told")
	s.Require().NotNil(out.Saved[0].Save.Calculation)
	s.Require().NotEmpty(out.Saved[0].Save.Calculation.Components)
	return out.Acts[0].Damage.Calculation.Components[0].Source.SourceID, out.Saved[0].Save.Calculation.Components[0].Source.SourceID
}

// TestACastFloorsDamageNamesTheCaster: the hero, holding rebuke, steps
// onto the burning floor the cleric's cast opened, fails the scorch's
// save (a 2) and takes the 2d6. The floor's damage and its save name the
// cleric, who made the place (the giver of the place's status, the spell
// its origin), not the hero who holds scorched nor the place; and the
// damage's attacker is the cleric, whom the hero's rebuke marks.
func (s *PlacesTestSuite) TestACastFloorsDamageNamesTheCaster() {
	s.game = s.gameOf(rebukeSite)
	places, areas, cleric := s.castFloor()
	roller := &facesRoller{faces: []int{2, 3, 4}}
	out, err := s.run(s.step(farOff, intoTheFog, roller, nil), roller, s.placesWorld(farOff, areas...), places,
		s.party([]status.Data{{ID: "rebuke"}}, nil, cleric)...)
	s.Require().NoError(err)
	s.Empty(roller.faces, "the save and the dice are rolled")
	damage, save := s.dealtBy(out)
	s.Equal(courierClericID, damage, "the floor's damage names its caster")
	s.Equal(courierClericID, save, "the floor's save names its caster")
	_, rebuked := status.Find(statusesOf(out, courierClericID), "rebuked")
	s.True(rebuked, "the damage's attacker is the caster")
	_, self := status.Find(statusesOf(out, heroID), "rebuked")
	s.False(self, "the hero did not burn herself")
}

// TestAnAuthoredFloorsDamageNamesThePlace: the same step onto a burning
// floor an author put in the room (its status records no origin, and no
// giver) names the place itself, on the damage and on its save. Nobody
// made it, so the hurt has no attacker: the hero's rebuke marks no one,
// the place included.
func (s *PlacesTestSuite) TestAnAuthoredFloorsDamageNamesThePlace() {
	s.game = s.gameOf(rebukeSite)
	places, area := s.floor()
	roller := &facesRoller{faces: []int{2, 3, 4}}
	out, err := s.run(s.step(outside, onTheEdge, roller, nil), roller, s.placesWorld(outside, area), places,
		s.party([]status.Data{{ID: "rebuke"}}, nil, nil)...)
	s.Require().NoError(err)
	s.Empty(roller.faces)
	damage, save := s.dealtBy(out)
	s.Equal(floorID, damage, "nothing made the floor: it names itself")
	s.Equal(floorID, save)
	s.NotContains(placeHolds(out, floorID), "rebuked", "the place is no attacker: it holds no mark")
	for _, id := range []string{heroID, allyID, courierClericID} {
		s.NotContains(links(statusesOf(out, id)), "rebuked", "%s is marked by nothing", id)
	}
}

// TestAFloorWhoseOriginIsThePlaceNamesThePlace: an authored floor whose
// status records the place as its origin, a giver beside it, is still
// made by nothing: it names itself. The marker the place holds before it,
// under no link and a creature its origin, is not the floor's status.
func (s *PlacesTestSuite) TestAFloorWhoseOriginIsThePlaceNamesThePlace() {
	places, area := s.floor()
	places[0].Statuses[0].With[status.FromHole] = status.OriginOfPlace(floorID).String()
	places[0].Statuses[0].With[status.GiverHole] = courierClericID
	marker := status.Data{ID: "marker", With: map[string]any{status.FromHole: status.OriginOfMember(allyID).String()}}
	places[0].Statuses = append([]status.Data{marker}, places[0].Statuses...)
	roller := &facesRoller{faces: []int{2, 3, 4}}
	out, err := s.run(s.step(outside, onTheEdge, roller, nil), roller, s.placesWorld(outside, area), places, s.party(nil, nil, nil)...)
	s.Require().NoError(err)
	damage, save := s.dealtBy(out)
	s.Equal(floorID, damage)
	s.Equal(floorID, save)
}

// TestAFloorAMemberGaveNamesTheMember: a floor whose status records a
// creature as its origin names that creature.
func (s *PlacesTestSuite) TestAFloorAMemberGaveNamesTheMember() {
	places, area := s.floor()
	places[0].Statuses[0].With[status.FromHole] = status.OriginOfMember(allyID).String()
	roller := &facesRoller{faces: []int{2, 3, 4}}
	out, err := s.run(s.step(outside, onTheEdge, roller, nil), roller, s.placesWorld(outside, area), places, s.party(nil, nil, nil)...)
	s.Require().NoError(err)
	damage, save := s.dealtBy(out)
	s.Equal(allyID, damage)
	s.Equal(allyID, save)
}

// TestAFloorASpellGaveWithNoGiverNamesThePlace: a floor whose status
// records a spell as its origin but no giver names no caster: it names
// itself.
func (s *PlacesTestSuite) TestAFloorASpellGaveWithNoGiverNamesThePlace() {
	places, area := s.floor()
	places[0].Statuses[0].With[status.FromHole] = status.OriginOfRef(status.RefOf("burning_floor")).String()
	roller := &facesRoller{faces: []int{2, 3, 4}}
	out, err := s.run(s.step(outside, onTheEdge, roller, nil), roller, s.placesWorld(outside, area), places, s.party(nil, nil, nil)...)
	s.Require().NoError(err)
	damage, save := s.dealtBy(out)
	s.Equal(floorID, damage)
	s.Equal(floorID, save)
}
