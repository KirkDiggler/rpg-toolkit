// Copyright (C) 2024 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package conditions

import (
	"context"
	"encoding/json"
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"os"
	"path/filepath"
	"testing"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/contributions"
	dndfx "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/effects"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/stretchr/testify/suite"
)

// DodgingConditionTestSuite proves the registry's Dodging, made as the Dodge
// ability makes it. Each test of the hand-written Dodging is kept here as a
// test of the rebuilt one.
type DodgingConditionTestSuite struct {
	suite.Suite
	ctx      context.Context
	bus      events.EventBus
	memberID string
}

func TestDodgingConditionSuite(t *testing.T) {
	suite.Run(t, new(DodgingConditionTestSuite))
}

func (s *DodgingConditionTestSuite) SetupTest() {
	s.ctx = context.Background()
	s.bus = events.NewEventBus()
	s.memberID = "char-dodging"
}

func (s *DodgingConditionTestSuite) SetupSubTest() {
	s.bus = events.NewEventBus()
}

// dodgingFor makes Dodging for member through the registry's door with the
// identity combatabilities.DodgingIdentity gives it (that package imports this
// one, so the identity is written here again; dodge_test.go holds the
// ability's record to it).
func dodgingFor(member string) (*LinkedCondition, error) {
	config, err := json.Marshal(LinkedConditionConfig{Role: LinkedSelfKept, AddressSourceID: member, ApplicationID: member + "-dodge"})
	if err != nil {
		return nil, err
	}
	made, err := CreateFromRef(&CreateFromRefInput{Ref: refs.Conditions.Dodging().String(), MemberID: member, Config: config,
		Origin: &dnd5eEvents.ConditionOrigin{Ref: *refs.CombatAbilities.Dodge(), EntityID: member}})
	if err != nil {
		return nil, err
	}
	return made.Condition.(*LinkedCondition), nil
}

// mustDodging is [dodgingFor] for a table of conditions; it panics, as a
// fixture, if the registry refuses to make Dodging.
func mustDodging(member string) *LinkedCondition {
	condition, err := dodgingFor(member)
	if err != nil {
		panic(err)
	}
	return condition
}

// dodgingBlobForTest is Dodging for member as a sheet stores it.
func dodgingBlobForTest(member string) json.RawMessage {
	raw, err := mustDodging(member).ToJSON()
	if err != nil {
		panic(err)
	}
	return raw
}

func (s *DodgingConditionTestSuite) dodging() *LinkedCondition {
	condition, err := dodgingFor(s.memberID)
	s.Require().NoError(err)
	return condition
}

// attackOn is an attack by attacker-1 on target, framed as the strike frames
// it: the target's holdings named, with their details.
func (s *DodgingConditionTestSuite) attackOn(target string, melee bool, held ...*LinkedCondition) dnd5eEvents.AttackChainEvent {
	event := swungAttack(dnd5eEvents.AttackChainEvent{AttackerID: "attacker-1", TargetID: target}, swing{IsMelee: melee})
	listed := contributions.MemberHeld{Member: target, Conditions: []contributions.HeldCondition{}}
	conditions := []dnd5eEvents.ConditionBehavior{}
	for _, condition := range held {
		address := condition.ConditionAddress()
		listed.Conditions = append(listed.Conditions, contributions.HeldCondition{Ref: address.ConditionRef, SourceID: address.SourceID})
		conditions = append(conditions, condition)
	}
	event.Frame.Held = []contributions.MemberHeld{listed}
	projected, err := ProjectHeldEffects(&ProjectHeldEffectsInput{HolderID: target, Conditions: conditions})
	s.Require().NoError(err)
	event.Frame.HeldEffects = projected.Details
	return event
}

func (s *DodgingConditionTestSuite) roll(event dnd5eEvents.AttackChainEvent) dnd5eEvents.AttackChainEvent {
	chain, err := dnd5eEvents.AttackChain.On(s.bus).PublishWithChain(s.ctx, event, events.NewStagedChain[dnd5eEvents.AttackChainEvent](combat.ModifierStages))
	s.Require().NoError(err)
	out, err := chain.Execute(s.ctx, event)
	s.Require().NoError(err)
	return out
}

func (s *DodgingConditionTestSuite) save(saver string, ability abilities.Ability) *dnd5eEvents.SavingThrowChainEvent {
	event := &dnd5eEvents.SavingThrowChainEvent{SaverID: saver, Ability: ability, DC: 15}
	chain, err := dnd5eEvents.SavingThrowChain.On(s.bus).PublishWithChain(s.ctx, event, events.NewStagedChain[*dnd5eEvents.SavingThrowChainEvent](combat.ModifierStages))
	s.Require().NoError(err)
	out, err := chain.Execute(s.ctx, event)
	s.Require().NoError(err)
	return out
}

func (s *DodgingConditionTestSuite) TestNewDodgingCondition() {
	condition := s.dodging()
	s.Equal(dnd5eEvents.ConditionAddress{MemberID: s.memberID, ConditionRef: refs.Conditions.Dodging().String(), SourceID: s.memberID}, condition.ConditionAddress())
	s.Equal(*refs.CombatAbilities.Dodge(), condition.ConditionOrigin().Ref)
	s.True(condition.IsHeldByHolder())
	s.False(condition.IsApplied())
}

func (s *DodgingConditionTestSuite) TestApply() {
	s.Run("applies successfully", func() {
		condition := s.dodging()
		s.Require().NoError(condition.Apply(s.ctx, s.bus))
		s.True(condition.IsApplied())
	})

	s.Run("returns error if already applied", func() {
		condition := s.dodging()
		s.Require().NoError(condition.Apply(s.ctx, s.bus))
		s.Error(condition.Apply(s.ctx, s.bus))
	})
}

func (s *DodgingConditionTestSuite) TestRemove() {
	s.Run("removes successfully after apply", func() {
		condition := s.dodging()
		s.Require().NoError(condition.Apply(s.ctx, s.bus))
		s.Require().NoError(condition.Remove(s.ctx, s.bus))
		s.False(condition.IsApplied())
		out := s.roll(s.attackOn(s.memberID, true, condition))
		s.Empty(out.DisadvantageSources, "a removed Dodging adds nothing")
	})

	s.Run("no-op if not applied", func() {
		s.Require().NoError(s.dodging().Remove(s.ctx, s.bus))
	})
}

func (s *DodgingConditionTestSuite) TestAttackChainDisadvantage() {
	s.Run("adds disadvantage when character is targeted", func() {
		condition := s.dodging()
		s.Require().NoError(condition.Apply(s.ctx, s.bus))
		out := s.roll(s.attackOn(s.memberID, true, condition))
		s.Require().Len(out.DisadvantageSources, 1)
		s.Equal(refs.Conditions.Dodging(), out.DisadvantageSources[0].SourceRef)
		s.Equal("Dodging", out.DisadvantageSources[0].Reason)
		s.Equal(s.memberID, out.DisadvantageSources[0].SourceID)
	})

	s.Run("adds disadvantage for ranged attacks too", func() {
		condition := s.dodging()
		s.Require().NoError(condition.Apply(s.ctx, s.bus))
		out := s.roll(s.attackOn(s.memberID, false, condition))
		s.Len(out.DisadvantageSources, 1)
	})

	s.Run("does not add disadvantage when another character is targeted", func() {
		condition := s.dodging()
		s.Require().NoError(condition.Apply(s.ctx, s.bus))
		out := s.roll(s.attackOn("other-character", true))
		s.Empty(out.DisadvantageSources)
	})
}

func (s *DodgingConditionTestSuite) TestSavingThrowChainAdvantage() {
	s.Run("adds advantage on DEX saves for this character", func() {
		condition := s.dodging()
		s.Require().NoError(condition.Apply(s.ctx, s.bus))
		out := s.save(s.memberID, abilities.DEX)
		s.Require().Len(out.AdvantageSources, 1)
		s.Equal(refs.Conditions.Dodging(), out.AdvantageSources[0].SourceRef)
		s.Equal("Dodging", out.AdvantageSources[0].Name)
		s.Equal("condition", out.AdvantageSources[0].SourceType)
		s.Equal(s.memberID, out.AdvantageSources[0].EntityID)
	})

	s.Run("does not add advantage on non-DEX saves", func() {
		condition := s.dodging()
		s.Require().NoError(condition.Apply(s.ctx, s.bus))
		s.Empty(s.save(s.memberID, abilities.CON).AdvantageSources)
	})

	s.Run("does not add advantage for other characters", func() {
		condition := s.dodging()
		s.Require().NoError(condition.Apply(s.ctx, s.bus))
		s.Empty(s.save("other-character", abilities.DEX).AdvantageSources)
	})
}

func (s *DodgingConditionTestSuite) TestTurnStartRemoval() {
	s.Run("removes condition on character turn start", func() {
		condition := s.dodging()
		s.Require().NoError(condition.Apply(s.ctx, s.bus))
		var removed []dnd5eEvents.ConditionRemovedEvent
		_, err := dnd5eEvents.ConditionRemovedTopic.On(s.bus).Subscribe(s.ctx, func(_ context.Context, event dnd5eEvents.ConditionRemovedEvent) error {
			removed = append(removed, event)
			return nil
		})
		s.Require().NoError(err)
		s.Require().NoError(dnd5eEvents.TurnStartTopic.On(s.bus).Publish(s.ctx, dnd5eEvents.TurnStartEvent{SubjectID: s.memberID, Round: 1}))
		s.Require().Len(removed, 1, "one removal, which the holder's sheet acts on")
		s.Equal(s.memberID, removed[0].MemberID)
		s.Equal(refs.Conditions.Dodging().String(), removed[0].ConditionRef)
		s.Equal(s.memberID, removed[0].SourceID)
		s.Equal("turn_start", removed[0].Reason)
		s.False(condition.IsApplied(), "the record is detached at its holder's turn start")
	})

	s.Run("does not remove on other character turn start", func() {
		condition := s.dodging()
		s.Require().NoError(condition.Apply(s.ctx, s.bus))
		removed := 0
		_, err := dnd5eEvents.ConditionRemovedTopic.On(s.bus).Subscribe(s.ctx, func(context.Context, dnd5eEvents.ConditionRemovedEvent) error {
			removed++
			return nil
		})
		s.Require().NoError(err)
		s.Require().NoError(dnd5eEvents.TurnStartTopic.On(s.bus).Publish(s.ctx, dnd5eEvents.TurnStartEvent{SubjectID: "other-character", Round: 1}))
		s.Zero(removed)
		s.True(condition.IsApplied())
	})
}

func (s *DodgingConditionTestSuite) TestToJSON() {
	condition := s.dodging()
	data, err := condition.ToJSON()
	s.Require().NoError(err)
	loaded, err := LoadJSON(data)
	s.Require().NoError(err)
	s.Equal(condition.ConditionAddress(), ConditionAddressOf(s.memberID, loaded))
	again, err := loaded.ToJSON()
	s.Require().NoError(err)
	s.JSONEq(string(data), string(again))
}

// A sheet saved with the hand-written Dodging held its ref and member and
// nothing else. Nothing migrates it (the operator's ruling of 2026-11-28).
func (s *DodgingConditionTestSuite) TestAHandWrittenDodgingIsRefusedOnLoad() {
	_, err := LoadJSON(json.RawMessage(`{"ref":"dnd5e:conditions:dodging","member_id":"fighter-1"}`))
	s.Require().Error(err)
	s.Contains(err.Error(), "Dodging is kept by its own record and is loaded only that way")
}

// Dodging is made only with its identity: from its ref alone, as an attack's
// OnHit would name it, it is refused.
func (s *DodgingConditionTestSuite) TestDodgingFromItsRefWithNoConfigIsRefused() {
	_, err := CreateFromRef(&CreateFromRefInput{Ref: refs.Conditions.Dodging().String(), MemberID: s.memberID})
	s.Require().Error(err)
	s.Contains(err.Error(), "failed to create condition: dnd5e:conditions:dodging: JSON value is required")
}

// The rebuilt Dodging stores its ref as an object; the hand-written one
// stored a string.
func (s *DodgingConditionTestSuite) TestTheStoredRefIsAnObject() {
	data, err := s.dodging().ToJSON()
	s.Require().NoError(err)
	var stored struct {
		Ref json.RawMessage `json:"ref"`
	}
	s.Require().NoError(json.Unmarshal(data, &stored))
	s.JSONEq(`{"module":"dnd5e","type":"conditions","id":"dodging"}`, string(stored.Ref))
}

// An attacker is told Dodging's row in the words a person wrote for it.
func (s *DodgingConditionTestSuite) TestAnAttackerIsToldWhyDodgingApplies() {
	condition := s.dodging()
	address := condition.ConditionAddress()
	frame := s.attackOn(s.memberID, true, condition).Frame
	frame.HeldEffects = nil
	frame.Held = []contributions.MemberHeld{{Member: s.memberID, Conditions: []contributions.HeldCondition{{Ref: address.ConditionRef, SourceID: address.SourceID}}}}
	out, err := AssessTargetHeldEffects(&AssessTargetHeldEffectsInput{Frame: frame})
	s.Require().NoError(err)
	s.Require().Len(out.Effects, 1)
	s.Equal(contributions.StateApplies, out.Effects[0].State)
	s.Equal("Disadvantage on the attack roll", out.Effects[0].Benefit)
	s.Equal(DodgingAppliesBecause, out.Effects[0].Reason)
}

// testdata/wished/dodging.json says Dodging's parts as an author writes
// them; the registry's Dodging holds them as Go. For each part, by its name
// in the file and its key in the entry, the kind, the params, the when and the
// amount must say the same (each compared as canonical JSON). Compared
// nothing else: the file's definition (name, coordinator, which list a part
// is in) and the entry's scopes (on_terminal), which each form says its own
// way.
func (s *DodgingConditionTestSuite) TestTheWishedFileSaysTheRegistrysParts() {
	raw, err := os.ReadFile(filepath.Join("testdata", "wished", "dodging.json"))
	s.Require().NoError(err)
	var file struct {
		Parts map[string]dndfx.PartTemplate `json:"parts"`
	}
	s.Require().NoError(jsonv2.Unmarshal(raw, &file, jsonv2.RejectUnknownMembers(false)))
	entry, err := lookup(refs.Conditions.Dodging().String())
	s.Require().NoError(err)
	s.Require().Len(entry.linkedParts, len(file.Parts), "one part in the entry for each in the file")
	canonical := func(value any) string {
		encoded, err := jsonv2.Marshal(value)
		s.Require().NoError(err)
		v := jsontext.Value(encoded)
		s.Require().NoError(v.Canonicalize())
		return string(v)
	}
	for _, part := range entry.linkedParts {
		written, ok := file.Parts[part.Key]
		s.Require().True(ok, "the file names part %q", part.Key)
		s.Equal(written.Kind, part.Kind, part.Key)
		s.Equal(canonical(jsontext.Value(written.Params)), canonical(jsontext.Value(part.Params)), part.Key)
		s.Equal(canonical(written.When), canonical(part.When), part.Key)
		s.Equal(canonical(written.Amount), canonical(part.Amount), part.Key)
	}
}

// An entry that says why an attack against its holder applies must be told
// from its parts against its holder.
func (s *DodgingConditionTestSuite) TestAReasonOnAnEntryNotToldFromItsPartsIsRefused() {
	ref := core.Ref{Module: "dnd5e", Type: "conditions", ID: "test_said_but_silent"}
	entry := toldAsDeclared(selfKeptNamedDescriptor(&ref, Display{Name: "Said but silent", Detail: "Says why and is never told."}, dodgingParts()),
		namedBearings{ownAction: notBearing, againstHolder: notBearing, appliesBecause: "It is said"})
	_, err := newRegistry([]descriptor{entry})
	s.Require().Error(err)
	s.Contains(err.Error(), "Said but silent says why an attack against its holder applies but is not told from its parts against its holder")
}
