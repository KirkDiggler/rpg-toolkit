# Run — 2026-12-30 — classes to level 3: one-answer review minors

Follow-up to [rpg-toolkit#3157](https://github.com/KirkDiggler/rpg-toolkit/pull/3157) of story [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949). Base: `rpg-toolkit` `main` at [`66f16c4e6`](https://github.com/KirkDiggler/rpg-toolkit/commit/66f16c4e6).

## Shipped

- `TestAPaladinIsRefusedASecondFightingStyle`: five orders refused through `Advance`, with nothing saved. See [rpg-toolkit#3164](https://github.com/KirkDiggler/rpg-toolkit/pull/3164).
- `TestTheRefusalCountsEveryAnswer` pins the "(3 answers)" count. See [rpg-toolkit#3164](https://github.com/KirkDiggler/rpg-toolkit/pull/3164).
- `chosenFightingStyle`'s doc, and two test comments, now state the facts as they stand. See [rpg-toolkit#3164](https://github.com/KirkDiggler/rpg-toolkit/pull/3164).

## Decided

- Each case checks that no `fighting_style_*` status is held by scanning the held ids for that prefix, so an unoffered style would be caught as well as the offered ones. See [rpg-toolkit#3164](https://github.com/KirkDiggler/rpg-toolkit/pull/3164).
- Per-requirement summing (finding 4) is left to rpg-toolkit#3160, as the lead directed. See [rpg-toolkit#3160](https://github.com/KirkDiggler/rpg-toolkit/issues/3160).

## Found

- With the count hard-coded to 2, `TestTheRefusalCountsEveryAnswer` fails. With the duplicate check dropped from `Validate`, the paladin test fails at "defense, then dueling". See [rpg-toolkit#3164](https://github.com/KirkDiggler/rpg-toolkit/pull/3164).

## Mistaken

- #3157's test comment named the high elf's language as an id-less race choice. It carries `HighElfLanguage`. The review caught it. See [rpg-toolkit#3157](https://github.com/KirkDiggler/rpg-toolkit/pull/3157#discussion_r5101741073).
- #3156's `chosenFightingStyle` doc was correct when written and became stale when #3157 merged. The two PRs were built in parallel, and nothing rechecked one against the other. See [rpg-toolkit#3157](https://github.com/KirkDiggler/rpg-toolkit/pull/3157#discussion_r5101741042).
