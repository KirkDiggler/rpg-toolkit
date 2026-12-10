// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay

// WrittenLadysFavorJSON is Lady's Favor as dungeonspec compiles it, for the
// external tests.
const WrittenLadysFavorJSON = `{
  "pieces": {"d6": {"kind": "die", "faces": [
    {"face": 1, "value": 1}, {"face": 2, "value": 2}, {"face": 3, "value": 0},
    {"face": 4, "value": 4}, {"face": 5, "value": 5}, {"face": 6, "value": 6}]}},
  "places": {
    "unrolled": {"seenBy": "everyone", "show": "count"},
    "cup": {"seenBy": "owner"},
    "showing": {"seenBy": "everyone"},
    "kept": {"seenBy": "everyone", "slots": ["Wish", "Wager", "Leap", "Favor", "Fortune"]}},
  "eachPlayerStarts": [{"pieces": 5, "of": "d6", "in": "unrolled"}],
  "scores": {
    "pot": {"shared": true},
    "watch": {"perPlayer": true, "perHand": true},
    "palm-uses": {"perPlayer": true, "perHand": true, "start": 3}},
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
  "tie": "split",
  "showBeatSeconds": 3
}`
