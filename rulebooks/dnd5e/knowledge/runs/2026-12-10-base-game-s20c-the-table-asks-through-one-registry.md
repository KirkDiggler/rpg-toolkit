# Run — 2026-12-10 — base game S20c the table asks its host through one registry of kinds

Slice [rpg-project#1651](https://github.com/KirkDiggler/rpg-project/issues/1651) of story [rpg-project#1605](https://github.com/KirkDiggler/rpg-project/issues/1605); rulings 35 to 37 on [rpg-project#851](https://github.com/KirkDiggler/rpg-project/issues/851). Base: `rpg-toolkit` `main` at [`f1e33675`](https://github.com/KirkDiggler/rpg-toolkit/commit/f1e33675) (`rulebooks/dnd5e/v0.286.0`). Module `rulebooks/dnd5e`. This is the FIRST of two PRs: the registry, the reads, the changes and the scaffolding removed, with the three old seams bridged into the one (`HostOf`); the second removes the old seams from every input.

One line per entry. Every line ends with a link.

## Shipped

- `Host{Kinds, Read, Would, Do}`, `Request{Kind, Member, Body, Others, Why, Budget}`, `KindInfo{Kind, Changes}`: every request the table makes goes through it, from a move's ask and an effect of the game, and from the table's own rules (the stake, a cheat's use, the coin a guard holds, the catch's passive score, the re-made watch) — [rpg-project#1651](https://github.com/KirkDiggler/rpg-project/issues/1651).
- The kind words are ours, placeholders until the operator rules the author's spelling, and all in `kinds.go`: reads `skill_check`, `saving_throw`, `passive_score`, `remake_at_disadvantage`, `coin_held`; changes `pay`, `give_status` — [rpg-project#1651](https://github.com/KirkDiggler/rpg-project/issues/1651).
- A game, or the table's own rules, naming a kind the host does not list is `ErrBadSettings` naming the kind and where (`NewSitting` with a `Host`, and every verb handed one); a read named as a change, or the reverse, is refused too — [rpg-project#1651](https://github.com/KirkDiggler/rpg-project/issues/1651).
- A change is asked `Would` before any roll of the move (`ErrRefused` wrapping the host's reason, nothing rolled); `Do` after the answer; a `Do` refused or failed after a `Would` yes leaves the failed save standing, as a record-only `status_refused` step — [rpg-project#1651](https://github.com/KirkDiggler/rpg-project/issues/1651).
- `Play` makes any no-piece move of an authored game whose ask is a request: the `save:<ability>` prefix, `SaveAsk`'s routing and the scaffolding (`give-status` with `{"status": name}`, `failStatusIn`, `checkStatusEffects`) are gone; an effect is any change kind on a named move's ask failing — [rpg-project#1651](https://github.com/KirkDiggler/rpg-project/issues/1651).
- Every verb input gains `Host`; a caller of the old seams has them bridged (`HostOf`); both are accepted until the second PR — [rpg-project#1651](https://github.com/KirkDiggler/rpg-project/issues/1651).

## Decided

- `Request` carries two fields beside the brief's: `Why` (the reason in words, set on a change, as `GiveStatus.Why` was) and `Budget` (the pools the game owns, for a cheat's use, in-process only, `json:"-"`), because a cheat's use is paid from the game's own score and the table checks it was spent exactly once — [rpg-project#1651](https://github.com/KirkDiggler/rpg-project/issues/1651).
- The table reads no body a game wrote: a status's body is the rulebook's own `{"id": ...}` and goes to the host as written; only the old seams' bridge reads it — [rpg-project#1651](https://github.com/KirkDiggler/rpg-project/issues/1651).
- A refusal's sentence on the record is the host's own, verbatim (the bridge writes the old "the host did not give the status ..." words), so the session's fixed sentences do not move — [rpg-project#1651](https://github.com/KirkDiggler/rpg-project/issues/1651).
- A guard whose change would be refused is folded before he rolls, the reason in a record-only `moved` step — [rpg-project#1651](https://github.com/KirkDiggler/rpg-project/issues/1651).
- `Others` is every other seat at the table, in table order, never the member — [rpg-project#1651](https://github.com/KirkDiggler/rpg-project/issues/1651).

## Found

- The dice table is unchanged: no testdata file moved and the golden hand passes; the existing `tableplay` tests pass with their seams bridged, apart from the ones that pinned the scaffolding (the `give-status` word, the "no name" and "second status" refusals), and a contest fixture whose ask is now a request object — [rpg-project#1651](https://github.com/KirkDiggler/rpg-project/issues/1651).
- The differential, `TestDifferentialDump` on `rulebooks/dnd5e/v0.286.0` and on this head, 500 seeds, two players and two guards with cheats, watches, turns and keeps, the sitting saved and loaded after every verb: the two files are byte-identical, 44,877,820 bytes each (every draw, every telling, every step with who it is told to, every wallet change, each hand's result) — [rpg-project#1651](https://github.com/KirkDiggler/rpg-project/issues/1651).
- Saved shape: no dice-table byte moves (its asks are built at load and never saved). An authored game's move now writes `"ask":{"kind":"saving_throw","body":{"ability":"constitution"}}` and an effect `{"moment":"ask_failed","move":"drink","to":"the_player","request":{"kind":"give_status","body":{"id":"tipsy"}}}` — [rpg-project#1651](https://github.com/KirkDiggler/rpg-project/issues/1651).
- The session suite, whole module without `-race` through an uncommitted `go.work`, passes with five edits that are the next slice's: its contest fixture writes the ask and the status as requests (`table_contest_scene_test.go`, `table_status_test.go`, `table_save_told_test.go`), and `ErrRefused` needs a sentence (`table_sentences.go`, `table_every_sentinel_internal_test.go`). The session's production code builds and runs unchanged on the bridge — [rpg-project#1652](https://github.com/KirkDiggler/rpg-project/issues/1652).

## Mistaken

- Named a test `...ThroughTheHost` that asserted the old Checker saw nothing; it saw the one read behind the host, which is the point. Corrected — [rpg-project#1651](https://github.com/KirkDiggler/rpg-project/issues/1651).
