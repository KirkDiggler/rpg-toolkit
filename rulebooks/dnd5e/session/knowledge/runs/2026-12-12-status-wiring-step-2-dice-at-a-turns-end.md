# Run — 2026-12-12 — status wiring step 2, dice at a turn's end

Slice [rpg-project#1741](https://github.com/KirkDiggler/rpg-project/issues/1741) of story [rpg-project#1670](https://github.com/KirkDiggler/rpg-project/issues/1670). Base: `rpg-toolkit` `main` at [`6e44c0262`](https://github.com/KirkDiggler/rpg-toolkit/commit/6e44c0262).

One line per entry. Every line ends with a link.

## Shipped

- The session pins `rulebooks/dnd5e` v0.307.0 and `rulebooks/dnd5e/resolution` v0.105.1; only those two requires move — [commit 904b169ad](https://github.com/KirkDiggler/rpg-toolkit/commit/904b169ad).
- A turn's end is handed the session's dice, so a status that asks its holder for a save at each turn's end is rolled and its ending told — [commit cfa396381](https://github.com/KirkDiggler/rpg-toolkit/commit/cfa396381).
- A played run proves a hit that wakes (`ends_on: damaged`) and a miss that ends nothing, with no production change — [commit d0292e292](https://github.com/KirkDiggler/rpg-toolkit/commit/d0292e292).
- A played run proves a save asked on a hit (`save_when: { on: damaged }`) ends on a failing die with reason `save_failed` and stays held on a passing one, with no production change — [rpg-project#1741](https://github.com/KirkDiggler/rpg-project/issues/1741).

## Decided

- A failed die at a turn's end is not read from the seam's kept error: it comes back as the resolution's error, as it does for a strike, because the strike's seam is also never inspected — [rpg-project#1741](https://github.com/KirkDiggler/rpg-project/issues/1741).
- The four cases share one small site, `a-turns-end-is-handed-dice-walk.yaml`, with a sparrer that starts the fight and strikes, because the landing-ended site's guard refuses a swing as a stale declaration — [rpg-project#1741](https://github.com/KirkDiggler/rpg-project/issues/1741).

## Found

- Carol, walked behind the corner wall before the fight starts, is not on the fight's clock: she has no turn, so her own Frightened is never rolled in the examples — [rpg-project#1741](https://github.com/KirkDiggler/rpg-project/issues/1741).
- A giving is told to a member who saw it given: alice and bob are handed carol's Frightened giving when she speaks in sight, and carol is handed none of alice's — [rpg-project#1741](https://github.com/KirkDiggler/rpg-project/issues/1741).
- Before the change the turn's end fails with `endturn: end turn "alice": announce: announce: resolution: no roller: a turn end asks "alice" for a Wisdom saving throw and the boundary was given no roller` — [rpg-project#1741](https://github.com/KirkDiggler/rpg-project/issues/1741).

## Mistaken

- A `cd /` slipped into the first pin command against the builder's instructions and the permission check refused it; the command was rerun with `env -C` — [rpg-project#1741](https://github.com/KirkDiggler/rpg-project/issues/1741).
