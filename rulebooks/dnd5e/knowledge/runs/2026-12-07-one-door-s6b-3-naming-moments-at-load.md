# Run — 2026-12-07 — The site check knows a sender's naming moments; a landing's trace only where it explains (encounter, dungeonspec)

Slice S6b part 3 of the one-door plan, story [rpg-project#1583](https://github.com/KirkDiggler/rpg-project/issues/1583), slice issue [rpg-project#1593](https://github.com/KirkDiggler/rpg-project/issues/1593). Base: `rpg-toolkit` `main` at `f19383da` (encounter `v0.331.0`).

## Shipped

- The site-load guard check and the public `CheckBehaviors` read the senders' naming moments, from the one set bind reads (`SenderSet.namingMoments()`): a step on a sender's naming moment guarded by `noted:` loads through `LoadWith` and binds; plain `Load` keeps the old refusal. `encounter.GuardWordsRefusalWith`, `GuardWordsInput`, `IsWorldBeat`; `dungeonspec.guardWordsWithSenders`, run after the compile builds the senders. The refusal for a moment that names nobody lists the senders' naming moments when senders are in play.
- `CheckBehaviors` judged state and role outcomes with no naming set; it now passes the senders'.
- A landing writes its record-only trace only where it explains something: no routine, none; a moment that cannot pick, none (a state change it causes writes its own state beat); a picking moment on a creature with a routine, `answered`, `no_open_row` or `no_step_picked` as before. `LandOutput` is unchanged.

## Decided

- At decode the senders are not known, so the guard check there judges only the world's beats; every other beat is judged at the compile with the senders. The result is the same refusal at the same path.
- `no_routine` is not a trace result any more (it is not written).

## Found

- The dialect's own outcome checks (`stateOutcomesOf`, `stateStatusOf`) refuse a state outcome entered on a sender's naming moment at decode, the same hole one layer up. Not fixed here.
- A guard with no routine got eight traces a hand, each saying only `no_routine`, saved with every verb (measured by the session builder).

## Mistaken

- None this run.
