// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/core"
	generic "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	dndfx "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/effects"
	dndevents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// The rulebook's Poisoned, written in code from the parts a status is made of
// (rpg-project#1693): disadvantage on its holder's attacks and ability checks,
// and it ends when its holder is given antidote.

// givePoisoned gives member index who (0 is A, 1 is B) the rulebook's Poisoned
// BY ITS REF through a real application, the giver's length as coordinator
// parts, as a spell gives a condition.
func (s *statusSuite) givePoisoned(w *world, who int, applicationID string, parts []dndfx.PartDeclaration) {
	ctx := context.Background()
	holder := w.sheets[who]
	origin := dndevents.ConditionOrigin{Ref: core.Ref{Module: "site", Type: "givers", ID: "probe"}, EntityID: "site"}
	spec := conditions.ApplicationSpec{Name: "Poisoned", CoordinatorParts: parts,
		Recipients: []conditions.RecipientSpec{{MemberID: holder.GetID(), Ref: refs.Conditions.Poisoned().String(), AddressSourceID: holder.GetID(), Lifetime: conditions.LifetimeShared}}}
	prepared, err := conditions.PrepareApplication(&conditions.PrepareApplicationInput{ID: applicationID, CoordinatorID: holder.GetID(), Spec: spec, Origin: origin, Existing: w.held()})
	s.Require().NoError(err)
	owner, err := conditions.CreateApplication(&conditions.CreateApplicationInput{Prepared: prepared})
	s.Require().NoError(err)
	s.Require().NoError(dndevents.ConditionAppliedTopic.On(w.bus).Publish(ctx, dndevents.ConditionAppliedEvent{Target: holder, Condition: owner.Condition, ApplicationID: applicationID}))
	made, err := conditions.CreateRecipient(&conditions.CreateRecipientInput{Prepared: prepared, SpecIndex: 0})
	s.Require().NoError(err)
	s.Require().NoError(dndevents.ConditionAppliedTopic.On(w.bus).Publish(ctx, dndevents.ConditionAppliedEvent{Target: holder, Condition: made.Condition, ApplicationID: applicationID}))
	_, err = w.binding.FinalizeRecipient(ctx, &conditions.FinalizeRecipientInput{ApplicationID: applicationID, Key: made.Candidate.Key, Delivered: true})
	s.Require().NoError(err)
	s.Require().NoError(w.binding.CheckComplete())
}

var untilRestParts = []dndfx.PartDeclaration{
	{Key: "rest", Kind: dndfx.KindEndOn, OnTerminal: generic.EndApplication, Params: json.RawMessage(`{"beat":"rest","reason":"rested"}`)},
	{Key: "empty", Kind: dndfx.KindUntilEmpty, OnTerminal: generic.EndApplication}}

// giveStatusTo gives an author's status to member index who, as giveAs does to B.
func (s *statusSuite) giveStatusTo(w *world, who int, compiled *status.CompileOutput, applicationID string) {
	ctx := context.Background()
	defs, err := conditions.CompileDefinitions(&conditions.CompileDefinitionsInput{Data: compiled.Library})
	s.Require().NoError(err)
	holder := w.sheets[who]
	origin := dndevents.ConditionOrigin{Ref: core.Ref{Module: "site", Type: "statuses", ID: compiled.DefinitionID}, EntityID: "cook"}
	bound, err := conditions.BindDefinition(&conditions.BindDefinitionInput{Definitions: defs.Definitions, DefinitionID: compiled.DefinitionID, UserID: holder.GetID(), RecipientID: holder.GetID(), ApplicationID: applicationID, Origin: origin})
	s.Require().NoError(err)
	prepared, err := conditions.PrepareApplication(&conditions.PrepareApplicationInput{ID: applicationID, CoordinatorID: bound.CoordinatorID, Spec: bound.Spec, Origin: origin, Existing: w.held()})
	s.Require().NoError(err)
	owner, err := conditions.CreateApplication(&conditions.CreateApplicationInput{Prepared: prepared})
	s.Require().NoError(err)
	s.Require().NoError(dndevents.ConditionAppliedTopic.On(w.bus).Publish(ctx, dndevents.ConditionAppliedEvent{Target: holder, Condition: owner.Condition, ApplicationID: applicationID}))
	for i := range bound.Spec.Recipients {
		made, err := conditions.CreateRecipient(&conditions.CreateRecipientInput{Prepared: prepared, SpecIndex: i})
		s.Require().NoError(err)
		s.Require().NoError(dndevents.ConditionAppliedTopic.On(w.bus).Publish(ctx, dndevents.ConditionAppliedEvent{Target: holder, Condition: made.Condition, ApplicationID: applicationID}))
		_, err = w.binding.FinalizeRecipient(ctx, &conditions.FinalizeRecipientInput{ApplicationID: applicationID, Key: made.Candidate.Key, Delivered: true})
		s.Require().NoError(err)
	}
	s.Require().NoError(w.binding.CheckComplete())
}

// named asserts the trace is two d20s, the lower kept, under rule
// disadvantage, brought by the condition named Poisoned.
func (s *statusSuite) poisonedPair(trace *dndevents.DiceTrace, msg string) {
	s.Require().NotNil(trace.Keep, "%s: no keep rule at all", msg)
	s.Equal(dndevents.KeepDisadvantage, trace.Keep.Rule, msg)
	s.Equal([]int{17, 4}, trace.OriginalRolls, "%s: both faces", msg)
	s.Equal(4, trace.Subtotal, "%s: the lower face is kept", msg)
	s.Require().Len(trace.Keep.Imposed, 1, msg)
	s.Equal("Poisoned", trace.Keep.Imposed[0].Name, "%s: Poisoned is named as the source", msg)
}

// A recipient's own record, read back as data.
func (s *statusSuite) heldRecipient(w *world, who int) *conditions.LinkedCondition {
	for _, c := range w.sheets[who].GetConditions() {
		if linked, ok := c.(*conditions.LinkedCondition); ok && linked.LinkedApplicationInfo().Role == conditions.LinkedRecipient {
			return linked
		}
	}
	s.FailNow("no recipient held")
	return nil
}

// 1. POISONED IS CREATED FROM ITS REF AND HELD, with the three parts by exact text.
func (s *statusSuite) TestPoisonedIsHeldWithItsThreeParts() {
	w := s.world()
	s.givePoisoned(w, 1, "poison", untilRestParts)
	raw, err := s.heldRecipient(w, 1).ToJSON()
	s.Require().NoError(err)
	var data conditions.LinkedConditionData
	s.Require().NoError(json.Unmarshal(raw, &data))
	s.Equal(*refs.Conditions.Poisoned(), data.Ref)
	var got []string
	for _, p := range data.Bindings.Parts {
		got = append(got, fmt.Sprintf("%s %s %s %s", p.Key, p.Kind, p.Params, p.OnTerminal))
	}
	s.Equal([]string{
		`attacks disadvantage {"on":"attack","side":"by_holder"} part`,
		`checks disadvantage {"on":"ability_check"} part`,
		`cure end_when_given {"given":"antidote"} attachment`,
	}, got)
}

// 2. ITS HOLDER'S ATTACK AND CHECK HAVE DISADVANTAGE, naming Poisoned; after
// those, its holder's saving throw has none and another member's attack has none.
func (s *statusSuite) TestPoisonedPutsDisadvantageOnItsHoldersAttacksAndChecksOnly() {
	w := s.world()
	s.givePoisoned(w, 1, "poison", untilRestParts)

	// The saving-throw reader says yes first: A holds a status that puts
	// disadvantage on saving throws (named Probe), so the same reader that
	// then finds none for Poisoned's holder has shown it can find one.
	s.giveStatusTo(w, 0, s.compile(`{"disadvantage":"saves"}`, `{"ends_on":"rest"}`), "probe-saves")
	s.pair(s.saveTrace(w, "A"), "a save with disadvantage on saving throws")

	s.poisonedPair(s.attackTrace(w, "B", "A", true), "the holder's attack")
	s.poisonedPair(s.checkTrace(w, "B", abilities.STR), "the holder's check")
	s.straight(s.saveTrace(w, "B"), "the holder's saving throw")
	s.straight(s.attackTrace(w, "A", "B", true), "another member's attack")
}

// 3. IT READS: name, the old-style detail, and the plain words.
func (s *statusSuite) TestPoisonedReadsInPlainWords() {
	w := s.world()
	s.givePoisoned(w, 1, "poison", untilRestParts)
	out, err := conditions.DescribeCondition(&conditions.DescribeConditionInput{Condition: s.heldRecipient(w, 1)})
	s.Require().NoError(err)
	s.Equal("Poisoned", out.Display.Name)
	s.Equal("Disadvantage on attack rolls and ability checks.", out.Display.Detail)
	s.Equal([]string{"disadvantage on attacks", "disadvantage on checks"}, out.Does)
	s.Equal([]string{"when its holder is given antidote"}, out.Ends)
}

// 4. GIVEN ANTIDOTE, IT ENDS; another name leaves it held (the same exact
// trace before and after); antidote given to another member leaves it held.
func (s *statusSuite) TestPoisonedEndsWhenItsHolderIsGivenAntidoteAndOnlyThen() {
	w := s.world()
	s.givePoisoned(w, 1, "poison", untilRestParts)
	s.poisonedPair(s.attackTrace(w, "B", "A", true), "held")
	s.poisonedPair(s.checkTrace(w, "B", abilities.STR), "its check while held")
	antidote, err := status.Compile(&status.CompileInput{ID: "antidote", Status: json.RawMessage(`{"name":"Antidote","maintenance":[{"ends_on":"next turn"}]}`)})
	s.Require().NoError(err)
	tea, err := status.Compile(&status.CompileInput{ID: "tea", Status: json.RawMessage(`{"name":"Tea","maintenance":[{"ends_on":"next turn"}]}`)})
	s.Require().NoError(err)

	s.giveStatusTo(w, 1, tea, "tea-app")
	s.poisonedPair(s.attackTrace(w, "B", "A", true), "after tea")
	s.giveStatusTo(w, 0, antidote, "antidote-for-a")
	s.poisonedPair(s.attackTrace(w, "B", "A", true), "after antidote went to another member")
	s.giveStatusTo(w, 1, antidote, "antidote-for-b")

	s.straight(s.attackTrace(w, "B", "A", true), "after antidote")
	s.straight(s.checkTrace(w, "B", abilities.STR), "its check after antidote")
}

// 5. SAVED AND LOADED, IT IS THE SAME CONDITION WITH THE SAME PARTS.
func (s *statusSuite) TestPoisonedIsTheSameConditionAfterASaveAndALoad() {
	w := s.world()
	s.givePoisoned(w, 1, "poison", untilRestParts)
	held := s.heldRecipient(w, 1)
	raw, err := held.ToJSON()
	s.Require().NoError(err)
	again, err := conditions.LoadJSON(raw)
	s.Require().NoError(err)
	rawAgain, err := again.ToJSON()
	s.Require().NoError(err)
	s.JSONEq(string(raw), string(rawAgain))
	described, err := conditions.DescribeCondition(&conditions.DescribeConditionInput{Condition: again})
	s.Require().NoError(err)
	s.Equal([]string{"when its holder is given antidote"}, described.Ends)
}
