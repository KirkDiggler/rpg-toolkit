// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

import (
	"context"
	"errors"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/mind/behavior"
	"github.com/KirkDiggler/rpg-toolkit/mind/machine"
)

// SenderName names who lands a moment on a creature's machine.
type SenderName string

// SenderWorld is the world: time, a turn, a bump, a hail, a sound, a sighting.
// Every moment the encounter lands today has this sender.
const SenderWorld SenderName = "world"

// moment is one thing landed on a creature's machine: the beat, what it
// carries, when, and whom it is about. It is the world's construction today
// ([worldMoment]); a second sender builds its own.
type moment struct {
	sender SenderName
	on     machine.Beat
	// event is the occurrence the beat carries: a wakeEv or a tickEv.
	event any
	now   uint64

	// about is the member a targeted reaction answers (rpg-project#923): the
	// mover who bumped ([beatBarred]) or was hailed ([beatApproached]). A line
	// picked on it is spoken TO them ([answeredBy.to]). Empty for time, turn
	// and every other moment: nobody.
	about MemberID

	// notices is what a sender hands his machine to read; nil for the world,
	// whose facts the encounter reads itself.
	notices map[string]int //nolint:unused // the second sender (S3b) hands his machine what it reads
}

// worldMoment is the world's construction of a moment.
func worldMoment(on machine.Beat, event any, now uint64, about MemberID) moment {
	return moment{sender: SenderWorld, on: on, event: event, now: now, about: about}
}

// landed is what his machine did with a moment: the steps it committed and,
// when it was let to pick, the row he picked. Nothing in it has been carried
// out.
type landed struct {
	instance string
	pick     *behavior.PickOutput // nil: nothing picked (observe, or no step picked)
	steps    []behavior.InstanceStep
	outcomes []behavior.InstanceOutcome

	// decided is the whole selection, kept for [behaviorRuntime.workFor], which
	// names the completion a picked row owes. Nil when picks was false.
	decided *behavior.DecideOutput
}

// landMoment steps his machine on the moment and, when picks is true, lets the
// firing step pick. It executes nothing: the caller carries the pick out by
// its own rules (the world's is [IntentForAnswer], its acts, its clock).
//
// Observe-only (picks false) refuses a firing pick with
// [behavior.ErrSelectionRequired] before committing anything; facts, temper
// and die are not read then. With picks, a missing die is [ErrNoRoller].
//
// Errors: the machine refused the beat, a reader failed, or a landed state's
// outcome failed.
func (e *Encounter) landMoment(m *memberRecord, mo moment, facts Facts, temper behavior.Temper, die behavior.Die, picks bool) (landed, error) {
	env := e.envFor(m.ID)
	env.event = mo.event
	if !picks {
		observed, err := m.behaviors.composer.Observe(&behavior.ObserveInput{On: mo.on, Event: mo.event, Env: env, Now: mo.now, Trace: true})
		if err != nil {
			return landed{}, err
		}
		if env.err != nil {
			return landed{}, env.err
		}
		if err := e.behaviorStepped(m, observed.Steps, mo.about, mo.now); err != nil {
			return landed{}, err
		}
		return landed{steps: observed.Steps, outcomes: observed.Outcomes}, nil
	}
	tracing := len(m.behaviors.input.Instances) > 0
	chosen, err := m.behaviors.composer.Decide(context.Background(), &behavior.DecideInput{
		On: mo.on, Event: mo.event, Env: env, Now: mo.now,
		Facts: facts, Temper: temper, Die: die, Trace: tracing,
	})
	if err != nil {
		if errors.Is(err, behavior.ErrNoDie) {
			return landed{}, fmt.Errorf("behavior choice: %w", ErrNoRoller)
		}
		return landed{}, err
	}
	if env.err != nil {
		return landed{}, env.err
	}
	if err := e.behaviorStepped(m, chosen.Steps, mo.about, mo.now); err != nil {
		return landed{}, err
	}
	return landed{instance: chosen.Instance, pick: chosen.Pick, steps: chosen.Steps, outcomes: chosen.Outcomes, decided: chosen}, nil
}
