# Run — 2026-12-02 — a claim tells its outcome and the gate reacts to that

Slice [rpg-project#1410](https://github.com/KirkDiggler/rpg-project/issues/1410) of story [rpg-project#1408](https://github.com/KirkDiggler/rpg-project/issues/1408). Base: `rpg-toolkit` `main` at [`4411a822`](https://github.com/KirkDiggler/rpg-toolkit/commit/4411a822).

One line per entry. Every line ends with a link: a PR, an issue comment, a commit, or a design section anchor. This file rides on the work PR, under the `knowledge/runs/` of the lowest directory that contains everything the PR changed. The ingest reads it once and adds a `processed:` line at the top; nobody else edits it after merge.

## Shipped

- The castle's two claims tell their outcome: each success row gives `tried-troupe` / `tried-guest` as `held`, each failure row gives it as `failed`, and `gate-policy` moves on the `topic` those notes land, never on `heard.claim` — [rpg-project#1410](https://github.com/KirkDiggler/rpg-project/issues/1410).
- A small site, `castletest/testdata/claims-tell-site.yaml`, and seven focused tests in `castletest/claims_tell_test.go` play the behaviour without the castle — [rpg-project#1410](https://github.com/KirkDiggler/rpg-project/issues/1410).
- The castle's compiled picture and its content hash pin are made again; no test is deleted or cut down — [the failing-test list](https://github.com/KirkDiggler/rpg-project/issues/1410#issuecomment-7330416448).

## Decided

- No new engine word: a claim's own give row is what the gate hears — [rpg-project#1410](https://github.com/KirkDiggler/rpg-project/issues/1410).
- The small site lives in `castletest/testdata/`, beside the ally walk and the theft walk, because a file in `dungeonspec/testdata/*.yaml` joins the content golden's name set and needs a picture only the host test would read — [the Rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/1410#issuecomment-7330387834).

## Found

- "Stand aside or bleed." no longer moves any gate routine; before, a held threat admitted the party and a failed one warned, at the captain and at each gate guard who caught it — [the Rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/1410#issuecomment-7330387834).
- A hero's line is a world action: the round it takes runs inside the same Speak, so a routine that warned has returned to `posted` through its `time` transition before the line returns, and only the creature's own story still says it warned — [rpg-project#1410](https://github.com/KirkDiggler/rpg-project/issues/1410).
- The note-value check refuses a routine that asks `noted.as:tried-troupe = held` when nothing gives `held`, so the gives and the routine cannot be authored apart — [rpg-project#1410](https://github.com/KirkDiggler/rpg-project/issues/1410).

## Mistaken

- The first draft of the new tests read the routine's state after the Speak and found `posted`; the round inside the Speak had already returned it, so the tests now read the states it entered from its own story — [rpg-project#1410](https://github.com/KirkDiggler/rpg-project/issues/1410).
