// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// table_host.go is the session's answer to the table's one seam: a
// [tableplay.Host] over the checker, the door and the status giver the session
// already builds for a verb (rpg-project#1652, S20d). The table asks for every
// roll, payment and status by a KIND; the session answers each kind through the
// same machinery as before, and the one Host a verb is handed is the one a view
// is judged by.

// The asks the three seams answer, in the session's own words (tableplay no
// longer carries them). A request's body is decoded into one of these.
type (
	skillAsk struct {
		Member  string
		Skill   string
		Imposed []tableplay.Situation
	}
	saveAsk struct {
		Member  string
		Ability string
	}
	worsenAsk struct {
		Score     tableplay.Score
		Situation tableplay.Situation
	}
	payAsk struct {
		Member  string
		Key     string
		Profile *combat.SpendProfile
		Budget  combat.PoolSource
	}
	paid     struct{ Refused string }
	holdsAsk struct{ Members []string }
	holdings struct{ Coin map[string]int }
	giveAsk  struct{ Member, Status, Why string }
)

// The bodies of the table's own kinds, as tableplay writes them (its types are
// unexported; the shapes are the wire's).
type (
	skillBodyWire struct {
		Skill   string                `json:"skill"`
		Imposed []tableplay.Situation `json:"imposed,omitempty"`
	}
	savingThrowBodyWire struct {
		Ability string `json:"ability"`
	}
	remakeBodyWire struct {
		Standing  tableplay.Score     `json:"standing"`
		Situation tableplay.Situation `json:"situation"`
	}
	payBodyWire struct {
		Key     string          `json:"key"`
		Profile json.RawMessage `json:"profile"`
	}
	giveBodyWire struct {
		ID string `json:"id"`
	}
)

// tableHost answers every kind the table asks of the session, over one verb's
// seams. It is built once per verb ([Manager.tableSeamsFor]) and handed to the
// verb, to every view the verb answers, and to the launch and the words.
type tableHost struct {
	checker  *tableChecker
	door     *tableDoor
	statuses *tableStatuses
}

var _ tableplay.Host = &tableHost{}

// newTableHost is THE ONE PLACE a table host is made: over one verb's seams when
// it runs a verb, and over none for a read that only lists kinds (a view). A
// host with no seams answers its kinds and refuses to answer any request.
func newTableHost(checker *tableChecker, door *tableDoor, statuses *tableStatuses) *tableHost {
	return &tableHost{checker: checker, door: door, statuses: statuses}
}

// readHost is the host a view is judged by when no verb is running: the same
// host, over no seams.
func readHost() tableplay.Host { return newTableHost(nil, nil, nil) }

var errHostHasNoSeams = fmt.Errorf("%w: a host over no verb was asked to answer a request", ErrInvalidSession)

// Kinds is every kind the session answers, each a read or a change.
func (h *tableHost) Kinds() []tableplay.KindInfo {
	return []tableplay.KindInfo{
		{Kind: tableplay.KindSkillCheck}, {Kind: tableplay.KindSavingThrow}, {Kind: tableplay.KindPassive},
		{Kind: tableplay.KindRemake}, {Kind: tableplay.KindCoinHeld},
		{Kind: tableplay.KindPay, Changes: true}, {Kind: tableplay.KindGiveStatus, Changes: true},
	}
}

// Read answers a read kind: a roll's total and working, a passive score, the
// coin a member holds. It changes nothing a verb has not kept for itself.
func (h *tableHost) Read(ctx context.Context, in *tableplay.Request) (*tableplay.Reading, error) {
	if h.checker == nil || h.door == nil {
		return nil, errHostHasNoSeams
	}
	switch in.Kind {
	case tableplay.KindSkillCheck:
		var b skillBodyWire
		if err := json.Unmarshal(in.Body, &b); err != nil {
			return nil, fmt.Errorf("a skill_check body: %w", err)
		}
		score, err := h.checker.RollSkill(ctx, &skillAsk{Member: in.Member, Skill: b.Skill, Imposed: b.Imposed})

		return reading(score, err)
	case tableplay.KindSavingThrow:
		var b savingThrowBodyWire
		if err := json.Unmarshal(in.Body, &b); err != nil {
			return nil, fmt.Errorf("a saving_throw body: %w", err)
		}
		score, err := h.checker.RollSave(ctx, &saveAsk{Member: in.Member, Ability: b.Ability})

		return reading(score, err)
	case tableplay.KindPassive:
		total, err := h.checker.Passive(ctx, in.Member)
		if err != nil {
			return nil, err
		}

		return &tableplay.Reading{Total: total}, nil
	case tableplay.KindRemake:
		var b remakeBodyWire
		if err := json.Unmarshal(in.Body, &b); err != nil {
			return nil, fmt.Errorf("a remake_at_disadvantage body: %w", err)
		}
		score, err := h.checker.Worsen(ctx, &worsenAsk{Score: b.Standing, Situation: b.Situation})

		return reading(score, err)
	case tableplay.KindCoinHeld:
		held, err := h.door.Holds(ctx, &holdsAsk{Members: []string{in.Member}})
		if err != nil {
			return nil, err
		}

		return &tableplay.Reading{Total: held.Coin[in.Member]}, nil
	}

	return nil, fmt.Errorf("%w: no read kind %q", ErrInvalidSession, in.Kind)
}

// reading is a roll as the table reads it: the total, the working, and the
// edge, the number that breaks a tie between equal totals. EVERY roll a table
// asks (a player's, a guard's, a re-made one) is answered through here.
func reading(score *tableplay.Score, err error) (*tableplay.Reading, error) {
	if err != nil {
		return nil, err
	}
	edge, err := edgeOf(score)
	if err != nil {
		return nil, err
	}

	return &tableplay.Reading{Total: score.Total, Roll: score.Roll, Edge: edge}, nil
}

// edgeOf is what a roll added to its d20: the total less the kept d20. It is the
// modifier of the roll, and every die an effect adds beside the d20 (Bless's d4,
// say) with it, so `Total == kept d20 + Edge`. A roll with no d20 in its working
// has the sum of its modifiers for an edge.
func edgeOf(score *tableplay.Score) (int, error) {
	var recorded encounter.RollCalculation
	if err := json.Unmarshal(score.Roll, &recorded); err != nil {
		return 0, fmt.Errorf("%w: a roll that cannot be read: %v", ErrInvalidSession, err)
	}
	modifiers := 0
	for _, component := range recorded.Components {
		if trace := component.Dice; trace != nil && trace.DieSize == 20 && !component.SubtractDice {
			return score.Total - trace.Subtotal, nil
		}
		if component.Modifier != nil {
			modifiers += *component.Modifier
		}
	}

	return modifiers, nil
}

// payAskOf is the door's ask for a pay request.
func payAskOf(in *tableplay.Request) (*payAsk, error) {
	var b payBodyWire
	if err := json.Unmarshal(in.Body, &b); err != nil {
		return nil, fmt.Errorf("a pay body: %w", err)
	}
	var profile combat.SpendProfile
	if err := json.Unmarshal(b.Profile, &profile); err != nil {
		return nil, fmt.Errorf("a pay profile: %w", err)
	}

	return &payAsk{Member: in.Member, Key: b.Key, Profile: &profile, Budget: in.Budget}, nil
}

// Would answers, for a change kind, whether the session would make it now.
func (h *tableHost) Would(ctx context.Context, in *tableplay.Request) (*tableplay.Verdict, error) {
	if h.door == nil || h.statuses == nil {
		return nil, errHostHasNoSeams
	}
	switch in.Kind {
	case tableplay.KindPay:
		ask, err := payAskOf(in)
		if err != nil {
			return nil, err
		}
		ok, err := h.door.CanPay(ctx, ask)
		if err != nil {
			return nil, err
		}
		if !ok {
			return &tableplay.Verdict{Refused: "the Door will not pay it"}, nil
		}

		return &tableplay.Verdict{}, nil
	case tableplay.KindGiveStatus:
		// NO only when this place does not give the status at all; a creature that is
		// immune to it or already holds it is no refusal (rpg-toolkit#2909).
		var b giveBodyWire
		if err := json.Unmarshal(in.Body, &b); err != nil {
			return nil, fmt.Errorf("a give_status body: %w", err)
		}
		if _, declared := h.statuses.declared(b.ID); !declared {
			return &tableplay.Verdict{Refused: reasonNotDeclared}, nil
		}

		return &tableplay.Verdict{}, nil
	}

	return nil, fmt.Errorf("%w: no change kind %q", ErrInvalidSession, in.Kind)
}

// Do makes a change. A pay is the door's, held until the verb commits; a give is
// the status giver's, kept until the verb returns nil.
func (h *tableHost) Do(ctx context.Context, in *tableplay.Request) (*tableplay.Done, error) {
	if h.door == nil || h.statuses == nil {
		return nil, errHostHasNoSeams
	}
	switch in.Kind {
	case tableplay.KindPay:
		ask, err := payAskOf(in)
		if err != nil {
			return nil, err
		}
		done, err := h.door.Pay(ctx, ask)
		if err != nil {
			return nil, err
		}

		return &tableplay.Done{Refused: done.Refused}, nil
	case tableplay.KindGiveStatus:
		var b giveBodyWire
		if err := json.Unmarshal(in.Body, &b); err != nil {
			return nil, fmt.Errorf("a give_status body: %w", err)
		}
		outcome, reason, err := h.statuses.give(ctx, &giveAsk{Member: in.Member, Status: b.ID, Why: in.Why})
		switch {
		case err != nil:
			return nil, err
		case outcome == giveRefused:
			return &tableplay.Done{Refused: reason}, nil
		case outcome == giveNothingApplied:
			return &tableplay.Done{NothingApplied: true}, nil
		}

		return &tableplay.Done{}, nil
	}

	return nil, fmt.Errorf("%w: no change kind %q", ErrInvalidSession, in.Kind)
}
