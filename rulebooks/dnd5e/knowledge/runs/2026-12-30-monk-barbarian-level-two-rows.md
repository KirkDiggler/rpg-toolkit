# Run — 2026-12-30 — classes to level 3 S6 monk and barbarian level 2 rows

Slice [rpg-project#1965](https://github.com/KirkDiggler/rpg-project/issues/1965) of story [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949). Base: `rpg-toolkit` `main` at [`5a752508d`](https://github.com/KirkDiggler/rpg-toolkit/commit/5a752508d).

## Shipped

- The monk's level 2 row grants Flurry of Blows and Step of the Wind beside the ki pool — [rpg-toolkit#3155](https://github.com/KirkDiggler/rpg-toolkit/pull/3155).
- The barbarian's level 2 row grants Reckless Attack, and no status — [rpg-toolkit#3155](https://github.com/KirkDiggler/rpg-toolkit/pull/3155).
- The named tests in `character/advance_test.go` and `classes/grant_test.go`, plus a Step of the Wind use test and a Reckless Attack save/load test from review; `docs/status.md` names what each level 2 row gives — [rpg-toolkit#3155](https://github.com/KirkDiggler/rpg-toolkit/pull/3155).

## Decided

- Patient Defense gets no row, the Deflect Missiles treatment, because using it spends ki and the bonus action and gives nothing; its giving and its row are [rpg-project#1970](https://github.com/KirkDiggler/rpg-project/issues/1970) — [review](https://github.com/KirkDiggler/rpg-toolkit/pull/3155).
- Features are listed by `refs.Features.<Name>().String()` with no config, and the ki pool row is left as it was, as the issue's path gives — [rpg-project#1965](https://github.com/KirkDiggler/rpg-project/issues/1965).
- The Flurry test uses `ActivateAbility` in a started turn, because Flurry carries no description to pay from — [gap](https://github.com/KirkDiggler/rpg-project/issues/1965#issuecomment-8229234253).
- Five barbarian level 1 grant tests read the level 1 row by level instead of pinning one row; the rogue tests with the same pin are untouched — [gap](https://github.com/KirkDiggler/rpg-project/issues/1965#issuecomment-8229234788).
- The run record sits under the module although `docs/status.md` is at the repo root, as rpg-toolkit#3145 placed its record — [rpg-toolkit#3145](https://github.com/KirkDiggler/rpg-toolkit/pull/3145).

## Found

- Patient Defense used through `ActivateAbility` spends 1 ki and the bonus action, returns no giving and only publishes `PatientDefenseActivatedEvent`, which nothing hears — [review](https://github.com/KirkDiggler/rpg-toolkit/pull/3155).
- Every rests-on fact F1–F10 holds at `5a752508d` — [rests-on](https://github.com/KirkDiggler/rpg-project/issues/1965#issuecomment-8229108293).
- Flurry of Blows has no description; `AbilityDefinition` reports `ok == false` for it — [gap](https://github.com/KirkDiggler/rpg-project/issues/1965#issuecomment-8229234253).
- `classes/grant_test.go` pinned the barbarian to one row in five tests that F9 does not list — [gap](https://github.com/KirkDiggler/rpg-project/issues/1965#issuecomment-8229234788).
- Reckless Attack used from the sheet returns its `reckless_attack` giving in `ActivateAbilityOutput.Gives`; the sheet itself holds no status until a holder applies it — [rpg-toolkit#3155](https://github.com/KirkDiggler/rpg-toolkit/pull/3155).

## Mistaken

- The first head granted Patient Defense: the issue's facts established that it is built and spends ki, never what using it does, and the tests held the features without using each one; review caught it and every granted feature is now used by a test — [review](https://github.com/KirkDiggler/rpg-toolkit/pull/3155).
- A bulk test edit replaced the one-row pin in five rogue tests as well as the barbarian ones; the diff showed it and the rogue tests were restored before commit — [rpg-toolkit#3155](https://github.com/KirkDiggler/rpg-toolkit/pull/3155).
