// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

// thin_smoke_test.go is thin smoke played through the session door
// (rpg-project#1932): a site lists a status that lightly obscures
// (`obscures: light`) and stands an area holding it. Smoke hides nobody.
// What changes is how well a watcher notices what stands in it. The encounter
// says who notices, whether passively, which places what is noticed stands in,
// and how far off. The session passes that on unchanged, with the watcher
// among the others and the places among the places. The courier asks the
// rulebook and applies its answer. Every number here is the rulebook's.
//
// THE SNEAK SCENE is sneak_test.go's floor: the hall (columns 0–5) and the
// barracks (6–11) joined by one open door on row 1. A watcher stands at
// barracks (9,1) facing west through the door. alice declares sneaking out
// of its sight at hall (2,3), then walks up the hall into its view. testDice
// rolls every d20 a 10, so her Stealth (DEX 14, +2) totals 12.
//
// THE DISCOVERY SCENE is conceal_test.go's concealedWorld: the vault's whole
// floor is hidden behind the veil door. alice (proficient Perception, +4)
// walks to the veil and her automatic find check rolls. It needs 12, and the
// dice are scripted: 15 then 3.

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// thinSmoke is the status the site lists: it lightly obscures what stands
// in it, and stands until it is doused.
const thinSmoke = "thin_smoke"

// thinSmokeWords are thinSmoke's words as the site writes them.
const thinSmokeWords = `{"name":"Thin smoke","obscures":"light","maintenance":[{"ends_on":"doused"}]}`

type ThinSmokeSuite struct {
	suite.Suite

	characters *fakeCharacters
	sessions   *fakeSessions
	encounters *fakeEncounters
	stream     *fakeStream
	mgr        *session.Manager
}

func TestThinSmokeSuite(t *testing.T) { suite.Run(t, new(ThinSmokeSuite)) }

// wire builds the host over fresh stores holding the cast, rolling dice.
// Every member the world authors that the cast leaves out is given a plain
// sheet.
func (s *ThinSmokeSuite) wire(dice session.Roller, world scene, cast ...*character.Data) {
	s.stream = &fakeStream{}
	s.encounters = newFakeEncounters()
	s.sessions = newFakeSessions()
	s.characters = newFakeCharacters(cast...)
	stockAuthoredPlayers(world, s.characters)
	mgr, err := session.NewManager(&session.Config{Record: session.DiscardRecord{}, Acts: session.Told(s.stream),
		Seats: newFakeSeats(), CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{},
		Dice: dice, TurnDriver: session.Pass{},
		Sessions: s.sessions, Encounters: s.encounters, Characters: s.characters,
	})
	s.Require().NoError(err)
	s.mgr = mgr
	launchScene(s.T(), s.mgr, world)
}

// smokeArea is an area standing from launch on the authored cells, holding
// the status.
func smokeArea(id, holds string, cells []spatial.Position) encounter.PlaceInput {
	return encounter.PlaceInput{ID: id, Name: id, Cells: cells, Holds: holds, Opens: encounter.PlaceOpensAtLaunch}
}

// sneakScene is sneak_test.go's floor with the watcher (a monster ref) at
// barracks (9,1) facing the door, at peace with the party, and the areas
// standing. The site lists thin smoke.
func sneakScene(watcher string, areas ...encounter.PlaceInput) scene {
	guard := monsterAt("guard", watcher, 9, 1)
	guard.Behaviors = nil
	facingTheDoor := 270.0
	guard.FacingDegrees = &facingTheDoor
	guard.Faction = string(sneakNeutral)
	return scene{
		Field: encounter.FieldInput{
			Sharing:  encounter.SharingOwn,
			Canvas:   pointyCanvas(),
			Regions:  []encounter.RegionInput{rectRegion("hall", 0, 0, 6, 5), rectRegion("barracks", 6, 0, 6, 5)},
			Walls:    hexSeamWallsFrom(6, 0, 5, 1),
			Factions: []encounter.FactionInput{{ID: sneakNeutral}},
			Dispositions: []encounter.DispositionInput{
				{Between: [2]encounter.FactionID{sneakNeutral, encounter.FactionParty}, Stance: encounter.StanceNeutral},
			},
			Doors: []encounter.DoorInput{{
				ID: "door", Edges: []encounter.DoorEdge{{From: hexCell(5, 1), To: hexCell(6, 1)}}, State: encounter.DoorIsOpen(),
			}},
			Places: areas,
		},
		Party:    []sceneSeat{seatAt("alice", 2, 3), seatAt("bob", 0, 4)},
		Monsters: []dungeonspec.MonsterPlacement{guard},
		Endings:  []encounter.EndingInput{{Key: "out", Trigger: encounter.TriggerExternal{}}},
		Statuses: map[string]json.RawMessage{thinSmoke: json.RawMessage(thinSmokeWords)},
	}
}

// hallSmoke is thin smoke over the hall's three rows nearest the door,
// where alice walks into the watcher's view.
func hallSmoke(holds string) encounter.PlaceInput {
	return smokeArea("haze", holds, rectCells(0, 0, 6, 3))
}

// sneakUp launches the scene, has alice declare sneaking out of the
// watcher's sight, and walks her up the hall into its view. It returns
// every DC her sneak rolls faced.
func (s *ThinSmokeSuite) sneakUp(world scene) []int {
	s.T().Helper()
	s.wire(testDice{}, world, armedFighter("alice"), armedFighter("bob"))
	ctx := context.Background()
	_, err := s.mgr.SetSneaking(ctx, &session.SetSneakingInput{Session: testSession, Member: "alice", Sneaking: true})
	s.Require().NoError(err)
	_, err = s.mgr.Move(ctx, &session.MoveInput{Session: testSession, Member: "alice",
		Path: []spatial.Position{hexCell(2, 2), hexCell(2, 1), hexCell(3, 1)}})
	s.Require().NoError(err)
	var dcs []int
	for _, e := range beatsNamed(storyBeats(s.T(), s.mgr, testSession, "alice"), encounter.BeatSnuck) {
		var body snuckBeat
		e.decode(s.T(), &body)
		s.Equal(12, body.Total, "her roll is her own: a 10 and DEX 14's +2")
		dcs = append(dcs, body.DC)
	}
	return dcs
}

// sneakActs is every sneak act told to alice.
func (s *ThinSmokeSuite) sneakActs() []session.SneakAct {
	var out []session.SneakAct
	for _, a := range s.stream.published {
		if act, ok := a.Body.(session.SneakAct); ok && a.Recipient == "alice" {
			out = append(out, act)
		}
	}
	return out
}

// discoveryChecks is every discovery check told to alice, found or not.
func (s *ThinSmokeSuite) discoveryChecks() []*session.DiscoveryCheck {
	var out []*session.DiscoveryCheck
	for _, a := range s.stream.published {
		if p, ok := a.Body.(session.Perception); ok && a.Recipient == "alice" && p.Discovery != nil {
			out = append(out, p.Discovery)
		}
	}
	return out
}

// Catches a notice the session drops (no shift), or one the session
// shifts itself: the goblin's passive Perception 9, five lower in the smoke.
func (s *ThinSmokeSuite) TestASneakerInThinSmokeIsHarderForAPlainGuardToNotice() {
	dcs := s.sneakUp(sneakScene(refs.Monsters.Goblin().String(), hallSmoke(thinSmoke)))
	s.Require().NotEmpty(dcs, "walking into the goblin's view rolled for her")
	for _, dc := range dcs {
		s.Equal(9+status.PassiveDisadvantage, dc, "the goblin's passive 9, shifted by the rulebook's number")
		s.Equal(4, dc, "five lower")
	}
	acts := s.sneakActs()
	s.Require().NotEmpty(acts, "the host is told each roll")
	for _, act := range acts {
		s.Require().NotNil(act.Dimmed, "the host is told the smoke made it harder")
		s.Equal(session.Dimmed{Source: status.RefOf(thinSmoke).String(), PassiveShift: status.PassiveDisadvantage}, *act.Dimmed)
	}
}

// Catches smoke that dims a sneaker standing outside it: the same walk with
// the smoke in the barracks' far corner faces the goblin's own 9.
func (s *ThinSmokeSuite) TestASneakerOutsideTheSmokeIsNoHarderToNotice() {
	dcs := s.sneakUp(sneakScene(refs.Monsters.Goblin().String(), smokeArea("haze", thinSmoke, rectCells(10, 3, 2, 2))))
	s.Require().NotEmpty(dcs)
	for _, dc := range dcs {
		s.Equal(9, dc, "outside the smoke, the goblin's passive Perception as it stands")
	}
	for _, act := range s.sneakActs() {
		s.Nil(act.Dimmed, "nothing dimmed it")
	}
}

// Catches a watcher's senses never reaching the courier: the animated
// armor's blindsight (its stat block's sense, a held status) perceives
// through the smoke within its 60 feet, so its passive Perception is not
// shifted.
func (s *ThinSmokeSuite) TestABlindsightGuardInRangeIsNotFooledBySmoke() {
	dcs := s.sneakUp(sneakScene(refs.Monsters.AnimatedArmor().String(), hallSmoke(thinSmoke)))
	s.Require().NotEmpty(dcs, "walking into the armor's perception rolled for her")
	for _, dc := range dcs {
		s.Equal(6, dc, "the armor's passive Perception 6, unshifted: thirty feet is inside its blindsight")
	}
	for _, act := range s.sneakActs() {
		s.Nil(act.Dimmed, "nothing dimmed the armor")
	}
}

// Catches heavy fog read as thin smoke: a sneaker in Fog Cloud cannot be
// seen at all, so nothing is rolled and no DC is shifted.
func (s *ThinSmokeSuite) TestASneakerInHeavyFogIsUnchanged() {
	dcs := s.sneakUp(sneakScene(refs.Monsters.Goblin().String(), hallSmoke("fog_cloud")))
	s.Empty(dcs, "the fog hides her: no watcher sees her to notice her")
}

// findIn launches concealedWorld with the areas standing and walks the
// sharp-eyed alice to the veil, the find check's dice scripted 15 then 3.
// It says whether she found the vault.
func (s *ThinSmokeSuite) findIn(areas ...encounter.PlaceInput) bool {
	s.T().Helper()
	world := concealedWorld(encounter.DoorIsClosed())
	world.Field.Places = areas
	world.Statuses = map[string]json.RawMessage{thinSmoke: json.RawMessage(thinSmokeWords)}
	s.wire(&giveDice{rolls: []int{15, 3}}, world, sharpEyed("alice"))
	_, err := walkToFind(context.Background(), s.T(), s.mgr, "alice", veilPath)
	s.Require().NoError(err)
	return len(beatsNamed(storyBeats(s.T(), s.mgr, "sess", "alice"), encounter.BeatConcealmentRevealed)) == 1
}

// Catches a discovery the smoke does not dim: with the vault's floor in
// thin smoke, alice's find rolls at disadvantage and keeps the 3 (7 against
// 12), where in clear air the 15 finds it (19).
func (s *ThinSmokeSuite) TestASearchersDiscoveryInSmokeRollsAtDisadvantage() {
	s.True(s.findIn(), "control: in clear air her first d20 (15) finds the vault")
	clear := s.discoveryChecks()
	s.Require().Len(clear, 1)
	s.Nil(clear[0].Dimmed)
	s.Empty(clear[0].Roll.Influences)

	s.False(s.findIn(smokeArea("haze", thinSmoke, rectCells(6, 0, 6, 6))),
		"in the smoke she rolls twice and keeps the 3")
	// THE FAILED FIND IS TOLD TOO (discovery_checked, to the finder): the
	// smoke named twice, once as what dimmed it and once among the roll's
	// disadvantage, where the calculation records it.
	smoky := s.discoveryChecks()
	s.Require().Len(smoky, 1, "a failed find is told")
	s.Equal(&session.DiscoveryCheck{Ability: smoky[0].Ability, Roll: smoky[0].Roll,
		Dimmed: &session.Dimmed{Source: status.RefOf(thinSmoke).String(), Disadvantage: true}}, smoky[0])
	s.Equal([]int{15, 3}, smoky[0].Roll.Terms[0].Rolled, "both d20s are shown")
	s.Equal([]int{3}, smoky[0].Roll.Dice, "and the 3 kept")
	s.Require().Len(smoky[0].Roll.Influences, 1)
	s.Equal(session.InfluenceDisadvantage, smoky[0].Roll.Influences[0].Kind)
	s.Equal(status.RefOf(thinSmoke).String(), smoky[0].Roll.Influences[0].SourceRef)
	s.Equal("haze", smoky[0].Roll.Influences[0].SourceID, "the place it stands in")
}

// Catches a watcher with no stat block reaching the notice: the guard's
// roster row stays but its record is gone, so it has no sheet to read a
// passive Perception from. The walk into its view is refused at the sheet
// seam (ErrNoSheet), before any roll; nothing is rolled against it and no
// check fails.
func (s *ThinSmokeSuite) TestASneakPastAWatcherWithNoSheetIsRefusedBeforeAnyRoll() {
	s.wire(testDice{}, sneakScene(refs.Monsters.Goblin().String(), hallSmoke(thinSmoke)), armedFighter("alice"), armedFighter("bob"))
	ctx := context.Background()
	_, err := s.mgr.SetSneaking(ctx, &session.SetSneakingInput{Session: testSession, Member: "alice", Sneaking: true})
	s.Require().NoError(err)
	s.sessions.byID[testSession].NPCs = nil // the stat block goes; the roster row stays
	_, err = s.mgr.Move(ctx, &session.MoveInput{Session: testSession, Member: "alice",
		Path: []spatial.Position{hexCell(2, 2), hexCell(2, 1), hexCell(3, 1)}})
	s.Require().ErrorIs(err, session.ErrNoSheet)
	s.NotContains(err.Error(), "check failed")
	s.Empty(beatsNamed(storyBeats(s.T(), s.mgr, testSession, "alice"), encounter.BeatSnuck), "nothing was rolled")
}
