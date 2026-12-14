# Run — 2026-12-15 — What the rules say about a count reaches the caller

[rpg-project#1791](https://github.com/KirkDiggler/rpg-project/issues/1791), part of [rpg-project#1670](https://github.com/KirkDiggler/rpg-project/issues/1670). Base: `rpg-toolkit` `main` at `072f4822d09398b480d87e6d09cf55280b76b031`.

## Shipped

- `Output.StatusRoundCountChanges` carries ordered `StatusRoundCountChange` facts from the shared resolver. `Lapse.CountName` and `Lapse.Cause` reach the rules; lapse endings still appear only on `BoundaryOutcome.Ended`.

## Decided

- What the rules say about a count rides `Output` to the caller for every interaction. The giving outcome alone would miss a condition delivered by a cast or item use; the caller subscribing is not an option because it never sees the bus. `Output` is where resolution already hands up what it heard and only the caller can act on it — [rpg-project#1791](https://github.com/KirkDiggler/rpg-project/issues/1791).
- Named, caused, and legacy lapses all keep the existing single ending on `BoundaryOutcome.Ended`; there is no duplicate on `Output.Ended` — [rpg-project#1791](https://github.com/KirkDiggler/rpg-project/issues/1791).

## Found

- `again: ignored`: a fresh held coffee is heard; giving the same application while it is held is not heard and runs no acts.
- `again: starts over`: a fresh held coffee is heard; giving the same application while it is held replays its `when_given` acts, but applies no condition and is not heard.
- Coffee that holds nothing: its `when_given` acts run with no condition applied, so neither cup is heard.
- The rules pin alone moved `rulebooks/dnd5e` from v0.307.0 to v0.314.0 and updated its two checksums, with no failing tests.
- Session's announcer passes the boundary's original output into `land`. `session/land.go` substitutes only local `saved` and `ended` lists from `BoundaryOutcome`; any count change is still on `out.StatusRoundCountChanges`, not on the boundary outcome. Session does not yet act on that field.

## Mistaken

- The first test fixture used `words` without the required fade; the corrected fixture uses a heal to prove the acts ran independently of count announcements.
