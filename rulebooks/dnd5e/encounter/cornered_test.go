// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/internal/turntest"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// cornered_test.go pins the encounter's part of call 21b (rpg-project#1949):
// a compulsion's walk says what its walker does when it has nowhere to go
// ([encounter.Routed.Cornered]), and a run is priced only when there is
// somewhere to run.
//
// Every scene is one corridor a cell wide, alice at its west end and the
// goblin beside her, so a flight from alice runs east as far as the corridor
// goes. A corridor two cells long is a corner: nothing in it is farther from
// alice than where the goblin stands.

type CorneredSuite struct {
	suite.Suite
}

func TestCorneredSuite(t *testing.T) { suite.Run(t, new(CorneredSuite)) }

// coTurned is the cause a turned creature's flight names.
var coTurned = core.Ref{Module: "dnd5e", Type: "statuses", ID: "turned"}

// flight is a turned creature's compelled walk away from alice.
func flight(dash bool, cornered encounter.CorneredAnswer) encounter.Routed {
	return encounter.Routed{
		Policy: encounter.MoveAway, Anchor: alice, Cause: coTurned,
		Kind: encounter.MoveCompelled, Dash: dash, Cornered: cornered,
	}
}

// coCell is a corridor cell.
func coCell(x int) spatial.Position { return spatial.Position{X: float64(x), Y: 0} }

// corridor builds the scene: a corridor cells long, the goblin driven by the
// intents given, the actors as given. A fight forms, so the goblin's turn
// follows alice's.
func (s *CorneredSuite) corridor(cells int, sheets encounter.Sheets, actors encounter.Actors, intents ...encounter.TurnIntent) (*encounter.Encounter, *scriptedDriver) {
	s.T().Helper()
	driver := &scriptedDriver{intents: intents}
	enc, err := encounter.NewEncounter(&encounter.SetupInput{
		Field: encounter.FieldInput{
			Canvas:  openAir(),
			Regions: []encounter.RegionInput{rectRegion("corridor", 0, 0, cells, 1)},
		},
		Members: []encounter.MemberInput{
			{ID: alice, Kind: encounter.KindPlayer, Position: coCell(0)},
			{ID: goblin, Kind: encounter.KindMonster, Position: coCell(1), Behaviors: ordinaryBehavior(nil)},
		},
		Endings:      []encounter.EndingInput{{Key: "withdrawn", Trigger: encounter.TriggerExternal{}}},
		Capabilities: corridorCaps(sheets, actors, driver),
	})
	s.Require().NoError(err)

	return enc, driver
}

// corridorCaps is the corridor's capabilities: the given sheets, actors and
// driver, and everyone seen and standing.
func corridorCaps(sheets encounter.Sheets, actors encounter.Actors, driver encounter.Driver) encounter.Capabilities {
	return encounter.Capabilities{
		Sight:         everyoneSeesTheWholeMap{},
		Equipment:     encounter.UnobservedEquipment{},
		HeldStatuses:  encounter.UnobservedEquipment{},
		Sheets:        sheets,
		Participation: everyoneStanding{},
		Initiative:    arrivalOrder{},
		Driver:        driver,
		Roller:        rollsLowest{},
		Actors:        actors,
	}
}

// host is a turn host over the goblin's thirty feet, wired as every actor it
// can be, the Dodger included.
func (s *CorneredSuite) host() *turntest.Host {
	return turntest.New(sheetFacts{alice: {SpeedFeet: 30}, goblin: goblinSheet()}, &swingRecorder{}, nil)
}

func (s *CorneredSuite) endTurn(enc *encounter.Encounter) {
	s.T().Helper()
	_, err := enc.EndTurn(&encounter.EndTurnInput{Member: alice})
	s.Require().NoError(err)
}

// beats is every story beat of a kind naming the goblin, decoded, in order.
func (s *CorneredSuite) beats(enc *encounter.Encounter, kind string) []map[string]any {
	s.T().Helper()
	story, err := enc.Story(&encounter.StoryInput{Audience: alice})
	s.Require().NoError(err)
	var out []map[string]any
	for _, entry := range story {
		var beat map[string]any
		s.Require().NoError(json.Unmarshal(entry.Payload, &beat))
		if beat["beat"] == kind && (beat["member"] == string(goblin) || beat["creature"] == string(goblin)) {
			out = append(out, beat)
		}
	}

	return out
}

// cornerWhy is what the route says of a corridor two cells long, asked for
// the cells the walk could reach: six walking, twelve running.
func cornerWhy(cells int) string {
	return fmt.Sprintf("nowhere farther from (0, 0) within %d cells", cells)
}

// (1), (2), (4) A cornered runner told to dodge takes the Dodge, paid through
// the host, with the action its run never spent; the beat says it stood,
// cornered, under its cause, and dodged. It is a monster: this is the path a
// monster takes the Dodge by.
func (s *CorneredSuite) TestACorneredRunnerTakesTheDodgeWithTheActionItsRunNeverSpent() {
	host := s.host()
	enc, _ := s.corridor(2, host, host.Actors(quietMover{}, false), flight(true, encounter.CorneredDodge))

	s.endTurn(enc)

	s.Empty(host.Dashes, "nowhere to run: the run is not charged")
	s.Equal([]encounter.MemberID{goblin}, host.Dodges, "the Dodger was asked once")
	s.Equal(0, host.Left(goblin).ActionsLeft, "the Dodge spent the one action")
	s.Equal(coCell(1), whereIs(s.T(), enc, goblin))
	s.Empty(s.beats(enc, encounter.BeatMoved))
	stayed := s.beats(enc, encounter.BeatStayed)
	s.Require().Len(stayed, 1)
	s.Equal(map[string]any{
		"beat": encounter.BeatStayed, "member": string(goblin), "cause": coTurned.String(),
		"why": cornerWhy(12), "dodged": true,
	}, stayed[0], "it stood, cornered, under its cause, and dodged")
}

// (1) A cornered walker told to stand stands as today: the stayed beat and
// nothing else, and (2) its run is not charged either.
func (s *CorneredSuite) TestACorneredWalkerToldToStandStandsAsToday() {
	host := s.host()
	enc, _ := s.corridor(2, host, host.Actors(quietMover{}, false), flight(true, encounter.CorneredStand))

	s.endTurn(enc)

	s.Empty(host.Dashes, "nowhere to run: the run is not charged")
	s.Empty(host.Dodges)
	s.Equal(1, host.Left(goblin).ActionsLeft, "nothing was spent")
	stayed := s.beats(enc, encounter.BeatStayed)
	s.Require().Len(stayed, 1)
	s.Equal(map[string]any{
		"beat": encounter.BeatStayed, "member": string(goblin), "cause": coTurned.String(), "why": cornerWhy(12),
	}, stayed[0])
}

// (1) A Dodge the turn cannot pay for is refused in words, and the walker
// stands: one stayed beat saying why it could not dodge.
func (s *CorneredSuite) TestADodgeTheTurnCannotPayForIsRefusedInWordsAndItStands() {
	s.Run("its action is spent", func() {
		host := s.host()
		host.AllowPerTurn(goblin, 0, 1)
		enc, _ := s.corridor(2, host, host.Actors(quietMover{}, false), flight(false, encounter.CorneredDodge))

		s.endTurn(enc)

		s.Empty(host.Dodges, "the sheet had no action to pay with: the Dodger is not asked")
		stayed := s.beats(enc, encounter.BeatStayed)
		s.Require().Len(stayed, 1)
		s.Equal(coTurned.String(), stayed[0]["cause"])
		s.Equal(cornerWhy(6)+": it cannot dodge: its action is spent", stayed[0]["why"])
		s.NotContains(stayed[0], "dodged")
	})

	s.Run("no Dodger wired", func() {
		host := s.host()
		actors := host.Actors(quietMover{}, false)
		actors.Dodger = nil
		enc, _ := s.corridor(2, host, actors, flight(false, encounter.CorneredDodge))

		s.endTurn(enc)

		s.Equal(1, host.Left(goblin).ActionsLeft, "nothing was spent")
		stayed := s.beats(enc, encounter.BeatStayed)
		s.Require().Len(stayed, 1)
		s.Equal(cornerWhy(6)+": it cannot dodge: nobody can be paid for its dodge", stayed[0]["why"])
		s.NotContains(stayed[0], "dodged")
	})

	s.Run("a Dodger that fails aborts the verb with nothing told", func() {
		host := s.host()
		host.FailDodge = errors.New("the sheet could not pay")
		enc, _ := s.corridor(2, host, host.Actors(quietMover{}, false), flight(false, encounter.CorneredDodge))

		_, err := enc.EndTurn(&encounter.EndTurnInput{Member: alice})

		s.Require().ErrorIs(err, host.FailDodge)
		s.Empty(s.beats(enc, encounter.BeatStayed), "nothing told")
	})
}

// (3) A runner with somewhere to go Dashes exactly as today: paid, twelve
// cells, and no Dodge.
func (s *CorneredSuite) TestARunnerWithSomewhereToGoDashesAsToday() {
	host := s.host()
	enc, _ := s.corridor(20, host, host.Actors(quietMover{}, false), flight(true, encounter.CorneredDodge))

	s.endTurn(enc)

	s.Equal([]encounter.MemberID{goblin}, host.Dashes)
	s.Empty(host.Dodges)
	s.Equal(coCell(13), whereIs(s.T(), enc, goblin), "thirty feet and thirty more")
	s.Len(s.beats(enc, encounter.BeatMoved), 12)
	s.Empty(s.beats(enc, encounter.BeatStayed))
}

// (5) CORNERED IS AN EMPTY ROUTE: no cell the walker can reach and stand on
// is strictly farther from whom it flees (Kirk's 21x: ending farther away is
// enough for now). A runner that gets SOME distance, however short of its
// reach, is not cornered and does not also Dodge.
func (s *CorneredSuite) TestARunnerThatGetsAnyDistanceIsNotCornered() {
	s.Run("a run cut short", func() {
		host := s.host()
		enc, _ := s.corridor(4, host, host.Actors(quietMover{}, false), flight(true, encounter.CorneredDodge))

		s.endTurn(enc)

		s.Equal(coCell(3), whereIs(s.T(), enc, goblin), "two cells of twelve, and farther")
		s.Equal([]encounter.MemberID{goblin}, host.Dashes, "there was somewhere to go: the run is charged as today")
		s.Empty(host.Dodges, "it got away, so it does not also dodge")
		s.Empty(s.beats(enc, encounter.BeatStayed))
	})

	s.Run("a walk of one cell", func() {
		host := s.host()
		enc, _ := s.corridor(3, host, host.Actors(quietMover{}, false), flight(false, encounter.CorneredDodge))

		s.endTurn(enc)

		s.Equal(coCell(2), whereIs(s.T(), enc, goblin))
		s.Empty(host.Dodges)
		s.Equal(1, host.Left(goblin).ActionsLeft)
	})
}

// (6) A walker with no cornered answer stands exactly as before, Dodger wired
// or not: the zero value is stand.
func (s *CorneredSuite) TestAWalkerWithNoCorneredAnswerStandsAsBefore() {
	host := s.host()
	enc, _ := s.corridor(2, host, host.Actors(quietMover{}, false), flight(false, ""))

	s.endTurn(enc)

	s.Empty(host.Dodges)
	s.Equal(1, host.Left(goblin).ActionsLeft)
	stayed := s.beats(enc, encounter.BeatStayed)
	s.Require().Len(stayed, 1)
	s.Equal(map[string]any{
		"beat": encounter.BeatStayed, "member": string(goblin), "cause": coTurned.String(), "why": cornerWhy(6),
	}, stayed[0])
}

// A cornered answer this composition does not know is a malformed intent: it
// aborts the verb, as an unknown kind does.
func (s *CorneredSuite) TestACorneredAnswerNobodyKnowsAbortsTheVerb() {
	host := s.host()
	enc, _ := s.corridor(2, host, host.Actors(quietMover{}, false), flight(false, "escape"))

	_, err := enc.EndTurn(&encounter.EndTurnInput{Member: alice})

	s.Require().ErrorIs(err, encounter.ErrBadCornered)
	s.Empty(host.Dodges)
}

// ON THE WORLD CLOCK A CORNERED WALKER STANDS, whatever its answer: a round of
// the world carries no action to pay for a Dodge and no swing to dodge, and a
// swing would have formed a fight.
func (s *CorneredSuite) TestOnTheWorldClockACorneredWalkerStands() {
	host := s.host()
	driver := &scriptedDriver{intents: []encounter.TurnIntent{flight(true, encounter.CorneredDodge)}}
	enc, err := encounter.NewEncounter(&encounter.SetupInput{
		Field: encounter.FieldInput{
			Canvas:   openAir(),
			Regions:  []encounter.RegionInput{rectRegion("corridor", 0, 0, 2, 1)},
			Factions: []encounter.FactionInput{{ID: "vendors", Mind: goblin}},
			Dispositions: []encounter.DispositionInput{{
				Between: [2]encounter.FactionID{"vendors", encounter.FactionParty},
				Stance:  encounter.StanceNeutral,
			}},
		},
		Members: []encounter.MemberInput{
			{ID: alice, Kind: encounter.KindPlayer, Position: coCell(0)},
			{ID: goblin, Kind: encounter.KindMonster, Faction: "vendors", Position: coCell(1),
				Behaviors: ordinaryBehavior(encounter.Table{encounter.AnswerTime: {{Weight: 1, Hold: true}}})},
		},
		Endings: []encounter.EndingInput{{Key: "withdrawn", Trigger: encounter.TriggerExternal{}}},
		Capabilities: encounter.Capabilities{
			Sight:         everyoneSeesTheWholeMap{},
			Equipment:     encounter.UnobservedEquipment{},
			HeldStatuses:  encounter.UnobservedEquipment{},
			Sheets:        host,
			Participation: everyoneStanding{},
			Initiative:    orderAsGiven{},
			Driver:        driver,
			Roller:        rollsLowest{},
			Actors:        host.Actors(quietMover{}, false),
		},
	})
	s.Require().NoError(err)

	s.Require().NoError(encounter.ExportedSpendWorldAction(enc, alice))

	s.Require().NotEmpty(driver.calls)
	s.Equal(encounter.ClockWorld, driver.calls[0].Clock)
	s.Empty(host.Dodges, "nobody is asked to pay on the world clock")
	stayed := s.beats(enc, encounter.BeatStayed)
	s.Require().NotEmpty(stayed)
	s.Equal(map[string]any{
		"beat": encounter.BeatStayed, "member": string(goblin), "cause": coTurned.String(), "why": cornerWhy(12),
	}, stayed[0], "it stands as it always did: no Dodge asked and none refused")
}

// ARRIVING IS OBEYING, NOT BEING CORNERED. A walker sent toward alice that
// already stands beside her has done what it was told: it stands, says so,
// and does not spend its action on a Dodge, whatever its cornered answer.
func (s *CorneredSuite) TestAWalkerThatHasArrivedObeysAndDoesNotDodge() {
	host := s.host()
	toward := encounter.Routed{
		Policy: encounter.MoveToward, Anchor: alice, Cause: coTurned,
		Kind: encounter.MoveCompelled, Cornered: encounter.CorneredDodge,
	}
	enc, _ := s.corridor(4, host, host.Actors(quietMover{}, false), toward)

	s.endTurn(enc)

	s.Empty(host.Dodges, "it has arrived: nothing to dodge out of")
	s.Equal(1, host.Left(goblin).ActionsLeft, "nothing was spent")
	stayed := s.beats(enc, encounter.BeatStayed)
	s.Require().Len(stayed, 1)
	s.Equal(map[string]any{
		"beat": encounter.BeatStayed, "member": string(goblin), "cause": coTurned.String(),
		"why": "already where it was sent",
	}, stayed[0])
}

// A WALKER WITH NO MOVEMENT CANNOT MOVE; IT IS NOT CORNERED. A goblin whose
// speed is nothing this turn (grappled, restrained: the sheet's speed, not a
// hold) stands and says why, and does not spend its action on a Dodge. The
// grappled turned creature's escape is the named gap (it is not built).
func (s *CorneredSuite) TestAWalkerWithNoMovementCannotMoveAndDoesNotDodge() {
	still := goblinSheet()
	still.SpeedFeet = 0
	host := turntest.New(sheetFacts{alice: {SpeedFeet: 30}, goblin: still}, &swingRecorder{}, nil)
	enc, _ := s.corridor(20, host, host.Actors(quietMover{}, false), flight(true, encounter.CorneredDodge))

	s.endTurn(enc)

	s.Empty(host.Dashes, "nowhere it could run")
	s.Empty(host.Dodges, "it cannot move, which is not being cornered")
	s.Equal(1, host.Left(goblin).ActionsLeft)
	stayed := s.beats(enc, encounter.BeatStayed)
	s.Require().Len(stayed, 1)
	s.Equal(map[string]any{
		"beat": encounter.BeatStayed, "member": string(goblin), "cause": coTurned.String(),
		"why": "cannot move: it has no movement this turn",
	}, stayed[0])
}

// THE HOST'S ACTORS ARE BOUND AT LOAD AND AT REBIND, because session loads
// the encounter for every verb: this is the path every Dodge and every run in
// play takes. A cornered Dodge and a run, each after a load, and each after a
// rebind of a load that was given neither.
func (s *CorneredSuite) TestTheDodgerAndTheDasherSurviveALoadAndARebind() {
	cases := []struct {
		name   string
		cells  int
		intent encounter.Routed
		asked  func(h *turntest.Host) []encounter.MemberID
	}{
		{"a cornered Dodge", 2, flight(true, encounter.CorneredDodge), func(h *turntest.Host) []encounter.MemberID { return h.Dodges }},
		{"a run", 20, flight(true, encounter.CorneredDodge), func(h *turntest.Host) []encounter.MemberID { return h.Dashes }},
	}
	for _, tc := range cases {
		for _, rebind := range []bool{false, true} {
			name := tc.name + " after a load"
			if rebind {
				name += " and a rebind"
			}
			s.Run(name, func() {
				host := s.host()
				actors := host.Actors(quietMover{}, false)
				enc, driver := s.corridor(tc.cells, host, actors, tc.intent)

				given := actors
				if rebind {
					given.Dodger, given.Dasher = nil, nil
				}
				loaded, err := encounter.LoadEncounter(&encounter.LoadEncounterInput{
					Data: enc.ToData(), Capabilities: corridorCaps(host, given, driver),
				})
				s.Require().NoError(err)
				if rebind {
					s.Require().NoError(loaded.Rebind(&encounter.RebindInput{Capabilities: corridorCaps(host, actors, driver)}))
				}

				s.endTurn(loaded)

				s.Equal([]encounter.MemberID{goblin}, tc.asked(host))
			})
		}
	}
}

// AN APPROACH CAN BE CORNERED TOO. A walker sent toward alice with its own
// kin standing in every cell between them can pass through them and stop on
// none: nothing it can stand on is nearer, it has not arrived, and it Dodges.
func (s *CorneredSuite) TestAnApproachWithNowhereNearerIsCorneredAndDodges() {
	host := turntest.New(sheetFacts{
		alice: {SpeedFeet: 30}, goblin: goblinSheet(), "kin-1": goblinSheet(), "kin-2": goblinSheet(),
	}, &swingRecorder{}, nil)
	toward := encounter.Routed{
		Policy: encounter.MoveToward, Anchor: alice, Cause: coTurned,
		Kind: encounter.MoveCompelled, Cornered: encounter.CorneredDodge,
	}
	driver := &scriptedDriver{intents: []encounter.TurnIntent{toward}}
	enc, err := encounter.NewEncounter(&encounter.SetupInput{
		Field: encounter.FieldInput{
			Canvas:  openAir(),
			Regions: []encounter.RegionInput{rectRegion("corridor", 0, 0, 4, 1)},
		},
		Members: []encounter.MemberInput{
			{ID: alice, Kind: encounter.KindPlayer, Position: coCell(0)},
			{ID: goblin, Kind: encounter.KindMonster, Position: coCell(3), Behaviors: ordinaryBehavior(nil)},
			{ID: "kin-1", Kind: encounter.KindMonster, Position: coCell(1), Behaviors: ordinaryBehavior(nil)},
			{ID: "kin-2", Kind: encounter.KindMonster, Position: coCell(2), Behaviors: ordinaryBehavior(nil)},
		},
		Endings:      []encounter.EndingInput{{Key: "withdrawn", Trigger: encounter.TriggerExternal{}}},
		Capabilities: corridorCaps(host, host.Actors(quietMover{}, false), driver),
	})
	s.Require().NoError(err)

	s.endTurn(enc)

	s.Equal(coCell(3), whereIs(s.T(), enc, goblin))
	s.Equal([]encounter.MemberID{goblin}, host.Dodges, "cornered short of her: it dodges")
	stayed := s.beats(enc, encounter.BeatStayed)
	s.Require().NotEmpty(stayed)
	s.Equal(true, stayed[0]["dodged"])
	s.Contains(stayed[0]["why"], "nowhere nearer")
}
