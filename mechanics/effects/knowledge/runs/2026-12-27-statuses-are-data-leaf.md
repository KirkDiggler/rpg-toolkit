# Run — 2026-12-27 — The statuses-are-data leaf

[rpg-toolkit#3135](https://github.com/KirkDiggler/rpg-toolkit/pull/3135), task 1 of the plan in [rpg-toolkit#3134](https://github.com/KirkDiggler/rpg-toolkit/pull/3134); rulings on [rpg-project#1932](https://github.com/KirkDiggler/rpg-project/issues/1932). Base: `rpg-toolkit` `main` at `241efc90`. Bench: `prototype/effects` at `cede4ed3`.

## Shipped

- `mechanics/effects/pools`: the bench's `resources` as a package of this module, beside the legacy `effects.Amount` ([856cd825](https://github.com/KirkDiggler/rpg-toolkit/commit/856cd825c72a309dc8e693ba1298eef918e2b762)).
- The leaf beside the legacy composer: `Status`, `Effect`, `When`, `Ending`, `Held` and the walk `Ask`, `Hear`, `Take`, `Leave`, `Pay` ([7a74eb7c](https://github.com/KirkDiggler/rpg-toolkit/commit/7a74eb7c73be3ea60d2dca009b6d2608e0358c4d)); doc.go and README say two APIs live here for the wave ([657666ed](https://github.com/KirkDiggler/rpg-toolkit/commit/657666edc09b7a43bf21ff7dc968c3c1cdd811fe)).
- The review round's closure: endings that depend on a missing fact answer, `Apply` refuses an undeclared resource, `Check` refuses a nameless status, the leaf's JSON removed ([#3135](https://github.com/KirkDiggler/rpg-toolkit/pull/3135)).

## Decided

Beyond the plan's task 1 interface, each asked for by a consumer port and accepted by the lead:

- Marks keyed by name: `Effect.Name` and `Ending.Name`, `Check` refusing a mark with no name (plan change 1; `Ending.Name` added because an Unless ending stores a mark too) ([7a74eb7c](https://github.com/KirkDiggler/rpg-toolkit/commit/7a74eb7c73be3ea60d2dca009b6d2608e0358c4d)).
- `Again` gains `Ignore`; the empty value is refused (plan change 2) ([7a74eb7c](https://github.com/KirkDiggler/rpg-toolkit/commit/7a74eb7c73be3ea60d2dca009b6d2608e0358c4d)); a fleeting status needs none ([851921c9](https://github.com/KirkDiggler/rpg-toolkit/commit/851921c962ee90197161a15617c62895950acbb2)).
- `OncePer` is a list (once per anyone's turn); `EndsWhenEmpty` ends on the drain that empties, so a count may start at 0; `Taken` and `Fleeting`; `Pay` returns what ended ([982ac8d6](https://github.com/KirkDiggler/rpg-toolkit/commit/982ac8d644c29a05c0f1978ea65acc6bdc27f703)).
- `Ending.Grace` (rage's first turn, checked against the old machine) and `Status.Title`/`Detail` ([31622472](https://github.com/KirkDiggler/rpg-toolkit/commit/31622472bed2cc68812444f77a763cab94319f58)).
- `HearAt`/`AskAt` for the courier's one-status results ([5a8fb0b8](https://github.com/KirkDiggler/rpg-toolkit/commit/5a8fb0b8248a1e5a6b15108fe481a36f4cfbed5d)).
- `Ending.Why`: each ending's own reason ([a154aa5c](https://github.com/KirkDiggler/rpg-toolkit/commit/a154aa5c6052b9af41aadcff21bf4f9907b0ca81)).
- `Resource.From` sized by the giving; `Take`/`Give` return an error and refuse it unresolved ([939b2e83](https://github.com/KirkDiggler/rpg-toolkit/commit/939b2e834af99bd1e1ad93cbac38f4553117ddad)).
- `Answer.Facet`/`Got` ([d6e13bee](https://github.com/KirkDiggler/rpg-toolkit/commit/d6e13bee737498cc8de8bf95d75e753e5e623c85)) and `Answer.Because` ([34be9495](https://github.com/KirkDiggler/rpg-toolkit/commit/34be94959ef341b0e3c853c886f974850d036bbd)): the rulebook words a refusal without reading the sentence.
- `Answer.Link`/`At`/`Met`/`Alternative` and `Preview`/`PreviewAt` for the action panel's rows ([75a20fc7](https://github.com/KirkDiggler/rpg-toolkit/commit/75a20fc7477095656efd647cd75557b5527bab3a)).
- The leaf holds Go values and no JSON: `rulebooks/dnd5e/status` decodes and saves its own shape (`statusData`, `status.Data`), so the leaf's half-tagged fields, `Subjects` and `Amount` JSON methods are removed; no saved shape is migrated (R2) ([#3135](https://github.com/KirkDiggler/rpg-toolkit/pull/3135)).
- `Fire`, `Give`, `End` and `Status.Fire` stay: no production caller, but the rulebook's tests call them; their godoc says they drop the Gones ([#3135](https://github.com/KirkDiggler/rpg-toolkit/pull/3135)).

## Found

- An ending whose When depended on a missing fact was skipped silently; it now answers `Depends` with `Ending` set and the fact in `Facet` (law 9) ([review](https://github.com/KirkDiggler/rpg-toolkit/pull/3135#discussion_r5067585480)).
- `Pool.Apply` planted undeclared resources and panicked on a nil pool through a `From` effect and `Pay` ([review](https://github.com/KirkDiggler/rpg-toolkit/pull/3135#discussion_r5067585488)).
- Under `Overlap` a rule ending ends every copy on the same event; the next copy takes over only by countdown or an outside end. Open for task 5 to confirm against Blade Ward and Vicious Mockery ([review](https://github.com/KirkDiggler/rpg-toolkit/pull/3135)).
- The seam test cannot see `context` (it is standard library); the leaf's own import test now guards its four files ([review](https://github.com/KirkDiggler/rpg-toolkit/pull/3135#discussion_r5067585522)).

## Mistaken

- `TestPayIsAllOrNothing` could not fail: the short status sorted first, so the good one was never paid. The short one now sorts last ([review](https://github.com/KirkDiggler/rpg-toolkit/pull/3135#discussion_r5067585492)).
- The leaf grew JSON tags one field at a time with no owner, and a test pinned a migration the operator ruled out ([review](https://github.com/KirkDiggler/rpg-toolkit/pull/3135#discussion_r5067585506)).
- The PR body's evidence stayed at `657666ed` for nine commits; it is re-recorded at the head ([review](https://github.com/KirkDiggler/rpg-toolkit/pull/3135)).
