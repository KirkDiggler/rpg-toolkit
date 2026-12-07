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

// moment is one thing landed on a creature's machine: the beat, what it
// carries, when, and whom it is about. It is the world's construction today
// ([worldMoment]); a second sender builds its own.
type moment struct {
	sender SenderName
	on     machine.Beat
	// event is the occurrence the beat carries: a wakeEv or a tickEv.
	event any
	now   uint64

	// about is the member the moment is about: the mover who bumped
	// ([beatBarred]) or was hailed ([beatApproached]), who a `seen` sighting
	// saw, or a sender's [LandInput.About]. A line picked on it is spoken TO
	// them ([answeredBy.to]), and a row's `noted` and a guard's `noted:` read
	// what he has noted about them. Empty for time, turn and every other moment:
	// nobody.
	about MemberID

	// picks is the first of the two questions the door asks: MAY THIS MOMENT
	// PICK AT ALL. It is the moment's own rule, declared by whoever owns the
	// beat ([BeatWord.Picks]): a step on a moment that may not pick is
	// refused when the site is checked. The second question, whether the
	// caller wants the answer back, is [landWith.answer].
	picks bool

	// stepStands is the moment's meaning of "no row": see [BeatWord.StepStands].
	stepStands bool

	// notices is what a sender hands his machine to read, kept for the
	// answered record; nil for the world, whose facts the encounter reads
	// itself.
	notices map[string]int
}

// worldMoment is the world's construction of a moment.
func worldMoment(on machine.Beat, event any, now uint64, about MemberID) moment {
	word, _ := BeatWordOf(string(on))
	return moment{sender: SenderWorld, on: on, event: event, now: now, about: about, picks: word.Picks, stepStands: word.StepStands}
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

// landWith is what a landing is given beside the moment: the creature's
// facts, mood and the sender's die, the sender's two answers about a candidate
// row, and the second question: DOES THE CALLER WANT THE ANSWER BACK. A
// caller that does not (an observed beat, a completion) lands the moment for
// the step alone, and a step that would pick is refused.
type landWith struct {
	facts  Facts
	temper behavior.Temper
	die    behavior.Die
	// judge is the sender's "is this row open now, and what kind is it for
	// mood"; nil judges every row open and loads it at 100.
	judge  behavior.RowJudge
	answer bool
	// instance, when set, steps only that instance of his machine (a
	// completion lands on the one instance that owed it); empty steps every
	// instance he has, as every other landing does.
	instance string
}

// landMoment steps his machine on the moment and, when the moment may pick
// and the caller wants the answer, lets the firing step pick. It executes
// nothing: the caller carries the pick out by its own rules (the world's is
// [IntentForAnswer], its acts, its clock; a sender's is its own).
//
// Without an answer wanted it observes: a firing pick is refused with
// [behavior.ErrSelectionRequired] before anything commits, and facts, temper
// and die are not read. With one, a missing die is [ErrNoRoller].
//
// Errors: the machine refused the beat, a reader failed, or a landed state's
// outcome failed.
func (e *Encounter) landMoment(m *memberRecord, mo moment, with *landWith) (landed, error) {
	env := e.envFor(m.ID)
	env.event = mo.event
	if !mo.picks || !with.answer {
		observed, err := m.behaviors.composer.Observe(&behavior.ObserveInput{Instance: with.instance, On: mo.on, Event: mo.event, Env: env, Now: mo.now, Trace: true})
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
	// WHAT HE HAS NOTED ABOUT THE ONE THE MOMENT NAMES, from the same holdings a
	// guard's `noted:` reads ([Encounter.recognizes]); nobody named, nothing
	// handed, and a row's `noted` then holds nothing (rpg-project#1591).
	facts := with.facts
	if mo.about != "" {
		facts.NotedAbout = e.notedAbout(m.ID, mo.about)
	}
	chosen, err := m.behaviors.composer.Decide(context.Background(), &behavior.DecideInput{
		On: mo.on, Event: mo.event, Env: env, Now: mo.now,
		Facts: facts, Temper: with.temper, Die: with.die, Trace: tracing,
		Judge: with.judge, CommitWithoutRow: mo.stepStands,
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
