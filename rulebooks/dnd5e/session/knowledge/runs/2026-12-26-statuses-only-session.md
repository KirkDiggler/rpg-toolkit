# Run — 2026-12-26 — The session plays on statuses only

## Shipped

- The session reads every sheet, player or monster, from its statuses over the verb's game and hands every verb that game; `Config.StatusesLive`, every conditions arm and the legacy effect rows are gone — [#3139](https://github.com/KirkDiggler/rpg-toolkit/pull/3139), [`fc3a7d7b`](https://github.com/KirkDiggler/rpg-toolkit/commit/fc3a7d7b7), [`7ee86810`](https://github.com/KirkDiggler/rpg-toolkit/commit/7ee868108).
- A site names statuses by id only; the world's list (`Config.WorldStatuses`, `LaunchInput.World`) holds their words, and `WorldOf` reads a sheet over it outside a verb — [`aa40c7bf`](https://github.com/KirkDiggler/rpg-toolkit/commit/aa40c7bf4), [`50c36ef0`](https://github.com/KirkDiggler/rpg-toolkit/commit/50c36ef00), [`6a3478e7`](https://github.com/KirkDiggler/rpg-toolkit/commit/6a3478e70).
- `CheckContentInput.NoWorldYet`: a host loading a shipped site at boot says no world is known yet; every check runs except world-list membership and what needs a world status's words, which Launch judges — [`7eb7074e`](https://github.com/KirkDiggler/rpg-toolkit/commit/7eb7074e9).
- An author's places (`areas:`) stand, open, close, count and hear world rounds — [`4b2002e0`](https://github.com/KirkDiggler/rpg-toolkit/commit/4b2002e0e), [`ffc60534`](https://github.com/KirkDiggler/rpg-toolkit/commit/ffc605344), [`7bf0dc9d`](https://github.com/KirkDiggler/rpg-toolkit/commit/7bf0dc9d5).

## Decided

- The session is the one judge of the world's list: `CheckContent` and Launch refuse an id neither the rulebook nor the world has, at the first path the site names it (`ErrNotOnWorldList`); the host judges an entry's words when it writes them (`status.CheckWorld`) — [rpg-project#1932](https://github.com/KirkDiggler/rpg-project/issues/1932), [`6a3478e7`](https://github.com/KirkDiggler/rpg-toolkit/commit/6a3478e70).
- Custom statuses are data staged in a world's own store, shared by export and import; nothing ships in the server — [rpg-project#1932](https://github.com/KirkDiggler/rpg-project/issues/1932), [`7eb7074e`](https://github.com/KirkDiggler/rpg-toolkit/commit/7eb7074e9).
- A relocating status's place belongs to its giving (`place: <region>`), not to the status — [rpg-project#1932](https://github.com/KirkDiggler/rpg-project/issues/1932), [`6a3478e7`](https://github.com/KirkDiggler/rpg-toolkit/commit/6a3478e70).
- A creature's machine never refuses a player's verb: a state's due giving of a broken entry gives nothing and is told to the host's Logger — [`5d697142`](https://github.com/KirkDiggler/rpg-toolkit/commit/5d6971428).
- The courier's retaliation outcome is retired with the conditions path — [`b3ea9591`](https://github.com/KirkDiggler/rpg-toolkit/commit/b3ea95913).

## Found

- Two silent drops, fixed at the source: a table game's give of a broken entry was a quiet record-only refusal (now the drink fails before anything is paid or saved), and a state's due giving of one said nothing (now logged "status not given") — [`5d697142`](https://github.com/KirkDiggler/rpg-toolkit/commit/5d6971428).
- Rest and the death-save verb write the character, then refuse at sight on a sheetless seated monster; a retried rest double-applies. Pinned failing under the `knownbug` tag (`reach_retry_knownbug_test.go`), not fixed here — [rpg-project#1934](https://github.com/KirkDiggler/rpg-project/issues/1934), [`d637fe12`](https://github.com/KirkDiggler/rpg-toolkit/commit/d637fe124).
- A sheetless monster is let go of at four doors (depart, short rest, boundary, check) and each drop is a Warn line on `Config.Logger`; anywhere else it is refused — [`2fa148ae`](https://github.com/KirkDiggler/rpg-toolkit/commit/2fa148aeb), [`88dbd245`](https://github.com/KirkDiggler/rpg-toolkit/commit/88dbd2456).

## Mistaken

- A state's broken giving was first made to fail the player's verb; that broke the due-road law and was replaced by the Logger line — [`5d697142`](https://github.com/KirkDiggler/rpg-toolkit/commit/5d6971428).
- The session guarded around the root's `KeptRecordOf` answering "kept" for a broken entry instead of only asking the root; the guard came out when root `ca117a2c` fixed it — [`5d697142`](https://github.com/KirkDiggler/rpg-toolkit/commit/5d6971428).
- Eight architecture proof rows named tests this PR removed, and `tellPassed` had no test that it tells anything; the independent review caught both — [review](https://github.com/KirkDiggler/rpg-toolkit/pull/3139#pullrequestreview-6523027292).
