# Run — 2026-12-30 — Classes to level 3 S32: a held status grants turn capacity, and a bonus melee attack is a capacity

Slice [rpg-project#2012](https://github.com/KirkDiggler/rpg-project/issues/2012) of story [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949), the Berserker's first of seven (#2012–#2018). Base: `rpg-toolkit` `main` at [`eee39b2ea`](https://github.com/KirkDiggler/rpg-toolkit/commit/eee39b2ea).

## Shipped

- Package `capacity`: the turn's capacity vocabulary (`Type`, the constants, `Types`, `Is`, `IsActionBanked`, `Words`), moved beneath `combat` and `status`. `combat.CapacityType` and the `Capacity*` constants are aliases of it, and `combat.GrantedWords` reads `capacity.Words`. No value changed.
- `capacity.BonusMeleeAttack` (`"bonus_melee_attack"`, alias `combat.CapacityBonusMeleeAttack`): one melee weapon attack as a bonus action, with the main-hand weapon.
  - It is in the set and is action-banked.
  - Its words are "bonus melee attack".
  - The fielded ledger has a drawer for it (`BonusMeleeAttacksRemaining`), and `Reset` empties it.
  - The sheet files it under its own name.
- `status.Grant`, kind `"grant"`: a step that gives the holder's turn a count of each capacity it names.
  - `Grant.Check` refuses a grant of nothing, a key that is no capacity, a capacity only the turn's seed gives (movement, the object interaction, the death save), and a count below one.
  - Decode asks it.
  - `SayDo` says "grants 1 bonus melee attack".
- `Character.GrantFromStatus(grant)` is the one door a grant reaches a character's sheet by. It refuses a nil sheet, a grant `Check` refuses, and a sheet with no turn, all in words.
- `monster.Monster.GrantFromStatus(grant)` refuses in words and banks nothing (#2012 G1). The monster's ledger could hold the key (its TurnStart empties it); what is missing is a monster attack that spends it, and the words say so.
- `CostOfBonusMeleeAttack` (one bonus action and one banked) and `AssembleBonusMeleeAttack` (the main hand, as an ordinary attack). Both refuse a main hand that cannot make a melee weapon attack. An empty hand is an unarmed strike.

## Decided

- **One vocabulary, not two.** `status` cannot import `combat` (combat → events → status). The grant step therefore names `capacity.Type`, the same type a price's `Grants` is keyed by, rather than a status-owned spelling of the set like `TurnCost`'s turn words. Its words are `capacity.Words`, the same words `GrantedWords` uses.
- **The step's word is "grant"**, after the price's `Grants` field, and its shape is the same map, capacity → count.
- **The grant is a method on each sheet, not a function over a ledger.** `combat.TestNothingWidensACastMember` refuses turning a `combat.Ledger` back into a `*Character`. A first draft that type-switched a ledger failed it. So the character banks it, the monster refuses it, and the courier asks whichever sheet the holder has.
- **The bonus melee attack is a third key, not a qualifier on one bonus-attack capacity.** Each of the three keys is spent on its own assembly: the off-hand light weapon, the unarmed strike with the Martial Arts die, or the main hand. A creature may hold two at once (a frenzied two-weapon fighter), and spends the one it uses. A qualifier would still need a count per qualifier, which is a key under another name.
- `rpg-project#2017` G7 (a table keyed by capacity: price, static check, assembly) is the shape that makes the next one data. It is recommended when Great Weapon Master lands. Polearm Master's bonus attack with the weapon's other end, its own d4 assembly, would be a fourth key and is the evidence for that table.
- **A grant of the turn's own capacities is not built, not impossible.** Dash's price already banks movement through Grants. The first wording ("a status grants only what an action banks") gave a false reason, and the review caught it. The grant now has its own predicate, `grantBuilt`, which answers exactly what `IsActionBanked` answers today (no behavior change), and the refusal names a haste-like status as the use case that would bring it.
- **Not built: a grant heard when an action is taken.** Dread Ambusher's extra attack comes only as part of the Attack action; a TurnStart grant of `attack` would let `CostOfStrike` be paid with the action unspent. The first draft named it as a fitting user, and the review caught that too. Great Weapon Master (the bonus melee attack on a critical hit or a kill) is the example that fits.

## Found

- **#2012's "the total-ledger tests fail until both ledgers store the new key" is half true.** With the key added to the set and no drawer, `combat`'s `TestEveryDeclaredCapacityRoundTrips` and `TestEveryCapacityHasGrantedWords` failed. The character sheet's `TestEveryDeclaredCapacityRoundTripsThroughTheSheet` passed, because `grantedKey` files an unknown key under its own name. The sheet needs no alias for the new key.
- `Character.BankCapacity` writes nothing on a sheet with no turn, and says nothing. A grant written straight through it would fail silent, so `GrantFromStatus` refuses such a sheet.
- The seed and the refresh, settled by tests: the next turn's `StartTurn` empties an unspent grant, and a `RefreshForTurn` with the same turn number keeps it.
- Taking a granting status grants nothing (`Held.Take` fires no Grant). The first grant comes at the holder's next `TurnStart`. That a turn start's hearing runs after its seed is resolution's boundary (#2013 R1), not proved here.
- The old-path bridge (`toToolkitActionEconomy`) does not copy the new key, and the reverse writes only what is above zero and never deletes it. So an old-path ability neither sees nor drops a grant. Nothing on that path spends one, so it is left alone.
- rpg-toolkit#3198 (`SpendProfile.Differs`) landed on main while this was in review, reading the capacity words map this branch moved. On merging it, `Differs` reads `capacity.Nouns`, the same pair `capacity.Words` counts with. `TestEveryCapacityReadsInItsWordsInADiffer` pins that the bonus melee attack and every capacity read in words in a price's Grants, never as a quoted key. Dropping the new capacity's words fails it.
- A throwaway re-pin of `resolution` to this branch vets clean. `session`'s vet fails inside its own pinned `resolution` v0.116.1 (`status.SplitCost` returns three values on main since before this branch). That is not this change.
- Mutants, each tried and restored, all killed:
  - drop `BonusMeleeAttack` from `IsActionBanked`;
  - drop `Check`'s seeded case;
  - drop Decode's call to `Check`;
  - drop the no-turn refusal;
  - bank one less;
  - skip `Check` at the sheet;
  - the monster banks (returns nil);
  - `Reset` keeps the bank;
  - no fielded drawer;
  - a standard action instead of the bonus action;
  - accept a ranged main hand;
  - assemble the off hand;
  - `SayDo` without the words.

## Mistaken

- The first `GrantFromStatus` took a `combat.Ledger` and asserted it to `*Character`, to refuse a monster in one place. `TestNothingWidensACastMember` failed it, because a read-only cast member must never be turned back into a writer. The refusal moved onto the monster's own sheet.
