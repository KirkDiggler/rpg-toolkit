# Run — 2026-12-03 — A creature starts the run holding a thing

Slice [rpg-project#1494](https://github.com/KirkDiggler/rpg-project/issues/1494) of story [rpg-project#1448](https://github.com/KirkDiggler/rpg-project/issues/1448). Base: `rpg-toolkit` `main` at `7d61753a` (encounter `v0.299.0`).

## Shipped

- A monster binding's `holds:` also takes a holdable prop's id; the creature holds it from the first moment, in its hands, on no map, with no beat — [rpg-project#1494](https://github.com/KirkDiggler/rpg-project/issues/1494).
- `MonsterPlacement.HoldsProps`, `MemberInput.HoldsProps`, `JoinInput.HoldsProps`; the grammar's five refusals; the read-back sentence — [rpg-project#1494](https://github.com/KirkDiggler/rpg-project/issues/1494).

## Decided

- The thing is written as the two facts a pick-up writes (`held:` and `holds:prop:`, cause "authored"), so every reader of holding sees it with no change — [rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/1494).
- A creature held in reserve (`arrives:`) has its things seeded at construction too, so they do not lie on the floor meanwhile — [rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/1494).
- A party member's `HoldsProps` is refused (`ErrBadMember`); a party member's starting things are not this slice — [rpg-project#1494](https://github.com/KirkDiggler/rpg-project/issues/1494).

## Found

- The session's launch must copy `MonsterPlacement.HoldsProps` into `MemberInput.HoldsProps` (`session/launch.go`, outside this module); until then a live run does not show the starting hold — [rpg-project#1494](https://github.com/KirkDiggler/rpg-project/issues/1494).
- `castleContentHash` moves because the reflection-based hash walks the new compiled field, though the castle's file and picture are unchanged — [rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/1494).

## Mistaken

- A mutation scratch copy was first restored with `git checkout`, which removed the change under test; it was re-copied from the worktree before the next mutation.
