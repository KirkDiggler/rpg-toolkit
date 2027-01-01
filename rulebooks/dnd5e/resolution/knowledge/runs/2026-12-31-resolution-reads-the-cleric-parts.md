# Run — 2026-12-31 — resolution reads the cleric parts

Story [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949). It reads the hard conditions from [rpg-toolkit#3302](https://github.com/KirkDiggler/rpg-toolkit/pull/3302)'s reviews. Nothing in it is named for Turn Undead. Base: `main` at `fb9237782` (resolution v0.118.1, rulebook v0.347.0, encounter v0.350.0). Module `rulebooks/dnd5e/resolution` only.

## Shipped

- **A cast's `Affects` is read** (`cast_affects.go`).
  - **Creature types.** A character is humanoid. A monster says its own type. A caught creature of another type gets `CastTargetOutcome.Unaffected` ("not undead") and hears nothing of the cast: no targeted event, no save, nothing delivered.
  - **`perceives_caster`.** Sight is asked through `SeesWithin`, with the recipient looking at the caster at any range. Hearing is asked through the encounter's voice read, now lent on `LiveWorld` the same way sight is. With one recipient caught, `HearsVoiceOf` is asked; with several, `VoiceHearers` is asked once. Any one sense is enough. A creature that perceives by none is unaffected ("does not see or hear the caster").
  - **An unanswerable requirement refuses the whole cast, in words, before it is paid.** The cases are: no world lent (`ErrBadWorld`), a creature type the sheet does not say, and a sense the world cannot answer when no other sense said yes. It never passes.
- **The seam.** Each outcome says whether the caster perceives the recipient: `Unperceived` is her own sight of it, at any range. `CastOutcome.CasterTold()` is the outcome as she may read it, so a hidden undead is neither named nor counted. The outcome itself stays the truth that the sheets were written from. This follows `target_holds`: the rule is asked of the truth, and what the actor is told is asked of what she saw.
- **One heal arithmetic.** The cast deliverer (`preparedHealing.ceiled`) and the status heal step (`courier_carry`) both go through `status.Heal.Regains`.
  - A cast heal under a ceiling shows the cut as a labelled component ("no higher than half its hit point maximum").
  - The step heals what `Regains` gives. A `heal_to` fills to the ceiling and no further.
  - `heal_to` is still held back from sites, so the test compiles it unreleased.
- **Reaction offers ask `react`, in one place** (`cannot_act.go`).
  - A price with a reaction slot asks `CanReact` at the door (`ErrCannotReact`, which names the statuses). Because of that, no reaction offer is made to a holder that cannot react: opportunity attack, Shield, Warding Flare, Protection and the rest.
  - The slot read folds it in: `reactionLeft` is `CanReact()` and not `ErrCannotReact`. It is used by a contest's move and a cast's move.
- **`Obey` has the word "turned".** The holder runs from its giver. The walk is Flee's: an away move using its own turn's movement, along the path the encounter gives, provoking. A pin reads every word the rulebook's statuses compel, so the next such word cannot be left unobeyed.
- **m1 and m2 from review 6580789209 are pinned.** Expert counts as proficient (no Jack on an expert skill). A monster skill listed at +0 is trained.

## Not here, named

- **Turned's Dash and its cornered Dodge** wait on the encounter's compelled turn. Dash doubles the walk's budget, and that is the turn's economy, so the composition must grant it before the walk. "Nowhere to go" is the encounter's path, known only once the walk is tried; Kirk ruled on 2026-12-31 that a cornered turned creature Dodges. Resolution does not fake either one.
- **Rulebook follow-ups:**
  - (a) Release `heal_to` and `cannot: react` from `held_back.go`, since resolution now gives `Regains` and asks `react`.
  - (b) The sheet's `SlotsLeft(Reaction)` should fold in `CannotReactOf`, as it already folds in `CannotAct`.
  - (c) Review m1 on #3302: `Fill` clears `AmountFrom`, so an `amount_from` heal that fills to 0 under a ceiling reads as `heal_to`. This is unreachable at this pin, because no status builds a `Heal` with `AmountFrom`. Resolution's cast path does not depend on it: a Total of 0 or less is never ceiled.

## Session must pass

- The `LiveWorld` fakes gain `HearsVoiceOf` and `VoiceHearers`. `*encounter.Encounter` already has both.
- The caster's record and preview of a cast read `CastOutcome.CasterTold()`. A beat naming an `Unperceived` target does not go to the caster.
- An `Unaffected` target is told as its words, or left untold. It carries no save and no results.
- The compelled driver passes the turned status as `Source` for the word "turned".
- Carried from #3307's m3: `status.IsBookkeeping` becomes `Game.Quiet`/`Game.QuietHeld`, `status.View` becomes `Game.View`, and `QuietHeld` copies leave `HeldStatuses` before a sighting.
- `ErrCannotReact` is new. It wraps `ErrCannotPay`.

## Evidence

- Every new test failed first. Mutants, all killed:
  - 14 on affects: types unread, hearing unread, sight unread, unknown read as no, the told copy keeping all, the set never or always asked, the unperceived mark wrong, no world passing, an unknown type passing, an unaffected target still reached, the mark not carried, any-one read as all.
  - 2 on the heal (cast ceiling ignored, step reads Amount).
  - 7 on react.
  - 2 on m1/m2.
  - Both halves of the turned arm.
- Gates: `go test -race ./...`, `golangci-lint`, `go fmt`, `go mod tidy` with a clean tree.

— platform agent, on behalf of KirkDiggler
