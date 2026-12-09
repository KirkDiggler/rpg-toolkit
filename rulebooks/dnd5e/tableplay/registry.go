// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay

import (
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/play/game"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay/internal/handplay"
)

// kindMap is the host's kinds by word.
func kindMap(h Host) map[string]KindInfo {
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
// silently dropped: the table carries out an effect on a named move's ask
// failing, for the player. It does not ask the host: it judges the game alone.
func checkEffects(rules handplay.Rules) error {
	for i, e := range rules.Play.On {
		if e.Moment != game.AskFailed || e.Move == "" || e.To != game.ThePlayer {
			return fmt.Errorf("%w: Play.On[%d] asks for %q on moment %q, move %q, to %q, and the table carries out an effect only on a named move's ask failing, for the player",
				ErrBadSettings, i, e.Request.Kind, e.Moment, e.Move, e.To)
		}
	}

	return nil
}

// checkKinds refuses, by name, a host that does not answer a kind the table
// asks or the game names: the table's own rules (the stake, the coin held, and for
// the dice table the rolls, the passive score and the re-made watch), a move's
// ask (a read) and an effect's request (a change). A kind of the wrong sort is
// refused too, so what the game asks is what the host can answer.
func checkKinds(s Settings, host Host) error {
	rules, err := rulesOf(s)
	if err != nil {
		return err
	}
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
	for _, k := range requiredKinds(s.Game.Authored != nil) {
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
		if err := need(e.Request.Kind, true, fmt.Sprintf("Play.On[%d]", i)); err != nil {
			return err
		}
	}

	return nil
}
