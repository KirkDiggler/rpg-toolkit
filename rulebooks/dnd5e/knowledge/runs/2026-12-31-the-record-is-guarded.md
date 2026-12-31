# Run — 2026-12-31 — the Attack action's record is guarded, before Flurry's flip

This run fixes the two must-fix items, and two of the follow-ups, that rpg-toolkit#3247's review left before Flurry of Blows leaves the not-in-play list ([the list](https://github.com/KirkDiggler/rpg-project/issues/2060), [the review](https://github.com/KirkDiggler/rpg-toolkit/pull/3247#pullrequestreview-6573046421)). It is part of [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949), starts from `main` at [`b72a4ca31`](https://github.com/KirkDiggler/rpg-toolkit/commit/b72a4ca31), and touches the `rulebooks/dnd5e` module only.

## Shipped

- **`notinplay.Unlist` panics outside a test binary** (`testing.Testing`). Its doc now says what is true: being internal does not make the package test-only. ([rpg-project#2060](https://github.com/KirkDiggler/rpg-project/issues/2060))
- **A spend profile that costs a record does not validate.** The gate refuses it, and `Pay` drains nothing. A grant may bank the record, and a requirement may read it. ([rpg-project#2060](https://github.com/KirkDiggler/rpg-project/issues/2060))
- **`combat.ActionEconomy.AttackActionsTaken` is finished:**
  - the `Attack` combat ability banks the record;
  - the character's bridge carries it both ways;
  - `Reset` empties it, and a test holds that.

  ([rpg-project#2060](https://github.com/KirkDiggler/rpg-project/issues/2060))
- **The whole-turn test reads the paid row:** the row's weapon is the unarmed strike, and its damage dice are read through the holder's statuses. ([rpg-project#2060](https://github.com/KirkDiggler/rpg-project/issues/2060))

## Decided

- **Finish the field, not delete it.** The fielded ledger's rule is that every declared capacity round-trips (`TestEveryDeclaredCapacityRoundTrips`): without the field, a monster's ledger would drop a grant of the record without a word. The `Attack` ability is the one other place the Attack action is taken, so it banks the record as `CostOfAttack` does, and the bridge carries the record so the ability's detached economy neither loses nor invents it. ([rpg-project#2060](https://github.com/KirkDiggler/rpg-project/issues/2060))
- **A record is refused as a cost, not as a grant or a requirement.** The price banks the record and Flurry requires it; only spending it would erase the fact. ([rpg-project#2060](https://github.com/KirkDiggler/rpg-project/issues/2060))
- **The record is the wrong home for a fact that outlives its holder's turn.** The review found it right for "when you take the Attack action" (two-weapon fighting, Martial Arts' bonus strike, Polearm Master, War Priest), but wrong in two places:
  - Sneak Attack's once per turn: the bank is replaced at the holder's turn start, so a record banked on one enemy's turn would refuse a legal Sneak Attack on the next enemy's turn;
  - "has not taken a turn in this fight": every turn's end empties the bank.

  `capacity.AttackActionTaken`'s doc says so. ([rpg-project#2069](https://github.com/KirkDiggler/rpg-project/issues/2069))

## Found

- **The club mutant cannot be killed by the dice alone.** At monk 2 a club rolls 1d4, and the Martial Arts die is 1d4. The test asserts the row's weapon as well as its dice. ([rpg-project#2060](https://github.com/KirkDiggler/rpg-project/issues/2060))
- **The gate still has two voices.** Capacities speak player words; slots and pools still say "bonus_action: 1 needed, 0 left" and "ki: 1 needed, 0 left". It is named here, not built. ([rpg-project#2060](https://github.com/KirkDiggler/rpg-project/issues/2060))

## Mistaken

- **#3247 wrote "test-only" and "nothing spends it" as comments, with nothing to enforce either.** The review compiled a non-test import of `Unlist` and a profile that spent the record. A claim in a comment that something "cannot" or "only" happens is now held by a guard, with a test that runs the forbidden thing. ([rpg-project#2060](https://github.com/KirkDiggler/rpg-project/issues/2060))
