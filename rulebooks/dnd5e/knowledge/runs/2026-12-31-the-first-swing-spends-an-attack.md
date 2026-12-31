# Run — 2026-12-31 — The first swing spends an attack

Slice [rpg-project#2060](https://github.com/KirkDiggler/rpg-project/issues/2060) (Kirk's ruling, [comment 8263761439](https://github.com/KirkDiggler/rpg-project/issues/2060#issuecomment-8263761439)) of story [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949). Base: `main` at [`aa64acd3e`](https://github.com/KirkDiggler/rpg-toolkit/commit/aa64acd3e).

## Shipped

- The Attack action's first swing is priced as the action plus the strike, with nothing netted.
  - It costs the action, spends `attack:1` and banks the action's whole grant.
  - `SpentCapacity` therefore says `attack`, as every later swing does.
  - Source: [spend_profile.go](../../character/spend_profile.go), [first_swing_spends_test.go](../../character/first_swing_spends_test.go).
- The gate counts what a price banks of a key beside what is left of it, and nets the two when it pays.
  - Only the difference is written. A spend and grant that cancel (a level-1 fighter's attack) write nothing, as before.
  - Source: [gate.go](../../combat/gate.go), [shortfall.go](../../combat/shortfall.go), [gate_spend_what_it_banks_test.go](../../combat/gate_spend_what_it_banks_test.go).

## Decided

- **The netting moves to the paying door, not to a reader** ([comment 8263801297](https://github.com/KirkDiggler/rpg-project/issues/2060#issuecomment-8263801297)).
  - The price now says what the swing spends; `Pay` nets when it charges.
  - Netting inside `Pay` rather than spending first and banking after keeps the sheet's writes the same. Spending first would have left an `attack: 0` entry on a level-1 fighter's saved sheet where before there was none ([gate.go](../../combat/gate.go)).
- **Capacity rows still list a row whose price cannot be paid now.**
  - The lead asked for those rows to be filtered.
  - Session already sends such a row as an offer with its shortfall ("no bonus action left"). I asked before building it, and it is not in this PR ([attack_capacity_rows.go](../../character/attack_capacity_rows.go)).

## Found

- **Kirk's pointer, read at the door.** Resolution records what the door charged (`cast.paid`). Reading `spends` from that, not from the definition, would make #3280's opportunity-attack override unnecessary. That is resolution's change to make, not built here ([rpg-project#2060 comment](https://github.com/KirkDiggler/rpg-project/issues/2060#issuecomment-8263801297)).
- **The price sweep now skips a spend the same price banks in full.** `TestEveryPriceIsShortOfEachEntryInTurnAndPayRefusesTheSame` cannot make a price short of what the price banks itself ([every_price_shortfall_test.go](../../character/every_price_shortfall_test.go)).
- **Mutants: 8/8 killed** ([gate_spend_what_it_banks_test.go](../../combat/gate_spend_what_it_banks_test.go)):
  - the check without the grant;
  - a gross spend, and a gross bank;
  - a zero spend written, and a zero bank written;
  - the strike's capacity dropped from the merge;
  - the action's grants dropped from the merge;
  - no capacity in the merge.
- **Nested probes, against main's rulebook** ([status.md](../../../../docs/status.md)):
  - resolution on main: 2076 pass / 0 fail, both;
  - session `feat/1949-session-integration`: 4232 pass / 6 fail, both, the same 6 that already fail.

## Mistaken

- **My picture proposed filtering the rows without reading session's offers.** Session already shows an unpayable row with its reason ([attack_capacity_rows.go](../../character/attack_capacity_rows.go)).
