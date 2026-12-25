// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"context"
	"errors"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resolution"
)

// This file holds the four story record functions — attack, step, cast and
// check — and the landings built around them. Each record function is the
// same for an output that paused and one that finished: what settled is told
// in the output it settled in (one pause envelope), so a paused output records
// what settled before its pause and a resumed one records what settled after.

// settled reports whether an output carries a unit to tell. A paused output
// whose pause came before anything settled carries none — nil, or a sequence
// that has swung nothing yet.
func settled(out *resolution.Output) bool {
	switch o := out.Outcome.(type) {
	case nil:
		return false
	case resolution.SequenceOutcome:
		return len(o.Steps) > 0 || out.Posed == nil
	default:
		return true
	}
}

// tellConcentration is a landing's record step where concentration can exist
// with no unit to ride behind: a cast paused on a save, which tells its cast
// only when it ends, and a turn boundary. It tells the checks and breaks
// through the encounter's own verb, with actor as the member whose rule
// caused them, and tells nothing when there is nothing to tell.
func tellConcentration(actor string) func(*encounter.Encounter, concentration) error {
	return func(enc *encounter.Encounter, told concentration) error {
		if told.empty() {
			return nil
		}
		_, err := enc.TellConcentration(&encounter.TellConcentrationInput{
			Actor:  encounter.MemberID(actor),
			Checks: told.Checks,
			Breaks: told.Breaks,
		})
		return err
	}
}

// attackLanded is what an attack landing recorded, for a verb that reports
// it: the hit's record, and the roll-window beat a post-roll window told.
type attackLanded struct {
	hit    *encounter.TrainLanded
	window *encounter.RollWindowOutput
}

// attackLanding is the one landing of an attack story's output, paused or
// finished: Record is [Manager.recordAttack] over what settled, and when
// nothing did it is [refusesConcentration] (concentration can exist only behind
// a hit, so a strike paused before its roll refuses any it is handed); Window
// poses the pause when there is one. live is the
// encounter a seam was called from, nil for a verb. got, when non-nil, is
// filled with what was recorded.
func (m *Manager) attackLanding(
	scope *writeScope, live *encounter.Encounter, story windowStory, out *resolution.Output, got *attackLanded,
) *landing {
	if got == nil {
		got = &attackLanded{}
	}
	l := &landing{Live: live}
	if !settled(out) {
		// A strike paused before its roll settled nothing, so concentration
		// handed to it has no beat to follow: refused, never told or dropped.
		l.Record = refusesConcentration("a strike paused before its roll")
	}
	if settled(out) {
		outcome := out.Outcome
		l.Record = func(enc *encounter.Encounter, told concentration) error {
			hit, err := m.recordAttack(enc, story, outcome, told)
			if err != nil && !errors.Is(err, errNoUnit) {
				return err
			}
			got.hit = hit
			return nil
		}
	}
	if out.Posed != nil {
		pause := *out.Posed
		l.Window = func(enc *encounter.Encounter) error {
			beat, err := openWindow(enc, scope, pause, story)
			if err != nil && !errors.Is(err, errNoWindow) {
				return err
			}
			got.window = beat
			return nil
		}
	}
	return l
}

// recordAttack is the attack story's record function: it builds every unit
// the output settled and tells them as ONE train.
//
// A lone strike is its hit, unless it is the [resolution.StrikeOutcome]
// Continued half of a post-hit pause whose hit was told when it paused, then
// its retaliation. A sequence is every settled step the same way, each with
// its own concentration. One call, because a landing writes every sheet before
// it records: asking who is standing between two swings would answer from the
// end state of the whole output and tell the fall ahead of the blow that
// caused it (rpg-toolkit#2002). It returns the lone hit's record for a verb
// that reports one.
// errNoUnit is recordAttack's news that no single unit came out of the
// landing — either nothing landed, or a landing of many units with none
// singled out for the caller's beat (#2220: an error may carry the news,
// not the blame).
var errNoUnit = errors.New("no single unit came out of this landing")

func (m *Manager) recordAttack(
	enc *encounter.Encounter, story windowStory, outcome resolution.Outcome, told concentration,
) (*encounter.TrainLanded, error) {
	var units []encounter.TrainUnit
	lone := false
	switch o := outcome.(type) {
	case resolution.StrikeOutcome:
		if o.Continued {
			retaliation, err := retaliationUnit(o.Retaliation, told)
			if err != nil && !errors.Is(err, errNoRetaliation) {
				return nil, err
			}
			if retaliation != nil {
				units = append(units, *retaliation)
			}
			break
		}
		lone = true
		units = append(units, encounter.TrainUnit{Outcome: recordStrike(story.Attacker, story.Target, o,
			attackRefFor(story.Definition), story.PresentationID, told.Checks, told.Breaks)})
		retaliation, err := retaliationUnit(o.Retaliation, concentration{})
		if err != nil && !errors.Is(err, errNoRetaliation) {
			return nil, err
		}
		if retaliation != nil {
			units = append(units, *retaliation)
		}
	case resolution.SequenceOutcome:
		var err error
		if units, err = sequenceUnits(story, o); err != nil {
			return nil, err
		}
	default:
		return nil, fmt.Errorf("%w: attack produced %T", ErrInvalidWorld, outcome)
	}

	if len(units) == 0 {
		if !told.empty() {
			// Concentration is told behind a unit's beat; with no unit it
			// could be recorded nowhere, and dropping it would lose a save.
			return nil, fmt.Errorf("strike: %w: concentration with no beat to follow", ErrInvalidWorld)
		}
		return nil, errNoUnit
	}
	out, err := enc.RecordTrain(&encounter.RecordTrainInput{Units: units})
	if err != nil {
		return nil, translate(err)
	}
	if lone {
		return &out.Units[0], nil
	}
	return nil, errNoUnit
}

// sequenceUnits is a sequence's settled steps as train units, in story order.
//
// Because a beat is a roll: every field the story keeps about an attack is
// singular, so the goblin boss's Multiattack is two Struck/Missed beats, each
// naming the COMPONENT that swung — looked up by the step's own action ref in
// the attacker's list, never by position, because a resumed sequence reports
// from the swing it paused on — and the SEQUENCE it swung inside, by the
// story's own definition (rpg-toolkit#2002, T4).
//
// Each step carries its OWN concentration (Kirk's ruling, 2026-09-20), and the
// output-level lists are empty for a sequence, so reading both places cannot
// record one save twice. A Continued step's hit was told at its pause; it
// contributes only its retaliation.
func sequenceUnits(story windowStory, sequence resolution.SequenceOutcome) ([]encounter.TrainUnit, error) {
	if len(sequence.Steps) == 0 {
		// A finished sequence that swung nothing is a machine defect, and a
		// silent return would look exactly like a turn where nothing was in
		// reach.
		return nil, fmt.Errorf("strike: %w: %s swung nothing", ErrInvalidWorld, sequence.Action.String())
	}
	if story.Definition.Ref != sequence.Action {
		// The marker names the story's definition; a story for another
		// action would label every swing with the wrong sequence.
		return nil, fmt.Errorf("strike: %w: story is for %s, the sequence is %s",
			ErrBadAttack, story.Definition.Ref.String(), sequence.Action.String())
	}
	identity := &encounter.SequenceIdentity{Ref: sequence.Action.String(), Name: story.Definition.Name}
	units := make([]encounter.TrainUnit, 0, 2*len(sequence.Steps))
	for _, step := range sequence.Steps {
		told := toldConcentration(step.ConcentrationChecks, step.ConcentrationBreaks)
		if step.Strike.Continued {
			retaliation, err := continuedUnit(step.Strike.Retaliation, told)
			if err != nil {
				return nil, err
			}
			if retaliation != nil {
				units = append(units, *retaliation)
			}
			continue
		}
		component, found := definitionFor(story.Components, step.Action)
		if !found {
			// Unreachable through resolution, which resolved these refs
			// against this very list. Named anyway: a beat labelled with the
			// wrong weapon is worse than a turn that failed.
			return nil, fmt.Errorf("strike: %w: %s swung %s, which the attacker does not carry",
				ErrBadAttack, sequence.Action.String(), step.Action.String())
		}
		swing := recordStrike(story.Attacker, story.Target, step.Strike,
			attackRefFor(component), "", told.Checks, told.Breaks)
		swing.Sequence = identity
		units = append(units, encounter.TrainUnit{Outcome: swing})
		retaliation, err := retaliationUnit(step.Strike.Retaliation, concentration{})
		if err != nil && !errors.Is(err, errNoRetaliation) {
			return nil, err
		}
		if retaliation != nil {
			units = append(units, *retaliation)
		}
	}
	return units, nil
}

// stepLanding is the one landing of a step story's output, paused or
// finished, and the windows it opens.
//
// Record is [stepRecord] over the reactions that settled. Window poses every
// pause the output leaves: the one a swing stopped on, and each player the
// step asks whether to swing (ruling E8 — the ask stops the step, all asks
// stand at once). THE STEP ITSELF IS NEVER LANDED HERE: the encounter's pause
// holds it and takes it once, after the last asked player answered.
func (m *Manager) stepLanding(
	scope *writeScope, live *encounter.Encounter, story windowStory, out *resolution.Output,
) (*landing, []encounter.PausedWindow, error) {
	l := &landing{Live: live}
	var asked []resolution.Pause
	switch moved := out.Outcome.(type) {
	case nil:
		l.Record = refusesConcentration("a movement with no outcome")
	case resolution.MovementOutcome:
		record, err := stepRecord(moved)
		if err != nil {
			return nil, nil, err
		}
		l.Record = record
		asked = moved.Asked
	default:
		// Refused at the record step: after the sheets are written, so the
		// report names what landed.
		l.Record = func(*encounter.Encounter, concentration) error {
			return fmt.Errorf("%w: movement produced %T", ErrInvalidWorld, out.Outcome)
		}
	}

	var pauses []resolution.Pause
	if out.Posed != nil {
		pauses = append(pauses, *out.Posed)
	}
	pauses = append(pauses, asked...)
	windows := make([]encounter.PausedWindow, 0, len(pauses))
	for _, pause := range pauses {
		windows = append(windows, encounter.PausedWindow{
			Audience: encounter.MemberID(pause.Ask.Audience),
			Reaction: encounter.ReactionIdentity{Ref: pause.Ask.Offer.Ref.String(), Name: pause.Ask.Offer.Name},
		})
	}
	if len(pauses) > 0 {
		l.Window = func(*encounter.Encounter) error {
			for _, pause := range pauses {
				if err := poseWindow(scope, pause, story); err != nil {
					return err
				}
			}
			return nil
		}
	}
	return l, windows, nil
}

// stepRecord is the step story's record function: one strike beat per
// reaction the step provoked, named AS the reaction it was, then its
// retaliation; a Continued reaction's hit was told at its pause, so it
// records only its retaliation. Every reaction of the step is ONE train: the
// step is one landing, and a mover felled by the second reaction is told
// after both.
//
// EVERY UNIT IS BUILT BEFORE ANYTHING IS WRITTEN. The only ways building one
// can fail are a reaction with no display name and a retaliation whose save
// cannot be told, and those refusals cost nothing durable when they come
// first.
func stepRecord(moved resolution.MovementOutcome) (func(*encounter.Encounter, concentration) error, error) {
	var units []encounter.TrainUnit
	for _, reaction := range moved.Reactions {
		own := toldConcentration(reaction.ConcentrationChecks, reaction.ConcentrationBreaks)
		if reaction.Struck.Continued {
			retaliation, err := continuedUnit(reaction.Struck.Retaliation, own)
			if err != nil {
				return nil, err
			}
			if retaliation != nil {
				units = append(units, *retaliation)
			}
			continue
		}
		if reaction.ConditionName == "" {
			// The composition refuses a reaction identity with no name, and
			// inventing one from the ref would ship whatever the id spells.
			return nil, fmt.Errorf("move: reactor %q reacted with %q: %w: no display name",
				reaction.ReactorID, reaction.ConditionRef, ErrInvalidWorld)
		}
		// NO PRESENTATION TOKEN: a reaction is a roll the server took inside
		// somebody else's step, so no client simulated its die.
		beat := recordStrike(
			reaction.ReactorID, reaction.Against, reaction.Struck,
			AttackRef{Ref: reaction.AttackRef.String(), Name: reaction.AttackName, DamageType: DamageType(reaction.DamageType)}, "",
			own.Checks, own.Breaks,
		)
		// What the beat was taken AS — the only thing that explains why a
		// fighter dealt damage on a skeleton's turn.
		beat.Reaction = &encounter.ReactionIdentity{Ref: reaction.ConditionRef, Name: reaction.ConditionName}
		units = append(units, encounter.TrainUnit{Outcome: beat})
		retaliation, err := retaliationUnit(reaction.Struck.Retaliation, concentration{})
		if err != nil && !errors.Is(err, errNoRetaliation) {
			return nil, err
		}
		if retaliation != nil {
			units = append(units, *retaliation)
		}
	}
	return func(enc *encounter.Encounter, _ concentration) error {
		return recordTrain(enc, units)
	}, nil
}

// recordTrain tells units as one train, and nothing when there are none.
func recordTrain(enc *encounter.Encounter, units []encounter.TrainUnit) error {
	if len(units) == 0 {
		return nil
	}
	_, err := enc.RecordTrain(&encounter.RecordTrainInput{Units: units})
	return translate(err)
}

// continuedUnit is a continued strike's half of the train: its retaliation, as
// a unit carrying the concentration its damage tested. The hit was told at the
// pause, so the retaliation is the only beat concentration can ride behind;
// without one the checks and breaks would be dropped, so it refuses.
func continuedUnit(r *resolution.RetaliationOutcome, told concentration) (*encounter.TrainUnit, error) {
	unit, err := retaliationUnit(r, told)
	if err != nil && !errors.Is(err, errNoRetaliation) {
		return nil, err
	}
	if unit == nil && !told.empty() {
		return nil, fmt.Errorf("strike: %w: concentration with no beat to follow", ErrInvalidWorld)
	}
	return unit, nil
}

// errNoRetaliation is retaliationUnit's news that nothing struck back: the
// strike carried no taken reaction, so there is no unit to record (#2220:
// an error may carry the news, not the blame).
var errNoRetaliation = errors.New("nothing struck back")

// retaliationUnit is the save and effects a taken post-hit reaction imposed,
// as an activation unit carrying the concentration its damage tested. Nil
// builds nothing.
func retaliationUnit(r *resolution.RetaliationOutcome, told concentration) (*encounter.TrainUnit, error) {
	if r == nil {
		return nil, errNoRetaliation
	}
	ref := SpellRef{Ref: r.Offer.Ref.String(), Name: r.Offer.Name}
	save, err := castSave(resolution.CastTargetOutcome{TargetID: r.TargetID, Save: &r.Result}, r.Offer.Ref)
	if err != nil {
		return nil, err
	}
	results := make([]encounter.ActivationResult, 0, len(r.Result.Imposed))
	for _, applied := range r.Result.Imposed {
		if applied.Kind == resolution.ImposedConditionRemoved {
			// Told after the landing's record step ([removalsCarriedBy]).
			continue
		}
		result, e := imposedResult(applied, ref)
		if e != nil {
			return nil, e
		}
		results = append(results, result)
	}
	return &encounter.TrainUnit{Activation: &encounter.RecordActivationInput{
		Actor: encounter.MemberID(r.Offer.ReactorID), Target: encounter.MemberID(r.TargetID),
		Ability: encounter.ActivationIdentity{Ref: ref.Ref, Name: ref.Name}, Save: save, Results: results,
		ConcentrationChecks: told.Checks, ConcentrationBreaks: told.Breaks,
	}}, nil
}

// openWindow poses a pause through [poseWindow] and tells the roll-window
// beat that asks, where the story has one: a player's own attack paused on
// its d20, a status's offer on a roll ([resolution.PauseStatusOffer] with
// Ask.Roll set), and a cast's save offered a die with no choices. Every other
// window is told by the composition's own beats.
// errNoWindow is openWindow's news that this story kind poses no roll
// window — the caller resumes without a beat (#2220: an error may carry the
// news, not the blame).
var errNoWindow = errors.New("no roll window for this story")

func openWindow(
	enc *encounter.Encounter, scope *writeScope, pause resolution.Pause, story windowStory,
) (*encounter.RollWindowOutput, error) {
	if err := poseWindow(scope, pause, story); err != nil {
		return nil, err
	}
	ask := pause.Ask
	offer := encounter.ReactionIdentity{Ref: ask.Offer.Ref.String(), Name: ask.Offer.Name}
	switch {
	case story.Kind == storyAttack && pause.Kind == resolution.PausePostRoll:
		// The presentation id the declaring client has been correlating its
		// throw against since before the dice fell.
		return enc.RecordRollWindow(&encounter.RollWindowInput{
			PresentationID: story.PresentationID,
			Audience:       encounter.MemberID(ask.Audience),
			Offer:          offer,
			Roll:           ask.Roll,
			Total:          ask.Total,
		})
	case pause.Kind == resolution.PauseStatusOffer && ask.Roll != 0:
		// A STATUS'S OFFER ON A ROLL (Guidance, Resistance, Bardic
		// Inspiration on `rolled`) is a roll window, asked of whoever the
		// status names. The presentation id is the attacker's own throw, so
		// it rides only when the attacker is the one asked.
		in := &encounter.RollWindowInput{
			Audience: encounter.MemberID(ask.Audience),
			Offer:    offer,
			Roll:     ask.Roll,
			Total:    ask.Total,
		}
		if story.Kind == storyAttack && ask.Audience == story.Attacker {
			in.PresentationID = story.PresentationID
		}
		return enc.RecordRollWindow(in)
	case story.Kind == storyCast && len(ask.Offer.Choices) == 0 && pause.Kind != resolution.PauseStatusOffer:
		// A status's offer is the case above or none: one posed before the
		// cast's roll (Warding Flare against a spell attack) has no roll to
		// show, and opens no window, as the strike's pre-roll offer does.
		return enc.RecordRollWindow(&encounter.RollWindowInput{
			Audience: encounter.MemberID(ask.Audience),
			Offer:    offer,
			Roll:     ask.Roll,
			Total:    ask.Total,
		})
	default:
		// errNoWindow: this story kind opens no roll window — the resume
		// proceeds without one (#2220: an error may carry the news).
		return nil, errNoWindow
	}
}

// answerCheck is the check story's resume and landing: the check is finished
// through [resolution.ResumeCheck] over the checker's CURRENT sheet, and the
// verb it was for lands its own beat — Unlock for a door, the social verb for
// a target — exactly as the unpaused verb does. Nothing is re-rolled and the
// action, spent before the question, is not charged again.
func (m *Manager) answerCheck(
	ctx context.Context, scope *writeScope, w pendingWindow, answer resolution.Answer, end encounter.RollWindowEnd,
) (*ReactOutput, error) {
	if err := m.landCheck(ctx, scope, w, answer, end, askRest); err != nil {
		return nil, err
	}
	report, delivery, err := m.commit(ctx, scope)
	if err != nil {
		return nil, err
	}
	return &ReactOutput{Saved: report, Delivery: delivery}, nil
}

// restOfOffers says what a check's resume does when the answer leaves another
// offered die standing (rpg-project#989).
type restOfOffers int

const (
	// askRest poses the next offer as a window of its own: the answer path.
	askRest restOfOffers = iota
	// declineRest declines every offer that remains, so the roll lands as it
	// was rolled: a roll that was kept.
	declineRest
)

// landCheck is a check's resume and landing, short of the commit: the check
// is finished through [resolution.ResumeCheck] over the checker's CURRENT
// sheet, the verb it was for lands its beat, and the roll window the
// encounter kept for it is closed as end says (rpg-project#989). The answer
// path commits after it; so does the commit's own pass over a roll that lost
// reach or sight ([Manager.settleKeptCheck]).
//
// A window posed with a record lands in the scene the record kept, so the
// reach and sight the roll was made in are not asked again; the verdict is
// landed BEFORE its window is closed, as the encounter requires.
//
// WHEN ANOTHER OFFERED DIE STANDS the check asks again instead of landing:
// with askRest the next question is posed as a window of its own and nothing
// lands; with declineRest every remaining offer is declined at once and the
// plain verdict lands.
func (m *Manager) landCheck(
	ctx context.Context, scope *writeScope, w pendingWindow, answer resolution.Answer,
	end encounter.RollWindowEnd, rest restOfOffers,
) error {
	var out *resolution.CheckOutput
	for {
		data, err := m.sheetsFor(nil).load(ctx, "member", w.Audience)
		if err != nil {
			return err
		}
		others, err := m.checkOthers(ctx, scope, w.Audience)
		if err != nil {
			return err
		}
		game, err := scope.game()
		if err != nil {
			return err
		}
		out, err = resolution.ResumeCheck(ctx, &resolution.CheckResumeInput{
			Game:      game,
			Pause:     w.Pause,
			Answer:    answer,
			Character: data,
			Others:    others,
			Roller:    &diceSeam{roller: m.dice},
			Chooser:   m.statusChooser(scope),
			Places:    placesOf(scope.data),
		})
		if err != nil {
			return translateResolution(err)
		}
		// EVERY SHEET THE ANSWER CHANGED IS STORED, between two questions as
		// at the verdict: a die the answer spent must be gone from the sheet
		// the next answer loads, and the cast that kept it up must be told.
		takes, err := checkActs(whenGivenCarried{}, out.Acts)
		if err != nil {
			return err
		}
		if err := m.saveCheckDirty(ctx, scope, out); err != nil {
			return err
		}
		// WHAT THE ANSWER TOOK is told at once: the check's own beat, or the
		// next question's window, is what it caused, and comes after.
		if err := recordTakes(scope.enc, takes); err != nil {
			return err
		}
		if out.Posed == nil {
			break
		}
		if rest == askRest {
			return m.askNextOffer(ctx, scope, w, out.Posed, end)
		}
		w.Pause, answer = *out.Posed, resolution.Decline()
	}
	// THE RESUMED HALF APPENDS THE SAME BEATS the unposed path does, so it
	// fails closed the same way on a check that lost its arithmetic.
	if err := requireCalculation("react", w.Audience, rollCalculationFor(out.Calculation)); err != nil {
		return err
	}
	if w.Story.Door != "" {
		if _, err := scope.enc.Unlock(&encounter.UnlockInput{
			Door:        w.Story.Door,
			Beaten:      out.Result.Success,
			Actor:       encounter.MemberID(w.Audience),
			Total:       out.Result.Total,
			Applied:     out.Applied,
			Calculation: rollCalculationFor(out.Calculation),
			RollWindow:  w.Story.RollWindow,
		}); err != nil {
			return translate(err)
		}
	} else if err := m.landResumedSocial(ctx, scope, w.Story, w.Audience, out); err != nil {
		return err
	}
	return closeRollWindow(scope, w.Story, end, "")
}

// askNextOffer poses the next question of a check whose answer left another
// offered die standing, in the same commit: a window of its own, with a roll
// window record of its own that CONTINUES the first, so it carries the first
// record's scene and reads none again (rpg-project#989). The continuing
// record is written BEFORE the first is closed, because the close deletes the
// first record. Nothing is landed: the verdict lands with the last question.
func (m *Manager) askNextOffer(
	ctx context.Context, scope *writeScope, w pendingWindow, next *resolution.Pause, end encounter.RollWindowEnd,
) error {
	ask := next.Ask
	if ask.Audience != w.Audience {
		return fmt.Errorf("%w: the check asked %q on %q's roll", ErrInvalidWorld, ask.Audience, w.Audience)
	}
	if ask.Offer.Ref.ID == "" || ask.Offer.Name == "" {
		return fmt.Errorf("%w: the machine asked about an unnamed offer", ErrInvalidWorld)
	}
	if err := requirePosedCalculation("react", w.Audience, ask.Calculation); err != nil {
		return err
	}
	story := w.Story
	if story.RollWindow != 0 {
		rollFor := &encounter.RollFor{Door: encounter.DoorID(story.Door)}
		if story.Door == "" {
			rollFor = &encounter.RollFor{
				Target: encounter.MemberID(story.Target), Prop: encounter.PropID(story.Prop),
				OptionID: story.Option, Revision: story.Revision, Range: InteractionReach,
			}
		}
		has, err := m.scopeHasKeys(ctx, scope, ask.Audience)
		if err != nil {
			return err
		}
		opened, err := scope.enc.RecordRollWindow(&encounter.RollWindowInput{
			Has:         has,
			Audience:    encounter.MemberID(ask.Audience),
			Offer:       encounter.ReactionIdentity{Ref: ask.Offer.Ref.String(), Name: ask.Offer.Name},
			Roll:        ask.Roll,
			Total:       ask.Total,
			Calculation: rollCalculationFor(ask.Calculation),
			For:         rollFor,
			Continues:   story.RollWindow,
		})
		if err != nil {
			return translate(err)
		}
		if err := closeRollWindow(scope, w.Story, end, ""); err != nil {
			return err
		}
		story.RollWindow = opened.Seq
	}
	return poseWindow(scope, *next, story)
}

// closeRollWindow records a check window's close on the encounter, when the
// encounter kept a record of it: how it ended, and why when it was withdrawn
// (rpg-project#989). A window posed before the record existed has none, and
// the encounter was never told it opened.
func closeRollWindow(scope *writeScope, story windowStory, end encounter.RollWindowEnd, reason string) error {
	if story.RollWindow == 0 {
		return nil
	}
	if _, err := scope.enc.CloseRollWindow(&encounter.RollWindowClosedInput{
		Window: story.RollWindow, End: end, Reason: reason,
	}); err != nil {
		return translate(err)
	}
	return nil
}

// landResumedSocial finishes the line a check-offer window paused, through
// the same composition op the unpaused path uses.
//
// THE STORY SAYS WHICH LINE, AND TO WHAT ([windowStory.Option],
// [windowStory.Target], [windowStory.Prop]). The skill is the RESUMED
// machine's applied route, so the deed the composition lands is decided by
// what was actually rolled (R3). The composition's door asks again whether the
// line is still offered to this speaker, and refuses it as ErrNoOption if not.
//
// NOTHING IS RE-ROLLED. The verdict handed in is the resumed machine's, offer
// included; this only carries it across the seam. The action, if one was
// spent, was spent before the question was asked.
func (m *Manager) landResumedSocial(
	ctx context.Context, scope *writeScope, story windowStory, audience string, out *resolution.CheckOutput,
) error {
	if (story.Verb != VerbSpeak && story.Verb != VerbInteract) || story.Option == "" {
		// Unreachable: thawWindow refuses a target or prop under any other
		// verb, or with no line. Refusing rather than defaulting keeps the day
		// that stops being true from silently landing the wrong line.
		return fmt.Errorf("%w: a paused check names target %q prop %q under verb %q with line %q",
			ErrInvalidSession, story.Target, story.Prop, story.Verb, story.Option)
	}

	if _, err := m.landSpoken(ctx, scope, &speakLanding{
		Actor:    encounter.MemberID(audience),
		Target:   encounter.MemberID(story.Target),
		Prop:     encounter.PropID(story.Prop),
		OptionID: story.Option,
		// THE OFFERED REVISION: the settle is admitted at the revision the
		// line was offered at, and at no other (rpg-project#924).
		Revision: story.Revision,
		Skill:    out.Applied.Ability,
		Beaten:   out.Result.Success,
		DC:       out.Applied.DC,
		Total:    out.Result.Total,
		// The RESUMED calculation, which is the pre-offer one plus whatever
		// the answer added — never the frozen one the window asked with. The
		// caller refused a nil one before reaching either branch.
		Calculation: rollCalculationFor(out.Calculation),
		Verb:        story.Verb,
		RollWindow:  story.RollWindow,
	}); err != nil {
		return translate(err)
	}

	return nil
}

// recordStrike builds the record one swing produces, from the identities a
// caller holds rather than from a compiled definition, including everything
// the swing's concentration consequences ride in on.
//
// It takes identities because a reaction's swing and a resumed swing have no
// compiled offer to read a definition off, and reconstructing one to recover
// two strings would be a second answer to what was swung. [recordFor] is this
// with an AttackInput and a definition in front of it.
//
// # The breaks and checks are PASSED THROUGH, not built here
//
// Resolution hands over [encounter.ConcentrationCheck] and
// [encounter.ConcentrationBreak] already assembled — the rolls, the reasons,
// the stripped addresses and the names they go out under. This seam copies two
// slice headers onto the record and knows nothing about what is in them, which
// is the whole of Kirk's ruling made structural: *"resolution is the place
// that should resolve things. it shouldn't have to leak out."* An earlier draft
// of this file projected those shapes here, and every line of it was this seam
// having an opinion about a rule.
//
// They are supplied on EVERY strike path — a player's swing, a monster's, and
// a resumed one — because they are written here rather than at the three call
// sites. A path that assembled its own record would be a path where a
// defender's concentration silently survives.
func recordStrike(
	attacker, target string, struck resolution.StrikeOutcome, ref AttackRef, presentationID string,
	checks []encounter.ConcentrationCheck, breaks []encounter.ConcentrationBreak,
) *encounter.RecordInput {
	if struck.Warded != nil {
		// NO PresentationID and NO top-level Calculation: both are refused
		// by encounter.Record on every kind but Struck/Missed, because both
		// describe an attack roll that never happened here — the ward
		// stopped this swing before the d20. The warding save's OWN
		// calculation still rides inside WardedDetail.Save, a different
		// field with no such restriction.
		return &encounter.RecordInput{
			Kind:    encounter.OutcomeWarded,
			Actor:   encounter.MemberID(attacker),
			Targets: []encounter.MemberID{encounter.MemberID(target)},
			Attack: &encounter.AttackIdentity{
				Ref: ref.Ref, Name: ref.Name, DamageType: string(ref.DamageType),
			},
			Warded: &encounter.WardedDetail{
				Source: encounter.MemberID(struck.Warded.SourceID),
				Save: encounter.CastSave{
					Saver:       encounter.MemberID(attacker),
					Ability:     string(struck.Warded.Ability),
					Roll:        struck.Warded.Save.Roll,
					Total:       struck.Warded.Save.Total,
					DC:          struck.Warded.Save.DC,
					Calculation: rollCalculationFor(struck.Warded.Save.Calculation),
					Succeeded:   struck.Warded.Save.Success,
				},
			},
			ConcentrationChecks: checks,
			ConcentrationBreaks: breaks,
		}
	}

	values := map[encounter.OutcomeValue]int{
		encounter.ValueRoll:    struck.Roll,
		encounter.ValueTotal:   struck.Total,
		encounter.ValueAgainst: struck.TargetAC,
	}
	kind := encounter.OutcomeMissed
	if struck.Hit {
		kind = encounter.OutcomeStruck
		values[encounter.ValueAmount] = struck.Damage
	}

	recorded := &encounter.RecordInput{
		Kind:     kind,
		Actor:    encounter.MemberID(attacker),
		Targets:  []encounter.MemberID{encounter.MemberID(target)},
		Values:   values,
		Critical: struck.Critical,
		Attack: &encounter.AttackIdentity{
			Ref: ref.Ref, Name: ref.Name, DamageType: string(ref.DamageType),
		},

		PresentationID: presentationID,
		Calculation:    rollCalculationFor(struck.Calculation),
	}
	if struck.Hit {
		recorded.DamageComponents = recordDamageComponents(struck.DamageComponents)
		// The fold's attribution is NOT recorded beside the dice any more. It
		// arrives inside Calculation, on the d20 component's keep record, which
		// is the pool it actually describes — a list beside it could disagree
		// with it, and this seam wrote both (rpg-project#462 R1).
	}

	// Set outside the Hit arm on purpose: whether a miss can end or test a
	// concentration is a rulebook fact, and resolution answers it by handing
	// over empty lists. A guard here would be this seam deciding it.
	recorded.ConcentrationChecks = checks
	recorded.ConcentrationBreaks = breaks
	return recorded
}
