# Run — 2026-12-31 — An offer names a later step's pick

What rpg-toolkit#3251 left, from the [closing comment](https://github.com/KirkDiggler/rpg-project/issues/2077#issuecomment-8255564469) on [rpg-project#2077](https://github.com/KirkDiggler/rpg-project/issues/2077). Base: `main` at [`25e4635b7`](https://github.com/KirkDiggler/rpg-toolkit/commit/25e4635b7).

## Shipped

- **The offer sweep samples by default.** `TestEveryOfferAnsweredFromItselfIsAccepted` enumerates every draft and builds one in 61 of each class's (419 drafts, about 3 s under `-race`).
  - The full 25,232 drafts run with `go test ./character -run TestEveryOfferAnsweredFromItselfIsAccepted -sweep.full`, about 50 s. The flag goes after the package.
  - Its line in `.github/testbudget/rulebooks/dnd5e.allow` is gone.
- **An earlier step's offer names a later step's pick.** `heldNow.later`, filled by `Draft.heldBefore`, gives the later source that picked an option. `offerHeld` leaves that option offered and says so in the same parenthesis as what is held:
  - "Choose a musical instrument proficiency (Bagpipes is your Bard pick)";
  - "Choose 2 skills (Insight and Religion are already yours; Acrobatics, Athletics, Deception and Stealth are your Rogue picks)".

  A sheet's level passes no `later`, so its offer is unchanged.

## Decided

- **The note is said only where it is true.** The later pick is on the draft as it stands. If two later sources picked the same option, the later of the two is named; both statements would be true.
- **The option stays offered.** A duplicate is the later step's to change, so the earlier step may take it. The note tells the player which step they will be sent back to.

## Found

- The four door mutants the reviewer left (`IsRaceComplete`, `IsBackgroundComplete`, and `ValidateChoices` on raw race and background rows) were equivalent on the rulebook's own rows: no race or background question has fewer options left than its count.
  - The `levelRows.grants` seam already existed. With the Fighter granting every tool a question offers, the Dwarf's tool and the Outlander's instrument are not asked. A door reading raw rows would still ask them.
  - All four are killed.
- **Mutants, each tried and restored, all killed:**
  - the four doors on raw rows;
  - the tool, language and skill copies dropped in `offerHeld`;
  - the later note not said;
  - the plural wrong;
  - an own step counted as later;
  - notes off.
- **Sample check:** with the count-reduction mutant from #3251's round 2, the sample at stride 61 still strands drafts (3 of 419).
