# Run — 2026-12-31 — Casting fixtures hold what they pay with; one payer check

[rpg-project#2044](https://github.com/KirkDiggler/rpg-project/issues/2044) and the three closure Minors of rpg-toolkit#3205 on [rpg-project#2039](https://github.com/KirkDiggler/rpg-project/issues/2039), part of [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949). Module `rulebooks/dnd5e/resolution`.

## Shipped

- **The fixture pays and gives nothing (#2044 item 1).** `paidHonestly` only builds the cost: the actor as payer, the description's price, the spell's turn. The slot and the turn moved into the casting fixtures (`caster`: first turn, a level-5 caster's slots), applied where each suite builds a caster. A scene with nothing to pay with is refused with `ErrCannotPay` (`TestASceneWithNothingToPayWithIsRefused`). Removing the writes failed 134 tests until each caster was made one; no assertion changed.
- **One payer check (#2044 item 2).** `Input.validateDescribedPayer` holds every machine that answers `describedUser` (a cast, a gift, an effect) to "the one who uses it pays", in preflight, as `ErrBadAction`. It replaces three copies: the gift's, `validateEffectPayer`, and the cast's `ErrBadCost` check at the payment. The cast's payer case in `TestCostedCastRequiresCompleteDeclaration` now expects `ErrBadAction`.
- **End to end in resolution (#2044 "not verified").** A cast, a thing's activation (a ring's Second Wind) and a reaction's effect, each paid by another, are refused before anything is paid (`TestTheOneWhoUsesADescriptionPaysForIt`). Session's doors themselves are another module and are not exercised here.
- **A name that says what it proves (#2044 item 3).** `TestAMonsterAsPayerOfAnEffectsCostIsRefused` is `TestAMonsterSheetCannotPayAPoolPrice`.
- **The kinds test claims what it holds (#2039 Minor 1).** Its comment no longer says it catches an answer nobody reads: an answer needs only a sample, and which answers each door joins is declared nowhere a test can walk.
- **The check door is witnessed (#2039 Minor 3).** `checkWitness` holds `MakeCheck` and `ResumeCheck` to the told-once law, across a check's own pauses (owed by frozen bytes).

## Found

- **The check door told no giving.** Witnessing it broke the law at once: a held status's apply step on a check (wearying's exhaustion) was given and told nowhere. `CheckOutput.Given` now tells it, as a boundary's `Given` does, from `courier.untoldGivings`, on a finished check and on a pause (the frozen courier carries no givings, so a resume does not tell them again). Pinned in `TestAStatusApplyStepDeepensExhaustionOncePerGiving`; dropping the fill breaks the law. Session does not read `CheckOutput.Given` yet.
- **#2039 Minor 2 is unreachable, so the code it would pin is gone.** A resumed cast re-telling what its paused output told needs a frozen outcome holding targets the pause told. The frozen outcome holds only the targets reached before the strike, and a spell attack has one target (the rulebook refuses more: "spell attack cast requires one creature"), so there are none. Clearing them on the resume (`frozenCastStatus.Told`) was an equivalent mutant; it is removed. A cast whose attack reaches several targets would freeze targets its pause told, and the law fails that call.

## Mutants

Killed: each of the cast, the gift and the effect taken out of the payer check; the check's `Given` dropped. Equivalent and removed: the resume's clearing of told targets.

## Mistaken

- None this run.
