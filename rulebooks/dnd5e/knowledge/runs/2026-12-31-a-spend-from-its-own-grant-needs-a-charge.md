# Run — 2026-12-31 — A spend from its own grant needs a real charge

Two leftovers from rpg-toolkit#3285's review ([review 6578411514](https://github.com/KirkDiggler/rpg-toolkit/pull/3285#pullrequestreview-6578411514)), slice [rpg-project#2060](https://github.com/KirkDiggler/rpg-project/issues/2060). Base: `main` at [`88f314415`](https://github.com/KirkDiggler/rpg-toolkit/commit/88f314415).

## Shipped

- **`SpendProfile.Validate` refuses a price that spends a capacity wholly from what it banks itself and charges nothing else.**
  - "Nothing else" means no slot, no pool, and no capacity spent beyond its own grant.
  - Such a price was payable from an empty bank, wrote nothing, and still said it spent.
  - The first swing spends the action beside its attack, so it is still a price ([spend_profile.go](../../combat/spend_profile.go)).
- **The reverse direction of the grant test.** A price that banks an attack does not pay for an off-hand attack. This kills the review's surviving mutant, the gate crediting the attack grant to every capacity ([gate_spend_what_it_banks_test.go](../../combat/gate_spend_what_it_banks_test.go)).

## Decided

- **The refusal is at `Validate`, not at the gate's check.** `Shortfall` and `Pay` already refuse a profile that does not validate, so the refusal reaches every door. It also comes before any ledger is asked, as for every other malformed price ([spend_profile.go](../../combat/spend_profile.go)).

## Found

- **No rulebook price trips the rule.** The whole module is green, including the every-price shortfall sweep ([every_price_shortfall_test.go](../../character/every_price_shortfall_test.go)).
- **Mutants: 5/5 killed** ([gate_spend_what_it_banks_test.go](../../combat/gate_spend_what_it_banks_test.go)):
  - the check not called;
  - `>=` for `>`;
  - slots not counted as a charge;
  - pools not counted as a charge;
  - the attack grant credited to every key.
- **Nested probes, identical to main's rulebook** ([status.md](../../../../docs/status.md)):
  - resolution on main: 2076 pass / 0 fail;
  - session `feat/1949-session-integration`: 4232 pass / 6 fail, the same 6 that already fail.

## Mistaken

- Nothing this run.
