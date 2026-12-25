// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
)

// Row is one line a player can be shown about one effect: whose status it
// is, which status (Status is its id, Title what a player is shown: the
// status's Title, or its id when it has none), whether it applies, what it
// does in words, why not if it does not, and what the status came from
// ([FromHole]; the zero [Origin] when its giving recorded nothing). An answer names its
// status by id alone, so where a creature holds two of one id (stacked, or
// one applying) From is the first held's.
type Row struct {
	Who    string
	Status string
	Title  string
	State  effects.State
	Does   string
	Why    string
	From   Origin
}

// Rows is answers as rows, one per answer in order, for who holds the
// statuses that answered, held. Does is each do in [SayDo]'s words, joined
// by ", ", Title is [TitleOf] the status in held, and Why is
// [WhyInWords] spoken to the holder (a reader who is not the holder asks
// WhyInWords with the holder's name). An answer from a
// keeper's record ([IsBookkeeping]) is left out: it is no status the
// creature is under.
func Rows(who string, held Held, answers []Answer) []Row {
	rows := make([]Row, 0, len(answers))
	for _, a := range answers {
		if IsBookkeeping(a.Status) {
			continue
		}
		words := make([]string, len(a.Do))
		for j, do := range a.Do {
			words[j] = SayDo(do)
		}
		rows = append(rows, Row{Who: who, Status: a.Status, Title: TitleOf(held, a.Status), State: a.State, Does: strings.Join(words, ", "), Why: WhyInWords(a, ""), From: heldFrom(held, a.Status)})
	}
	return rows
}

// TitleOf is what a player is shown for the status called name in held:
// its Title, or name itself when it has none or is not held.
func TitleOf(held Held, name string) string {
	for _, st := range held {
		if st.Name == name && st.Title != "" {
			return st.Title
		}
	}
	return name
}

// SayDo is do in a player's words, such as "+1d4", "half damage" or
// "gives prone to saver". Every kind has its words here, beside what it
// means; a value that is not a kind is named by its Go type.
func SayDo(do Do) string {
	switch do := do.(type) {
	case Mode:
		return string(do.Toward)
	case Bonus:
		return sayBonus(do)
	case Resistance:
		return typed("half", do.Type)
	case Immunity:
		return typed("no", do.Type)
	case Vulnerability:
		return typed("double", do.Type)
	case Reroll:
		if do.Weapon {
			return fmt.Sprintf("rerolls weapon damage dice of %d or less", do.Below)
		}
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
		if do.Why != "" {
			return fmt.Sprintf("ends %s%s on %s (%s)", do.Status, do.Link, do.To, do.Why)
		}
		return fmt.Sprintf("ends %s%s on %s", do.Status, do.Link, do.To)
	case AskSave:
		return fmt.Sprintf("%s saves with %s against %d", do.To, do.Ability, do.DC)
	case AskRoll:
		return fmt.Sprintf("%s rolls against %d", do.To, do.Against)
	case Offer:
		called := string(do.For)
		if do.Label != "" {
			called = do.Label
		}
		if do.Adds != "" {
			called += " (+" + do.Adds + ")"
		}
		if do.Says != "" {
			return fmt.Sprintf("offers %s: %s", called, do.Says)
		}
		return "offers " + called
	case MakeAttack:
		what := "attacks"
		if do.Opportunity {
			what = "makes an opportunity attack on"
		}
		if do.Reach != "" {
			return fmt.Sprintf("%s %s, %s", what, do.To, do.Reach)
		}
		return fmt.Sprintf("%s %s", what, do.To)
	case DealDamage:
		amount := fmt.Sprint(do.Amount)
		switch {
		case do.Dice != "" && do.Amount != 0:
			amount = fmt.Sprintf("%d and %s", do.Amount, do.Dice)
		case do.Dice != "":
			amount = do.Dice
		}
		if do.Half {
			amount = "half of " + amount
		}
		return fmt.Sprintf("%s %s damage to %s", amount, do.Type, do.To)
	case Move:
		return fmt.Sprintf("moves %s feet away from %s", do.Feet, do.Away)
	case Show:
		return sayShow(do)
	case Cannot:
		words := make([]string, len(do.What))
		for i, w := range do.What {
			words[i] = string(w)
		}
		return "cannot " + strings.Join(words, ", ")
	case Base:
		return "armor class " + strings.Join(append([]string{fmt.Sprint(do.Amount)}, do.AmountFrom...), " + ")
	case Use:
		var parts []string
		if len(do.Ability) > 0 {
			words := make([]string, len(do.Ability))
			for i, a := range do.Ability {
				words[i] = string(a)
			}
			parts = append(parts, "may use "+strings.Join(words, " or "))
		}
		switch {
		case do.Dice != "":
			parts = append(parts, "damage die "+do.Dice)
		case do.DiceBy != nil:
			parts = append(parts, "damage die by "+do.DiceBy.Number)
		}
		if do.Magical {
			parts = append(parts, "magical")
		}
		return strings.Join(parts, ", ")
	case CritRange:
		if do.FromNumber != "" {
			return fmt.Sprintf("critical from %s", do.FromNumber)
		}
		return fmt.Sprintf("critical on %d-20", do.From)
	case Count:
		if do.Halve {
			return fmt.Sprintf("halves the count %s", do.Name)
		}
		rounds := strconv.Itoa(do.Rounds)
		if do.RoundsFrom != "" {
			rounds = do.RoundsFrom
		}
		text := fmt.Sprintf("counts %s rounds as %s", rounds, do.Name)
		if do.OutsideFight {
			text += " outside a fight"
		}
		return text
	case LeaveAt:
		return fmt.Sprintf("left at %d hit points", do.HP)
	case Heal:
		if do.AmountFrom != "" {
			return "heals " + do.AmountFrom
		}
		return fmt.Sprintf("heals %d", do.Amount)
	case Pass:
		return fmt.Sprintf("%d rounds pass", do.Rounds)
	case Relocate:
		return "moves to " + do.To
	case Compelled:
		return fmt.Sprintf("compelled to %s by %s", do.Word, do.By)
	case Obscures:
		return fmt.Sprintf("obscures sight: %s", do.Veil)
	case SeesThrough:
		if do.FeetFrom != "" {
			return fmt.Sprintf("sees through %s for %s feet", do.Veil, do.FeetFrom)
		}
		return fmt.Sprintf("sees through %s for %d feet", do.Veil, do.Feet)
	}
	return fmt.Sprintf("%T", do)
}

// sayBonus is a bonus in a player's words: "+2", "+1d4", "-1d4",
// "+1 and 1d4", "+1d4 radiant", "+2dweapon_die".
func sayBonus(b Bonus) string {
	sign := "+"
	if b.Subtract {
		sign = "-"
	}
	var parts []string
	switch {
	case b.Amount != 0 && b.Dice != "" && !b.Subtract:
		parts = append(parts, fmt.Sprintf("%+d and %s", b.Amount, b.Dice))
	case b.Dice != "":
		if b.Amount != 0 {
			parts = append(parts, fmt.Sprintf("%s%d and %s", sign, b.Amount, b.Dice))
		} else {
			parts = append(parts, sign+b.Dice)
		}
	case b.Amount != 0 || b.DieFrom == "":
		if b.Subtract {
			parts = append(parts, fmt.Sprintf("-%d", b.Amount))
		} else {
			parts = append(parts, fmt.Sprintf("%+d", b.Amount))
		}
	}
	if b.DieFrom != "" {
		if b.By != nil {
			parts = append(parts, fmt.Sprintf("%sd%s by %s", sign, b.DieFrom, b.By.Number))
		} else {
			parts = append(parts, fmt.Sprintf("%s%dd%s", sign, b.Count, b.DieFrom))
		}
	}
	out := strings.Join(parts, ", ")
	if b.Type != "" {
		out += " " + string(b.Type)
	}
	return out
}

// sayShow is a show in a player's words.
func sayShow(s Show) string {
	switch {
	case s.Does != "":
		return "its body does " + s.Does
	case s.Drawn != "":
		return "drawn on it: " + s.Drawn
	case s.Screen == ScreenFadeOut:
		return "the screen fades out"
	case s.Screen == ScreenFadeIn:
		return "the screen fades in"
	case s.Screen == ScreenWords:
		return "shows: " + s.Words
	}
	return s.What
}

// typed is how much damage, of the type when one is named: "no poison
// damage", or "no damage".
func typed(how string, t DamageType) string {
	if t == "" {
		return how + " damage"
	}
	return fmt.Sprintf("%s %s damage", how, t)
}
