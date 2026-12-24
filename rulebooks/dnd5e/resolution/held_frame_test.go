// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"encoding/json"
	"errors"

	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/contributions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster/monsters"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/races"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// held_frame_test.go holds target-held effects through resolution's frames
// (rpg-project#520, R16–R18): what each member holds and who sees whom, in the
// information frame from the actor's sightings alone and in the strike's
// execution frames from authoritative state. The rows a candidate shows are
// the preview's (inform_test.go), on the statuses path.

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
		set := &encounter.ConditionSet{Conditions: []encounter.ConditionKey{}}
		for _, address := range addresses {
			set.Conditions = append(set.Conditions, encounter.ConditionKey{
				ConditionRef: address.ConditionRef, SourceID: address.SourceID,
			})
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

// heldRogue is the acting rogue's sheet: a level-1 rogue carrying Sneak
// Attack, holding nothing that bears on the target's statuses.
func (s *FrameTestSuite) heldRogue() *character.Data {
	sneak, err := conditions.NewSneakAttackCondition(conditions.SneakAttackInput{MemberID: informRogue}).ToJSON()
	s.Require().NoError(err)
	return &character.Data{
		ID: informRogue, PlayerID: "player-rogue", Name: "Rook", Level: 1, ClassID: classes.Rogue, RaceID: races.Human,
		AbilityScores: shared.AbilityScores{
			abilities.STR: 10, abilities.DEX: 16, abilities.CON: 12,
			abilities.INT: 10, abilities.WIS: 12, abilities.CHA: 10,
		},
		HitPoints: 10, MaxHitPoints: 10, ProficiencyBonus: 2,
		Conditions: []json.RawMessage{sneak},
	}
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
	return resolveOn(s.ctx, &Input{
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

func (s *FrameTestSuite) TestInformationFrameHeldFromSightingsOnly() {
	out, err := informationFrame(&informationFrameInput{
		Observed: &encounter.ObservedContextOutput{
			Observer: holdOutRogue,
			Members: []encounter.ObservedContextMember{
				{ID: holdOutScout, Conditions: &encounter.ConditionSet{Conditions: []encounter.ConditionKey{
					{ConditionRef: refs.Conditions.FaerieFire().String(), SourceID: heldCaster},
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

// TestStrikeFrameCarriesHeldAndSight: the attack chain's frame lists what
// each participant holds and who sees whom, from authoritative state, and the
// damage frame is that frame with only Advantage settled.
func (s *FrameTestSuite) TestStrikeFrameCarriesHeldAndSight() {
	scene := s.newHeldScene(2, s.faerieFireJSON())
	bus := events.NewEventBus()
	rolled := s.watchAttackFrames(bus)
	spy := s.watchFrames(bus)

	_, err := s.strikeHeld(bus, scene, dagger(), 18)
	s.Require().NoError(err)

	s.Require().Len(*rolled, 1)
	s.Require().Len(spy.damaged, 1)
	before, after := (*rolled)[0], spy.damaged[0]
	held, known := before.HeldBy(informGoblin1)
	s.True(known)
	s.Contains(held, contributions.HeldCondition{Ref: refs.Conditions.FaerieFire().String(), SourceID: heldCaster})
	other, known := before.HeldBy(informGoblin2)
	s.True(known, "the sheet is the authority")
	s.NotContains(other, contributions.HeldCondition{Ref: refs.Conditions.FaerieFire().String(), SourceID: heldCaster})
	_, known = before.HeldBy(informRogue)
	s.True(known)
	s.Equal(contributions.Known(true), before.Pair(informRogue, informGoblin1).Sees)
	s.Equal(contributions.Known(true), before.Pair(informGoblin1, informRogue).Sees)

	s.Equal(contributions.Known(true), after.Action.Advantage, "faerie fire granted it")
	before.Action.Advantage = after.Action.Advantage
	s.Equal(before, after, "the damage frame only adds advantage")
}

// TestExecutionHeldIsEveryLoadedAddress: the strike's frame lists, for every
// participant with a sheet — the monsters included — exactly what the
// rulebook's stored-sheet reader says it holds ([conditions.HeldAddresses]:
// its stored conditions plus the free reactions every combatant carries), in
// the same order. A loaded handler asks its held rule about
// its own address, and a frame that lists a holder without that address is a
// frame the rule cannot answer from (R13), so a dropped condition or a lost
// source qualifier must not get past here.
func (s *FrameTestSuite) TestExecutionHeldIsEveryLoadedAddress() {
	scene := s.newHeldScene(2, s.faerieFireJSON(), s.proneJSON(informGoblin1))
	rogue := s.heldRogue()
	bus := events.NewEventBus()
	rolled := s.watchAttackFrames(bus)

	_, err := s.strikeHeld(bus, scene, dagger(), 18)
	s.Require().NoError(err)
	s.Require().NotEmpty(*rolled)
	frame := (*rolled)[0]

	for member, stored := range map[string][]json.RawMessage{
		informRogue: rogue.Conditions, informGoblin1: scene.goblin.Conditions, informGoblin2: scene.other.Conditions,
	} {
		addresses, err := conditions.HeldAddresses(member, stored)
		s.Require().NoError(err)
		want := []contributions.HeldCondition{}
		for _, address := range addresses {
			want = append(want, contributions.HeldCondition{Ref: address.ConditionRef, SourceID: address.SourceID})
		}
		held, known := frame.HeldBy(member)
		s.True(known, "%s has a sheet, so what it holds is known", member)
		s.Equal(want, held, "%s's execution held list is what its record says it holds", member)
	}
	goblin, _ := frame.HeldBy(informGoblin1)
	s.Contains(goblin, contributions.HeldCondition{Ref: refs.Conditions.FaerieFire().String(), SourceID: heldCaster},
		"the goblin's Faerie Fire keeps its caster as source")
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

// TestStrikeFailsWhenSightCannotBeAnswered is R13: the target holds Faerie
// Fire and the run cannot say whether the rogue sees it. The strike's sight
// rule reads that unknown off the execution frame and fails the strike before
// the attack chain folds, rather than counting the target as seen; and the
// Faerie Fire rule, asked over the same unknown, cannot answer either, so no
// path grants or withholds its advantage silently.
func (s *FrameTestSuite) TestStrikeFailsWhenSightCannotBeAnswered() {
	scene := s.newHeldScene(2, s.faerieFireJSON())
	scene.sight = failingSight{}
	before := scene.goblin.HitPoints
	bus := events.NewEventBus()
	rolled := s.watchAttackFrames(bus)

	out, err := s.strikeHeld(bus, scene, dagger(), 18)

	s.Require().Error(err)
	s.True(errors.Is(err, contributions.ErrRuleCannotAnswer), "%v", err)
	s.Contains(err.Error(), "sight", "the sight rule is the first to find it cannot answer")
	s.Nil(out, "nothing comes back to be saved")
	s.Equal(before, scene.goblin.HitPoints)
	s.Empty(*rolled, "the attack chain never folded")

	fire := contributions.HeldCondition{Ref: refs.Conditions.FaerieFire().String(), SourceID: heldCaster}
	_, err = conditions.ExecuteHeldEffect(&conditions.ExecuteHeldEffectInput{
		Holder: informGoblin1,
		Held:   fire,
		Frame: contributions.Frame{
			Actor:  informRogue,
			Target: contributions.Known(informGoblin1),
			Action: attackActionFacts(dagger().Attack, false),
			Pairs:  []contributions.PairFacts{{From: informRogue, To: informGoblin1, Sees: contributions.Unknown[bool]()}},
			Held:   []contributions.MemberHeld{{Member: informGoblin1, Conditions: []contributions.HeldCondition{fire}}},
		},
	})
	s.True(errors.Is(err, contributions.ErrRuleCannotAnswer), "Faerie Fire cannot answer an unknown sight either: %v", err)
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

// TestStrikeSanctuaryWardsComeFromTheHeldRule: through the whole strike, a
// warded target makes the attacker save first, and an attacker's own ward
// asks nothing of it.
func (s *FrameTestSuite) TestStrikeSanctuaryWardsComeFromTheHeldRule() {
	warded := actionHero()
	warded.Conditions = []json.RawMessage{sanctuaryJSON(s.T(), heroID)}
	out, err := resolveHeroStrikeAs(s, wolfID, heroID, warded, facedRoller{d20: 1, other: 1})
	s.Require().NoError(err)
	outcome := out.Outcome.(StrikeOutcome)
	s.Require().NotNil(outcome.Warded, "the failed ward save lost the attack")
	s.Equal("cleric-1", outcome.Warded.SourceID)

	attacker := actionHero()
	attacker.Conditions = []json.RawMessage{sanctuaryJSON(s.T(), heroID)}
	out, err = resolveHeroStrikeAs(s, heroID, wolfID, attacker, facedRoller{d20: 1, other: 1})
	s.Require().NoError(err)
	s.Nil(out.Outcome.(StrikeOutcome).Warded, "an attacker's own ward asks no save")
}

// Duplicate held addresses are now refused by complete interaction binding,
// before the ward's execution frame or saving throw can be reached. Preserve
// the refusal/no-output assertion at that earlier integrity boundary.
func (s *FrameTestSuite) TestDuplicateHeldAddressesAreRefusedBeforeWardSave() {
	prone, err := conditions.NewProneCondition(heroID).ToJSON()
	s.Require().NoError(err)
	warded := actionHero()
	warded.Conditions = []json.RawMessage{sanctuaryJSON(s.T(), heroID), prone, prone}

	out, err := resolveHeroStrikeAs(s, wolfID, heroID, warded, facedRoller{d20: 1, other: 1})

	s.Require().Error(err, "the frame the ward rule reads cannot be built: %+v", out)
	s.Contains(err.Error(), "duplicate condition address")
	s.Nil(out, "no ward outcome, no world to save")
}

// resolveHeroStrikeAs runs one strike between the hero and the wolf, with the
// cleric whose ward is on the hero's sheet present to answer its save DC.
func resolveHeroStrikeAs(
	s *FrameTestSuite, attackerID, targetID string, hero *character.Data, roller facedRoller,
) (*Output, error) {
	definition := validMeleeDefinition()
	return resolveOn(s.ctx, &Input{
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
