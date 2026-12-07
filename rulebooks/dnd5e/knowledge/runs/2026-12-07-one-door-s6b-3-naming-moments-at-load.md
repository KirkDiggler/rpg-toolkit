# Run — 2026-12-07 — The site check knows a sender's naming moments; a landing's trace only where it explains (encounter, dungeonspec)

Slice S6b part 3 of the one-door plan, story [rpg-project#1583](https://github.com/KirkDiggler/rpg-project/issues/1583), slice issue [rpg-project#1593](https://github.com/KirkDiggler/rpg-project/issues/1593). Base: `rpg-toolkit` `main` at `f19383da` (encounter `v0.331.0`).

## Shipped

- The site-load guard check and the public `CheckBehaviors` read the senders' naming moments, from the one set bind reads (`SenderSet.namingMoments()`): a step on a sender's naming moment guarded by `noted:` loads through `LoadWith` and binds; plain `Load` keeps the old refusal. `encounter.GuardWordsRefusalWith`, `GuardWordsInput`, `IsWorldBeat`; `dungeonspec.guardWordsWithSenders`, run after the compile builds the senders. The refusal for a moment that names nobody lists the senders' naming moments when senders are in play.
- `CheckBehaviors` judged state and role outcomes with no naming set; it now passes the senders'.
- A landing's record-only trace: a creature with NO routine gets none; a creature WITH a routine gets one on every landing. A picking moment says `answered`, `no_open_row` or `no_step_picked` as before; a moment that cannot pick says he was told it and whether a step fired: `stepped` or `no_step`. The trace names the moment and who it is about. `LandOutput` is unchanged.
- Every recipe definition is judged at the compile whether or not anything uses it (`checkStatedUnplaced`), with the senders given: everything decode defers (a beat that is no world beat) is judged there. An unused definition with a typo'd bare step, which loaded silently on main, is refused too. A sequence's body is placed with its items and parameters, so an unused one is still judged where it is used (not in this pass).

- The same hole in the dialect's own outcome checks (`stateOutcomesOf`, `stateStatusOf`): a state entered on a sender's naming moment may give a note about, or a status to, the one named in an authored file. Decode leaves a beat that is no world beat alone; `outcomesWithSenders` judges every definition's outcomes (used or not) once the senders are built, and the lowering keeps the outcome with the senders' naming set. The sentence lists the senders' naming moments.
- A routine that reads a sender's moment but states no list of its own is deferred at decode and judged whole at the compile (`readsSenderBeat`); a typo is still refused there.
- The read-back says a `noted:` guard on a sender's naming moment about the one the moment names (the sender's `About`, or "the one `<moment>` is about"), not "nobody".
- Follow-ups: a number name is matched exactly (`Pot` is not `pot`); `play` in an authored stated list or bundle is refused in the dialect's sentence before the sender sees it; an unused WORLD bundle is judged by the world's rules like an unused stated one (a `number` row refused; a `noted` row is judged where the bundle is used, since naming depends on the moment that picks the list).

## Decided

- At decode the senders are not known, so the guard check there judges only the world's beats; every other beat is judged at the compile with the senders. The result is the same refusal at the same path.
- `no_routine` is not a trace result any more (it is not written).
- THE TRACE RULE, the lead's correction: the first cut also dropped the trace for a creature with a routine on a moment that cannot pick, which was wrong. The measured noise was the trace for a creature with no routine (eight entries per guard per hand). A routine'd guard's traces on `sat`, `caught` and `dealing` are the author's evidence of what he was told, and four merged session tests read them as their only evidence. The rule matches the plan's B9 except for the machine-less case.

## Found

- The dialect's own outcome checks refused a state outcome entered on a sender's naming moment at decode, the same hole one layer up; fixed in this slice.
- A guard with no routine got eight traces a hand, each saying only `no_routine`, saved with every verb (measured by the session builder).

## Mistaken

- Deferring a routine that reads a non-world beat at decode left a faction default no placement inherits, and an unused definition, never judged: a typo (`on: herd`) loaded under `Load` and `LoadWith`. What let it through: the deferral had no matching judge for what nobody places; the compile only lowered placements, and the unused pass only looked at definitions with a stated list. The unused pass now judges every recipe definition, so anything decode defers is judged.
