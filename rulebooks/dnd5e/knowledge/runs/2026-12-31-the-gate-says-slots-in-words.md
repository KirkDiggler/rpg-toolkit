# Run — 2026-12-31 — the gate says a slot's shortfall in player words

This run makes the gate's slot words, fixes three lines left by rpg-toolkit#3241's review, and closes the three items left by rpg-toolkit#3250's review ([the list](https://github.com/KirkDiggler/rpg-project/issues/2060), [the review](https://github.com/KirkDiggler/rpg-toolkit/pull/3250#pullrequestreview-6573317776)). It is part of [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949), starts from `main` at [`4ce63971d`](https://github.com/KirkDiggler/rpg-toolkit/commit/4ce63971d), and touches the `rulebooks/dnd5e` module only.

## Shipped

- **A slot shortfall at the gate is said in player words,** from the slot nouns the price's own words already use (`slotWords`):
  - one owed and none held: "no action left", "no bonus action left", "no reaction left";
  - otherwise the count: "2 actions needed, 1 left", "2 bonus actions needed, 0 left", "2 reactions needed, 1 left".

  ([rpg-project#2060](https://github.com/KirkDiggler/rpg-project/issues/2060))
- **A status that grants a record does not decode:** "is a record, never a grant: it says what was done this turn, and only doing it banks one". It used to say "not built as a grant … yet", as if one were coming. ([rpg-project#2060](https://github.com/KirkDiggler/rpg-project/issues/2060))
- **A build-time fence on `internal/notinplay`:** `TestOnlyTheListImportsThisPackageOutsideTests` reads every non-test file under `rulebooks/dnd5e`, nested modules included, and fails on any import of the package except the not-in-play list's. **Corrected:** it runs only with this module's tests, and CI tests only the modules a PR touches, so a resolution-only or session-only PR that imports the package merges green and the next rulebook PR fails; it is a late fence, not a build-time one. ([rpg-project#2060](https://github.com/KirkDiggler/rpg-project/issues/2060))
- **The record's two writers are named** in `capacity.AttackActionTaken`'s doc. `CostOfAttack` also banks the Martial Arts bonus attack or the off-hand attack. The Attack ability banks only the attacks and the record, and its path is test-only today. ([rpg-project#2060](https://github.com/KirkDiggler/rpg-project/issues/2060))
- **Words left by #3241:** the character README says bard 3 is refused for its 2nd-level spell, not taken without a subclass, and two comments no longer call Bonus Proficiencies a status. ([rpg-project#2065](https://github.com/KirkDiggler/rpg-project/issues/2065))

## Decided

- **The fence is a test, not depguard.** `rulebooks/dnd5e/.golangci.yml` runs the standard linters plus `nilnil`; depguard is not enabled there. Enabling it would also need an allow rule for `features/not_in_play.go`, the one production reader. A test that reads the imports fails CI the same way, needs no lint configuration, and reads resolution, session and encounter too, but (**corrected**) only when a PR touches the rulebook module. ([rpg-project#2060](https://github.com/KirkDiggler/rpg-project/issues/2060))
- **The pool line stays as it is.** The gate holds no noun for a pool. The title belongs to the pool lane ([rpg-project#1947](https://github.com/KirkDiggler/rpg-project/issues/1947)), so this run files the work as [rpg-project#2079](https://github.com/KirkDiggler/rpg-project/issues/2079) and touches no pool code. ([rpg-project#2079](https://github.com/KirkDiggler/rpg-project/issues/2079))

## Found

- **Measured with replace probes against the same rulebook base (`4ce63971d`):**
  - resolution: identical at base and head, 2,020 pass and the same 4 fail;
  - session's integration branch: identical, 4,161 pass and the same 6 fail. Session's refusal rows build their own shortfall text, so the gate's words do not reach them.

  ([rpg-project#2060](https://github.com/KirkDiggler/rpg-project/issues/2060))

## Mistaken

- **None new in this run.** ([rpg-project#2060](https://github.com/KirkDiggler/rpg-project/issues/2060))
