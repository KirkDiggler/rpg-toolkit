// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"encoding/json"
	"fmt"

	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	dndEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
)

// RetaliationOutcome preserves provider identity and the save/damage result.
type RetaliationOutcome struct {
	Offer    dndEvents.PostHitOffer
	TargetID string
	Result   ContestOutcome
}

// frozenPostHit is a strike stopped after a settled hit, on a defender's
// post-hit reaction. The hit was told with the pause; the resume tells only
// the retaliation, as a [StrikeOutcome.Continued] strike.
//
// When the retaliation's own save paused, Retaliation holds that contest's
// whole frozen header and Cost is nil: the reaction was paid when it was taken.
type frozenPostHit struct {
	AttackerID  string                   `json:"attacker_id"`
	TargetID    string                   `json:"target_id"`
	Opportunity bool                     `json:"opportunity,omitempty"`
	Definition  combatActions.Definition `json:"definition"`
	Outcome     StrikeOutcome            `json:"outcome"`
	Offer       dndEvents.PostHitOffer   `json:"offer"`
	Cost        *Cost                    `json:"cost,omitempty"`
	Retaliation json.RawMessage          `json:"retaliation,omitempty"`
}

// posePostHit pauses on a settled hit for the defender's reaction, at the
// price the one table states for it. The settled hit rides the pause to the
// driver, so it is told now, once.
func (m *strikeMachine) posePostHit(offer dndEvents.PostHitOffer) (Step, error) {
	cost := reactionCost(offer.ReactorID, coreResources.ResourceKey(offer.ResourceKey))
	frozen, err := writeFrozen(machinePostHit, PausePostHit, frozenPostHit{
		AttackerID: m.in.AttackerID, TargetID: m.in.TargetID, Opportunity: m.in.Opportunity,
		Definition: m.in.Definition, Outcome: m.outcome, Offer: offer, Cost: cost,
	})
	if err != nil {
		return nil, err
	}
	return Pause{
		Kind:    PausePostHit,
		Ask:     Ask{Audience: offer.ReactorID, Offer: offerFromPostHit(offer)},
		Cost:    cost,
		Frozen:  frozen,
		settled: m.reported(),
	}, nil
}

// resumePostHit finishes a strike paused on a post-hit reaction, or on the
// save of a retaliation that reaction started.
func resumePostHit(h frozenHeader, in *ResumeInput) (Machine, error) {
	var frozen frozenPostHit
	if err := decodeState(h, &frozen); err != nil {
		return nil, err
	}
	if err := samePrice(frozen.Cost, in.Pause.Cost); err != nil {
		return nil, err
	}
	if frozen.AttackerID == "" || frozen.TargetID == "" {
		return nil, fmt.Errorf("%w: invalid post-hit identity", ErrBadFrozen)
	}
	if frozen.Offer.ReactorID != frozen.TargetID || !frozen.Outcome.Hit {
		return nil, fmt.Errorf("%w: incomplete post-hit phase", ErrBadFrozen)
	}
	resume := &strikeResume{answer: in.Answer, postHit: &frozen}
	if len(frozen.Retaliation) > 0 {
		nested, err := resumeInner(frozen.Retaliation, in, machineContest)
		if err != nil {
			return nil, err
		}
		resume.retaliation = nested
	} else if h.Kind != PausePostHit {
		return nil, fmt.Errorf("%w: a post-hit reaction paused as %q", ErrBadFrozen, h.Kind)
	}
	return resumedStrike(frozen.AttackerID, frozen.TargetID, frozen.Definition, frozen.Opportunity, in.Roller, resume), nil
}
