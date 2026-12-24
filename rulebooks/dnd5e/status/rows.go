// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status

import (
	"fmt"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
)

// Row is one line a player can be shown about one effect: whose status it
// is, which status, whether it applies, what it does in words, and why not
// if it does not.
type Row struct {
	Who    string
	Status string
	State  effects.State
	Does   string
	Why    string
}

// Rows is answers as rows, one per answer in order, for who holds the
// statuses that answered. Does is each do in [SayDo]'s words, joined by
// ", ".
func Rows(who string, answers []Answer) []Row {
	rows := make([]Row, len(answers))
	for i, a := range answers {
		words := make([]string, len(a.Do))
		for j, do := range a.Do {
			words[j] = SayDo(do)
		}
		rows[i] = Row{Who: who, Status: a.Status, State: a.State, Does: strings.Join(words, ", "), Why: a.Why}
	}
	return rows
}

// SayDo is do in a player's words, such as "+1d4", "half damage" or
// "gives prone to saver". Every kind has its words here, beside what it
// means; a value that is not a kind is named by its Go type.
func SayDo(do Do) string {
	switch do := do.(type) {
	case Mode:
		return string(do.Toward)
	case Bonus:
		switch {
		case do.Dice != "" && do.Amount != 0:
			return fmt.Sprintf("%+d and %s", do.Amount, do.Dice)
		case do.Dice != "":
			return "+" + do.Dice
		}
		return fmt.Sprintf("%+d", do.Amount)
	case Resistance:
		return "half damage"
	case Immunity:
		return "no damage"
	case Vulnerability:
		return "double damage"
	case Reroll:
		return fmt.Sprintf("rerolls damage dice of %d or less", do.Below)
	case AutoFail:
		return "fails"
	case Stop:
		return "stops it"
	case Become:
		return fmt.Sprintf("armor class %d", do.ArmorClass)
	case Apply:
		return fmt.Sprintf("gives %s to %s", do.Status, do.To)
	case End:
		return fmt.Sprintf("ends %s%s on %s", do.Status, do.Link, do.To)
	case AskSave:
		return fmt.Sprintf("%s saves with %s against %d", do.To, do.Ability, do.DC)
	case AskRoll:
		return fmt.Sprintf("%s rolls against %d", do.To, do.Against)
	case Offer:
		return fmt.Sprintf("offers %s", do.For)
	case MakeAttack:
		return fmt.Sprintf("attacks %s", do.To)
	case DealDamage:
		return fmt.Sprintf("%d %s damage to %s", do.Amount, do.Type, do.To)
	case Move:
		return fmt.Sprintf("moves %s feet away from %s", do.Feet, do.Away)
	case Show:
		return do.What
	}
	return fmt.Sprintf("%T", do)
}
