// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"context"
	"encoding/json"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	dndevents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// A status kept up by its giver (rpg-project#1696): `kept_by: giver` puts the
// giving's own record, with every ending the author wrote, on the one who gave
// it; the receiver holds only what it changes.

const (
	// keptBlessingDoc is Kathy's blessing: advantage on saving throws, kept up
	// by its giver; it ends at a rest, when it takes damage, or when dropped to zero.
	keptBlessingDoc = `{"name":"Kathy's blessing","kept_by":"giver","changes":[{"advantage":"saves"}],"maintenance":[{"ends_on":"rest"},{"ends_on":"damaged"},{"ends_on":"dropped to zero"}],"again":"refused"}`
	// keptBlessingLibrary is the whole library Compile gives it: the
	// coordinator is the user, and the giving's own record ends when its last
	// receiver has left.
	keptBlessingLibrary = `{"benefit_sets":{"changes":["change-0"]},"definitions":{"kathys-blessing":{"benefits":[{"key":"changes","set":"changes"}],"coordinator":"user","maintenance":[{"key":"ends-0","part":"ends-0"},{"key":"ends-1","part":"ends-1"},{"key":"ends-2","part":"ends-2"},{"key":"empty","part":"empty"}],"name":"Kathy's blessing"}},"parts":{"change-0":{"kind":"advantage","params":{"on":"saving_throw"}},"empty":{"kind":"until_empty"},"ends-0":{"kind":"end_on","params":{"beat":"rest","reason":"rested"}},"ends-1":{"kind":"end_on","params":{"beat":"damage_received","reason":"damaged"}},"ends-2":{"kind":"end_on","params":{"beat":"dropped_to_zero","reason":"dropped_to_zero"}}}}`
	// ownBlessingDoc and ownBlessingLibrary are the same status without the
	// word: today's output, by hand.
	ownBlessingDoc     = `{"name":"Kathy's blessing","changes":[{"advantage":"saves"}],"maintenance":[{"ends_on":"rest"},{"ends_on":"damaged"},{"ends_on":"dropped to zero"}],"again":"refused"}`
	ownBlessingLibrary = `{"benefit_sets":{"changes":["change-0"]},"definitions":{"kathys-blessing":{"benefits":[{"key":"changes","set":"changes"}],"coordinator":"recipient","maintenance":[{"key":"ends-0","part":"ends-0"},{"key":"ends-1","part":"ends-1"},{"key":"ends-2","part":"ends-2"}],"name":"Kathy's blessing"}},"parts":{"change-0":{"kind":"advantage","params":{"on":"saving_throw"}},"ends-0":{"kind":"end_on","params":{"beat":"rest","reason":"rested"}},"ends-1":{"kind":"end_on","params":{"beat":"damage_received","reason":"damaged"}},"ends-2":{"kind":"end_on","params":{"beat":"dropped_to_zero","reason":"dropped_to_zero"}}}}`
)

// With the word the coordinator is the user and the output says so; without
// it, exactly today's library and a false field (a named field of the pure
// Compile, with the true case just above it).
func (s *statusSuite) TestCompileWithKeptByGiverPutsTheGivingOnItsUser() {
	kept, err := status.Compile(&status.CompileInput{AllowUnreleased: true, ID: "kathys-blessing", Status: json.RawMessage(keptBlessingDoc)})
	s.Require().NoError(err)
	s.Equal(keptBlessingLibrary, string(kept.Library))
	s.True(kept.KeptByGiver)

	own, err := status.Compile(&status.CompileInput{AllowUnreleased: true, ID: "kathys-blessing", Status: json.RawMessage(ownBlessingDoc)})
	s.Require().NoError(err)
	s.Equal(ownBlessingLibrary, string(own.Library))
	s.False(own.KeptByGiver)
}

func (s *statusSuite) TestKeptByIsRefusedByItsSentence() {
	_, err := status.Compile(&status.CompileInput{AllowUnreleased: true, ID: "kathys-blessing", Status: json.RawMessage(keptBlessingDoc)})
	s.Require().NoError(err, "the same status with the word compiles")
	const bad = `status: not a status this engine can run: `
	for name, tc := range map[string]struct{ doc, says string }{
		"another value": {`{"name":"B","kept_by":"owner","changes":[{"advantage":"saves"}],"maintenance":[{"ends_on":"rest"}],"again":"refused"}`,
			bad + `kept_by: "owner" is not one of: "giver"`},
		"a status that holds nothing": {`{"name":"Warm","kept_by":"giver","when_given":[{"heal":3}]}`,
			bad + `kept_by: a status with no changes holds nothing, so there is nothing to keep up: remove kept_by`},
	} {
		s.Run(name, func() {
			_, err := status.Compile(&status.CompileInput{AllowUnreleased: true, ID: "b", Status: json.RawMessage(tc.doc)})
			s.Require().ErrorIs(err, status.ErrBadStatus)
			s.Equal(tc.says, err.Error())
		})
	}
}

func (s *statusSuite) TestKeptByGiverSaysItself() {
	out, err := s.say("kathys-blessing", keptBlessingDoc)
	s.Require().NoError(err)
	s.Equal("Kathy's blessing: advantage on saving throws. It ends at the next rest, or ends when its holder takes damage, or ends when the holder drops to zero hit points. It is kept up by the one who gave it: what ends it is its keeper's. A second giving is refused while it is held.", out.Sentence)
	s.Equal(status.SaidPart{Path: "kept_by", Text: "kept up by the one who gave it"}, out.Parts[4])
}

// giveKept gives a compiled status from member index giver to member index
// receiver: the giver is the definition's user, the receiver its recipient.
// The coordinator's event is about the giver, the recipient's about the receiver.
func (s *statusSuite) giveKept(w *world, giver, receiver int, compiled *status.CompileOutput, applicationID string) {
	ctx := context.Background()
	defs, err := conditions.CompileDefinitions(&conditions.CompileDefinitionsInput{Data: compiled.Library})
	s.Require().NoError(err)
	origin := dndevents.ConditionOrigin{Ref: core.Ref{Module: "site", Type: "statuses", ID: compiled.DefinitionID}, EntityID: "site"}
	bound, err := conditions.BindDefinition(&conditions.BindDefinitionInput{Definitions: defs.Definitions, DefinitionID: compiled.DefinitionID,
		UserID: w.sheets[giver].GetID(), RecipientID: w.sheets[receiver].GetID(), ApplicationID: applicationID, Origin: origin})
	s.Require().NoError(err)
	prepared, err := conditions.PrepareApplication(&conditions.PrepareApplicationInput{ID: applicationID, CoordinatorID: bound.CoordinatorID, Spec: bound.Spec, Origin: origin, Existing: w.held()})
	s.Require().NoError(err)
	owner, err := conditions.CreateApplication(&conditions.CreateApplicationInput{Prepared: prepared})
	s.Require().NoError(err)
	s.Require().NoError(dndevents.ConditionAppliedTopic.On(w.bus).Publish(ctx, dndevents.ConditionAppliedEvent{Target: w.sheets[giver], Condition: owner.Condition, ApplicationID: applicationID}))
	made, err := conditions.CreateRecipient(&conditions.CreateRecipientInput{Prepared: prepared, SpecIndex: 0})
	s.Require().NoError(err)
	s.Require().NoError(dndevents.ConditionAppliedTopic.On(w.bus).Publish(ctx, dndevents.ConditionAppliedEvent{Target: w.sheets[receiver], Condition: made.Condition, ApplicationID: applicationID}))
	_, err = w.binding.FinalizeRecipient(ctx, &conditions.FinalizeRecipientInput{ApplicationID: applicationID, Key: made.Candidate.Key, Delivered: true})
	s.Require().NoError(err)
	s.Require().NoError(w.binding.CheckComplete())
}

// describeOf is what one member's held conditions read, by the name each is
// held under.
func (s *statusSuite) describeOf(w *world, who int) map[string][]*conditions.DescribeConditionOutput {
	out := map[string][]*conditions.DescribeConditionOutput{}
	for _, c := range w.sheets[who].GetConditions() {
		d, err := conditions.DescribeCondition(&conditions.DescribeConditionInput{Condition: c})
		s.Require().NoError(err)
		out[d.Display.Name] = append(out[d.Display.Name], d)
	}
	return out
}

// GIVEN BY ONE MEMBER TO ANOTHER: the receiver's record reads who keeps it; the
// keeper's record carries the endings; a status that is not kept reads no keeper.
func (s *statusSuite) TestAKeptStatusReadsItsKeeperAndTheKeeperHoldsItsEndings() {
	w := s.world()
	kept, err := status.Compile(&status.CompileInput{AllowUnreleased: true, ID: "kathys-blessing", Status: json.RawMessage(keptBlessingDoc)})
	s.Require().NoError(err)
	s.giveKept(w, 0, 1, kept, "kept-app")

	receiver := s.describeOf(w, 1)["Kathy's blessing"]
	s.Require().Len(receiver, 1, "the receiver holds one record of it")
	s.Equal("A", receiver[0].Display.Keeper)
	s.Equal([]string{"advantage on saving throws"}, receiver[0].Does)
	keeper := s.describeOf(w, 0)["Kathy's blessing"]
	s.Require().Len(keeper, 1, "the keeper holds the giving's own record")
	s.Equal([]string{"at a rest", "when its holder takes damage", "when its holder drops to zero hit points", "when the last one sharing it has left"}, keeper[0].Ends)
	s.Equal("", keeper[0].Display.Keeper, "the keeper's own record names no keeper")

	// A status that is not kept: no keeper, read by the same reader.
	plain, err := status.Compile(&status.CompileInput{AllowUnreleased: true, ID: "held-fast", Status: json.RawMessage(heldFastDoc)})
	s.Require().NoError(err)
	s.giveStatusTo(w, 1, plain, "plain-app")
	for _, d := range s.describeOf(w, 1)["Held Fast"] {
		s.Equal("", d.Display.Keeper)
	}
}

// THE RECEIVER'S RECORD REMOVED ALONE leaves nothing behind on the keeper:
// the giving's own record ends when its last receiver has left.
func (s *statusSuite) TestAKeptStatusWhoseReceiverIsRemovedLeavesNothingOnItsKeeper() {
	w := s.world()
	kept, err := status.Compile(&status.CompileInput{AllowUnreleased: true, ID: "kathys-blessing", Status: json.RawMessage(keptBlessingDoc)})
	s.Require().NoError(err)
	s.giveKept(w, 0, 1, kept, "kept-app")
	s.Equal(1, len(w.sheets[0].GetConditions()), "the keeper holds the giving's own record")
	var receiver *conditions.LinkedCondition
	for _, c := range w.sheets[1].GetConditions() {
		receiver = c.(*conditions.LinkedCondition)
	}
	s.Require().NotNil(receiver)
	address := conditions.ConditionAddressOf(w.sheets[1].GetID(), receiver)

	s.Require().NoError(dndevents.ConditionRemovedTopic.On(w.bus).Publish(context.Background(), dndevents.ConditionRemovedEvent{
		MemberID: address.MemberID, ConditionRef: address.ConditionRef, SourceID: address.SourceID, Reason: "dispelled"}))

	s.Equal(0, len(w.sheets[0].GetConditions()), "the keeper's record ended with its last receiver")
}
