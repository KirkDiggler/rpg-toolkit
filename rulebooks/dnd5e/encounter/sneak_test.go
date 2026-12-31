// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter_test

// sneak_test.go is SNEAKING's focused cases (rpg-project#606, rpg-toolkit#1020;
// design R6–R12): the mode verb and its refusals, the plain-view refusal and
// the declaration's beat (R10 as amended by R11, rpg-project#768),
// one roll per entry, suppression through the real sight pass, the ghost a won
// roll leaves, and every verb that shows the sneaker.
//
// THE SCENE. Two rooms, room-a west and room-b east, joined by one open
// doorway at row 5 (twoRoomWall, twoRoomDoor). The rogue starts deep in
// room-a, out of everybody's sight. The knight stands in room-b with a
// four-cell sight, so its zone reaches the doorway's east cell and no
// further west: the doorway's far side is the crossing.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/mind/perception"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

const (
	sneakRogue  = encounter.MemberID("rogue")
	sneakKnight = encounter.MemberID("knight")
	sneakCook   = encounter.MemberID("cook")
	sneakSentry = encounter.MemberID("sentry")
	// sneakDeaf is a watcher whose sheet supplies no passive Perception.
	sneakDeaf = encounter.MemberID("deaf")
	// sneakBard is a second player, already fighting the knight.
	sneakBard = encounter.MemberID("bard")
	// sneakOnlooker stands beside the rogue and supplies no passive
	// Perception: it judges no sneak, so a declaration in its sight is not
	// refused (R10 as amended by R11), and it sees the sneaker by ordinary
	// sight throughout — the witness a beaten watcher is held against.
	sneakOnlooker = encounter.MemberID("onlooker")
)

// The knight sees four cells; the rogue sees everything.
const sneakKnightSight = 4

// offsetOf is an authored [col, row]: the frame a MemberInput's position is
// given in. Every cell a verb answers is the axial [cellAt].
func offsetOf(col, row int) spatial.Position {
	return spatial.Position{X: float64(col), Y: float64(row)}
}

var (
	// sneakOutside is the doorway's west cell: five cells from the knight,
	// one outside its zone.
	sneakOutside = cellAt(9, 5)
	// sneakInside is the doorway's east cell: four cells from the knight,
	// the first cell of its zone a walk from the west enters.
	sneakInside = cellAt(10, 5)
	// sneakKnightAt is where the knight stands.
	sneakKnightAt = cellAt(14, 5)
)

// scriptedStealth is a CheckResolver whose automatic rolls answer from a
// script, one verdict per call, and that records what it was asked. An
// unscripted call is an error, so a roll nobody expected fails the scene.
type scriptedStealth struct {
	script []bool
	asked  []encounter.ResolveCheckInput
	err    error
	// dimmed is what every verdict answers as [encounter.ResolveCheckOutput.Dimmed].
	dimmed *encounter.Dimmed
}

// ResolveCheck is never asked by these scenes.
func (r *scriptedStealth) ResolveCheck(*encounter.ResolveCheckInput) (*encounter.ResolveCheckOutput, error) {
	return nil, errors.New("sneak scene: no explicit check is made")
}

// ResolveDiscoveryCheck answers the next scripted verdict.
func (r *scriptedStealth) ResolveDiscoveryCheck(in *encounter.ResolveCheckInput) (*encounter.ResolveCheckOutput, error) {
	r.asked = append(r.asked, *in)
	if r.err != nil {
		return nil, r.err
	}
	if len(r.script) == 0 {
		return nil, fmt.Errorf("sneak scene: roll %d was not scripted", len(r.asked))
	}
	beaten := r.script[0]
	r.script = r.script[1:]
	total := map[bool]int{true: 22, false: 9}[beaten]

	return &encounter.ResolveCheckOutput{Beaten: beaten, Applied: in.Approaches[0], Total: total, Dimmed: r.dimmed}, nil
}

// sneakSight is a per-member sight list that counts how often it is asked:
// a refresh asks it, so a call that asks nothing refreshed nothing.
type sneakSight struct {
	reach map[encounter.MemberID]int
	calls int
}

func (c *sneakSight) Sight(members []encounter.MemberID) (map[encounter.MemberID]int, error) {
	c.calls++
	out := make(map[encounter.MemberID]int, len(members))
	for _, id := range members {
		out[id] = unlimitedSight
		if cells, ok := c.reach[id]; ok {
			out[id] = cells
		}
	}

	return out, nil
}

// Veils answers that no place veils sight: the scene's places are thin
// smoke, which a watcher sees through, so a Notice naming one is the only
// thing it changes.
func (c *sneakSight) Veils(_ []encounter.MemberID, places []string) (map[string]encounter.PlaceVeil, error) {
	out := make(map[string]encounter.PlaceVeil, len(places))
	for _, id := range places {
		out[id] = encounter.PlaceVeil{}
	}

	return out, nil
}

// sneakOptions shapes one scene.
type sneakOptions struct {
	// extra members beyond the rogue and the knight.
	extra []encounter.MemberInput
	// knightTable is the knight's table; nil stands it still.
	knightTable encounter.Table
	// knightSpeed is the knight's speed in feet.
	knightSpeed int
	// reset is the knight's re-arm distance in cells.
	reset int
	// rogueSight bounds the rogue's sight; zero is unlimited.
	rogueSight int
	// noResolver installs no CheckResolver at all.
	noResolver bool
	// noKnight leaves the knight out.
	noKnight bool
	// knightSight overrides the knight's four cells.
	knightSight int
	// sideDoor opens the wall a second time at row 6, with a SHUT door
	// standing in it.
	sideDoor bool
	// knightOptions are lines the knight can be spoken to with.
	knightOptions []encounter.Option
}

// sneakSideDoor is the shut door at row 6, beside the doorway.
const sneakSideDoor = encounter.DoorID("side-door")

type SneakSuite struct {
	suite.Suite
	enc     *encounter.Encounter
	stealth *scriptedStealth
	sight   *sneakSight
	caps    encounter.Capabilities
	setupIn *encounter.SetupInput
}

func TestSneakSuite(t *testing.T) { suite.Run(t, new(SneakSuite)) }

// open builds the scene.
func (s *SneakSuite) open(opts sneakOptions, script ...bool) {
	s.stealth = &scriptedStealth{script: script}
	s.sight = &sneakSight{reach: map[encounter.MemberID]int{sneakKnight: sneakKnightSight, sneakSentry: sneakKnightSight, sneakDeaf: sneakKnightSight}}
	if opts.rogueSight > 0 {
		s.sight.reach[sneakRogue] = opts.rogueSight
	}
	if opts.knightSight > 0 {
		s.sight.reach[sneakKnight] = opts.knightSight
	}
	walls, doors := twoRoomWall(), []encounter.DoorInput{twoRoomDoor}
	if opts.sideDoor {
		walls = squareSeamWall(9, 10, 5, 6)
		doors = append(doors, encounter.DoorInput{
			ID: sneakSideDoor, Edges: []encounter.DoorEdge{{From: cellAt(9, 6), To: cellAt(10, 6)}}, State: encounter.DoorIsClosed(),
		})
	}
	members := []encounter.MemberInput{{ID: sneakRogue, Kind: encounter.KindPlayer, Position: offsetOf(4, 5)}}
	if !opts.noKnight {
		members = append(members, encounter.MemberInput{
			ID: sneakKnight, Kind: encounter.KindMonster, Position: offsetOf(14, 5), Behaviors: ordinaryBehavior(opts.knightTable),
			Options: opts.knightOptions,
		})
	}
	members = append(members, opts.extra...)
	sheets := sheetFacts{
		sneakRogue:    {SpeedFeet: 30, PassivePerception: 12},
		sneakKnight:   {SpeedFeet: opts.knightSpeed, PassivePerception: 10, WatchResetCells: opts.reset},
		sneakCook:     {PassivePerception: 9},
		sneakSentry:   {PassivePerception: 14},
		sneakDeaf:     {},
		sneakBard:     {SpeedFeet: 30, PassivePerception: 11},
		sneakOnlooker: {},
	}
	s.caps = encounter.Capabilities{
		Sight:         s.sight,
		Equipment:     encounter.UnobservedEquipment{},
		HeldStatuses:  encounter.UnobservedEquipment{},
		Sheets:        sheets,
		Participation: everyoneStanding{},
		Initiative:    orderAsGiven{},
		Driver:        tableDriver(),
		Roller:        rollsLowest{},
		Actors: encounter.Actors{
			Striker:   passStriker{},
			Mover:     quietMover{},
			Announcer: quietAnnouncer{},
		},
	}
	if !opts.noResolver {
		s.caps.CheckResolver = s.stealth
	}
	s.setupIn = &encounter.SetupInput{
		Field: encounter.FieldInput{
			Canvas:  encounter.CanvasInput{Void: encounter.VoidIsOpaque(), Orientation: encounter.HexesArePointyTop()},
			Regions: []encounter.RegionInput{rectRegion("room-a", 0, 0, 10, 10), rectRegion("room-b", 10, 0, 10, 10)},
			Walls:   walls,
			Doors:   doors,
		},
		Members:      members,
		Endings:      []encounter.EndingInput{{Key: "withdrawn", Trigger: encounter.TriggerExternal{}}},
		Retention:    encounter.RetentionUnbounded,
		Capabilities: s.caps,
	}
	enc, err := encounter.NewEncounter(s.setupIn)
	s.Require().NoError(err)
	s.enc = enc
}

// sneak declares the rogue's mode.
func (s *SneakSuite) sneak(on bool) *encounter.SetSneakingOutput {
	out, err := s.enc.SetSneaking(&encounter.SetSneakingInput{Member: sneakRogue, Sneaking: on})
	s.Require().NoError(err)
	s.Equal(on, out.Sneaking)

	return out
}

// walkTo steps the rogue along the pathfinder's route to a cell.
func (s *SneakSuite) walkTo(to spatial.Position) {
	route, err := s.enc.Route(encounter.RouteInput{Mover: sneakRogue, Policy: encounter.MoveToward, Anchor: to, Budget: 40})
	s.Require().NoError(err)
	path := route.Path
	if len(path) == 0 || path[len(path)-1] != to {
		path = append(path, to)
	}
	for _, cell := range path {
		if s.at(sneakRogue) == cell {
			continue
		}
		_, err := s.enc.Step(&encounter.StepInput{Member: sneakRogue, To: cell})
		s.Require().NoError(err, "the rogue steps to %v", cell)
	}
}

// at is where a member stands.
func (s *SneakSuite) at(id encounter.MemberID) spatial.Position {
	members, err := s.enc.Members()
	s.Require().NoError(err)
	for _, m := range members {
		if m.ID == id {
			return m.Position
		}
	}
	s.FailNow("not in the run", "%s", id)

	return spatial.Position{}
}

// holding is observer's sight holding of subject, or nil.
func (s *SneakSuite) holding(observer, subject encounter.MemberID) *perception.Holding {
	held, err := s.enc.View(&encounter.ViewInput{Member: observer})
	s.Require().NoError(err)
	for i := range held {
		if held[i].Channel == perception.Sight && encounter.MemberID(held[i].Subject) == subject {
			return &held[i]
		}
	}

	return nil
}

// seesLive reports whether observer holds subject live now.
func (s *SneakSuite) seesLive(observer, subject encounter.MemberID) bool {
	h := s.holding(observer, subject)
	return h != nil && len(h.CurrentVia) > 0
}

// snuck is every snuck beat a member's story holds, decoded.
func (s *SneakSuite) snuck(audience encounter.MemberID) []map[string]any {
	story, err := s.enc.Story(&encounter.StoryInput{Audience: audience})
	s.Require().NoError(err)
	var out []map[string]any
	for _, entry := range story {
		var body map[string]any
		s.Require().NoError(json.Unmarshal(entry.Payload, &body))
		if body["beat"] == encounter.BeatSnuck {
			out = append(out, body)
		}
	}

	return out
}

// storyLen is how many beats the whole story holds.
func (s *SneakSuite) storyLen() int {
	story, err := s.enc.Story(&encounter.StoryInput{Audience: sneakRogue})
	s.Require().NoError(err)

	return len(story)
}

// verdict is the rogue's stored verdict against a watcher.
func (s *SneakSuite) verdict(watcher encounter.MemberID) (encounter.SneakVerdictData, bool) {
	v, ok := s.enc.ToData().SneakVerdicts[sneakRogue][watcher]
	return v, ok
}

// inFight reports whether the rogue is on a turn clock.
func (s *SneakSuite) inFight() bool {
	on, err := s.enc.ClockOf(&encounter.ClockOfInput{Member: sneakRogue})
	s.Require().NoError(err)

	return on.Kind == encounter.ClockTurn
}

// cook is the civil cook in room-a, beside the rogue's start.
func cook() encounter.MemberInput {
	return encounter.MemberInput{ID: sneakCook, Kind: encounter.KindWorld, Position: offsetOf(3, 5),
		Options: []encounter.Option{{ID: "hello", Say: "Hello.", Check: []encounter.CheckApproach{{Ability: "persuasion", DC: 10}}}}}
}

// onlooker is [sneakOnlooker] where the cook stands, with the cook's line.
func onlooker() encounter.MemberInput {
	in := cook()
	in.ID = sneakOnlooker

	return in
}

// TestRefusals: the mode is a player's, declared in free roam, on an open run
// whose resolver can roll it.
func (s *SneakSuite) TestRefusals() {
	s.open(sneakOptions{})
	_, err := s.enc.SetSneaking(nil)
	s.ErrorIs(err, encounter.ErrNilInput)
	_, err = s.enc.SetSneaking(&encounter.SetSneakingInput{Member: sneakKnight, Sneaking: true})
	s.ErrorIs(err, encounter.ErrNotMember, "a monster never sneaks")
	_, err = s.enc.SetSneaking(&encounter.SetSneakingInput{Member: "nobody", Sneaking: true})
	s.ErrorIs(err, encounter.ErrNotMember)

	s.Run("in a fight", func() {
		s.open(sneakOptions{})
		s.walkTo(sneakInside)
		s.Require().True(s.inFight(), "the rogue walked into the knight's sight")
		_, err := s.enc.SetSneaking(&encounter.SetSneakingInput{Member: sneakRogue, Sneaking: true})
		s.ErrorIs(err, encounter.ErrInBubble)
	})
	s.Run("closed", func() {
		s.open(sneakOptions{})
		_, err := s.enc.End(&encounter.EndInput{Ending: "withdrawn"})
		s.Require().NoError(err)
		_, err = s.enc.SetSneaking(&encounter.SetSneakingInput{Member: sneakRogue, Sneaking: true})
		s.ErrorIs(err, encounter.ErrClosed)
	})
	s.Run("no resolver", func() {
		s.open(sneakOptions{noResolver: true})
		_, err := s.enc.SetSneaking(&encounter.SetSneakingInput{Member: sneakRogue, Sneaking: true})
		s.ErrorIs(err, encounter.ErrNoCheckResolver)
		s.False(s.enc.Sneaking(sneakRogue))
	})
}

// TestDeclaringInPlainViewIsRefused: the cook sees the rogue when the rogue
// declares, so the declaration is refused with ErrSeen naming the cook (R10
// as amended by R11): the mode does not change, nothing is rolled, nothing
// is written, no verdict is held, and the cook still sees the rogue.
func (s *SneakSuite) TestDeclaringInPlainViewIsRefused() {
	s.open(sneakOptions{extra: []encounter.MemberInput{cook()}})
	s.Require().True(s.seesLive(sneakCook, sneakRogue))
	next := s.enc.ToData().Log.NextSeq

	out, err := s.enc.SetSneaking(&encounter.SetSneakingInput{Member: sneakRogue, Sneaking: true})
	s.ErrorIs(err, encounter.ErrSeen)
	s.ErrorContains(err, string(sneakCook), "the refusal names who sees the rogue")
	s.NotContains(err.Error(), string(sneakKnight), "and not a watcher that does not")
	var seen *encounter.SeenError
	s.Require().ErrorAs(err, &seen, "the watchers arrive as a type, not only as text")
	s.Equal([]encounter.MemberID{sneakCook}, seen.Watchers)
	s.Equal(fmt.Sprintf("set sneaking %q: seen by [%s]: %v", sneakRogue, sneakCook, encounter.ErrSeen), err.Error(),
		"the text is unchanged")
	s.Nil(out)

	s.False(s.enc.Sneaking(sneakRogue), "the mode did not change")
	s.Empty(s.stealth.asked, "nothing rolled")
	s.Equal(next, s.enc.ToData().Log.NextSeq, "nothing written")
	s.Nil(s.enc.ToData().SneakVerdicts, "no verdict held")
	s.True(s.seesLive(sneakCook, sneakRogue), "the cook still sees the rogue")
}

// TestAnAcceptedDeclarationIsOnTheRecord: unseen, the rogue's declaration is
// accepted and appends a `sneaking` beat {member, on: true}, the call's
// first beat (before the refresh's); declaring it off appends {on: false}.
func (s *SneakSuite) TestAnAcceptedDeclarationIsOnTheRecord() {
	s.open(sneakOptions{})
	s.Require().False(s.seesLive(sneakKnight, sneakRogue), "precondition: nobody sees the rogue")

	for _, on := range []bool{true, false} {
		next := s.enc.ToData().Log.NextSeq
		s.sneak(on)
		entries := recordEntries(s.T(), s.enc, next)
		s.Require().NotEmpty(entries, "on=%v wrote a beat", on)
		first := entries[0]
		var body map[string]any
		s.Require().NoError(json.Unmarshal(first.Payload, &body))
		s.Equal(map[string]any{"beat": encounter.BeatSneaking, "member": string(sneakRogue), "on": on}, body,
			"on=%v: the declaration's first beat is the sneaking beat", on)
		s.Equal(encounter.BeatSneaking, first.Tags["tag"])
		s.Equal([]core.EntityID{core.EntityID(sneakRogue)}, first.Audience, "the mover's own beat")
	}
}

// TestDeclaringOffIsOnTheRecordWherever: off is never refused — in a zone,
// in plain view — and always writes its beat.
func (s *SneakSuite) TestDeclaringOffIsOnTheRecordWherever() {
	s.open(sneakOptions{}, true)
	s.sneak(true)
	s.walkTo(sneakInside)
	s.Require().Len(s.stealth.asked, 1, "precondition: the crossing rolled")
	before := s.countSneakingBeats()
	s.sneak(false)
	s.Equal(before+1, s.countSneakingBeats(), "off inside the knight's zone is written")
}

// countSneakingBeats is how many `sneaking` beats the record holds.
func (s *SneakSuite) countSneakingBeats() int {
	n := 0
	for _, e := range s.enc.ToData().Log.Entries {
		if e.Tags["tag"] == encounter.BeatSneaking {
			n++
		}
	}

	return n
}

// TestDeclaringTheModeHeldIsANoOp: on while on, and off while off, rolls
// nothing, re-arms nothing, refreshes nothing and writes no beat.
func (s *SneakSuite) TestDeclaringTheModeHeldIsANoOp() {
	s.open(sneakOptions{extra: []encounter.MemberInput{onlooker()}})
	calls, beats := s.sight.calls, s.storyLen()
	out := s.sneak(false)
	s.Nil(out.IntelDeltas)
	s.Equal(calls, s.sight.calls, "off while off runs no refresh")
	s.Equal(beats, s.storyLen())

	s.sneak(true)
	before := s.enc.ToData().SneakVerdicts
	calls, beats = s.sight.calls, s.storyLen()
	out = s.sneak(true)
	s.Nil(out.IntelDeltas)
	s.Nil(out.Formed)
	s.Equal(calls, s.sight.calls, "on while on runs no refresh")
	s.Equal(beats, s.storyLen(), "and writes no beat")
	s.Equal(before, s.enc.ToData().SneakVerdicts, "and changes no verdict")
	s.Empty(s.stealth.asked)
}

// TestAWonRollKeepsTheRogueUnseen: one roll on the crossing, through the real
// sight pass: the knight's percept never gains the rogue, no fight forms, and
// the beat goes to the rogue alone and names the knight the rogue sees.
func (s *SneakSuite) TestAWonRollKeepsTheRogueUnseen() {
	s.open(sneakOptions{}, true)
	s.sneak(true)
	s.walkTo(sneakOutside)
	s.Empty(s.stealth.asked, "outside the zone nothing rolls")

	s.walkTo(sneakInside)
	s.Require().Len(s.stealth.asked, 1, "the crossing rolls once")
	s.Equal(sneakRogue, s.stealth.asked[0].Member)
	s.Equal([]encounter.CheckApproach{{Ability: "stealth", DC: 10}}, s.stealth.asked[0].Approaches,
		"the rogue's Stealth against the knight's passive Perception")
	s.Nil(s.holding(sneakKnight, sneakRogue), "the knight's percept never gained the rogue")
	s.False(s.inFight())

	beats := s.snuck(sneakRogue)
	s.Require().Len(beats, 1)
	s.Equal(string(sneakRogue), beats[0]["member"])
	s.Equal(string(sneakKnight), beats[0]["watcher"], "the rogue sees the knight, so the beat names it")
	s.Equal(float64(10), beats[0]["dc"])
	s.Equal(float64(22), beats[0]["total"])
	s.Equal(true, beats[0]["beaten"])
	s.Empty(s.snuck(sneakKnight), "the beat is the rogue's alone")

	// Deeper in: still one roll.
	s.walkTo(cellAt(11, 5))
	s.Len(s.stealth.asked, 1, "a walk through one zone rolls once")
	s.Nil(s.holding(sneakKnight, sneakRogue))
	s.False(s.inFight())
}

// TestALostRollFormsTheFightAtFullSpeed: a loss lets the knight see the rogue,
// today's contact law forms the fight, and formation ends the mode and its
// verdicts before the first turn reads the rogue's speed.
func (s *SneakSuite) TestALostRollFormsTheFightAtFullSpeed() {
	s.open(sneakOptions{}, false)
	s.sneak(true)
	s.walkTo(sneakInside)
	s.Require().Len(s.stealth.asked, 1)
	s.True(s.seesLive(sneakKnight, sneakRogue))
	s.True(s.inFight())
	s.False(s.enc.Sneaking(sneakRogue), "formation ended the mode")
	s.Nil(s.enc.ToData().SneakVerdicts, "and every verdict with it")
}

// TestDeclaringOffInsideAZoneIsSeenAtOnce: after a won roll, declaring the
// mode off in the knight's zone makes the knight hold the rogue in the same
// call, and that sighting forms the fight.
func (s *SneakSuite) TestDeclaringOffInsideAZoneIsSeenAtOnce() {
	s.open(sneakOptions{}, true)
	s.sneak(true)
	s.walkTo(sneakInside)
	s.Require().Nil(s.holding(sneakKnight, sneakRogue))

	out := s.sneak(false)
	s.True(s.seesLive(sneakKnight, sneakRogue), "the refresh in the same call")
	s.NotNil(out.Formed, "the sighting the declaration caused forms the fight")
	s.Nil(s.enc.ToData().SneakVerdicts)
}

// TestANonSneakerIsSeenAsBefore: the same doorway without the mode is seen
// exactly as today, and nothing rolls (R2).
func (s *SneakSuite) TestANonSneakerIsSeenAsBefore() {
	s.open(sneakOptions{})
	s.walkTo(sneakInside)
	s.Empty(s.stealth.asked)
	s.True(s.seesLive(sneakKnight, sneakRogue))
	s.True(s.inFight())
}

// TestAWonRollKeepsTheGhost: a watcher that saw the rogue before and holds a
// memory of it keeps that ghost through a won roll — never removed, never
// refreshed (R11).
func (s *SneakSuite) TestAWonRollKeepsTheGhost() {
	sentry := encounter.MemberInput{ID: sneakSentry, Kind: encounter.KindWorld, Position: offsetOf(14, 5)}
	s.open(sneakOptions{noKnight: true, extra: []encounter.MemberInput{sentry}}, true)
	s.walkTo(sneakInside)
	s.Require().True(s.seesLive(sneakSentry, sneakRogue), "the civil sentry sees the rogue in the doorway")
	s.walkTo(cellAt(7, 5))
	ghost := s.holding(sneakSentry, sneakRogue)
	s.Require().NotNil(ghost)
	s.Require().Empty(ghost.CurrentVia, "out of its sight, the sentry holds a ghost")

	s.sneak(true)
	s.walkTo(cellAt(11, 5))
	s.Require().Len(s.stealth.asked, 1)
	after := s.holding(sneakSentry, sneakRogue)
	s.Require().NotNil(after, "the ghost is kept, not erased")
	s.Empty(after.CurrentVia, "and stays a ghost")
	s.Equal(ghost.Payload, after.Payload, "at the last position it saw")
	s.Equal(ghost.Observed, after.Observed)
}

// TestAPacingZoneEdgeRollsOnce: the knight paces one cell back and forth, so
// its zone's edge sweeps over the still rogue every other round. The first
// sweep rolls; the rest do not, until the rogue stands the re-arm distance
// away and comes back.
func (s *SneakSuite) TestAPacingZoneEdgeRollsOnce() {
	pace := encounter.Table{encounter.AnswerTime: {
		// A three-cell loop: the knight's cell, one west (four cells from
		// the doorway's west cell, inside the zone's reach of it), and one
		// north-east of that, back out of reach.
		{Weight: 1, Toward: &encounter.Selector{Path: []spatial.Position{
			sneakKnightAt, {X: sneakKnightAt.X - 1, Y: sneakKnightAt.Y}, {X: sneakKnightAt.X, Y: sneakKnightAt.Y - 1},
		}}},
	}}
	s.open(sneakOptions{knightTable: pace, knightSpeed: 5, reset: 2}, true, true)
	s.sneak(true)
	s.walkTo(sneakOutside)
	for range 6 {
		s.Require().NoError(encounter.ExportedSpendWorldAction(s.enc, sneakRogue))
	}
	s.Len(s.stealth.asked, 1, "the edge crossed the rogue more than once and rolled once")
	s.False(s.inFight())

	// Two cells clear of every zone cell, then back in.
	s.walkTo(cellAt(6, 5))
	for range 2 {
		s.Require().NoError(encounter.ExportedSpendWorldAction(s.enc, sneakRogue))
	}
	s.walkTo(sneakOutside)
	for range 2 {
		s.Require().NoError(encounter.ExportedSpendWorldAction(s.enc, sneakRogue))
	}
	s.Len(s.stealth.asked, 2, "past the re-arm distance, the next entry rolls again")
}

// TestAnUnseenWatcherIsNotNamed: the rogue sees one cell, so the knight that
// rolls against it is a creature the rogue cannot see, and the beat does not
// name it (R12).
func (s *SneakSuite) TestAnUnseenWatcherIsNotNamed() {
	s.open(sneakOptions{rogueSight: 1}, true)
	s.sneak(true)
	s.walkTo(sneakInside)
	beats := s.snuck(sneakRogue)
	s.Require().Len(beats, 1)
	s.NotContains(beats[0], "watcher")
	s.Equal(true, beats[0]["beaten"])
}

// TestASaveBetweenStepsDoesNotReRoll: the verdict and InZone persist, so a
// reload inside the zone is not a crossing.
func (s *SneakSuite) TestASaveBetweenStepsDoesNotReRoll() {
	s.open(sneakOptions{}, true)
	s.sneak(true)
	s.walkTo(sneakInside)
	s.Require().Len(s.stealth.asked, 1)

	loaded, err := encounter.LoadEncounter(&encounter.LoadEncounterInput{Data: s.enc.ToData(), Capabilities: s.caps})
	s.Require().NoError(err)
	s.enc = loaded
	s.True(s.enc.Sneaking(sneakRogue), "the mode persists")
	s.walkTo(cellAt(11, 5))
	s.Len(s.stealth.asked, 1, "no second roll after the load")
	s.Nil(s.holding(sneakKnight, sneakRogue))
	s.False(s.inFight())
}

// TestASingleObserverPassJudgesOnlyItsObservers: a pass whose only observer is
// the rogue — the concealment reveal's shape — judges no pair, even with the
// rogue standing in the knight's zone; the next full pass does.
func (s *SneakSuite) TestASingleObserverPassJudgesOnlyItsObservers() {
	s.open(sneakOptions{}, true)
	s.sneak(true)
	s.walkTo(sneakOutside)
	s.Require().Empty(s.stealth.asked)

	// The knight's sight widens by one: the rogue now stands in its zone.
	s.sight.reach[sneakKnight] = sneakKnightSight + 1
	s.Require().NoError(encounter.ExportedRebuildPerceptsFor(s.enc, sneakRogue))
	s.Empty(s.stealth.asked, "the knight observed nothing in that pass, so its pair is untouched")
	_, ok := s.verdict(sneakKnight)
	s.False(ok)

	s.Require().NoError(encounter.ExportedRebuildPerceptsFor(s.enc, sneakRogue, sneakKnight))
	s.Len(s.stealth.asked, 1, "the knight's own pass crosses its zone over the rogue: a watcher's turn is an entry too")
	s.Nil(s.holding(sneakKnight, sneakRogue))
}

// TestShowingYourselfEndsTheMode: an attack, a cast and a spoken line each
// end the mode and clear its verdicts (R7).
func (s *SneakSuite) TestShowingYourselfEndsTheMode() {
	// showing opens the scene with the onlooker, declares, and wins the
	// crossing into the knight's zone, so the mode holds a verdict to clear.
	showing := func() {
		s.open(sneakOptions{extra: []encounter.MemberInput{onlooker()}}, true)
		s.sneak(true)
		s.walkTo(sneakInside)
		s.Require().NotNil(s.enc.ToData().SneakVerdicts)
	}
	s.Run("attack", func() {
		showing()
		_, err := s.enc.RecordTrain(&encounter.RecordTrainInput{Units: []encounter.TrainUnit{{Outcome: &encounter.RecordInput{
			Kind: encounter.OutcomeMissed, Actor: sneakRogue, Targets: []encounter.MemberID{sneakKnight},
			Attack: &encounter.AttackIdentity{Ref: "dnd5e:weapons:dagger", Name: "Dagger", DamageType: "piercing"},
		}}}})
		s.Require().NoError(err)
		s.False(s.enc.Sneaking(sneakRogue))
		s.Nil(s.enc.ToData().SneakVerdicts)
	})
	s.Run("cast", func() {
		showing()
		_, err := s.enc.RecordCast(&encounter.RecordCastInput{
			Actor: sneakRogue, Spell: encounter.SpellIdentity{Ref: "dnd5e:spells:minor-illusion", Name: "Minor Illusion"},
		})
		s.Require().NoError(err)
		s.False(s.enc.Sneaking(sneakRogue))
		s.Nil(s.enc.ToData().SneakVerdicts)
	})
	s.Run("speak", func() {
		showing()
		// The onlooker stands seven hexes back; this scene is about speech
		// ending the mode, not about reach.
		_, err := s.enc.Speak(context.Background(), &encounter.SpeakInput{
			Range: 8,
			Actor: sneakRogue, Target: sneakOnlooker, OptionID: "hello", Skill: "persuasion",
			Beaten: true, DC: 10, Total: 15, Roller: rollsLowest{},
		})
		s.Require().NoError(err)
		s.False(s.enc.Sneaking(sneakRogue))
		s.Nil(s.enc.ToData().SneakVerdicts)
	})
	s.Run("exit", func() {
		showing()
		_, err := s.enc.Exit(&encounter.ExitInput{Member: sneakKnight})
		s.Require().NoError(err)
		s.True(s.enc.Sneaking(sneakRogue), "a watcher leaving ends nobody's mode")
		s.Nil(s.enc.ToData().SneakVerdicts, "but no verdict names a member who left")
	})
}

// TestAResolverErrorAbortsTheVerb: a roll that cannot be judged fails the
// step that crossed, by name.
func (s *SneakSuite) TestAResolverErrorAbortsTheVerb() {
	s.open(sneakOptions{})
	s.stealth.err = errors.New("no sheet for the rogue")
	s.sneak(true)
	s.walkTo(sneakOutside)
	_, err := s.enc.Step(&encounter.StepInput{Member: sneakRogue, To: sneakInside})
	s.ErrorContains(err, "no sheet for the rogue")
}

// TestALoadRefusesAVerdictThisBuildWouldNotWrite: a verdict for a mover who
// is not sneaking is refused at load.
func (s *SneakSuite) TestALoadRefusesAVerdictThisBuildWouldNotWrite() {
	s.open(sneakOptions{})
	data := s.enc.ToData()
	data.SneakVerdicts = map[encounter.MemberID]map[encounter.MemberID]encounter.SneakVerdictData{
		sneakRogue: {sneakKnight: {Beaten: true, InZone: true}},
	}
	_, err := encounter.LoadEncounter(&encounter.LoadEncounterInput{Data: data, Capabilities: s.caps})
	s.ErrorIs(err, encounter.ErrInvalidData)
}

// TestANegativeResetIsRefused: the re-arm distance is supplied, and a
// negative one is a defect the first time the sheets are asked.
func (s *SneakSuite) TestANegativeResetIsRefused() {
	s.open(sneakOptions{reset: -1})
	_, err := s.enc.Step(&encounter.StepInput{Member: sneakRogue, To: cellAt(5, 5)})
	s.ErrorIs(err, encounter.ErrInvalidData)
}

// TestAnUnsuppliedPassiveJudgesNoSneak: a watcher whose sheet supplies no
// passive Perception (zero, every world NPC today) is never rolled against,
// holds no verdict, and sees the sneaker by ordinary sight (lead ruling on
// rpg-toolkit#2078, R2).
func (s *SneakSuite) TestAnUnsuppliedPassiveJudgesNoSneak() {
	deaf := encounter.MemberInput{ID: sneakDeaf, Kind: encounter.KindWorld, Position: offsetOf(14, 5)}
	s.open(sneakOptions{noKnight: true, extra: []encounter.MemberInput{deaf}})
	s.sneak(true)
	s.walkTo(sneakInside)
	s.walkTo(cellAt(11, 5))
	s.Empty(s.stealth.asked, "nobody rolls against a passive nobody supplied")
	_, ok := s.verdict(sneakDeaf)
	s.False(ok, "and no verdict is held")
	s.True(s.seesLive(sneakDeaf, sneakRogue), "the watcher sees the sneaker as it sees anyone")
}

// TestABeatenWatcherWitnessesNothingTheSneakerDoes: suppression is one answer
// to "does this watcher see this member" (lead ruling on rpg-toolkit#2078).
// The rogue beat the knight and opens a shut door inside the knight's zone:
// the door's beat — whose audience must see its actor — goes to the
// onlooker, who sees by ordinary sight, and not to the knight; a pointed
// SeesWithin answers the same way.
func (s *SneakSuite) TestABeatenWatcherWitnessesNothingTheSneakerDoes() {
	s.open(sneakOptions{sideDoor: true, knightSight: 6, extra: []encounter.MemberInput{onlooker()}}, true)
	s.sneak(true)
	s.walkTo(sneakInside)
	s.Require().Len(s.stealth.asked, 1)
	v, _ := s.verdict(sneakKnight)
	s.Require().True(v.Beaten)
	_, judged := s.verdict(sneakOnlooker)
	s.Require().False(judged, "the onlooker judges no sneak")

	seen, known := s.enc.SeesWithin(sneakKnight, sneakRogue, 1000)
	s.True(known)
	s.False(seen, "the knight does not see the rogue it was beaten by")
	seen, _ = s.enc.SeesWithin(sneakOnlooker, sneakRogue, 1000)
	s.True(seen)

	_, err := s.enc.OpenDoor(&encounter.OpenDoorInput{Door: sneakSideDoor, Actor: sneakRogue})
	s.Require().NoError(err)
	s.True(s.toldDoor(sneakOnlooker), "the onlooker watched the rogue open it")
	s.False(s.toldDoor(sneakKnight), "the knight is no witness of what the rogue does")
}

// toldDoor reports whether a member's story holds the side door's beat.
func (s *SneakSuite) toldDoor(audience encounter.MemberID) bool {
	story, err := s.enc.Story(&encounter.StoryInput{Audience: audience})
	s.Require().NoError(err)
	for _, entry := range story {
		var body map[string]any
		s.Require().NoError(json.Unmarshal(entry.Payload, &body))
		if body["door"] == string(sneakSideDoor) {
			return true
		}
	}

	return false
}

// TestABeatenWatcherWitnessesNoDeed: the deed and equip audiences ask the same
// sight answer as the pass (lead ruling on rpg-toolkit#2078). The rogue beat
// the knight and draws a dagger in its zone: the onlooker, who sees by
// ordinary sight, sees the draw; the knight does not.
func (s *SneakSuite) TestABeatenWatcherWitnessesNoDeed() {
	s.open(sneakOptions{extra: []encounter.MemberInput{onlooker()}}, true)
	s.sneak(true)
	s.walkTo(sneakInside)
	v, _ := s.verdict(sneakKnight)
	s.Require().True(v.Beaten)

	out, err := s.enc.RecordEquip(&encounter.RecordEquipInput{Member: sneakRogue, Slot: "main_hand", Drawn: "dnd5e:weapons:dagger"})
	s.Require().NoError(err)
	s.Contains(out.Audience, sneakRogue)
	s.Contains(out.Audience, sneakOnlooker)
	s.NotContains(out.Audience, sneakKnight, "the knight the rogue beat does not see the draw")
	s.True(s.enc.Sneaking(sneakRogue), "drawing a blade is not showing yourself")
}

// TestSpeakingToABeatenWatcherIsHeard: speech shows you (R7). A line said to
// the knight the rogue beat ends the mode first, so the knight sees the
// speaker and the line lands — never refused as unwitnessed.
func (s *SneakSuite) TestSpeakingToABeatenWatcherIsHeard() {
	hail := encounter.Option{ID: "hail", Say: "Hail.", Check: []encounter.CheckApproach{{Ability: "persuasion", DC: 10}}}
	s.open(sneakOptions{knightOptions: []encounter.Option{hail}}, true)
	s.sneak(true)
	s.walkTo(sneakInside)
	s.Require().Nil(s.holding(sneakKnight, sneakRogue))

	speak := func(option string) (*encounter.SpeakOutput, error) {
		// The knight stands four hexes off; this scene is about speech
		// ending the mode, not about reach.
		return s.enc.Speak(context.Background(), &encounter.SpeakInput{
			Range: 4,
			Actor: sneakRogue, Target: sneakKnight, OptionID: option, Skill: "persuasion",
			Beaten: true, DC: 10, Total: 15, Roller: rollsLowest{},
		})
	}
	_, err := speak("no-such-line")
	s.ErrorIs(err, encounter.ErrNoOption)
	s.True(s.enc.Sneaking(sneakRogue), "a refused line changes nothing")
	s.NotNil(s.enc.ToData().SneakVerdicts)

	out, err := speak("hail")
	s.Require().NoError(err)
	s.Contains(out.Witnesses, sneakKnight, "the knight witnessed the line")
	s.False(s.enc.Sneaking(sneakRogue))
}

// TestExitingWhileSneakingLeavesNoVerdict: the sneaker leaving ends the mode
// and drops every verdict it held, so the run it leaves still loads.
func (s *SneakSuite) TestExitingWhileSneakingLeavesNoVerdict() {
	s.open(sneakOptions{}, true)
	s.sneak(true)
	s.walkTo(sneakInside)
	s.Require().NotNil(s.enc.ToData().SneakVerdicts)
	_, err := s.enc.Exit(&encounter.ExitInput{Member: sneakRogue})
	s.Require().NoError(err)
	s.Nil(s.enc.ToData().SneakVerdicts)
	_, err = encounter.LoadEncounter(&encounter.LoadEncounterInput{Data: s.enc.ToData(), Capabilities: s.caps})
	s.NoError(err, "the run the sneaker left loads")
}

// TestJoiningAFightEndsTheMode: the bard is already fighting the knight; the
// sneaking rogue loses its roll walking in, and the fight takes it as a
// straggler — the join ends the mode as formation does (R7).
func (s *SneakSuite) TestJoiningAFightEndsTheMode() {
	bard := encounter.MemberInput{ID: sneakBard, Kind: encounter.KindPlayer, Position: offsetOf(11, 5)}
	s.open(sneakOptions{extra: []encounter.MemberInput{bard}}, false)
	on, err := s.enc.ClockOf(&encounter.ClockOfInput{Member: sneakBard})
	s.Require().NoError(err)
	s.Require().Equal(encounter.ClockTurn, on.Kind, "the bard and the knight are fighting")
	s.Require().False(s.inFight())

	s.sneak(true)
	s.walkTo(sneakInside)
	s.Require().Len(s.stealth.asked, 1)
	s.True(s.inFight(), "the lost roll brought the rogue into the running fight")
	s.False(s.enc.Sneaking(sneakRogue))
	s.Nil(s.enc.ToData().SneakVerdicts)
}

// smokeAt opens a place's runtime area named "smoke" on the given cells: the
// thin smoke a sneak roll's Notice names when the mover stands in it. The
// encounter reads no status off it; Notice hands its id outward.
func (s *SneakSuite) smokeAt(cells ...spatial.Position) {
	s.Require().NoError(s.enc.AddSightArea(&encounter.SightAreaInput{
		ID: "smoke", SourceKind: encounter.AreaSourcePlace, SourceID: "smoke", Cells: cells,
	}))
}

// TestASneakRollHandsTheWatchersNotice: the crossing's roll tells the
// resolver who notices (the knight, by its passive score) and from how far
// (four cells, twenty feet), and that the rogue stands in no place.
func (s *SneakSuite) TestASneakRollHandsTheWatchersNotice() {
	s.open(sneakOptions{}, true)
	s.sneak(true)
	s.walkTo(sneakInside)
	s.Require().Len(s.stealth.asked, 1)
	s.Equal(&encounter.NoticeContext{Observer: sneakKnight, Passive: true, Feet: 20}, s.stealth.asked[0].Notice)
}

// TestAMoverInSmokeIsNoticedInSmoke: thin smoke on the crossing cell is
// named in the roll's Notice — the place the noticed mover stands in, read
// off the mover's cell.
func (s *SneakSuite) TestAMoverInSmokeIsNoticedInSmoke() {
	s.open(sneakOptions{}, true)
	s.smokeAt(sneakInside)
	s.sneak(true)
	s.walkTo(sneakInside)
	s.Require().Len(s.stealth.asked, 1)
	s.Equal(&encounter.NoticeContext{Observer: sneakKnight, Passive: true, In: []string{"smoke"}, Feet: 20}, s.stealth.asked[0].Notice)
}

// TestAMoverOutsideTheSmokeIsNotInIt: smoke around the WATCHER is not the
// mover's place: Notice names where the noticed thing stands, so the roll
// hands no place.
func (s *SneakSuite) TestAMoverOutsideTheSmokeIsNotInIt() {
	s.open(sneakOptions{}, true)
	s.smokeAt(sneakKnightAt)
	s.sneak(true)
	s.walkTo(sneakInside)
	s.Require().Len(s.stealth.asked, 1)
	s.Equal(&encounter.NoticeContext{Observer: sneakKnight, Passive: true, Feet: 20}, s.stealth.asked[0].Notice)
}

// TestHearingAsksTheResolverNothing: the rogue's line is heard by the knight
// it beat, and hearing rolls nothing through the resolver — so no Notice is
// handed for a sound; the one ask stays the crossing's.
func (s *SneakSuite) TestHearingAsksTheResolverNothing() {
	hail := encounter.Option{ID: "hail", Say: "Hail.", Check: []encounter.CheckApproach{{Ability: "persuasion", DC: 10}}}
	s.open(sneakOptions{knightOptions: []encounter.Option{hail}}, true)
	s.sneak(true)
	s.walkTo(sneakInside)
	s.Require().Len(s.stealth.asked, 1)

	out, err := s.enc.Speak(context.Background(), &encounter.SpeakInput{
		Range: 4,
		Actor: sneakRogue, Target: sneakKnight, OptionID: "hail", Skill: "persuasion",
		Beaten: true, DC: 10, Total: 15, Roller: rollsLowest{},
	})
	s.Require().NoError(err)
	s.Contains(out.Witnesses, sneakKnight, "the knight heard the line")
	s.Len(s.stealth.asked, 1, "hearing asked the resolver nothing")
}

// thinSmoke is a resolver's account of a notice thin smoke made harder.
var thinSmoke = &encounter.Dimmed{Source: "smoke", Disadvantage: true, PassiveShift: -5}

// TestASnuckBeatSaysWhatDimmedTheNotice: the resolver's Dimmed is carried
// onto the snuck beat as it answered it, and survives a save and a load.
func (s *SneakSuite) TestASnuckBeatSaysWhatDimmedTheNotice() {
	s.open(sneakOptions{}, true)
	s.stealth.dimmed = thinSmoke
	s.smokeAt(sneakInside)
	s.sneak(true)
	s.walkTo(sneakInside)

	want := map[string]any{"source": "smoke", "disadvantage": true, "passive_shift": float64(-5)}
	beats := s.snuck(sneakRogue)
	s.Require().Len(beats, 1)
	s.Equal(want, beats[0]["dimmed"])

	loaded, err := encounter.LoadEncounter(&encounter.LoadEncounterInput{Data: s.enc.ToData(), Capabilities: s.caps})
	s.Require().NoError(err)
	s.enc = loaded
	beats = s.snuck(sneakRogue)
	s.Require().Len(beats, 1)
	s.Equal(want, beats[0]["dimmed"], "the saved beat keeps it")
}

// TestASnuckBeatWithNothingDimmedOmitsIt: a nil Dimmed writes no key, so a
// beat is what it was before the field existed — and that beat saves and
// loads as before.
func (s *SneakSuite) TestASnuckBeatWithNothingDimmedOmitsIt() {
	s.open(sneakOptions{}, true)
	s.sneak(true)
	s.walkTo(sneakInside)
	beats := s.snuck(sneakRogue)
	s.Require().Len(beats, 1)
	s.NotContains(beats[0], "dimmed")

	loaded, err := encounter.LoadEncounter(&encounter.LoadEncounterInput{Data: s.enc.ToData(), Capabilities: s.caps})
	s.Require().NoError(err)
	s.enc = loaded
	beats = s.snuck(sneakRogue)
	s.Require().Len(beats, 1)
	s.NotContains(beats[0], "dimmed")
}

// rogueSteps is every cell a member's story tells the rogue stepped to.
func (s *SneakSuite) rogueSteps(audience encounter.MemberID) []spatial.Position {
	story, err := s.enc.Story(&encounter.StoryInput{Audience: audience})
	s.Require().NoError(err)
	var out []spatial.Position
	for _, entry := range story {
		var body struct {
			Beat     string           `json:"beat"`
			Member   string           `json:"member"`
			Position spatial.Position `json:"position"`
		}
		s.Require().NoError(json.Unmarshal(entry.Payload, &body))
		if body.Beat == encounter.BeatMoved && body.Member == string(sneakRogue) {
			out = append(out, body.Position)
		}
	}

	return out
}

// TestABeatenWatcherIsToldNoStepTheSneakerTakes: the moved beat is told to
// who sees the step land, on the one sight answer (rpg-project#2076), so a
// watcher the rogue beat is told none of the rogue's steps, into its zone
// or deeper; the onlooker, who sees the rogue by ordinary sight, is told
// every step, with its cell. You do not hide from anyone who can see you.
func (s *SneakSuite) TestABeatenWatcherIsToldNoStepTheSneakerTakes() {
	s.open(sneakOptions{knightSight: 6, extra: []encounter.MemberInput{onlooker()}}, true)
	s.sneak(true)
	s.walkTo(sneakInside)
	s.walkTo(cellAt(11, 5))
	s.Require().Len(s.stealth.asked, 1)
	v, _ := s.verdict(sneakKnight)
	s.Require().True(v.Beaten, "control: the rogue beat the knight")
	s.Require().False(s.seesLive(sneakKnight, sneakRogue))

	s.Empty(s.rogueSteps(sneakKnight), "the knight is told no step of the rogue it was beaten by")
	steps := s.rogueSteps(sneakRogue)
	s.Contains(steps, sneakInside)
	s.Contains(steps, cellAt(11, 5))
	s.Equal(steps, s.rogueSteps(sneakOnlooker), "the onlooker sees the rogue, so it is told every step")
}

// TestAWatcherWhoSeesIsToldTheStep: the rogue not sneaking is seen by
// ordinary sight, so the knight is told the step into its sight with its
// cell. A sneaker who loses the roll is seen too: the crossing step is the
// roll's to decide, so the knight learns the cell from its own sight (its
// testimony, and the sighted beat), not from a beat told before the roll.
func (s *SneakSuite) TestAWatcherWhoSeesIsToldTheStep() {
	s.open(sneakOptions{})
	s.walkTo(sneakInside)
	s.Contains(s.rogueSteps(sneakKnight), sneakInside, "seen by ordinary sight, told by the beat")

	s.open(sneakOptions{}, false)
	s.sneak(true)
	s.walkTo(sneakInside)
	s.Require().True(s.seesLive(sneakKnight, sneakRogue), "control: the roll was lost")
	s.NotContains(s.rogueSteps(sneakKnight), sneakInside, "the crossing is not told before its roll")
	requireKnownLocation(s.T(), s.holding(sneakKnight, sneakRogue).Payload, sneakInside)
}
