// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/play/game"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay/internal/handplay"
)

// GiveStatus is one status the table asks its host to give: to whom, which
// (the name the game writes, as the site declares it) and why.
type GiveStatus struct {
	// Member is the seat that gets the status.
	Member string
	// Status is the status's name, as the game writes it. The table never builds
	// or holds the status, and reads no part of its name.
	Status string
	// Why is the reason, in words: the game and the move that put the seat out.
	Why string
}

// Statuses is the host's side of a status a game gives: the table asks, and the
// host gives it through the one machinery it already gives every status with. It
// is handed in like the Door and speaks tableplay's own types. A status outlasts
// the game, and is never a copy the game holds.
//
// A GIVE IS PROVISIONAL UNTIL THE VERB RETURNS, as a Door's Pay is: the table
// cannot take a Give back, and a verb can fail after it (a guard's go, a later
// ask). The host applies what its Statuses took only when the verb returns
// without error, and drops it when the verb returns an error. An error from Give
// is the host's refusal, and does NOT end the verb: the failed save stands (the
// seat is out), and the refusal is written as a record-only [StepStatusRefused]
// with its reason. An error that is no refusal (the host's store failing) is
// treated the same, for failing the verb would let the seat roll again.
type Statuses interface {
	Give(ctx context.Context, in *GiveStatus) error
}

// requestGiveStatus is the kind of the one request the table carries out today:
// give the player a status, by the name in the body, `{"status": "<name>"}`.
//
// SCAFFOLDING THE NEXT SLICE (the table's registry of kinds, rpg-project#1651)
// REMOVES: the table reads the game's own effects for this one kind and calls
// Statuses.Give as it did when handplay carried a side list of fail statuses. The
// registry replaces this word, the reading and the check below.
const requestGiveStatus = "give-status"

// giveStatusBody is the body of a give-status request.
type giveStatusBody struct {
	Status string `json:"status"`
}

// failStatusIn is the status the game's effect on this move's ask failing asks
// for, and whether it asks for one. Scaffolding: see requestGiveStatus.
func failStatusIn(rules handplay.Rules, move string) (string, bool) {
	for _, e := range rules.Play.On {
		if e.Moment != game.AskFailed || e.Move != move || e.To != game.ThePlayer || e.Request.Kind != requestGiveStatus {
			continue
		}
		var body giveStatusBody
		if json.Unmarshal(e.Request.Body, &body) != nil {
			return "", false // refused at build by checkStatusEffects
		}

		return body.Status, true
	}

	return "", false
}

// checkStatusEffects refuses every effect the table could not carry out, so none
// is silently dropped: one of any kind but give-status (named by its kind), and a
// give-status effect that is not on a move's ask failing, for the player,
// with a status named in an object body, and at most one to a move. Scaffolding:
// see requestGiveStatus.
func checkStatusEffects(rules handplay.Rules) error {
	seen := map[string]bool{}
	for i, e := range rules.Play.On {
		at := fmt.Sprintf("Play.On[%d]", i)
		var body giveStatusBody
		switch {
		case e.Request.Kind != requestGiveStatus:
			return fmt.Errorf("%w: %s asks for %q, and the table carries out only %q", ErrBadSettings, at, e.Request.Kind, requestGiveStatus)
		case e.Moment != game.AskFailed || e.Move == "" || e.To != game.ThePlayer:
			return fmt.Errorf("%w: %s gives a status, which the table carries out only for the player on a named move's ask failing (moment %q, move %q, to %q)",
				ErrBadSettings, at, e.Moment, e.Move, e.To)
		case json.Unmarshal(e.Request.Body, &body) != nil || body.Status == "":
			return fmt.Errorf("%w: %s gives a status with no name: write the body as {\"status\": \"<name>\"}", ErrBadSettings, at)
		case seen[e.Move]:
			return fmt.Errorf("%w: %s gives move %q a second status; the table gives one", ErrBadSettings, at, e.Move)
		}
		seen[e.Move] = true
	}

	return nil
}

// failStatusOf is the status the game's move asks for when its ask fails, and
// whether it names one.
func (w *work) failStatusOf(move string) (string, bool, error) {
	rules, err := rulesOf(w.data.Settings)
	if err != nil {
		return "", false, fmt.Errorf("tableplay: %w", err)
	}
	status, ok := failStatusIn(rules, move)

	return status, ok, nil
}

// giveFailStatus asks for the status the move names, for a seat the move's ask
// has put out. A move that names none asks for nothing.
func (w *work) giveFailStatus(ctx context.Context, member, move string) error {
	status, ok, err := w.failStatusOf(move)
	if err != nil || !ok {
		return err
	}
	if w.statuses == nil {
		return fmt.Errorf("%w: %s fails %q and the game gives the status %q, and no Statuses was given", ErrNilInput, member, move, status)
	}
	why := fmt.Sprintf("failed %q at %q", move, w.data.Settings.Game.ID)
	if err := w.statuses.Give(ctx, &GiveStatus{Member: member, Status: status, Why: why}); err != nil {
		// THE FAILED SAVE STANDS: a verb that failed here would let the seat roll again.
		return w.stepFor(Step{
			Kind: StepStatusRefused, Seat: member, Move: move, RecordOnly: true,
			Detail: []string{fmt.Sprintf("the host did not give the status %q: %s", status, err.Error())},
		}, sight{})
	}

	return nil
}
