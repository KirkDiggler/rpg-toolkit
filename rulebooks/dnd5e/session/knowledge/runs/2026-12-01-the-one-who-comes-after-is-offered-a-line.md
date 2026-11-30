# Run — 2026-12-01 — the front gate: the one who comes after is offered a line because someone was let through

Slice [rpg-project#1376](https://github.com/KirkDiggler/rpg-project/issues/1376) of story [rpg-project#989](https://github.com/KirkDiggler/rpg-project/issues/989). Base: `rpg-toolkit` `main` at [`179f07aa`](https://github.com/KirkDiggler/rpg-toolkit/commit/179f07aa).

## Shipped

- The session pins encounter `v0.277.0`; tidy moved nothing else — [rpg-project#1376](https://github.com/KirkDiggler/rpg-project/issues/1376).
- The site `testdata/the-front-gate-walk.yaml` gains the line `with-them` and two header entries, copied as the issue wrote them — [rpg-project#1376](https://github.com/KirkDiggler/rpg-project/issues/1376).
- Three tests in `front_gate_with_them_test.go`, each a top-level test; no production code changed — [rpg-project#1376](https://github.com/KirkDiggler/rpg-project/issues/1376).

## Decided

- Test 3 stops bob at the doorway inside the door, not one cell on, because alice stands at the cell one on — [rpg-project#1376](https://github.com/KirkDiggler/rpg-project/issues/1376).
- Test 3 has alice walk into the hall before bob walks up, so the yard cell bob needs is free — [rpg-project#1376](https://github.com/KirkDiggler/rpg-project/issues/1376).

## Found

- With no wait by anyone, both guards are `posted` when bob arrives (`admitting` returns on the turn), and bob's walk up is stopped by the hail from both — [rpg-project#1376](https://github.com/KirkDiggler/rpg-project/issues/1376).
- A guard that hears a claim that held admits the second claimant with no change to the machine; the line's own `success` is all it takes — [rpg-project#1376](https://github.com/KirkDiggler/rpg-project/issues/1376).
- With the encounter back at `v0.276.0` the site is refused at load: `line 150: field about not found in a noted: a noted takes topic, as` — [rpg-project#1376](https://github.com/KirkDiggler/rpg-project/issues/1376).

## Mistaken

none observed
