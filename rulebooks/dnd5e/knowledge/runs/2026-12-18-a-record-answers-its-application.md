# Run — 2026-12-18 — A record answers which application it belongs to

Slice [rpg-project#1880](https://github.com/KirkDiggler/rpg-project/issues/1880) of [rpg-project#1859](https://github.com/KirkDiggler/rpg-project/issues/1859), for the session slice [rpg-project#1879](https://github.com/KirkDiggler/rpg-project/issues/1879). Base: `rpg-toolkit` `main` at [`94b753591`](https://github.com/KirkDiggler/rpg-toolkit/commit/94b753591).

## Shipped

- `events.ConditionApplicationProvider`, beside the holding, origin and address providers: `ConditionApplication() (string, bool)` says which application a record belongs to — [rpg-project#1880](https://github.com/KirkDiggler/rpg-project/issues/1880).
- A linked record answers it for every role (keeper's, receiver's, kept by itself) with the id `LinkedApplicationInfo` gives; nothing else answers, and no behaviour changes — [rpg-project#1880](https://github.com/KirkDiggler/rpg-project/issues/1880).

## Found

- A caller can now find a record by its application through `events` alone: is it its holder's own, which application, what origin; no role and no conditions name is needed — [rpg-project#1880](https://github.com/KirkDiggler/rpg-project/issues/1880).
- The session finds a record by its application through its address source today (`statusIDAtApplication`, and the restart's telling in `status_given.go`); the resolution reads `LinkedApplicationInfo` with the role in six places — [rpg-project#1880](https://github.com/KirkDiggler/rpg-project/issues/1880).
- Raging (`ComposedCondition`) belongs to no application and does not answer — [rpg-project#1880](https://github.com/KirkDiggler/rpg-project/issues/1880).

## Mistaken

- None observed — [rpg-project#1880](https://github.com/KirkDiggler/rpg-project/issues/1880).
