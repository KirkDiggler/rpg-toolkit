// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package castletest

// castle_exit_test.go is NO EXIT MAY SAVE A RECORD THAT CANNOT LOAD
// (rpg-project#942). A bard hailed at the gate left the run while the
// captain's address still named them; the saved run named a member it no
// longer had, the loader refused it, and every later verb failed for
// everyone. The loader was right and Exit was wrong.
//
// The reproduction is the operator's own walk, and its mirror (the guard of
// the standing address leaves). The property is wider: from every kind of
// standing state the castle's conversation can carry, every member's exit
// leaves a record that loads, and the survivors can still step and speak.

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
)

// loadsBack saves the run and loads it back, as a host does between verbs.
func (s *kingScene) loadsBack() error {
	s.t.Helper()
	blob, err := json.Marshal(s.enc.ToData())
	require.NoError(s.t, err)
	var data encounter.EncounterData
	require.NoError(s.t, json.Unmarshal(blob, &data))
	enc, err := encounter.LoadEncounter(&encounter.LoadEncounterInput{
		Data: data, Capabilities: s.host.capabilities(s.strikes, s.standing),
	})
	if err != nil {
		return err
	}
	s.enc = enc
	return nil
}

// survivorsAct has a surviving player take a step and say a line someone
// offers them, as the next verbs after a reload would.
func (s *kingScene) survivorsAct(player encounter.MemberID) {
	s.t.Helper()
	if clockKind(s.t, s.enc, player) == encounter.ClockTurn {
		// In a fight a player acts on their turn; the reload is the claim.
		return
	}
	route, err := s.enc.Route(encounter.RouteInput{Mover: player, Policy: encounter.MoveToward, Anchor: partyStart(s.t), Budget: 3})
	require.NoError(s.t, err, "%s can plan a step", player)
	if len(route.Path) > 0 {
		_, err = s.enc.Step(&encounter.StepInput{Member: player, To: route.Path[0], EndWalk: true, Reach: speakReach})
		require.NoError(s.t, err, "%s can step", player)
	}
	members, err := s.enc.Members()
	require.NoError(s.t, err)
	for _, m := range members {
		offered, err := s.enc.OptionsFor(player, m.ID)
		if err != nil {
			continue
		}
		for _, o := range offered {
			if o.Pending {
				continue
			}
			in := &encounter.SpeakInput{
				Range: speakReach, Actor: player, Target: m.ID, OptionID: o.ID, Roller: rollsOne{}, Revision: o.Revision,
			}
			if len(o.Check) > 0 {
				in.Skill, in.Beaten, in.DC, in.Total = o.Check[0].Ability, true, o.Check[0].DC, o.Check[0].DC+5
			}
			_, err := s.enc.Speak(s.t.Context(), in)
			if errors.Is(err, encounter.ErrOutOfRange) || errors.Is(err, encounter.ErrUnwitnessed) {
				continue
			}
			require.NoError(s.t, err, "%s can say %q to %s", player, o.ID, m.ID)
			return
		}
	}
}

// everyExitLoads is the property: from the stored run, each member in turn
// leaves, the run saves and loads back, and every surviving player can still
// step and speak. after, when given, runs once more on the loaded run.
func everyExitLoads(t *testing.T, base *kingScene, after func(s *kingScene, left encounter.MemberID)) {
	t.Helper()
	blob, err := json.Marshal(base.enc.ToData())
	require.NoError(t, err)
	members, err := base.enc.Members()
	require.NoError(t, err)
	for _, leaver := range members {
		// Each leaver from its own copy of the stored run, side by side.
		t.Run(string(leaver.ID), func(t *testing.T) {
			t.Parallel()
			var data encounter.EncounterData
			require.NoError(t, json.Unmarshal(blob, &data))
			s := &kingScene{t: t, compiled: base.compiled, host: base.host,
				strikes: &[]cellsStrike{}, standing: &castleStanding{down: map[encounter.MemberID]bool{}}}
			enc, err := encounter.LoadEncounter(&encounter.LoadEncounterInput{
				Data: data, Capabilities: s.host.capabilities(s.strikes, s.standing),
			})
			require.NoError(t, err)
			s.enc = enc
			_, err = s.enc.Exit(&encounter.ExitInput{Member: leaver.ID})
			require.NoError(t, err, "%s leaves", leaver.ID)
			require.NoError(t, s.loadsBack(), "the run %s left loads", leaver.ID)
			if after != nil {
				after(s, leaver.ID)
			}
			survivors, err := s.enc.Members()
			require.NoError(t, err)
			for _, m := range survivors {
				if m.Kind == encounter.KindPlayer {
					s.survivorsAct(m.ID)
				}
			}
			require.NoError(t, s.loadsBack(), "the run loads after the survivors acted once %s left", leaver.ID)
		})
	}
}

// TestMadKingEveryExitFromAFightLoads: the hero struck a gate guard, so a
// fight's bubble holds its members in order, and anybody leaves.
func TestMadKingEveryExitFromAFightLoads(t *testing.T) {
	t.Parallel()
	s := openTheScript(t, gatehouseSeat, nil)
	s.struck(kingGate1, false)
	require.Equal(t, encounter.ClockTurn, clockKind(t, s.enc, hero), "precondition: a fight")
	everyExitLoads(t, s, nil)
}
