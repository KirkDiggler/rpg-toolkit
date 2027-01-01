# Run — 2026-12-31 — Overlap ranked by potency (`PotentBy`)

Part of story [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949): the "keep the greater" shape that Song of Rest's `rest_song` waits on. Base: `rpg-toolkit` `main` (`mechanics/effects` unchanged since `v0.10.2`). The tag is minted at merge and named on the issue then. Reshaped after review [6580877162](https://github.com/KirkDiggler/rpg-toolkit/pull/3309#pullrequestreview-6580877162) found the first shape dropped the weaker giving.

## Shipped

- `Status` gains `PotentBy`, which is legal only on `Overlap`. It names the `Given` value by which an Overlap status's copies are ranked, and it is the one value of `Given` the leaf reads. Every copy is still held. The most potent held copy answers, and on a tie the later one answers. When it ends, the next most potent takes over. `Check` refuses a `PotentBy` on any other Again ([rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949)).
- The choice lives where Overlap's "earlier copy counts" check lived. `Held.answering` picks one copy per Overlap name; the first copy's `PotentBy` ranks the name. A copy that does not answer says "a more potent song already counts" (`CauseOverlap`) ([held.go](../../held.go), [potent.go](../../potent.go)).
- `Potency(held, given)` is the comparison:
  - whole numbers compare by value: int, int64, float64 or `json.Number`, finite, with no fraction ("3.0" is 3), at most a million either way;
  - dice `NdS`/`dS` (1 to a million of each) compare by average.

  A number against dice, `1d0`, `+Inf`, NaN, fractions and anything else are refused in words ([potent.go](../../potent.go)).
- `Held.Outranks(given)` reports whether the giving would be the answering copy once taken. Take holds it either way. Take refuses, with nothing changed, a giving that cannot be ranked with the copies held, or one that lacks its value ([potent.go](../../potent.go)).

## Decided

- **Potency is Overlap's selector, not a sixth Again.** 2014 says the most potent applies "while their durations overlap": the weaker keeps waiting. Overlap already held each copy and handed over when one ended, so a take-time mode beside it would be a second way to say the same thing (review [6580877162](https://github.com/KirkDiggler/rpg-toolkit/pull/3309#pullrequestreview-6580877162)).
- **A tie goes to the later copy.** This follows the PHB errata ("or the most recent effect applies if the castings are equally potent"), as the reviewer remembers it: fairly sure of the wording, not checked against print. Flipping it is one line, `tieGoesToTheLater` ([potent.go](../../potent.go)).
- **A copy that takes over fires nothing**, as Overlap's next copy does for `blessed` today. A waiting copy's Taken effects are silenced when it is given, because Taken fires on the newest copy, which does not answer. So a copy that starts waiting never fires its one-time Taken effects, even when it later takes over ([potent_test.go](../../potent_test.go)).
- **Dice compare by average; a flat number against dice is refused** — the same order as `Use.DamageDice` ([rpg-project#2036](https://github.com/KirkDiggler/rpg-project/issues/2036)).
- **Copies that cannot be ranked fail closed.** This applies to a Held built by hand, since Take refuses such a giving: no copy of that name answers, and each says why ([potent_test.go](../../potent_test.go)).

## Found

- **Overlap without `PotentBy` is unchanged.** The existing Overlap tests (`AgainSuite/TestOverlapTheOldestAnswers`, `when_test`) pass unedited. The consumer suites are on the PR ([rpg-toolkit#3309](https://github.com/KirkDiggler/rpg-toolkit/pull/3309)).
- **The rulebook's follow-up is smaller under this shape.**
  - It needs `potent_by` in its decode (`decode.go`).
  - None of the Ignore-side switches change: a ranked copy is never refused for being held, so `RefusesGiving` (`status/refusal.go`) and the doors that follow it (`casts.go`, `statuses.go`, `inspiration.go`, resolution's `give_status_statuses.go`) stay as they are, and so does `heldOnce`.
  - One new case: Take refuses a giving that cannot be ranked (a number against dice). The doors ask `RefusesGiving` before paying, and that question is by id, before the values are filled, so a mixed giving would be refused after paying. The rulebook's compiler can close that by holding a `potent_by` hole to one kind (dice or number).

  ([rpg-toolkit#3309](https://github.com/KirkDiggler/rpg-toolkit/pull/3309))

## Mistaken

- **The first shape, a take-time `most_potent` Again, dropped the weaker giving.** Under it, a 1d8 followed by a 1d6 left nothing held once the 1d8 ended, against the rule. Review caught it; the shape was rebuilt as above ([review 6580877162](https://github.com/KirkDiggler/rpg-toolkit/pull/3309#pullrequestreview-6580877162)).
