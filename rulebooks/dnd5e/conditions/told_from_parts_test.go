// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

// These tests sit inside the package for the reason self_kept_test.go gives:
// the named entries they reach the telling through exist only in tests.
package conditions

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/events"
	generic "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects/machine"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/contributions"
	dndfx "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/effects"
	dndevents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/stretchr/testify/suite"
)

var (
	wardedRef    = core.Ref{Module: "dnd5e", Type: "conditions", ID: "test_warded"}
	meleeWardRef = core.Ref{Module: "dnd5e", Type: "conditions", ID: "test_melee_ward"}
	silentRef    = core.Ref{Module: "dnd5e", Type: "conditions", ID: "test_silent_ward"}
	eagerRef     = core.Ref{Module: "dnd5e", Type: "conditions", ID: "test_eager"}
	quietRef     = core.Ref{Module: "dnd5e", Type: "conditions", ID: "test_quiet_eager"}

	harderToHit = dndfx.PartDeclaration{Key: "harder-to-hit", Kind: dndfx.KindDisadvantage,
		Params: json.RawMessage(`{"on":"attack","side":"against_holder"}`), OnTerminal: generic.EndPart}
	untilTurnStart = dndfx.PartDeclaration{Key: "next-turn", Kind: dndfx.KindEndOn,
		Params: json.RawMessage(`{"beat":"turn_start","reason":"turn_start"}`), OnTerminal: generic.EndAttachment}
	meleeOnly = &machine.Guard{Fact: &machine.FactLeaf{Name: dndfx.FactMelee, Op: machine.OpEq, Value: machine.BoolScalar(true)}}
	// eagerParts: advantage on its holder's own melee attacks, and advantage
	// for attackers against it.
	eagerParts = []dndfx.PartDeclaration{
		{Key: "eager-melee", Kind: dndfx.KindAdvantage, Params: json.RawMessage(`{"on":"attack","side":"by_holder"}`), When: meleeOnly, OnTerminal: generic.EndPart},
		{Key: "easier-to-hit", Kind: dndfx.KindAdvantage, Params: json.RawMessage(`{"on":"attack","side":"against_holder"}`), OnTerminal: generic.EndPart},
		untilTurnStart,
	}
	toldAgainst = namedBearings{ownAction: notBearing, againstHolder: answersNow}
	toldBoth    = namedBearings{ownAction: answersNow, againstHolder: answersNow}
)

type toldFromPartsSuite struct {
	suite.Suite
	world *keptWorld
}

func TestToldFromPartsSuite(t *testing.T) { suite.Run(t, new(toldFromPartsSuite)) }

func (s *toldFromPartsSuite) entries() map[core.Ref]descriptor {
	detail := Display{Detail: "A test entry told from its parts."}
	named := func(ref core.Ref, name string, parts []dndfx.PartDeclaration, bearings *namedBearings) descriptor {
		owned := ref
		display := detail
		display.Name = name
		entry := selfKeptNamedDescriptor(&owned, display, parts)
		if bearings != nil {
			entry = toldAsDeclared(entry, *bearings)
		}
		return entry
	}
	meleeWard := harderToHit
	meleeWard.When = meleeOnly
	quiet := namedBearings{ownAction: notBearing, againstHolder: notBearing}
	return map[core.Ref]descriptor{
		wardedRef:    named(wardedRef, "Warded", []dndfx.PartDeclaration{harderToHit, untilTurnStart}, &toldAgainst),
		meleeWardRef: named(meleeWardRef, "Melee ward", []dndfx.PartDeclaration{meleeWard, untilTurnStart}, &toldAgainst),
		silentRef:    named(silentRef, "Silent ward", []dndfx.PartDeclaration{harderToHit, untilTurnStart}, nil),
		eagerRef:     named(eagerRef, "Eager", eagerParts, &toldBoth),
		quietRef:     named(quietRef, "Quiet eager", eagerParts, &quiet),
	}
}

func (s *toldFromPartsSuite) SetupTest() {
	entries := s.entries()
	list := make([]descriptor, 0, len(entries))
	for ref, entry := range entries {
		_, taken := registry[ref.String()]
		s.Require().False(taken, "a test entry repeats a registered ref")
		list = append(list, entry)
	}
	keyed, err := newRegistry(list)
	s.Require().NoError(err, "the test entries pass the registry's own checks")
	for key, entry := range keyed {
		registry[key] = entry
	}
	s.world = s.bind()
}

func (s *toldFromPartsSuite) TearDownTest() {
	ctx := context.Background()
	s.Require().NoError(s.world.binding.Close(ctx))
	for _, sheet := range s.world.sheets {
		for _, condition := range sheet.held {
			s.Require().NoError(condition.Remove(ctx, s.world.bus))
		}
	}
	for ref := range s.entries() {
		delete(registry, ref.String())
	}
}

func (s *toldFromPartsSuite) bind() *keptWorld {
	w := &keptWorld{sheets: []*keptSheet{{id: "A"}, {id: "B"}, {id: "C"}}, bus: events.NewEventBus()}
	participants := []ParticipantConditions{{MemberID: "A"}, {MemberID: "B"}, {MemberID: "C"}}
	binding, err := BindApplications(&BindApplicationsInput{Participants: participants, Bus: w.bus})
	s.Require().NoError(err)
	w.binding = binding
	_, err = dndevents.ConditionAppliedTopic.On(w.bus).Subscribe(context.Background(), func(ctx context.Context, e dndevents.ConditionAppliedEvent) error {
		if err := e.Condition.Apply(ctx, w.bus); err != nil {
			return err
		}
		sheet := w.sheet(e.Target.GetID())
		sheet.held = append(sheet.held, e.Condition)
		return nil
	})
	s.Require().NoError(err)
	return w
}

func (s *toldFromPartsSuite) give(ref core.Ref, member string) {
	origin := dndevents.ConditionOrigin{Ref: *refs.CombatAbilities.Dodge(), EntityID: member}
	application := ref.ID + "-" + member
	config, err := json.Marshal(LinkedConditionConfig{ApplicationID: application, Role: LinkedSelfKept, AddressSourceID: application})
	s.Require().NoError(err)
	made, err := CreateFromRef(&CreateFromRefInput{Ref: ref.String(), MemberID: member, Origin: &origin, Config: config})
	s.Require().NoError(err)
	s.Require().NoError(dndevents.ConditionAppliedTopic.On(s.world.bus).Publish(context.Background(),
		dndevents.ConditionAppliedEvent{Target: s.world.sheet(member), Condition: made.Condition}))
}

// frame is an attack by actor on target. A telling frame lists what members
// hold and carries no holding details, as resolution's information frame does;
// a roll frame also carries the target's details, as the strike's does.
func (s *toldFromPartsSuite) frame(actor, target string, melee contributions.Fact[bool], roll bool) contributions.Frame {
	f := contributions.Frame{Actor: actor, Target: contributions.Known(target),
		ActorClassLevels: contributions.KnownClassLevels(),
		Action: contributions.ActionFacts{Roll: contributions.Known(contributions.RollKindAttack), Ability: contributions.Known(abilities.STR),
			Melee: melee, WeaponPool: contributions.Known(true), Opportunity: contributions.Known(false)}}
	for _, sheet := range s.world.sheets {
		held := contributions.MemberHeld{Member: sheet.id, Conditions: []contributions.HeldCondition{}}
		for _, condition := range sheet.held {
			address := ConditionAddressOf(sheet.id, condition)
			held.Conditions = append(held.Conditions, contributions.HeldCondition{Ref: address.ConditionRef, SourceID: address.SourceID})
		}
		f.Held = append(f.Held, held)
		if roll {
			projected, err := ProjectHeldEffects(&ProjectHeldEffectsInput{HolderID: sheet.id, Conditions: sheet.held})
			s.Require().NoError(err)
			f.HeldEffects = append(f.HeldEffects, projected.Details...)
		}
	}
	return f
}

func (s *toldFromPartsSuite) toldAgainst(frame contributions.Frame) []contributions.Effect {
	out, err := AssessTargetHeldEffects(&AssessTargetHeldEffectsInput{Frame: frame})
	s.Require().NoError(err)
	return out.Effects
}

func (s *toldFromPartsSuite) toldOwn(member string, frame contributions.Frame) []contributions.Effect {
	out, err := AssessActionEffects(&AssessActionEffectsInput{Conditions: s.world.sheet(member).held, Frame: frame})
	s.Require().NoError(err)
	return out.Effects
}

// rolled folds one attack on the chain and counts the edges each side added.
func (s *toldFromPartsSuite) rolled(frame contributions.Frame) (advantages, disadvantages int, err error) {
	target, _ := frame.Target.Get()
	e := dndevents.AttackChainEvent{AttackerID: frame.Actor, TargetID: target, Frame: frame}
	ctx := context.Background()
	c, err := dndevents.AttackChain.On(s.world.bus).PublishWithChain(ctx, e, events.NewStagedChain[dndevents.AttackChainEvent](combat.ModifierStages))
	if err != nil {
		return 0, 0, err
	}
	out, err := c.Execute(ctx, e)
	if err != nil {
		return 0, 0, err
	}
	return len(out.AdvantageSources), len(out.DisadvantageSources), nil
}

func (s *toldFromPartsSuite) TestAnAttackerIsToldTheEntrysRowAgainstItsHolder() {
	s.give(wardedRef, "B")
	rows := s.toldAgainst(s.frame("C", "B", contributions.Known(true), false))
	s.Require().Len(rows, 1)
	s.Equal("Warded", rows[0].Source.Name)
	s.Equal(contributions.StateApplies, rows[0].State)
	s.Equal("Disadvantage on the attack roll", rows[0].Benefit)
	s.Equal("target:"+wardedRef.String()+"@test_warded-B", rows[0].ID, "the row's id is the held record's, as a hand-written held row's is")
}

func (s *toldFromPartsSuite) TestAWhenIsToldAppliesDoesNotApplyOrDepends() {
	s.give(meleeWardRef, "B")
	for _, tc := range []struct {
		melee  contributions.Fact[bool]
		state  contributions.EffectState
		reason string
	}{
		{contributions.Known(true), contributions.StateApplies, "fact action.melee"},
		{contributions.Known(false), contributions.StateDoesNotApply, "fact action.melee"},
		{contributions.Unknown[bool](), contributions.StateDepends, "fact action.melee"},
	} {
		rows := s.toldAgainst(s.frame("C", "B", tc.melee, false))
		s.Require().Len(rows, 1)
		s.Equal(tc.state, rows[0].State)
		s.Equal(tc.reason, rows[0].Reason)
	}
}

func (s *toldFromPartsSuite) TestWhatIsToldIsWhatTheRollApplies() {
	s.give(meleeWardRef, "B")
	s.give(eagerRef, "C")
	for _, melee := range []contributions.Fact[bool]{contributions.Known(true), contributions.Known(false), contributions.Unknown[bool]()} {
		// Against its holder: C attacks B, who holds the melee ward. Both
		// doors are handed the one frame the roll folds; the telling frame,
		// which carries no holding details, is told the same.
		against := s.frame("C", "B", melee, true)
		told := s.toldAgainst(against)
		s.Require().Len(told, 1)
		s.Equal(told, s.toldAgainst(s.frame("C", "B", melee, false)), "the details the roll needs do not change what is told")
		_, disadvantages, err := s.rolled(against)
		switch told[0].State {
		case contributions.StateApplies:
			s.Require().NoError(err)
			s.Equal(1, disadvantages, "told applies, so the roll adds it")
		case contributions.StateDoesNotApply:
			s.Require().NoError(err)
			s.Equal(0, disadvantages, "told does not apply, so the roll adds nothing")
		default:
			s.Require().Error(err, "told depends, so the roll cannot answer")
		}
		// Its holder's own action: C, holding Eager, attacks A.
		mine := s.frame("C", "A", melee, true)
		own := s.toldOwn("C", mine)
		s.Require().Len(own, 1)
		s.Equal(own, s.toldOwn("C", s.frame("C", "A", melee, false)), "the details the roll needs do not change what is told")
		advantages, _, err := s.rolled(mine)
		switch own[0].State {
		case contributions.StateApplies:
			s.Require().NoError(err)
			s.Equal(1, advantages)
		case contributions.StateDoesNotApply:
			s.Require().NoError(err)
			s.Equal(0, advantages)
		default:
			s.Require().Error(err)
		}
	}
}

// Dodging's shape: a part against its holder with no when. On the one frame
// both doors are handed, told applies and the roll adds one disadvantage; with
// another member as the target, nothing is told and nothing applied.
func (s *toldFromPartsSuite) TestAnUnguardedPartIsToldAsItIsAppliedOnlyToItsHolder() {
	s.give(wardedRef, "B")
	at := s.frame("C", "B", contributions.Known(true), true)
	told := s.toldAgainst(at)
	s.Require().Len(told, 1)
	s.Equal(contributions.StateApplies, told[0].State)
	s.Equal("always", told[0].Reason)
	_, disadvantages, err := s.rolled(at)
	s.Require().NoError(err)
	s.Equal(1, disadvantages)
	elsewhere := s.frame("C", "A", contributions.Known(true), true)
	s.Empty(s.toldAgainst(elsewhere), "the target holds nothing, so nothing is told")
	_, disadvantages, err = s.rolled(elsewhere)
	s.Require().NoError(err)
	s.Equal(0, disadvantages, "the holder is not the target, so nothing applies")
}

// A self-attack is told once per bearing (the decision of 2026-11-12): one
// row for the holder's own part, one target-side row for the part against
// its holder, never the against-holder part twice. The roll adds both.
func (s *toldFromPartsSuite) TestASelfAttackIsToldOneRowPerBearing() {
	s.give(eagerRef, "B")
	at := s.frame("B", "B", contributions.Known(true), true)
	own := s.toldOwn("B", at)
	s.Require().Len(own, 1)
	s.Equal(contributions.StateApplies, own[0].State)
	held := s.toldAgainst(at)
	s.Require().Len(held, 1)
	s.Equal(contributions.StateApplies, held[0].State)
	s.Equal("Eager", held[0].Source.Name)
	s.NotEqual(own[0].ID, held[0].ID)
	advantages, _, err := s.rolled(at)
	s.Require().NoError(err)
	s.Equal(2, advantages, "the roll applies each part once")
}

func (s *toldFromPartsSuite) TestAnEntryThatDeclaresNoBearingAgainstItsHolderTellsNothing() {
	s.give(wardedRef, "B")
	s.Len(s.toldAgainst(s.frame("C", "B", contributions.Known(true), false)), 1, "the door can tell")
	s.give(silentRef, "A")
	s.Empty(s.toldAgainst(s.frame("C", "A", contributions.Known(true), false)), "an entry that declares no bearing against its holder tells nothing")
	_, disadvantages, err := s.rolled(s.frame("C", "A", contributions.Known(true), true))
	s.Require().NoError(err)
	s.Equal(1, disadvantages, "its part still applies at the roll")
}

func (s *toldFromPartsSuite) TestAnEntryThatBearsOnNoOwnActionTellsItsHolderNothing() {
	s.give(eagerRef, "C")
	s.Len(s.toldOwn("C", s.frame("C", "A", contributions.Known(true), false)), 1, "the door can tell")
	s.give(quietRef, "B")
	s.Empty(s.toldOwn("B", s.frame("B", "A", contributions.Known(true), false)))
	advantages, _, err := s.rolled(s.frame("B", "A", contributions.Known(true), true))
	s.Require().NoError(err)
	s.Equal(1, advantages, "its part still applies at the roll")
}

func (s *toldFromPartsSuite) TestAnEntryThatAnswersAgainstItsHolderWithNoSuchPartIsRefused() {
	ref := core.Ref{Module: "dnd5e", Type: "conditions", ID: "test_no_ward"}
	entry := toldAsDeclared(selfKeptNamedDescriptor(&ref, Display{Name: "No ward", Detail: "Nothing against its holder."}, []dndfx.PartDeclaration{eagerParts[0], untilTurnStart}), toldAgainst)
	_, err := newRegistry([]descriptor{entry})
	s.Require().Error(err)
	s.Contains(err.Error(), "No ward answers attacks against its holder and has no part against its holder")
}

func (s *toldFromPartsSuite) TestAnEntryWithTwoPartsAgainstItsHolderIsRefused() {
	ref := core.Ref{Module: "dnd5e", Type: "conditions", ID: "test_two_wards"}
	easier := eagerParts[1]
	entry := toldAsDeclared(selfKeptNamedDescriptor(&ref, Display{Name: "Two wards", Detail: "Two parts against its holder."}, []dndfx.PartDeclaration{harderToHit, easier}), toldAgainst)
	_, err := newRegistry([]descriptor{entry})
	s.Require().Error(err)
	s.Contains(err.Error(), "Two wards is told from one part against its holder and has 2")
}

func (s *toldFromPartsSuite) TestADeclaredPartWithNoOutputIsNotAnswered() {
	_, err := dndfx.AssessDeclaredPart(&dndfx.AssessDeclaredPartInput{Declaration: untilTurnStart})
	s.Require().Error(err)
	s.Contains(err.Error(), `part "next-turn" has no output to answer before a roll`)
}

// The registry refuses an entry like this one; the rule refuses it as well,
// should it ever be built outside the registry.
func (s *toldFromPartsSuite) TestARuleFromPartsWithNoPartAgainstItsHolderRefusesToAnswer() {
	ref := core.Ref{Module: "dnd5e", Type: "conditions", ID: "test_no_ward"}
	rule := heldRuleFromParts(ref, "No ward", []dndfx.PartDeclaration{eagerParts[0], untilTurnStart}, "")("B", contributions.HeldCondition{Ref: ref.String(), SourceID: "x"})
	_, err := rule.AssessAction(&contributions.AssessActionInput{Frame: s.frame("C", "B", contributions.Known(true), false)})
	s.Require().Error(err)
	s.Contains(err.Error(), "No ward answers attacks against its holder and has no part against its holder")
}
