// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/events"
	generic "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// seenSite is the site a save's seen fact is tested with. Each status reads
// seen on its holder's save, so what a save fact carries shows on the save:
//
//	marker            held so a call is on the statuses path; does nothing
//	fails_if_seen     fails its holder's save when seen is yes
//	fails_if_unseen   fails its holder's save when seen is no
//	quick_if_unseen   advantage on its holder's save when seen is no
//
// A save with seen left out is one none can answer, and the courier refuses
// it ([answerable], law 9).
const seenSite = `{
  "marker": {"again": "stack"},
  "fails_if_seen": {"again": "replace", "effects": [
    {"on": ["save"], "when": [{"seen": ["yes"]}], "do": [{"kind": "auto_fail"}]}]},
  "fails_if_unseen": {"again": "replace", "effects": [
    {"on": ["save"], "when": [{"seen": ["no"]}], "do": [{"kind": "auto_fail"}]}]},
  "quick_if_unseen": {"again": "replace", "effects": [
    {"on": ["save"], "when": [{"seen": ["no"]}], "do": [{"kind": "mode", "toward": "advantage"}]}]}
}`

// seenHolds are the two auto-fail statuses, so a save that fails names
// which of them heard it.
var (
	failsIfSeen   = status.Data{ID: "fails_if_seen"}
	failsIfUnseen = status.Data{ID: "fails_if_unseen"}
)

// heroIsBlind is everyone seeing the whole map but the hero, who sees
// nothing: a blinded saver, whose sight range is zero
// ([status.SheetRead.SightFeet]), while everyone else still sees it.
type heroIsBlind struct{}

func (heroIsBlind) Sight(members []encounter.MemberID) (map[encounter.MemberID]int, error) {
	out, err := everyoneSeesTheWholeMap{}.Sight(members)
	if err != nil {
		return nil, err
	}
	if _, ok := out[heroID]; ok {
		out[heroID] = 0
	}
	return out, nil
}

// SaveSeenTestSuite holds a saving throw's seen fact
// (rpg-project#1988): yes when the saver sees the creature the save came
// from, no when it cannot, left out when the save came from no other
// creature or nothing can say.
type SaveSeenTestSuite struct {
	strikeScenes
	sight encounter.Sight
}

func TestSaveSeenSuite(t *testing.T) {
	suite.Run(t, new(SaveSeenTestSuite))
}

func (s *SaveSeenTestSuite) SetupTest() {
	s.strikeScenes.SetupTest()
	s.game = s.gameOf(seenSite)
	s.sight = everyoneSeesTheWholeMap{}
}

// resolveSeen resolves machine over cast in the placed room, the members
// seeing as s.sight says, with roller.
func (s *SaveSeenTestSuite) resolveSeen(machine Machine, roller *facesRoller, cast ...Participant) *Output {
	out, err := s.addressed(cast)(Resolve(s.ctx, &Input{
		World: s.placedWorld(), Participants: cast, Machine: machine, Game: s.game,
		Capabilities: encounter.Capabilities{
			Initiative: orderAsGiven{}, Driver: passDriver{}, Participation: everyoneParticipates{},
			Sight: s.sight, Equipment: noHandsAreObserved{}, HeldStatuses: noHandsAreObserved{},
			Sheets: noSheetsAsked{}, Roller: roller, Actors: Actors,
		},
	}))
	s.Require().NoError(err)
	return out
}

// baneOn is the cleric casting Bane (a Charisma save) at the hero holding
// held, the d20 thrown at 20 so only an auto-fail fails it; it hands back
// whether the hero made the save.
func (s *SaveSeenTestSuite) baneOn(held ...status.Data) bool {
	d := spells.CastDefinition(spells.CastDefinitionInput{Spell: spells.Bane, SpellSaveDC: castStatusDC})
	s.Require().NotNil(d)
	roller := &facesRoller{faces: []int{20}}
	machine, err := NewAction(&ActionInput{
		ApplicationID: "bane-1", Definition: *d, AttackerID: courierClericID,
		TargetIDs: []string{heroID}, Roller: roller, StaleTargetPolicy: StaleTargetRefuse,
	})
	s.Require().NoError(err)
	out := s.resolveSeen(machine, roller,
		s.member(heroID, held...), s.member(allyID), s.member(courierClericID, status.Data{ID: "marker"}))
	cast, ok := out.Outcome.(CastOutcome)
	s.Require().True(ok, "a cast outcome, not %T", out.Outcome)
	s.Require().Len(cast.Targets, 1)
	s.Require().NotNil(cast.Targets[0].Save, "Bane asks a save")
	return cast.Targets[0].Save.Succeeded
}

func (s *SaveSeenTestSuite) TestASpellSaveIsSeenWhenTheSaverSeesTheCaster() {
	s.False(s.baneOn(failsIfSeen), "the hero sees the cleric: the save carries seen yes")
	s.True(s.baneOn(failsIfUnseen), "and not seen no")
}

func (s *SaveSeenTestSuite) TestASpellSaveIsUnseenWhenTheSaverCannotSeeTheCaster() {
	s.sight = heroIsBlind{}
	s.False(s.baneOn(failsIfUnseen), "the hero cannot see the cleric: the save carries seen no")
	s.True(s.baneOn(failsIfSeen), "and not seen yes")
}

// knockedDown is the hero's knockdown dagger at the ally holding held: a
// hit (15) for 3, the ally's Strength save thrown at 20, so only an
// auto-fail fails it; it hands back whether the ally made the save.
func (s *SaveSeenTestSuite) knockedDown(held ...status.Data) bool {
	in := s.strike()
	in.Definition = knockdown()
	s.roller.faces = []int{15, 3, 20}
	out := s.resolveSeen(NewStrike(in), s.roller, s.three(nil, held, nil)...)
	o := s.outcomeOf(out)
	s.Require().True(o.Hit)
	s.Require().Len(o.Statuses, 1)
	s.Require().NotNil(o.Statuses[0].Contest, "the rider asks a save")
	return o.Statuses[0].Contest.Succeeded
}

func (s *SaveSeenTestSuite) TestAnOnHitSaveIsSeenFromTheAttacker() {
	s.False(s.knockedDown(failsIfSeen), "the ally sees the hero who hit it: the save carries seen yes")
	s.True(s.knockedDown(failsIfUnseen), "and not seen no")
}

// TestASaveWithNoOtherSourceSaysUnseen: a save that came from no other
// creature says seen no, because there is no creature the saver sees
// (rpg-project#1988 gap ruling). A host-raised save and a bare roll both
// name the saver as their source, whatever the host's die names.
func (s *SaveSeenTestSuite) TestASaveWithNoOtherSourceSaysUnseen() {
	hostRaised := func(held status.Data) bool {
		roller := &facesRoller{faces: []int{20}}
		machine := NewSave(&SaveInput{
			SaverID: heroID, Ability: abilities.DEX, DC: 10,
			D20Source: dnd5eEvents.RollSource{Ref: refs.Spells.ViciousMockery(), Name: "Test Save", SourceID: courierClericID},
			Roller:    roller, Chooser: takeEveryOffer{},
		})
		out := s.resolveSeen(machine, roller, s.member(heroID, held), s.member(allyID), s.member(courierClericID))
		outcome, ok := out.Outcome.(SaveOutcome)
		s.Require().True(ok)
		s.Require().NotNil(outcome.Result)
		return outcome.Result.Success
	}
	s.Run("a host-raised save", func() {
		s.False(hostRaised(failsIfUnseen), "the save says seen no")
		s.True(hostRaised(failsIfSeen), "and not seen yes")
	})
	s.Run("a bare save roll", func() {
		out, err := RollSave(s.ctx, &SaveRollInput{
			Character: s.member(heroID, status.Data{ID: "quick_if_unseen"}).Character, Ability: abilities.DEX,
			Roller: &facesRoller{faces: []int{3, 17}}, Game: s.game,
		})
		s.Require().NoError(err)
		s.Equal(17, out.Roll, "seen no: advantage keeps the higher of two dice")
	})
}

// courierFor is a courier over the hero and the cleric, for asking its
// save door directly.
func (s *SaveSeenTestSuite) courierFor() *courier {
	cast, err := attachAll(s.ctx, newSurface(events.NewEventBus()), &attachAllInput{
		Game: s.game, Participants: []Participant{s.member(heroID), s.member(courierClericID)}, Roller: &facesRoller{},
	})
	s.Require().NoError(err)
	return &courier{game: s.game, cast: cast, held: map[string]status.Held{}}
}

// clericSave is the hero's Dexterity save with the cleric as its source.
func clericSave() *doorSave {
	return &doorSave{
		Saver: heroID, Ability: abilities.DEX, DC: 10,
		Source: dnd5eEvents.RollSource{Ref: refs.Spells.ViciousMockery(), Name: "Test Save", SourceID: courierClericID},
	}
}

// TestASaveWhoseSightCannotBeAnsweredLeavesSeenOut: the cleric is a real
// source, and the door installed with no world ([installTruth], as every
// entry but Resolve installs it) cannot say whether the hero sees it, so
// seen is left out, as an attack frame leaves Sees unknown
// ([strikeMachine.attackRollFrame]).
func (s *SaveSeenTestSuite) TestASaveWhoseSightCannotBeAnsweredLeavesSeenOut() {
	c := s.courierFor()
	test, err := c.saveTest(installTruth(s.ctx, nil, c.cast, nil), clericSave())
	s.Require().NoError(err)
	s.Equal(status.Save, test.Event.Subject)
	s.Equal(generic.Value(abilities.DEX), test.Event.Facts[status.FacetAbility])
	_, said := test.Event.Facts[status.FacetSeen]
	s.False(said, "nothing can say whether the hero sees the cleric")
}

// TestASaveWithNoVisibilityInstalledIsABrokenWorld: every entry installs a
// visibility ([installTruth]), so a save from a real source asked with none
// is refused as the attack frame and the reactor's sight refuse it
// ([ErrBadWorld]). A save from no other creature needs no sight and says no.
func (s *SaveSeenTestSuite) TestASaveWithNoVisibilityInstalledIsABrokenWorld() {
	c := s.courierFor()
	_, err := c.saveTest(context.Background(), clericSave())
	s.Require().ErrorIs(err, ErrBadWorld)

	own := clericSave()
	own.Source.SourceID = heroID
	test, err := c.saveTest(context.Background(), own)
	s.Require().NoError(err)
	s.Equal(status.No, test.Event.Facts[status.FacetSeen])
}

// TestAnAuthoredPlacesSaveSaysUnseen: a place an author put in the room
// names itself as its save's source ([courier.madeBy]), and a place is no
// creature, so its save says seen no (rpg-project#1988 G1). The hero
// starting her turn in the burning pit, and standing in it at a world
// round, holds a status that fails her save on seen no: each save
// resolves, and fails.
func (s *PlacesTestSuite) TestAnAuthoredPlacesSaveSaysUnseen() {
	for name, machine := range map[string]func(*facesRoller) Machine{
		"turn start":  func(r *facesRoller) Machine { return s.turnStart(r) },
		"world round": func(r *facesRoller) Machine { return s.worldRound(r, nil) },
	} {
		s.Run(name, func() {
			s.game = s.authoredGame(seenSite)
			places, area := s.pit()
			before := s.member(heroID).Character.HitPoints
			roller := &facesRoller{faces: []int{20, 3, 4}}
			out, err := s.run(machine(roller), roller, s.placesWorld(floorCentre, area), places,
				s.party([]status.Data{failsIfUnseen}, nil, nil)...)
			s.Require().NoError(err, "the pit's save says seen, so a status reading it can answer")
			s.Equal(before-7, s.hp(out, before), "a 20 that fails on seen no takes the whole 2d6")
		})
	}
}
