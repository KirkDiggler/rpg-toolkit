// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// CheckResumeInput answers the one pause [MakeCheck] poses.
type CheckResumeInput struct {
	// Pause is [CheckOutput.Posed], as the host stored it. REQUIRED.
	Pause Pause

	// Answer is [Take] or [Decline]. REQUIRED.
	Answer Answer

	// Character is the checker's own record, freshly loaded by the caller —
	// not carried in Frozen, because persistence is the caller's business,
	// the same division [Input.Participants] keeps from a resumed Machine.
	// REQUIRED whichever the answer is: this entry attaches and installs
	// truth unconditionally (TestOnlyTheDoorInstallsGameContext), so even
	// declining needs a sheet to attach.
	Character *character.Data

	// Others are handed in again at the resume, fresh, exactly as Character
	// is: the frozen state carries none of them. Pass the same participants
	// the check was made with, each as the host now stores them.
	Others []Participant

	// Roller rolls the offered die. REQUIRED when the answer takes.
	Roller dice.Roller

	// Game is the game's statuses, built by the host's session: what every
	// participant holds is loaded from it. REQUIRED: a call with none is
	// refused ([ErrNoGame]).
	Game *status.Game

	// Chooser answers the offers that arise on the statuses path after the
	// answer (a second status's die offered on the same check). Nil pauses
	// again at the next one ([CheckOutput.Posed]).
	Chooser StatusChooser

	// Places are handed in again at the resume, fresh, as Others are
	// ([CheckInput.Places]).
	Places []Place

	// NotHandedIn are holders the host affirms it cannot hand in
	// ([Input.NotHandedIn]): the same behaviour, told in ReachDropped.
	NotHandedIn []HolderNotHandedIn

	// Live is the encounter the roll is made in, lent, as [CheckInput.Live].
	Live LiveWorld
}

// ResumeCheck finishes a check somebody answered.
//
// It starts where the pause was: apply the answer, then hand back the same
// [CheckOutput] a finished [MakeCheck] would. Nothing is re-rolled and
// nothing is re-folded.
//
// A check that was posed with several offers asks about one at a time, in the
// order they were gathered. After an answer the check may still miss with an
// offer left: the output is then [CheckOutput.Posed] for the next offer, and
// carries no Result. [CheckOutput.DirtyCharacter] is set on that output too
// when the die just taken changed the sheet, and the host stores it before it
// answers the next question. A die that makes the check pass lands the verdict
// and the offers still left are never asked and never spent. Declining every
// offer is [Decline] repeated until Posed is nil.
//
// It refuses a frozen header whose version is not [PauseVersion] with
// [ErrStalePause], a header whose machine is not a check's with
// [ErrBadFrozen], and an answer the offer does not accept with
// [ErrNotOffered] — all before anything attaches.
//
// The checker is attached and truth installed unconditionally, whichever
// answer this is. [Decline] then touches the bus no further: declining costs
// nothing, so nothing is rolled and nothing published. Only [Take] rolls the
// die and publishes [dnd5eEvents.OfferTakenTopic], so the reloaded condition
// can react to its own die being spent and remove itself.
func ResumeCheck(ctx context.Context, in *CheckResumeInput) (*CheckOutput, error) {
	return resumeCheckOn(ctx, in, newSurface(events.NewEventBus()))
}

// resumeCheckOn is [ResumeCheck] with the surface handed in, for
// [makeCheckOn]'s testing reason.
func resumeCheckOn(ctx context.Context, in *CheckResumeInput, surf *surface) (*CheckOutput, error) {
	if in == nil {
		return nil, ErrNilInput
	}
	h, err := readFrozen(in.Pause.Frozen)
	if err != nil {
		return nil, err
	}
	// Only a check the statuses path froze ([machineCheckStatus]) resumes:
	// read and refused before anything attaches.
	if h.Machine != machineCheckStatus || !statusPauseKind(h.Kind) || in.Pause.Kind != h.Kind {
		return nil, fmt.Errorf("%w: %q/%q is not the pause a check poses", ErrBadFrozen, h.Machine, h.Kind)
	}
	if err := in.Answer.accepts(in.Pause.Ask.Offer); err != nil {
		return nil, err
	}
	onStatuses, err := readStatusCheck(h, in.Pause.Cost)
	if err != nil {
		return nil, err
	}

	if in.Character == nil {
		return nil, fmt.Errorf("%w: resuming a check requires the checker's own record", ErrBadParticipant)
	}

	// Attached and installed unconditionally, whichever answer this is: a
	// resumed entry that only sometimes attaches is exactly what
	// TestOnlyTheDoorInstallsGameContext refuses, because [Decline] would
	// otherwise be the one path in this package running without the door.
	one := Participant{Character: in.Character}
	if err := one.validate(); err != nil {
		return nil, err
	}
	if one.ID() != onStatuses.CheckerID {
		return nil, fmt.Errorf("%w: resuming %q's check with %q's sheet",
			ErrBadParticipant, onStatuses.CheckerID, one.ID())
	}
	participants, err := castWithOthers(one, in.Others)
	if err != nil {
		return nil, err
	}
	cast, err := attachAll(ctx, surf, &attachAllInput{
		Participants: participants,
		Roller:       refusingRoller{},
		Game:         in.Game,
		Places:       in.Places,
		NotHandedIn:  in.NotHandedIn,
	})
	if err != nil {
		_ = surf.teardown(ctx)
		return nil, err
	}
	ctx = installTruth(ctx, nil, cast, lentOrNone(in.Live))
	return resumeStatusCheck(ctx, in, onStatuses, cast, surf)
}
