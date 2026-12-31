// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"github.com/KirkDiggler/rpg-toolkit/play/record"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
)

// A check an activation made (rpg-project#2028, rpg-toolkit#3212) is told as
// its own `checked` beat between the activated beat and the results. The
// encounter decides who is told it (the checker alone, or the table) and
// which verdicts the checker may read; the fold carries what its recipient
// was told and derives nothing: no audience, no verdict, no pass.

const checkedAct = "activate:01HZZZZZZZZZZZZZZZZZZCHECK"

func checkedActivation(s *ActFoldSuite, checked map[string]any) []record.Entry {
	hide := map[string]string{"ref": "dnd5e:actions:hide", "name": "Hide"}
	return []record.Entry{
		s.beat(checkedAct, map[string]any{"beat": encounter.BeatActivated, "actor": "alice", "ability": hide}),
		s.beat(checkedAct, checked),
		s.beat(checkedAct, map[string]any{
			"beat": encounter.BeatActivationResult, "actor": "alice",
			"result": map[string]any{"kind": "status-given", "target": "alice", "ref": "dnd5e:statuses:hidden", "name": "Hidden"},
		}),
	}
}

// onlyActivation is the one activate act a fold made, failing on any other row.
func (s *ActFoldSuite) onlyActivation(acts []Act) ActivateAct {
	s.Require().Len(acts, 1, "the check folds into its activation: %+v", acts)
	s.Empty(acts[0].Undecoded)
	s.Equal(FamilyAct, acts[0].Family)
	a, ok := acts[0].Body.(ActivateAct)
	s.Require().True(ok, "%T", acts[0].Body)
	return a
}

// TestACheckAgainstWatchersFoldsIntoItsActivation: a Hide's Stealth, told to
// the hider alone, with the verdicts the encounter let her read. The roll
// stands against no single number; each verdict carries its own. Mutants: the
// beat dropped (Check nil), the verdicts not read, passed recomputed.
func (s *ActFoldSuite) TestACheckAgainstWatchersFoldsIntoItsActivation() {
	acts := foldActs("sess", "alice", ownStory(checkedActivation(s, map[string]any{
		"beat": encounter.BeatChecked, "checker": "alice", "skill": "stealth",
		"roll": 14, "total": 17,
		"verdicts": []map[string]any{{"watcher": "goblin", "dc": 12, "beaten": true}, {"watcher": "ogre", "dc": 18, "beaten": false}},
		// The rulebook's ruling, recorded as given: a beaten verdict and a
		// lost one still pass when the rulebook says so.
		"passed": true,
	})))

	a := s.onlyActivation(acts)
	s.Equal(AbilityRef{Ref: "dnd5e:actions:hide", Name: "Hide"}, a.Ability)
	s.Require().Len(a.Results, 1, "the result still folds after the check")
	s.Require().NotNil(a.Check, "the activation carries its check")
	s.Equal(Party{Kind: PartyMember, ID: "alice"}, a.Check.By)
	s.Equal("stealth", a.Check.Skill)
	s.Require().NotNil(a.Check.Roll)
	s.Equal(17, a.Check.Roll.Total)
	s.Equal([]int{14}, a.Check.Roll.Dice)
	s.Nil(a.Check.Roll.Against, "a check against watchers has no one number")
	s.Equal([]CheckVerdict{
		{Watcher: Party{Kind: PartyMember, ID: "goblin"}, DC: 12, Beaten: true},
		{Watcher: Party{Kind: PartyMember, ID: "ogre"}, DC: 18, Beaten: false},
	}, a.Check.Verdicts)
	s.True(a.Check.Passed, "passed is the rulebook's, never recomputed")
}

// TestACheckAgainstADCStandsAgainstIt: a table check (a Medicine check at a
// dying ally's side) is against one DC, and its roll says so. Mutant: the DC
// not carried onto the roll.
func (s *ActFoldSuite) TestACheckAgainstADCStandsAgainstIt() {
	acts := foldActs("sess", "alice", ownStory(checkedActivation(s, map[string]any{
		"beat": encounter.BeatChecked, "checker": "alice", "skill": "medicine",
		"roll": 6, "total": 8, "dc": 10, "passed": false,
	})))

	a := s.onlyActivation(acts)
	s.Require().NotNil(a.Check)
	s.Empty(a.Check.Verdicts)
	s.Require().NotNil(a.Check.Roll.Against)
	s.Equal(10, *a.Check.Roll.Against)
	s.Require().NotNil(a.Check.Roll.Beaten)
	s.False(*a.Check.Roll.Beaten)
	s.False(a.Check.Passed)
}

// TestACheckToldWithoutItsActivationStandsAsTheCheckersActivation: a
// recipient told the check but no open activation (the train began in an
// earlier story) still reads it, as the checker's activation, never an
// undecoded piece. Mutant: the beat left with no family.
func (s *ActFoldSuite) TestACheckToldWithoutItsActivationStandsAsTheCheckersActivation() {
	acts := foldActs("sess", "alice", ownStory([]record.Entry{
		s.beat(checkedAct, map[string]any{
			"beat": encounter.BeatChecked, "checker": "alice", "skill": "stealth",
			"roll": 3, "total": 6, "passed": false,
		}),
	}))

	a := s.onlyActivation(acts)
	s.Equal(Party{Kind: PartyMember, ID: "alice"}, a.By)
	s.Require().NotNil(a.Check)
	s.Equal("stealth", a.Check.Skill)
}
