// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package game

import "github.com/KirkDiggler/rpg-toolkit/core"

// MilestoneKind names a boundary a game verb crossed.
type MilestoneKind string

// The closed milestone kind set.
const (
	// MoveMade marks Player making Move.
	MoveMade MilestoneKind = "move_made"
	// AskOpened marks a move waiting on the rulebook's ask; Key names it.
	AskOpened MilestoneKind = "ask_opened"
	// AskAnswered marks the ask Key answered; Amount is the result and Score
	// the score it was stored in, if any.
	AskAnswered MilestoneKind = "ask_answered"
	// AskCancelled marks the ask Key dropped because the player it waited on
	// folded.
	AskCancelled MilestoneKind = "ask_cancelled"
	// ScoreChanged marks Score changing by Amount for Player (zero for a
	// shared score).
	ScoreChanged MilestoneKind = "score_changed"
	// PlayerFolded marks Player leaving the game.
	PlayerFolded MilestoneKind = "player_folded"
	// Paid marks Amount owed to Player at settle.
	Paid MilestoneKind = "paid"
	// Settled marks the pot paid out; Amount is the carry.
	Settled MilestoneKind = "settled"
)

// Milestone is a boundary a verb crossed, returned as a value in causal order
// and never published.
type Milestone struct {
	Kind   MilestoneKind `json:"kind"`
	Player core.EntityID `json:"player,omitempty"`
	Move   string        `json:"move,omitempty"`
	Key    string        `json:"key,omitempty"`
	Score  string        `json:"score,omitempty"`
	Amount int           `json:"amount,omitempty"`
}
