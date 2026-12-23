# Run — 2026-12-23 — ConvertV4 is deleted

Base: `main` at `cb8c98ef`.

[Issue #3122](https://github.com/KirkDiggler/rpg-toolkit/issues/3122), from the tech debt survey [rpg-project#1931](https://github.com/KirkDiggler/rpg-project/issues/1931).

## Shipped

- Deleted `ConvertV4`, `ConvertNote` and `ErrNotConvertible` with the converter's own helpers and tests, a one-time conversion of version 3/4 site documents with no caller in rpg-toolkit, rpg-api, rpg-dnd5e-web or game-dev — [PR #3126](https://github.com/KirkDiggler/rpg-toolkit/pull/3126).

## Decided

- Keep the v4 castle fixture: `TestDecode_Version4Refused` reads it, so its `v4Castle` constant moves beside that test and its directory is renamed `testdata/retired-v4/` for what it now is — [review](https://github.com/KirkDiggler/rpg-toolkit/pull/3126#discussion_r5040003079).
- Drop the testdata sweep and its `CONTENT_CONVERT=write` path: the decoder refuses `walkableHexes` by name in any document it reads, so a stale fixture already fails to load — [PR #3126](https://github.com/KirkDiggler/rpg-toolkit/pull/3126).
- Keep `resolveNode`, `documentRoot` and `CellRows`: the converter called them, but the reader and `keepgen` use them too — [PR #3126](https://github.com/KirkDiggler/rpg-toolkit/pull/3126).

## Found

- The issue counted the fixture as the converter's alone; the decoder's refusal test also reads it — [issue #3122](https://github.com/KirkDiggler/rpg-toolkit/issues/3122).

## Mistaken

- The first head carried no run record and left the fixture under a directory named after the deleted converter — [review](https://github.com/KirkDiggler/rpg-toolkit/pull/3126).
