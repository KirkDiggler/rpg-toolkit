# Run — 2026-12-14 — Status wiring S4: kept by its giver is released to sites

Slice [rpg-project#1777](https://github.com/KirkDiggler/rpg-project/issues/1777) of story [rpg-project#1670](https://github.com/KirkDiggler/rpg-project/issues/1670). Base: `rpg-toolkit` `main` at [`11b2872e07949d61a809235b4fece8aeaa3c6e57`](https://github.com/KirkDiggler/rpg-toolkit/commit/11b2872e07949d61a809235b4fece8aeaa3c6e57).

## Shipped

- `kept_by: giver` compiles for a site, including counted and restarting givings and statuses with `concentration` or `save_when`; `Words` lists `giver` under “who keeps it up”, and `Say` uses the unchanged read-back — [slice](https://github.com/KirkDiggler/rpg-project/issues/1777).
- `ends_after_given` and `turns_halve_when_given` remain held back, with their refusal paths and sentences unchanged — [slice](https://github.com/KirkDiggler/rpg-project/issues/1777).

## Decided

- Release `kept_by` ahead of the session slice that carries it · options: release after the session slice, with the session's tests compiling below the line · because: the session compiles a status as a site does, its played runs prove more when the status is written the way a site writes it, and nothing reaches a site until a server pins the whole road — [slice](https://github.com/KirkDiggler/rpg-project/issues/1777).

## Found

- The site gate previously masked both semantic refusals at `kept_by`: an unknown value and a status with no changes; with the gate removed, both reach the same refusals that already applied below the line — [slice](https://github.com/KirkDiggler/rpg-project/issues/1777).
- The Wisdom concentration test pinned the held-back refusal for a kept prayer; it now checks that the site's kept prayer retains its Wisdom concentration and giver coordinator — [slice](https://github.com/KirkDiggler/rpg-project/issues/1777).

## Mistaken

- None observed — [slice](https://github.com/KirkDiggler/rpg-project/issues/1777).

## Known until the session slice lands

- A session at `rulebooks/dnd5e/session/v0.283.0` gives a kept status once per member and arms a counted one's timer on the receiver, so a server must not pin this tag without the session that follows it — [slice](https://github.com/KirkDiggler/rpg-project/issues/1777).
