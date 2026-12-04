// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/checks"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	dndevents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/rolls"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/saves"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// decided is a dice roller whose faces are decided, never rolled: a pair of
// d20s comes back as first and second, a single d20 as single.
type decided struct{ first, second, single int }

func (d decided) Roll(_ context.Context, _ int) (int, error) { return d.single, nil }
func (d decided) RollN(_ context.Context, count, _ int) ([]int, error) {
	if count != 2 {
		return nil, context.Canceled
	}
	return []int{d.first, d.second}, nil
}

var _ dice.Roller = decided{}

// seventeenThenFour is the pair every probe below is rolled with: advantage
// would keep 17, disadvantage keeps 4, and a single d20 is 11.
var seventeenThenFour = decided{first: 17, second: 4, single: 11}

// A READER IS ONE FUNCTION: each returns the d20 trace of one roll made through
// the module's own door, with a status held by B and nobody else. An absence is
// asserted with the SAME reader that, in the same test, first returned the
// rule.

// checkTrace is the d20 of an ability check by who, made with ability.
func (s *statusSuite) checkTrace(w *world, who string, ability abilities.Ability) *dndevents.DiceTrace {
	route := dndevents.RollSource{Ref: refs.Abilities.Strength(), Name: "Strength"}
	got, err := checks.MakeAbilityCheck(context.Background(), &checks.AbilityCheckInput{
		Roller: seventeenThenFour, EventBus: w.bus, CheckerID: who, Ability: ability, DC: 10, D20Source: route, ModifierSource: route})
	s.Require().NoError(err)
	return got.Calculation.Components[0].Dice
}

// saveTrace is the d20 of a saving throw by who.
func (s *statusSuite) saveTrace(w *world, who string) *dndevents.DiceTrace {
	route := dndevents.RollSource{Ref: refs.Abilities.Strength(), Name: "Strength"}
	got, err := saves.MakeSavingThrow(context.Background(), &saves.SavingThrowInput{
		Roller: seventeenThenFour, EventBus: w.bus, SaverID: who, Ability: abilities.STR, DC: 10, D20Source: route, ModifierSource: route})
	s.Require().NoError(err)
	return got.Calculation.Components[0].Dice
}

// attackTrace is the d20 of an attack by actor at target: the attack chain
// folded on the world's bus as resolution folds it, its two lists of sources
// handed to the one d20 roller as resolution hands them.
func (s *statusSuite) attackTrace(w *world, actor, target string, melee bool) *dndevents.DiceTrace {
	ctx := context.Background()
	e := dndevents.AttackChainEvent{AttackerID: actor, TargetID: target, Frame: s.frame(w, actor, target, melee)}
	c, err := dndevents.AttackChain.On(w.bus).PublishWithChain(ctx, e, events.NewStagedChain[dndevents.AttackChainEvent](combat.ModifierStages))
	s.Require().NoError(err)
	folded, err := c.Execute(ctx, e)
	s.Require().NoError(err)
	sources := func(in []dndevents.AttackModifierSource) []dndevents.RollSource {
		var out []dndevents.RollSource
		for _, source := range in {
			out = append(out, source.RollSource())
		}
		return out
	}
	got, err := rolls.RollD20(ctx, &rolls.RollD20Input{Roller: seventeenThenFour,
		Source:  dndevents.RollSource{Ref: refs.Abilities.Strength(), Name: "Probe attack", SourceID: actor},
		Granted: sources(folded.AdvantageSources), Imposed: sources(folded.DisadvantageSources)})
	s.Require().NoError(err)
	return got.Trace
}

// pair asserts the trace is two d20s, the lower kept, under rule disadvantage
// and brought by the status named Probe.
func (s *statusSuite) pair(trace *dndevents.DiceTrace, msg string) {
	s.Require().NotNil(trace.Keep, "%s: no keep rule at all", msg)
	s.Equal(dndevents.KeepDisadvantage, trace.Keep.Rule, msg)
	s.Equal([]int{17, 4}, trace.OriginalRolls, "%s: both faces", msg)
	s.Equal(4, trace.Subtotal, "%s: the lower face is kept", msg)
	s.Require().Len(trace.Keep.Imposed, 1, msg)
	s.Equal("Probe", trace.Keep.Imposed[0].Name, "%s: the status is named as the source", msg)
	s.Empty(trace.Keep.Granted, msg)
}

// straight asserts the trace is one d20 and no rule touched it.
func (s *statusSuite) straight(trace *dndevents.DiceTrace, msg string) {
	s.Nil(trace.Keep, msg)
	s.Equal([]int{11}, trace.OriginalRolls, msg)
}

func (s *statusSuite) probe(change string) *world {
	w := s.world()
	s.give(w, s.compile(change, `{"ends_on":"rest"}`))
	return w
}

// 1. A HOLDER'S CHECK IS MADE WITH TWO D20s AND THE LOWER IS KEPT.
func (s *statusSuite) TestDisadvantageOnChecksKeepsTheLowerD20() {
	w := s.probe(`{"disadvantage":"checks"}`)
	s.pair(s.checkTrace(w, "B", abilities.STR), "the holder's check")
}

// 2. THE SAME FOR A SAVING THROW.
func (s *statusSuite) TestDisadvantageOnSavesKeepsTheLowerD20() {
	w := s.probe(`{"disadvantage":"saves"}`)
	s.pair(s.saveTrace(w, "B"), "the holder's save")
}

// 3. THE SAME FOR AN ATTACK BY THE HOLDER.
func (s *statusSuite) TestDisadvantageOnAttacksKeepsTheLowerD20() {
	w := s.probe(`{"disadvantage":"attacks"}`)
	s.pair(s.attackTrace(w, "B", "A", true), "the holder's attack")
}

// 4. AN ATTACK AGAINST THE HOLDER IS AT DISADVANTAGE; AN ATTACK BY IT IS NOT.
func (s *statusSuite) TestDisadvantageAgainstYouIsOnTheAttackersRoll() {
	w := s.probe(`{"disadvantage":"attacks against you"}`)
	s.pair(s.attackTrace(w, "A", "B", true), "an attack against the holder")
	s.straight(s.attackTrace(w, "B", "A", true), "an attack by the holder")
}

// 5. A when NARROWS IT: strength, and melee.
func (s *statusSuite) TestDisadvantageWhenNarrowsTheRoll() {
	w := s.probe(`{"disadvantage":"checks","when":{"ability":"strength"}}`)
	s.pair(s.checkTrace(w, "B", abilities.STR), "a strength check")
	s.straight(s.checkTrace(w, "B", abilities.DEX), "a dexterity check by the same holder")

	w = s.probe(`{"disadvantage":"attacks against you","when":{"attack":"melee"}}`)
	s.pair(s.attackTrace(w, "A", "B", true), "a melee attack against the holder")
	s.straight(s.attackTrace(w, "A", "B", false), "a ranged attack against the holder")
}

// 6. SOMEONE WHO DOES NOT HOLD THE STATUS ROLLS ONE D20.
func (s *statusSuite) TestDisadvantageIsNotAnothersMembers() {
	w := s.probe(`{"disadvantage":"checks"}`)
	s.pair(s.checkTrace(w, "B", abilities.STR), "the holder")
	s.straight(s.checkTrace(w, "A", abilities.STR), "someone who does not hold it")
}

// 7. ADVANTAGE FROM ONE STATUS AND DISADVANTAGE FROM ANOTHER CANCEL.
func (s *statusSuite) TestAdvantageAndDisadvantageFromTwoStatusesCancel() {
	w := s.probe(`{"disadvantage":"checks"}`)
	s.pair(s.checkTrace(w, "B", abilities.STR), "the disadvantage alone")
	doc := `{"name":"Blessed","changes":[{"advantage":"checks"}],"maintenance":[{"ends_on":"rest"}],"again":"ignored"}`
	blessed, err := status.Compile(&status.CompileInput{ID: "blessed", Status: json.RawMessage(doc)})
	s.Require().NoError(err)
	s.giveAs(w, blessed, "blessed")
	trace := s.checkTrace(w, "B", abilities.STR)
	s.Require().NotNil(trace.Keep)
	s.Equal(dndevents.KeepCancelled, trace.Keep.Rule)
	s.Equal([]int{11}, trace.OriginalRolls, "one d20")
	s.Require().Len(trace.Keep.Granted, 1)
	s.Equal("Blessed", trace.Keep.Granted[0].Name)
	s.Require().Len(trace.Keep.Imposed, 1)
	s.Equal("Probe", trace.Keep.Imposed[0].Name)
}

// 8. WHEN THE STATUS ENDS THE NEXT ROLL IS ONE D20.
func (s *statusSuite) TestDisadvantageEndsWithTheStatus() {
	w := s.probe(`{"disadvantage":"checks"}`)
	s.pair(s.checkTrace(w, "B", abilities.STR), "before the rest")
	s.Require().NoError(beats["rest"](w.bus, "B"))
	s.straight(s.checkTrace(w, "B", abilities.STR), "after the rest")
}

// 9. REFUSALS, each with its sentence.
func (s *statusSuite) TestDisadvantageRefusals() {
	doc := func(changes string) string {
		return `{"name":"Cursed","changes":[` + changes + `],"maintenance":[{"ends_on":"rest"}],"again":"ignored"}`
	}
	for name, tc := range map[string]struct{ changes, want string }{
		"a value that is not one of the four": {`{"disadvantage":"sneezes"}`, `changes[0].disadvantage: "sneezes" is not one of`},
		"a when word the value does not take": {`{"disadvantage":"checks","when":{"attack":"melee"}}`, "changes[0].when.attack: disadvantage cannot be narrowed by attack; it can use ability"},
		"advantage then disadvantage, same":   {`{"advantage":"checks"},{"disadvantage":"checks"}`, "changes[1]: disadvantage: checks cancels advantage: checks at changes[0], which has the same value and the same when: the roll is made with one d20 and neither does anything; remove one of the two entries"},
		"disadvantage then advantage, same":   {`{"disadvantage":"saves","when":{"ability":"strength"}},{"advantage":"saves","when":{"ability":"strength"}}`, "changes[1]: advantage: saves cancels disadvantage: saves at changes[0], which has the same value and the same when: the roll is made with one d20 and neither does anything; remove one of the two entries"},
	} {
		s.Run(name, func() {
			_, err := status.Compile(&status.CompileInput{ID: "cursed", Status: json.RawMessage(doc(tc.changes))})
			s.Require().Error(err)
			s.T().Log(err.Error())
			s.Contains(err.Error(), tc.want)
		})
	}
	// The same pair with a different when compiles, and so do two of one word.
	for name, changes := range map[string]string{
		"different when":       `{"advantage":"checks","when":{"ability":"strength"}},{"disadvantage":"checks","when":{"ability":"dexterity"}}`,
		"one with a when":      `{"advantage":"checks"},{"disadvantage":"checks","when":{"ability":"strength"}}`,
		"different value":      `{"advantage":"checks"},{"disadvantage":"saves"}`,
		"two disadvantages":    `{"disadvantage":"checks"},{"disadvantage":"checks"}`,
		"two advantages today": `{"advantage":"checks"},{"advantage":"checks"}`,
	} {
		s.Run("compiles: "+name, func() {
			_, err := status.Compile(&status.CompileInput{ID: "cursed", Status: json.RawMessage(doc(changes))})
			s.NoError(err)
		})
	}
}

// 10. WHAT A PERSON READS: the say text uses the table's labels, and Words()
// lists the word with its four values and their when words.
func (s *statusSuite) TestDisadvantageIsSaidAndPublished() {
	out, err := s.say("cursed", `{"name":"Cursed","changes":[{"disadvantage":"checks","when":{"ability":"strength"}},{"disadvantage":"attacks"},{"disadvantage":"saves"},{"disadvantage":"attacks against you","when":{"attack":"melee"}}],"maintenance":[{"ends_on":"rest"}],"again":"ignored"}`)
	s.Require().NoError(err)
	s.Equal("disadvantage on checks, only when the ability is strength", out.Parts[0].Text)
	s.Equal("disadvantage on attacks", out.Parts[1].Text)
	s.Equal("disadvantage on saving throws", out.Parts[2].Text)
	s.Equal("attacks against the holder have disadvantage, only for melee attacks", out.Parts[3].Text)

	var found *status.Word
	words := status.Words(&status.WordsInput{}).Words
	for i := range words {
		if words[i].Word == "disadvantage" {
			found = &words[i]
		}
	}
	s.Require().NotNil(found, "the table lists disadvantage")
	s.Equal(status.PlaceChange, found.Place)
	s.Equal("disadvantage on {value}", found.Label)
	var got []string
	for _, v := range found.Values {
		got = append(got, v.Word+" | "+v.Label+" | "+strings.Join(v.When, ","))
	}
	s.Equal([]string{
		"checks | disadvantage on checks | ability",
		"saves | disadvantage on saving throws | ability",
		"attacks | disadvantage on attacks | ability,attack",
		"attacks against you | attacks against the holder have disadvantage | ability,attack",
	}, got)
	// The advantage row beside it is as it was.
	for _, w := range words {
		if w.Word == "advantage" {
			s.Equal("advantage on {value}", w.Label)
			s.Require().Len(w.Values, 4)
			s.Equal("attacks against the holder have advantage", w.Values[3].Label)
		}
	}
}

// 11. A STATUS WITH ONLY ADVANTAGE PARTS, SAVED BEFORE THIS SLICE, LOADS AND
// SAVES BYTE FOR BYTE. The golden is the stored form of the held conditions,
// taken from origin/main before the change.
func (s *statusSuite) TestAnAdvantageStatusSavedBeforeLoadsAndSavesAsItWas() {
	raw, err := os.ReadFile("testdata/advantage_held.golden.json")
	s.Require().NoError(err)
	var golden []json.RawMessage
	s.Require().NoError(json.Unmarshal(raw, &golden))
	s.Require().Len(golden, 2, "the coordinator and the recipient")
	compact := func(in []byte) string {
		var out bytes.Buffer
		s.Require().NoError(json.Compact(&out, in))
		return out.String()
	}
	for i, stored := range golden {
		loaded, err := conditions.LoadJSON(stored)
		s.Require().NoError(err, "entry %d loads", i)
		saved, err := loaded.ToJSON()
		s.Require().NoError(err)
		s.Equal(compact(stored), compact(saved), "entry %d saves as it was stored", i)
	}
	// Giving the same status today stores the same bytes.
	w := s.world()
	s.give(w, s.compile(`{"advantage":"checks","when":{"ability":"strength"}},{"advantage":"attacks against you","when":{"attack":"melee"}}`, `{"ends_on":"rest"}`))
	held := w.sheets[1].GetConditions()
	s.Require().Len(held, len(golden))
	for i, c := range held {
		saved, err := c.ToJSON()
		s.Require().NoError(err)
		s.Equal(compact(golden[i]), compact(saved), "entry %d stored today", i)
	}
}

// The stored form of a held disadvantage part beside a held advantage part.
func (s *statusSuite) TestTheStoredFormNamesTheKind() {
	w := s.probe(`{"advantage":"checks","when":{"ability":"strength"}},{"disadvantage":"checks"}`)
	var kinds []string
	for _, c := range w.sheets[1].GetConditions() {
		saved, err := c.ToJSON()
		s.Require().NoError(err)
		var doc struct {
			Bindings struct {
				Parts []struct {
					Key    string          `json:"key"`
					Kind   string          `json:"kind"`
					Params json.RawMessage `json:"params"`
				} `json:"parts"`
			} `json:"bindings"`
		}
		s.Require().NoError(json.Unmarshal(saved, &doc))
		for _, p := range doc.Bindings.Parts {
			if p.Kind == "advantage" || p.Kind == "disadvantage" {
				kinds = append(kinds, p.Key+" "+p.Kind+" "+string(p.Params))
			}
		}
	}
	s.Equal([]string{`changes/change-0 advantage {"on":"ability_check"}`, `changes/change-1 disadvantage {"on":"ability_check"}`}, kinds)
}
