// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"fmt"
	"slices"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/currency"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// table_sentences.go holds the words a player reads at a game table. THE
// OPERATOR READS THESE AND MAY CHANGE THEM: they are written here and nowhere
// else, second person, plain, never naming a package, a member or a key.

// coinWords is an amount of copper the way the web's wallet reads it
// (src/utils/money.ts: formatMoney), largest coin first and gold the largest
// ("2 sp", "1 gp 2 sp 3 cp", "12 gp 4 sp 7 cp"; platinum is folded into gold,
// electrum is kept). Every amount a player reads is written here, so no
// sentence shows a bare copper number.
func coinWords(copper int) string {
	parts := currency.FromCopper(copper).Breakdown()
	var out []string
	for _, coin := range []struct {
		n    int
		name string
	}{
		{parts.Platinum*10 + parts.Gold, "gp"}, {parts.Electrum, "ep"},
		{parts.Silver, "sp"}, {parts.Copper, "cp"},
	} {
		if coin.n > 0 {
			out = append(out, fmt.Sprintf("%d %s", coin.n, coin.name))
		}
	}
	if len(out) == 0 {
		return "0 cp"
	}
	return strings.Join(out, " ")
}

// refusalWords is what the door says when it will not pay: a coin cost is the
// amount short against the cost, a cheat's use is its name.
func refusalWords(r doorRefusal) string {
	if !r.coin {
		return fmt.Sprintf("You have no %s left this hand.", r.key)
	}
	if short := r.needed - r.held; short > 0 {
		return fmt.Sprintf("You are %s short of the %s %s.", coinWords(short), coinWords(r.needed), r.key)
	}

	return fmt.Sprintf("You cannot pay the %s %s.", coinWords(r.needed), r.key)
}

// cannotCoverWords says why the dealer is not dealt in: sitting out, or short
// of the stake by so much.
func cannotCoverWords(member string, sitting tableplay.SittingData, refused doorRefusals) string {
	if slices.Contains(sitting.SittingOut, member) {
		return "You are sitting out of this hand, so you cannot deal it."
	}
	stake := coinWords(sitting.Settings.Stake.Copper)
	if r, ok := refused[member]; ok && r.coin && r.needed > r.held {
		return fmt.Sprintf("You are %s short of the %s %s, so you cannot be dealt in.", coinWords(r.needed-r.held), stake, r.key)
	}

	return fmt.Sprintf("You are short of the %s stake, so you cannot be dealt in.", stake)
}

// cannotPayWords says why a payment the table asked for was refused, for the
// member who moved: their own shortfall in coin, or the cheat they have no use
// of. A refusal that was another seat's names no one and no amount.
func cannotPayWords(member string, refused doorRefusals) string {
	if r, ok := refused[member]; ok {
		return refusalWords(r)
	}
	others := make([]string, 0, len(refused))
	for other := range refused {
		others = append(others, other)
	}
	slices.Sort(others)
	for _, other := range others {
		if r := refused[other]; r.coin {
			return fmt.Sprintf("Another player at the table cannot pay the %s %s.", coinWords(r.needed), r.key)
		}
	}

	return "You cannot pay for that."
}
