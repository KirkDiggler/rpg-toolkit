# Run — 2026-12-10 — The table builds a written game's rules once per game (tableplay)

Issue: [rpg-project#1701](https://github.com/KirkDiggler/rpg-project/issues/1701). Module `rulebooks/dnd5e`, `tableplay` only.

## Shipped

- `rulesOf` (the written-game paths, `cupRules` and `authoredRules`) remembers its build per game: `rules_memo.go`. Every caller is handed its own copy of the remembered rules; `NoticesFor` and `rulesForNumbers` read the same memo through `rulesOf`.

## Decided

- THE KEY IS THE GAME'S CONTENT, not its address: a sitting is loaded afresh on every verb (a new pointer each time), and a game edited in place must not get the rules of what it was. The key is a 128-bit fingerprint of the build's name, the game id, `Cup` and the whole written rules, walked by reflection so a field added to the rules is in the key with no edit here.
- Nothing is saved: the memo is the process's own, no saved field or byte moves (the goldens and the written differential pass unchanged). A cold process or a changed game builds again. Two sittings holding equal games share one build; two that differ never do.
- Why not the sitting's unsaved side or a pointer key: a sitting is read from JSON on every verb, so a per-sitting memo would be empty each verb, and a pointer key would give a game edited in place the old rules.
- The memo is bounded (256 builds, a placeholder) and emptied when full; it is locked and safe for many tables at once (a test runs sixteen sittings of four games under `-race`).
- A refusal is remembered too: a game the table refuses is refused with the same words each time.

## Found

- Cost of the key: a JSON marshal (16 us) or a deep-equal (10 us) of the game cost as much as the build (15 us, 13 of it `Check`), so the key is a reflection walk into two 64-bit mixes (4.5 us).
- `BenchmarkRulesOfAWrittenGame`: 15.7 us, 72 allocs to 8.9 us, 23 allocs. `BenchmarkNoticesForAWrittenGame`: 17.6 us to 11.7 us.
- Three hands of seeded Lady's Favor through the differential harness (every verb saved and loaded, every viewer's view read): 194.5 ms to 165.9 ms (about 15% less).
- Mutants, each killed: the key ignoring the rules' content; the key ignoring the `Cup` flag; the key reading only a game's first field; the memo handing out its own copy.
- The tests cannot be red before the change (they read the memo's build count); each is shown to fail under its mutant.
