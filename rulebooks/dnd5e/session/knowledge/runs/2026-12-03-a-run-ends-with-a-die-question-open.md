# Run — 2026-12-03 — a run ends, or a member leaves, with a die question open

Slice [rpg-project#1434](https://github.com/KirkDiggler/rpg-project/issues/1434) of story [rpg-project#989](https://github.com/KirkDiggler/rpg-project/issues/989). Base: `rpg-toolkit` `main` at [`6744b781`](https://github.com/KirkDiggler/rpg-toolkit/commit/6744b781).

## Shipped

- The session pins encounter `v0.291.1` (was `v0.285.0`); tidy moved only that line of `go.mod` and its two lines of `go.sum` — [rpg-project#1434](https://github.com/KirkDiggler/rpg-project/issues/1434).
- Two tests in `run_ends_with_question_test.go`, each on a real Guidance cast through the Cast door: an ending while a question is open, and the asked member leaving while asked — [rpg-project#1434](https://github.com/KirkDiggler/rpg-project/issues/1434).

## Decided

- The session's code does not change: the encounter closes its own questions at an ending, and a non-last member's Exit is withdrawn by this module's commit pass already — [facts comment](https://github.com/KirkDiggler/rpg-project/issues/1434#issuecomment-7335889012).
- A guard that closes check windows on the ledger when the run has closed was tried and not shipped: it saves a closed run that cannot be loaded — [gap comment](https://github.com/KirkDiggler/rpg-project/issues/1434#issuecomment-7335947396).
- The last member leaving while asked leaves this slice and waits for the encounter's own slice — [amendment](https://github.com/KirkDiggler/rpg-project/issues/1434#issuecomment-7335959314).

## Found

- At the old pin an ending while a question is open fails the move with `move: encounter closed`; at `v0.291.1` it succeeds — [facts comment](https://github.com/KirkDiggler/rpg-project/issues/1434#issuecomment-7335889012).
- The asked member's Exit passes at both pins, because the commit pass finds the leaver no longer a member and withdraws the window before the save — [facts comment](https://github.com/KirkDiggler/rpg-project/issues/1434#issuecomment-7335889012).
- The last member's Exit with a question open fails `exit: encounter closed` at both pins; the saved form of a closed run with that record fails to load: `roll window 16 asks "alice" who is not in the run` — [gap comment](https://github.com/KirkDiggler/rpg-project/issues/1434#issuecomment-7335947396).
- The suite at `v0.291.1` passes whole, the gate of three and the three `check_roster_test.go` scenes unedited — [facts comment](https://github.com/KirkDiggler/rpg-project/issues/1434#issuecomment-7335889012).

## Mistaken

- `exit: encounter closed` for the last member's Exit was first read as the session's to fix; saving the run with a guard showed the stored form could not load, so the guard was dropped — [gap comment](https://github.com/KirkDiggler/rpg-project/issues/1434#issuecomment-7335947396).
