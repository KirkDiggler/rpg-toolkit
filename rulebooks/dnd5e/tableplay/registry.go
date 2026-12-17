// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay

import (
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/play/game"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay/internal/handplay"
)

// kindMap is the host's kinds by word.
func kindMap(h kindLister) map[string]KindInfo {
	out := map[string]KindInfo{}
	for _, k := range h.Kinds() {
		out[k.Kind] = k
	}

	return out
}

// whereRequired says, for each kind the table itself asks, which of its own rules
// asks it.
var whereRequired = map[string]string{
	KindPay:        "the stake and a cheat's use",
	KindCoinHeld:   "the coin a guard holds",
	KindSkillCheck: "the watch and a cheat's roll",
	KindPassive:    "the catch's passive score",
	KindRemake:     "the re-made watch",
}

// checkEffects refuses an effect the table has no way to carry out, so none is
// silently dropped. The table carries out two shapes: an effect on a named move's
// ask failing, for the player (`moment: ask_failed`, `to: the_player`, a `move`),
// and an effect on the hand's steps ending, for everyone in
// (`moment: steps_ended`, `to: everyone_in`, no `move`), each with or without a
// `when`. It does not ask the host: it judges the game alone. It
// speaks the author's words (the `on:` entry's number, its moment and its `to`) and
// names the game, and it is the one check of effects, run at every door: when a
// written game is built, when a table is made, and when a sitting is read.
func checkEffects(rules handplay.Rules, gameID string) error {
	for i, e := range rules.Play.On {
		switch {
		case e.Moment == game.StepsEnded && e.To == game.EveryoneIn:
			if e.Move != "" {
				return fmt.Errorf("%w: game %q: on[%d] (moment %q) names the move %q: an effect on the steps ending is for the hand, so write no `move`",
					ErrBadSettings, gameID, i, e.Moment, e.Move)
			}
		case (e.Moment != game.AskFailed || e.To != game.ThePlayer):
			return fmt.Errorf("%w: game %q: on[%d] (moment %q, to %q) is not an effect the table carries out: it carries out only an `on:` entry with `moment: ask_failed` and `to: the_player` on a named move (a status for the seat that move's failed ask put out), or with `moment: steps_ended` and `to: everyone_in` and no move (a status for each seat in when the hand's steps end)",
				ErrBadSettings, gameID, i, e.Moment, e.To)
		case len(e.When) > 0:
			return fmt.Errorf("%w: game %q: on[%d] (moment %q) takes no `when`: the table gives a failed ask's status whenever the ask fails, so a `when` there would never be read; remove it, or write the effect on `moment: steps_ended` to `everyone_in`",
				ErrBadSettings, gameID, i, e.Moment)
		case e.Move == "":
			return fmt.Errorf("%w: game %q: on[%d] (moment %q) names no move: write `move: <the move>`, the move whose failed ask puts the seat out",
				ErrBadSettings, gameID, i, e.Moment)
		}
	}

	return nil
}

// checkKinds refuses, by name, a host that does not answer a kind the table
// asks or the game names: the table's own rules (the stake, the coin held, and for
// a game of pieces the rolls, the passive score and the re-made watch), a move's
// ask (a read) and an effect's request (a change). A kind of the wrong sort is
// refused too, so what the game asks is what the host can answer.
func checkKinds(s Settings, rules handplay.Rules, host kindLister) error {
	have := kindMap(host)
	need := func(kind string, changes bool, where string) error {
		got, ok := have[kind]
		switch {
		case !ok:
			return fmt.Errorf("%w: %s asks the kind %q, and the host answers none", ErrBadSettings, where, kind)
		case got.Changes != changes:
			sort, want := "a read", "a change"
			if got.Changes {
				sort, want = "a change", "a read"
			}
			return fmt.Errorf("%w: %s asks the kind %q as %s, and the host lists it as %s", ErrBadSettings, where, kind, want, sort)
		}

		return nil
	}
	for _, k := range requiredKinds(s.Game.pieceless()) {
		if err := need(k.Kind, k.Changes, "the table's own rule ("+whereRequired[k.Kind]+")"); err != nil {
			return err
		}
	}
	for _, m := range rules.Play.Moves {
		if m.Ask == nil {
			continue
		}
		if err := need(m.Ask.Kind, false, fmt.Sprintf("move %q", m.Name)); err != nil {
			return err
		}
	}
	for i, e := range rules.Play.On {
		if err := need(e.Request.Kind, true, fmt.Sprintf("on[%d]", i)); err != nil {
			return err
		}
	}

	return nil
}

// checkPotEnds refuses a game whose step can end on the pot's score. The table's
// own pot verbs (a fine, an award, a payment into the pot) change that score, and
// the game ends its hand inside them while the table keeps its board and clock,
// a state a load refuses: an offer the table cannot honour. A `reaches` test on
// the pot in a step's Until or Done, at any depth, is what can end a step on it;
// no other shared score is changed by a table verb, and a move's When reading the
// pot only changes what is offered, so neither is refused.
func checkPotEnds(rules handplay.Rules, id string) error {
	pot := rules.PotName()
	if pot == "" {
		return nil
	}
	var walk func(steps []game.Step, at string) error
	walk = func(steps []game.Step, at string) error {
		for i, s := range steps {
			here := fmt.Sprintf("%s[%d]", at, i)
			for _, tests := range []struct {
				name  string
				tests []game.Test
			}{{"Until", s.Until}, {"Done", s.Done}} {
				for _, t := range tests.tests {
					if (t.Kind == game.TestReaches || t.Kind == game.TestBelow) && t.Count == pot {
						return fmt.Errorf("%w: authored game %q: %s.%s ends when the pot %q reaches or falls below %d, and the table's own pot verbs change the pot inside a verb it cannot end the hand in yet",
							ErrBadSettings, id, here, tests.name, pot, t.N)
					}
				}
			}
			if err := walk(s.Steps, here+".Steps"); err != nil {
				return err
			}
		}

		return nil
	}

	return walk(rules.Play.Steps, "Play.Steps")
}
