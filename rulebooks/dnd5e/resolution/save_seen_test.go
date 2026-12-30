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
//
// A save with seen left out is one neither can answer, and the courier
// refuses it ([answerable], law 9).
const seenSite = `{
  "marker": {"again": "stack"},
  "fails_if_seen": {"again": "replace", "effects": [
    {"on": ["save"], "when": [{"seen": ["yes"]}], "do": [{"kind": "auto_fail"}]}]},
  "fails_if_unseen": {"again": "replace", "effects": [
    {"on": ["save"], "when": [{"seen": ["no"]}], "do": [{"kind": "auto_fail"}]}]}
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

func (s *SaveSeenTestSuite) TestASaveWithNoOtherSourceLeavesSeenOut() {
	// seen is left out of a save that came from no other creature. A held
	// status that reads it cannot answer such a save, and the courier
	// refuses the firing rather than read the missing fact as either answer
	// ([answerable], law 9): the refusal naming "seen is missing" is how the
	// absence shows. Without such a status the same save resolves.
	hostRaised := func(held ...status.Data) (*Output, error) {
		roller := &facesRoller{faces: []int{20}}
		machine := NewSave(&SaveInput{
			SaverID: heroID, Ability: abilities.DEX, DC: 10,
			D20Source: dnd5eEvents.RollSource{Ref: refs.Spells.ViciousMockery(), Name: "Test Save", SourceID: courierClericID},
			Roller:    roller, Chooser: takeEveryOffer{},
		})
		return Resolve(s.ctx, &Input{
			World: s.placedWorld(), Machine: machine, Game: s.game,
			Participants: []Participant{s.member(heroID, held...), s.member(allyID), s.member(courierClericID)},
			Capabilities: encounter.Capabilities{
				Initiative: orderAsGiven{}, Driver: passDriver{}, Participation: everyoneParticipates{},
				Sight: s.sight, Equipment: noHandsAreObserved{}, HeldStatuses: noHandsAreObserved{},
				Sheets: noSheetsAsked{}, Roller: roller, Actors: Actors,
			},
		})
	}
	bareRoll := func(held ...status.Data) (*SaveRollOutput, error) {
		return RollSave(s.ctx, &SaveRollInput{
			Character: s.member(heroID, held...).Character, Ability: abilities.DEX,
			Roller: &facesRoller{faces: []int{12}}, Game: s.game,
		})
	}

	s.Run("a host-raised save", func() {
		_, err := hostRaised(failsIfSeen)
		s.Require().ErrorIs(err, ErrStatusCannotAnswer, "the save names the saver as its source, whatever the host's die names")
		s.ErrorContains(err, "seen is missing")

		out, err := hostRaised(status.Data{ID: "marker"})
		s.Require().NoError(err)
		outcome, ok := out.Outcome.(SaveOutcome)
		s.Require().True(ok)
		s.True(outcome.Result.Success, "with nothing reading seen, the save resolves")
	})
	s.Run("a bare save roll", func() {
		_, err := bareRoll(failsIfSeen)
		s.Require().ErrorIs(err, ErrStatusCannotAnswer, "a bare roll names the saver as its source")
		s.ErrorContains(err, "seen is missing")

		out, err := bareRoll(status.Data{ID: "marker"})
		s.Require().NoError(err)
		s.Equal(12, out.Roll)
	})
}

// TestASaveWithNoVisibilityInstalledStillThrows is the courier's save door
// asked with a context that carries no visibility at all, as a caller
// that never went through an entry would: the save still throws, the
// cleric named as its source, and seen is left out because nothing can
// say.
func (s *SaveSeenTestSuite) TestASaveWithNoVisibilityInstalledStillThrows() {
	cast, err := attachAll(s.ctx, newSurface(events.NewEventBus()), &attachAllInput{
		Game: s.game, Participants: []Participant{s.member(heroID), s.member(courierClericID)}, Roller: &facesRoller{},
	})
	s.Require().NoError(err)
	c := &courier{game: s.game, cast: cast, held: map[string]status.Held{}}
	test, err := c.saveTest(context.Background(), &doorSave{
		Saver: heroID, Ability: abilities.DEX, DC: 10,
		Source: dnd5eEvents.RollSource{Ref: refs.Spells.ViciousMockery(), Name: "Test Save", SourceID: courierClericID},
	})
	s.Require().NoError(err, "no visibility is no refusal")
	s.Equal(status.Save, test.Event.Subject)
	s.Equal(generic.Value(abilities.DEX), test.Event.Facts[status.FacetAbility])
	_, said := test.Event.Facts[status.FacetSeen]
	s.False(said, "nothing can say whether the hero sees the cleric")
}
