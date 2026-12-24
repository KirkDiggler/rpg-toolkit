# Statuses are data: where the wave stands

This page was read off the pushed heads on 2026-12-24
(`git log origin/main..origin/feat/<branch>`). It records state only.
- The plans are `plan.md` (tasks 1–7), `courier-plan.md` (R1–R13) and
  `session-plan.md` (C0–C4, S1–S7, M1–M6, A1, and session's pieces
  P0–P9).
- Nothing in the wave is merged. Each module develops on its providers'
  pushed commits.

## By module

| module | branch (head) | PR | built | left |
|---|---|---|---|---|
| design and plans | `idea/statuses-are-data` | #3134 (draft) | design, plan, courier plan, session plan with the parallel split | `implementation.md` after the walk |
| leaf `mechanics/effects` | `feat/effects-leaf` (`939b2e83`) | #3135 (draft) | task 1: the leaf, pools, `HearAt`/`AskAt`, `Ending.Why`, resources sized by the giving | task 7's deletion of the legacy API |
| root `rulebooks/dnd5e` | `feat/status-kinds` (`776956e2`) | #3136 (draft) | tasks 2–3; task 4's data (all families, `concentrating`, `spell_lasting`); C0; C1–C2 (merged from `status-creation`); C3–C4 and M4, statuses given beside conditions (merged from `status-features`: `77ddfe20`, `d90ceb81`, `694ea9b3`); M1 `SheetFacts()` (`6bdb92a7`); M2 (`ReadSheet` with armor class, `ReadWield`, `View`, `RulebookSheet`, `5143bf48`); M3 `HeldStatusView`; `Game.Has` | **M5** (the flip), M6 (delete `conditions` and the old readers) |
| `resolution` | `feat/resolution-status-facts` (`65183901`) | #3137 (draft) | R1–R12 on the statuses path, including R6/R7 (`fd4bac01`), R8 (`81fde8c2`), R9 (`5b086d03`, casts `f6fece63`), R12 (`4749fafe`); the interim path rule (`0d09efb0`); **W0** (`9d131600`, `TestWalkSuite`) | courier-giving's last commit (`894e1227`) being merged; R13 (delete the legacy path) |
| `encounter` | `feat/encounter-sighting-given` (`9f7158bd`) | #3138 (draft) | `ConditionKey.Given` | its shape is being reworked; then session pins it (P4) |
| `session` | `feat/session-statuses` (`f0d6ca92`) | none | S1, the game per verb (`2b39af89`); rulebook givings by id; the new selector fields | P0 (pins, `StatusesLive`) first, then P1–P9 in parallel (`session-plan.md`); S7 last |
| rpg-api | none | none | none | a pin bump; A1 (the status rows on the wire) |

Notes:
- `feat/status-creation`, `feat/status-features`, the `port-*` branches
  and the `courier-*` branches are merged into the heads above. They are
  done, not separate work.
- `feat/status-features-c3` is reference only and will never be merged.
- `feat/courier-giving-fixes` (`e4374f34`) is not in the spine. R29's
  path rule appears to supersede it, but that should be confirmed before
  the branch is dropped.

## Waiting on the operator

- **F1, F3, F4, F5 and F6** stay open (`session-plan.md`, "For the
  operator to rule"). F6's default is built: a site status read out of
  play fails the sheet's load, naming the status.
- **Taken on his behalf:** R10–R37 in `design.md`'s table, including F2
  (R26) and the decisions since the last pass (R29–R37). Each is his to
  overturn on rpg-project#1932.
- **Still open in `design.md`:** time outside a fight,
  `turns_halve_when_given`, a frenzy given again, radiant against Undead
  Fortitude, and the runtime/stored split.

## The next two milestones

W0 is done: `TestWalkSuite` in resolution, a created dueling fighter
striking the catalog skeleton on statuses.

**1. The flip** (root M5: creatures stop being given conditions). The
checklist, with a test or command per line, is in `session-plan.md`,
"Before the flip commit". What is left:
- session: P0, then P1–P3, P5, P6, P8 and P9 merged into
  `feat/session-statuses`, with `TestALaunchedRunPlaysOnStatusesOnly`
  green;
- resolution: courier-giving merged; the spine pinned to the flip
  candidate and green;
- encounter: #3138's final shape (session's P4);
- root: the flip commit itself, with
  `TestNoCharacterIsCreatedHoldingAConditionBlob`,
  `TestNoCatalogMonsterHoldsATraitBlob` and
  `TestNothingGivenByAnAbilityIsACondition`, pinned together with
  session's removal of `StatusesLive`;
- rpg-api: builds on the flipped pins.

**2. W1, the first live walk on :3030.** Create a fighter in the web,
enter a site, and attack a skeleton beside you, with nobody leaving
reach.
- Still needs: the flip (above); rpg-api pinned to the flipped session;
  the stack up on :3030.
- A1 (rpg-api mapping the status rows) is optional for W1. Without it
  the sheet shows no statuses.
- Check before W1 whether the web's action menu reads the preview rows
  (session P5).
