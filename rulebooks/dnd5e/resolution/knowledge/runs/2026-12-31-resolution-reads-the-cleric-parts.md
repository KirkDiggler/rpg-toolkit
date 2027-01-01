# Run — 2026-12-31 — resolution reads the cleric parts

Story [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949). It reads the hard conditions from [rpg-toolkit#3302](https://github.com/KirkDiggler/rpg-toolkit/pull/3302)'s reviews. Nothing in it is named for Turn Undead. Base: `main` at `fb9237782` (resolution v0.118.1, rulebook v0.347.0, encounter v0.350.0). Module `rulebooks/dnd5e/resolution` only.

## Shipped

- **A cast's `Affects` is read** (`cast_affects.go`).
  - **Creature types.** A character is humanoid. A monster says its own type. A caught creature of another type is `CastTargetOutcome.Unaffected` (its reason, "not undead", on `UnaffectedWhy`) and hears nothing of the cast: no targeted event, no save, nothing delivered.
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

## Repair after review 6581054913

- **I1. The creature type is read only when the cast names types.** A hearing-only cast (Vicious Mockery's shape) now turns a custom monster that has no type. Before, it refused with "affects only , and …". The type refusal now always names the types it asks for.
- **m1. The seam now fails closed.**
  - `Targets` stays the truth. It is the record's input, and the affected creature's own beat needs it.
  - Each target carries `Unperceived`, sampled when the cast lands. It is the caster's own sight of the target, and an answer the world cannot give counts as not perceived. Nobody can recompute it after the creatures move.
  - The record's one audience point decides from that flag which watcher may read each target (rpg-toolkit#940). That is the encounter's change to make, not this module's.
  - `CastOutcome.CasterTold()` is the only copy handed out for her eyes. It drops every unperceived target and every `UnaffectedWhy`.
  - The unsafe parts are the ones you have to ask for:
    - Unaffected is now a bool. The reason moves to `UnaffectedWhy`, which is documented as the truth's reason and never what the caster is told.
    - `Targets` holds the truth only because the record needs it. Its safe reading is through the audience point, or through `CasterTold`.
- **m2. Words.**
  - A requirement the world cannot answer refuses her cast only for a recipient she perceives, and that refusal names it. A recipient she does not perceive is left unaffected in the truth, with its reason, and she is told nothing of it. A refusal would itself tell her something unseen is there.
  - What she observes of an unaffected creature is "unaffected". The senses stay on the truth.
- **m3.** Two reads are pinned: her sight of the target, not its sight of her, and `known` read as failing closed.
- **m4.** A rolled zero under a ceiling heals nothing. This is pinned.
- **m8.** The preflight skips preparing an unaffected target. This is pinned with a stabilizing, which would otherwise refuse the monster.
- **Shield.** A reaction offer shaped like Shield is not asked of a turned holder. The Shield spell itself is not castable as a reaction at this pin.
- **m5.** The turned picture is corrected. `encounter.Routed.Dash` exists and is priced through the host's `Dasher`. A turned run needs only a run flag on `MoveDirective` and one session line, and it is not built here because call 21 decides the shape. Only the cornered Dodge needs encounter work.

## Not here, named

- **Turned's Dash and its cornered Dodge** wait on call 21, the compelled-turn picture.
  - The encounter already walks and prices a run (`Routed.Dash`).
  - The Dodge in place of an empty route is the encounter's to add. Kirk ruled on 2026-12-31 that a cornered turned creature Dodges.
- **Rulebook follow-ups:**
  - (a) Release `heal_to` and `cannot: react` from `held_back.go`, since resolution now gives `Regains` and asks `react`.
  - (b) The sheet's `SlotsLeft(Reaction)` should fold in `CannotReactOf`, as it already folds in `CannotAct`.
  - (c) Review m1 on #3302: `Fill` clears `AmountFrom`, so an `amount_from` heal that fills to 0 under a ceiling reads as `heal_to`. This is unreachable at this pin, because no status builds a `Heal` with `AmountFrom`. Resolution's cast path does not depend on it: a Total of 0 or less is never ceiled.

## Session and encounter must pass

- **The encounter (rpg-toolkit#940).**
  - `RecordCast` writes one cast beat naming every target to `audienceFor(subjectBeat, …)`, which is everyone. So an ally who cannot see the hidden undead learns of it, and session has no verb that gives the caster a different beat.
  - The encounter's `CastTargetResult` has to carry each target's `Unperceived`, so the one audience point can decide for every watcher.
  - **HARD CONDITION.** Session must not take this resolution's affects read into a cast record until the encounter can land a target's deed while leaving that target out of what a watcher is told. The record cannot simply drop the target: `RecordCast` lands the aggression law (rpg-project#493 R5) and the `attacked` deed for each target in `in.Targets` (encounter cast.go:463–470). A hidden turned undead left out of the record is still turned and still flees, but its neutral faction never turns on the caster and its mind never holds the attack. The shape this needs is a per-target "untold" on `CastTargetResult`, the first slice of rpg-toolkit#940. Which shape to use is Kirk's pick (call 22). Until then nothing that ships declares `Affects`, so none of this is reachable.
- **Follow-ups for rpg-toolkit#940:**
  - A value that a player-facing path holds should carry only the targets she is told of. The truth should be a separate input to the record.
  - `Unperceived` is sampled only for casts that declare `Affects`. So an invisible creature caught by any other area cast is still named to the caster. That was already true before this PR.
- **Session:**
  - The `LiveWorld` fakes gain `HearsVoiceOf` and `VoiceHearers`. `*encounter.Encounter` already has both.
  - The caster's preview reads `CasterTold()`, never raw `Targets`. The record waits on the hard condition above: it takes no affects read until the encounter can land an untold target's deed (call 22).
  - An `Unaffected` target carries no save and no results. Tell it as "unaffected", never its `UnaffectedWhy`.
  - Error words: a refusal's text now names only creatures the caster perceives. Session passes it through as is, and must not add names.
  - `afford.go` `shortfallForPay` / `wordActShortfall` reads only the act statuses. A reaction refused by `ErrCannotReact` (slot left, turned held) greys as "action cannot be paid for" with no reason. Kirk's "greyed with a note" ruling needs it to say turned. It should ask react statuses as well.
  - `TestSelectorProjectionClassifiesEveryDefinitionField` will name six definition fields, carried from #3302:
    - `CastAffects.CreatureTypes`
    - `CastAffects.PerceivesCaster`
    - `CastProfile.Affects`
    - `healing.Declaration.Ceiling`
    - `Ceiling.Numerator`
    - `Ceiling.Denominator`
  - The compelled driver passes the turned status as `Source` for "turned". It currently passes Commanded.
  - Carried from #3307's m3:
    - `status.IsBookkeeping` becomes `Game.Quiet` / `Game.QuietHeld`;
    - `status.View` becomes `Game.View`;
    - `QuietHeld` copies leave `HeldStatuses` before a sighting.
  - `ErrCannotReact` is new. It wraps `ErrCannotPay`.

## Evidence

- Every new test failed first. Mutants, all killed:
  - 14 on affects: types unread, hearing unread, sight unread, unknown read as no, the told copy keeping all, the set never or always asked, the unperceived mark wrong, no world passing, an unknown type passing, an unaffected target still reached, the mark not carried, any-one read as all.
  - 2 on the heal (cast ceiling ignored, step reads Amount).
  - 7 on react.
  - 2 on m1/m2.
  - Both halves of the turned arm.
- Repair mutants, all killed (18): known ignored, direction reversed, type always read, a refusal naming the hidden, the told copy carrying the reason or the hidden, the preflight preparing the unaffected, zero under a ceiling, price never asking react, the flag not carried, and the earlier affects set re-run.
- Closure mutants, all killed (6): a hidden recipient's unknown type or hearing refusing the cast, a recipient she sees going silent, a hidden unknown taken as affected.
- Gates: `go test -race ./...`, `golangci-lint`, `go fmt`, `go mod tidy` with a clean tree.

— platform agent, on behalf of KirkDiggler
