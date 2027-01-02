// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"errors"
	"fmt"
	"slices"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resolution"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// whenGivenCarried names the one giving whose when-given acts the verb
// itself carries out after its record ([carryOutTogether]): its receivers
// and the status's id. The zero value names none.
type whenGivenCarried struct {
	Holders []string
	Status  string
}

// carries says whether c names the giving of status to holder.
func (c whenGivenCarried) carries(holder, status string) bool {
	return c.Status != "" && c.Status == status && slices.Contains(c.Holders, holder)
}

// statusTelling is one activation a held status's acts are told as: the
// reactor's own activated beat, then the save and the results it caused,
// the shape the legacy path told a reaction's retaliation in.
type statusTelling struct {
	// Actor is whose status it is: who took the offer, or who holds the
	// status that dealt the damage.
	Actor string
	// Ref and Name are the status's ref and title.
	Ref, Name string
	// Target is whom it acts on ([resolution.TakenOffer.Target]); empty
	// when it names nobody (Warding Flare).
	Target string
	// Save is the save it asked, folded in by [placeTakes] from the
	// landing's saves; nil when it asked none in this call.
	Save *encounter.CastSave
	// Results are what it did ([resolution.StatusAct.Damage]), in order.
	Results []encounter.ActivationResult
	// ConcentrationChecks and ConcentrationBreaks are what its damage did to
	// a concentrating target ([resolution.StatusAct.ConcentrationChecks]),
	// told behind its results, once.
	ConcentrationChecks []encounter.ConcentrationCheck
	ConcentrationBreaks []encounter.ConcentrationBreak
	// Continues says its activation was told in an earlier call, when the
	// call that took it paused ([resolution.StatusAct.Continues]): its save
	// and results are what the resume decided, and are told as results of
	// that activation, not as a new one ([tellContinued]).
	Continues bool
}

// checkActs reads every act a held status's step asked for in one
// resolution call ([resolution.Output.Acts], [resolution.CheckOutput.Acts]),
// before anything of the call is written, and returns what is told of them,
// in order, for [recordTakes]. Each kind is landed, known to be landed by
// another route, or refused; none is dropped:
//
//   - A TAKEN OFFER ([resolution.TakenOffer]) opens a telling: the reactor's
//     own activation, on whom the yes acts.
//   - DAMAGE A STATUS DEALT ([resolution.StatusAct.Damage]) is a result of
//     the telling of the take it follows, of the same holder and status, in
//     this call. With none, when the take was told in an earlier call that
//     paused ([resolution.StatusAct.Continues]), it continues that take: a
//     telling of the take as it was told, marked Continues ([tellContinued]).
//     With neither, it is told as a telling of its own, tied to the same
//     holder and status, on whom it landed.
//     Either way the concentration it checked or broke rides with it
//     ([resolution.StatusAct.ConcentrationChecks]), told behind its results.
//   - A MOVE ([resolution.StatusAct.Move]) is refused: no verb carries out
//     a move a status directs ([ErrUnlandedAct]).
//   - WHAT A STATUS DOES WHEN GIVEN (fade out, words, fade in, rounds,
//     relocate, a heal) is landed by another route only for the giving the
//     verb names (carried), which carries them out itself after its record
//     ([carryOutTogether]): [Manager.Activate], a thing's status's acts over
//     [resolution.ActivationOutcome.WhenGiven]; a line's or a state's
//     giving, its receivers' acts over
//     [resolution.GiveStatusReceiverOutcome.WhenGiven]. A heal is applied
//     to the sheet by the rules themselves and travels on those same lists.
//     Any other giving's acts (a cast's, whose outcome carries none; a
//     status giving another; an activation that does not carry them out)
//     are refused ([ErrUnlandedAct]).
//
// Errors: [ErrUnlandedAct].
func checkActs(carried whenGivenCarried, acts []resolution.StatusAct) ([]statusTelling, error) {
	var told []statusTelling
	for _, act := range acts {
		switch {
		case act.Taken != nil:
			told = append(told, statusTelling{Actor: act.Taken.By, Ref: act.Taken.Ref, Name: act.Taken.Name,
				Target: act.Taken.Target})
		case act.Damage != nil:
			at := lastTellingOf(told, act.Holder, act.Damage.Ref)
			if at < 0 && act.Continues != nil {
				taken := act.Continues.Taken
				told = append(told, statusTelling{Actor: taken.By, Ref: taken.Ref, Name: taken.Name,
					Target: taken.Target, Continues: true})
				at = len(told) - 1
			}
			if at < 0 {
				told = append(told, statusTelling{Actor: act.Holder, Ref: act.Damage.Ref, Name: act.Damage.Name,
					Target: string(act.Damage.Target)})
				at = len(told) - 1
			}
			told[at].Results = append(told[at].Results, *act.Damage)
			told[at].ConcentrationChecks = append(told[at].ConcentrationChecks, act.ConcentrationChecks...)
			told[at].ConcentrationBreaks = append(told[at].ConcentrationBreaks, act.ConcentrationBreaks...)
		case act.Move != nil:
			return nil, fmt.Errorf("%w: %s's %s moves them (%s from %q), and no verb carries out a move a status directs",
				ErrUnlandedAct, act.Holder, act.Status, act.Move.Policy, act.Move.AnchorID)
		case carried.carries(act.Holder, act.Status):
			// Landed by the verb that gave it: see the doc above.
		default:
			return nil, fmt.Errorf("%w: %s's %s did %q when given, by a giving whose verb does not carry it out",
				ErrUnlandedAct, act.Holder, act.Status, act.Done.Kind)
		}
	}
	return told, nil
}

// lastTellingOf is the index of the last telling of holder's status ref
// in told, or -1: the take a damage act follows.
func lastTellingOf(told []statusTelling, holder, ref string) int {
	for i := len(told) - 1; i >= 0; i-- {
		if told[i].Actor == holder && told[i].Ref == ref {
			return i
		}
	}
	return -1
}

// recordTakes is THE ONE PLACE WHAT A HELD STATUS DID IS TOLD: each telling,
// in order, as the reactor's own activation, the way the legacy path told a
// reaction's retaliation: activated (the reactor, the status by its
// ref and title, on whom it acts), then the save it asked, then what it did.
// Session compiles nothing: who, on whom and what are the rules'. Where in
// the story it lands is the caller's: after the beat it answers, before
// what it caused ([placeTakes]).
//
// Errors: the encounter's refusal of a beat.
func recordTakes(enc *encounter.Encounter, told []statusTelling) error {
	for _, t := range told {
		if t.Continues {
			if err := tellContinued(enc, t); err != nil {
				return err
			}
			continue
		}
		if _, err := enc.RecordActivation(&encounter.RecordActivationInput{
			Actor:               encounter.MemberID(t.Actor),
			Target:              encounter.MemberID(t.Target),
			Ability:             encounter.ActivationIdentity{Ref: t.Ref, Name: t.Name},
			Save:                t.Save,
			Results:             t.Results,
			ConcentrationChecks: t.ConcentrationChecks,
			ConcentrationBreaks: t.ConcentrationBreaks,
		}); err != nil {
			return fmt.Errorf("%s's %s taken: %w", t.Actor, t.Name, translate(err))
		}
	}
	return nil
}

// tellContinued tells a continued telling ([statusTelling.Continues]): the
// save, results and concentration a resume decided for a take told in an
// earlier call, as results of that call's activation, with no activated
// beat of their own ([encounter.Encounter.TellActivationResults]).
//
// Errors: the encounter's refusal of a beat.
func tellContinued(enc *encounter.Encounter, t statusTelling) error {
	if _, err := enc.TellActivationResults(&encounter.TellActivationResultsInput{
		Actor:               encounter.MemberID(t.Actor),
		Ability:             encounter.ActivationIdentity{Ref: t.Ref, Name: t.Name},
		Save:                t.Save,
		Results:             t.Results,
		ConcentrationChecks: t.ConcentrationChecks,
		ConcentrationBreaks: t.ConcentrationBreaks,
	}); err != nil {
		return fmt.Errorf("%s's %s continued: %w", t.Actor, t.Name, translate(err))
	}
	return nil
}

// gatingSaves splits a landing's saves into those that decided whether the
// act after them happened ([resolution.SaveToTell.Gates]: Sanctuary's ward,
// asked before the swing or the spell), told before the verb's record, and
// the rest, told after it, each in order.
func gatingSaves(saved []resolution.SaveToTell) (gating, rest []resolution.SaveToTell) {
	for _, save := range saved {
		if save.Gates {
			gating = append(gating, save)
			continue
		}
		rest = append(rest, save)
	}
	return gating, rest
}

// placeTakes splits a landing's tellings by where each is told: before the
// verb's own record (first), or after it (after), and folds into each the
// save it asked: the first of the landing's saves its status is the source
// of ([resolution.SaveToTell.Source]), which is then told inside the
// telling and not again (the rest are returned, in order).
//
// A telling that acts on someone, asked a save or did something answered a
// beat the record tells: Wrath of the Storm answers the hit, so it reads
// after the hit, then its save, then its damage. Every other telling caused
// what the record tells (Warding Flare, the swing it hindered) and
// precedes it.
//
// The record is one call, so a take that answers its first beat and caused
// its next (a Flare against a spell attack: the cast, then the roll) is told
// before the whole record: the encounter's cast record carries no take.
func placeTakes(told []statusTelling, saved []resolution.SaveToTell) (first, after []statusTelling, rest []resolution.SaveToTell) {
	rest = slices.Clone(saved)
	for _, t := range told {
		if at := slices.IndexFunc(rest, func(save resolution.SaveToTell) bool { return save.Source.Ref == t.Ref }); at >= 0 {
			save := rest[at].Save
			t.Save = &save
			rest = slices.Delete(rest, at, at+1)
		}
		if t.Target != "" || t.Save != nil || len(t.Results) != 0 {
			after = append(after, t)
			continue
		}
		first = append(first, t)
	}
	return first, after, rest
}

// holdTakes keeps a check's tellings on the verb's scope until the verb
// tells them ([writeScope.tellHeldTakes]): its commit does.
func (s *writeScope) holdTakes(told []statusTelling) {
	s.heldTakes = append(s.heldTakes, told...)
}

// holdGiven keeps the statuses a check's roll gave on the verb's scope until
// the verb tells them with its takes ([writeScope.tellHeldTakes]).
func (s *writeScope) holdGiven(given []resolution.ImposedEffect) {
	s.heldGiven = append(s.heldGiven, given...)
}

// tellHeldTakes tells every telling [writeScope.holdTakes] kept, then every
// giving [writeScope.holdGiven] kept, then every step a check refused
// (writeScope.heldRefused), once each, into the verb's encounter
// ([recordTakes], [tellGivings], [tellRefused]).
//
// Errors: [recordTakes]'s, [tellGivings]', the world game's and
// [tellRefused]'s.
func (s *writeScope) tellHeldTakes() error {
	if s.enc == nil {
		return nil
	}
	told, given, refused := s.heldTakes, s.heldGiven, s.heldRefused
	s.heldTakes, s.heldGiven, s.heldRefused = nil, nil, nil
	if len(told) > 0 {
		if err := recordTakes(s.enc, told); err != nil {
			return err
		}
	}
	if err := tellGivings(s.enc, given); err != nil {
		return err
	}
	if len(refused) == 0 {
		return nil
	}
	game, err := s.game()
	if err != nil {
		return err
	}
	return tellRefused(s.enc, game, refused)
}

// tellRefused tells each held status's step its holder's sheet refused in a
// call ([resolution.RefusedStep]: a grant with no turn to bank into, or no
// sheet in the call to hold it) to the holder alone, as words shown to them
// ([encounter.Encounter.Show]): the held copy's name as a player is shown it
// ([resolution.RefusedStep.Name]: the copy's title, or for a copy given with
// none its status's name, as [RulebookStatusNames] names an untitled
// rulebook status), the step in the status package's words, and the sheet's
// refusal in its own, caused by the status. A rider its receiver cannot hold
// is told the same way, with no step ("<Name>: cannot be held: ..."). The call
// went on without the step; telling it is all that is left to do, so a
// refused step is never silent. Why is shown and never read: nothing here
// tells one refusal from another. A holder that is no member of the run (a
// place) has no screen and is told nothing; a run the call closed is told
// nothing more, as its saves are not ([tellSaved]). A step of a status no
// player is told of is told nowhere ([quiet.refusals], asked of game).
//
// Errors: the encounter's refusal of a shown line.
func tellRefused(enc *encounter.Encounter, game *status.Game, refused []resolution.RefusedStep) error {
	refused = quietBy(game).refusals(refused)
	if len(refused) == 0 {
		return nil
	}
	status, err := enc.Status()
	if err != nil {
		return fmt.Errorf("steps refused: %w", translate(err))
	}
	if !status.Open {
		return nil
	}
	for _, r := range refused {
		if r.Name == "" {
			return fmt.Errorf("%w: %s's %s step was refused and names nothing to show for it", ErrInvalidWorld, r.Holder, r.Status)
		}
		_, err := enc.Show(&encounter.ShowInput{
			Member: encounter.MemberID(r.Holder),
			Show:   encounter.ShowWords,
			Words:  r.Words(),
			Cause:  statusSourceRef(r.Status),
		})
		if errors.Is(err, encounter.ErrNotMember) {
			continue
		}
		if err != nil {
			return fmt.Errorf("%s's %s step refused: %w", r.Holder, r.Status, translate(err))
		}
	}
	return nil
}

// tellPassed tells each offer the rules passed over in a call
// ([resolution.Output.Passed]: an offer met where the call could not pause,
// that no chooser answered at once) to its holder alone, as words shown to
// them ([encounter.Encounter.Show]): the offer's name and why it was not
// asked, caused by the offering status. A passed offer is never silent; a
// run the call closed is told nothing more, as its saves are not
// ([tellSaved]).
//
// Errors: the encounter's refusal of a shown line.
func tellPassed(enc *encounter.Encounter, passed []resolution.PassedOffer) error {
	if len(passed) == 0 {
		return nil
	}
	status, err := enc.Status()
	if err != nil {
		return fmt.Errorf("offers passed over: %w", translate(err))
	}
	if !status.Open {
		return nil
	}
	for _, p := range passed {
		if _, err := enc.Show(&encounter.ShowInput{
			Member: encounter.MemberID(p.Holder),
			Show:   encounter.ShowWords,
			Words:  fmt.Sprintf("%s: %s", p.Ask.Offer.Name, p.Why),
			Cause:  p.Ask.Offer.Ref,
		}); err != nil {
			return fmt.Errorf("%s's %s passed over: %w", p.Holder, p.Status, translate(err))
		}
	}
	return nil
}
