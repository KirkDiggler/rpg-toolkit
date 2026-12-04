# Run — 2026-12-05 — A thing gives a status that stays (rulebook)

Slice [rpg-project#1552](https://github.com/KirkDiggler/rpg-project/issues/1552) of story [rpg-project#1448](https://github.com/KirkDiggler/rpg-project/issues/1448). Base: `rpg-toolkit` `main` at [`6af5b160`](https://github.com/KirkDiggler/rpg-toolkit/commit/6af5b160).

## Shipped

- A `lets` entry writes `give: { status, until: { rounds }, defined }` beside `give: { heal }`; the words table gains `status`, `until`, `defined` and the place `until` with `rounds` — [rpg-project#1552](https://github.com/KirkDiggler/rpg-project/issues/1552).
- A given status is the give-only named ability `status` (ref `dnd5e:actions:status`), held as a `Grant` whose `Parameters` carry the id, the `until`, the block and the action; no new field on `kits.Word`, `kits.Value` or `kits.Grant` — [rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/1552#issuecomment-7421203914).
- `actions.EffectProfile` gains `Status *StatusGiving` (id, block as written, rounds), its third kind; `Validate` and `Clone` hold three kinds — [rpg-project#1552](https://github.com/KirkDiggler/rpg-project/issues/1552).

## Decided

- The block is compiled by `status.Compile` inside `features.GiveStatus`, and again when the sheet's grant is judged and described, so the stored sheet keeps the status inside the thing and is judged by the one compiler — [rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/1552#issuecomment-7421203914).
- `status.UntilRoundsMin` and `UntilRoundsMax` are new constants in `status/compile.go`, read by the status compiler and by the kit's table, because no constant for the 1 to 1000 range existed — [rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/1552#issuecomment-7421203914).
- `give.heal` is no longer `Required`: `heal` and `status` are a pair (`OrWord`), neither required alone, as `use` and `give` are — [rpg-project#1552](https://github.com/KirkDiggler/rpg-project/issues/1552).
- The description is the status table's say text of the status's changes (of its `when_given` for a status that holds nothing), then ", for N rounds" when `until` is written — [rpg-project#1552](https://github.com/KirkDiggler/rpg-project/issues/1552).
- `EffectProfile.Validate` says "exactly one thing: a heal, a condition or a status" with "none of them" or "more than one of them", true of all three kinds; the `Condition` sentences keep their words — [rpg-project#1552](https://github.com/KirkDiggler/rpg-project/issues/1552).
- `Definition.StatusOnUser` still reads only `Condition`: "already held" for a given status is the resolution's — [rpg-project#1552](https://github.com/KirkDiggler/rpg-project/issues/1552).
- The sentences about `with` on a `give`, an empty `give` and the words a `give` is written with are reworded to be true of both effects — [rpg-project#1552](https://github.com/KirkDiggler/rpg-project/issues/1552).
- `targetKindForRef` answers self for the status ref, as for heal — [rpg-project#1552](https://github.com/KirkDiggler/rpg-project/issues/1552).

## Found

- The Design's tonic block writes `ability: str`, which the status compiler refuses; the word is `strength` — [gap comment](https://github.com/KirkDiggler/rpg-project/issues/1552#issuecomment-7421206633).
- `resolution/effect.go:54` refuses an effect with neither a heal nor a condition ("has no supported body"), so a given status is not yet run — [rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/1552#issuecomment-7421203914).
- `session/selector_projection.go:46` carries `EffectProfile`; its guard will need `EffectProfile.Status` classified when session takes this version — [rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/1552#issuecomment-7421203914).
- `kits/uses_test.go` also pinned the last row of the words list, which F7 did not name — [rpg-project#1552](https://github.com/KirkDiggler/rpg-project/issues/1552).

## Mistaken

- The first pass renamed the `Condition` sentences to "effect condition"; existing tests pin "effect status is invalid" for them, so they were put back — [rpg-project#1552](https://github.com/KirkDiggler/rpg-project/issues/1552).
