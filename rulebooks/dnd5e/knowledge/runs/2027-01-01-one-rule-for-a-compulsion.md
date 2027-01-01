# Run — 2027-01-01 — one rule for a compulsion's shape

Part of story [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949), call 21b: a compulsion's shape is data on the status. This follows review [S1 on rpg-toolkit#3321](https://github.com/KirkDiggler/rpg-toolkit/pull/3321#pullrequestreview-6586001892), which found resolution's `checkCompulsion` to be a copy of the rulebook's check, already differing from it. Base: `rpg-toolkit` `main` at [`a0dc1b21b`](https://github.com/KirkDiggler/rpg-toolkit/commit/a0dc1b21b).

## Shipped

- **`status.Compelled.Check() error` is the one exported rule.** `Game.Check`, the giving and the author's path all read it through `checkDoValues`, and a driver can call it on what it is handed. It replaces the unexported `checkCompelled` ([kinds.go](../../status/kinds.go), [decode.go](../../status/decode.go)).
  - The act set is closed and named: `status.CompelGrovel`, the only act today.
  - A word with no direction is an act from that set. A walk word (approach, flee, turned) says it needs its direction; any other word is "not an act this rulebook carries out".
  - An act needs its `by`, as a direction already did.
- **Game.Check's stand-in for an open word hole is now an act (`grovel`), not the hole's own name.** That way a shape like commanded's `$word` is judged by what a giving could fill, and the giving's own value is checked again ([game.go](../../status/game.go)).
- **An author's `compelled` change takes an optional `whom`:**
  - `giver`, the one who gave it, which is also the default when `whom` is not written;
  - a creature's id;
  - `given <name>`, a value its giving names (the shape's `$name`; an author never writes `$`).

  `Say` tells whom. The word is held back with the rest of `compelled` ([compile.go](../../status/compile.go), [words.go](../../status/words.go), [say.go](../../status/say.go), [held_back.go](../../status/held_back.go)).

## Decided

- **The closed act set lives in the rulebook**, beside the bridge words, so the rule refuses an act nothing carries out where it is written. Resolution keeps only what is its own: how `grovel` is carried out ([rpg-toolkit#3321 review](https://github.com/KirkDiggler/rpg-toolkit/pull/3321#pullrequestreview-6586001892)).
- **`whom` is optional, and defaults to the giver**, so every world compulsion written today means what it meant. `given <name>` stands for a hole because author text never starts with `$` ([compile.go](../../status/compile.go)).
- **The bridge words are not dropped here.** That is the last step, after session ([rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949)).

## Found

- **A saved compulsion naming an act nothing carries out no longer loads** (the old `halt` fixture). No cast gives one: Command offers approach, flee and grovel. Before this, such a save loaded and its holder's turn was refused by `Obey` ([rulebook_spellsclocks_markers_test.go](../../status/rulebook_spellsclocks_markers_test.go)).
- **Every shipped status is unchanged.** `status.Rulebook()` marshals byte-identical, main against head. Every class ladder 1–3 is identical. The castle's five world statuses (rpg-api `world-exports/the-mad-king.statuses.yaml`) load and check clean ([rpg-toolkit#3321](https://github.com/KirkDiggler/rpg-toolkit/pull/3321)).

## Mistaken

- **A first `whom` test wrote `$leader`.** Author text refuses a leading `$` by design (`notAHole`), so a hole is written `given leader` ([compelled_one_rule_test.go](../../status/compelled_one_rule_test.go)).
