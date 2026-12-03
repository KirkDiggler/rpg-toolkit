# Run — 2026-12-03 — the session tells the scene what a member has

Slice [rpg-project#1464](https://github.com/KirkDiggler/rpg-project/issues/1464) of story [rpg-project#1448](https://github.com/KirkDiggler/rpg-project/issues/1448). Base: `rpg-toolkit` `main` at [`28bdd597`](https://github.com/KirkDiggler/rpg-toolkit/commit/28bdd597).

## Shipped

- The session pins encounter `v0.296.0` (was `v0.294.0`); tidy moved only that line of `go.mod` and its two lines of `go.sum` — [rpg-project#1464](https://github.com/KirkDiggler/rpg-project/issues/1464).
- `hasKeys` (`member_has.go`) reads the keys the run's lines require off a member's sheet: an authored thing copied from this site with that id, or a wallet that holds at least the amount, in the rules' coin — [rpg-project#1464](https://github.com/KirkDiggler/rpg-project/issues/1464).
- The keys are told at the offers, `Speak`, a prop's `Interact`, both `ChooseOption`s, both `RecordRollWindow`s that weigh a line and `CheckRollWindow`; the old offers are no longer called — [rpg-project#1464](https://github.com/KirkDiggler/rpg-project/issues/1464).
- The content check refuses a `has` coins requirement in a unit that is no coin, naming the line and the amount (`siteCoinRefusals`) — [rpg-project#1464](https://github.com/KirkDiggler/rpg-project/issues/1464).
- Ten new tests on `testdata/a-line-requires-a-thing-site.yaml` — [rpg-project#1464](https://github.com/KirkDiggler/rpg-project/issues/1464).

## Decided

- The keys to answer are the RUNNING encounter's list (`HasRequirements`), not the compiled site's, and nothing is stored in the run — [amendment](https://github.com/KirkDiggler/rpg-project/issues/1464).
- A member the store has no sheet for who is not a player meets nothing; a player's unreadable sheet fails the verb, naming whose — [rpg-project#1464](https://github.com/KirkDiggler/rpg-project/issues/1464).
- A coins amount the rules cannot read is met by nobody and is not an error at a verb; launch refuses it — [rpg-project#1464](https://github.com/KirkDiggler/rpg-project/issues/1464).

## Found

- After Launch this module held no compiled dungeon, so Design 2 could not read `HasRequirements()` there; the encounter offered the door — [gap comment](https://github.com/KirkDiggler/rpg-project/issues/1464#issuecomment-7362555316).
- Nothing in the engine takes a thing off a sheet yet, so a waiting roll whose key is handed away cannot be played; the landing with the key held is pinned — [rpg-project#1464](https://github.com/KirkDiggler/rpg-project/issues/1464).
- One Afford reads 25 sheets on a site that asks nothing and 26 on one that asks — [rpg-project#1464](https://github.com/KirkDiggler/rpg-project/issues/1464).

## Mistaken

- none observed
