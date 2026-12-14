# Run — 2026-12-14 — Status wiring S3: notice is released to sites

Slice [rpg-project#1770](https://github.com/KirkDiggler/rpg-project/issues/1770) of story [rpg-project#1670](https://github.com/KirkDiggler/rpg-project/issues/1670). Base: `rpg-toolkit` `main` at [`2006417d7d73ec738a2f1331a34ff96877177a48`](https://github.com/KirkDiggler/rpg-toolkit/commit/2006417d7d73ec738a2f1331a34ff96877177a48).

## Shipped

- `cannot: [notice]` compiles for a site, alone and with the other values; `Words` lists `notice` with the unchanged label “notices nothing”, and `Say` uses that label in the status sentence — [slice](https://github.com/KirkDiggler/rpg-project/issues/1770).
- `ends_after_given`, `turns_halve_when_given`, and `kept_by` stay held back with their existing refusal paths and sentences — [slice](https://github.com/KirkDiggler/rpg-project/issues/1770).

## Decided

- Release `cannot: notice` ahead of the session slice that carries it · options: release after that slice and have session tests arrange the status on a stored record · because: the session's played runs prove more when the status is given the way a site gives it, and nothing reaches a site until a server pins the whole road — [slice](https://github.com/KirkDiggler/rpg-project/issues/1770).
- The earlier hold on `notice` was right when it had no enforcement; the reason no longer holds because the sheets answer zero sight and passive Perception and the encounter withholds spoken-line words · options: retain that earlier hold · because: both enforcement points exist; the remaining work is wiring them through session — [earlier decision](https://github.com/KirkDiggler/rpg-project/issues/1765), [sheet reads](https://github.com/KirkDiggler/rpg-toolkit/pull/3030), [encounter speech](https://github.com/KirkDiggler/rpg-toolkit/pull/3031).

## Found

- The three previous notice-refusal inputs now pass through the same release test as the combined all-four input; diagnostics for malformed `cannot` list `move`, `act`, `notice`, `speak`, in the existing word-table order, with no wording change otherwise — [slice](https://github.com/KirkDiggler/rpg-project/issues/1770).

## Mistaken

- None observed — [slice](https://github.com/KirkDiggler/rpg-project/issues/1770).
