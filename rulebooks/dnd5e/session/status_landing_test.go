// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

// status_landing_test.go is A CREATURE'S OWN MACHINE HEARING OF A STATUS AT
// ONCE, THROUGH THE SESSION (rpg-project#1656, ruling 38 on rpg-project#851): a
// verb that gives or ends a status on a creature steps its machine on
// `status_given:<id>` / `status_ended:<id>` in the same commit, before the save,
// so one save holds both. Played on testdata/a-status-gives-disadvantage-walk.yaml
// with the sparrer's machine rewritten to wait on `steady` (a fixture status,
// our placeholder, not the operator's content).

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
)

// sparrerWaitsOnSteady rewrites the sparrer's machine: calm, and loud once
// `steady` is given to it; loud again calm when it ends. A second giving in
// loud steps it to rowdy, so a second giving that LANDS can be seen.
const (
	sparringStatesWas = "      initial: fighting\n      states:\n        fighting:\n          transitions:\n" +
		"            - { on: time, do: [{ pick: time }] }\n            - { on: turn, do: [{ pick: time }] }\n"
	sparringStatesNow = "      initial: calm\n      states:\n        calm:\n          transitions:\n" +
		"            - { on: \"status_given:steady\", to: loud }\n" +
		"            - { on: time, do: [{ pick: time }] }\n            - { on: turn, do: [{ pick: time }] }\n" +
		"        loud:\n          transitions:\n" +
		"            - { on: \"status_ended:steady\", to: calm }\n            - { on: \"status_given:steady\", to: rowdy }\n" +
		"            - { on: time, do: [{ pick: time }] }\n            - { on: turn, do: [{ pick: time }] }\n" +
		"        rowdy:\n          transitions:\n            - { on: time, do: [{ pick: time }] }\n            - { on: turn, do: [{ pick: time }] }\n"
)

// newLandingScene is the walk site with the sparrer listening for `steady` and
// a line that gives it to the one it is said to.
func newLandingScene(t *testing.T, more ...string) *disScene {
	t.Helper()
	changes := []string{
		"      sparrer:\n        faction: sparrers\n", "      sparrer:\n        faction: sparrers\n        options:\n          - use: the-curses\n",
		"apply_status: { status: steady, to: speaker }", "apply_status: { status: steady, to: spoken_to }",
		sparringStatesWas, sparringStatesNow,
	}
	changes = append(changes, more...)

	return newDisScene(t, session.Driver(), changes...)
}

func (s *disScene) machineStateOf(member string) string {
	s.t.Helper()
	enc, err := s.mgr.LoadWorldForTest(context.Background(), s.run)
	require.NoError(s.t, err)

	return stateOf(s.t, enc, encounter.MemberID(member))
}

func TestALinesStatusLandsOnTheListenersMachine(t *testing.T) {
	s := newLandingScene(t)
	require.Equal(t, "calm", s.machineStateOf("sparrer"), "positive first: the sparrer starts in calm")

	s.sayTo("alice", "sparrer", "steady-me")

	require.Equal(t, []string{"steady"}, s.statusesOf("sparrer"), "it holds the status")
	require.Equal(t, "loud", s.machineStateOf("sparrer"), "and its own machine heard of it in the same verb, saved with it")
}

// A status that lasts rounds (a lapse) ends when the world's time passes it by
// (alice waits a round), and its end lands in the verb that ended it. A rest ends
// a PLAYER's statuses only: a monster is not rested, so a lapse is the end here.
func TestALapseEndsAStatusAndLandsStatusEnded(t *testing.T) {
	s := newLandingScene(t, "apply_status: { status: steady, to: spoken_to }", "apply_status: { status: steady, to: spoken_to, until: { rounds: 1 } }")
	s.sayTo("alice", "sparrer", "steady-me")
	require.Equal(t, "loud", s.machineStateOf("sparrer"), "positive first: given, it is loud")
	require.Equal(t, []string{"steady"}, s.statusesOf("sparrer"))

	_, err := s.mgr.Wait(context.Background(), &session.WaitInput{Session: s.run, Member: "alice"})
	require.NoError(t, err)

	require.Empty(t, s.statusesOf("sparrer"), "its rounds ran out")
	require.Equal(t, "calm", s.machineStateOf("sparrer"), "and its machine heard of the end in the same verb")
}

func TestASecondGivingLandsNothing(t *testing.T) {
	s := newLandingScene(t)
	s.sayTo("alice", "sparrer", "steady-me")
	require.Equal(t, "loud", s.machineStateOf("sparrer"), "positive first: the first giving landed")

	s.sayTo("alice", "sparrer", "steady-me")

	require.Equal(t, []string{"steady"}, s.statusesOf("sparrer"), "held once")
	require.Equal(t, "loud", s.machineStateOf("sparrer"), "a second giving changes nothing, so nothing lands (rowdy would say it did)")
}

func TestAPlayersCharacterLandsNothingAndTheVerbSucceeds(t *testing.T) {
	s := newLandingScene(t)
	s.sayTo("alice", "sparrer", "steady-me")
	require.Equal(t, "loud", s.machineStateOf("sparrer"), "positive first: a creature with a machine lands")

	s.say("alice", "steady-me")
	require.Equal(t, "loud", s.machineStateOf("sparrer"), "the verb succeeded")
}

// THE TABLE'S ROAD: a contest's failed save gives a guard the status, applied
// only once the verb returned nil, and his own machine hears of it in the same
// verb. Guard-2 listens for `status_given:drunk` (a routine of ours,
// placeholder); the same play also lets guard-1, who passed, hear nothing.
func TestATablesStatusLandsOnTheDrinkersMachine(t *testing.T) {
	const waiting = `behaviorDefinitions:
  hears-drink:
    recipe:
      ref: site:behaviors:hears-drink
      initial: calm
      states:
        calm:
          transitions:
            - { on: "status_given:drunk", to: loud }
        loud: {}
`
	site := append(append([]string{}, drunkStatus...),
		"games:\n  ladys-favor:", waiting+"games:\n  ladys-favor:",
		guard2Own, guard2Own+"        behaviors: [ { id: policy, use: hears-drink } ]\n")
	s := newContestSceneOn(t, contestSeats{bob: true, guards: true, stopAtOne: true}, site)
	state := func() string {
		enc, err := s.mgr.LoadWorldForTest(context.Background(), "sess")
		require.NoError(t, err)

		return stateOf(t, enc, "guard-2")
	}
	require.Equal(t, "calm", state(), "positive first: guard-2 listens and has heard nothing")

	_, err := s.play("alice", contestMove, 15)
	require.NoError(t, err)
	_, err = s.play("bob", contestMove, 8, 12, 5)
	require.NoError(t, err)

	require.True(t, s.guardHolds("guard-2", contestStatus), "guard-2 failed his save and holds the status")
	require.Equal(t, "loud", state(), "and his own machine heard of it in the same verb")
}

// A STATUS ANOTHER CREATURE'S MACHINE GIVES lands too (the review's probe,
// rpg-toolkit#2915): guard-1's machine, on seeing the sparrer (neutral to the
// garrison; the party is allied with it), gives it `steady` on entering
// `giving`. The status is made due in the verb's body and given at commit; the
// sparrer's own machine must hear of it in that verb, as it does when a line
// gives it. What stops a give-land-give chain is the one pass per verb: a status
// given while a landing's answers are carried out is taken in as seen, so it
// lands no further moment in that verb; the sparrer's own `loud` here gives
// nothing, and the pass ends.
const guardGivesWhatItSees = `behaviorDefinitions:
  giving-policy:
    recipe:
      ref: site:behaviors:giving-policy
      initial: watching
      states:
        watching:
          transitions:
            - on: seen
              when: { fact: { name: stance, op: eq, value: neutral } }
              to: giving
              reason: it saw the sparrer
        giving:
          transitions:
            - { on: time, to: watching, reason: it is done }
            - { on: turn, to: watching, reason: it is done }
    outcomes:
      giving:
        - apply_status: { status: steady, to: the_one_named }
`

func newMachineGivesScene(t *testing.T) *disScene {
	t.Helper()

	return newLandingScene(t,
		"behaviorDefinitions:\n  sparring-policy:", guardGivesWhatItSees+"  sparring-policy:",
		"  - between: [garrison, party]\n    stance: neutral\n",
		"  - between: [garrison, party]\n    stance: allied\n  - between: [garrison, sparrers]\n    stance: neutral\n",
		"      guard-1:\n        faction: garrison\n        options:\n          - use: the-curses\n",
		"      guard-1:\n        faction: garrison\n        options:\n          - use: the-curses\n        behaviors:\n          - id: policy\n            use: giving-policy\n        behaviorState: policy\n")
}

func TestAStatusAnotherCreaturesMachineGivesLandsOnTheReceiversMachine(t *testing.T) {
	s := newMachineGivesScene(t)
	require.Equal(t, "calm", s.machineStateOf("sparrer"), "positive first: the sparrer starts calm and holds nothing")
	require.Empty(t, s.statusesOf("sparrer"))

	for i := 0; i < 3 && len(s.statusesOf("sparrer")) == 0; i++ {
		_, err := s.mgr.Wait(context.Background(), &session.WaitInput{Session: s.run, Member: "alice"})
		require.NoError(t, err)
	}

	require.Equal(t, []string{"steady"}, s.statusesOf("sparrer"), "guard-1's machine gave it the status")
	require.Equal(t, "loud", s.machineStateOf("sparrer"), "and the sparrer's own machine heard of it in that verb")
}
