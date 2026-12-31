# Run — 2026-12-30 — classes to level 3 s55: worn gear imposes on a check

Slice [rpg-project#2043](https://github.com/KirkDiggler/rpg-project/issues/2043) of story [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949). Base: `rpg-toolkit` `main` at [`37e798e89`](https://github.com/KirkDiggler/rpg-toolkit/commit/37e798e89).

## Shipped

- `Character.CheckImposed(checks.Check)` names the worn armour as a disadvantage source when its `StealthDisadvantage` is set and the check is Stealth. `Monster.CheckImposed` answers nothing. See [rpg-project#2043 rests-on](https://github.com/KirkDiggler/rpg-project/issues/2043#issuecomment-8243471664).
- `Character.SkillChecks()` gives each skill its modifier, training and imposed sources: the provider's skill row. See [rpg-project#2043 rests-on](https://github.com/KirkDiggler/rpg-project/issues/2043#issuecomment-8243471664).

## Decided

- The sheet answer, not a status. No gear gives a status today, no attack gets a gear-imposed mode, and the status route would need three missing mechanisms (a gear-owned status lifecycle, a `skill` when-word, and a status per gear property) to carry one bool the armour already holds. See [rpg-project#2043 rests-on](https://github.com/KirkDiggler/rpg-project/issues/2043#issuecomment-8243471664).
- The question is the whole check (ability and skill), so armour worn without proficiency can answer later. Named, not built. See [rpg-project#2043 rests-on](https://github.com/KirkDiggler/rpg-project/issues/2043#issuecomment-8243471664).

## Found

- `Character.SkillProficiency`'s comment (rpg-project#457 R2) forbids a sheet deciding its own disadvantage. My reading is that it binds the cost of training, while here the armour's data is the imposition. Flagged for the lead. See [rpg-project#2043 rests-on](https://github.com/KirkDiggler/rpg-project/issues/2043#issuecomment-8243471664).
- The toolkit had no skill display. The web computes each skill modifier itself (`DnDSkills.tsx:99-104`), a calculation in the client. Its adoption of `SkillChecks` is an integration line. See [rpg-project#2043 rests-on](https://github.com/KirkDiggler/rpg-project/issues/2043#issuecomment-8243471664).

## Mistaken

- Nothing this run. The rests-on comment was posted before any code. See [rpg-project#2043 rests-on](https://github.com/KirkDiggler/rpg-project/issues/2043#issuecomment-8243471664).
