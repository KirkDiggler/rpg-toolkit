# Run — 2027-01-01 — a compulsion's words, and its act set as a read

Part of story [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949). This follows review [6586179868 on rpg-toolkit#3323](https://github.com/KirkDiggler/rpg-toolkit/pull/3323#pullrequestreview-6586179868). Base: `rpg-toolkit` `main` at [`76bfd7b57`](https://github.com/KirkDiggler/rpg-toolkit/commit/76bfd7b57).

## Shipped

- **`status.CompelActs()` is the closed act set, as a copy.** A driver reads it and guards that it has an arm for each act, and cannot change it ([kinds.go](../../status/kinds.go)).
- **`Compelled.Check` is pinned where a status is given and where one is loaded.** An author's compulsion whose giving names its whom as no one is refused; a saved compulsion naming an act nothing carries out (`dance`), or a walk with no direction, does not load. Before this, a `Check` that always passed failed no test on either path ([compelled_pins_test.go](../../status/compelled_pins_test.go)).
- **A word hole answering nobody is refused by its hole:** "compelled to $word by nobody", not the `grovel` it stood in as. `Game.Check` keeps a compelled word hole as written, and `Check` passes it as open ([game.go](../../status/game.go)).
- **A `given <name>` left out at the giving is refused in the author's words:** `is compelled by "given leader", and this giving gives no leader`, not `nothing given for "$leader"`. It is still `ErrNothingGiven`. Each template notes the holes a compelled `by` is written as, other than the giver's ([template.go](../../status/template.go), [game.go](../../status/game.go)).
- **`whom` written `Giver` or `GIVEN leader` is refused in words** ("is written giver: whom's words are lower-case"). Before this it was read as a creature named `Giver`. The whom label says a `given` value is named today by a host or the rulebook's own content, never by a giving an author writes ([compile.go](../../status/compile.go), [words.go](../../status/words.go)).

## Decided

- **Refuse, not fold, a keyword in another case.** An id is read as written, case and all. Folding would make `Giver` the one text whose case is ignored; reading it as an id is a creature the author never meant. A refusal names the word to write, and surprises no one ([compile.go](../../status/compile.go)).
- **The `given <name>` refusal is for a compelled `by` only, and never the giver's.** The courier puts the giver on every giving. A hole another do reads at `by` (a bonus's steps) is still refused as the hole it is ([compelled_pins_test.go](../../status/compelled_pins_test.go)).

## Found

- **`Say` compiles before it reads `whom`, so its own whom refusal is never reached.** The mutant dropping it survives; it is kept so `Say` and the compiler read whom by one function ([say.go](../../status/say.go)).

## Mistaken

- **#3323 stood a word hole in as an act.** That made `Check`'s act rules judge it, but leaked the stand-in into the one sentence that quotes the word ([review 6586179868](https://github.com/KirkDiggler/rpg-toolkit/pull/3323#pullrequestreview-6586179868)).
