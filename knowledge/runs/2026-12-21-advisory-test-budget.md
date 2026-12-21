# Run — 2026-12-21 — Advisory test timing

## Shipped

- The job summary reports the ten slowest top-level tests plus every over-target test, and timing alone never fails the job — [#3117](https://github.com/KirkDiggler/rpg-toolkit/pull/3117).

## Decided

- Keep the five-second target and flag performance debt above twice the target, because rerunning a passing suite costs more than a slight overrun. Keep command failures, timeouts and invalid configuration blocking — [#3117](https://github.com/KirkDiggler/rpg-toolkit/pull/3117).

## Found

- Two passing session tests took 10.13 and 10.10 seconds under race; the budget step failed after the 992-second suite passed — [session job](https://github.com/KirkDiggler/rpg-toolkit/actions/runs/50742850316/job/156581937108).

## Mistaken

- Doubling the hard threshold moved the boundary at which timing variability could block an unrelated change — [previous policy](https://github.com/KirkDiggler/rpg-toolkit/pull/2347).
