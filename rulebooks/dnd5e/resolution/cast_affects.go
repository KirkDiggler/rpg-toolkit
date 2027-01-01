// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"fmt"
	"math"
	"slices"
	"strings"

	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
)

// cast_affects.go is WHO A CAST LANDS ON among the creatures it caught
// (rpg-project#1949): a cast's [combatActions.CastAffects] names the
// creature types it affects and the senses by which a recipient must
// perceive the caster, any one enough. Nothing here is named for one
// spell: Turn Undead's "each undead that can see or hear you" and
// Vicious Mockery's "if the target can hear you" are the same two reads.
//
// # What it reads
//
//   - the recipient's creature type off its sheet: a character is
//     humanoid, a monster says its own ([healable] reads the same words);
//   - sight through [LiveWorld.SeesWithin], the recipient looking at the
//     caster, at any range;
//   - hearing through [LiveWorld.HearsVoiceOf] (one recipient) or
//     [LiveWorld.VoiceHearers] (the set, asked once when several are
//     caught): the encounter's voice read, the caster speaking at her
//     ordinary voice where she stands.
//
// A recipient the cast does not affect is marked so
// ([CastTargetOutcome.Unaffected], its reason on UnaffectedWhy, the truth's)
// and hears nothing of the cast: no targeted event, no save, nothing
// delivered.
//
// # What it refuses
//
// A requirement resolution cannot answer never passes: a creature type the
// sheet does not say, a cast that asks perception with no world lent, a
// sense the world cannot answer for a recipient no other sense reached.
// No world, or such a recipient the caster perceives, refuses the cast
// whole, before anything is paid, in words; such a recipient she does not
// perceive is left unaffected, silently to her.
//
// # The seam: the caster is not told of what she does not perceive
//
// The hearing read names listeners she may not perceive: an undead behind
// a wall that hears her is turned, and she must not be told "3 undead
// affected" with one she cannot see among them. Each outcome says whether
// the caster perceives the recipient ([CastTargetOutcome.Unperceived],
// her own sight of it at any range), as target_holds is asked of the
// truth while a preview asks what the actor saw; [CastOutcome.CasterTold]
// is the outcome as she may read it.

// affecting is one recipient's answer: whether the cast does not affect
// it and why (the truth's reason, never what the caster is told), and
// whether the caster does not perceive it.
type affecting struct {
	unaffected  bool
	why         string
	unperceived bool
}

// statusAffects answers, for each of ids, whether the cast affects it and
// whether the caster perceives it; empty when the cast names no
// [combatActions.CastAffects] (it affects every recipient, as before).
//
// THE CASTER'S SIGHT FAILS CLOSED: a recipient is perceived only when the
// world answers, and answers yes, that she sees it ([LiveWorld.SeesWithin]
// with her as the observer). An answer the world cannot give is a creature
// she does not perceive.
//
// THE TYPE IS READ ONLY WHEN THE CAST NAMES TYPES. A cast that asks only
// how the recipient perceives its caster (Vicious Mockery's "if the target
// can hear you") asks nothing of a creature type, so a custom monster whose
// sheet names none is asked nothing about it.
//
// A REQUIREMENT THE WORLD CANNOT ANSWER never passes. For a recipient the
// caster perceives it refuses her cast, naming it. For one she does not
// perceive it does not refuse: a refusal would itself tell her something
// unseen is there. That recipient is unaffected in the truth, its reason
// on UnaffectedWhy, and she is told nothing of it ([CastOutcome.CasterTold]).
//
// Errors: [ErrBadWorld] with no world lent (whom the caster perceives, and
// whom perceives her, cannot be answered); [ErrBadAction] for a recipient
// with no sheet, or, for a recipient she perceives, a creature type the
// cast asks and the sheet does not say, or a sense the world cannot answer.
func (m *castMachine) statusAffects(ctx context.Context, cast *Participants, ids []string) (map[string]affecting, error) {
	affects := m.profile.Affects
	if affects == nil || len(ids) == 0 {
		return map[string]affecting{}, nil
	}
	spell := m.spellWords()
	live := liveOf(ctx)
	if live == nil {
		return nil, fmt.Errorf("%w: %s asks who perceives whom, which needs the world", ErrBadWorld, spell)
	}
	caster := encounter.MemberID(m.casterID)
	hears := m.hearing(live, caster, ids)
	out := make(map[string]affecting, len(ids))
	for _, id := range ids {
		sees, known := live.SeesWithin(caster, encounter.MemberID(id), math.MaxInt)
		a := affecting{unperceived: !sees || !known}
		if len(affects.CreatureTypes) > 0 {
			kind, err := creatureTypeOf(cast, id)
			if err != nil {
				return nil, err
			}
			if kind == "" {
				if a.unperceived {
					a.unaffected, a.why = true, "its creature type is not known"
					out[id] = a
					continue
				}
				return nil, fmt.Errorf("%w: %s affects only %s, and the creature type of %s is not known",
					ErrBadAction, spell, strings.Join(affects.CreatureTypes, " or "), cast.nameOf(id))
			}
			if !slices.Contains(affects.CreatureTypes, kind) {
				a.unaffected, a.why = true, "not "+strings.Join(affects.CreatureTypes, " or ")
				out[id] = a
				continue
			}
		}
		perceives, err := perceivesCaster(live, affects.PerceivesCaster, caster, encounter.MemberID(id), hears)
		if err != nil {
			if a.unperceived {
				a.unaffected, a.why = true, "whether it perceives the caster is not known: "+err.Error()
				out[id] = a
				continue
			}
			return nil, fmt.Errorf("%w: %s asks whether %s perceives its caster: %w",
				ErrBadAction, spell, cast.nameOf(id), err)
		}
		if !perceives {
			a.unaffected, a.why = true, "does not "+senseWords(affects.PerceivesCaster)+" the caster"
		}
		out[id] = a
	}
	return out, nil
}

// spellWords is the cast as a player reads it: the spell's name, or its
// ref when it has none.
func (m *castMachine) spellWords() string {
	if m.spellName != "" {
		return m.spellName
	}
	return m.spell.String()
}

// voice is how a recipient's hearing of the caster is asked: one at a
// time ([LiveWorld.HearsVoiceOf]), or from the set asked once
// ([LiveWorld.VoiceHearers]) when several recipients are caught.
type voice func(listener encounter.MemberID) (hears, known bool)

// hearing is the voice read the cast asks, or nil when it asks no
// hearing. Several recipients ask the set once.
func (m *castMachine) hearing(live LiveWorld, caster encounter.MemberID, ids []string) voice {
	if !slices.Contains(m.profile.Affects.PerceivesCaster, combatActions.SenseHearing) {
		return nil
	}
	if len(ids) == 1 {
		return func(listener encounter.MemberID) (bool, bool) { return live.HearsVoiceOf(listener, caster) }
	}
	hearers, known := live.VoiceHearers(caster)
	return func(listener encounter.MemberID) (bool, bool) { return slices.Contains(hearers, listener), known }
}

// perceivesCaster reports whether recipient perceives caster by any one
// of senses: sight (recipient sees caster, at any range) or hearing (the
// voice read). No senses is yes.
//
// Errors: a sense the world cannot answer, when no other sense answered
// yes.
func perceivesCaster(live LiveWorld, senses []combatActions.Sense, caster, recipient encounter.MemberID, hears voice) (bool, error) {
	if len(senses) == 0 {
		return true, nil
	}
	var unknown []string
	for _, sense := range senses {
		var yes, known bool
		switch sense {
		case combatActions.SenseSight:
			yes, known = live.SeesWithin(recipient, caster, math.MaxInt)
		case combatActions.SenseHearing:
			yes, known = hears(recipient)
		default:
			return false, fmt.Errorf("the sense %q is not one this resolver reads", sense)
		}
		if known && yes {
			return true, nil
		}
		if !known {
			unknown = append(unknown, string(sense))
		}
	}
	if len(unknown) > 0 {
		return false, fmt.Errorf("the world cannot say by %s", strings.Join(unknown, " or "))
	}
	return false, nil
}

// senseWords is senses as a player reads them: "see or hear".
func senseWords(senses []combatActions.Sense) string {
	words := make([]string, 0, len(senses))
	for _, sense := range senses {
		switch sense {
		case combatActions.SenseSight:
			words = append(words, "see")
		case combatActions.SenseHearing:
			words = append(words, "hear")
		default:
			words = append(words, string(sense))
		}
	}
	return strings.Join(words, " or ")
}

// creatureTypeOf is id's creature type: a character is humanoid, a
// monster says its own ("" when its sheet does not).
//
// Errors: [ErrBadAction] for an id the cast holds no sheet for.
func creatureTypeOf(cast *Participants, id string) (string, error) {
	if _, ok := cast.Character(id); ok {
		return "humanoid", nil
	}
	if monster, ok := cast.Monster(id); ok {
		return monster.CreatureType(), nil
	}
	return "", fmt.Errorf("%w: no sheet for cast recipient %q", ErrBadAction, id)
}

// CasterTold is the outcome as its caster may read it, and the one copy
// resolution hands out for her eyes: every recipient she perceives and
// none she does not ([CastTargetOutcome.Unperceived]), so she is neither
// named nor counted a creature she cannot perceive, and no recipient's
// [CastTargetOutcome.UnaffectedWhy] (what she observes of an unaffected
// creature is that it was unaffected, not its senses). Targets stays the
// truth the sheets were written from and the record's input; who of the
// record's audience may read each target is the audience point's
// (rpg-toolkit#940), decided from each target's Unperceived.
func (o CastOutcome) CasterTold() CastOutcome {
	told := o
	told.Targets = make([]CastTargetOutcome, 0, len(o.Targets))
	for _, target := range o.Targets {
		if target.Unperceived {
			continue
		}
		target.UnaffectedWhy = ""
		told.Targets = append(told.Targets, target)
	}
	return told
}
