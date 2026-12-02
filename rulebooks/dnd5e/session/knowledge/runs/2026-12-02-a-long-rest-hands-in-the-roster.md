# Run — 2026-12-02 — a long rest hands the resolution the roster

Slice [rpg-project#1426](https://github.com/KirkDiggler/rpg-project/issues/1426) of story [rpg-project#989](https://github.com/KirkDiggler/rpg-project/issues/989). Base: `rpg-toolkit` `main` at [`c89be544`](https://github.com/KirkDiggler/rpg-toolkit/commit/c89be544).

## Shipped

- The first-admission long rest hands the run's other members to `resolution.LongRest` and saves every sheet it changed; Launch rests the party with each member beside the others and holds the newest record per character until the board is accepted — [rpg-project#1426](https://github.com/KirkDiggler/rpg-project/issues/1426).
- Two tests: a party relaunched over the cast a closed run left, and an equip by the member a cast is on — [rpg-project#1426](https://github.com/KirkDiggler/rpg-project/issues/1426).

## Decided

- Join hands the roster too, though a cast left on a sheet whose caster is absent cannot be repaired by it; the rule is one rule — [rpg-project#1426](https://github.com/KirkDiggler/rpg-project/issues/1426).
- No check in play changes a monster handed in as an other (offered dice are a player's), so monsters are left as they are — [facts comment on rpg-project#1426](https://github.com/KirkDiggler/rpg-project/issues/1426#issuecomment-7334871500).

## Found

- Before the fix, relaunching a party over a standing cast was refused: `launch: character "cleric": ... requires missing holder "alice"` — [rpg-project#1426](https://github.com/KirkDiggler/rpg-project/issues/1426).
- A caster cannot equip while her cast stands: `EquipInput` has no `Others`; reported as a gap — [gap comment](https://github.com/KirkDiggler/rpg-project/issues/1426#issuecomment-7334895938).
- A run that closes on its own clears its seats and departs nobody, so its casts stay on the sheets; the test stands a second manager with fresh seats for that — [rpg-project#1426](https://github.com/KirkDiggler/rpg-project/issues/1426).

## Mistaken

- none observed
