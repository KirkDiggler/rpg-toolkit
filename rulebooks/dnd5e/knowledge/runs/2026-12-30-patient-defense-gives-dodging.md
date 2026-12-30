# Run — 2026-12-30 — classes to level 3 S11 Patient Defense gives dodging

Slice [rpg-project#1970](https://github.com/KirkDiggler/rpg-project/issues/1970) of story [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949). Base: `rpg-toolkit` `main` at [`4c28a408b`](https://github.com/KirkDiggler/rpg-toolkit/commit/4c28a408b).

## Shipped

- Patient Defense is a giving feature: used, it spends 1 ki and returns the `dodging` giving to its user, and it carries a description — [rpg-toolkit#3158](https://github.com/KirkDiggler/rpg-toolkit/pull/3158).
- `PatientDefenseActivatedEvent` and its topic are deleted — [rpg-toolkit#3158](https://github.com/KirkDiggler/rpg-toolkit/pull/3158).
- The monk's level 2 row grants Flurry of Blows, Patient Defense and Step of the Wind — [rpg-toolkit#3158](https://github.com/KirkDiggler/rpg-toolkit/pull/3158).

## Decided

- The two tests that pinned the publish now assert the giving, and the event type is deleted rather than kept with no publisher — [gap](https://github.com/KirkDiggler/rpg-project/issues/1970#issuecomment-8229875311).
- The description names both halves of the `dodging` status (disadvantage on attacks against, advantage on Dexterity saves, until the next turn), from `status/rulebook_standard.go`'s `standardDodging` — [rpg-toolkit#3158](https://github.com/KirkDiggler/rpg-toolkit/pull/3158).
- `ActivateGiving` takes no bus and publishes nothing, as the issue's "it returns the giving; the holder applies it" asks — [rpg-project#1970](https://github.com/KirkDiggler/rpg-project/issues/1970).
- The architecture component page names the giving features through `features.GivingFeature`; it had named Step of the Wind alone — [rpg-toolkit#3158](https://github.com/KirkDiggler/rpg-toolkit/pull/3158).

## Found

- Rests-on F1 holds for non-test code only; `features/patient_defense_test.go` and `integration/monk_encounter_test.go` subscribed to the event — [rests-on](https://github.com/KirkDiggler/rpg-project/issues/1970#issuecomment-8229868085).
- The session module's `TestAffordAbsentProseStaysAbsent` uses Patient Defense as its feature with no prose, and fails once session re-pins this tag — [gap](https://github.com/KirkDiggler/rpg-project/issues/1970#issuecomment-8229875824).
- The issue's first test fails on main with "unknown ability" before it can reach `Gives == nil`, because rpg-toolkit#3155 took Patient Defense off the row — [rpg-toolkit#3158](https://github.com/KirkDiggler/rpg-toolkit/pull/3158).
- toolkit#1986 is the defect this repairs and is still open — [toolkit#1986](https://github.com/KirkDiggler/rpg-toolkit/issues/1986).

## Mistaken

- none observed — [rpg-toolkit#3158](https://github.com/KirkDiggler/rpg-toolkit/pull/3158).
