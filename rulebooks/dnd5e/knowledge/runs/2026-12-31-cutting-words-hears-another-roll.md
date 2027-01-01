# Run — 2026-12-31 — Cutting Words hears another creature's roll

This is the rulebook part of the College of Lore's Cutting Words ([rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949)). It follows Kirk's ruling of 2026-12-31 on call C1: "call 17 does not seem like throw away, it just seems like a simpler version". So attack rolls and ability checks come now, and damage later. Hearing is a fact the moment carries, which resolution fills from the encounter's voice read (rpg-toolkit#3303). The run touches the `rulebooks/dnd5e` module only.

## The shape

- **The bystander's after-the-roll moment: `status.OtherRolled`.** Another creature's d20 has been rolled and seen, and its outcome is pending. Every creature but the roller hears it.
  - It joins one family with `Rolled` (the roller, after the d20) and `OtherAttacked` (a bystander, before an attack's d20). In every moment of the family, the Choice an offer brings back applies its Mode and Bonus to that pending roll, whoever offered.
  - Its facts:
    - `roll_kind`: attack, check or save. It carries saves for Bend Luck; Cutting Words does not read them.
    - `roller` (new).
    - `roller_ally` (new): the roller's stance toward the holder. Carried but not read, since 2014 lets her cut any creature's roll.
    - `seen`: the holder sees the roller.
    - `within_60ft` (new).
    - `holder_heard` (new): the roller can hear the holder, `holder_seen`'s twin for hearing.
  - Its numbers: `roll` (the face) and `roll_total` (new).
- **The answer needs no new kind.** A Choice's `Bonus{Subtract}` already says it. The new piece is the contract that `OtherRolled`'s Choice applies its answers to the ROLLER's pending roll. `OtherAttacked` already does this for a Mode before the roll (Protection). No bystander moment after the roll existed.
- **`cutting_words` plays.** It costs the reaction and one `inspiration` use (`PoolCost`, the pool Bardic Inspiration spends). The die comes from her bard level (`Steps`: 1d6, 1d8 at 5, 1d10 at 10, 1d12 at 15). She is shown the roll as the roller has it, never the AC or DC it is rolled against, nor the outcome.
- **Damage: not yet, in its words.** A damage roll needs a pending-damage moment (dice rolled, not dealt) that is not written. It would have two forms: the dealer's own, for Valor's Combat Inspiration, and a bystander's, for Cutting Words. A roll whose outcome is known (Silvery Barbs) is a later moment again.
- **Charm immunity.** 2014 makes a creature immune to being charmed immune to Cutting Words. There is no charm-immunity fact, so it is named and not invented.

## Fail closed

- Resolution does not raise `other_rolled` yet, so the offer does not appear in a fight. The sheet says the status plays, and until resolution's PR that is true only of the rulebook.
- Once resolution raises it, a fact it leaves out answers Depends. The courier then refuses the firing in words (law 9, `ErrStatusCannotAnswer`, naming Cutting Words and the fact); it never offers on a guess.
- Resolution must pass:
  - `roll_kind` and `roller`;
  - `seen` (holder→roller Sees);
  - `within_60ft` (the roller→holder distance);
  - `holder_heard` (`Encounter.HearsVoiceOf(roller, holder)`);
  - `roller_ally` when the stance is known;
  - the numbers `roll` and `roll_total`.
- In resolution's own PR, the Choice's `Bonus` joins the roller's pending roll as a subtracted die, and the pause shows the roll without its target.

## Evidence

- **Failing first:** `CuttingWordsSuite` failed on the mark: no offer, no subtracted die, and words that said it was not in play. `BardLevelsSuite`'s two Lore tests now expect Cutting Words to play.
- **Mutants, 13 of 13 killed:**
  - saves offered;
  - checks dropped;
  - hearing, range or sight not read;
  - offered on her own roll (the first form of the test asked with facts missing and was strengthened);
  - the die added, not subtracted;
  - the die wrong at bard 5;
  - the wrong pool;
  - a bonus action for a reaction;
  - a no answered like a yes;
  - `within_60ft` not closed to yes/no;
  - `other_rolled` not an author's word.
- **Sheet diff:** the creation dump (15,606 lines) and the level 1–3 ladder are identical between `main` (`2b2d4d5a4`) and the head, apart from timestamps.
  - All 17 bards stop at level 3 with "bard level 3 requires choosing from the 2nd-level spells bard knows, and this build has none" (rpg-project#1951).
  - No shipped sheet holds `cutting_words`.
- **Gates:** module `fmt`/`tidy`/`golangci-lint` (0 issues) and `go test -race` are green. The root checks give 187, 28 and 53.
- **Consumers:** `resolution` at `main` is green against `main` and against the head. It needs rpg-toolkit#3306's one-line `SkillChecks` adaptation at `jack_of_all_trades_test.go:65`.
