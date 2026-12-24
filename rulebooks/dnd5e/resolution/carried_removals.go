// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
)

// carriedRemovals is the addresses of the conditions that came off, as the
// outcome itself already tells them: an activation's removal effects, and the
// removals a cast, a contest, a strike's on-hit conditions and retaliation, a
// sequence's strikes, a movement's reactions, a giving and an obeyed word
// impose or replace. [Output.Ended] does not tell these again.
//
// One function reads them all, by address (member, ref, source), the key the
// concentration filter in [endingsHeard.told] matches by; the match itself, a
// linked status by its holder and application, is [endedNames.endingOf].
func carriedRemovals(outcome Outcome) map[dnd5eEvents.ConditionAddress]bool {
	carried := map[dnd5eEvents.ConditionAddress]bool{}
	carriedIn(outcome, carried)

	return carried
}

// carriedIn adds what one outcome carries to carried and says whether it knows
// the outcome type at all. EVERY outcome type has a case, the ones that carry
// no removal included, so that a new outcome is a decision rather than an
// omission: a type with no case reads as unknown (false), and
// TestEveryOutcomeTypeIsKnownToTheCarriedRemovalsReader fails for it.
func carriedIn(outcome Outcome, carried map[dnd5eEvents.ConditionAddress]bool) bool {
	imposed := func(effects []ImposedEffect) {
		for _, effect := range effects {
			if effect.Kind == ImposedConditionRemoved {
				carried[effect.Address] = true
			}
		}
	}
	contest := func(c *ContestOutcome) {
		if c != nil {
			imposed(c.Imposed)
		}
	}
	strike := func(s StrikeOutcome) {
		for _, condition := range s.Conditions {
			imposed(condition.Imposed)
			contest(condition.Contest)
		}
		if s.Retaliation != nil {
			contest(&s.Retaliation.Result)
		}
	}
	switch o := outcome.(type) {
	case ActivationOutcome:
		for _, effect := range o.Effects {
			if effect.Kind == EffectConditionRemoved {
				carried[effect.Address] = true
			}
		}
	case CastOutcome:
		for _, target := range o.Targets {
			imposed(target.Applied)
			contest(target.Save)
			if target.Attack != nil {
				strike(*target.Attack)
			}
		}
	case ContestOutcome:
		imposed(o.Imposed)
	case StrikeOutcome:
		strike(o)
	case SequenceOutcome:
		for _, step := range o.Steps {
			strike(step.Strike)
		}
	case MovementOutcome:
		for _, reaction := range o.Reactions {
			strike(reaction.Struck)
		}
	case ObeyOutcome:
		imposed(o.Effects)
	case GiveStatusOutcome:
		imposed(o.Effects)
	case SaveOutcome, StandUpOutcome:
		// A saving throw or standing up on its own imposes nothing: no removal
		// is carried (what standing up ended is on [Output.Ended]).
	case BoundaryOutcome:
		// A boundary tells what it ended on [BoundaryOutcome.Ended], and
		// [endingsHeard.told] leaves [Output.Ended] empty for it before this
		// is read: no removal is carried here.
	default:
		return false
	}

	return true
}
