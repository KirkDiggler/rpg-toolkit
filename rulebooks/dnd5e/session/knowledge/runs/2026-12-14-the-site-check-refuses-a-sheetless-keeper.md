# Run — 2026-12-14 — the site check refuses a sheetless keeper

Slice [rpg-project#1784](https://github.com/KirkDiggler/rpg-project/issues/1784) of [rpg-project#1670](https://github.com/KirkDiggler/rpg-project/issues/1670). Base: `rpg-toolkit` `main` at [`fef0320f986f346ff8f8ebaa7942b045040df572`](https://github.com/KirkDiggler/rpg-toolkit/commit/fef0320f986f346ff8f8ebaa7942b045040df572).

## Shipped

- `CheckContent` names each prop option or table game that gives a giver-kept status, even when a creature also gives it; loader-backed tests prove the exact paths, words, allowed givings, and launch refusal — [rpg-project#1784](https://github.com/KirkDiggler/rpg-project/issues/1784).
- Play still refuses the giving if a running site changes: the two original play tests now change the saved site piece or game status after a valid launch, then make the same public call and assertions — [rpg-project#1784](https://github.com/KirkDiggler/rpg-project/issues/1784).

## Decided

- The site check refuses a kept status a prop's option or a table game gives · options: refusing `kept_by` on any status a prop or table could give at the loader (the loader may not read the rules' words); leaving it to play (the author hears it only when a player triggers it) · because: the check is the one place every launch and studio save asks, and only it knows both what the rules compiled and who the site has give it — [rpg-project#1784](https://github.com/KirkDiggler/rpg-project/issues/1784).

## Found

- Compiled field props carry their own options and their row grants, separately from a creature's options and state outcomes; game effects carry the status body beside the game ID. The giver is lost only in the old collection by status ID — [base status grant collection](https://github.com/KirkDiggler/rpg-toolkit/blob/fef0320f986f346ff8f8ebaa7942b045040df572/rulebooks/dnd5e/session/statuses.go#L1214-L1241).
- The server forwards status refusal paths and messages unchanged; it needs no new handling. A creature's stored sheet belongs to the run and is not a fact of this check — [server at discovery](https://github.com/KirkDiggler/rpg-api/blob/fac4ae8338c5c4271570c121351c8c996945359e/internal/dungeons/registry.go#L554-L566).

## Mistaken

- The first test fixtures put an item and a status grant on the same row and omitted `again` from the newly lasting state status; after correcting the fixtures the loader accepts them and the four refusal cases fail at the session check or launch as intended — [rpg-project#1784](https://github.com/KirkDiggler/rpg-project/issues/1784).
