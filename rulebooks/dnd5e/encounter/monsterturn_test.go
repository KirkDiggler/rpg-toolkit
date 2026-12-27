// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter_test

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/internal/turntest"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/mind/perception"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
)

// MonsterTurnTestSuite covers the monster's turn (rpg-project#254): the
// composition side of Driver.Act(MonsterView), Striker, and
// driveMonsterTurns' build-view/act/execute loop.
type MonsterTurnTestSuite struct {
	suite.Suite
}

func TestMonsterTurnSuite(t *testing.T) {
	suite.Run(t, new(MonsterTurnTestSuite))
}

var testMeleeAction = core.Ref{Module: "dnd5e", Type: "monster_actions", ID: "melee"}

const billy = core.EntityID("billy")

// requireHolding reads one holding through the public View seam and fails
// immediately when the requested subject is absent. Returning a zero holding
// after a failed lookup would let a test continue against invented state.
func requireHolding(
	t *testing.T, enc *encounter.Encounter, observer, subject encounter.MemberID,
) perception.Holding {
	t.Helper()
	holdings, err := enc.View(&encounter.ViewInput{Member: observer})
	require.NoError(t, err)
	for _, holding := range holdings {
		if holding.Subject == subject {
			return holding
		}
	}
	require.Failf(t, "holding not found", "observer %q has no holding for %q", observer, subject)
	return perception.Holding{}
}

// requireKnownLocation decodes a holding's payload through the encounter's
// public location codec and asserts the complete known-state shape.
func requireKnownLocation(t *testing.T, payload []byte, want spatial.Position) {
	t.Helper()
	location, ok := encounter.DecodeSightTestimony(payload)
	require.True(t, ok, "payload must be valid encounter location testimony")
	require.Equal(t, encounter.LocationKnown, location.State)
	require.Equal(t, want, location.Position)
}

// arrivalOrder puts the active player before the driven goblin and the target
// player after it, so one public EndTurn reaches the monster's turn.
type arrivalOrder struct{}

func (arrivalOrder) RollInitiative(members []encounter.MemberID) ([]encounter.InitiativeRoll, error) {
	ordered := make([]encounter.MemberID, 0, len(members))
	for _, id := range []encounter.MemberID{alice, goblin, billy, carol, "ogre"} {
		for _, member := range members {
			if member == id {
				ordered = append(ordered, member)
				break
			}
		}
	}
	return encounter.PlacedInOrder(ordered), nil
}

// newDrivenArrivalEncounter loads a real encounter whose goblin holdings name
// stale cells. The persisted bubble lets the test enter the driven turn
// directly, while the replacement Sight capability controls the complete
// percept produced after arrival.
func newDrivenArrivalEncounter(
	t *testing.T,
	driver *scriptedDriver, sight encounter.Sight, remembered, billyCell spatial.Position, includeOgre bool,
	rememberedSubjects ...encounter.MemberID,
) *encounter.Encounter {
	t.Helper()
	members := []encounter.MemberInput{
		{ID: alice, Kind: encounter.KindPlayer, Position: spatial.Position{X: 1, Y: 1}},
		{ID: goblin, Kind: encounter.KindMonster, Position: spatial.Position{X: 2, Y: 1}},
		{ID: billy, Kind: encounter.KindPlayer, Position: spatial.Position{X: 7, Y: 7}},
		{ID: carol, Kind: encounter.KindPlayer, Position: spatial.Position{X: 8, Y: 8}},
	}
	sheets := sheetFacts{goblin: {SpeedFeet: 30}, alice: {}, bob: {}, billy: {}, carol: {}}
	if includeOgre {
		members = append(members, encounter.MemberInput{
			ID: "ogre", Kind: encounter.KindMonster, Position: spatial.Position{X: 2, Y: 2},
		})
		sheets["ogre"] = encounter.SheetFacts{SpeedFeet: 30}
	}

	base, err := encounter.NewEncounter(&encounter.SetupInput{
		Field: encounter.FieldInput{
			Canvas:  encounter.CanvasInput{Void: encounter.VoidIsOpaque(), Orientation: encounter.HexesArePointyTop()},
			Regions: []encounter.RegionInput{rectRegion(room1, 0, 0, 10, 10)},
		},
		Members: members,
		Endings: []encounter.EndingInput{{Key: "called", Trigger: encounter.TriggerExternal{}}},
		Capabilities: encounter.Capabilities{
			Sight:         everyoneSeesTheWholeMap{},
			Equipment:     encounter.UnobservedEquipment{},
			HeldStatuses:  encounter.UnobservedEquipment{},
			Sheets:        sheets,
			Participation: everyoneStanding{},
			Initiative:    arrivalOrder{},
			Driver:        passDriver{},
			Actors: encounter.Actors{
				Striker:   &scriptedStriker{kind: encounter.OutcomeMissed},
				Mover:     quietMover{},
				Announcer: quietAnnouncer{},
			},
		},
	})
	require.NoError(t, err)

	data := base.ToData()
	known, err := encounter.EncodeSightTestimony(encounter.SightTestimony{
		State: encounter.LocationKnown, Position: remembered,
	})
	require.NoError(t, err)
	if len(rememberedSubjects) == 0 {
		rememberedSubjects = []encounter.MemberID{billy}
	}
	for _, observer := range []encounter.MemberID{goblin, "ogre"} {
		holdings, present := data.Perception.Intel.Holdings[perception.Qualify("member", observer)]
		if !present {
			continue
		}
		for _, subject := range rememberedSubjects {
			// Ranged rather than indexed: the subject key is play/intel's own
			// type, which encounter no longer names (rpg-toolkit#1691), and
			// perception's charter is what makes the persisted map readable
			// here at all.
			var seeded bool
			for key, topics := range holdings {
				if string(key) != string(perception.Qualify("member", subject)) {
					continue
				}
				holding := topics[""]
				holding.Payload = known
				holding.CurrentVia = nil
				topics[""] = holding
				seeded = true
			}
			require.True(t, seeded, "fixture must start with a sight holding")
		}
	}

	loaded, err := encounter.LoadEncounter(&encounter.LoadEncounterInput{
		Data: data,
		Capabilities: encounter.Capabilities{
			Sight:         sight,
			Equipment:     encounter.UnobservedEquipment{},
			HeldStatuses:  encounter.UnobservedEquipment{},
			Sheets:        sheets,
			Participation: everyoneStanding{},
			Initiative:    arrivalOrder{},
			Driver:        driver,
			Actors: encounter.Actors{
				Striker:   &scriptedStriker{kind: encounter.OutcomeMissed},
				Mover:     quietMover{},
				Announcer: quietAnnouncer{},
			},
		},
	})
	require.NoError(t, err)
	return loaded
}

// drivenArrivalEncounter is the suite-facing convenience wrapper around the
// standalone fixture, which is also reused by the persistence suite.
func (s *MonsterTurnTestSuite) drivenArrivalEncounter(
	driver *scriptedDriver, sight encounter.Sight, remembered, billyCell spatial.Position, includeOgre bool,
	rememberedSubjects ...encounter.MemberID,
) *encounter.Encounter {
	return newDrivenArrivalEncounter(s.T(), driver, sight, remembered, billyCell, includeOgre, rememberedSubjects...)
}

// TestRememberedArrivalLeavesHeldKnownLocationAlone exercises the complete
// driven-arrival path: a monster follows its own held sight testimony to the
// remembered cell, the refresh sees nobody, and the testimony is left exactly
// as it was.
//
// THE MEMORY IS HONEST AND STALE (rpg-toolkit#1691). This used to assert the
// opposite — arriving on the cell rewrote the goblin's memory of whoever it
// remembered there to unknown. Adopting mind/perception deleted that: the
// module exposes no way to write one observer's testimony behind a pass, and
// an engine that edits a player's memory to patch staleness is the wrong
// engine. How to draw a memory the world has moved past is the client's call.
func (s *MonsterTurnTestSuite) TestRememberedArrivalLeavesHeldKnownLocationAlone() {
	arrival := cellAt(3, 1)
	driver := &scriptedDriver{intents: []encounter.TurnIntent{
		encounter.Move{Path: []spatial.Position{arrival}},
		encounter.Pass{},
	}}
	enc := s.drivenArrivalEncounter(driver, &sightList{fallback: 0}, arrival, cellAt(7, 7), false)

	before := requireHolding(s.T(), enc, goblin, billy)
	s.Require().False(before.CurrentOn(perception.Sight))
	requireKnownLocation(s.T(), before.Payload, arrival)

	_, err := enc.EndTurn(&encounter.EndTurnInput{Member: alice})
	s.Require().NoError(err)

	after := requireHolding(s.T(), enc, goblin, billy)
	s.Require().False(after.CurrentOn(perception.Sight))
	requireKnownLocation(s.T(), after.Payload, arrival)
}

// TestRecordDrivingAMonsterLeavesItsMemoryAlone reaches the driven-arrival
// path through Record: noticing the fallen active player transfers them out,
// that transfer drives the next monster, and the monster walks onto the cell
// it remembers somebody standing on. Its memory survives that walk intact,
// through the longest caller chain there is (rpg-toolkit#1691).
func (s *MonsterTurnTestSuite) TestRecordDrivingAMonsterLeavesItsMemoryAlone() {
	arrival := cellAt(3, 1)
	driver := &scriptedDriver{intents: []encounter.TurnIntent{
		encounter.Move{Path: []spatial.Position{arrival}},
		encounter.Pass{},
	}}
	sight := &sightList{fallback: 0}
	seeded := s.drivenArrivalEncounter(driver, sight, arrival, cellAt(7, 7), false)
	down := &downList{}

	enc, err := encounter.LoadEncounter(&encounter.LoadEncounterInput{
		Data: seeded.ToData(),
		Capabilities: encounter.Capabilities{
			Sight:         sight,
			Equipment:     encounter.UnobservedEquipment{},
			HeldStatuses:  encounter.UnobservedEquipment{},
			Sheets:        sheetFacts{goblin: {SpeedFeet: 30}, alice: {}, bob: {}, billy: {}, carol: {}},
			Participation: down,
			Initiative:    arrivalOrder{},
			Driver:        driver,
			Actors: encounter.Actors{
				Striker:   &scriptedStriker{kind: encounter.OutcomeMissed},
				Mover:     quietMover{},
				Announcer: quietAnnouncer{},
			},
		},
	})
	s.Require().NoError(err)
	down.down = []encounter.MemberID{alice}

	out, err := enc.RecordTrain(&encounter.RecordTrainInput{Units: []encounter.TrainUnit{{Outcome: &encounter.RecordInput{
		Kind: encounter.OutcomeStruck, Actor: billy, Targets: []encounter.MemberID{alice},
	}}}})
	s.Require().NoError(err)
	s.Require().NotNil(out.IntelDeltas[goblin], "RecordTrain must surface the nested drive")

	after := requireHolding(s.T(), enc, goblin, billy)
	s.Require().False(after.CurrentOn(perception.Sight))
	requireKnownLocation(s.T(), after.Payload, arrival)
}

// TestRememberedArrivalStoppingShortKeepsTheStaleTestimony keeps the stale
// testimony when the driven path ends somewhere other than the remembered
// cell, and the refresh still found nobody.
func (s *MonsterTurnTestSuite) TestRememberedArrivalStoppingShortKeepsTheStaleTestimony() {
	remembered := cellAt(3, 1)
	shortOfArrival := cellAt(3, 2)
	driver := &scriptedDriver{intents: []encounter.TurnIntent{
		encounter.Move{Path: []spatial.Position{shortOfArrival}},
		encounter.Pass{},
	}}
	enc := s.drivenArrivalEncounter(driver, &sightList{fallback: 0}, remembered, cellAt(7, 7), false)

	_, err := enc.EndTurn(&encounter.EndTurnInput{Member: alice})
	s.Require().NoError(err)

	holding := requireHolding(s.T(), enc, goblin, billy)
	s.Require().False(holding.CurrentOn(perception.Sight))
	requireKnownLocation(s.T(), holding.Payload, remembered)
}

// TestRememberedArrivalCompletePerceptWins ensures a subject in the refresh's
// complete lawful percept wins over stale held testimony at the same cell: the
// new sight report lands and the holding becomes current again.
func (s *MonsterTurnTestSuite) TestRememberedArrivalCompletePerceptWins() {
	arrival := cellAt(3, 1)
	billyCell := cellAt(7, 7)
	driver := &scriptedDriver{intents: []encounter.TurnIntent{
		encounter.Move{Path: []spatial.Position{arrival}},
		encounter.Pass{},
	}}
	enc := s.drivenArrivalEncounter(driver, everyoneSeesTheWholeMap{}, arrival, billyCell, false)

	_, err := enc.EndTurn(&encounter.EndTurnInput{Member: alice})
	s.Require().NoError(err)

	holding := requireHolding(s.T(), enc, goblin, billy)
	s.Require().True(holding.CurrentOn(perception.Sight))
	requireKnownLocation(s.T(), holding.Payload, billyCell)
}

// TestRememberedArrivalLeavesEveryObserversMemoryAlone puts two monsters on
// the same stale testimony and walks one of them onto the cell. Neither
// memory moves: not the bystander's, and not the mover's own.
func (s *MonsterTurnTestSuite) TestRememberedArrivalLeavesEveryObserversMemoryAlone() {
	arrival := cellAt(3, 1)
	driver := &scriptedDriver{intents: []encounter.TurnIntent{
		encounter.Move{Path: []spatial.Position{arrival}},
		encounter.Pass{},
	}}
	enc := s.drivenArrivalEncounter(driver, &sightList{fallback: 0}, arrival, cellAt(7, 7), true)

	_, err := enc.EndTurn(&encounter.EndTurnInput{Member: alice})
	s.Require().NoError(err)

	goblinHolding := requireHolding(s.T(), enc, goblin, billy)
	s.Require().False(goblinHolding.CurrentOn(perception.Sight))
	requireKnownLocation(s.T(), goblinHolding.Payload, arrival)
	ogreHolding := requireHolding(s.T(), enc, "ogre", billy)
	s.Require().False(ogreHolding.CurrentOn(perception.Sight))
	requireKnownLocation(s.T(), ogreHolding.Payload, arrival)
}

// TestRememberedArrivalLeavesEveryAbsentSubjectAlone makes both stale
// subjects share the arrival cell: walking onto it leaves both memories
// exactly where they were, not just the first one.
func (s *MonsterTurnTestSuite) TestRememberedArrivalLeavesEveryAbsentSubjectAlone() {
	arrival := cellAt(3, 1)
	driver := &scriptedDriver{intents: []encounter.TurnIntent{
		encounter.Move{Path: []spatial.Position{arrival}},
		encounter.Pass{},
	}}
	enc := s.drivenArrivalEncounter(driver, &sightList{fallback: 0}, arrival, cellAt(7, 7), false, billy, carol)

	for _, subject := range []encounter.MemberID{billy, carol} {
		before := requireHolding(s.T(), enc, goblin, subject)
		s.Require().False(before.CurrentOn(perception.Sight))
		requireKnownLocation(s.T(), before.Payload, arrival)
	}

	_, err := enc.EndTurn(&encounter.EndTurnInput{Member: alice})
	s.Require().NoError(err)

	for _, subject := range []encounter.MemberID{billy, carol} {
		after := requireHolding(s.T(), enc, goblin, subject)
		s.Require().False(after.CurrentOn(perception.Sight))
		requireKnownLocation(s.T(), after.Payload, arrival)
	}
}

// scriptedDriver returns intents from a fixed queue, one per Act call, and
// records every View it was handed so a test can assert on what this
// composition told it. Once the queue is exhausted it returns Pass,
// matching PassDriver's own contract for a well-behaved driver with nothing
// left to say.
type scriptedDriver struct {
	intents []encounter.TurnIntent
	errs    []error
	calls   []encounter.MonsterView
}

func (d *scriptedDriver) Act(view encounter.MonsterView) (encounter.Decision, error) {
	d.calls = append(d.calls, view)
	i := len(d.calls) - 1
	if i < len(d.errs) && d.errs[i] != nil {
		return encounter.Decision{}, d.errs[i]
	}
	if i < len(d.intents) {
		return encounter.Decision{Intent: d.intents[i]}, nil
	}
	return encounter.Decision{Intent: encounter.Pass{}}, nil
}

// stagedSight keeps the first sight refresh broad enough to form the fight,
// then removes sight so the next view must rely on the held testimony from
// that first refresh.
type stagedSight struct {
	refreshes int
}

func (s *stagedSight) Sight(members []encounter.MemberID) (map[encounter.MemberID]int, error) {
	s.refreshes++
	reach := unlimitedSight
	if s.refreshes > 1 {
		reach = 0
	}
	return sameForEveryone(members, reach), nil
}

// scriptedStriker records every Strike call and, unless told to fail,
// records a fixed outcome via [encounter.Encounter.RecordTrain] itself — the same
// obligation a real Striker implementation carries.
type scriptedStriker struct {
	kind encounter.OutcomeKind
	fail error

	calls []struct {
		Attacker, Target encounter.MemberID
		Action           core.Ref
	}
}

type pausingStriker struct {
	calls int
	pause bool
}

func (s *pausingStriker) Strike(_ context.Context, enc *encounter.Encounter, attacker, target encounter.MemberID, action core.Ref) error {
	s.calls++
	if s.pause {
		s.pause = false
		return encounter.ErrStrikePaused
	}
	_, err := recordOne(enc, &encounter.RecordInput{Kind: encounter.OutcomeMissed, Actor: attacker, Targets: []encounter.MemberID{target}, Attack: &encounter.AttackIdentity{Ref: action.String(), Name: "Test Strike", DamageType: "bludgeoning"}})
	return err
}

func (s *scriptedStriker) Strike(
	_ context.Context, enc *encounter.Encounter, attacker, target encounter.MemberID, action core.Ref,
) error {
	s.calls = append(s.calls, struct {
		Attacker, Target encounter.MemberID
		Action           core.Ref
	}{attacker, target, action})

	if s.fail != nil {
		return s.fail
	}

	_, err := recordOne(enc, &encounter.RecordInput{
		Kind:    s.kind,
		Actor:   attacker,
		Targets: []encounter.MemberID{target},
		Attack:  &encounter.AttackIdentity{Ref: action.String(), Name: "Test Strike", DamageType: "bludgeoning"},
	})
	return err
}

// recordingMover records every announced step AND where the mover actually
// stood when it was announced.
//
// That second field is the whole point. Any mover can record a from and a to,
// because those are handed to it — echoing them back proves nothing. Reading
// the canvas at announce time is the independent witness: it says where the
// composition had actually put the mover at the instant it asked, which is
// what announce-before-step is a claim about.
type recordingMover struct {
	fail  error
	calls []announcedStep
}

type announcedStep struct {
	Mover    encounter.MemberID
	From, To spatial.Position

	// Cause and Kind are what the step says about WHY it is happening: the
	// effect that moved this creature, and how the body moved. Both zero for
	// a step somebody chose.
	Cause core.Ref
	Kind  encounter.MoveKind

	// StoodAt is where the encounter itself had this member when the
	// announcement arrived, read back rather than echoed.
	StoodAt spatial.Position
	Placed  bool
}

func (r *recordingMover) Move(_ context.Context, enc *encounter.Encounter, step encounter.MoveStep) error {
	call := announcedOf(step)

	members, err := enc.Members()
	if err != nil {
		return err
	}
	for _, m := range members {
		if m.ID == step.Mover {
			call.StoodAt, call.Placed = m.Position, true
		}
	}
	r.calls = append(r.calls, call)

	return r.fail
}

// announcedOf is the announced step, as this file records one. It copies every
// field rather than the three it used to, so a scene about WHY a creature is
// moving can assert on the same record a scene about where it went does.
func announcedOf(step encounter.MoveStep) announcedStep {
	return announcedStep{
		Mover: step.Mover, From: step.From, To: step.To,
		Cause: step.Cause, Kind: step.Kind,
	}
}

// adjacentSkeletonSheets is the monster's sheet in the skeleton scenes: one
// melee action at 5 feet reach, a 30-foot walking speed, the closest target.
var adjacentSkeletonSheets = sheetFacts{goblin: {SpeedFeet: 30, Actions: []encounter.ActionView{
	{Ref: testMeleeAction, Name: "Shortsword", RangeFeet: 5, Kind: "melee"},
}, Targeting: "closest"}, alice: {}, bob: {}, billy: {}, carol: {}}

// threeMemberSheets is the goblin's sheet in the three-member scene.
var threeMemberSheets = sheetFacts{goblin: {SpeedFeet: 30}, alice: {}, bob: {}, billy: {}, carol: {}}

// adjacentSkeletonEncounter builds a one-room fight: alice and a monster
// standing next to each other (co-located rooms form the bubble at first
// light — see twoMemberEncounter's own doc, one file over), the monster
// carrying one melee action at 5 feet reach and a 30-foot walking speed.
func (s *MonsterTurnTestSuite) adjacentSkeletonEncounter(driver encounter.Driver, striker encounter.Striker) *encounter.Encounter {
	enc, err := encounter.NewEncounter(&encounter.SetupInput{
		Field: encounter.FieldInput{
			Canvas:  encounter.CanvasInput{Void: encounter.VoidIsOpaque(), Orientation: encounter.HexesArePointyTop()},
			Regions: []encounter.RegionInput{rectRegion(room1, 0, 0, 10, 10)},
		},
		Members: []encounter.MemberInput{
			{ID: alice, Kind: encounter.KindPlayer, Position: spatial.Position{X: 2, Y: 2}},
			{
				ID: goblin, Kind: encounter.KindMonster, Position: spatial.Position{X: 3, Y: 2},
			},
		},
		Endings: []encounter.EndingInput{{Key: "called", Trigger: encounter.TriggerExternal{}}},
		Capabilities: turntest.Wrap(encounter.Capabilities{
			Sight:         everyoneSeesTheWholeMap{},
			Equipment:     encounter.UnobservedEquipment{},
			HeldStatuses:  encounter.UnobservedEquipment{},
			Sheets:        adjacentSkeletonSheets,
			Participation: everyoneStanding{},
			Initiative:    orderAsGiven{},
			Driver:        driver,
			Actors: encounter.Actors{
				Striker:   striker,
				Mover:     quietMover{},
				Announcer: quietAnnouncer{},
			},
		}),
	})
	s.Require().NoError(err)
	return enc
}

// farSkeletonEncounter is the same fight with the monster placed OUT of the
// melee action's 5-foot reach (one cell) but still within its own sight (an
// unlimited-sight fixture, so contact still forms the bubble at first light)
// and within its own movement budget — near enough to close the distance in
// one Move, far enough that an immediate Attack is [encounter.ErrBadIntent].
func (s *MonsterTurnTestSuite) farSkeletonEncounter(
	driver encounter.Driver, striker encounter.Striker,
) *encounter.Encounter {
	return s.farSkeletonFight(driver, striker, quietMover{})
}

// farSkeletonEncounterWithMover is the same fight WATCHED: the Mover is
// supplied by the caller instead of quietly defaulted, so a test can see what
// the composition announces. Its driver never attacks, so the Striker is the
// one that refuses being called.
func (s *MonsterTurnTestSuite) farSkeletonEncounterWithMover(
	driver encounter.Driver, mover encounter.Mover,
) *encounter.Encounter {
	return s.farSkeletonFight(driver, passStriker{}, mover)
}

func (s *MonsterTurnTestSuite) farSkeletonFight(
	driver encounter.Driver, striker encounter.Striker, mover encounter.Mover,
) *encounter.Encounter {
	enc, err := encounter.NewEncounter(&encounter.SetupInput{
		Field: encounter.FieldInput{
			Canvas:  encounter.CanvasInput{Void: encounter.VoidIsOpaque(), Orientation: encounter.HexesArePointyTop()},
			Regions: []encounter.RegionInput{rectRegion(room1, 0, 0, 10, 10)},
		},
		Members: []encounter.MemberInput{
			{ID: alice, Kind: encounter.KindPlayer, Position: spatial.Position{X: 2, Y: 2}},
			{
				ID: goblin, Kind: encounter.KindMonster, Position: spatial.Position{X: 6, Y: 2},
			},
		},
		Endings: []encounter.EndingInput{{Key: "called", Trigger: encounter.TriggerExternal{}}},
		Capabilities: encounter.Capabilities{
			Sight:        everyoneSeesTheWholeMap{},
			Equipment:    encounter.UnobservedEquipment{},
			HeldStatuses: encounter.UnobservedEquipment{},
			Sheets: sheetFacts{goblin: {SpeedFeet: 30, Actions: []encounter.ActionView{
				{Ref: testMeleeAction, Name: "Shortsword", RangeFeet: 5, Kind: "melee"},
			}, Targeting: "closest"}, alice: {}, bob: {}, billy: {}, carol: {}},
			Participation: everyoneStanding{},
			Initiative:    orderAsGiven{},
			Driver:        driver,
			Actors: encounter.Actors{
				Striker:   striker,
				Mover:     mover,
				Announcer: quietAnnouncer{},
			},
		},
	})
	s.Require().NoError(err)
	return enc
}

// clockBeats returns every "tag":"clock" beat's decoded payload, in story
// order.
func (s *MonsterTurnTestSuite) clockBeats(enc *encounter.Encounter, audience core.EntityID) []map[string]interface{} {
	story, err := enc.Story(&encounter.StoryInput{Audience: audience})
	s.Require().NoError(err)
	var out []map[string]interface{}
	for _, entry := range story {
		switch entry.Tags["tag"] {
		case "clock", "outcome", "movement":
		default:
			continue
		}
		var p map[string]interface{}
		s.Require().NoError(json.Unmarshal(entry.Payload, &p))
		out = append(out, p)
	}
	return out
}

// TestMonsterViewCarriesStaticFactsAndSeen pins the shape a Driver is
// actually handed: its own static facts verbatim (Self, Position, Actions,
// Targeting), a Seen entry for alice with Distance and InReach computed
// against the monster's OWN action, and a Budget of one attack plus its own
// SpeedFeet.
func (s *MonsterTurnTestSuite) TestMonsterViewCarriesStaticFactsAndSeen() {
	driver := &scriptedDriver{}
	enc := s.adjacentSkeletonEncounter(driver, &scriptedStriker{kind: encounter.OutcomeMissed})

	_, err := enc.EndTurn(&encounter.EndTurnInput{Member: alice})
	s.Require().NoError(err)

	s.Require().Len(driver.calls, 1, "one Pass ends the goblin's turn in a single Act call")
	view := driver.calls[0]

	s.Equal(goblin, view.Self)
	s.Equal(cellAt(3, 2), view.Position)
	s.Equal("closest", view.Targeting)
	s.Require().Len(view.Actions, 1)
	s.Equal(testMeleeAction, view.Actions[0].Ref)
	s.Equal(5, view.Actions[0].RangeFeet)
	s.Equal(1, view.Budget.AttacksLeft)
	s.Equal(30, view.Budget.MovementFeet)

	s.Require().Len(view.Seen, 1)
	seen := view.Seen[0]
	s.Equal(alice, seen.ID)
	s.Equal(encounter.KindPlayer, seen.Kind)
	s.True(seen.Standing)
	s.Equal(cellAt(2, 2), seen.Position)
	s.InDelta(1.0, seen.DistanceCells, 0.001, "adjacent cells are 1 cell apart")
	s.True(seen.InReach[testMeleeAction], "1 cell is within a 5-foot (1-cell) reach")
	s.Empty(view.Remembered, "current known sight belongs only in Seen")
}

// TestMonsterViewProjectsHeldKnownSightIntoRemembered pins the lawful ghost:
// once the sight channel fades, the driver's view retains only the last-known
// location, with an exact-cell path that ends on that remembered cell.
func (s *MonsterTurnTestSuite) TestMonsterViewProjectsHeldKnownSightIntoRemembered() {
	driver := &scriptedDriver{}
	sight := &stagedSight{}
	enc, err := encounter.NewEncounter(&encounter.SetupInput{
		Field: encounter.FieldInput{
			Canvas:  encounter.CanvasInput{Void: encounter.VoidIsOpaque(), Orientation: encounter.HexesArePointyTop()},
			Regions: []encounter.RegionInput{rectRegion(room1, 0, 0, 10, 10)},
		},
		Members: []encounter.MemberInput{
			{ID: alice, Kind: encounter.KindPlayer, Position: spatial.Position{X: 2, Y: 2}},
			{ID: goblin, Kind: encounter.KindMonster, Position: spatial.Position{X: 3, Y: 2}},
		},
		Endings: []encounter.EndingInput{{Key: "called", Trigger: encounter.TriggerExternal{}}},
		Capabilities: encounter.Capabilities{
			Sight:         sight,
			Equipment:     encounter.UnobservedEquipment{},
			HeldStatuses:  encounter.UnobservedEquipment{},
			Sheets:        sheetFacts{goblin: {SpeedFeet: 30, Actions: []encounter.ActionView{{Ref: testMeleeAction, Name: "Shortsword", RangeFeet: 5, Kind: "melee"}}}, alice: {}, bob: {}, billy: {}, carol: {}},
			Participation: everyoneStanding{},
			Initiative:    orderAsGiven{},
			Driver:        driver,
			Actors: encounter.Actors{
				Striker:   &scriptedStriker{kind: encounter.OutcomeMissed},
				Mover:     quietMover{},
				Announcer: quietAnnouncer{},
			},
		},
	})
	s.Require().NoError(err)

	// Joining after first light forces a refresh that fades the goblin's
	// sighting of alice while the existing bubble remains active.
	_, err = enc.Join(&encounter.JoinInput{Member: bob, Kind: encounter.KindPlayer, Cell: cellAt(8, 8)})
	s.Require().NoError(err)

	_, err = enc.EndTurn(&encounter.EndTurnInput{Member: alice})
	s.Require().NoError(err)
	s.Require().Len(driver.calls, 1)
	view := driver.calls[0]

	s.Empty(view.Seen, "held known sight is not currently seen")
	s.Require().Len(view.Remembered, 1)
	s.Equal(encounter.RememberedMember{
		ID:            alice,
		Kind:          encounter.KindPlayer,
		Opposed:       true,
		Position:      cellAt(2, 2),
		DistanceCells: enc.Distance(cellAt(3, 2), cellAt(2, 2)),
		Path:          []spatial.Position{cellAt(2, 2)},
		// One cell away is already in reach (rpg-project#671): the walk onto
		// the memory is a tail the reach leaves untaken.
		ReachTail: 1,
	}, view.Remembered[0])
}

// loadEncounterData loads a real persisted encounter with the supplied
// turn-driver seam, preserving its active bubble and intel exactly.
//
// The sheets are the ones the persisted encounter was set up with: the blob
// carries none, so the load is handed them again, as a host would.
func (s *MonsterTurnTestSuite) loadEncounterData(
	data encounter.EncounterData, sheets encounter.Sheets, driver *scriptedDriver,
) *encounter.Encounter {
	loaded, err := encounter.LoadEncounter(&encounter.LoadEncounterInput{
		Data: data,
		Capabilities: encounter.Capabilities{
			Sight:         everyoneSeesTheWholeMap{},
			Equipment:     encounter.UnobservedEquipment{},
			HeldStatuses:  encounter.UnobservedEquipment{},
			Sheets:        sheets,
			Participation: everyoneStanding{},
			Initiative:    orderAsGiven{},
			Driver:        driver,
			Actors: encounter.Actors{
				Striker:   &scriptedStriker{kind: encounter.OutcomeMissed},
				Mover:     quietMover{},
				Announcer: quietAnnouncer{},
			},
		},
	})
	s.Require().NoError(err)
	return loaded
}

// loadHeldMonsterEncounter starts from a real persisted encounter, replaces
// the goblin's own testimony, and loads it without a sight refresh. This keeps
// the fixture's live geometry and intel state separate, as a real stale
// holding does, while exercising the public load and turn seams.
func (s *MonsterTurnTestSuite) loadHeldMonsterEncounter(
	data encounter.EncounterData, payload []byte, subject encounter.MemberID,
	driver *scriptedDriver,
) *encounter.Encounter {
	editGoblinHolding(s.T(), data, subject, payload)

	return s.loadEncounterData(data, threeMemberSheets, driver)
}

// editGoblinHolding rewrites the goblin's persisted holding on one subject to
// a stale known sighting: this payload, sustained by nothing.
//
// Ranged rather than indexed: the subject key is play/intel's own type, which
// encounter no longer names (rpg-toolkit#1691), and perception's charter —
// Data.Intel is intel.Data verbatim — is what makes the persisted map
// readable here at all.
func editGoblinHolding(
	t *testing.T, data encounter.EncounterData, subject encounter.MemberID, payload []byte,
) {
	t.Helper()
	holdings := data.Perception.Intel.Holdings[perception.Qualify("member", goblin)]
	for key, topics := range holdings {
		if string(key) != string(perception.Qualify("member", subject)) {
			continue
		}
		holding := topics[""]
		holding.Payload = payload
		holding.CurrentVia = nil
		topics[""] = holding
		return
	}
	require.Failf(t, "holding not found", "the goblin holds nothing on %q", subject)
}

// threeMemberSkeletonEncounter builds a real three-member bubble so the
// remembered projection can prove deterministic ordering for multiple held
// subjects.
func (s *MonsterTurnTestSuite) threeMemberSkeletonEncounter() *encounter.Encounter {
	enc, err := encounter.NewEncounter(&encounter.SetupInput{
		Field: encounter.FieldInput{
			Canvas:  encounter.CanvasInput{Void: encounter.VoidIsOpaque(), Orientation: encounter.HexesArePointyTop()},
			Regions: []encounter.RegionInput{rectRegion(room1, 0, 0, 10, 10)},
		},
		Members: []encounter.MemberInput{
			{ID: alice, Kind: encounter.KindPlayer, Position: spatial.Position{X: 2, Y: 2}},
			{ID: bob, Kind: encounter.KindPlayer, Position: spatial.Position{X: 4, Y: 2}},
			{ID: goblin, Kind: encounter.KindMonster, Position: spatial.Position{X: 3, Y: 2}},
		},
		Endings: []encounter.EndingInput{{Key: "called", Trigger: encounter.TriggerExternal{}}},
		Capabilities: encounter.Capabilities{
			Sight:         everyoneSeesTheWholeMap{},
			Equipment:     encounter.UnobservedEquipment{},
			HeldStatuses:  encounter.UnobservedEquipment{},
			Sheets:        threeMemberSheets,
			Participation: everyoneStanding{},
			Initiative:    orderAsGiven{},
			Driver:        passDriver{},
			Actors: encounter.Actors{
				Striker:   &scriptedStriker{kind: encounter.OutcomeMissed},
				Mover:     quietMover{},
				Announcer: quietAnnouncer{},
			},
		},
	})
	s.Require().NoError(err)
	return enc
}

// TestMonsterViewHeldUnknownProjectsIntoNeitherCollection catches the
// production break that treats an unknown location as (0,0), leaking an
// invented target into Remembered or Seen.
func (s *MonsterTurnTestSuite) TestMonsterViewHeldUnknownProjectsIntoNeitherCollection() {
	driver := &scriptedDriver{}
	base := s.adjacentSkeletonEncounter(passDriver{}, &scriptedStriker{kind: encounter.OutcomeMissed})
	data := base.ToData()
	unknown, err := encounter.EncodeSightTestimony(encounter.SightTestimony{State: encounter.LocationUnknown})
	s.Require().NoError(err)
	enc := s.loadHeldMonsterEncounter(data, unknown, alice, driver)

	_, err = enc.EndTurn(&encounter.EndTurnInput{Member: alice})
	s.Require().NoError(err)
	s.Require().Len(driver.calls, 1)
	s.Empty(driver.calls[0].Seen)
	s.Empty(driver.calls[0].Remembered)
}

// TestMonsterViewHeldKnownUsesStalePosition catches the production break that
// reads the subject's concealed live cell instead of the observer's held
// location testimony.
func (s *MonsterTurnTestSuite) TestMonsterViewHeldKnownUsesStalePosition() {
	driver := &scriptedDriver{}
	base := s.adjacentSkeletonEncounter(passDriver{}, &scriptedStriker{kind: encounter.OutcomeMissed})
	data := base.ToData()
	oldCell := cellAt(2, 2)
	for i := range data.Members {
		if data.Members[i].ID == alice {
			data.Members[i].Cell = &encounter.PositionData{X: cellAt(7, 7).X, Y: cellAt(7, 7).Y}
		}
	}
	payload, err := encounter.EncodeSightTestimony(encounter.SightTestimony{State: encounter.LocationKnown, Position: oldCell})
	s.Require().NoError(err)
	enc := s.loadHeldMonsterEncounter(data, payload, alice, driver)

	_, err = enc.EndTurn(&encounter.EndTurnInput{Member: alice})
	s.Require().NoError(err)
	s.Require().Len(driver.calls, 1)
	s.Require().Len(driver.calls[0].Remembered, 1)
	s.Equal(oldCell, driver.calls[0].Remembered[0].Position)
	s.NotEqual(oldCell, driver.calls[0].Position, "the subject's live position is concealed and differs")
	s.Empty(driver.calls[0].Seen)
}

// TestMonsterViewRememberedSortsIDsIndependently catches the production break
// that ranges intel's map directly, making a driver's remembered target order
// depend on map iteration.
func (s *MonsterTurnTestSuite) TestMonsterViewRememberedSortsIDsIndependently() {
	driver := &scriptedDriver{}
	base := s.threeMemberSkeletonEncounter()
	data := base.ToData()
	payloadAlice, err := encounter.EncodeSightTestimony(encounter.SightTestimony{State: encounter.LocationKnown, Position: cellAt(2, 2)})
	s.Require().NoError(err)
	payloadBob, err := encounter.EncodeSightTestimony(encounter.SightTestimony{State: encounter.LocationKnown, Position: cellAt(4, 2)})
	s.Require().NoError(err)
	// Mutate in reverse ID order to ensure output ordering is a projection law,
	// not an accident of fixture or insertion order.
	editGoblinHolding(s.T(), data, bob, payloadBob)
	editGoblinHolding(s.T(), data, alice, payloadAlice)
	enc := s.loadEncounterData(data, threeMemberSheets, driver)

	_, err = enc.EndTurn(&encounter.EndTurnInput{Member: alice})
	s.Require().NoError(err)
	_, err = enc.EndTurn(&encounter.EndTurnInput{Member: bob})
	s.Require().NoError(err)
	s.Require().Len(driver.calls, 1)
	view := driver.calls[0]
	s.Require().Len(view.Remembered, 2)
	s.Equal(alice, view.Remembered[0].ID)
	s.Equal(bob, view.Remembered[1].ID)
}

// TestMonsterViewRememberedSupportsOriginCell catches the production break
// that treats the legal (0,0) cell as absent or silently substitutes a zero
// value for malformed testimony.
func (s *MonsterTurnTestSuite) TestMonsterViewRememberedSupportsOriginCell() {
	driver := &scriptedDriver{}
	base := s.adjacentSkeletonEncounter(passDriver{}, &scriptedStriker{kind: encounter.OutcomeMissed})
	data := base.ToData()
	for i := range data.Members {
		if data.Members[i].ID == goblin {
			start := cellAt(1, 0)
			data.Members[i].Cell = &encounter.PositionData{X: start.X, Y: start.Y}
		}
	}
	origin := spatial.Position{}
	payload, err := encounter.EncodeSightTestimony(encounter.SightTestimony{State: encounter.LocationKnown, Position: origin})
	s.Require().NoError(err)
	enc := s.loadHeldMonsterEncounter(data, payload, alice, driver)

	_, err = enc.EndTurn(&encounter.EndTurnInput{Member: alice})
	s.Require().NoError(err)
	s.Require().Len(driver.calls, 1)
	s.Require().Len(driver.calls[0].Remembered, 1)
	s.Equal(origin, driver.calls[0].Remembered[0].Position)
	s.Equal([]spatial.Position{origin}, driver.calls[0].Remembered[0].Path)
}

// TestMonsterViewRememberedUnreachableHasEmptyPath catches the production
// break that fabricates a route to an off-floor remembered cell or drops the
// memory entirely when exact-cell BFS cannot reach it.
func (s *MonsterTurnTestSuite) TestMonsterViewRememberedUnreachableHasEmptyPath() {
	driver := &scriptedDriver{}
	base := s.adjacentSkeletonEncounter(passDriver{}, &scriptedStriker{kind: encounter.OutcomeMissed})
	data := base.ToData()
	farOutside := spatial.Position{X: 100, Y: 100}
	payload, err := encounter.EncodeSightTestimony(encounter.SightTestimony{State: encounter.LocationKnown, Position: farOutside})
	s.Require().NoError(err)
	enc := s.loadHeldMonsterEncounter(data, payload, alice, driver)

	_, err = enc.EndTurn(&encounter.EndTurnInput{Member: alice})
	s.Require().NoError(err)
	s.Require().Len(driver.calls, 1)
	s.Require().Len(driver.calls[0].Remembered, 1)
	s.Equal(farOutside, driver.calls[0].Remembered[0].Position)
	s.Empty(driver.calls[0].Remembered[0].Path)
}

// TestAttackExecutesAndConsumesTheBudget: an in-reach Attack calls the
// Striker exactly once, the story carries the recorded outcome, and the
// NEXT Act call (before the goblin's own Pass) sees AttacksLeft at zero —
// the same budget object every call in this turn shares.
func (s *MonsterTurnTestSuite) TestAttackExecutesAndConsumesTheBudget() {
	driver := &scriptedDriver{intents: []encounter.TurnIntent{
		encounter.Attack{Target: alice, Action: testMeleeAction},
	}}
	striker := &scriptedStriker{kind: encounter.OutcomeMissed}
	enc := s.adjacentSkeletonEncounter(driver, striker)

	et, err := enc.EndTurn(&encounter.EndTurnInput{Member: alice})
	s.Require().NoError(err)
	s.Equal(alice, et.Next, "the goblin's whole turn — attack, then pass — still hands play back to alice")

	s.Require().Len(striker.calls, 1)
	s.Equal(goblin, striker.calls[0].Attacker)
	s.Equal(alice, striker.calls[0].Target)
	s.Equal(testMeleeAction, striker.calls[0].Action)

	s.Require().Len(driver.calls, 2, "attack, then a second Act call that passes")
	s.Equal(1, driver.calls[0].Budget.AttacksLeft, "the attack had not executed yet when this view was built")
	s.Equal(0, driver.calls[1].Budget.AttacksLeft, "the executed attack is reflected in the next view")

	beats := s.clockBeats(enc, alice)
	var sawMissed bool
	for _, b := range beats {
		if b["beat"] == "missed" && b["actor"] == string(goblin) {
			sawMissed = true
		}
	}
	s.True(sawMissed, "the striker's recorded outcome is in the story: %+v", beats)
}

// TestPausedStrikeSurvivesReloadAndDoesNotStrikeTwice proves that a pause raised
// by the monster's attack is a resumable turn boundary: the original attack is
// not replayed after reload, and the turn advances to the next actor.
func (s *MonsterTurnTestSuite) TestPausedStrikeSurvivesReloadAndDoesNotStrikeTwice() {
	driver := &scriptedDriver{intents: []encounter.TurnIntent{
		encounter.Attack{Target: alice, Action: testMeleeAction},
	}}
	striker := &pausingStriker{pause: true}
	enc := s.adjacentSkeletonEncounter(driver, striker)

	_, err := enc.EndTurn(&encounter.EndTurnInput{Member: alice})
	s.Require().NoError(err)
	s.True(enc.Paused())
	data := enc.ToData()
	s.Require().NotNil(data.Pause)
	s.True(data.Pause.Turn.AfterStrike)

	resumedStriker := &pausingStriker{}
	loaded, err := encounter.LoadEncounter(&encounter.LoadEncounterInput{
		Data: data,
		Capabilities: encounter.Capabilities{
			Sight:         everyoneSeesTheWholeMap{},
			Equipment:     encounter.UnobservedEquipment{},
			HeldStatuses:  encounter.UnobservedEquipment{},
			Sheets:        adjacentSkeletonSheets,
			Participation: everyoneStanding{},
			Initiative:    orderAsGiven{},
			Driver:        passDriver{},
			Actors: encounter.Actors{
				Striker:   resumedStriker,
				Mover:     quietMover{},
				Announcer: quietAnnouncer{},
			},
		},
	})
	s.Require().NoError(err)
	_, err = loaded.Resume(context.Background())
	s.Require().NoError(err)
	s.Equal(1, striker.calls, "the paused attack was called once before the restart")
	s.Equal(0, resumedStriker.calls, "resuming after a strike pause must not replay the hit")
}

// TestAttackOnOutOfReachTargetEndsTheTurnWithoutAborting is the brief's own
// gate case (c): a driver returning Attack on a target its own action
// cannot reach is [encounter.ErrBadIntent] internally, but that must never
// reach the caller — EndTurn still succeeds, and the Striker is never
// called.
func (s *MonsterTurnTestSuite) TestAttackOnOutOfReachTargetEndsTheTurnWithoutAborting() {
	driver := &scriptedDriver{intents: []encounter.TurnIntent{
		encounter.Attack{Target: alice, Action: testMeleeAction},
	}}
	striker := &scriptedStriker{kind: encounter.OutcomeMissed}
	enc := s.farSkeletonEncounter(driver, striker)

	et, err := enc.EndTurn(&encounter.EndTurnInput{Member: alice})
	s.Require().NoError(err, "a bad intent ends the goblin's turn; it does not abort EndTurn")
	s.Equal(alice, et.Next)

	s.Empty(striker.calls, "an out-of-reach attack never reaches the Striker")

	beats := s.clockBeats(enc, alice)
	for _, b := range beats {
		s.NotEqual("missed", b["beat"])
		s.NotEqual("struck", b["beat"])
	}
}

// TestAttackOnAnUnseenTargetEndsTheTurnWithoutAborting: a target this
// composition never told the driver about (not in Seen) is refused exactly
// as an out-of-reach one is — a driver cannot attack what it was not shown.
func (s *MonsterTurnTestSuite) TestAttackOnAnUnseenTargetEndsTheTurnWithoutAborting() {
	driver := &scriptedDriver{intents: []encounter.TurnIntent{
		encounter.Attack{Target: bob, Action: testMeleeAction},
	}}
	striker := &scriptedStriker{kind: encounter.OutcomeMissed}
	enc := s.adjacentSkeletonEncounter(driver, striker)

	et, err := enc.EndTurn(&encounter.EndTurnInput{Member: alice})
	s.Require().NoError(err)
	s.Equal(alice, et.Next)
	s.Empty(striker.calls)
}

// TestMoveWalksTowardTheTargetAndUpdatesTheView: a Move intent executes cell
// by cell via the same stepTo mechanism the pump uses, "moved" beats land in
// the story, and the FOLLOWING Act call in the same turn sees the goblin's
// new position and the spent movement budget.
func (s *MonsterTurnTestSuite) TestMoveWalksTowardTheTargetAndUpdatesTheView() {
	driver := &scriptedDriver{intents: []encounter.TurnIntent{
		encounter.Move{Path: []spatial.Position{cellAt(5, 2), cellAt(4, 2)}},
	}}
	enc := s.farSkeletonEncounter(driver, &scriptedStriker{kind: encounter.OutcomeMissed})

	_, err := enc.EndTurn(&encounter.EndTurnInput{Member: alice})
	s.Require().NoError(err)

	s.Require().Len(driver.calls, 2, "move, then a second Act call that passes")
	s.Equal(cellAt(6, 2), driver.calls[0].Position, "the view BEFORE the move is the starting cell")
	s.Equal(cellAt(4, 2), driver.calls[1].Position, "both cells of the path executed")
	s.Equal(30, driver.calls[0].Budget.MovementFeet)
	s.Equal(20, driver.calls[1].Budget.MovementFeet, "2 cells at 5 feet each spent from the 30-foot budget")

	members, err := enc.Members()
	s.Require().NoError(err)
	var goblinPos spatial.Position
	for _, m := range members {
		if m.ID == goblin {
			goblinPos = m.Position
		}
	}
	s.Equal(cellAt(4, 2), goblinPos)

	beats := s.clockBeats(enc, alice)
	var moved int
	for _, b := range beats {
		if b["beat"] == "moved" {
			moved++
		}
	}
	s.Equal(2, moved, "one moved beat per executed cell: %+v", beats)
}

// TestMoveExceedingTheBudgetEndsTheTurnWithoutAborting: a driver asking for
// more cells than it can afford is [encounter.ErrBadIntent] — the turn ends,
// EndTurn still succeeds, and NOTHING in the over-budget path executes (not
// even the affordable prefix): a driver that cannot do arithmetic on its own
// budget gets its turn ended rather than a partial move it did not ask for.
func (s *MonsterTurnTestSuite) TestMoveExceedingTheBudgetEndsTheTurnWithoutAborting() {
	// The goblin's 30-foot speed affords 6 cells; ask for 7.
	path := make([]spatial.Position, 7)
	for i := range path {
		path[i] = cellAt(6-i, 2)
	}
	driver := &scriptedDriver{intents: []encounter.TurnIntent{encounter.Move{Path: path}}}
	enc := s.farSkeletonEncounter(driver, &scriptedStriker{kind: encounter.OutcomeMissed})

	et, err := enc.EndTurn(&encounter.EndTurnInput{Member: alice})
	s.Require().NoError(err)
	s.Equal(alice, et.Next)

	members, err := enc.Members()
	s.Require().NoError(err)
	for _, m := range members {
		if m.ID == goblin {
			s.Equal(cellAt(6, 2), m.Position, "an over-budget move never starts")
		}
	}
}

// TestAnEmptyMoveEndsTheTurnWithoutAborting: an empty path is nonsense (Pass
// is the way to say "nothing left to do") and is refused the same way.
func (s *MonsterTurnTestSuite) TestAnEmptyMoveEndsTheTurnWithoutAborting() {
	driver := &scriptedDriver{intents: []encounter.TurnIntent{encounter.Move{}}}
	enc := s.farSkeletonEncounter(driver, &scriptedStriker{kind: encounter.OutcomeMissed})

	et, err := enc.EndTurn(&encounter.EndTurnInput{Member: alice})
	s.Require().NoError(err)
	s.Equal(alice, et.Next)
}

// TestMoveIntoVoidStopsPartwayWithoutEndingTheTurn: a path whose first cell
// is floor and whose second is not stops there — exactly the refusal a
// player's own walk would meet — WITHOUT treating the whole intent as bad:
// the turn keeps running, and the driver is asked again from wherever the
// walk actually stopped ("the same refusals a player's walk meets").
func (s *MonsterTurnTestSuite) TestMoveIntoVoidStopsPartwayWithoutEndingTheTurn() {
	driver := &scriptedDriver{intents: []encounter.TurnIntent{
		// The room is 10x10 (cells 0..9); (12,2) is outside it — void, not
		// floor. (5,2) is the one cell of progress this path can make.
		encounter.Move{Path: []spatial.Position{cellAt(5, 2), cellAt(12, 2)}},
	}}
	enc := s.farSkeletonEncounter(driver, &scriptedStriker{kind: encounter.OutcomeMissed})

	_, err := enc.EndTurn(&encounter.EndTurnInput{Member: alice})
	s.Require().NoError(err)

	s.Require().Len(driver.calls, 2, "the partial move does not end the turn; the driver is asked again")
	s.Equal(cellAt(5, 2), driver.calls[1].Position, "the successful cell was kept")
	s.Equal(25, driver.calls[1].Budget.MovementFeet, "only the ONE cell that succeeded was spent")
}

// TestPassDriverAlwaysPasses pins rpg-toolkit#1167: the exported, reusable
// Driver that always ends an unplayed member's turn with no other
// effect — the same v1 behaviour every scene got automatically before this
// capability existed.
func (s *MonsterTurnTestSuite) TestPassDriverAlwaysPasses() {
	decision, err := (encounter.PassDriver{}).Act(encounter.MonsterView{Self: goblin})
	s.Require().NoError(err)
	s.Equal(encounter.Pass{}, decision.Intent)
	s.Nil(decision.Pick, "a driver that rolled nothing has no pick for the encounter to narrate")
}

// TestADriverMalfunctionAbortsTheWholeCall: unlike ErrBadIntent, a driver's
// own Go error is NOT swallowed — it is a malfunction, and EndTurn reports
// it.
func (s *MonsterTurnTestSuite) TestADriverMalfunctionAbortsTheWholeCall() {
	boom := errors.New("driver malfunction")
	driver := &scriptedDriver{errs: []error{boom}}
	enc := s.adjacentSkeletonEncounter(driver, &scriptedStriker{kind: encounter.OutcomeMissed})

	_, err := enc.EndTurn(&encounter.EndTurnInput{Member: alice})
	s.Require().ErrorIs(err, boom)
}

// TestAStrikerMalfunctionAbortsTheWholeCall: a Striker error is a
// malfunction too (a resolution failure, a corrupt sheet) — not a miss,
// which is recorded rather than returned as an error.
func (s *MonsterTurnTestSuite) TestAStrikerMalfunctionAbortsTheWholeCall() {
	boom := errors.New("striker malfunction")
	driver := &scriptedDriver{intents: []encounter.TurnIntent{
		encounter.Attack{Target: alice, Action: testMeleeAction},
	}}
	striker := &scriptedStriker{fail: boom}
	enc := s.adjacentSkeletonEncounter(driver, striker)

	_, err := enc.EndTurn(&encounter.EndTurnInput{Member: alice})
	s.Require().ErrorIs(err, boom)
}

// TestSetupRefusesAnEncounterWithNoStriker mirrors
// TestSetupRefusesAnEncounterWithNoDriver (clocks_test.go) for the new
// capability: a Striker-less encounter is refused at construction rather
// than discovered when the first monster decides to attack.
func (s *MonsterTurnTestSuite) TestSetupRefusesAnEncounterWithNoStriker() {
	_, err := encounter.NewEncounter(&encounter.SetupInput{
		Field: encounter.FieldInput{
			Canvas:  encounter.CanvasInput{Void: encounter.VoidIsOpaque(), Orientation: encounter.HexesArePointyTop()},
			Regions: []encounter.RegionInput{rectRegion(room1, 0, 0, 8, 8)},
		},
		Members: []encounter.MemberInput{
			{ID: alice, Kind: encounter.KindPlayer, Position: spatial.Position{X: 1, Y: 1}},
		},
		Endings: []encounter.EndingInput{{Key: "called", Trigger: encounter.TriggerExternal{}}},
		Capabilities: encounter.Capabilities{
			Sight:         everyoneSeesTheWholeMap{},
			Equipment:     encounter.UnobservedEquipment{},
			HeldStatuses:  encounter.UnobservedEquipment{},
			Sheets:        zeroSheets{},
			Participation: everyoneStanding{},
			Initiative:    orderAsGiven{},
			Driver:        passDriver{},
		},
	})
	s.Require().ErrorIs(err, encounter.ErrNoStriker)
}

// TestLoadRefusesAnEncounterWithNoStriker is the other door — see
// TestSetupRefusesAnEncounterWithNoStriker's own doc.
func (s *MonsterTurnTestSuite) TestLoadRefusesAnEncounterWithNoStriker() {
	saved := s.adjacentSkeletonEncounter(passDriver{}, passStriker{}).ToData()

	_, err := encounter.LoadEncounter(&encounter.LoadEncounterInput{
		Data: saved,
		Capabilities: encounter.Capabilities{
			Sight:         everyoneSeesTheWholeMap{},
			Equipment:     encounter.UnobservedEquipment{},
			HeldStatuses:  encounter.UnobservedEquipment{},
			Sheets:        zeroSheets{},
			Participation: everyoneStanding{},
			Initiative:    orderAsGiven{},
			Driver:        passDriver{},
		},
	})
	s.Require().ErrorIs(err, encounter.ErrNoStriker)
}

// TestRefusingStrikerFailsLoudly pins the construction-only-world Striker: a
// driven turn that reaches it is a host bug (an encounter never meant to run
// EndTurn/form at all — a placement probe, a template's acceptance test),
// and the honest answer is a named error rather than a silently fabricated
// hit.
func (s *MonsterTurnTestSuite) TestRefusingStrikerFailsLoudly() {
	err := (encounter.RefusingStriker{}).Strike(context.Background(), nil, goblin, alice, testMeleeAction)
	s.Require().ErrorIs(err, encounter.ErrRefusingStriker)
}

// TestAWalkIsAnnouncedCellByCell: the Mover hears one announcement per cell
// executed, naming the pair of cells that step crosses.
//
// PER CELL, not per Move intent, because that is the granularity a reaction
// is decided at: leaving a threatened square is a fact about one step, and a
// mover that announced "I walked from here to there" would have collapsed the
// three squares in between where the answer might differ.
func (s *MonsterTurnTestSuite) TestAWalkIsAnnouncedCellByCell() {
	mover := &recordingMover{}
	enc := s.farSkeletonEncounterWithMover(
		&scriptedDriver{intents: []encounter.TurnIntent{
			encounter.Move{Path: []spatial.Position{cellAt(5, 2), cellAt(4, 2)}},
		}},
		mover,
	)

	_, err := enc.EndTurn(&encounter.EndTurnInput{Member: alice})
	s.Require().NoError(err)

	s.Require().Len(mover.calls, 2, "one announcement per executed cell")
	s.Equal(goblin, mover.calls[0].Mover)
	s.Equal(cellAt(6, 2), mover.calls[0].From, "the first step leaves the starting cell")
	s.Equal(cellAt(5, 2), mover.calls[0].To)
	s.Equal(cellAt(5, 2), mover.calls[1].From, "the second step leaves where the first arrived")
	s.Equal(cellAt(4, 2), mover.calls[1].To)
}

// TestTheStepIsAnnouncedBeforeItIsTaken is [encounter.Mover]'s contract, and
// the reason the Move case reads the canvas before calling rather than after.
//
// A reactor's swing is checked for reach against where the mover IS. Announce
// after the step and the reaction is handed a target that already left, the
// strike refuses as out of range, and the opportunity attack is silently lost
// — which is a bug that would look exactly like "no reaction fired".
//
// This asserts against what the ENCOUNTER says, not against the arguments the
// mover was handed: StoodAt is read back off the live encounter inside the
// announcement. A composition that stepped first would report the destination
// here while still passing a correct-looking From.
func (s *MonsterTurnTestSuite) TestTheStepIsAnnouncedBeforeItIsTaken() {
	mover := &recordingMover{}
	enc := s.farSkeletonEncounterWithMover(
		&scriptedDriver{intents: []encounter.TurnIntent{
			encounter.Move{Path: []spatial.Position{cellAt(5, 2), cellAt(4, 2)}},
		}},
		mover,
	)

	_, err := enc.EndTurn(&encounter.EndTurnInput{Member: alice})
	s.Require().NoError(err)

	s.Require().Len(mover.calls, 2)
	for i, call := range mover.calls {
		s.True(call.Placed, "call %d: the mover is on the canvas when announced", i)
		s.Equal(call.From, call.StoodAt,
			"call %d: the encounter still has the mover on the cell being left", i)
		s.NotEqual(call.To, call.StoodAt,
			"call %d: the step had not been taken yet", i)
	}
}

// TestAMoverMalfunctionAbortsTheVerb: an error from the capability is a MOVER
// MALFUNCTION and aborts the whole verb, exactly as a Striker error does —
// not a silently skipped step. Nothing is persisted, so the caller's retry
// costs the retry and nothing else.
func (s *MonsterTurnTestSuite) TestAMoverMalfunctionAbortsTheVerb() {
	boom := errors.New("mover exploded")
	enc := s.farSkeletonEncounterWithMover(
		&scriptedDriver{intents: []encounter.TurnIntent{
			encounter.Move{Path: []spatial.Position{cellAt(5, 2), cellAt(4, 2)}},
		}},
		&recordingMover{fail: boom},
	)

	_, err := enc.EndTurn(&encounter.EndTurnInput{Member: alice})
	s.Require().ErrorIs(err, boom)
}

// TestAnOverBudgetMoveAnnouncesNothing: a Move the composition refuses as
// ErrBadIntent never reaches the Mover at all.
//
// The refusal is the composition's own arithmetic and happens before any cell
// executes, so nothing is announced — which matters because an announcement is
// not free: it is where a reaction gets to fire, and firing one for a step
// that never happened would spend a reactor's reaction on nothing.
func (s *MonsterTurnTestSuite) TestAnOverBudgetMoveAnnouncesNothing() {
	// The goblin's 30-foot speed affords 6 cells; ask for 7.
	path := make([]spatial.Position, 7)
	for i := range path {
		path[i] = cellAt(6-i, 2)
	}
	mover := &recordingMover{}
	enc := s.farSkeletonEncounterWithMover(
		&scriptedDriver{intents: []encounter.TurnIntent{encounter.Move{Path: path}}},
		mover,
	)

	_, err := enc.EndTurn(&encounter.EndTurnInput{Member: alice})
	s.Require().NoError(err)
	s.Empty(mover.calls, "a refused intent executes no cells, so it announces none")
}

// TestSetupRefusesAnEncounterWithNoMover mirrors
// TestSetupRefusesAnEncounterWithNoStriker for the capability beside it: a
// Mover-less encounter is refused at construction rather than discovered when
// the first monster decides to walk.
func (s *MonsterTurnTestSuite) TestSetupRefusesAnEncounterWithNoMover() {
	_, err := encounter.NewEncounter(&encounter.SetupInput{
		Field: encounter.FieldInput{
			Canvas:  encounter.CanvasInput{Void: encounter.VoidIsOpaque(), Orientation: encounter.HexesArePointyTop()},
			Regions: []encounter.RegionInput{rectRegion(room1, 0, 0, 8, 8)},
		},
		Members: []encounter.MemberInput{
			{ID: alice, Kind: encounter.KindPlayer, Position: spatial.Position{X: 1, Y: 1}},
		},
		Endings: []encounter.EndingInput{{Key: "called", Trigger: encounter.TriggerExternal{}}},
		Capabilities: encounter.Capabilities{
			Sight:         everyoneSeesTheWholeMap{},
			Equipment:     encounter.UnobservedEquipment{},
			HeldStatuses:  encounter.UnobservedEquipment{},
			Sheets:        zeroSheets{},
			Participation: everyoneStanding{},
			Initiative:    orderAsGiven{},
			Driver:        passDriver{},
			Actors: encounter.Actors{
				Striker:   passStriker{},
				Announcer: quietAnnouncer{},
			},
		},
	})
	s.Require().ErrorIs(err, encounter.ErrNoMover)
}

// TestLoadRefusesAnEncounterWithNoMover is the other door — see
// TestSetupRefusesAnEncounterWithNoMover's own doc.
func (s *MonsterTurnTestSuite) TestLoadRefusesAnEncounterWithNoMover() {
	saved := s.adjacentSkeletonEncounter(passDriver{}, passStriker{}).ToData()

	_, err := encounter.LoadEncounter(&encounter.LoadEncounterInput{
		Data: saved,
		Capabilities: encounter.Capabilities{
			Sight:         everyoneSeesTheWholeMap{},
			Equipment:     encounter.UnobservedEquipment{},
			HeldStatuses:  encounter.UnobservedEquipment{},
			Sheets:        zeroSheets{},
			Participation: everyoneStanding{},
			Initiative:    orderAsGiven{},
			Driver:        passDriver{},
			Actors: encounter.Actors{
				Striker:   passStriker{},
				Announcer: quietAnnouncer{},
			},
		},
	})
	s.Require().ErrorIs(err, encounter.ErrNoMover)
}

// TestRefusingMoverFailsLoudly pins the construction-only-world Mover, the
// exact twin of TestRefusingStrikerFailsLoudly.
func (s *MonsterTurnTestSuite) TestRefusingMoverFailsLoudly() {
	err := (encounter.RefusingMover{}).Move(
		context.Background(), nil,
		encounter.MoveStep{Mover: goblin, From: cellAt(1, 1), To: cellAt(2, 1)},
	)
	s.Require().ErrorIs(err, encounter.ErrRefusingMover)
}

// droppingMover is a Mover whose reaction kills the mover it was told about —
// an opportunity attack that lands hard enough. It reports down through the
// same mutable Standing double killerStriker uses, one capability over.
type droppingMover struct {
	standing *downList
	after    int // announce this many cells, then drop the mover
	calls    []announcedStep
}

func (d *droppingMover) Move(_ context.Context, _ *encounter.Encounter, step encounter.MoveStep) error {
	d.calls = append(d.calls, announcedOf(step))
	if len(d.calls) > d.after {
		d.standing.down = append(d.standing.down, step.Mover)
	}
	return nil
}

// TestAReactionThatDropsTheMoverStopsTheWalk is ruling R6 on the monster's
// path, and the cell it stops in is the whole point.
//
// The mover falls in the square it was LEAVING, never the one it was entering.
// That follows from why the reaction fired at all: an opportunity attack
// triggers on a mover leaving reach, and its strike was checked against the
// cell the mover still stood on. Stepping afterwards would carry a body out of
// the square it dropped in — and would do it invisibly, because the walk would
// simply look like it finished.
//
// session's runWalk owes the same answer on the player's path. Two paths, one
// rule.
func (s *MonsterTurnTestSuite) TestAReactionThatDropsTheMoverStopsTheWalk() {
	standing := &downList{}
	mover := &droppingMover{standing: standing, after: 1}

	// Three cells asked for. The first is walked; the reaction lands as the
	// second is announced, so the second and third never happen.
	enc, err := encounter.NewEncounter(&encounter.SetupInput{
		Field: encounter.FieldInput{
			Canvas:  encounter.CanvasInput{Void: encounter.VoidIsOpaque(), Orientation: encounter.HexesArePointyTop()},
			Regions: []encounter.RegionInput{rectRegion(room1, 0, 0, 10, 10)},
		},
		Members: []encounter.MemberInput{
			{ID: alice, Kind: encounter.KindPlayer, Position: spatial.Position{X: 2, Y: 2}},
			{
				ID: goblin, Kind: encounter.KindMonster, Position: spatial.Position{X: 6, Y: 2},
			},
		},
		Endings: []encounter.EndingInput{{Key: "called", Trigger: encounter.TriggerExternal{}}},
		Capabilities: encounter.Capabilities{
			Sight:        everyoneSeesTheWholeMap{},
			Equipment:    encounter.UnobservedEquipment{},
			HeldStatuses: encounter.UnobservedEquipment{},
			Sheets: sheetFacts{goblin: {SpeedFeet: 30, Actions: []encounter.ActionView{
				{Ref: testMeleeAction, Name: "Shortsword", RangeFeet: 5, Kind: "melee"},
			}, Targeting: "closest"}, alice: {}, bob: {}, billy: {}, carol: {}},
			Participation: standing,
			Initiative:    orderAsGiven{},
			Driver: &scriptedDriver{intents: []encounter.TurnIntent{
				encounter.Move{Path: []spatial.Position{cellAt(5, 2), cellAt(4, 2), cellAt(3, 2)}},
			}},
			Actors: encounter.Actors{
				Striker:   passStriker{},
				Mover:     mover,
				Announcer: quietAnnouncer{},
			},
		},
	})
	s.Require().NoError(err)

	_, err = enc.EndTurn(&encounter.EndTurnInput{Member: alice})
	s.Require().NoError(err, "a mover going down is an outcome, not a malfunction")

	s.Require().Len(mover.calls, 2,
		"the third cell is never announced: the walk stopped at the second")

	members, merr := enc.Members()
	s.Require().NoError(merr)
	var goblinPos spatial.Position
	for _, m := range members {
		if m.ID == goblin {
			goblinPos = m.Position
		}
	}
	s.Equal(cellAt(5, 2), goblinPos,
		"the mover fell in the cell it was LEAVING, not the one it was entering")
	s.Equal(cellAt(5, 2), mover.calls[1].From,
		"and that is the cell the fatal step was announced from")
}

// TestAReactionThatDropsTheMoverStopsTheWalkInsideAWakePass (rpg-project#879
// S3b): the same walk with the encounter marked as inside a wake pass, where
// one participation assessment is kept. The Mover is a moment standing can
// change with no intent ending, so the kept assessment is dropped when it
// returns and the per-cell ask sees the fall. Mutant: a memo cleared only
// when the intent ends (three cells announced, the mover walks out of the
// cell it fell in).
func (s *MonsterTurnTestSuite) TestAReactionThatDropsTheMoverStopsTheWalkInsideAWakePass() {
	standing := &downList{}
	mover := &droppingMover{standing: standing, after: 1}
	enc, err := encounter.NewEncounter(&encounter.SetupInput{
		Field: encounter.FieldInput{
			Canvas:  encounter.CanvasInput{Void: encounter.VoidIsOpaque(), Orientation: encounter.HexesArePointyTop()},
			Regions: []encounter.RegionInput{rectRegion(room1, 0, 0, 10, 10)},
		},
		Members: []encounter.MemberInput{
			{ID: alice, Kind: encounter.KindPlayer, Position: spatial.Position{X: 2, Y: 2}},
			{ID: goblin, Kind: encounter.KindMonster, Position: spatial.Position{X: 6, Y: 2}},
		},
		Endings: []encounter.EndingInput{{Key: "called", Trigger: encounter.TriggerExternal{}}},
		Capabilities: encounter.Capabilities{
			Sight:        everyoneSeesTheWholeMap{},
			Equipment:    encounter.UnobservedEquipment{},
			HeldStatuses: encounter.UnobservedEquipment{},
			Sheets: sheetFacts{goblin: {SpeedFeet: 30, Actions: []encounter.ActionView{
				{Ref: testMeleeAction, Name: "Shortsword", RangeFeet: 5, Kind: "melee"},
			}, Targeting: "closest"}, alice: {}, bob: {}, billy: {}, carol: {}},
			Participation: standing,
			Initiative:    orderAsGiven{},
			Driver: &scriptedDriver{intents: []encounter.TurnIntent{
				encounter.Move{Path: []spatial.Position{cellAt(5, 2), cellAt(4, 2), cellAt(3, 2)}},
			}},
			Actors: encounter.Actors{Striker: passStriker{}, Mover: mover, Announcer: quietAnnouncer{}},
		},
	})
	s.Require().NoError(err)

	enc.ExportedWorldThinking(true)
	defer enc.ExportedWorldThinking(false)
	_, err = enc.EndTurn(&encounter.EndTurnInput{Member: alice})
	s.Require().NoError(err)

	s.Require().Len(mover.calls, 2, "the third cell is never announced: the kept assessment was dropped when the Mover returned")
	members, merr := enc.Members()
	s.Require().NoError(merr)
	for _, m := range members {
		if m.ID == goblin {
			s.Equal(cellAt(5, 2), m.Position, "the mover fell in the cell it was leaving")
		}
	}
}

// seenFor finds subject's own SeenMember entry in view.Seen, failing the
// test if absent.
func (s *MonsterTurnTestSuite) seenFor(view encounter.MonsterView, subject encounter.MemberID) encounter.SeenMember {
	s.T().Helper()
	for _, sm := range view.Seen {
		if sm.ID == subject {
			return sm
		}
	}
	s.Require().Fail("not in Seen", "%q", subject)
	return encounter.SeenMember{}
}

// TestSeenMemberPathWalksAroundAWall pins [SeenMember.Path] (rpg-project#254
// review: MonsterView must stay DATA — loggable, replayable,
// fixture-buildable, per rpg-project#235's Debug Feed journey and the
// monster-ai brainstorm's "the decision layer never reaches live state" —
// so this is precomputed per sighting rather than a callback behavior.Basic
// invokes). This fixture places a wall between the monster and its target
// so a straight-line step would fail, and asserts the returned path
// actually goes AROUND it, stopping adjacent rather than on the target's
// own occupied cell.
func (s *MonsterTurnTestSuite) TestSeenMemberPathWalksAroundAWall() {
	// A 5x3 room. A wall spans the room's middle column (x=2) except at
	// y=0, leaving exactly one gap to route through.
	//
	//   x: 0 1 2 3 4
	// y=0: .  .  .  .  .   <- gap
	// y=1: .  .  #  .  .
	// y=2: .  .  #  .  .
	// Every crossing between columns 2 and 3 — the straight ones and the
	// staggered ones a hex has — except the straight crossing on row 0.
	wall := seamWallRows(2, 0, 3, 0)
	for i := range wall {
		wall[i].BlocksLineOfSight = false // a low wall: it stops a step, not a sighting
	}
	driver := &scriptedDriver{}
	enc, err := encounter.NewEncounter(&encounter.SetupInput{
		Field: encounter.FieldInput{
			Canvas:  encounter.CanvasInput{Void: encounter.VoidIsOpaque(), Orientation: encounter.HexesArePointyTop()},
			Regions: []encounter.RegionInput{rectRegion(room1, 0, 0, 5, 3)}, Walls: wall,
		},
		Members: []encounter.MemberInput{
			{ID: alice, Kind: encounter.KindPlayer, Position: spatial.Position{X: 4, Y: 2}},
			{
				ID: goblin, Kind: encounter.KindMonster, Position: spatial.Position{X: 0, Y: 2},
			},
		},
		Endings: []encounter.EndingInput{{Key: "called", Trigger: encounter.TriggerExternal{}}},
		Capabilities: encounter.Capabilities{
			Sight:         everyoneSeesTheWholeMap{},
			Equipment:     encounter.UnobservedEquipment{},
			HeldStatuses:  encounter.UnobservedEquipment{},
			Sheets:        sheetFacts{goblin: {SpeedFeet: 30, Actions: []encounter.ActionView{{Ref: testMeleeAction, Name: "Claw", RangeFeet: 5, Kind: "melee"}}, Targeting: "closest"}, alice: {}, bob: {}, billy: {}, carol: {}},
			Participation: everyoneStanding{},
			Initiative:    orderAsGiven{},
			Driver:        driver,
			Actors: encounter.Actors{
				Striker:   &scriptedStriker{kind: encounter.OutcomeMissed},
				Mover:     quietMover{},
				Announcer: quietAnnouncer{},
			},
		},
	})
	s.Require().NoError(err)

	_, err = enc.EndTurn(&encounter.EndTurnInput{Member: alice})
	s.Require().NoError(err)

	s.Require().Len(driver.calls, 1)
	aliceSeen := s.seenFor(driver.calls[0], alice)
	s.Require().NotEmpty(aliceSeen.Path)
	s.NotEqual(cellAt(4, 2), aliceSeen.Path[len(aliceSeen.Path)-1],
		"the path stops ADJACENT to alice, not on her own occupied cell")

	// The path must cross the wall column through its one gap (a cell with
	// X==2 is not itself illegal to visit — (2,1) and (2,2) sit on the near
	// side of the wall and are legal to stand on, just not to cross FROM at
	// that row — so what the wall's existence actually requires is that
	// SOME step in the path uses the gap itself).
	usedTheGap := false
	for _, p := range aliceSeen.Path {
		if p == (cellAt(2, 0)) || p == (cellAt(3, 0)) {
			usedTheGap = true
		}
	}
	s.True(usedTheGap, "the path must cross the wall column through its one gap at y=0: %+v", aliceSeen.Path)
}

// TestSeenMemberPathWalksAroundAPillar is the same question as the wall test
// one cell over: a wall is a boundary BETWEEN cells and the route has always
// known about those, while a movement-blocking prop stands ON a cell and the
// route could not see it at all (rpg-toolkit#1652). The skeleton behind the
// tomb's pillar therefore got a route through the pillar, the step refused it,
// and the monster stood still.
//
// The corridor is authored cell by cell rather than as a rectangle so the
// detour is the ONLY way past: one row of five, with a two-cell bulge at row 0
// that rejoins the corridor at [3,1]. The pillar sits at [2,1], the single cell
// the straight route needs.
//
//	x:  0  1  2  3  4
//	y=0:       .  .
//	y=1: G  .  #  .  A
func (s *MonsterTurnTestSuite) TestSeenMemberPathWalksAroundAPillar() {
	corridor := encounter.RegionInput{
		ID:   room1,
		Name: room1,
		Cells: []spatial.Position{
			{X: 0, Y: 1}, {X: 1, Y: 1}, {X: 2, Y: 1}, {X: 3, Y: 1}, {X: 4, Y: 1},
			{X: 2, Y: 0}, {X: 3, Y: 0},
		},
		Archetype: testArchetype,
		Lighting:  fullLight(),
	}
	driver := &scriptedDriver{}
	enc, err := encounter.NewEncounter(&encounter.SetupInput{
		Field: encounter.FieldInput{
			Canvas:  encounter.CanvasInput{Void: encounter.VoidIsOpaque(), Orientation: encounter.HexesArePointyTop()},
			Regions: []encounter.RegionInput{corridor},
			// A pillar is one cell wide, so spatial's lane rule says it
			// obstructs no sightline on its own: the goblin sees alice
			// straight through it and the question stays about walking.
			Props: []encounter.PropInput{{
				Ref:               "dnd5e:props:pillar",
				At:                spatial.Position{X: 2, Y: 1},
				BlocksMovement:    propTrue(),
				BlocksLineOfSight: propFalse(),
			}},
		},
		Members: []encounter.MemberInput{
			{ID: alice, Kind: encounter.KindPlayer, Position: spatial.Position{X: 4, Y: 1}},
			{
				ID: goblin, Kind: encounter.KindMonster, Position: spatial.Position{X: 0, Y: 1},
			},
		},
		Endings: []encounter.EndingInput{{Key: "called", Trigger: encounter.TriggerExternal{}}},
		Capabilities: encounter.Capabilities{
			Sight:         everyoneSeesTheWholeMap{},
			Equipment:     encounter.UnobservedEquipment{},
			HeldStatuses:  encounter.UnobservedEquipment{},
			Sheets:        sheetFacts{goblin: {SpeedFeet: 30, Actions: []encounter.ActionView{{Ref: testMeleeAction, Name: "Claw", RangeFeet: 5, Kind: "melee"}}, Targeting: "closest"}, alice: {}, bob: {}, billy: {}, carol: {}},
			Participation: everyoneStanding{},
			Initiative:    orderAsGiven{},
			Driver:        driver,
			Actors: encounter.Actors{
				Striker:   &scriptedStriker{kind: encounter.OutcomeMissed},
				Mover:     quietMover{},
				Announcer: quietAnnouncer{},
			},
		},
	})
	s.Require().NoError(err)

	_, err = enc.EndTurn(&encounter.EndTurnInput{Member: alice})
	s.Require().NoError(err)

	s.Require().Len(driver.calls, 1)
	aliceSeen := s.seenFor(driver.calls[0], alice)
	s.Require().NotEmpty(aliceSeen.Path)
	s.NotContains(aliceSeen.Path, cellAt(2, 1),
		"the route may not cross the pillar's cell: %+v", aliceSeen.Path)
	s.NotEqual(cellAt(4, 1), aliceSeen.Path[len(aliceSeen.Path)-1],
		"the path stops ADJACENT to alice, not on her own occupied cell")
	s.Contains(aliceSeen.Path, cellAt(3, 0),
		"the bulge is the only way past the pillar: %+v", aliceSeen.Path)
}

// TestSeenMemberPathIsEmptyWhenSightedButUnreachable pins the case Sight
// and walkability disagree on: two floor regions separated by a void gap
// wide enough that no walkable route bridges them, with the void itself
// transparent to sight — a sighting nothing in [MonsterView.Seen]'s own
// InReach/Standing fields would otherwise mark as unusual, and exactly the
// case Path must be able to say "cannot get there" about without also
// claiming the sighting itself is bogus.
func (s *MonsterTurnTestSuite) TestSeenMemberPathIsEmptyWhenSightedButUnreachable() {
	driver := &scriptedDriver{}
	enc, err := encounter.NewEncounter(&encounter.SetupInput{
		Field: encounter.FieldInput{
			// Sight crosses void here (VoidIsTransparent), but a 4-cell gap
			// of void between the two rooms is still not floor for either
			// — nothing walkable bridges them.
			Canvas:  encounter.CanvasInput{Void: encounter.VoidIsTransparent(), Orientation: encounter.HexesArePointyTop()},
			Regions: []encounter.RegionInput{rectRegion(room1, 0, 0, 2, 2), rectRegion(room2, 6, 0, 2, 2)},
		},
		Members: []encounter.MemberInput{
			{ID: alice, Kind: encounter.KindPlayer, Position: spatial.Position{X: 6, Y: 0}},
			{
				ID: goblin, Kind: encounter.KindMonster, Position: spatial.Position{X: 0, Y: 0},
			},
		},
		Endings: []encounter.EndingInput{{Key: "called", Trigger: encounter.TriggerExternal{}}},
		Capabilities: encounter.Capabilities{
			Sight:         everyoneSeesTheWholeMap{},
			Equipment:     encounter.UnobservedEquipment{},
			HeldStatuses:  encounter.UnobservedEquipment{},
			Sheets:        sheetFacts{goblin: {SpeedFeet: 30, Actions: []encounter.ActionView{{Ref: testMeleeAction, Name: "Claw", RangeFeet: 5, Kind: "melee"}}, Targeting: "closest"}, alice: {}, bob: {}, billy: {}, carol: {}},
			Participation: everyoneStanding{},
			Initiative:    orderAsGiven{},
			Driver:        driver,
			Actors: encounter.Actors{
				Striker:   &scriptedStriker{kind: encounter.OutcomeMissed},
				Mover:     quietMover{},
				Announcer: quietAnnouncer{},
			},
		},
	})
	s.Require().NoError(err)

	_, err = enc.EndTurn(&encounter.EndTurnInput{Member: alice})
	s.Require().NoError(err)

	s.Require().Len(driver.calls, 1)
	aliceSeen := s.seenFor(driver.calls[0], alice)
	s.Empty(aliceSeen.Path, "seen across the gap, but nothing walkable reaches her")
}

// TestSeenMemberPathStopsAtTheMemberOwnLongestReachNotJustAdjacent pins the
// reach-aware stopping distance (Kirk, rpg-project#254 review): a monster
// with a 10-foot reach weapon (2 cells) should stop TWO cells from its
// target, not walk needlessly to melee-adjacent — Path already ends
// wherever InReach would turn true, so a driver never has to check InReach
// before consulting Path.
func (s *MonsterTurnTestSuite) TestSeenMemberPathStopsAtTheMemberOwnLongestReachNotJustAdjacent() {
	reachWeapon := core.Ref{Module: "dnd5e", Type: "monster_actions", ID: "reach"}
	driver := &scriptedDriver{}
	enc, err := encounter.NewEncounter(&encounter.SetupInput{
		Field: encounter.FieldInput{
			Canvas:  encounter.CanvasInput{Void: encounter.VoidIsOpaque(), Orientation: encounter.HexesArePointyTop()},
			Regions: []encounter.RegionInput{rectRegion(room1, 0, 0, 10, 3)},
		},
		Members: []encounter.MemberInput{
			{ID: alice, Kind: encounter.KindPlayer, Position: spatial.Position{X: 0, Y: 0}},
			{
				ID: goblin, Kind: encounter.KindMonster, Position: spatial.Position{X: 6, Y: 0},
			},
		},
		Endings: []encounter.EndingInput{{Key: "called", Trigger: encounter.TriggerExternal{}}},
		Capabilities: encounter.Capabilities{
			Sight:         everyoneSeesTheWholeMap{},
			Equipment:     encounter.UnobservedEquipment{},
			HeldStatuses:  encounter.UnobservedEquipment{},
			Sheets:        sheetFacts{goblin: {SpeedFeet: 30, Actions: []encounter.ActionView{{Ref: reachWeapon, Name: "Glaive", RangeFeet: 10, Kind: "melee"}}, Targeting: "closest"}, alice: {}, bob: {}, billy: {}, carol: {}},
			Participation: everyoneStanding{},
			Initiative:    orderAsGiven{},
			Driver:        driver,
			Actors: encounter.Actors{
				Striker:   &scriptedStriker{kind: encounter.OutcomeMissed},
				Mover:     quietMover{},
				Announcer: quietAnnouncer{},
			},
		},
	})
	s.Require().NoError(err)

	_, err = enc.EndTurn(&encounter.EndTurnInput{Member: alice})
	s.Require().NoError(err)

	s.Require().Len(driver.calls, 1)
	aliceSeen := s.seenFor(driver.calls[0], alice)
	s.Require().NotEmpty(aliceSeen.Path)
	last := aliceSeen.Path[len(aliceSeen.Path)-1]
	s.InDelta(2.0, enc.Distance(last, cellAt(0, 0)), 0.001,
		"a 10-foot (2-cell) reach stops 2 cells out, not adjacent: %+v", aliceSeen.Path)
}

// TestSeenMemberPathIsEmptyWhenAlreadyWithinReach is the bug the
// end-to-end behavior.Basic test found: a member already at exactly
// bestRangeCells' distance (no earlier cell to stop at before the
// target's own) must not return a one-element Path onto the target's own
// cell — Path must be empty, matching its own documented contract ("empty
// ... or this member is already within reach without moving at all").
func (s *MonsterTurnTestSuite) TestSeenMemberPathIsEmptyWhenAlreadyWithinReach() {
	driver := &scriptedDriver{}
	enc := s.adjacentSkeletonEncounter(driver, &scriptedStriker{kind: encounter.OutcomeMissed})

	_, err := enc.EndTurn(&encounter.EndTurnInput{Member: alice})
	s.Require().NoError(err)

	s.Require().Len(driver.calls, 1, "an in-reach attack ends the goblin's turn in one Act call")
	aliceSeen := s.seenFor(driver.calls[0], alice)
	s.True(aliceSeen.InReach[testMeleeAction], "control: alice really is in reach at the start")
	s.Empty(aliceSeen.Path, "already in reach — nothing to walk onto her cell for")
}

// TestSeenMemberPathFindsTheNearestInRangeCellNotJustTheRouteToTarget pins
// Copilot's PR #1191 review: a route to the target's own cell and a route
// to "any cell within reach of the target" are different questions the
// moment a wall makes them different. This fixture puts a cell right next
// to the monster's own starting position that is GEOMETRICALLY within a
// generous reach (InReach is distance-only, matching 5e's own reach rule —
// walls do not extend it) but is nowhere near the walking route the wall
// forces toward the target's own cell. The nearest WALKABLE in-range cell
// is one step away; the naive "truncate the route to the target" approach
// would instead walk most of the way around the wall before ever
// mentioning it.
func (s *MonsterTurnTestSuite) TestSeenMemberPathFindsTheNearestInRangeCellNotJustTheRouteToTarget() {
	longReach := core.Ref{Module: "dnd5e", Type: "monster_actions", ID: "long-reach"}
	// A 5x3 room. A wall spans the column between x=1 and x=2 at y=0 and
	// y=1, leaving the bottom row (y=2) as the only gap.
	//
	//   x: 0 1 | 2 3 4
	// y=0: .  . | .  .  .
	// y=1: .  . | .  .  .
	// y=2: .  .   .  .  .   <- gap
	// Every crossing between columns 1 and 2, straight and staggered, except
	// the straight crossing on row 2.
	wall := seamWallRows(1, 0, 3, 2)
	for i := range wall {
		wall[i].BlocksLineOfSight = false // a low wall: it stops a step, not a sighting
	}
	driver := &scriptedDriver{}
	enc, err := encounter.NewEncounter(&encounter.SetupInput{
		Field: encounter.FieldInput{
			Canvas:  encounter.CanvasInput{Void: encounter.VoidIsOpaque(), Orientation: encounter.HexesArePointyTop()},
			Regions: []encounter.RegionInput{rectRegion(room1, 0, 0, 5, 3)}, Walls: wall,
		},
		Members: []encounter.MemberInput{
			{ID: alice, Kind: encounter.KindPlayer, Position: spatial.Position{X: 4, Y: 0}},
			{
				ID: goblin, Kind: encounter.KindMonster, Position: spatial.Position{X: 0, Y: 0},
			},
		},
		Endings: []encounter.EndingInput{{Key: "called", Trigger: encounter.TriggerExternal{}}},
		Capabilities: encounter.Capabilities{
			Sight: everyoneSeesTheWholeMap{},
			// 15 feet (3 cells) — deliberately generous so the cell right beside
			// the monster's own start (1 step away, Chebyshev distance 3 from
			// alice) is already in range, making the detour-vs-shortcut
			// distinction unambiguous.
			Equipment:    encounter.UnobservedEquipment{},
			HeldStatuses: encounter.UnobservedEquipment{},
			Sheets: sheetFacts{goblin: {SpeedFeet: 60, Targeting: "closest",
				Actions: []encounter.ActionView{{Ref: longReach, Name: "Whip", RangeFeet: 15, Kind: "melee"}}}, alice: {}, bob: {}, billy: {}, carol: {}},
			Participation: everyoneStanding{},
			Initiative:    orderAsGiven{},
			Driver:        driver,
			Actors: encounter.Actors{
				Striker:   &scriptedStriker{kind: encounter.OutcomeMissed},
				Mover:     quietMover{},
				Announcer: quietAnnouncer{},
			},
		},
	})
	s.Require().NoError(err)

	_, err = enc.EndTurn(&encounter.EndTurnInput{Member: alice})
	s.Require().NoError(err)

	s.Require().Len(driver.calls, 1, "the first Act call already finds a target in range, one step away")
	aliceSeen := s.seenFor(driver.calls[0], alice)
	s.Equal([]spatial.Position{cellAt(1, 0)}, aliceSeen.Path,
		"the nearest WALKABLE in-range cell is one step away, not several steps around the wall")
}

// killerStriker wraps scriptedStriker's own outcome-recording, additionally
// marking the STRUCK CALL'S OWN target down in standing BEFORE recording —
// the same order the real session seam keeps (rpg-toolkit#1083: a swing's
// sheet is written before its outcome is recorded), so the standing consult
// inside THIS SAME Record call already sees the killing blow.
//
// Reads target from Strike's own argument rather than a field configured at
// construction (Copilot, PR #1202 review): a fixed field the caller sets up
// front is a value that can drift from what a future scene's driver actually
// declares, silently marking the wrong member down. There is only ever one
// honest answer to "who did this strike hit" — the one Strike itself was
// called with.
type killerStriker struct {
	*scriptedStriker
	standing *downList
}

func (k *killerStriker) Strike(
	ctx context.Context, enc *encounter.Encounter, attacker, target encounter.MemberID, action core.Ref,
) error {
	k.standing.down = append(k.standing.down, target)
	return k.scriptedStriker.Strike(ctx, enc, attacker, target, action)
}

// TestDrivenKillingBlowEndsTheDriveCleanly reproduces rpg-project#254's live
// walk anomaly #2 (the tomb evidence, round 4:
// "drive monster turns \"skeleton-1\": end: end turn: clock is idle").
//
// A driven member's own strike can be the fight's own killing blow —
// [Encounter.noticeDown], reached through Record (which Strike calls before
// returning), dissolves the SAME bubble driveMonsterTurns is still mid-loop
// over the instant it notices (rpg-toolkit#1078, ByDefeat) — before the loop
// gets back around to closing THIS member's own turn out of it. bubble.End
// then asked an idle clock to end a turn it no longer had, and play/clock's
// own ErrIdle turned an entirely ordinary outcome — a monster winning the
// fight it was in — into an error on the CALLER's own EndTurn. That is
// exactly the asymmetry this file's own doc draws for a driver malfunction
// (TestADriverMalfunctionAbortsTheWholeCall) versus everything else
// (TestAttackOnOutOfReachTargetEndsTheTurnWithoutAborting and friends): only
// a malfunction earns aborting the caller's verb, and the fight ending is
// not one.
func (s *MonsterTurnTestSuite) TestDrivenKillingBlowEndsTheDriveCleanly() {
	standing := &downList{}
	driver := &scriptedDriver{intents: []encounter.TurnIntent{
		encounter.Attack{Target: alice, Action: testMeleeAction},
	}}
	striker := &killerStriker{
		scriptedStriker: &scriptedStriker{kind: encounter.OutcomeStruck},
		standing:        standing,
	}

	enc, err := encounter.NewEncounter(&encounter.SetupInput{
		Field: encounter.FieldInput{
			Canvas:  encounter.CanvasInput{Void: encounter.VoidIsOpaque(), Orientation: encounter.HexesArePointyTop()},
			Regions: []encounter.RegionInput{rectRegion(room1, 0, 0, 10, 10)},
		},
		Members: []encounter.MemberInput{
			{ID: alice, Kind: encounter.KindPlayer, Position: spatial.Position{X: 2, Y: 2}},
			{
				ID: goblin, Kind: encounter.KindMonster, Position: spatial.Position{X: 3, Y: 2},
			},
		},
		Endings: []encounter.EndingInput{{Key: "called", Trigger: encounter.TriggerExternal{}}},
		Capabilities: encounter.Capabilities{
			Sight:        everyoneSeesTheWholeMap{},
			Equipment:    encounter.UnobservedEquipment{},
			HeldStatuses: encounter.UnobservedEquipment{},
			Sheets: sheetFacts{goblin: {SpeedFeet: 30, Actions: []encounter.ActionView{
				{Ref: testMeleeAction, Name: "Shortsword", RangeFeet: 5, Kind: "melee"},
			}, Targeting: "closest"}, alice: {}, bob: {}, billy: {}, carol: {}},
			Participation: standing,
			Initiative:    orderAsGiven{},
			Driver:        driver,
			Actors: encounter.Actors{
				Striker:   striker,
				Mover:     quietMover{},
				Announcer: quietAnnouncer{},
			},
		},
	})
	s.Require().NoError(err)

	et, err := enc.EndTurn(&encounter.EndTurnInput{Member: alice})
	s.Require().NoError(err, "a driven turn that wins the fight must not abort the caller's own EndTurn")
	s.Equal(alice, et.Next,
		"there is no bubble left to name a turn IN; EndTurnOutput.Next reports the caller instead")

	clockOf, err := enc.ClockOf(&encounter.ClockOfInput{Member: alice})
	s.Require().NoError(err)
	s.Equal(encounter.ClockWorld, clockOf.Kind, "the bubble the killing blow ended left nobody still in it")

	beats := s.clockBeats(enc, alice)
	var sawStruck, sawDissolved bool
	for _, b := range beats {
		switch b["beat"] {
		case "struck":
			sawStruck = true
		case "bubble-dissolved":
			sawDissolved = true
			s.Equal("defeat", b["cause"])
		}
	}
	s.True(sawStruck, "the killing blow itself is on the record: %+v", beats)
	s.True(sawDissolved, "and so is the fight it ended: %+v", beats)
}

// killEveryoneStandingDriver attacks the first standing, in-reach seen
// member (Seen is sorted by ID — C8 — so this is deterministic), or closes
// on the nearest standing seen member's own precomputed Path when none is
// yet in reach, or passes when nobody standing remains. The shape a hostile
// monster's own AI takes when a fresh target comes into reach mid-turn — no
// caller-declared script, so the ONLY thing standing between "one attack"
// and "attack everyone available" is this composition's own budget.
type killEveryoneStandingDriver struct {
	action core.Ref
}

func (d killEveryoneStandingDriver) Act(view encounter.MonsterView) (encounter.Decision, error) {
	for _, sm := range view.Seen {
		if sm.Standing && sm.InReach[d.action] {
			return encounter.Decision{Intent: encounter.Attack{Target: sm.ID, Action: d.action}}, nil
		}
	}
	for _, sm := range view.Seen {
		if sm.Standing && len(sm.Path) > 0 {
			return encounter.Decision{Intent: encounter.Move{Path: sm.Path}}, nil
		}
	}
	return encounter.Decision{Intent: encounter.Pass{}}, nil
}

// TestADownedTeammateDoesNotHandTheDrivenMonsterASecondTurn is the RED
// repro for the defect found writing rpg-project#257's two-player proof
// (rpg-toolkit#1205): a driven monster that downs ONE of two players
// WITHOUT deciding the fight (the other still stands) must still get
// exactly the one attack plus speed its own turn is budgeted — never a
// second, undocumented turn.
//
// alice stands adjacent to goblin (in reach at rest); bob stands two cells
// off (one move short of reach). killEveryoneStandingDriver, given the
// chance, attacks whoever it can reach — alice first (Seen's own ID sort),
// then would close on and strike bob too if driveOneMonsterTurn's budget
// ever restarted mid-turn.
//
// Root cause (traced, not guessed): [Encounter.noticeDown], on downing
// alice — the fight not yet decided, bob still standing — calls
// [Encounter.Transfer](alice, ClockWorld) to splice her out. Transfer's
// ClockWorld case unconditionally calls driveIfStillRunning(bubble), whose
// own doc names its actual job: "the departing member may have been
// active; whoever inherited the slot is driven forward if they have no
// player" (rpg-toolkit#1162). alice is NOT the active member here — goblin
// is, mid-Strike, mid-driveOneMonsterTurn, budget not yet spent —
// driveIfStillRunning does not check that, asks bubble.Active(), finds
// goblin (nothing has ended ITS turn), and re-enters driveMonsterTurns: a
// brand-new driveOneMonsterTurn(goblin) call, nested inside the still-
// running outer one, with a completely fresh TurnBudget{AttacksLeft:1,
// MovementFeet:speed}.
//
// killerStriker marks EVERY struck target down unconditionally (its own
// doc), so bob's own strike — if the bug lets it happen — also decides the
// fight and dissolves the bubble; asserted against directly rather than
// inferred, so this test is unambiguous about what "the bug" produced.
func (s *MonsterTurnTestSuite) TestADownedTeammateDoesNotHandTheDrivenMonsterASecondTurn() {
	standing := &downList{}
	driver := killEveryoneStandingDriver{action: testMeleeAction}
	inner := &scriptedStriker{kind: encounter.OutcomeStruck}
	striker := &killerStriker{scriptedStriker: inner, standing: standing}

	enc, err := encounter.NewEncounter(&encounter.SetupInput{
		Field: encounter.FieldInput{
			Canvas:  openAir(),
			Regions: []encounter.RegionInput{rectRegion(room1, 0, 0, 10, 10)},
		},
		Members: []encounter.MemberInput{
			{ID: alice, Kind: encounter.KindPlayer, Position: spatial.Position{X: 5, Y: 5}},
			{ID: bob, Kind: encounter.KindPlayer, Position: spatial.Position{X: 2, Y: 5}},
			{
				ID: goblin, Kind: encounter.KindMonster, Position: spatial.Position{X: 4, Y: 5},
			},
		},
		Endings: []encounter.EndingInput{{Key: "called", Trigger: encounter.TriggerExternal{}}},
		Capabilities: turntest.Wrap(encounter.Capabilities{
			Sight:        everyoneSeesTheWholeMap{},
			Equipment:    encounter.UnobservedEquipment{},
			HeldStatuses: encounter.UnobservedEquipment{},
			Sheets: sheetFacts{goblin: {SpeedFeet: 30, Actions: []encounter.ActionView{
				{Ref: testMeleeAction, Name: "Shortsword", RangeFeet: 5, Kind: "melee"},
			}, Targeting: "closest"}, alice: {}, bob: {}, billy: {}, carol: {}},
			Participation: standing,
			Initiative:    orderAsGiven{},
			Driver:        driver,
			Actors: encounter.Actors{
				Striker:   striker,
				Mover:     quietMover{},
				Announcer: quietAnnouncer{},
			},
		}),
	})
	s.Require().NoError(err)

	// alice's own turn, first in the order (orderAsGiven preserves Members'
	// literal order): nothing to drive, both other members are a player and
	// a not-yet-active monster.
	_, err = enc.EndTurn(&encounter.EndTurnInput{Member: alice})
	s.Require().NoError(err)

	// bob's own turn ends and hands to goblin — driven, entirely inside
	// this one call.
	et, err := enc.EndTurn(&encounter.EndTurnInput{Member: bob})
	s.Require().NoError(err, "a driven turn that downs a teammate without deciding the fight must not abort the caller's own EndTurn")

	// The core claim: exactly one attack. Two IS the bug this test pins RED
	// against.
	s.Require().Len(inner.calls, 1,
		"goblin's own turn is budgeted for exactly one attack — a second Strike call means a second, undocumented turn happened")
	s.Equal(alice, inner.calls[0].Target, "the one attack goblin gets lands on alice — Seen's own ID sort puts her first")

	// bob was never touched: not attacked, not marked down.
	s.NotContains(standing.down, bob, "bob must never be struck by a turn budgeted for one attack against someone already in reach")

	// Movement spent across the WHOLE driven-turn call — including any
	// nested re-entry — must never exceed what ONE turn's own speed
	// affords. A single well-behaved move (one cell, closing on alice's own
	// adjacency needs none) costs at most 5 of goblin's 30 feet here; the
	// bug's own nested budget would spend MORE by restarting movement
	// alongside a second attack it should never have been offered.
	var movedCells int
	for _, b := range s.clockBeats(enc, alice) {
		if b["beat"] == "moved" && b["member"] == string(goblin) {
			movedCells++
		}
	}
	s.LessOrEqual(movedCells*5, 30, "goblin's own turn must not spend more feet than its own 30-foot speed affords")

	// The fight is still running, with bob still in it: alice's down did
	// not decide it, and goblin's own turn — however many attacks it
	// should have gotten — ends normally and hands back to whoever is next.
	clockOf, err := enc.ClockOf(&encounter.ClockOfInput{Member: bob})
	s.Require().NoError(err)
	s.Equal(encounter.ClockTurn, clockOf.Kind, "bob is untouched and the fight he is in must still be running")
	s.Equal(bob, et.Next, "goblin's own turn-ended wraps the two-member order (alice spliced) straight back to bob")
}

// The Routed family (rpg-project ideas/spells/command §5.4). A driver hands
// the encounter a policy and an anchor instead of a path; the encounter routes
// it, walks it, and ends the turn — asked once, whatever happens on the way.

// commandedRef is the cause every routed walk in these tests names. It stands
// in for the compulsion a rulebook would supply; this module never reads it.
var commandedRef = core.Ref{Module: "dnd5e", Type: "conditions", ID: "commanded"}

// routedScene is the hall the Routed tests share: alice at authored [2,2] and
// the goblin four cells east of her at [6,2], on ten-by-ten open floor.
//
// Four cells is the number that makes the assertions readable. The goblin
// pays for six (30 feet), so a Toward route that stops on the ring beside
// alice has declined cells it could afford, and an Away route has room to
// spend the whole budget running.
func routedScene(
	t *testing.T, mover encounter.Mover, standing encounter.Participation, driver encounter.Driver,
) *encounter.Encounter {
	t.Helper()
	enc, err := encounter.NewEncounter(&encounter.SetupInput{
		Field: encounter.FieldInput{
			Canvas:  pointyCanvas(),
			Regions: []encounter.RegionInput{rectRegion(room1, 0, 0, 10, 10)},
		},
		Members: []encounter.MemberInput{
			{ID: alice, Kind: encounter.KindPlayer, Position: spatial.Position{X: 2, Y: 2}},
			{
				ID: goblin, Kind: encounter.KindMonster, Position: spatial.Position{X: 6, Y: 2},
			},
		},
		Endings: []encounter.EndingInput{{Key: "called", Trigger: encounter.TriggerExternal{}}},
		Capabilities: turntest.Wrap(encounter.Capabilities{
			Sight:        everyoneSeesTheWholeMap{},
			Equipment:    encounter.UnobservedEquipment{},
			HeldStatuses: encounter.UnobservedEquipment{},
			Sheets: sheetFacts{goblin: {SpeedFeet: 30, Actions: []encounter.ActionView{
				{Ref: testMeleeAction, Name: "Shortsword", RangeFeet: 5, Kind: "melee"},
			}, Targeting: "closest"}, alice: {}, bob: {}, billy: {}, carol: {}},
			Participation: standing,
			Initiative:    orderAsGiven{},
			Driver:        driver,
			Actors: encounter.Actors{
				Striker:   passStriker{},
				Mover:     mover,
				Announcer: quietAnnouncer{},
			},
		}),
	})
	require.NoError(t, err)
	return enc
}

// routedDriver is a driver that answers one Routed intent and then, if it is
// ever asked again, Pass — so a test can tell "asked once" from "asked twice
// and said nothing the second time".
func routedDriver(policy encounter.MovePolicy, anchor encounter.MemberID) *scriptedDriver {
	return &scriptedDriver{intents: []encounter.TurnIntent{
		encounter.Routed{Policy: policy, Anchor: anchor, Cause: commandedRef, Kind: encounter.MoveCompelled},
	}}
}

// movedBeatsOf reads every movement beat one audience saw, decoded.
func movedBeatsOf(t *testing.T, enc *encounter.Encounter, audience encounter.MemberID) []map[string]any {
	t.Helper()
	var moved []map[string]any
	for _, beat := range storyBeats(t, enc, audience) {
		if beat["beat"] == "moved" {
			moved = append(moved, beat)
		}
	}
	return moved
}

// positionOfMember reads one member's cell through the public roster.
func positionOfMember(t *testing.T, enc *encounter.Encounter, id encounter.MemberID) spatial.Position {
	t.Helper()
	members, err := enc.Members()
	require.NoError(t, err)
	for _, m := range members {
		if m.ID == id {
			return m.Position
		}
	}
	require.Failf(t, "not placed", "member %q has no cell", id)
	return spatial.Position{}
}

// TestARoutedWalkIsAnnouncedAsWalkingAndNamesWhatRoutedIt.
//
// The two things every cell of a compelled walk tells the [Mover], and the
// ruling of this slice is the second one: the kind is COMPELLED. A commanded
// creature is WALKING, under somebody else's orders, so its steps provoke
// exactly as its own would — the ghoul that obeys "approach" is struck on the
// way in. Being compelled is not being shoved, and displaced is what a
// directive names when a creature is MOVED rather than moving (rpg-project#825).
//
// Design §5.4's first prose said the flag was set; §5.3's own table gives
// Approach and Flee Provokes:true, and Direct maps forced = !Provokes. The
// design record carries the correction. This is the test that makes it real,
// because a route that announced forced=true would look identical from every
// other seam.
func TestARoutedWalkIsAnnouncedAsWalkingAndNamesWhatRoutedIt(t *testing.T) {
	mover := &recordingMover{}
	driver := routedDriver(encounter.MoveToward, alice)
	enc := routedScene(t, mover, &downList{}, driver)

	_, err := enc.EndTurn(&encounter.EndTurnInput{Member: alice})
	require.NoError(t, err)

	require.NotEmpty(t, mover.calls, "the walk announced its cells")
	for i, step := range mover.calls {
		require.Equal(t, encounter.MoveCompelled, step.Kind, "step %d: a compelled creature walks, and walking provokes", i)
		require.Equal(t, commandedRef, step.Cause, "step %d: and every step says what routed it", i)
	}
}

// TestRoutedTowardWalksTheRouteAndEndsTheTurnAskedOnce is the intent in one
// scene: the driver names a policy and an anchor, the encounter finds the
// cells, walks them, and the turn is over — one Act call for the whole turn,
// which is what terminal means.
func TestRoutedTowardWalksTheRouteAndEndsTheTurnAskedOnce(t *testing.T) {
	driver := routedDriver(encounter.MoveToward, alice)
	enc := routedScene(t, quietMover{}, &downList{}, driver)

	out, err := enc.EndTurn(&encounter.EndTurnInput{Member: alice})
	require.NoError(t, err)

	require.Len(t, driver.calls, 1, "the brain is asked once for the whole compelled turn")
	require.Equal(t, alice, out.Next, "the turn came back to the player")
	require.Equal(t, cellAt(3, 2), positionOfMember(t, enc, goblin),
		"it stopped on the ring beside alice, not on her")

	moved := movedBeatsOf(t, enc, alice)
	require.Len(t, moved, 3, "three cells of the four between them")
	for _, beat := range moved {
		require.Equal(t, commandedRef.String(), beat["cause"], "every cell says what routed it")
		require.NotContains(t, beat, "forced", "a commanded creature walks rather than being displaced")
	}
	require.True(t, turnEndedFor(t, enc, goblin), "and the walk ended the turn")
}

// TestRoutedAwayWalksTheRouteAndEndsTheTurnAskedOnce is the same shape with
// the other policy, so neither passes by being the only one wired up.
func TestRoutedAwayWalksTheRouteAndEndsTheTurnAskedOnce(t *testing.T) {
	driver := routedDriver(encounter.MoveAway, alice)
	enc := routedScene(t, quietMover{}, &downList{}, driver)

	start := positionOfMember(t, enc, goblin)
	_, err := enc.EndTurn(&encounter.EndTurnInput{Member: alice})
	require.NoError(t, err)

	require.Len(t, driver.calls, 1)
	end := positionOfMember(t, enc, goblin)
	require.Greater(t, enc.Distance(cellAt(2, 2), end), enc.Distance(cellAt(2, 2), start),
		"it ran, and it ran away")
	require.NotEmpty(t, movedBeatsOf(t, enc, alice))
	require.True(t, turnEndedFor(t, enc, goblin))
}

// TestARoutedTurnIsBoundedByItsOwnMovement pins that the route is asked for
// the TURN's budget rather than an unbounded one: a slow creature closes as
// far as its speed pays for and the turn ends there.
func TestARoutedTurnIsBoundedByItsOwnMovement(t *testing.T) {
	driver := routedDriver(encounter.MoveToward, alice)
	enc, err := encounter.NewEncounter(&encounter.SetupInput{
		Field: encounter.FieldInput{
			Canvas:  pointyCanvas(),
			Regions: []encounter.RegionInput{rectRegion(room1, 0, 0, 10, 10)},
		},
		Members: []encounter.MemberInput{
			{ID: alice, Kind: encounter.KindPlayer, Position: spatial.Position{X: 2, Y: 2}},
			{
				ID: goblin, Kind: encounter.KindMonster, Position: spatial.Position{X: 6, Y: 2},
			},
		},
		Endings: []encounter.EndingInput{{Key: "called", Trigger: encounter.TriggerExternal{}}},
		Capabilities: encounter.Capabilities{
			Sight:         everyoneSeesTheWholeMap{},
			Equipment:     encounter.UnobservedEquipment{},
			HeldStatuses:  encounter.UnobservedEquipment{},
			Sheets:        sheetFacts{goblin: {SpeedFeet: 5, Targeting: "closest"}, alice: {}, bob: {}, billy: {}, carol: {}},
			Participation: &downList{},
			Initiative:    orderAsGiven{},
			Driver:        driver,
			Actors: encounter.Actors{
				Striker:   passStriker{},
				Mover:     quietMover{},
				Announcer: quietAnnouncer{},
			},
		},
	})
	require.NoError(t, err)

	_, err = enc.EndTurn(&encounter.EndTurnInput{Member: alice})
	require.NoError(t, err)

	require.Len(t, movedBeatsOf(t, enc, alice), 1, "one cell is what five feet pays for")
	require.Equal(t, cellAt(5, 2), positionOfMember(t, enc, goblin))
	require.True(t, turnEndedFor(t, enc, goblin), "and the turn is over anyway")
}

// TestARoutedIntentWithNowhereToGoStillEndsTheTurn: the anchor is the mover
// themself, so the route is empty. Nothing moved, nobody is asked again, and
// the turn is over — obedience with no cells in it.
func TestARoutedIntentWithNowhereToGoStillEndsTheTurn(t *testing.T) {
	driver := routedDriver(encounter.MoveToward, goblin)
	enc := routedScene(t, quietMover{}, &downList{}, driver)

	out, err := enc.EndTurn(&encounter.EndTurnInput{Member: alice})
	require.NoError(t, err)

	require.Len(t, driver.calls, 1)
	require.Empty(t, movedBeatsOf(t, enc, alice), "an empty route walks no cells")
	require.Equal(t, cellAt(6, 2), positionOfMember(t, enc, goblin))
	require.True(t, turnEndedFor(t, enc, goblin))
	require.Equal(t, alice, out.Next)
}

// TestARoutedIntentNamingNobodyEndsTheTurn is the ErrBadIntent half: an anchor
// who is not on the map is a driver chasing a ghost, which is a bad decision
// rather than a malfunction — this member's turn simply ends and the caller's
// own verb still succeeds.
func TestARoutedIntentNamingNobodyEndsTheTurn(t *testing.T) {
	driver := &scriptedDriver{intents: []encounter.TurnIntent{
		encounter.Routed{Policy: encounter.MoveToward, Anchor: "nobody", Cause: commandedRef},
	}}
	enc := routedScene(t, quietMover{}, &downList{}, driver)

	out, err := enc.EndTurn(&encounter.EndTurnInput{Member: alice})
	require.NoError(t, err, "a bad decision does not cost the caller their verb")

	require.Empty(t, movedBeatsOf(t, enc, alice))
	require.Equal(t, cellAt(6, 2), positionOfMember(t, enc, goblin))
	require.True(t, turnEndedFor(t, enc, goblin))
	require.Equal(t, alice, out.Next)
}

// TestARoutedIntentNamingNoCauseIsRefused is the other half of that line: a
// walk nobody can narrate is malformed, not a decision, so it aborts the
// caller's verb exactly as an intent type nobody wrote does.
func TestARoutedIntentNamingNoCauseIsRefused(t *testing.T) {
	driver := &scriptedDriver{intents: []encounter.TurnIntent{
		encounter.Routed{Policy: encounter.MoveToward, Anchor: alice},
	}}
	enc := routedScene(t, quietMover{}, &downList{}, driver)

	_, err := enc.EndTurn(&encounter.EndTurnInput{Member: alice})
	require.ErrorIs(t, err, encounter.ErrNoCause)
	require.Equal(t, cellAt(6, 2), positionOfMember(t, enc, goblin), "a refused intent moves nobody")
}

// TestARoutedIntentNamingAnUnsupportedPolicyIsRefused: the same class of
// malformed intent, on the other field.
func TestARoutedIntentNamingAnUnsupportedPolicyIsRefused(t *testing.T) {
	driver := &scriptedDriver{intents: []encounter.TurnIntent{
		encounter.Routed{Policy: "sideways", Anchor: alice, Cause: commandedRef},
	}}
	enc := routedScene(t, quietMover{}, &downList{}, driver)

	_, err := enc.EndTurn(&encounter.EndTurnInput{Member: alice})
	require.ErrorIs(t, err, encounter.ErrUnsupportedPolicy)
}

// Fog must fade both public sight and the monster's current targeting facts.
// A later persisted position must not replace the location remembered before fog.
func (s *MonsterTurnTestSuite) TestFogKeepsMovedTargetAtLastKnownLocation() {
	driver := &scriptedDriver{}
	enc := s.adjacentSkeletonEncounter(driver, &scriptedStriker{kind: encounter.OutcomeMissed})
	s.Require().NoError(enc.AddSightArea(&encounter.SightAreaInput{
		ID: "fog", SourceID: "caster", Center: cellAt(3, 2), RadiusFeet: 20,
	}))
	s.Require().NoError(enc.RefreshPerception())
	holding := requireHolding(s.T(), enc, goblin, alice)
	requireKnownLocation(s.T(), holding.Payload, cellAt(2, 2))
	data := enc.ToData()
	for i := range data.Members {
		if data.Members[i].ID == alice {
			moved := cellAt(1, 2)
			data.Members[i].Cell = &encounter.PositionData{X: moved.X, Y: moved.Y}
		}
	}
	enc = s.loadEncounterData(data, adjacentSkeletonSheets, driver)
	s.Require().NoError(enc.RefreshPerception())
	_, err := enc.EndTurn(&encounter.EndTurnInput{Member: alice})
	s.Require().NoError(err)
	s.Require().Len(driver.calls, 1)
	s.Empty(driver.calls[0].Seen, "fog must withhold the live position from AI")
	s.Require().Len(driver.calls[0].Remembered, 1)
	s.Equal(cellAt(2, 2), driver.calls[0].Remembered[0].Position)
	removed, err := enc.RemoveSightArea(&encounter.RemoveSightAreaInput{SourceID: "caster"})
	s.Require().NoError(err)
	s.True(removed)
	s.Require().NoError(enc.RefreshPerception())
	requireKnownLocation(s.T(), requireHolding(s.T(), enc, goblin, alice).Payload, cellAt(1, 2))
}
