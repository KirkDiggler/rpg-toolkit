// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status

import (
	"encoding/json"
	jsonv2 "encoding/json/v2"
	"fmt"
	"strings"
	"sync"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rpgerr"
	dndfx "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/effects"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
)

// CannotMoveOutput says whether the creature may not move by its own will,
// and what forbids it.
type CannotMoveOutput struct {
	// CannotMove is true when anything held takes moving away.
	CannotMove bool
	// Sources are the names of what takes it away, in the order held.
	// Empty when the creature may move.
	Sources []string
}

// CannotActOutput says whether the creature may not act (no action, bonus
// action or reaction of its own), and what forbids it.
type CannotActOutput struct {
	// CannotAct is true when anything held takes acting away.
	CannotAct bool
	// Sources are the names of what takes it away, in the order held.
	// Empty when the creature may act.
	Sources []string
}

// CannotNoticeOutput says whether the creature perceives nothing (it
// neither sees nor hears), and what forbids it.
type CannotNoticeOutput struct {
	// CannotNotice is true when anything held takes noticing away.
	CannotNotice bool
	// Sources are the names of what takes it away, in the order held.
	// Empty when the creature may notice.
	Sources []string
}

// CannotSpeakOutput says whether the creature may not speak (it cannot say
// a line and cannot answer one), and what forbids it.
type CannotSpeakOutput struct {
	// CannotSpeak is true when anything held takes speaking away.
	CannotSpeak bool
	// Sources are the names of what takes it away, in the order held.
	// Empty when the creature may speak.
	Sources []string
}

// cannotBy is what the held statuses take away of what, by title, in the
// order held.
func cannotBy(limits Limits, what effects.Value) []string {
	var titles []string
	for _, id := range limits.Cannot[what] {
		titles = append(titles, limits.Titles[id])
	}
	return titles
}

// CannotMoveOf is whether limits take moving away, and by which statuses'
// titles.
func CannotMoveOf(limits Limits) *CannotMoveOutput {
	by := cannotBy(limits, CanMove)
	return &CannotMoveOutput{CannotMove: len(by) > 0, Sources: by}
}

// CannotActOf is whether limits take acting away, and by which statuses'
// titles.
func CannotActOf(limits Limits) *CannotActOutput {
	by := cannotBy(limits, CanAct)
	return &CannotActOutput{CannotAct: len(by) > 0, Sources: by}
}

// CannotNoticeOf is whether limits take noticing away, and by which
// statuses' titles.
func CannotNoticeOf(limits Limits) *CannotNoticeOutput {
	by := cannotBy(limits, CanNotice)
	return &CannotNoticeOutput{CannotNotice: len(by) > 0, Sources: by}
}

// CannotSpeakOf is whether limits take speaking away, and by which
// statuses' titles.
func CannotSpeakOf(limits Limits) *CannotSpeakOutput {
	by := cannotBy(limits, CanSpeak)
	return &CannotSpeakOutput{CannotSpeak: len(by) > 0, Sources: by}
}

// InitiativeInput is one creature: who it is, its ability scores, and the
// [Limits] its held statuses give (the zero Limits when it holds none).
type InitiativeInput struct {
	MemberID string
	Scores   shared.AbilityScores
	Limits   Limits
}

// InitiativeContribution is one named thing a creature adds to initiative.
type InitiativeContribution struct {
	// Ref is the content that adds it: a rule's own ref
	// (`dnd5e:rules:dexterity-initiative`), or the held status's ref.
	// Never nil.
	Ref *core.Ref
	// Source is what a player reads: "Dexterity", or a status's title.
	Source string
	// Amount is what it adds; negative subtracts.
	Amount int
}

// InitiativeOutput is a creature's initiative modifier and where it comes
// from.
type InitiativeOutput struct {
	// Total is the sum of Contributions.
	Total int
	// Contributions are the rules first, in library order, then each held
	// status's bonus, in the order held.
	Contributions []InitiativeContribution
}

// InitiativeOf is the ONE question a fight asks of a creature for its
// initiative: the rules every creature has (Dexterity), read from its
// scores, then each held status's flat bonus ([Limits].Initiative) by the
// status's ref and title, and their total. A rule whose amount reads a
// score the sheet does not state contributes nothing rather than reading
// the missing score as 0.
//
// Errors: a nil input or a blank member (CodeInvalidArgument), and a rules
// library that does not compile.
func InitiativeOf(in *InitiativeInput) (*InitiativeOutput, error) {
	if in == nil || strings.TrimSpace(in.MemberID) == "" {
		return nil, rpgerr.New(rpgerr.CodeInvalidArgument, "initiative requires a member")
	}
	rules, err := rulesLibrary()
	if err != nil {
		return nil, err
	}
	holder := &dndfx.HolderQuery{MemberID: in.MemberID, Scores: in.Scores}
	out := &InitiativeOutput{}
	for _, r := range rules {
		answer, err := dndfx.InitiativeBonusOf(&dndfx.HeldBonusInput{Output: r.output, Holder: holder})
		if err != nil {
			return nil, fmt.Errorf("rule %q: %w", r.source, err)
		}
		if answer.Answered {
			ref := r.ref
			out.Contributions = append(out.Contributions, InitiativeContribution{Ref: &ref, Source: r.source, Amount: answer.Amount})
			out.Total += answer.Amount
		}
	}
	for _, bonus := range in.Limits.Initiative {
		out.Contributions = append(out.Contributions, InitiativeContribution{
			Ref: RefOf(bonus.Status), Source: bonus.Title, Amount: bonus.Amount})
		out.Total += bonus.Amount
	}
	return out, nil
}

// rulesData is the rules library: the effects every creature has by rule,
// as data in the same part shape an author's effect compiles to. Each entry
// is a source a player reads and one part. A rule is never stored on a
// sheet: it is every creature's, always.
const rulesData = `[
 {"source":"Dexterity","part":{"key":"dexterity-initiative","kind":"initiative_bonus","on_terminal":"part",
  "amount":{"ability_modifier":{"ability":"dex"}}}}
]`

// ruleEntry is one rule as written.
type ruleEntry struct {
	Source string                `json:"source"`
	Part   dndfx.PartDeclaration `json:"part"`
}

// rule is one rule compiled and composed, unattached: a bound output nothing
// subscribes and no sheet holds.
type rule struct {
	ref    core.Ref
	source string
	output *effects.Bound
}

// rulesRef is the origin every rule is composed under. It names nothing a
// sheet holds.
var rulesRef = core.Ref{Module: "dnd5e", Type: "rules", ID: "every-creature"}

// rulesLibrary compiles rulesData once, the first time a rule is read.
var rulesLibrary = sync.OnceValues(func() ([]rule, error) { return compileRules(json.RawMessage(rulesData)) })

// compileRules decodes, validates and composes a rules library. It refuses
// unknown members, a blank source, a repeated key, and any part the effect
// vocabulary refuses (an unknown ability among them).
func compileRules(data json.RawMessage) ([]rule, error) {
	var entries []ruleEntry
	if err := jsonv2.Unmarshal(data, &entries, jsonv2.RejectUnknownMembers(true)); err != nil {
		return nil, fmt.Errorf("rules library: %w", err)
	}
	seen := map[string]bool{}
	out := make([]rule, 0, len(entries))
	for i, entry := range entries {
		if strings.TrimSpace(entry.Source) == "" {
			return nil, fmt.Errorf("rules library [%d]: a rule needs a source", i)
		}
		if seen[entry.Part.Key] {
			return nil, fmt.Errorf("rules library [%d]: repeated key %q", i, entry.Part.Key)
		}
		seen[entry.Part.Key] = true
		if err := dndfx.ValidatePart(&dndfx.ValidatePartInput{Declaration: entry.Part}); err != nil {
			return nil, fmt.Errorf("rules library %q: %w", entry.Source, err)
		}
		ref := core.Ref{Module: rulesRef.Module, Type: rulesRef.Type, ID: entry.Part.Key}
		bound, err := dndfx.BindPart(&dndfx.BindPartInput{Declaration: entry.Part, Ref: ref, HolderID: rulesRef.ID,
			ApplicationID: rulesRef.ID, DisplayName: entry.Source, Origin: dnd5eEvents.ConditionOrigin{Ref: rulesRef, EntityID: rulesRef.ID}})
		if err != nil {
			return nil, fmt.Errorf("rules library %q: %w", entry.Source, err)
		}
		composed, err := effects.Compose(bound.Part.Compose)
		if err != nil {
			return nil, fmt.Errorf("rules library %q: %w", entry.Source, err)
		}
		outputs := composed.CurrentOutputs()
		if len(outputs) != 1 {
			return nil, fmt.Errorf("rules library %q: a rule is one output, got %d", entry.Source, len(outputs))
		}
		out = append(out, rule{ref: ref, source: entry.Source, output: outputs[0]})
	}
	return out, nil
}
