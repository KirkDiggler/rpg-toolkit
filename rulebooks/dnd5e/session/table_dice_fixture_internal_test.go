// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// writtenDiceGame is Lady's Favor written in keys with a die of the sides given and a
// palm of palmUses a hand: the table plays only a written game, so a test that needs a
// game's dice (the sides a turn may name, the most turns) writes them here.
func writtenDiceGame(sides, palmUses int) tableplay.Game {
	faces := make([]string, 0, sides)
	for f := 1; f <= sides; f++ {
		faces = append(faces, fmt.Sprintf(`{"face": %d, "value": %d}`, f, f))
	}
	raw := `{
  "pieces": {"d": {"kind": "die", "faces": [` + strings.Join(faces, ",") + `]}},
  "places": {
    "unrolled": {"seenBy": "everyone", "show": "count"},
    "cup": {"seenBy": "owner"},
    "showing": {"seenBy": "everyone"},
    "kept": {"seenBy": "everyone", "slots": ["Wish", "Wager", "Leap", "Favor", "Fortune"]}},
  "eachPlayerStarts": [{"pieces": 5, "of": "d", "in": "unrolled"}],
  "scores": {
    "pot": {"shared": true},
    "watch": {"perPlayer": true, "perHand": true},
    "palm-uses": {"perPlayer": true, "perHand": true, "start": ` + fmt.Sprint(palmUses) + `}},
  "steps": [
    {"open": {"cost": "stake", "into": "pot"}},
    {"turns": {"moves": ["roll", "show", "keep", "watch", "palm"],
      "doneWhen": [{"place": "kept", "holds": 5}], "endsWhen": [{"playersLeft": 1}]}},
    {"settle": {"from": "pot"}}],
  "moves": {
    "roll": {"onYourTurn": true,
      "when": [{"place": "cup", "empty": true}, {"place": "showing", "empty": true}, {"place": "unrolled", "empty": false}],
      "does": {"roll": "unrolled", "into": "cup"}},
    "show": {"onYourTurn": true, "when": [{"place": "cup", "empty": false}],
      "does": {"reveal": "cup", "into": "showing"}},
    "keep": {"onYourTurn": true, "when": [{"place": "showing", "empty": false}],
      "does": {"move": "showing", "into": "kept", "rest": "unrolled", "atLeast": 1}},
    "watch": {"oncePerHand": true, "asks": {"skill": "perception"}, "sets": "watch"},
    "palm": {"when": [{"place": "cup", "empty": false}, {"score": "palm-uses", "reaches": 1}],
      "does": {"turn": "cup", "pick": "any"}, "asks": {"skill": "sleight-of-hand"}, "pays": {"palm-uses": 1}}},
  "winner": {"lowest": "total", "of": "kept"},
  "tie": "split"
}`
	g, err := tableplay.WrittenGame(&tableplay.WrittenGameInput{ID: "ladys-favor", Name: "Lady's Favor", Written: json.RawMessage(raw)})
	if err != nil {
		panic(err) // a fixture of this package that cannot be built is a bug in the test
	}

	return g
}
