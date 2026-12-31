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
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/saves"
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
//	dex_if_seen       advantage on its holder's Dexterity save when seen is
//	                  yes: Danger Sense's shape
//	hold              asks its holder a Constitution save at each turn end,
//	                  and ends when it is passed
//
// A save with seen left out is one none can answer, and the courier refuses
// it ([answerable], law 9).
const seenSite = `{
  "marker": {"again": "stack"},
  "fails_if_seen": {"again": "replace", "effects": [
    {"on": ["save"], "when": [{"seen": ["yes"]}], "do": [{"kind": "auto_fail"}]}]},
  "fails_if_unseen": {"again": "replace", "effects": [
    {"on": ["save"], "when": [{"seen": ["no"]}], "do": [{"kind": "auto_fail"}]}]},
  "hold": {"again": "replace", "effects": [
    {"name": "shake", "on": ["turn_end"], "do": [{"kind": "save", "to": "holder", "ability": "con", "dc": 10, "for": "shake"}]},
    {"name": "shaken off", "on": ["save_result"], "when": [{"save": ["passed"], "for": ["shake"]}], "do": [{"kind": "end", "status": "hold", "to": "holder"}]}]},
  "dex_if_seen": {"again": "replace", "effects": [
    {"on": ["save"], "when": [{"ability": ["dex"], "seen": ["yes"]}], "do": [{"kind": "mode", "toward": "advantage"}]}]},
  "quick_if_unseen": {"again": "replace", "effects": [
    {"on": ["save"], "when": [{"seen": ["no"]}], "do": [{"kind": "mode", "toward": "advantage"}]}]}
}`

// seenHolds are the two auto-fail statuses, so a save that fails names
// which of them heard it.
var (
	failsIfSeen   = status.Data{ID: "fails_if_seen"}
	failsIfUnseen = status.Data{ID: "fails_if_unseen"}
)

// statusesSee is each member seeing as far as the statuses it holds leave
// it, read the way the session's sheet seam reads them ([status.ReadSheet],
// [status.SheetRead.SightFeet]): a member holding blinded sees nothing,
// everyone else the whole map.
type statusesSee struct {
	game *status.Game
	held map[encounter.MemberID][]status.Data
}

func (v statusesSee) Sight(members []encounter.MemberID) (map[encounter.MemberID]int, error) {
	out := make(map[encounter.MemberID]int, len(members))
	for _, id := range members {
		held, err := v.game.LoadHeld(v.held[id])
		if err != nil {
			return nil, err
		}
		read, err := status.ReadSheet(held, status.SheetFacts{})
		if err != nil {
			return nil, err
		}
		out[id] = 0
		if read.SightFeet(unlimitedSight) > 0 {
			out[id] = unlimitedSight
		}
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
	// wall, when set, is authored into the placed room.
	wall *encounter.BoundaryData
}

func TestSaveSeenSuite(t *testing.T) {
	suite.Run(t, new(SaveSeenTestSuite))
}

func (s *SaveSeenTestSuite) SetupTest() {
	s.strikeScenes.SetupTest()
	s.game = s.gameOf(seenSite)
	s.sight = everyoneSeesTheWholeMap{}
	s.wall = nil
}

// world is the placed room, with s.wall authored into it when set.
func (s *SaveSeenTestSuite) world() encounter.EncounterData {
	w := s.placedWorld()
	if s.wall != nil {
		withWall(s.T(), &w, *s.wall)
	}
	return w
}

// resolveSeen resolves machine over cast in the placed room, the members
// seeing as s.sight says, with roller.
func (s *SaveSeenTestSuite) resolveSeen(machine Machine, roller *facesRoller, cast ...Participant) *Output {
	out, err := s.addressed(cast)(resolvePaid(s.ctx, &Input{
		World: s.world(), Participants: cast, Machine: machine, Game: s.game,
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
		s.member(heroID, held...), s.member(allyID), caster(s.member(courierClericID, status.Data{ID: "marker"})))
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
	s.Run("the saver is blinded", func() {
		blinded := status.Data{ID: "blinded"}
		for _, tc := range []struct {
			fails status.Data
			made  bool
		}{{failsIfUnseen, false}, {failsIfSeen, true}} {
			s.sight = statusesSee{game: s.game, held: map[encounter.MemberID][]status.Data{heroID: {blinded, tc.fails}}}
			s.Equal(tc.made, s.baneOn(blinded, tc.fails), "the blinded hero cannot see the cleric: seen no (%s)", tc.fails.ID)
		}
	})
	s.Run("a wall stands between them", func() {
		s.sight = everyoneSeesTheWholeMap{}
		s.wall = &encounter.BoundaryData{
			From: encounter.PositionData{X: 1, Y: 1}, To: encounter.PositionData{X: 2, Y: 1},
			BlocksMovement: true, BlocksLineOfSight: true,
		}
		s.False(s.baneOn(failsIfUnseen), "the wall hides the cleric: seen no")
		s.True(s.baneOn(failsIfSeen), "and not seen yes")
	})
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
		out := s.resolveSeen(machine, roller, s.member(heroID, held), s.member(allyID), caster(s.member(courierClericID)))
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
		Game: s.game, Participants: []Participant{s.member(heroID), caster(s.member(courierClericID))}, Roller: &facesRoller{},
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

// heldAfterTurnEnd is whether the ally still holds hold after her turn
// ends, holding hold (given by giver, or by nobody) and other: her turn-end
// save is thrown at 20, so she keeps hold only if other fails the save.
func (s *SaveSeenTestSuite) heldAfterTurnEnd(giver string, other status.Data) bool {
	hold := status.Data{ID: "hold"}
	if giver != "" {
		hold.With = map[string]any{status.GiverHole: giver}
	}
	roller := &facesRoller{faces: []int{20}}
	machine, err := NewBoundary(&BoundaryInput{
		Crossed: []encounter.Boundary{{Kind: encounter.TurnEnded, Subject: allyID, Round: 1}}, Roller: roller,
	})
	s.Require().NoError(err)
	out := s.resolveSeen(machine, roller, s.member(heroID), s.member(allyID, hold, other), caster(s.member(courierClericID)))
	s.Empty(roller.faces, "her turn-end save is thrown")
	for _, ch := range out.DirtyCharacters {
		if ch.ID == allyID {
			_, held := status.Find(statusesOf(out, allyID), "hold")
			return held
		}
	}
	return true // her sheet is not written back: nothing she holds changed
}

// TestATurnEndSaveOnAGivenStatusIsSeenFromItsGiver: a status one creature
// gave another names its giver as its save's source ([courier.sourceOf]),
// so the save says whether the saver sees the giver: the ally, holding
// hold the hero gave her, sees the hero. A status nobody gave names its
// holder, the saver herself, and says no.
func (s *SaveSeenTestSuite) TestATurnEndSaveOnAGivenStatusIsSeenFromItsGiver() {
	s.True(s.heldAfterTurnEnd(heroID, failsIfSeen), "the hero gave it and she sees him: seen yes fails her save")
	s.False(s.heldAfterTurnEnd(heroID, failsIfUnseen), "and not seen no: she shakes it off")

	s.True(s.heldAfterTurnEnd("", failsIfUnseen), "nobody gave it: seen no fails her save")
	s.False(s.heldAfterTurnEnd("", failsIfSeen), "and not seen yes")
}

// deathSaveHolding is the dying hero's death save holding held, its d20
// faces 3 and then 17: a failure on one die, a success when something
// gives her advantage.
func (s *SaveSeenTestSuite) deathSaveHolding(held ...status.Data) (*DeathSaveOutput, error) {
	c := deathSaveCharacter(0, &saves.DeathSaveState{})
	c.Statuses = held
	return DeathSave(s.ctx, &DeathSaveInput{Game: s.game, Character: c, Roller: &facesRoller{faces: []int{3, 17}}})
}

// TestADeathSaveSaysUnseen: a death save comes from no creature but the
// dying one herself, so it says seen no, by the same rule as every
// self-sourced save: a status reading seen answers it, and is not refused.
func (s *SaveSeenTestSuite) TestADeathSaveSaysUnseen() {
	out, err := s.deathSaveHolding(status.Data{ID: "quick_if_unseen"})
	s.Require().NoError(err)
	s.Equal(character.DeathSaveOutcomeSuccess, out.Result.Outcome, "seen no: advantage keeps the 17")

	out, err = s.deathSaveHolding(failsIfSeen)
	s.Require().NoError(err)
	s.Equal(character.DeathSaveOutcomeFailure, out.Result.Outcome, "seen yes is not said: the 3 stands")
}

// TestADangerSenseShapedStatusLetsADeathSaveResolve: a status whose When
// is Danger Sense's ({ability: dex, seen: yes} on a save) does not refuse
// a death save. The death save says it rolls no ability and seen no; either
// refused fact decides the When ([generic.When]'s judge), so the status does
// not apply and the 3 stands.
func (s *SaveSeenTestSuite) TestADangerSenseShapedStatusLetsADeathSaveResolve() {
	out, err := s.deathSaveHolding(status.Data{ID: "dex_if_seen"})
	s.Require().NoError(err, "seen no refuses the When before the missing ability can make it depend")
	s.Equal(character.DeathSaveOutcomeFailure, out.Result.Outcome, "no advantage")
}

// TestAResumedSaveFromACreatureReadsTheResumesSight: a floor the ally
// made names her as its save's source ([courier.madeBy]), so the hero's
// save on stepping in reads whether she sees the ally. It pauses at the
// offer on her save (she holds Resistance, nobody answers) and is resumed
// declined: the resumed save asks the sight again, under the resume's
// own installed visibility, and resolves, still naming the ally.
func (s *PlacesTestSuite) TestAResumedSaveFromACreatureReadsTheResumesSight() {
	places, area := s.floor()
	places[0].Statuses[0].With[status.FromHole] = status.OriginOfMember(allyID).String()
	roller := &facesRoller{faces: []int{2}}
	out, err := s.run(s.step(outside, onTheEdge, roller, silentChooser{}), roller, s.placesWorld(outside, area), places,
		s.party([]status.Data{{ID: "resistance"}}, nil, nil)...)
	s.Require().NoError(err)
	s.Require().NotNil(out.Posed, "the step paused at the offer on her save")
	paused := statusesOf(out, heroID)

	roller = &facesRoller{faces: []int{3, 4}}
	m, err := Resume(&ResumeInput{Pause: *out.Posed, Answer: Decline(), Roller: roller, Chooser: silentChooser{}})
	s.Require().NoError(err)
	again, err := s.run(m, roller, s.placesWorld(outside, area), places, s.party(paused, nil, nil)...)
	s.Require().NoError(err, "the resumed save reads its sight under the resume's visibility")
	s.Require().Nil(again.Posed)
	_, save := s.dealtBy(again)
	s.Equal(allyID, save, "the save still names the ally who made the floor")
}

// contestHolding is the cleric's Dexterity contest (DC 30, a failure gives
// prone) against the hero holding held, the d20 a 3 and then a 17. It
// hands back the outcome's save total: a 17 means a status gave her
// advantage.
func (s *SaveSeenTestSuite) contestHolding(held ...status.Data) int {
	roller := &facesRoller{faces: []int{3, 17}}
	gate := &saves.SaveGate{Abilities: []abilities.Ability{abilities.DEX}, DC: saves.DCStatic(30), OnSuccess: saves.Negated, Recurrence: saves.RecurrenceNone}
	cause := dnd5eEvents.SaveCause{Trigger: dnd5eEvents.SaveTriggerSpell, EffectRef: refs.Statuses.Prone(), InstigatorID: courierClericID}
	out := s.resolveSeen(NewContest(&ContestInput{
		Gate: gate, SaverID: heroID, Statuses: []combatActions.StatusGiving{{ID: "prone"}}, Cause: cause, Roller: roller,
	}), roller, s.member(heroID, held...), s.member(allyID), caster(s.member(courierClericID)))
	o, ok := out.Outcome.(ContestOutcome)
	s.Require().True(ok, "a contest outcome, not %T", out.Outcome)
	s.False(o.Succeeded, "DC 30 fails")
	s.Contains(heldIDs(out, heroID), "prone", "and the failure gives prone under the contest's carrier")
	return o.Save.Result.Roll
}

// TestAContestSaveStatesItsFactsToDodgingAndDangerSense: a contest's save
// is thrown through the save door and states its ability and seen (the
// contest's instigator is the cleric, whom the hero sees, but the save
// the contest raises is host-raised and names the hero: seen no). A
// holder of dodging ({ability: dex}) or of Danger Sense's shape
// ({ability: dex, seen: yes}) makes it with no error: dodging advantages
// her Dexterity save; Danger Sense's shape is refused by seen no. The
// carrier the failure's prone is given under states the same facts, and
// is never heard.
func (s *SaveSeenTestSuite) TestAContestSaveStatesItsFactsToDodgingAndDangerSense() {
	s.Equal(17, s.contestHolding(status.Data{ID: "dodging"}), "dodging: advantage on the Dexterity save")
	s.Equal(3, s.contestHolding(status.Data{ID: "dex_if_seen"}), "Danger Sense's shape: seen no, no advantage")
}
