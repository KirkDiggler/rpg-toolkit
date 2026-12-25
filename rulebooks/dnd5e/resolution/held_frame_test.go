// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"encoding/json"
	"errors"

	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/contributions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster/monsters"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// held_frame_test.go holds target-held effects through resolution's frames
// (rpg-project#520, R16–R18): what each member holds and who sees whom, in the
// information frame from the actor's sightings alone and in the strike's
// execution frames from authoritative state — and the row a candidate shows
// agreeing with what the swing does.

const heldCaster = "cleric"

// sheetConditions answers the conditions capability from the scene's sheets,
// as a host does, through the rulebook's own reader
// ([conditions.HeldAddresses]): each member with a sheet reports what it
// holds, at each condition's own address; a member with no sheet has nothing
// to observe.
// Hands are never observed. The sheets are read when asked, so a change to
// one is seen at the next sight refresh and not before.
type sheetConditions struct {
	sheets map[encounter.MemberID]*[]json.RawMessage
}

var _ encounter.Conditions = sheetConditions{}

func (c sheetConditions) Conditions(
	members []encounter.MemberID,
) (map[encounter.MemberID]*encounter.ConditionSet, error) {
	out := make(map[encounter.MemberID]*encounter.ConditionSet, len(members))
	for _, id := range members {
		blobs, ok := c.sheets[id]
		if !ok {
			out[id] = nil
			continue
		}
		addresses, err := conditions.HeldAddresses(string(id), *blobs)
		if err != nil {
			return nil, err
		}
		set := &encounter.ConditionSet{Conditions: []encounter.SeenCondition{}}
		for _, address := range addresses {
			set.Conditions = append(set.Conditions, encounter.SeenCondition{ConditionKey: encounter.ConditionKey{
				ConditionRef: address.ConditionRef, SourceID: address.SourceID,
			}})
		}
		out[id] = set
	}
	return out, nil
}

// failingSight is a Sight capability that cannot answer: the run then knows
// no line of sight, so every Sees fact the strike builds is unknown.
type failingSight struct{}

func (failingSight) Sight([]encounter.MemberID) (map[encounter.MemberID]int, error) {
	return nil, errors.New("sight is unavailable")
}

// heldScene is the rogue with goblin one at a chosen place and goblin two
// well away, both hostile. Goblin one's sheet holds whatever the test puts on
// it; goblin two holds only what a goblin is built with, none of it bearing on
// an attack against it. unobserved names members whose sightings observe no
// conditions at all.
type heldScene struct {
	goblinAt   spatial.Position
	sight      encounter.Sight
	goblin     *monster.Data
	other      *monster.Data
	unobserved map[encounter.MemberID]bool
}

func (s *FrameTestSuite) newHeldScene(goblinX float64, held ...json.RawMessage) *heldScene {
	goblin := monsters.NewGoblin(informGoblin1).ToData()
	goblin.Conditions = held
	return &heldScene{
		goblinAt: spatial.Position{X: goblinX, Y: 1},
		sight:    everyoneSeesTheWholeMap{},
		goblin:   goblin,
		other:    monsters.NewGoblin(informGoblin2).ToData(),
	}
}

func (h *heldScene) equipment() sheetConditions {
	sheets := map[encounter.MemberID]*[]json.RawMessage{
		informGoblin1: &h.goblin.Conditions,
		informGoblin2: &h.other.Conditions,
	}
	for id := range h.unobserved {
		delete(sheets, id)
	}
	return sheetConditions{sheets: sheets}
}

// encounter seats the scene; the sight pass at setup snapshots what the rogue
// sees, conditions included.
func (s *FrameTestSuite) heldEncounter(h *heldScene) *encounter.Encounter {
	enc, err := encounter.NewEncounter(&encounter.SetupInput{
		Field: encounter.FieldInput{
			Canvas:   hexCanvas(),
			Regions:  []encounter.RegionInput{rectRegion("cave", 0, 10, 5)},
			Factions: []encounter.FactionInput{{ID: informGoblins}},
			Dispositions: []encounter.DispositionInput{{
				Between: [2]encounter.FactionID{informGoblins, encounter.FactionParty}, Stance: encounter.StanceHostile,
			}},
		},
		Members: []encounter.MemberInput{
			{ID: informRogue, Kind: encounter.KindPlayer, Position: spatial.Position{X: 1, Y: 1}},
			{ID: informGoblin1, Kind: encounter.KindMonster, Position: h.goblinAt, Faction: informGoblins},
			{ID: informGoblin2, Kind: encounter.KindMonster, Position: spatial.Position{X: 7, Y: 3}, Faction: informGoblins},
		},
		Endings: []encounter.EndingInput{{Key: "done", Trigger: encounter.TriggerExternal{}}},
		Capabilities: encounter.Capabilities{
			Initiative:    orderAsGiven{},
			Driver:        passDriver{},
			Participation: everyoneParticipates{},
			Sight:         h.sight,
			Equipment:     noHandsAreObserved{},
			Conditions:    h.equipment(),
			Sheets:        standStillSheets{},
			Actors: encounter.Actors{
				Striker:   noAttacksExpected{},
				Mover:     encounter.RefusingMover{},
				Announcer: quietAnnouncer{},
			},
		},
	})
	s.Require().NoError(err)
	return enc
}

// heldRogue is the acting rogue's sheet, holding nothing that bears.
func (s *FrameTestSuite) heldRogue() *character.Data {
	informs := &InformAttackTestSuite{}
	informs.SetT(s.T())
	informs.ctx = s.ctx
	data, err := informs.rogue().ToData()
	s.Require().NoError(err)
	return data
}

// strikeHeld swings the rogue's attack at goblin one on the scene's world,
// from authoritative state. The world is seated under full sight and with no
// conditions observed — the strike reads what members hold from their sheets,
// never from testimony; the strike asks the scene's own sight live.
func (s *FrameTestSuite) strikeHeld(
	bus events.EventBus, h *heldScene, attack combatActions.Definition, d20 int,
) (*Output, error) {
	seated := *h
	seated.sight = everyoneSeesTheWholeMap{}
	seated.unobserved = map[encounter.MemberID]bool{informGoblin1: true, informGoblin2: true}
	world := s.heldEncounter(&seated).ToData()
	return resolveOn(s.ctx, &Input{Game: rulebookGame(),
		World: world,
		Participants: []Participant{
			{Character: s.heldRogue()}, {Monster: h.goblin}, {Monster: h.other},
		},
		Machine: NewStrike(&StrikeInput{
			AttackerID: informRogue, TargetID: informGoblin1, Definition: attack, Roller: facedRoller{d20: d20, other: 1},
		}),
		Capabilities: encounter.Capabilities{
			Initiative:    orderAsGiven{},
			Participation: everyoneParticipates{},
			Sight:         h.sight,
			Equipment:     noHandsAreObserved{},
			Conditions:    h.equipment(),
			Sheets:        noSheetsAsked{},
			Driver:        passDriver{},
			Roller:        facedRoller{d20: d20, other: 1},
			Actors:        Actors,
		},
	}, newSurface(bus))
}

var ()

func (s *FrameTestSuite) TestInformationFrameHeldFromSightingsOnly() {
	out, err := informationFrame(&informationFrameInput{
		Observed: &encounter.ObservedContextOutput{
			Observer: holdOutRogue,
			Members: []encounter.ObservedContextMember{
				{ID: holdOutScout, Conditions: &encounter.ConditionSet{Conditions: []encounter.SeenCondition{
					{ConditionKey: encounter.ConditionKey{ConditionRef: refs.Conditions.FaerieFire().String(), SourceID: heldCaster}},
				}}},
				{ID: holdOutChief},
				{ID: holdOutAlly, Conditions: &encounter.ConditionSet{}},
			},
		},
		Attack:           dagger().Attack,
		Target:           holdOutScout,
		ActorHeld:        []contributions.HeldCondition{{Ref: refs.Conditions.Prone().String()}},
		ActorClassLevels: contributions.KnownClassLevels(),
	})
	s.Require().NoError(err)
	frame := out.Frame

	scout, known := frame.HeldBy(holdOutScout)
	s.True(known, "a sighting that observed conditions lists its member")
	s.Equal([]contributions.HeldCondition{{Ref: refs.Conditions.FaerieFire().String(), SourceID: heldCaster}}, scout)

	_, known = frame.HeldBy(holdOutChief)
	s.False(known, "a sighting that observed no conditions is unknown, not empty")

	ally, known := frame.HeldBy(holdOutAlly)
	s.True(known, "seen holding nothing is known")
	s.Empty(ally)

	_, known = frame.HeldBy(holdOutLetter)
	s.False(known, "an unsighted member is unknown")

	actor, known := frame.HeldBy(holdOutRogue)
	s.True(known, "the actor's own holdings are known from its own sheet")
	s.Equal([]contributions.HeldCondition{{Ref: refs.Conditions.Prone().String()}}, actor)
}

func (s *FrameTestSuite) TestInformationFrameSeesOnlyObserverToSighted() {
	out, err := informationFrame(&informationFrameInput{
		Observed: &encounter.ObservedContextOutput{
			Observer: holdOutRogue,
			Members:  []encounter.ObservedContextMember{{ID: holdOutScout}, {ID: holdOutChief}},
			Pairs: []encounter.ObservedContextPair{
				{From: holdOutChief, To: holdOutRogue, DistanceCells: 3, Stance: encounter.StanceHostile},
				{From: holdOutChief, To: holdOutScout, DistanceCells: 2, Stance: encounter.StanceAllied},
				{From: holdOutRogue, To: holdOutChief, DistanceCells: 3, Stance: encounter.StanceHostile},
				{From: holdOutRogue, To: holdOutScout, DistanceCells: 1, Stance: encounter.StanceHostile},
				{From: holdOutScout, To: holdOutChief, DistanceCells: 2, Stance: encounter.StanceAllied},
				{From: holdOutScout, To: holdOutRogue, DistanceCells: 1, Stance: encounter.StanceHostile},
			},
		},
		Attack:           dagger().Attack,
		Target:           holdOutScout,
		ActorClassLevels: contributions.KnownClassLevels(),
	})
	s.Require().NoError(err)
	frame := out.Frame

	s.Equal(contributions.Known(true), frame.Pair(holdOutRogue, holdOutScout).Sees, "the observer sees what it sighted")
	s.Equal(contributions.Known(true), frame.Pair(holdOutRogue, holdOutChief).Sees)
	s.Equal(contributions.Unknown[bool](), frame.Pair(holdOutScout, holdOutRogue).Sees,
		"whether the scout sees the observer is not the observer's to know")
	s.Equal(contributions.Unknown[bool](), frame.Pair(holdOutScout, holdOutChief).Sees)
	s.Equal(contributions.Unknown[bool](), frame.Pair(holdOutChief, holdOutRogue).Sees)
}

// TestUnreadableStoredConditionFailsTheStrike: the execution frame lists what
// the loaded sheets hold, so it can be no more honest than the load. A target
// whose stored Faerie Fire does not load is refused before any step runs —
// the strike fails loudly, and the goblin is never framed as holding less
// than its record says.
func (s *FrameTestSuite) TestUnreadableStoredConditionFailsTheStrike() {
	unreadable := json.RawMessage(`{"ref":"` + refs.Conditions.FaerieFire().String() + `"}`)
	_, err := conditions.LoadJSON(unreadable)
	s.Require().Error(err, "the blob names a condition that does not load")
	scene := s.newHeldScene(2, unreadable)
	before := scene.goblin.HitPoints
	bus := events.NewEventBus()
	rolled := s.watchAttackFrames(bus)

	out, err := s.strikeHeld(bus, scene, dagger(), 18)

	s.Require().Error(err)
	s.Contains(err.Error(), informGoblin1)
	s.Nil(out)
	s.Empty(*rolled, "no frame was built from a sheet that could not be read")
	s.Equal(before, scene.goblin.HitPoints)
}
