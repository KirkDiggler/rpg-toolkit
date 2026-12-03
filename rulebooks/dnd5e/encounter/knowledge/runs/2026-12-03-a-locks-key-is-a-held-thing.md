# Run — 2026-12-03 — a lock's key is a held thing, and the scene answers for it

Slice [rpg-project#1492](https://github.com/KirkDiggler/rpg-project/issues/1492) of story [rpg-project#1448](https://github.com/KirkDiggler/rpg-project/issues/1448). Base: `rpg-toolkit` `main` at [`04195d11`](https://github.com/KirkDiggler/rpg-toolkit/commit/04195d11).

One line per entry.

## Shipped

- A lock's key way `{ key: <id> }` names a holdable prop of the site; a custom item, a prop that is not holdable and an unknown id are each refused at the key's path with a sentence — [rpg-project#1492](https://github.com/KirkDiggler/rpg-project/issues/1492).
- `(*Encounter).HeldKeyFor(member, door) (HeldKey, bool)` answers the first key of the door's lock, in written order, the member holds now (the fold `TriggerHolds` reads), with the prop's own label; no host and no sheet — [Rests on, F3](https://github.com/KirkDiggler/rpg-project/issues/1492#issuecomment-7369038734).
- `Unlock` told a key is honoured only when the actor holds that prop: otherwise it is refused naming the member and the key and writes nothing; opening does not use the key up — [rpg-project#1492](https://github.com/KirkDiggler/rpg-project/issues/1492).
- A door is refused at build when its key names no prop of the field or one nobody can pick up — [Rests on, F2](https://github.com/KirkDiggler/rpg-project/issues/1492#issuecomment-7369038734).

## Decided

- The held-key check comes after the key way's shape refusals (a miss, a total, a calculation), so those sentences stand and a member who does not hold the key is told so only once the way itself is well formed — [Rests on, F4](https://github.com/KirkDiggler/rpg-project/issues/1492#issuecomment-7369038734).
- `HeldKey{Key, Label}` and not a bare string, because the scene node's label is already on the running encounter (`PropPresentation.Label`) and a host can say "You unlock it with the Brass key" — [Rests on, F5](https://github.com/KirkDiggler/rpg-project/issues/1492#issuecomment-7369038734).
- The read-back says "holding the key `brass-key` (Brass key): whoever holds it opens the door with no roll", the label when the scene node has one — [rpg-project#1492](https://github.com/KirkDiggler/rpg-project/issues/1492).
- The new small site is `castletest/testdata/a-locks-key-is-held-site.yaml`, and the two refusals about a key that is not a lock's still read the row-gives-a-thing site, because they need a line and a concealment and refuse before any id is read — [Rests on, F4](https://github.com/KirkDiggler/rpg-project/issues/1492#issuecomment-7369038734).

## Found

- The v2 dialect never had a key (its grammar knew no custom items); it now names its placed props, so it can — `dungeonspec/validate.go`.
- No pin moved: the castle has no key way, no compiled field was added, and `castleContentHash` and every picture pass unedited — [Rests on, F6](https://github.com/KirkDiggler/rpg-project/issues/1492#issuecomment-7369038734).

## Mistaken

- none observed
