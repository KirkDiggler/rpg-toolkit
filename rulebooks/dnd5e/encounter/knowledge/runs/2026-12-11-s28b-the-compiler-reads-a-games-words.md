# Run — 2026-12-11 — The compiler reads a game's words (dungeonspec)

Slice 28b of [rpg-project#1716](https://github.com/KirkDiggler/rpg-project/issues/1716).

## Shipped

- `games.<id>.words` is read into `GameSpec.Words` and compiled into `CompiledWrittenGame.Words`, a map of thing to `WordForms{One, Many, A}`, as written and left out when empty. The compiler derives nothing.
- Refused by name, each with a probe: a thing outside `button`, `hand`, `pot`, `turn`; a form outside `one`, `many`, `a` (the decoder's own refusal); a `hand` without `many` or without `a`; `many` or `a` on a thing that takes `one` only; an empty or missing `one`; a `one` or `many` beginning with "the ", "a " or "an "; an `a` not beginning with "a " or "an ".
- `games.md`: the `words` row, section 1.9 with every refusal sentence, the "Before you write" line.

## Found

- A site without `words` compiles to the same bytes: no testdata site's compiled games carry a `words` key, and every golden `.compiled.json` test is unchanged and green.
- The one existing assertion that moved: the list of keys an unknown key is refused with (`table_games_test.go`) gains `words`.
- The compiled JSON gives the things in sorted order (a map), and each thing's forms as `one`, `many`, `a`.
- A compiled game with `words` is not read by the table until the rules module reads the key; the table refuses an unknown key by name today.
