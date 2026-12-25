# Statuses are data: where the wave stands

This page was read off the pushed heads on 2026-12-24
(`git log origin/main..origin/feat/<branch>`; CI from `gh pr checks`). It
records state only.
- The plans are `plan.md` (tasks 1–7), `courier-plan.md` (R1–R13) and
  `session-plan.md` (C0–C4, M1–M6, session's pieces P0–P9, A1).
- Nothing in the wave is merged. Each module develops on its providers'
  pushed commits.

## By module

| module | branch (head) | PR | CI | built | left |
|---|---|---|---|---|---|
| design and plans | `idea/statuses-are-data` | #3134 (draft) | | design (rulings R1–R49), plan, courier plan, session plan | `implementation.md` after the walk |
| leaf `mechanics/effects` | `feat/effects-leaf` (`939b2e83`) | #3135 (draft) | pass | task 1: the leaf, pools, `HearAt`/`AskAt`, `Ending.Why`, resources sized by the giving | task 7: delete the legacy API |
| root `rulebooks/dnd5e` | `feat/status-kinds` (`4677cfd0`) | #3136 (draft) | pass | tasks 2–3; task 4's data; C0–C4; M1–M4 (statuses given beside conditions); `ReadSheet`, `ReadWield`, `View`, `RulebookSheet`, `Game.Has`; `spell_lasting`; `GivenKey` (`7f15f294`); `concentrating` names its spell (`4677cfd0`) | **M5, the flip**, trialled on `feat/status-flip` (still at `4677cfd0`, no flip commit yet); then M6 (delete `conditions` and the old readers) |
| `resolution` | `feat/resolution-status-facts` (`a6d53c54`) | #3137 (draft) | pass | R1–R12 on the statuses path; the interim path rule and its exported form for hosts (`a6d53c54`); W0 (`TestWalkSuite`). Since the last pass: every roll part sourced (`99f5a7ff`); a chooser on every door, with no chooser meaning pause (`4712ca4c`, `8ae9a113`); checks, saves and casts' saves pause at an offer (`2cfac16f`); concentration in the record (`0131d378`); tests on current encounter (`1b7069ba`) | Undead Fortitude and bystander-save tests (flip checklist lines 9 and 11); R13, delete the legacy path |
| `encounter` | `feat/encounter-sighting-given` (`fae711cd`) | #3138 (draft) | pass | `SeenCondition` rows: the key plus what it was given with, beside the key (R38) | review |
| `session` | `feat/session-statuses` (`31f308ab`) | #3139 (draft) | 11 pass, 1 pending | S1 and P0–P9, all merged: the `StatusesLive` switch (off by default); site statuses as statuses; the activation link; sheets read through `readsStatuses` (one system per sheet, R46); the sighting's `Given`; the preview's status rows on the wire; statuses offers paused and answered; NPCs minted holding statuses; a cast's concentration from statuses; the first statuses attack recorded (`e32c0b61`). The wield reader is **not** wired (R49) | P9's skipped follow-ups (concentration breaks, areas, `d98c7da0`); fixtures that build creatures by hand; the switch's removal at the flip; S7 |
| rpg-api | none | none | | none | a pin bump to the flip pair; A1 (the status rows on the wire) |

## Waiting on the operator

- **Open calls:** F1, F3, F4, F5 and F6 (`session-plan.md`, "For the
  operator to rule"). F6's default is built: a site status read out of
  play fails that sheet's load, naming the status.
- **New Open items in `design.md`:**
  - the statuses path refuses to open a sight-obscuring area, so darkness
    on statuses needs its own decision;
  - a template monster carries none of its base's statuses;
  - dungeon content cannot give a monster statuses at placement;
  - "written, then failed" at a refused record (tech debt, not this
    wave);
  - session fixtures that build creatures by hand hold neither system.
- **Taken on his behalf:** R10–R49 in `design.md`, each his to overturn
  on rpg-project#1932.

## The next two milestones

W0 is done: `TestWalkSuite` in resolution. The first statuses attack
through session is recorded too: `TestALaunchedRunPlaysOnStatusesOnly`.

**1. The flip** (root M5, on `feat/status-flip` first). The checklist in
`session-plan.md` ("Before the flip commit") marks each line met or not
met. **Not met:**
- the flip commit and its three tests (lines 1 and 3);
- an Undead Fortitude test (line 9);
- a finalized character's opportunity attack, and the bystander save and
  check test plus the one listener table (lines 10 and 11, partly met);
- P9's skipped follow-ups (line 13);
- hand-built session fixtures (line 14);
- `TestTheGameIsAlwaysPassed` and the switch's removal, pinned together
  with the flip (line 15);
- rpg-api on the flip pair (line 17).

**2. W1, the first live walk on :3030.** Create a fighter in the web,
enter a site, and attack a skeleton beside you.
- Needs: the flip (above), rpg-api pinned to the flip pair, and the
  stack on :3030.
- A1 is optional; without it the sheet shows no statuses.
- Darkness or any sight-obscuring area must stay out of the walk's site
  until it is decided.
