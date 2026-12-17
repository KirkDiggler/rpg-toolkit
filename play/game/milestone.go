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
	// AskFailed marks the ask Key answered below the shared score Score (the
	// move's OutBelow); Amount is the result. PlayerFolded follows.
	AskFailed MilestoneKind = "ask_failed"
	// StepStarted marks the step at At, written in Word, starting.
	StepStarted MilestoneKind = "step_started"
	// StepEnded marks the step at At, written in Word, ending.
	StepEnded MilestoneKind = "step_ended"
	// GoEnded marks Player's go over in a turns or round step.
	GoEnded MilestoneKind = "go_ended"
	// PaymentLanded marks Amount paid by Player into the score Score.
	PaymentLanded MilestoneKind = "payment_landed"
	// SetUpDone marks a setup step's keys carried out; Key lists them.
	SetUpDone MilestoneKind = "set_up_done"
	// HandStarted marks a hand starting; Amount is its number.
	HandStarted MilestoneKind = "hand_started"
	// HandEnded marks a hand ended; Amount is its number.
	HandEnded MilestoneKind = "hand_ended"
	// RepeatCouldNotGoOn marks a repeat at At whose steps ended a whole pass
	// without waiting on anyone while its Until did not hold: the game goes to
	// the hand wait rather than loop.
	RepeatCouldNotGoOn MilestoneKind = "repeat_could_not_go_on"
	// AskCancelled marks the ask Key dropped because the player it waited on
	// folded.
	AskCancelled MilestoneKind = "ask_cancelled"
	// ScoreChanged marks Score changing by Amount for Player (zero for a
	// shared score).
	ScoreChanged MilestoneKind = "score_changed"
	// PlayerFolded marks Player leaving the game.
	PlayerFolded MilestoneKind = "player_folded"
	// PlayerSeated marks Player seated between hands, every per-player score at
	// its Start.
	PlayerSeated MilestoneKind = "player_seated"
	// Paid marks Amount owed to Player at settle.
	Paid MilestoneKind = "paid"
	// Settled marks the pot paid out; Amount is the carry.
	Settled MilestoneKind = "settled"
	// GroupResolved marks a group step's answers combined: Player is the winner
	// (empty for total, or when nobody answered), Amount the result, Score the
	// score the answers were read from and Key the method. A ScoreChanged for the
	// step's Into follows when the result reached its Beats.
	GroupResolved MilestoneKind = "group_resolved"
	// StepsEnded marks a hand's steps all ended, by play, with the game at the
	// hand wait; Amount is the hand's number. It follows the last StepEnded. It is
	// not emitted by EndHand, which is the caller calling a hand off.
	StepsEnded MilestoneKind = "steps_ended"
)

// Milestone is a boundary a verb crossed, returned as a value in causal order
// and never published.
type Milestone struct {
	Kind   MilestoneKind `json:"kind"`
	Player core.EntityID `json:"player,omitempty"`
	Move   string        `json:"move,omitempty"`
	Key    string        `json:"key,omitempty"`
	Score  string        `json:"score,omitempty"`
	At     []int         `json:"at,omitempty"`
	Word   StepWord      `json:"word,omitempty"`
	Amount int           `json:"amount,omitempty"`
}

// EffectMoments returns the closed list of moments an effect may hang on, in the
// order the design names them. The caller may keep the slice.
func EffectMoments() []MilestoneKind {
	return []MilestoneKind{AskAnswered, AskFailed, PlayerFolded, GoEnded, StepStarted, StepEnded, HandStarted, HandEnded, Paid, Settled, GroupResolved, StepsEnded}
}

// momentCarries says what a moment's milestone names, for Check: whether it has
// a Player and whether it has a Move.
var momentCarries = map[MilestoneKind]struct{ player, move bool }{
	AskAnswered: {true, true}, AskFailed: {true, true}, PlayerFolded: {true, false}, GoEnded: {true, false},
	StepStarted: {}, StepEnded: {}, HandStarted: {}, HandEnded: {}, Paid: {true, false}, Settled: {}, GroupResolved: {true, false}, StepsEnded: {},
}
