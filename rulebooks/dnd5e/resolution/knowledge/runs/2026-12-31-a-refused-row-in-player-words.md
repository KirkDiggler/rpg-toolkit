# Run: 2026-12-31, a refused row in a player's words

Base: `main` at `441547ef0`. Asked for during rpg-toolkit#3242's fix round by the session builder. That merge shipped the door that wields the strike's bonus. Its refused row was resolution's Go error, so a player read "resolution: a held status cannot answer: hero's shillelagh cannot answer "weapon": weapon_slot is missing".

## Shipped

- **`WieldedAttack.Refused` is `[]RefusedStep`.** That is the shape every refused step is already told in: the held copy's title (`Name`), the step in words, and `Why`. There is one step for each held copy that refuses the swing. A host shows `RefusedStep.Words()` ("<Name> <Step>: <Why>") and parses no error. `ActionRefusal.Reason` became `ActionRefusal.Refused`, in the same shape, so the projection's `Unavailable` and the wield door tell one thing one way.
- **All three refusals carry their steps.**
  - A status that cannot answer is a typed `cannotAnswer`. Its `Error` is the engine's words, unchanged, and it unwraps to `ErrStatusCannotAnswer`. Its step names the copy by its own title. Its why is the rulebook's words for the missing fact (`status.WhyInWords`), never the fact's id. Example: "Shillelagh may use wis, damage die 1d8, magical: Depends on which hand holds the weapon". The leaf's own why ("weapon_slot is missing") stays in the engine's `Error` only.
  - A number the holder lacks (`unreadableStatus`) now carries its status, link and the step that reads the number. Example: "Martial Arts may use dex, a damage die or the weapon's own, whichever is higher: cannot be used by this creature".
  - A use conflict is wrapped as `useRefused`. Its `Error` is still the conflict's words, and `errors.As` still finds the `*status.UseConflict`. It gives one step per competing copy, with that copy's link, and the conflict as why (the lead's option (a)). One status's own answers that disagree make a single copy, so they are told once.
- **The strike and the row are proved to be one decision by their steps, not by their text.** In every door-vs-strike test, `refusalOf(strikeErr)` equals the row's `Refused` and `RefusedFor`. The sweep over every class, hand and variant now compares steps and kind too.
- **An escape is closed.** `Unavailable.Reason` was the one interface field on a projection's answer, and it was allowed by a human promise in `allowedInterfaceFields`. That entry is gone, because the field is plain data now.

## Found

- **The main-hand damage line is longer.** It used to say "main hand unavailable: Martial Arts cannot be used by this creature". It now says what Martial Arts would have done as well, because a refused hand's part is the steps' `Words`, the same words a host shows beside the row.
- **The words carry rulebook vocabulary.**
  - Ability ids ("may use dex") come from `status.SayDo`, so better words are a rulebook change and land everywhere at once.
  - The first push said "weapon_slot is missing", the leaf's own why, which is a fact's id. The rulebook already had player words for every fact (`status/fact_words.go`, `WhyInWords`, at resolution's pin), so the review asked for them, and the step now carries them. Mutants that put the leaf's why back are killed.
  - Neither is resolution's to translate.
- **Session must change at its next resolution pin.** At its current pin it reads `ActionRefusal.Reason` as an error (`offers.go` `refusedSwing`, wrapping `ErrConflictingOffers`) and `WieldedAttack.Refused` (`information.go:94` on the session builder's branch). Both now read steps: session either shows `Words()`, or keeps its error by matching the strike's own (`errors.Is(strikeErr, status.ErrUseConflict)`).

## Mistaken

- The first mutation run reported every mutant killed, with no test named. Resolution is its own module, and the runner had run `go test ./resolution` from the rulebook module, which fails at setup. Rerun from inside resolution, eleven of twelve were killed by named tests. The survivor was an ending's special step word: an ending answers with no dos, so it is now just an empty step ("<Name>: <Why>"), and the branch is deleted.

## Fix round (review of 8539b3a9e)

- **The refusal's kind is plain data on the row:** `RefusedFor RefusalKind` (`conflict`, `no_number` or `cannot_answer`) on `WieldedAttack` and `ActionRefusal`.
  - The typed errors were what a host branched on: session's offer-time Attack blocker pins `errors.Is(err, status.ErrUseConflict)`. Replacing them with steps alone dropped that, and collapsing a field loses information.
  - The kind belongs to the row, not to a step, because one row is refused by one error.
- **A conflict is said once.** `RefusalWords` says the steps that share a why with that why once: "Martial Arts may use dex, … and Shillelagh may use wis, …: Martial Arts and Shillelagh both change how this weapon attacks; …".
  - Each step still carries the conflict as its own why, which is true of each copy.
  - The projection's damage line, which said the sentence twice in 20 sweep lines, now reads `RefusalWords`.
- **`cannotAnswer.Link` is pinned** with a linked Shillelagh. The review's surviving mutant is now killed.
- **Mutants this round:** 9, all killed. They cover:
  - each kind swapped;
  - the kind dropped on the projection, and on the row;
  - the grouping removed;
  - the link emptied;
  - the leaf's why put back, in the step and as the words.
- **Rulebook gaps filed** as rpg-project#2085: `SayDo` says ability ids, and an untitled copy is named by its id. `weapon_slot` was never one of them.

