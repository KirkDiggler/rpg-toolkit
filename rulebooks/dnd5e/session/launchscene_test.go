// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/mind/behavior"
	"github.com/KirkDiggler/rpg-toolkit/mind/machine"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// launchscene_test.go is how this package's suites start a run since Launch
// became the only host verb that does (rpg-project#542, R7). A suite that used
// to say "start a session in this world, join these players, spawn these
// monsters" now says one scene and launches it: the same board a host's
// compiled dungeon would give, with nobody placed by a second verb.

// testSession is the run id a scene launches under unless it names another.
const testSession = "sess"

// sceneSeat is one party member and the authored cell they start on.
type sceneSeat struct {
	ID string
	// At is an authored offset [col,row], as [dungeonspec.Seat.At] is.
	At spatial.Position
}

// scene is a run in a form a suite can write down: the floor, the party
// already saved in the fake repository, the monsters on the board, and the
// endings the dungeon declares beside the ones every launch declares.
type scene struct {
	// Session is the run's id; empty means [testSession].
	Session string
	Field   encounter.FieldInput
	// Party are characters already saved in the fake repository, in seat order.
	Party    []sceneSeat
	Monsters []dungeonspec.MonsterPlacement
	// Endings are the dungeon's own. A launch declares [session.EndingWithdrawn]
	// (and [session.EndingBossDown]) itself, so a scene that lists it is read
	// as having listed it once.
	Endings []encounter.EndingInput
	// Statuses are the world's words for the statuses the scene's site
	// names, by id: a site writes none (rpg-project#1932), so the host's
	// world holds them ([withWorld]). A status a line or a state gives that
	// the scene does not list is the world's in the fixtures' words
	// ([fixtureStatusWords]).
	Statuses map[string]json.RawMessage
}

// fixtureStatusWords are the statuses the fixtures' lines give, by id, in
// the world's words for each: one id, one block, whatever line names it.
var fixtureStatusWords = map[string]string{
	"held": heldStatus, "snared": snaredStatus, "warmed-up": warmedUp, "feasted": feasted,
	"asleep": asleepStatus, "guard-asleep": asleepStatus, "act-only": actOnlyStatus,
	"silence": silenceStatus, "unnoticing": unnoticingStatus, "prayed": prayed,
}

// sceneStatuses is the world's words a scene plays with: the scene's own,
// and each status a monster's line or state gives that the scene leaves to
// the fixtures' words. Nil when there are none.
func sceneStatuses(sc scene) map[string]json.RawMessage {
	listed := map[string]json.RawMessage{}
	for id, doc := range sc.Statuses {
		listed[id] = doc
	}
	give := func(c encounter.Consequence) {
		if c.ApplyStatus == nil {
			return
		}
		id := c.ApplyStatus.ID
		if _, ok := listed[id]; ok {
			return
		}
		if doc, ok := fixtureStatusWords[id]; ok {
			listed[id] = json.RawMessage(doc)
		}
	}
	for _, monster := range sc.Monsters {
		for _, option := range monster.Options {
			for _, grant := range option.Grants {
				give(grant.Consequence)
			}
		}
		for _, consequences := range monster.Outcomes {
			for _, c := range consequences {
				give(c)
			}
		}
	}
	if len(listed) == 0 {
		return nil
	}
	return listed
}

// launchScene compiles nothing: it builds the dungeonspec.Compiled literal
// (Field, PartyStart from Party, Monsters, Endings) and calls Launch.
func launchScene(t *testing.T, m *session.Manager, sc scene) *session.LaunchOutput {
	t.Helper()
	out, err := hostLaunch(m, context.Background(), sceneInput(sc))
	require.NoError(t, err, "launching the scene")
	return out
}

// sceneInput is the LaunchInput a scene stands for, for a test whose subject
// is the launch itself failing.
func sceneInput(sc scene) *session.LaunchInput {
	id := sc.Session
	if id == "" {
		id = testSession
	}
	seats := make([]dungeonspec.Seat, 0, len(sc.Party))
	party := make([]string, 0, len(sc.Party))
	for _, seat := range sc.Party {
		seats = append(seats, dungeonspec.Seat{At: seat.At})
		party = append(party, seat.ID)
	}
	// A launch declares the party withdrawing itself; a scene that wrote it
	// down too is not declaring it twice.
	endings := make([]encounter.EndingInput, 0, len(sc.Endings))
	for _, ending := range sc.Endings {
		if ending.Key != session.EndingWithdrawn {
			endings = append(endings, ending)
		}
	}
	return &session.LaunchInput{
		Session: id,
		Dungeon: withWorld(&dungeonspec.Compiled{
			Field:      sc.Field,
			PartyStart: seats,
			Monsters:   sc.Monsters,
			Endings:    endings,
		}, sceneStatuses(sc)),
		Party: party,
	}
}

// monsterAt is a placement of a monster ref on an authored cell, member id and
// all, the way the compile mints them.
func monsterAt(id, ref string, col, row int) dungeonspec.MonsterPlacement {
	return dungeonspec.MonsterPlacement{
		Ref: ref, ID: id, MemberID: id, At: spatial.Position{X: float64(col), Y: float64(row)},
		Behaviors: ordinaryBehavior(fixtureCombatTable()),
	}
}

// ordinaryBehavior is explicit test configuration, not a session default or
// test-only runner. Real source-boundary tests load complete authored YAML.
func ordinaryBehavior(table encounter.Table) *encounter.BehaviorInput {
	if len(table) == 0 {
		return nil
	}
	return &encounter.BehaviorInput{Instances: []encounter.BoundBehavior{{Instance: behavior.InstanceSpec{
		ID: "policy", Table: table,
		Recipe: machine.Recipe{Ref: core.Ref{Module: "test", Type: "behaviors", ID: "ordinary"}, Initial: "ready",
			States: map[string]machine.State{"ready": {Transitions: []machine.Transition{
				{On: "time", Do: []machine.Act{{Pick: "time"}}},
				{On: "turn", Do: []machine.Act{{Pick: "time"}}},
			}}}},
	}}}}
}

func fixtureCombatTable() encounter.Table {
	return encounter.Table{encounter.AnswerTime: {
		{Weight: 3, When: []encounter.When{{Deed: "fled", Within: 3}}, Away: &encounter.Selector{Word: encounter.SelectorActor}},
		{Weight: 3, When: []encounter.When{{Deed: "attacked", Within: 3}}, Attack: &encounter.Selector{Word: encounter.SelectorAttacker}},
		{Weight: 1, When: []encounter.When{{Enemy: encounter.EnemyReach}}, Attack: &encounter.Selector{Word: encounter.SelectorEnemy}},
		{Weight: 1, When: []encounter.When{{Enemy: encounter.EnemySeen}}, Toward: &encounter.Selector{Word: encounter.SelectorEnemy}},
		{Weight: 1, When: []encounter.When{{Enemy: encounter.EnemyRemembered}}, Toward: &encounter.Selector{Word: encounter.SelectorEnemy}},
		{Weight: 1, When: []encounter.When{{Enemy: encounter.EnemyNone}}, Hold: true},
	}}
}

// seatAt is a party seat on an authored cell.
func seatAt(id string, col, row int) sceneSeat {
	return sceneSeat{ID: id, At: spatial.Position{X: float64(col), Y: float64(row)}}
}

// authoredOf is the authored offset [col,row] of a pointy-top axial cell: the
// frame verbs speak, turned back into the frame a scene is written in.
func authoredOf(axial spatial.Position) spatial.Position {
	r := int(axial.Y)
	return spatial.Position{X: axial.X + float64((r-(r&1))/2), Y: axial.Y}
}

// launchOnClock launches the scene, then moves the named members from the
// world clock into one authored turn clock on the stored run.
//
// A fight forms from contact, and the scenes that use this are not about how
// one forms: they want the swing, the cast or the walk of a turn that is
// already someone's. So the clock is authored directly on the stored world,
// exactly as these suites always did, so initiative never consumes the dice
// whose exact faces they assert. The board itself — who stands where, with
// which sheet — is the launch's own.
func launchOnClock(
	t *testing.T, m *session.Manager, stored *fakeEncounters, sc scene, order []string, active int,
) *session.LaunchOutput {
	t.Helper()
	out := launchScene(t, m, sc)
	authorTurnClock(t, stored, sceneInput(sc).Session, order, active)
	return out
}

// authorTurnClock replaces the stored run's clock for the named members with
// one authored turn clock whose active member is order[active].
func authorTurnClock(t *testing.T, stored *fakeEncounters, run string, order []string, active int) {
	t.Helper()
	data, ok := stored.byID[run]
	require.True(t, ok, "no stored run %q to author a clock on", run)
	ids := make([]core.EntityID, 0, len(order))
	for _, member := range order {
		delete(data.Clock.Budgets, core.EntityID(member))
		ids = append(ids, core.EntityID(member))
	}
	raw, err := json.Marshal([]struct {
		Order     []core.EntityID `json:"order"`
		ActiveIdx int             `json:"active_idx"`
		Round     int             `json:"round"`
	}{{Order: ids, ActiveIdx: active, Round: 1}})
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal(raw, &data.Bubbles))
	// A fight nobody rolled for: the save says so and loads (rpg-project#1068).
	data.Initiative = make([]encounter.BubbleInitiativeData, len(data.Bubbles))
}

// seedRun writes a run straight into the fake stores, for the few scenes whose
// subject cannot be reached through Launch because it IS a stored shape a
// launch never produces: a bounded retention, a hand-edited log, a record an
// older writer left. Every use names why, beside the call.
func seedRun(t *testing.T, sessions *fakeSessions, encounters *fakeEncounters, run string, world *encounter.EncounterData) {
	t.Helper()
	require.NoError(t, encounters.SaveEncounter(context.Background(), run, world))
	require.NoError(t, sessions.SaveSession(context.Background(), &session.SessionData{ID: run, Encounter: run}))
}
