// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

// These tests sit inside the package because the registry entry they reach the
// role through exists only in tests: no production entry is written this way
// yet, and an external test cannot add one without a new exported symbol (which
// the combat package's member-widening pin, which type-checks this package's
// external tests against its non-test source, refuses to see).
package conditions

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/events"
	generic "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	dndfx "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/effects"
	dndevents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/stretchr/testify/suite"
)

var (
	steadyRef   = core.Ref{Module: "dnd5e", Type: "conditions", ID: "test_steady"}
	brokenRef   = core.Ref{Module: "dnd5e", Type: "conditions", ID: "test_steady_broken"}
	steadyName  = "Steady"
	steadyParts = []dndfx.PartDeclaration{
		{Key: "dex-saves", Kind: dndfx.KindAdvantage, Params: json.RawMessage(`{"on":"saving_throw"}`), OnTerminal: generic.EndPart},
		{Key: "next-turn", Kind: dndfx.KindEndOn, Params: json.RawMessage(`{"beat":"turn_start","reason":"turn_start"}`), OnTerminal: generic.EndAttachment},
		{Key: "rest", Kind: dndfx.KindEndOn, Params: json.RawMessage(`{"beat":"rest","reason":"rest"}`), OnTerminal: generic.EndAttachment},
	}
	// brokenParts asks to end an application, which a record kept by itself
	// has none of.
	brokenParts = []dndfx.PartDeclaration{
		{Key: "dex-saves", Kind: dndfx.KindAdvantage, Params: json.RawMessage(`{"on":"saving_throw"}`), OnTerminal: generic.EndPart},
		{Key: "rest", Kind: dndfx.KindEndOn, Params: json.RawMessage(`{"beat":"rest","reason":"rest"}`), OnTerminal: generic.EndApplication},
	}
	guardedLibrary = json.RawMessage(`{"parts":{"guard":{"kind":"advantage","params":{"on":"saving_throw"}},"rest":{"kind":"end_on","params":{"beat":"rest","reason":"rest"}}},"benefit_sets":{},"definitions":{"guarded":{"name":"Guarded","coordinator":"user","maintenance":[{"key":"rest","part":"rest"}],"benefits":[{"key":"guard","part":"guard"}]}}}`)
)

// keptSheet stands in for a member's sheet: it attaches what is given to it
// and detaches what a removal names, the way a sheet's keeper does, and holds
// nothing else.
type keptSheet struct {
	id   string
	held []dndevents.ConditionBehavior
}

func (h *keptSheet) GetID() string            { return h.id }
func (h *keptSheet) GetType() core.EntityType { return "test_sheet" }

// keptWorld is one interaction: three sheets, one bus, one binding.
type keptWorld struct {
	sheets  []*keptSheet
	bus     events.EventBus
	binding *ApplicationBinding
	removed []dndevents.ConditionRemovedEvent
}

type selfKeptSuite struct {
	suite.Suite
	world *keptWorld
}

func TestSelfKeptSuite(t *testing.T) { suite.Run(t, new(selfKeptSuite)) }

func (s *selfKeptSuite) SetupTest() {
	display := Display{Name: steadyName, Detail: "Advantage on Dexterity saving throws."}
	for _, ref := range []core.Ref{steadyRef, brokenRef} {
		_, taken := registry[ref.String()]
		s.Require().False(taken, "a test entry repeats a registered ref")
	}
	steady, broken := steadyRef, brokenRef
	registry[steadyRef.String()] = selfKeptNamedDescriptor(&steady, display, steadyParts)
	registry[brokenRef.String()] = selfKeptNamedDescriptor(&broken, display, brokenParts)
	s.world = s.bind([]*keptSheet{{id: "A"}, {id: "B"}, {id: "C"}})
}

func (s *selfKeptSuite) TearDownTest() {
	s.close()
	delete(registry, steadyRef.String())
	delete(registry, brokenRef.String())
}

func (s *selfKeptSuite) close() {
	ctx := context.Background()
	s.Require().NoError(s.world.binding.Close(ctx))
	for _, sheet := range s.world.sheets {
		for _, condition := range sheet.held {
			s.Require().NoError(condition.Remove(ctx, s.world.bus))
		}
	}
}

func (s *selfKeptSuite) bind(sheets []*keptSheet) *keptWorld {
	w := &keptWorld{sheets: sheets, bus: events.NewEventBus()}
	participants := make([]ParticipantConditions, 0, len(sheets))
	for _, sheet := range sheets {
		participants = append(participants, ParticipantConditions{MemberID: sheet.id, Conditions: sheet.held})
	}
	binding, err := BindApplications(&BindApplicationsInput{Participants: participants, Bus: w.bus})
	s.Require().NoError(err)
	w.binding = binding
	ctx := context.Background()
	_, err = dndevents.ConditionAppliedTopic.On(w.bus).Subscribe(ctx, func(ctx context.Context, e dndevents.ConditionAppliedEvent) error {
		sheet := w.sheet(e.Target.GetID())
		if err := e.Condition.Apply(ctx, w.bus); err != nil {
			return err
		}
		sheet.held = append(sheet.held, e.Condition)
		return nil
	})
	s.Require().NoError(err)
	_, err = dndevents.ConditionRemovedTopic.On(w.bus).Subscribe(ctx, func(ctx context.Context, e dndevents.ConditionRemovedEvent) error {
		w.removed = append(w.removed, e)
		sheet := w.sheet(e.MemberID)
		kept := sheet.held[:0]
		for _, condition := range sheet.held {
			if ConditionRemovalMatches(ConditionRemovalMatchesInput{MemberID: sheet.id, Condition: condition, Event: e}) {
				if err := condition.Remove(ctx, w.bus); err != nil {
					return err
				}
				continue
			}
			kept = append(kept, condition)
		}
		sheet.held = kept
		return nil
	})
	s.Require().NoError(err)
	for _, sheet := range sheets {
		for _, condition := range sheet.held {
			s.Require().NoError(condition.Apply(ctx, w.bus))
		}
	}
	return w
}

func (w *keptWorld) sheet(id string) *keptSheet {
	for _, sheet := range w.sheets {
		if sheet.id == id {
			return sheet
		}
	}
	return nil
}

// reload saves every sheet's records, loads them back, and binds a fresh
// interaction around them.
func (s *selfKeptSuite) reload() {
	s.Require().NoError(s.world.binding.CheckComplete())
	saved := make([]*keptSheet, 0, len(s.world.sheets))
	for _, sheet := range s.world.sheets {
		again := &keptSheet{id: sheet.id}
		for _, condition := range sheet.held {
			raw, err := condition.ToJSON()
			s.Require().NoError(err)
			loaded, err := LoadJSON(raw)
			s.Require().NoError(err)
			again.held = append(again.held, loaded)
		}
		saved = append(saved, again)
	}
	s.close()
	s.world = s.bind(saved)
}

func steadyConfig(application string) json.RawMessage {
	raw, _ := json.Marshal(LinkedConditionConfig{ApplicationID: application, Role: LinkedSelfKept, AddressSourceID: application})
	return raw
}

func (s *selfKeptSuite) make(ref core.Ref, member string, config json.RawMessage) (dndevents.ConditionBehavior, error) {
	origin := dndevents.ConditionOrigin{Ref: *refs.CombatAbilities.Dodge(), EntityID: member}
	made, err := CreateFromRef(&CreateFromRefInput{Ref: ref.String(), MemberID: member, Origin: &origin, Config: config})
	if err != nil {
		return nil, err
	}
	return made.Condition, nil
}

func (s *selfKeptSuite) give(member string) dndevents.ConditionBehavior {
	made, err := s.make(steadyRef, member, steadyConfig("steady-"+member))
	s.Require().NoError(err)
	s.Require().NoError(dndevents.ConditionAppliedTopic.On(s.world.bus).Publish(context.Background(),
		dndevents.ConditionAppliedEvent{Target: s.world.sheet(member), Condition: made}))
	return made
}

// giveOrdinary gives an authored status the ordinary way: a keeper's record on
// A and a receiver's record on C.
func (s *selfKeptSuite) giveOrdinary() {
	ctx := context.Background()
	defs, err := CompileDefinitions(&CompileDefinitionsInput{Data: guardedLibrary})
	s.Require().NoError(err)
	origin := dndevents.ConditionOrigin{Ref: core.Ref{Module: "example", Type: "items", ID: "ring"}, EntityID: "item-1"}
	bound, err := BindDefinition(&BindDefinitionInput{Definitions: defs.Definitions, DefinitionID: "guarded", UserID: "A", RecipientID: "C", ApplicationID: "ordinary", Origin: origin})
	s.Require().NoError(err)
	existing := []ParticipantConditions{}
	for _, sheet := range s.world.sheets {
		existing = append(existing, ParticipantConditions{MemberID: sheet.id, Conditions: sheet.held})
	}
	prepared, err := PrepareApplication(&PrepareApplicationInput{ID: "ordinary", CoordinatorID: bound.CoordinatorID, Spec: bound.Spec, Origin: origin, Existing: existing})
	s.Require().NoError(err)
	owner, err := CreateApplication(&CreateApplicationInput{Prepared: prepared})
	s.Require().NoError(err)
	s.Require().NoError(dndevents.ConditionAppliedTopic.On(s.world.bus).Publish(ctx, dndevents.ConditionAppliedEvent{Target: s.world.sheet("A"), Condition: owner.Condition, ApplicationID: "ordinary"}))
	recipient, err := CreateRecipient(&CreateRecipientInput{Prepared: prepared, SpecIndex: 0})
	s.Require().NoError(err)
	s.Require().NoError(dndevents.ConditionAppliedTopic.On(s.world.bus).Publish(ctx, dndevents.ConditionAppliedEvent{Target: s.world.sheet("C"), Condition: recipient.Condition, ApplicationID: "ordinary"}))
	_, err = s.world.binding.FinalizeRecipient(ctx, &FinalizeRecipientInput{ApplicationID: "ordinary", Key: recipient.Candidate.Key, Delivered: true})
	s.Require().NoError(err)
	s.Require().NoError(s.world.binding.CheckComplete())
}

func (s *selfKeptSuite) refsOn(member string) []string {
	out := []string{}
	for _, condition := range s.world.sheet(member).held {
		out = append(out, condition.Ref().String())
	}
	return out
}

func (s *selfKeptSuite) dexSaveAdvantages(member string) int {
	ctx := context.Background()
	e := &dndevents.SavingThrowChainEvent{SaverID: member, Ability: abilities.DEX, DC: 10}
	c, err := dndevents.SavingThrowChain.On(s.world.bus).PublishWithChain(ctx, e, events.NewStagedChain[*dndevents.SavingThrowChainEvent](combat.ModifierStages))
	s.Require().NoError(err)
	out, err := c.Execute(ctx, e)
	s.Require().NoError(err)
	return len(out.AdvantageSources)
}

func (s *selfKeptSuite) TestASelfKeptRecordIsMadeFromItsRefAndLandsAsOneRecord() {
	made := s.give("B")
	s.Equal([]string{steadyRef.String()}, s.refsOn("B"), "one record, and no keeper's record beside it")
	linked, ok := made.(*LinkedCondition)
	s.Require().True(ok)
	s.True(linked.IsHeldByHolder(), "its holder holds it")
	s.False(linked.IsCoordinatorRecord())
	info := linked.LinkedApplicationInfo()
	s.Equal(LinkedSelfKept, info.Role)
	s.Equal(linked.ConditionAddress(), info.Owner, "it is its own keeper")
	s.Empty(info.Members)
	s.Equal(1, s.dexSaveAdvantages("B"), "its part takes effect on the holder")
	s.Require().NoError(s.world.binding.CheckComplete())
}

func (s *selfKeptSuite) TestASelfKeptRecordSavesAndLoadsBackEqual() {
	made := s.give("B")
	saved, err := made.ToJSON()
	s.Require().NoError(err)
	loaded, err := LoadJSON(saved)
	s.Require().NoError(err)
	again, err := loaded.ToJSON()
	s.Require().NoError(err)
	s.JSONEq(string(saved), string(again))

	s.reload()
	s.Equal([]string{steadyRef.String()}, s.refsOn("B"), "saved and loaded back as one record")
	s.Equal(1, s.dexSaveAdvantages("B"))
}

func (s *selfKeptSuite) TestASelfKeptRecordBindsBesideAnOrdinaryGiving() {
	s.giveOrdinary()
	s.give("C")
	s.reload()
	s.Equal([]string{refs.Conditions.LinkedEffects().String()}, s.refsOn("A"), "the keeper's record stays on A")
	s.ElementsMatch([]string{refs.Conditions.LinkedEffects().String(), steadyRef.String()}, s.refsOn("C"))
	keeper := s.world.binding.owners["ordinary"]
	s.Require().NotNil(keeper, "the ordinary giving is bound with its keeper")
	s.Equal("A", keeper.member)
	s.Len(s.world.binding.owned, 1, "the keeper claims its one receiver and nothing else")
	s.Require().NoError(s.world.binding.CheckComplete())
}

func (s *selfKeptSuite) TestItsOwnEndingPartEndsItAndNothingElse() {
	s.giveOrdinary()
	s.give("C")
	s.Require().NoError(dndevents.TurnStartTopic.On(s.world.bus).Publish(context.Background(), dndevents.TurnStartEvent{SubjectID: "C"}))
	s.Equal([]string{refs.Conditions.LinkedEffects().String()}, s.refsOn("C"), "the ordinary receiver's record stays")
	s.Equal([]string{refs.Conditions.LinkedEffects().String()}, s.refsOn("A"), "the keeper's record on A stays")
	s.Require().Len(s.world.removed, 1)
	s.Equal(steadyRef.String(), s.world.removed[0].ConditionRef)
	s.Equal("C", s.world.removed[0].MemberID)
	s.Equal("turn_start", s.world.removed[0].Reason)
	s.Require().NoError(s.world.binding.CheckComplete())
}

func (s *selfKeptSuite) TestRemovedFromOutsideItGoesAndNothingCascades() {
	s.giveOrdinary()
	made := s.give("C")
	address := made.(dndevents.ConditionAddressProvider).ConditionAddress()
	s.Require().NoError(dndevents.ConditionRemovedTopic.On(s.world.bus).Publish(context.Background(), dndevents.ConditionRemovedEvent{
		MemberID: address.MemberID, ConditionRef: address.ConditionRef, SourceID: address.SourceID, ApplicationID: "steady-C", Reason: "cured"}))
	s.Equal([]string{refs.Conditions.LinkedEffects().String()}, s.refsOn("C"))
	s.Equal([]string{refs.Conditions.LinkedEffects().String()}, s.refsOn("A"))
	s.Require().Len(s.world.removed, 1, "only the removal asked for")
	s.Equal("cured", s.world.removed[0].Reason)
	s.Require().NoError(s.world.binding.CheckComplete())
}

func (s *selfKeptSuite) TestASelfKeptRecordWithAnOwnerIsRefused() {
	owner := dndevents.ConditionAddress{MemberID: "A", ConditionRef: refs.Conditions.LinkedEffects().String(), SourceID: "steady-B"}
	raw, err := json.Marshal(LinkedConditionConfig{ApplicationID: "steady-B", Role: LinkedSelfKept, AddressSourceID: "steady-B",
		Bindings: &LinkedBindings{Name: steadyName, Owner: &owner, MemberKey: "B"}})
	s.Require().NoError(err)
	_, err = s.make(steadyRef, "B", raw)
	s.Require().Error(err)
	s.Contains(err.Error(), "a record kept by itself has no owner")
}

func (s *selfKeptSuite) TestASelfKeptRecordWithMembersIsRefused() {
	member := LinkedMemberBinding{Key: "C", Mode: LinkComposed,
		Address: dndevents.ConditionAddress{MemberID: "C", ConditionRef: refs.Conditions.LinkedEffects().String(), SourceID: "x"}}
	raw, err := json.Marshal(LinkedConditionConfig{ApplicationID: "steady-B", Role: LinkedSelfKept, AddressSourceID: "steady-B",
		Bindings: &LinkedBindings{Name: steadyName, Members: []LinkedMemberBinding{member}}})
	s.Require().NoError(err)
	_, err = s.make(steadyRef, "B", raw)
	s.Require().Error(err)
	s.Contains(err.Error(), "a record kept by itself has no members")
}

func (s *selfKeptSuite) TestASelfKeptRecordWithAPartThatEndsAnApplicationIsRefused() {
	_, err := s.make(brokenRef, "B", steadyConfig("steady-B"))
	s.Require().Error(err)
	s.Contains(err.Error(), "a record kept by itself cannot end an application")
}

func (s *selfKeptSuite) TestASavedSelfKeptRecordWhosePartsDifferIsRefused() {
	made, err := s.make(steadyRef, "B", steadyConfig("steady-B"))
	s.Require().NoError(err)
	saved, err := made.ToJSON()
	s.Require().NoError(err)
	var data LinkedConditionData
	s.Require().NoError(json.Unmarshal(saved, &data))
	data.Bindings.Parts[0].Params = json.RawMessage(`{"on":"ability_check"}`)
	changed, err := json.Marshal(data)
	s.Require().NoError(err)
	_, err = LoadJSON(changed)
	s.Require().Error(err)
	s.Contains(err.Error(), "named linked condition parts disagree with its definition")
}

func (s *selfKeptSuite) TestTheGenericCarrierIsNotKeptByItself() {
	raw, err := json.Marshal(LinkedConditionConfig{ApplicationID: "authored", Role: LinkedSelfKept, AddressSourceID: "authored",
		Bindings: &LinkedBindings{Name: "Authored", Parts: steadyParts}})
	s.Require().NoError(err)
	_, err = s.make(*refs.Conditions.LinkedEffects(), "B", raw)
	s.Require().Error(err)
	s.Contains(err.Error(), "only a named entry that opts in is kept by its own record")
}

// Control, not expected to fail first: an entry that does not opt in refuses
// the role exactly as it refuses any role but a receiver's.
func (s *selfKeptSuite) TestControlPoisonedDoesNotTakeTheSelfKeptRole() {
	_, err := s.make(*refs.Conditions.Poisoned(), "B", steadyConfig("poisoned-B"))
	s.Require().Error(err)
	s.Contains(err.Error(), "named linked payload requires current recipient bindings")
}

// savedSteady is a fresh Steady record on B, as it is saved.
func (s *selfKeptSuite) savedSteady() LinkedConditionData {
	made, err := s.make(steadyRef, "B", steadyConfig("steady-B"))
	s.Require().NoError(err)
	saved, err := made.ToJSON()
	s.Require().NoError(err)
	var data LinkedConditionData
	s.Require().NoError(json.Unmarshal(saved, &data))
	return data
}

func loadData(data LinkedConditionData) (dndevents.ConditionBehavior, error) {
	raw, err := json.Marshal(data)
	if err != nil {
		return nil, err
	}
	return LoadJSON(raw)
}

func (s *selfKeptSuite) TestASavedGenericCarrierRecordKeptByItselfIsRefused() {
	data := s.savedSteady()
	data.Ref = *refs.Conditions.LinkedEffects()
	_, err := loadData(data)
	s.Require().Error(err)
	s.Contains(err.Error(), "only a named entry that opts in is kept by its own record")
}

func (s *selfKeptSuite) TestAnOptedInEntryRefusesSavedReceiverAndKeeperData() {
	for _, role := range []LinkedRole{LinkedRecipient, LinkedCoordinator} {
		data := s.savedSteady()
		data.Role = role
		_, err := loadData(data)
		s.Require().Error(err, role)
		s.Contains(err.Error(), "Steady is kept by its own record and is loaded only that way", role)
	}
}

func (s *selfKeptSuite) TestAnEntryThatDidNotOptInRefusesSavedSelfKeptData() {
	data := s.savedSteady()
	data.Ref = *refs.Conditions.Poisoned()
	data.Bindings.Name = PoisonedName
	data.Bindings.Parts = poisonedParts()
	runtime, err := buildLinked(LinkedConditionData{Ref: data.Ref, MemberID: "B", AddressSourceID: "steady-B", ApplicationID: "steady-B",
		Role: LinkedSelfKept, Origin: data.Origin, Bindings: data.Bindings}, false)
	s.Require().NoError(err, "the same data would stand as a record kept by itself")
	saved, err := runtime.ToJSON()
	s.Require().NoError(err)
	_, err = LoadJSON(saved)
	s.Require().Error(err)
	s.Contains(err.Error(), "named linked data has wrong ref, role or bindings")
}

func (s *selfKeptSuite) TestARestoredSelfKeptRecordCarryingALifetimeIsRefused() {
	data := s.savedSteady()
	lifetime, err := generic.NewLifetime(generic.LifetimeInput{ID: "steady-B", Enders: []string{"external"}})
	s.Require().NoError(err)
	snapshot := lifetime.Snapshot()
	data.Runtime.Lifetime = &snapshot
	_, err = loadData(data)
	s.Require().Error(err)
	s.Contains(err.Error(), "only a keeper's record carries lifetime authority")
}

func (s *selfKeptSuite) TestItCannotLandAtAnotherApplicationsIntendedAddress() {
	ctx := context.Background()
	origin := dndevents.ConditionOrigin{Ref: core.Ref{Module: "example", Type: "items", ID: "ring"}, EntityID: "item-1"}
	spec := ApplicationSpec{Name: "Guarded", CoordinatorParts: []dndfx.PartDeclaration{
		{Key: "empty", Kind: dndfx.KindUntilEmpty, OnTerminal: generic.EndApplication}},
		Recipients: []RecipientSpec{{MemberID: "B", Ref: refs.Conditions.LinkedEffects().String(), Name: "Guarded", AddressSourceID: "ordinary-B",
			Parts: []dndfx.PartDeclaration{steadyParts[0]}, Lifetime: LifetimeShared}}}
	prepared, err := PrepareApplication(&PrepareApplicationInput{ID: "ordinary", CoordinatorID: "A", Spec: spec, Origin: origin,
		Existing: []ParticipantConditions{{MemberID: "A"}, {MemberID: "B"}, {MemberID: "C"}}})
	s.Require().NoError(err)
	owner, err := CreateApplication(&CreateApplicationInput{Prepared: prepared})
	s.Require().NoError(err)
	saved, err := owner.Condition.ToJSON()
	s.Require().NoError(err)
	var data LinkedConditionData
	s.Require().NoError(json.Unmarshal(saved, &data))
	s.Require().Len(data.Bindings.Members, 1)
	// The keeper's intended member is moved to where Steady will land.
	data.Bindings.Members[0].Address = dndevents.ConditionAddress{MemberID: "B", ConditionRef: steadyRef.String(), SourceID: "steady-B"}
	keeper, err := loadData(data)
	s.Require().NoError(err)
	s.close()
	s.world = s.bind([]*keptSheet{{id: "A", held: []dndevents.ConditionBehavior{keeper}}, {id: "B"}, {id: "C"}})
	made, err := s.make(steadyRef, "B", steadyConfig("steady-B"))
	s.Require().NoError(err)
	err = dndevents.ConditionAppliedTopic.On(s.world.bus).Publish(ctx, dndevents.ConditionAppliedEvent{Target: s.world.sheet("B"), Condition: made})
	s.Require().Error(err)
	s.Contains(err.Error(), "a record kept by itself cannot land at another application's intended address")
}

func (s *selfKeptSuite) TestAGivingWhoseSpecNamesASelfKeptEntryIsRefused() {
	origin := dndevents.ConditionOrigin{Ref: core.Ref{Module: "example", Type: "items", ID: "ring"}, EntityID: "item-1"}
	spec := ApplicationSpec{Name: "Steady", CoordinatorParts: []dndfx.PartDeclaration{
		{Key: "empty", Kind: dndfx.KindUntilEmpty, OnTerminal: generic.EndApplication}},
		Recipients: []RecipientSpec{{MemberID: "B", Ref: steadyRef.String(), AddressSourceID: "A", Lifetime: LifetimeShared}}}
	_, err := PrepareApplication(&PrepareApplicationInput{ID: "giving", CoordinatorID: "A", Spec: spec, Origin: origin,
		Existing: []ParticipantConditions{{MemberID: "A"}, {MemberID: "B"}}})
	s.Require().Error(err)
	s.Contains(err.Error(), "Steady is kept by its own record and is made only that way")
}

func (s *selfKeptSuite) TestAnOrdinaryGivingIsPreparedBesideAnExistingSelfKeptRecord() {
	s.give("C")
	s.giveOrdinary()
	s.ElementsMatch([]string{steadyRef.String(), refs.Conditions.LinkedEffects().String()}, s.refsOn("C"))
	s.Require().NoError(s.world.binding.CheckComplete())
}

func (s *selfKeptSuite) TestASelfKeptRecordOnASheetOfItsOwnBindsBesideAnOrdinaryGiving() {
	s.giveOrdinary()
	s.give("B")
	s.reload()
	s.Equal([]string{steadyRef.String()}, s.refsOn("B"))
	s.Equal([]string{refs.Conditions.LinkedEffects().String()}, s.refsOn("A"))
	s.Equal([]string{refs.Conditions.LinkedEffects().String()}, s.refsOn("C"))
	s.Len(s.world.binding.owned, 1, "the keeper claims its one receiver and nothing else")
	s.Equal(1, s.dexSaveAdvantages("B"))
	s.Equal(1, s.dexSaveAdvantages("C"), "the ordinary receiver's part still takes effect")
	s.Require().NoError(s.world.binding.CheckComplete())
}

func (s *selfKeptSuite) TestDeliveryNamingItsOwnApplicationIsAdmittedAndAForeignOneIsRefused() {
	ctx := context.Background()
	made, err := s.make(steadyRef, "B", steadyConfig("steady-B"))
	s.Require().NoError(err)
	err = dndevents.ConditionAppliedTopic.On(s.world.bus).Publish(ctx, dndevents.ConditionAppliedEvent{Target: s.world.sheet("B"), Condition: made, ApplicationID: "elsewhere"})
	s.Require().Error(err)
	s.Contains(err.Error(), "delivery names a foreign application")
	again, err := s.make(steadyRef, "B", steadyConfig("steady-B"))
	s.Require().NoError(err)
	s.Require().NoError(dndevents.ConditionAppliedTopic.On(s.world.bus).Publish(ctx, dndevents.ConditionAppliedEvent{Target: s.world.sheet("B"), Condition: again, ApplicationID: "steady-B"}))
	s.Equal([]string{steadyRef.String()}, s.refsOn("B"))
	s.Require().NoError(s.world.binding.CheckComplete())
}

func (s *selfKeptSuite) TestASelfKeptRecordIsDescribedByItsEntryWithNoKeeper() {
	made := s.give("B")
	described, err := DescribeCondition(&DescribeConditionInput{Condition: made})
	s.Require().NoError(err)
	s.Equal(steadyName, described.Display.Name)
	s.Empty(described.Display.Keeper, "no keeper is named: it keeps itself")
	s.NotEqual(MarkDetail, described.Display.Detail, "it carries parts, so it is not a mark")
	s.NotEmpty(described.Does, "its parts say what they do")
}
