// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package readback

import (
	"fmt"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
)

// gameWayGroups says, for each game that defines ways of playing, each way and
// the keep rule it plays by (rpg-project#1562). A `play:` row says "plays the
// way …" (routinewords.go); this is what that way is.
func (b *builder) gameWayGroups() []Group {
	var out []Group
	for _, id := range sortedKeys(b.spec.Games) {
		game := b.spec.Games[id]
		if len(game.Ways) == 0 {
			continue
		}
		about := Subject{Kind: "game", ID: id}
		group := Group{Title: fmt.Sprintf("%s (%s)", game.Name, id), About: about}
		for _, name := range sortedKeys(game.Ways) {
			group.Statements = append(group.Statements, Statement{
				Kind: KindGameWay, About: about, Path: "games." + id + ".ways." + name,
				Sentence: fmt.Sprintf("%s has a way of playing named %s: %s", game.Name, quote(name), wayKeeps(game.Ways[name])+wayWatches(game.Ways[name].Watch)+wayTurns(game.Ways[name].Turn)),
			})
		}
		out = append(out, group)
	}

	return out
}

// wayKeeps says what a way keeps.
func wayKeeps(w dungeonspec.WaySpec) string {
	if len(w.KeepFaces) > 0 {
		faces := make([]string, len(w.KeepFaces))
		for i, f := range w.KeepFaces {
			faces[i] = fmt.Sprint(f)
		}

		return "it keeps every die showing " + strings.Join(faces, " or ") + ", and tops up with the best die only when the game requires more kept"
	}

	return "it keeps the way " + quote(w.Keep) + " does"
}

// wayWatches says when a way watches: nothing for a way that never does.
func wayWatches(w *dungeonspec.WatchSpec) string {
	switch {
	case w == nil:
		return ""
	case w.Always:
		return ", and it watches every hand"
	}

	return ", and it watches when the pot is at least " + w.PotAtLeast
}

// wayTurns says what a way does with a die: nothing for a way that never turns.
func wayTurns(turn string) string {
	if turn == "" {
		return ""
	}

	return ", and it turns its worst die"
}
