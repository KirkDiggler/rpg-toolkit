// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package dungeonspec

import (
	"fmt"

	"gopkg.in/yaml.v3"
)

// THE OLD WORDS OF A GAME AND A TABLE (rpg-project#1680, ruling 39): the
// written game is the only way to write a game, so each word of the old way is
// refused BY NAME, at its own path, saying what to write instead. The key's
// PRESENCE is refused, empty or not ([waysAreRetired]'s pattern), so a file
// never carries one and an old site is told where each word went.

// retiredWord is one old key and the sentence it is refused with.
type retiredWord struct {
	key, sentence string
}

// retiredGameWords is the old words of a game, in the order they were written.
var gameOldWords = []retiredWord{
	{"builtin", "`builtin` is retired: write the game. A game is written under `pieces:`, `scores:`, `steps:`, `moves:` and the keys beside them (the drinking contest is written whole on the spelling page, section 5)"},
	{"gives", "`gives` is retired: write the effect in the game, as `on: [{ moment: ask_failed, move: <move>, to: the_player, give: { status: <id> } }]`"},
	{"dice", "`dice` is retired: the pieces are written under `pieces:`, and how many each player starts with under `eachPlayerStarts:`, as `{ pieces: 5, of: d6, in: unrolled }`"},
	{"sides", "`sides` is retired: a piece's faces are written under `pieces:`, one `{ face: 1, value: 1 }` for each side"},
	{"keepAtLeast", "`keepAtLeast` is retired: the move that keeps says it, as `does: { move: showing, into: kept, rest: unrolled, atLeast: 1 }`"},
	{"faceScores", "`faceScores` is retired: what a face is worth is its `value:` under `pieces:`, as `{ face: 3, value: 0 }`"},
	{"wins", "`wins` is retired: write `winner: { lowest: total, of: kept }` or `winner: { highest: total }`"},
	{"rollBeatSeconds", "`rollBeatSeconds` is retired: write `showBeatSeconds: 3`, the seconds the beat lasts on a show"},
	{"slots", "`slots` is retired: a place names its own slots, as `places: { kept: { seenBy: everyone, slots: [Wish, Wager] } }`"},
	{"cheats", "`cheats` is retired: a cheat is a move like any other, written under `moves:` (a palm is `does: { turn: cup, pick: any }` with `asks: { skill: sleight-of-hand }`), and a table plays its game as written"},
}

// The two words inside an old cheat, refused one by one so each is told where it went.
var cheatOldWords = []retiredWord{
	{"kind", "`kind` is retired: a cheat that turns a die is a move under `moves:`, as `does: { turn: cup, pick: any }`"},
	{"usesPerHand", "`usesPerHand` is retired: write a score under `scores:` (`palm-uses: { perPlayer: true, perHand: true, start: 3 }`), " +
		"and let the move say `when: [{ score: palm-uses, reaches: 1 }]` and `pays: { palm-uses: 1 }`"},
}

// retiredTableWords refuses the old words of a table at its path.
func retiredTableWords(p string, t GameTableSpec, add errSink) {
	if t.Pay.Kind != 0 {
		add(p+".pay", "`pay` is retired: write `payout: pot`, the winners share the pot")
	}
	if t.Cheats.Kind != 0 {
		add(p+".cheats", "`cheats` is retired: a table plays its game as written, so it lists no cheats; a game that has a palm writes it as a move under `moves:`")
	}
}

// nodeOfGameWord is the node a game wrote an old word in, a zero node for a word it did not write.
func nodeOfGameWord(g GameSpec, key string) yaml.Node {
	switch key {
	case "builtin":
		return g.Builtin
	case "gives":
		return g.Gives
	case "dice":
		return g.Dice
	case "sides":
		return g.Sides
	case "keepAtLeast":
		return g.KeepAtLeast
	case "faceScores":
		return g.FaceScores
	case "wins":
		return g.Wins
	case "rollBeatSeconds":
		return g.RollBeatSeconds
	case "slots":
		return g.Slots
	default:
		return g.Cheats
	}
}

// retiredGameWords refuses the old words of a game at their paths: each word
// once, and inside an old `cheats:` list each cheat's `kind` and `usesPerHand`.
func retiredGameWords(p string, g GameSpec, add errSink) {
	for _, w := range gameOldWords {
		node := nodeOfGameWord(g, w.key)
		if node.Kind == 0 {
			continue
		}
		add(p+"."+w.key, w.sentence)
		if w.key != "cheats" || node.Kind != yaml.SequenceNode {
			continue
		}
		for i, cheat := range node.Content {
			if cheat.Kind != yaml.MappingNode {
				continue
			}
			for j := 0; j+1 < len(cheat.Content); j += 2 {
				for _, old := range cheatOldWords {
					if cheat.Content[j].Value == old.key {
						add(fmt.Sprintf("%s.cheats[%d].%s", p, i, old.key), old.sentence)
					}
				}
			}
		}
	}
}
