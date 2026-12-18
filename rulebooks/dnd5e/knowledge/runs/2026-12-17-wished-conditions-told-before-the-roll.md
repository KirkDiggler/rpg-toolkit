# Run — 2026-12-17 — The wished conditions are played for what is told before a roll

Slice [rpg-project#1866](https://github.com/KirkDiggler/rpg-project/issues/1866) of [rpg-project#1859](https://github.com/KirkDiggler/rpg-project/issues/1859), following [rpg-project#1860](https://github.com/KirkDiggler/rpg-project/issues/1860). Base: `rpg-toolkit` `main` at [`4a852876275b6558bfa74df2b8d302e1f54de619`](https://github.com/KirkDiggler/rpg-toolkit/commit/4a852876275b6558bfa74df2b8d302e1f54de619).

## Shipped

- `Example_wishedDodging` and `Example_wishedRecklessAttack` now also play what is told before an attack: through `conditions.AssessTargetHeldEffects` (what an attacker is told about the holder) and `conditions.AssessActionEffects` (what the holder is told about its own attack). Each line gives both answers, by hand and wished, and the `// Output:` pins each difference as it is today — [rpg-project#1866](https://github.com/KirkDiggler/rpg-project/issues/1866).
- The telling frame is this world's frame with no holding details, as `resolution/frame.go:informationFrame` builds it; the control is Reckless Attack's wished definition, told an applying row for its holder's own melee attack — [rpg-project#1866](https://github.com/KirkDiggler/rpg-project/issues/1866).

## Found

- Dodging, told before attacking the holder: "by hand [Dodging applies: Disadvantage on the attack roll], wished [Configured effects depends: The target holds configured effects whose details are not known.] [Configured effects depends: The target holds configured effects whose details are not known.]" — two rows, one for each record the holder holds (the coordinator's and the recipient's), neither named Dodging — [rpg-project#1866](https://github.com/KirkDiggler/rpg-project/issues/1866).
- Dodging, the holder told before its own attack: "by hand nothing, wished [Dodging does_not_apply: Advantage on matching saving throws.]" — [rpg-project#1866](https://github.com/KirkDiggler/rpg-project/issues/1866).
- Reckless Attack, told before attacking the holder: "by hand [Reckless Attack applies: Advantage on the attack roll], wished [Configured effects depends: The target holds configured effects whose details are not known.] [Configured effects depends: The target holds configured effects whose details are not known.]" — [rpg-project#1866](https://github.com/KirkDiggler/rpg-project/issues/1866).
- Reckless Attack, the holder told before its own melee attack: "by hand [Reckless Attack applies: Advantage on the attack roll], wished [Reckless Attack applies: Advantage]" — the same state, but a different benefit line — [rpg-project#1866](https://github.com/KirkDiggler/rpg-project/issues/1866).

## Mistaken

- None observed — [rpg-project#1866](https://github.com/KirkDiggler/rpg-project/issues/1866).
