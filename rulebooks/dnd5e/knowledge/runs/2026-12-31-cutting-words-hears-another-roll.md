# Run — 2026-12-31 — Cutting Words hears another creature's roll

This is the rulebook part of the College of Lore's Cutting Words ([rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949)). It follows Kirk's ruling of 2026-12-31 on call C1: "call 17 does not seem like throw away, it just seems like a simpler version". So attack rolls and ability checks come now, and damage later. Hearing is a fact the moment carries, which resolution fills from the encounter's voice read (rpg-toolkit#3303). The run touches the `rulebooks/dnd5e` module only.

## The shape

- **The bystander's after-the-roll moment: `status.OtherRolled`.** Another creature's d20 has been rolled and seen, and its outcome is pending. Every creature but the roller hears it.
  - It joins one family with `Rolled` (the roller, after the d20) and `OtherAttacked` (a bystander, before an attack's d20). In every moment of the family, the Choice an offer brings back applies its Mode and Bonus to that pending roll, whoever offered.
  - Its facts:
    - `roll_kind`: attack, check or save. It carries saves for Bend Luck; Cutting Words does not read them.
    - `roller` (new).
    - `roller_ally` (new): the roller's stance toward the holder. Cutting Words offers only when it is No (second push, below).
    - `seen`: the holder sees the roller.
    - `within_60ft` (new).
    - `holder_heard` (new): the roller can hear the holder, `holder_seen`'s twin for hearing.
  - Its number: `roll` (the face). The first push also carried `roll_total`; the second removed it (below).
- **The answer needs no new kind.** A Choice's `Bonus{Subtract}` already says it. The new piece is the contract that `OtherRolled`'s Choice applies its answers to the ROLLER's pending roll. `OtherAttacked` already does this for a Mode before the roll (Protection). No bystander moment after the roll existed.
- **`cutting_words` plays.** It costs the reaction and one `inspiration` use (`PoolCost`, the pool Bardic Inspiration spends). The die comes from her bard level (`Steps`: 1d6, 1d8 at 5, 1d10 at 10, 1d12 at 15). She is shown the roll's kind and its d20 face, never its total, the AC or DC it is rolled against, nor the outcome.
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
  - the number `roll`, and no total.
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

## Second push — matching the designs, after review 6581082211

This push merges `origin/main` after rpg-toolkit#3308 (Song of Rest). The bard prose is rewritten: Jack, Song of Rest and Cutting Words all play, and Lore's skills are a question on the college's row. The push then matches rulings already made.

- **A hostile bard on an enemy's roll.** Both bard designs say Cutting Words is "a hostile bard on an enemy's roll" (the bard level-1 design; the post-roll design's R5 and shelf). So the offer's when reads `roller_ally: no`, and her allies' rolls never prompt her. An unsaid stance answers Depends.
- **Face only (post-roll R7).** R7: "The target AC is not on it. … a window that leaked it would tell a player whether their swing lands before they choose, which is the whole decision."
  - On an attack against her ally, the total says hit or miss, because she knows the AC. It also shows the roller's attack bonus.
  - On a check, the total shows the roller's modifier, and in a contest with her ally it tells the outcome.
  - On a save, the total shows the save modifier.
  - So `roll_total` is removed. The moment carries the face (`roll`) only.
- **The check knows what a bystander's moment carries.** `bystanderCarries` in `status/bystander_facts.go` is a table, and `Game.Check` refuses an effect or ending narrowed by a fact outside it, naming the fact and the row.
  - `other_rolled`: roll_kind, roller, roller_ally, seen, within_60ft, holder_heard.
  - `other_attacked`: the attack's facts as resolution assembles them, target_holds, and the bystander's target_ally, beside_holder, seen, shield and armored.
  - The review's three probes are now refused in words: `within_30ft` and `armored` on other_rolled, and `roller_ally` on other_attacked.
- **The baked distance.** `within_60ft` is a fixed fact, so a second user at 30 ft is refused at load, which is honest. Follow-up: a real distance on a bystander's moment that a when can bound. It is not built here.
- **c12 pinned.** `holder_heard` and `roller_ally` each refuse "maybe", beside `within_60ft`. (`seen` is not a closed yes/no word in decode today; that is not widened here.)

Evidence for this push is in the PR body.
