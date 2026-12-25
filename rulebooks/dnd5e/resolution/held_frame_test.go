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

// informHeld asks the rogue's rows for an attack over the scene's observed
// context.
func (s *FrameTestSuite) informHeld(
	enc *encounter.Encounter, attack combatActions.Definition, targets ...string,
) *InformAttackOutput {
	observed, err := enc.ObservedContext(&encounter.ViewInput{Member: informRogue})
	s.Require().NoError(err)
	actor, err := character.Load(s.ctx, s.heldRogue())
	s.Require().NoError(err)
	out, err := InformAttack(&InformAttackInput{Game: rulebookGame(), Observed: observed, Actor: actor, Attack: attack.Attack, Targets: targets})
	s.Require().NoError(err)
	return out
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

func (s *FrameTestSuite) faerieFireJSON() json.RawMessage {
	fire, err := conditions.NewFaerieFireCondition(conditions.NewFaerieFireConditionInput{
		MemberID: informGoblin1, SourceID: heldCaster, SourceRef: refs.Spells.FaerieFire(),
	})
	s.Require().NoError(err)
	raw, err := fire.ToJSON()
	s.Require().NoError(err)
	return raw
}

func (s *FrameTestSuite) proneJSON(member string) json.RawMessage {
	raw, err := conditions.NewProneCondition(member).ToJSON()
	s.Require().NoError(err)
	return raw
}

func (s *FrameTestSuite) dodgingJSON(member string) json.RawMessage {
	raw, err := newDodging(member).ToJSON()
	s.Require().NoError(err)
	return raw
}

var (
	faerieFireRowID = "target:" + refs.Conditions.FaerieFire().String() + "@" + heldCaster
	proneRowID      = "target:" + refs.Conditions.Prone().String()
	dodgingRowID    = "target:" + refs.Conditions.Dodging().String() + "@" + informGoblin1
)

// rowNamed finds the row with the given ID, reporting whether it is there.
func rowNamed(effects []contributions.Effect, id string) (contributions.Effect, bool) {
	for _, effect := range effects {
		if effect.ID == id {
			return effect, true
		}
	}
	return contributions.Effect{}, false
}

// sourcedBy reports whether a folded advantage or disadvantage list carries
// the given condition.
func sourcedBy(sources []refSource, ref string) bool {
	for _, source := range sources {
		if source.ref == ref {
			return true
		}
	}
	return false
}

type refSource struct{ ref, id string }

func foldedSources(out *Output) (advantage, disadvantage []refSource) {
	outcome := out.Outcome.(StrikeOutcome)
	for _, source := range outcome.Folded.AdvantageSources {
		if source.SourceRef != nil {
			advantage = append(advantage, refSource{source.SourceRef.String(), source.SourceID})
		}
	}
	for _, source := range outcome.Folded.DisadvantageSources {
		if source.SourceRef != nil {
			disadvantage = append(disadvantage, refSource{source.SourceRef.String(), source.SourceID})
		}
	}
	return advantage, disadvantage
}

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

// newHeldSceneLike is a fresh copy of a scene with the same held effect, so
// the strike's sheets are not the ones the information pass read.
func (s *FrameTestSuite) newHeldSceneLike(h *heldScene, held json.RawMessage) *heldScene {
	fresh := s.newHeldScene(h.goblinAt.X, held)
	fresh.sight = h.sight
	return fresh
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

// TestStrikeWardsComeFromTheHeldRule: the strike's ward selection is the held
// rule's answer over the frame, not a second predicate over the sheet — a
// ward the frame does not show is not a ward the strike invents, and a frame
// that cannot say what the target holds fails the strike.
func (s *FrameTestSuite) TestStrikeWardsComeFromTheHeldRule() {
	target := actionHero()
	target.Conditions = []json.RawMessage{sanctuaryJSON(s.T(), heroID)}
	sheet, err := character.Load(s.ctx, target)
	s.Require().NoError(err)
	cast := &Participants{characters: map[string]*character.Character{heroID: sheet}, order: []string{heroID, wolfID}}
	ward := contributions.HeldCondition{Ref: refs.Conditions.Sanctuary().String(), SourceID: "cleric-1"}
	frame := func(actor string, held ...contributions.MemberHeld) contributions.Frame {
		return contributions.Frame{
			Actor:  actor,
			Target: contributions.Known(heroID),
			Action: attackActionFacts(validMeleeDefinition().Attack, false),
			Held:   held,
		}
	}

	wards, err := strikeWards(frame(wolfID, contributions.MemberHeld{Member: heroID, Conditions: []contributions.HeldCondition{ward}}), cast, heroID)
	s.Require().NoError(err)
	s.Equal([]string{"cleric-1"}, wardSources(wards), "the wolf must save against the cleric's ward")

	wards, err = strikeWards(frame(heroID, contributions.MemberHeld{Member: heroID, Conditions: []contributions.HeldCondition{ward}}), cast, heroID)
	s.Require().NoError(err)
	s.Empty(wards, "the holder's own ward does not stop its own attack")

	_, err = strikeWards(frame(wolfID, contributions.MemberHeld{Member: heroID, Conditions: []contributions.HeldCondition{}}), cast, heroID)
	s.True(errors.Is(err, contributions.ErrRuleCannotAnswer),
		"a frame that lists the holder without the ward it applies cannot answer for it: %v", err)

	_, err = strikeWards(frame(wolfID), cast, heroID)
	s.True(errors.Is(err, contributions.ErrRuleCannotAnswer), "unknown holdings fail the strike: %v", err)
}

func wardSources(wards []*conditions.SanctuaryCondition) []string {
	sources := make([]string, 0, len(wards))
	for _, ward := range wards {
		sources = append(sources, ward.SourceID)
	}
	return sources
}

// resolveHeroStrikeAs runs one strike between the hero and the wolf, with the
// cleric whose ward is on the hero's sheet present to answer its save DC.
func resolveHeroStrikeAs(
	s *FrameTestSuite, attackerID, targetID string, hero *character.Data, roller facedRoller,
) (*Output, error) {
	definition := validMeleeDefinition()
	return resolveOn(s.ctx, &Input{Game: rulebookGame(),
		World: actionWorld(s.T(), 2),
		Participants: []Participant{
			{Monster: monsters.NewWolf(wolfID).ToData()}, {Character: hero}, {Character: clericWarder()},
		},
		Machine: NewStrike(&StrikeInput{AttackerID: attackerID, TargetID: targetID, Definition: definition, Roller: roller}),
		Capabilities: encounter.Capabilities{
			Initiative:    orderAsGiven{},
			Participation: everyoneParticipates{},
			Sight:         everyoneSeesTheWholeMap{},
			Equipment:     noHandsAreObserved{},
			Conditions:    noHandsAreObserved{},
			Sheets:        noSheetsAsked{},
			Driver:        passDriver{},
			Roller:        roller,
			Actors:        Actors,
		},
	}, newSurface(events.NewEventBus()))
}
