// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"context"
	"encoding/json"

	dndevents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// A giver can say `until: { save: { ability, dc } }`: the holder may throw
// the status off at the end of each of its own turns (rpg-project#1694).

const (
	// heldFastDoc is Held Fast: disadvantage on attacks; it ends at a rest.
	heldFastDoc = `{"name":"Held Fast","changes":[{"disadvantage":"attacks"}],"maintenance":[{"ends_on":"rest"}],"again":"ignored"}`
	// heldFastSaveLibrary is the whole library Compile gives it with a
	// constitution save of 13.
	heldFastSaveLibrary = `{"benefit_sets":{"changes":["change-0"]},"definitions":{"held-fast":{"benefits":[{"key":"changes","set":"changes"}],"coordinator":"recipient","maintenance":[{"key":"ends-0","part":"ends-0"},{"key":"save","part":"save"}],"name":"Held Fast"}},"parts":{"change-0":{"kind":"disadvantage","params":{"on":"attack","side":"by_holder"}},"ends-0":{"kind":"end_on","params":{"beat":"rest","reason":"rested"}},"save":{"kind":"end_on_save","params":{"ability":"con","dc":13}}}}`
	// heldFastPlainLibrary is today's library for it with no until, by hand.
	heldFastPlainLibrary = `{"benefit_sets":{"changes":["change-0"]},"definitions":{"held-fast":{"benefits":[{"key":"changes","set":"changes"}],"coordinator":"recipient","maintenance":[{"key":"ends-0","part":"ends-0"}],"name":"Held Fast"}},"parts":{"change-0":{"kind":"disadvantage","params":{"on":"attack","side":"by_holder"}},"ends-0":{"kind":"end_on","params":{"beat":"rest","reason":"rested"}}}}`
)

func (s *statusSuite) compileHeldFast(until *status.Until) (*status.CompileOutput, error) {
	return status.Compile(&status.CompileInput{ID: "held-fast", Status: json.RawMessage(heldFastDoc), Until: until})
}

// A save alone is a giving: the part carries the ability and the difficulty by
// exact text, and a count of turns beside it is its own part.
func (s *statusSuite) TestCompileWithUntilSaveCarriesThePartByItsParameterText() {
	out, err := s.compileHeldFast(&status.Until{Save: &status.UntilSave{Ability: "constitution", DC: 13}})
	s.Require().NoError(err)
	s.Equal(heldFastSaveLibrary, string(out.Library))

	both, err := s.compileHeldFast(&status.Until{Turns: turns(2), Save: &status.UntilSave{Ability: "wisdom", DC: 8}})
	s.Require().NoError(err)
	s.Contains(string(both.Library), `"turns":{"kind":"duration","params":{"turn_ends":2}}`)
	s.Contains(string(both.Library), `"save":{"kind":"end_on_save","params":{"ability":"wis","dc":8}}`)
	s.Contains(string(both.Library), `{"key":"turns","part":"turns"},{"key":"save","part":"save"}`)
}

// Additive: with no until, exactly today's output.
func (s *statusSuite) TestAGivingWithNoSaveIsExactlyWhatItWasBefore() {
	out, err := s.compileHeldFast(nil)
	s.Require().NoError(err)
	s.Equal(heldFastPlainLibrary, string(out.Library))
}

func (s *statusSuite) TestUntilSaveIsRefusedByItsSentence() {
	_, err := s.compileHeldFast(&status.Until{Save: &status.UntilSave{Ability: "constitution", DC: 13}})
	s.Require().NoError(err, "the same giving with an ability and a difficulty compiles")
	const bad = `status: not a status this engine can run: `
	for name, tc := range map[string]struct {
		save status.UntilSave
		says string
	}{
		"unknown ability": {status.UntilSave{Ability: "luck", DC: 13}, bad + `until.save.ability: "luck" is not one of: "strength", "dexterity", "constitution", "intelligence", "wisdom", "charisma"`},
		"no ability":      {status.UntilSave{DC: 13}, bad + `until.save.ability: "" is not one of: "strength", "dexterity", "constitution", "intelligence", "wisdom", "charisma"`},
		"difficulty 0":    {status.UntilSave{Ability: "constitution", DC: 0}, bad + `until.save.dc: must be a whole number from 1 to 30`},
		"difficulty 31":   {status.UntilSave{Ability: "constitution", DC: 31}, bad + `until.save.dc: must be a whole number from 1 to 30`},
	} {
		s.Run(name, func() {
			_, err := s.compileHeldFast(&status.Until{Save: &tc.save})
			s.Require().ErrorIs(err, status.ErrBadStatus)
			s.Equal(tc.says, err.Error())
		})
	}
	for _, edge := range []int{1, 30} {
		_, err := s.compileHeldFast(&status.Until{Save: &status.UntilSave{Ability: "constitution", DC: edge}})
		s.Require().NoError(err, edge)
	}
}

// THE OWNER REMOVED WITH "saved" ENDS THE GIVING: the part asks, a success
// published as the removal the follow-up says ends the status, and the holder's
// disadvantage is gone. (The same reader shows it held first.)
func (s *statusSuite) TestAHeldStatusThatAsksEndsWhenItsOwnerIsRemovedAsSaved() {
	w := s.world()
	compiled, err := s.compileHeldFast(&status.Until{Save: &status.UntilSave{Ability: "constitution", DC: 13}})
	s.Require().NoError(err)
	s.giveStatusTo(w, 1, compiled, "held-fast-app")
	s.heldFastPair(s.attackTrace(w, "B", "A", true), "held")

	asked := &dndevents.TurnEndChecksEvent{SubjectID: "B", Round: 1}
	s.Require().NoError(dndevents.TurnEndChecksTopic.On(w.bus).Publish(context.Background(), asked))
	s.Require().Len(asked.FollowUps, 1)
	owner := asked.FollowUps[0].OnSuccess.Owner
	s.Equal("saved", asked.FollowUps[0].OnSuccess.Reason)
	s.Require().NoError(dndevents.ConditionRemovedTopic.On(w.bus).Publish(context.Background(), dndevents.ConditionRemovedEvent{
		MemberID: owner.MemberID, ConditionRef: owner.ConditionRef, SourceID: owner.SourceID, Reason: "saved"}))

	s.straight(s.attackTrace(w, "B", "A", true), "after the owner is removed as saved")
}

// heldFastPair asserts the trace is two d20s, the lower kept, under rule
// disadvantage, brought by the status named Held Fast.
func (s *statusSuite) heldFastPair(trace *dndevents.DiceTrace, msg string) {
	s.Require().NotNil(trace.Keep, "%s: no keep rule at all", msg)
	s.Equal(dndevents.KeepDisadvantage, trace.Keep.Rule, msg)
	s.Equal([]int{17, 4}, trace.OriginalRolls, "%s: both faces", msg)
	s.Require().Len(trace.Keep.Imposed, 1, msg)
	s.Equal("Held Fast", trace.Keep.Imposed[0].Name, msg)
}
