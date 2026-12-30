# Run — 2026-12-30 — classes to level 3 s15: a price may bank movement

Slice [rpg-project#1985](https://github.com/KirkDiggler/rpg-project/issues/1985) of story [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949). Base: `rpg-toolkit` `main` at [`ebbb7b193`](https://github.com/KirkDiggler/rpg-toolkit/commit/ebbb7b193).

## Shipped

- `Definition.OnlyItsPrice` is now "no profile, and a cost that gives a turn slot or banks capacity". The refusal reads "…or give a turn slot or capacity as its price". See [rpg-toolkit#3182](https://github.com/KirkDiggler/rpg-toolkit/pull/3182).
- `combat.GrantedWords` says banked capacity after the slots: "30 feet of movement", and every other capacity as a count. See [rpg-toolkit#3182](https://github.com/KirkDiggler/rpg-toolkit/pull/3182).
- Step of the Wind describes `dash` (a bonus action and 1 ki, banking its owner's speed, no profile) and `disengage`. See [rpg-toolkit#3182](https://github.com/KirkDiggler/rpg-toolkit/pull/3182).

## Decided

- "An owner with no speed is refused" is read as: `Options` errors, so the sheet shows one unusable row naming the error and Disengage is not listed without Dash. Listing Disengage alone would hide that Dash is missing. See [rpg-project#1985 rests-on](https://github.com/KirkDiggler/rpg-project/issues/1985#issuecomment-8236968881).
- The owner's speed is read through a one-method interface (`GetSpeed() int`) local to `features`, because the sheet already answers it and no wider interface was needed. See [rpg-toolkit#3182](https://github.com/KirkDiggler/rpg-toolkit/pull/3182).
- Capacity words follow `CapacityTypes` order, so that two grants in one price read the same every time. See [rpg-toolkit#3182](https://github.com/KirkDiggler/rpg-toolkit/pull/3182).

## Found

- Every "Rests on" fact still held at today's main after rpg-toolkit#3169; only line numbers moved (`GetSpeed` is now `character/character.go:307`, `describeGrantedCapacity` `:681`). See [rpg-project#1985 rests-on](https://github.com/KirkDiggler/rpg-project/issues/1985#issuecomment-8236968881).
- The movement can be shown banked at the rulebook level without s15b: the `combat.Pay` that charges the ki also banks `Grants`. See [rpg-toolkit#3182](https://github.com/KirkDiggler/rpg-toolkit/pull/3182).
- Resolution pins `v0.335.1` and session pins `v0.335.0`, below s13's `v0.336.1`, so no release runs any Step of the Wind option until those modules re-pin. See [rpg-project#1985 rests-on](https://github.com/KirkDiggler/rpg-project/issues/1985#issuecomment-8236968881).
- The existing test case "a cost that gives only capacity is refused" pinned the old rule. It became "a cost that only spends capacity", which is still refused. See [rpg-toolkit#3182](https://github.com/KirkDiggler/rpg-toolkit/pull/3182).

## Mistaken

- My first batch of test edits matched an assertion that a Rage test also uses, so the script stopped partway. I re-ran the rest with an anchor unique to the Step of the Wind test. See [rpg-toolkit#3182](https://github.com/KirkDiggler/rpg-toolkit/pull/3182).
