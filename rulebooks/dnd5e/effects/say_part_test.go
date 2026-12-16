// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package effects

import (
	"context"
	"encoding/json"
	"slices"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/events"
	generic "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects/machine"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	dndevents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
)

type sayPartSuite struct{ suite.Suite }

func TestSayPartSuite(t *testing.T) { suite.Run(t, new(sayPartSuite)) }

var sayRef = core.Ref{Module: "example", Type: "conditions", ID: "owner"}

func sayOwner() dndevents.ConditionAddress {
	return dndevents.ConditionAddress{MemberID: "holder", ConditionRef: sayRef.String(), SourceID: "application-1"}
}

func fixed(n int) *generic.Amount { return &generic.Amount{Fixed: &n} }

func ifFact(name machine.FactName, value machine.Scalar) machine.Guard {
	return machine.Guard{Fact: &machine.FactLeaf{Name: name, Op: machine.OpEq, Value: value}}
}

func partOf(key string, kind generic.KindName, params string) PartDeclaration {
	scope := generic.EndPart
	switch kind {
	case KindConcentration, KindOneAtATime, KindDuration, KindUntilEmpty, KindLapse, KindEndOn, KindEndWhenGiven, KindEndAfterGiven, KindEndOnSave, KindCombatActivity:
		scope = generic.EndApplication
	}
	d := PartDeclaration{Key: key, Kind: kind, OnTerminal: scope}
	if params != "" {
		d.Params = json.RawMessage(params)
	}
	return d
}

func withAmount(d PartDeclaration, a *generic.Amount) PartDeclaration { d.Amount = a; return d }
func withGuard(d PartDeclaration, g machine.Guard) PartDeclaration    { d.When = &g; return d }

// assembled binds one part as the part tests do and returns its assembly.
func (s *sayPartSuite) assembled(d PartDeclaration) *generic.Assembly {
	bound, err := BindPart(&BindPartInput{Declaration: d, Ref: sayRef, HolderID: "holder", ApplicationID: "application-1",
		DisplayName: "Said", Origin: dndevents.ConditionOrigin{Ref: core.Ref{Module: "example", Type: "features", ID: "said"}, EntityID: "holder"},
		Owner: sayOwner(), Address: sayOwner()})
	s.Require().NoError(err)
	assembly, err := generic.Assemble(generic.AssemblyInput{Key: "application-1", Parts: []generic.PartInput{bound.Part},
		Lifecycle: generic.AssemblyLifecycle{End: func(context.Context, events.EventBus, generic.AssemblyEnd) error { return nil }}})
	s.Require().NoError(err)
	return assembly
}

func (s *sayPartSuite) say(d PartDeclaration, assembly *generic.Assembly) *SayPartOutput {
	out, err := SayPart(&SayPartInput{Declaration: d, Snapshot: assembly.Snapshot().Parts[d.Key]})
	s.Require().NoError(err)
	return out
}

func (s *sayPartSuite) sayFresh(d PartDeclaration) SayPartOutput { return *s.say(d, s.assembled(d)) }

var strengthMelee = machine.Guard{All: []machine.Guard{ifFact(FactAbility, machine.StringScalar(string(abilities.STR))), ifFact(FactMelee, machine.BoolScalar(true))}}

// sayings is every kind of part with the three things it says, exactly.
func sayings() []struct {
	name string
	part PartDeclaration
	want SayPartOutput
} {
	type row = struct {
		name string
		part PartDeclaration
		want SayPartOutput
	}
	return []row{
		{"disadvantage on attacks", partOf("p", KindDisadvantage, `{"on":"attack","side":"by_holder"}`), SayPartOutput{Does: "disadvantage on attacks"}},
		{"advantage on attacks", partOf("p", KindAdvantage, `{"on":"attack","side":"by_holder"}`), SayPartOutput{Does: "advantage on attacks"}},
		{"advantage on checks", partOf("p", KindAdvantage, `{"on":"ability_check"}`), SayPartOutput{Does: "advantage on checks"}},
		{"disadvantage on saves", partOf("p", KindDisadvantage, `{"on":"saving_throw"}`), SayPartOutput{Does: "disadvantage on saving throws"}},
		{"attacks against the holder", partOf("p", KindDisadvantage, `{"on":"attack","side":"against_holder"}`), SayPartOutput{Does: "attacks against the holder have disadvantage"}},
		{"advantage narrowed", withGuard(partOf("p", KindAdvantage, `{"on":"attack","side":"by_holder"}`), strengthMelee),
			SayPartOutput{Does: "advantage on attacks, only when the ability is strength and only for melee attacks"}},
		{"cannot move", partOf("p", KindCannot, `{"what":["move"]}`), SayPartOutput{Does: "cannot move by its own will"}},
		{"cannot act", partOf("p", KindCannot, `{"what":["act"]}`), SayPartOutput{Does: "cannot act"}},
		{"cannot notice", partOf("p", KindCannot, `{"what":["notice"]}`), SayPartOutput{Does: "notices nothing"}},
		{"cannot speak", partOf("p", KindCannot, `{"what":["speak"]}`), SayPartOutput{Does: "cannot speak"}},
		{"cannot all four", partOf("p", KindCannot, `{"what":["move","act","notice","speak"]}`), SayPartOutput{Does: "cannot move by its own will and cannot act and notices nothing and cannot speak"}},
		{"resistance", partOf("p", KindResistance, `{"types":["fire","cold"]}`), SayPartOutput{Does: "resistance to fire damage and resistance to cold damage"}},
		{"damage bonus", withAmount(partOf("p", KindDamageBonus, ``), fixed(2)), SayPartOutput{Does: "2 to the damage the holder deals"}},
		{"hit point maximum", withAmount(partOf("p", KindHitPointMaximum, ``), fixed(5)), SayPartOutput{Does: "raises the holder's hit point maximum by 5"}},
		{"initiative", withAmount(partOf("p", KindInitiativeBonus, ``), fixed(3)), SayPartOutput{Does: "adds 3 to the holder's initiative"}},
		{"initiative by ability", withAmount(partOf("p", KindInitiativeBonus, ``), &generic.Amount{AbilityModifier: &generic.AbilityRef{Ability: "dex"}}),
			SayPartOutput{Does: "adds the holder's dexterity modifier to the holder's initiative"}},
		{"roll adds", partOf("p", KindRollModifier, `{"dice":"1d4","group":"bless","rolls":["attack","saving_throw"]}`), SayPartOutput{Does: "adds 1d4 to the holder's attack rolls and saving throws"}},
		{"roll takes", partOf("p", KindRollModifier, `{"dice":"1d4","group":"bane","rolls":["attack"],"subtract":true}`), SayPartOutput{Does: "takes 1d4 from the holder's attack rolls"}},
		{"duration", partOf("p", KindDuration, `{"turn_ends":3}`), SayPartOutput{Ends: "after 3 of its holder's turns", Left: "3 of its holder's turns left"}},
		{"duration with grace", partOf("p", KindDuration, `{"turn_ends":2,"skip_first":true}`), SayPartOutput{Ends: "after 2 of its holder's turns, not counting the first", Left: "2 of its holder's turns left"}},
		{"end on rest", partOf("p", KindEndOn, `{"beat":"rest","reason":"rested"}`), SayPartOutput{Ends: "at a rest"}},
		{"end on combat end", partOf("p", KindEndOn, `{"beat":"combat_end","reason":"fight_ended"}`), SayPartOutput{Ends: "when the fight ends"}},
		{"end on combat start", partOf("p", KindEndOn, `{"beat":"combat_start","reason":"fight_started"}`), SayPartOutput{Ends: "when a fight starts"}},
		{"end on relocated", partOf("p", KindEndOn, `{"beat":"relocated","reason":"relocated"}`), SayPartOutput{Ends: "when its holder is moved to another place"}},
		{"end on run end", partOf("p", KindEndOn, `{"beat":"run_end","reason":"run_ended"}`), SayPartOutput{Ends: "when the run ends"}},
		{"end on turn start", partOf("p", KindEndOn, `{"beat":"turn_start","reason":"next_turn"}`), SayPartOutput{Ends: "when its holder's next turn starts or, outside a fight, after one world round"}},
		{"end on dropped to zero", partOf("p", KindEndOn, `{"beat":"dropped_to_zero","reason":"dropped_to_zero"}`), SayPartOutput{Ends: "when its holder drops to zero hit points"}},
		{"end on damaged", partOf("p", KindEndOn, `{"beat":"damage_received","reason":"damaged"}`), SayPartOutput{Ends: "when its holder takes damage"}},
		{"end when given", partOf("p", KindEndWhenGiven, `{"given":"kathys-blessing"}`), SayPartOutput{Ends: "when its holder is given kathys-blessing"}},
		{"end after given", partOf("p", KindEndAfterGiven, `{"given":"coffee","turns":4}`), SayPartOutput{Ends: "4 of its holder's turns after its holder is given coffee"}},
		{"end on save", partOf("p", KindEndOnSave, `{"ability":"con","dc":13}`), SayPartOutput{Ends: "when its holder succeeds on a constitution saving throw of 13 or more, made at the end of each of its holder's turns"}},
		{"lapse", partOf("p", KindLapse, ``), SayPartOutput{Ends: "when its rounds are up (the world counts them; it keeps no count itself)"}},
		{"one at a time", partOf("p", KindOneAtATime, `{"group":"song"}`), SayPartOutput{Does: "is one its keeper keeps one of: a new giving of the group song by the same keeper replaces it"}},
		{"seen as the body", partOf("p", KindSeenAs, `{"does":"dnd5e:activities:drunken-sway"}`), SayPartOutput{Does: "its body does drunken-sway"}},
		{"seen as drawn", partOf("p", KindSeenAs, `{"drawn":"dnd5e:visuals:flames"}`), SayPartOutput{Does: "drawn on it: flames"}},
		{"concentration", partOf("p", KindConcentration, ``), SayPartOutput{Ends: "when the one keeping it up takes damage and fails a Constitution saving throw, or drops to zero hit points"}},
		{"until empty", partOf("p", KindUntilEmpty, ``), SayPartOutput{Ends: "when the last one sharing it has left"}},
		{"combat activity", partOf("p", KindCombatActivity, `{"skip_first":false}`), SayPartOutput{Ends: "when a turn of its holder's ends with no attack made and no damage taken"}},
	}
}

func (s *sayPartSuite) TestEveryKindSaysItsThreeThingsByExactText() {
	for _, row := range sayings() {
		s.Run(row.name, func() { s.Equal(row.want, s.sayFresh(row.part)) })
	}
}

func (s *sayPartSuite) TestADurationHasLeftWhatItsSavedStateHas() {
	d := partOf("clock", KindDuration, `{"turn_ends":3}`)
	assembly := s.assembled(d)
	ctx, bus := context.Background(), events.NewEventBus()
	s.Require().NoError(assembly.Apply(ctx, bus))
	s.Equal("3 of its holder's turns left", s.say(d, assembly).Left)
	s.Require().NoError(dndevents.TurnEndTopic.On(bus).Publish(ctx, dndevents.TurnEndEvent{SubjectID: "holder"}))
	s.Equal("2 of its holder's turns left", s.say(d, assembly).Left)
	s.Equal("after 3 of its holder's turns", s.say(d, assembly).Ends)
}

func (s *sayPartSuite) TestADurationSaysNothingLeftOnceItIsEnded() {
	d := partOf("clock", KindDuration, `{"turn_ends":1}`)
	assembly := s.assembled(d)
	s.Equal("1 of its holder's turns left", s.say(d, assembly).Left)
	snapshot := generic.Snapshot{State: partStateEnded, Bag: machine.Bag{keyRemaining: 1}}
	out, err := SayPart(&SayPartInput{Declaration: d, Snapshot: snapshot})
	s.Require().NoError(err)
	s.Empty(out.Left)
}

// An after-given part has nothing left while it waits, and once it counts it
// has what its saved state has, said with "since" so a status that also has a
// duration part keeps the two lines apart.
func (s *sayPartSuite) TestAnAfterGivenPartHasLeftOnlyOnceItCounts() {
	d := partOf("p", KindEndAfterGiven, `{"given":"coffee","turns":4}`)
	counting, err := SayPart(&SayPartInput{Declaration: d, Snapshot: generic.Snapshot{State: partStateCounting, Bag: machine.Bag{keyRemaining: 3}}})
	s.Require().NoError(err)
	s.Equal(SayPartOutput{Ends: "4 of its holder's turns after its holder is given coffee", Left: "3 of its holder's turns left since its holder was given coffee"}, *counting)

	waiting, err := SayPart(&SayPartInput{Declaration: d, Snapshot: generic.Snapshot{State: partStateWaiting, Bag: machine.Bag{keyRemaining: 4}}})
	s.Require().NoError(err)
	s.Equal(SayPartOutput{Ends: "4 of its holder's turns after its holder is given coffee"}, *waiting)
}

func (s *sayPartSuite) TestAGuardItCannotWordIsSaidAsSomeCasesNeverLeftOut() {
	d := withGuard(partOf("p", KindAdvantage, `{"on":"attack","side":"by_holder"}`), ifFact(FactWeaponPool, machine.BoolScalar(true)))
	s.Equal("advantage on attacks, only in some cases", s.sayFresh(d).Does)
}

// A kind that is registered has words, and says at least one of the three. The
// walk is over the one registration, so adding a kind with no words fails here.
func (s *sayPartSuite) TestEveryRegisteredKindSaysSomething() {
	covered := map[generic.KindName]bool{}
	for _, row := range sayings() {
		covered[row.part.Kind] = true
	}
	var kinds []string
	for kind := range kindTable {
		kinds = append(kinds, string(kind))
	}
	slices.Sort(kinds)
	s.Require().NotEmpty(kinds)
	for _, name := range kinds {
		kind := generic.KindName(name)
		s.Run(name, func() {
			s.NotNil(sayTable[kind], "a registered kind has no words")
			s.True(covered[kind], "no sample part for this kind: add one to sayings()")
			for _, row := range sayings() {
				if row.part.Kind != kind {
					continue
				}
				got := s.sayFresh(row.part)
				s.NotEqual(SayPartOutput{}, got, "the part says nothing at all")
			}
		})
	}
}

// A count that is halved says so in its ending, and its left is the halved
// number, said as every count says it.
func (s *sayPartSuite) TestAHalvedDurationSaysItsHalvingAndTheNumberLeft() {
	d := partOf("clock", KindDuration, `{"turn_ends":8,"halved_by":["coffee","tea"]}`)
	halved, err := SayPart(&SayPartInput{Declaration: d, Snapshot: generic.Snapshot{State: partStateActive, Bag: machine.Bag{keyRemaining: 4}}})
	s.Require().NoError(err)
	s.Equal(SayPartOutput{Ends: "after 8 of its holder's turns, halved each time its holder is given coffee or tea", Left: "4 of its holder's turns left"}, *halved)
}
