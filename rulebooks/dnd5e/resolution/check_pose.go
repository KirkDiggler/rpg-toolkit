// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"errors"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/checks"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// frozenCheck is a check stopped after its d20, in enough detail to finish it
// and in no more detail than that — the check sibling of [frozenPostRoll].
//
// THE FOLD IS STORED RATHER THAN RECOMPUTED, for [frozenPostRoll]'s reason: a
// sheet edited during the pause must not change what the checker was asked
// about after they answered.
type frozenCheck struct {
	CheckerID string                  `json:"checker_id"`
	Applied   encounter.CheckApproach `json:"applied"`
	DC        int                     `json:"dc"`
	Roll      int                     `json:"roll"`
	Total     int                     `json:"total"`
	IsNat1    bool                    `json:"is_nat1"`
	IsNat20   bool                    `json:"is_nat20"`

	BonusSources []dnd5eEvents.CheckBonusSource `json:"bonus_sources"`

	// Calculation is the settled pre-offer arithmetic and is reused verbatim
	// on resume. It is also where advantage and disadvantage are frozen: the
	// d20 component's keep record names the rules that granted or imposed and
	// the entities that brought them, so the parallel source lists that used
	// to sit beside it here would be a second copy of a fact that can
	// disagree with its own dice (rpg-project#462 R1).
	Calculation *dnd5eEvents.RollCalculation `json:"calculation"`

	// Offer is what was put on the table: the one being asked about now.
	Offer dnd5eEvents.Offer `json:"offer"`

	// Remaining is every offer still to ask after Offer, in the order they
	// were gathered. Empty (and absent from the bytes) when Offer is the last
	// question, which is every check that was ever posed with one offer.
	Remaining []dnd5eEvents.Offer `json:"remaining,omitempty"`
}

// poseCheckInput is what [poseCheck] needs to freeze one posed check.
type poseCheckInput struct {
	checkerID   string
	applied     encounter.CheckApproach
	result      *checks.AbilityCheckResult
	calculation *dnd5eEvents.RollCalculation
	offers      []dnd5eEvents.Offer
}

// poseCheck stops the check and hands its state out as bytes — the check
// sibling of [strikeMachine.pose]. It asks about the FIRST offer, in the order
// they were gathered, and freezes the rest to be asked after it.
//
// Every offer is checked before any is asked: one whose audience is not the
// checker is a window this slice has not designed a freeze for, and a ref-less
// or die-less offer is nothing to ask about.
func poseCheck(in poseCheckInput) (*Pause, error) {
	for _, offer := range in.offers {
		if err := validateCheckOffer(in.checkerID, offer); err != nil {
			return nil, err
		}
	}

	frozen := frozenCheck{
		CheckerID:    in.checkerID,
		Applied:      in.applied,
		DC:           in.result.DC,
		Roll:         in.result.Roll,
		Total:        in.calculation.Total,
		IsNat1:       in.result.IsNat1,
		IsNat20:      in.result.IsNat20,
		BonusSources: in.result.BonusSources,
		Calculation:  dnd5eEvents.CloneRollCalculation(in.calculation),
		Offer:        in.offers[0],
		Remaining:    in.offers[1:],
	}
	if len(frozen.Remaining) == 0 {
		frozen.Remaining = nil
	}
	return pauseCheck(&frozen)
}

// validateCheckOffer refuses an offer the check cannot ask the checker about.
func validateCheckOffer(checkerID string, offer dnd5eEvents.Offer) error {
	if offer.Audience != checkerID {
		return fmt.Errorf("%w: %q offered on %q's check, and only the checker is asked here",
			ErrNotOffered, offer.Audience, checkerID)
	}
	if offer.Ref == nil || offer.Die == "" {
		return fmt.Errorf("%w: an offer with no ref or no die is nothing to ask about", ErrNotOffered)
	}
	return nil
}

// pauseCheck freezes one question about frozen.Offer, with the arithmetic as it
// stands in frozen — the first question, and every later one, are posed here.
func pauseCheck(frozen *frozenCheck) (*Pause, error) {
	raw, err := writeFrozen(machineCheck, PauseCheckRoll, *frozen)
	if err != nil {
		return nil, err
	}

	return &Pause{
		Kind: PauseCheckRoll,
		Ask: Ask{
			Audience:    frozen.Offer.Audience,
			Offer:       offerFromRoll(frozen.Offer),
			Roll:        frozen.Roll,
			Total:       frozen.Total,
			Calculation: dnd5eEvents.CloneRollCalculation(frozen.Calculation),
		},
		Frozen: raw,
	}, nil
}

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

	// Game is the game's statuses, built by the host's session. With it and
	// no condition held, the call is on the statuses path ([callOnStatuses]);
	// otherwise it runs legacy and held statuses are carried untouched.
	Game *status.Game

	// Chooser answers the offers that arise on the statuses path after the
	// answer (a second status's die offered on the same check). Nil pauses
	// again at the next one ([CheckOutput.Posed]).
	Chooser StatusChooser

	// Places are handed in again at the resume, fresh, as Others are
	// ([CheckInput.Places]).
	Places []Place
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

// readLegacyCheck reads and checks a check the legacy path froze into
// frozen: its price, the answer, the die, the calculation, the offers.
//
// Errors: a price or a state that is not a check's ([ErrBadFrozen]); an
// answer the offer does not accept, or an offer that is not the checker's
// ([ErrNotOffered]).
func readLegacyCheck(h frozenHeader, in *CheckResumeInput, frozen *frozenCheck) error {
	if err := samePrice(nil, in.Pause.Cost); err != nil {
		return err
	}
	if err := in.Answer.accepts(in.Pause.Ask.Offer); err != nil {
		return err
	}
	if err := decodeState(h, frozen); err != nil {
		return err
	}
	if frozen.Roll < 1 || frozen.Roll > 20 {
		return fmt.Errorf("%w: a d20 does not read %d", ErrBadFrozen, frozen.Roll)
	}
	if err := dnd5eEvents.ValidateRollCalculation(frozen.Calculation); err != nil {
		return fmt.Errorf("%w: calculation: %v", ErrBadFrozen, err)
	}
	if frozen.Calculation.Total != frozen.Total {
		return fmt.Errorf("%w: total does not match the frozen calculation", ErrBadFrozen)
	}
	for _, offer := range append([]dnd5eEvents.Offer{frozen.Offer}, frozen.Remaining...) {
		if err := validateCheckOffer(frozen.CheckerID, offer); err != nil {
			return err
		}
	}
	return nil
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
	// A check the statuses path froze ([machineCheckStatus]) or the legacy
	// check's ([machineCheck]): each read and refused before anything
	// attaches, then attached through the one door below.
	var frozen frozenCheck
	var onStatuses *frozenCheckStatus
	switch {
	case h.Machine == machineCheckStatus && h.Kind == PauseStatusOffer && in.Pause.Kind == PauseStatusOffer:
		if err := in.Answer.accepts(in.Pause.Ask.Offer); err != nil {
			return nil, err
		}
		onStatuses, err = readStatusCheck(h, in.Pause.Cost)
		if err != nil {
			return nil, err
		}
		frozen.CheckerID = onStatuses.CheckerID
	case h.Machine == machineCheck && h.Kind == PauseCheckRoll && in.Pause.Kind == PauseCheckRoll:
		if err := readLegacyCheck(h, in, &frozen); err != nil {
			return nil, err
		}
	default:
		return nil, fmt.Errorf("%w: %q/%q is not the pause a check poses", ErrBadFrozen, h.Machine, h.Kind)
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
	if one.ID() != frozen.CheckerID {
		return nil, fmt.Errorf("%w: resuming %q's check with %q's sheet",
			ErrBadParticipant, frozen.CheckerID, one.ID())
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
	})
	if err != nil {
		_ = surf.teardown(ctx)
		return nil, err
	}
	ctx = installTruth(ctx, nil, cast, nil)
	if onStatuses != nil {
		return resumeStatusCheck(ctx, in, onStatuses, cast, surf)
	}

	ch, ok := cast.Character(one.ID())
	if !ok {
		return nil, errors.Join(
			fmt.Errorf("%w: %q attached but is not in the cast", ErrBadParticipant, one.ID()),
			surf.teardown(ctx),
		)
	}

	calculation := dnd5eEvents.CloneRollCalculation(frozen.Calculation)
	total := frozen.Total

	// [Decline] touches the bus no further than the attach above: declining
	// costs nothing, so nothing is rolled and nothing is published — the die
	// stays in hand for the next check, exactly as an offer nobody takes does
	// everywhere else in this package.
	if in.Answer.Taken() {
		if in.Roller == nil {
			return nil, errors.Join(
				fmt.Errorf("%w: a resumed check rolls with no roller", ErrNoRoller), surf.teardown(ctx))
		}

		size, sizeErr := parseDieSize(frozen.Offer.Die)
		if sizeErr != nil {
			return nil, errors.Join(fmt.Errorf("%w: offered die: %v", ErrBadFrozen, sizeErr), surf.teardown(ctx))
		}
		face, rollErr := in.Roller.Roll(ctx, size)
		if rollErr != nil {
			return nil, errors.Join(fmt.Errorf("roll offered die: %w", rollErr), surf.teardown(ctx))
		}

		component := dnd5eEvents.RollComponent{
			Source: dnd5eEvents.RollSource{
				Ref: cloneCoreRef(frozen.Offer.Ref), Name: frozen.Offer.Name, SourceID: frozen.Offer.SourceID,
			},
			Dice: &dnd5eEvents.DiceTrace{
				Notation: dice.SimplePool(1, size, 0).Notation(), DieSize: size,
				OriginalRolls: []int{face}, FinalRolls: []int{face}, Subtotal: face,
			},
		}
		calculation.Components = append(calculation.Components, component)
		calculation.Total += face
		if err := dnd5eEvents.ValidateRollCalculation(calculation); err != nil {
			return nil, errors.Join(fmt.Errorf("append offered die: %w", err), surf.teardown(ctx))
		}
		total = calculation.Total

		if err := dnd5eEvents.OfferTakenTopic.On(surf).Publish(ctx, dnd5eEvents.OfferTakenEvent{
			Audience: frozen.Offer.Audience, Ref: frozen.Offer.Ref, Face: face,
		}); err != nil {
			return nil, errors.Join(fmt.Errorf("publish offer taken: %w", err), surf.teardown(ctx))
		}
	}

	tearErr := surf.teardown(ctx)
	if tearErr != nil {
		return nil, fmt.Errorf("resolution: teardown: %w", tearErr)
	}

	dirty, dirtyAll, err := checkDirty(cast, ch.GetID())
	if err != nil {
		return nil, fmt.Errorf("resolution: check for %q: %w", ch.GetID(), err)
	}

	// The check still misses and an offer is left: ask about the next one, with
	// the arithmetic so far frozen. A check that now passes lands its verdict
	// and leaves the rest unasked and unspent.
	if len(frozen.Remaining) > 0 && total < frozen.DC {
		frozen.Offer, frozen.Remaining = frozen.Remaining[0], frozen.Remaining[1:]
		if len(frozen.Remaining) == 0 {
			frozen.Remaining = nil
		}
		frozen.Calculation, frozen.Total = calculation, total
		next, err := pauseCheck(&frozen)
		if err != nil {
			return nil, err
		}
		return &CheckOutput{Posed: next, DirtyCharacter: dirty, DirtyCharacters: dirtyAll}, nil
	}

	result := &checks.AbilityCheckResult{
		Roll:         frozen.Roll,
		Total:        total,
		DC:           frozen.DC,
		Success:      total >= frozen.DC,
		IsNat1:       frozen.IsNat1,
		IsNat20:      frozen.IsNat20,
		BonusSources: frozen.BonusSources,
		Calculation:  calculation,
	}

	return &CheckOutput{
		Result: result, Applied: frozen.Applied, Calculation: calculation,
		DirtyCharacter: dirty, DirtyCharacters: dirtyAll,
	}, nil
}
