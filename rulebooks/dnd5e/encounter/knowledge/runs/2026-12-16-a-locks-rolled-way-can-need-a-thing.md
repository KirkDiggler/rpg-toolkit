# Run — 2026-12-16 — keep cast S4 a lock's rolled way can need a thing carried

Slice [rpg-project#1812](https://github.com/KirkDiggler/rpg-project/issues/1812) of story [rpg-project#1531](https://github.com/KirkDiggler/rpg-project/issues/1531). Base: `rpg-toolkit` `main` at [`dcc69da2d`](https://github.com/KirkDiggler/rpg-toolkit/commit/dcc69da2d).

One line per entry.

## Shipped

- `CheckApproach.Needs`: a rolled way names a holdable prop the one rolling must hold to try it; a site writes `{ ability: dex, dc: 13, needs: lockpicks }` — [rpg-project#1812](https://github.com/KirkDiggler/rpg-project/issues/1812).
- `(*Encounter).LockWaysFor(member, door) (LockWays, bool)` answers the rolled ways the member may try now (`Open`) and the things that would open the shut ones (`Missing`, one per prop, with the prop's label); key ways are in neither list; nothing is written — [rpg-project#1812](https://github.com/KirkDiggler/rpg-project/issues/1812).
- The compiler judges `needs:` (a holdable prop the site places, refused beside `key:`, refused outside a door's `locked`) and the read-back says "with the Purse in hand" and connects the prop — [rpg-project#1812](https://github.com/KirkDiggler/rpg-project/issues/1812).

## Decided

- `Needs` rides on `CheckApproachData` so a save keeps it; the field is `omitempty`, so no saved byte changes for a lock without one — [Amendment 1](https://github.com/KirkDiggler/rpg-project/issues/1812#issuecomment-7748591832).
- `castleContentHash` is re-pinned, because the hash walks every compiled struct field by name — [Amendment 1](https://github.com/KirkDiggler/rpg-project/issues/1812#issuecomment-7748591832).
- `Unlock` is left as it was: it does not yet refuse a way whose needed thing the actor lacks; that is the session slice — [rpg-project#1812 section 7](https://github.com/KirkDiggler/rpg-project/issues/1812).
- The refusal sentences parallel the key's: "a thing needed is a way through a door's lock only" for a line, a concealment or a door's `concealed`; "a key way has no `needs`" beside a key — [rpg-project#1812](https://github.com/KirkDiggler/rpg-project/issues/1812).

## Found

- The hash pin moved from `cb976987…2fb7` to `43d39313…55b6`; no site file and no committed picture changed — [gap report](https://github.com/KirkDiggler/rpg-project/issues/1812#issuecomment-7748577451).
- A lock's way statement exists in the read-back only where a join has a bar; the small key site has none, so the way is proven on the castle's cell door — [rpg-project#1812](https://github.com/KirkDiggler/rpg-project/issues/1812).
- Outside this module, `session/doors.go` `projectApproach` copies a way field by field and drops `Needs`; `rpg-api` `convert.go` `doorApproachToProto` does the same; `session` passes `lock.Checks()` to resolution whole, so a needing way is still rolled — [rpg-project#1812 section 4h](https://github.com/KirkDiggler/rpg-project/issues/1812).

## Mistaken

- The issue's section 5 test 5 said no pin may move, which the hash walk cannot honour for any new compiled field; the issue now says so — [Amendment 1](https://github.com/KirkDiggler/rpg-project/issues/1812#issuecomment-7748591832).
