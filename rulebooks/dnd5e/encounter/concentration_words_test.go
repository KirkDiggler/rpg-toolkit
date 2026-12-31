// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter_test

import (
	"encoding/json"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
)

// Door: Record, a break. A concentration break may carry the rules' words
// for why the hold ended (rpg-project#2071), on its concentration-ended
// beat only, carried as given and never read here: the reason id stays
// beside it. A break with no words writes no key.
func (s *RecordCastSuite) TestABreakCarriesItsWordsOnItsOwnBeat() {
	enc := s.scene(everyoneStanding{})
	broken := brokenByDamage()
	broken.Reason = "damaged"
	broken.Description = "its holder failed to keep concentrating"

	out, err := recordOne(enc, theSkeletonHits(broken))
	s.Require().NoError(err)
	entries := s.storyEntries(enc, castBard, out.FollowUpSeqs)
	s.Equal(
		`{"beat":"concentration_ended","caster":"bard",`+
			`"spell":{"ref":"dnd5e:spells:true-strike","name":"True Strike"},"reason":"damaged",`+
			`"description":"its holder failed to keep concentrating"}`,
		string(entries[1].Payload),
	)
	for i, entry := range entries {
		if i == 1 {
			continue
		}
		s.NotContains(string(entry.Payload), "failed to keep concentrating", "the words ride the break's beat alone")
	}

	plain := s.scene(everyoneStanding{})
	out, err = recordOne(plain, theSkeletonHits(brokenByDamage()))
	s.Require().NoError(err)
	var beat map[string]json.RawMessage
	s.Require().NoError(json.Unmarshal(s.storyEntries(plain, castBard, out.FollowUpSeqs)[1].Payload, &beat))
	s.NotContains(beat, "description", "no words, no key")
}

// Door: RecordCast, a break. The words ride a cast's break the same way.
func (s *RecordCastSuite) TestACastsBreakCarriesItsWords() {
	enc := s.scene(everyoneStanding{})
	recast := brokenByDamage()
	recast.Reason, recast.Description, recast.Save = "recast", "a new casting took its place", nil
	recast.Removed = []encounter.ActivationResult{theOwnerItself()}

	out, err := enc.RecordCast(&encounter.RecordCastInput{
		Actor: castBard, Spell: viciousMockery,
		Targets:             []encounter.CastTargetResult{{Target: castSkeleton, Save: failedSave(), Results: []encounter.ActivationResult{psychicDamage()}}},
		ConcentrationBreaks: []encounter.ConcentrationBreak{recast},
	})
	s.Require().NoError(err)
	found := false
	for _, entry := range s.storyEntries(enc, castBard, out.Seqs) {
		var beat struct {
			Beat        string `json:"beat"`
			Description string `json:"description"`
		}
		s.Require().NoError(json.Unmarshal(entry.Payload, &beat))
		if beat.Beat == encounter.BeatConcentrationEnded {
			s.Equal("a new casting took its place", beat.Description)
			found = true
		}
	}
	s.True(found, "the cast's break is told")
}
