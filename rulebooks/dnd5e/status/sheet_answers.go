// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status

import (
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rpgerr"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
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

// CannotReactOutput says whether the creature may not take a reaction,
// and what forbids it: a status that takes reacting away ([CanReact]) or
// acting, which takes reacting with it.
type CannotReactOutput struct {
	// CannotReact is true when anything held takes reacting away.
	CannotReact bool
	// Sources are the names of what takes it away, in the order held.
	// Empty when the creature may react.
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

// CannotReactOf is whether limits take reacting away, and by which
// statuses' titles: turned's own, and every status that takes acting.
func CannotReactOf(limits Limits) *CannotReactOutput {
	by := cannotBy(limits, CanReact)
	return &CannotReactOutput{CannotReact: len(by) > 0, Sources: by}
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
// initiative: the rule every creature has (its Dexterity modifier), read
// from its scores, then each held status's flat bonus ([Limits].Initiative)
// by the status's ref and title, and their total. A sheet that does not
// state Dexterity has no Dexterity contribution, rather than reading the
// missing score as 0.
//
// Errors: a nil input or a blank member (CodeInvalidArgument).
func InitiativeOf(in *InitiativeInput) (*InitiativeOutput, error) {
	if in == nil || strings.TrimSpace(in.MemberID) == "" {
		return nil, rpgerr.New(rpgerr.CodeInvalidArgument, "initiative requires a member")
	}
	out := &InitiativeOutput{}
	if _, stated := in.Scores[abilities.DEX]; stated {
		ref := dexterityInitiative
		amount := in.Scores.Modifier(abilities.DEX)
		out.Contributions = append(out.Contributions, InitiativeContribution{Ref: &ref, Source: "Dexterity", Amount: amount})
		out.Total += amount
	}
	for _, bonus := range in.Limits.Initiative {
		out.Contributions = append(out.Contributions, InitiativeContribution{
			Ref: RefOf(bonus.Status), Source: bonus.Title, Amount: bonus.Amount})
		out.Total += bonus.Amount
	}
	return out, nil
}

// dexterityInitiative is the ref of the rule every creature has: its
// Dexterity modifier adds to its initiative. No sheet holds it.
var dexterityInitiative = core.Ref{Module: "dnd5e", Type: "rules", ID: "dexterity-initiative"}
