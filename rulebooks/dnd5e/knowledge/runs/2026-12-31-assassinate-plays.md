# Run — 2026-12-31 — Classes to level 3: Assassinate plays

Slice [rpg-project#2066](https://github.com/KirkDiggler/rpg-project/issues/2066) (PR 4, the Assassin's Assassinate) of story [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949). Base: `main` at [`aa64acd3e`](https://github.com/KirkDiggler/rpg-toolkit/commit/aa64acd3e).

## Shipped

- **Assassinate is data, no longer a mark.** Its holder's attack:
  - is advantaged when `target_yet_to_act` is Yes;
  - crits from 1 when `target_surprised` is Yes.

  Its words are its rule's ([rulebook_martial.go](../../status/rulebook_martial.go)).
- **A crit range from 2 or below reads "any hit is a critical", not "critical on 1-20".** A natural 1 always misses, so every hit crits ([rows.go](../../status/rows.go)).
- **The Assassin's offer and sheet now say Assassinate plays.** Its row lists what it does ([gives_test.go](../../character/choices/gives_test.go), [assassin_test.go](../../character/assassin_test.go)).

## Decided

- **From 1, not 2.** Both crit every hit, because resolution decides a hit before a crit and a natural 1 always misses. From 1 says the rule as written ("any hit"). The words treat both the same ([rulebook_martial.go](../../status/rulebook_martial.go)).
- **No offer changes.** The Assassin was already offered at rogue 3 (a subclass plays by its row, `SubclassPlays`). Only its "not yet implemented" goes ([level_requirements.go](../../character/choices/level_requirements.go)).

## Found

- **It plays only where resolution fills the facts.** That is rpg-toolkit#3279, unmerged at this writing.
  - A resolution without it leaves both facts out on a strike.
  - A held status asking a fact a strike leaves out is refused. I saw this with `spends` on #3280; I did not probe it for these two facts.
  - Resolution's bump to this rulebook should come with or after #3279 ([status.md](../../../../docs/status.md)).
- **The free opening blow from free roam reads neither fact.** It lands before the fight forms (rpg-project#785 R3, as #2066's correction says), so in practice Assassinate's critical needs the Assassin's own first in-fight turn ahead of a surprised creature's ([rulebook_martial.go](../../status/rulebook_martial.go)).
- **Mutants: 8/8 killed.**
  - Each fact is swapped for the other.
  - The range from 3.
  - No condition.
  - The words' bound at 1, and at 3.
  - Disadvantage.
  - Attacked in place of attack.

  Source: [rulebook_assassin_test.go](../../status/rulebook_assassin_test.go).
- **Nested probes are identical to main's rulebook:**
  - resolution (#3279's branch): 2066 pass / 6 fail;
  - session (`feat/1949-session-integration`): 4232 pass / 6 fail.

  The 6 on each side are the same tests, and they fail on main's rulebook too: resolution's against main's newer Dash grant (#3275) ([status.md](../../../../docs/status.md)).

## Mistaken

- Nothing this run.
