# Run — 2026-12-31 — A cleric domain gives from its row

[rpg-project#2083](https://github.com/KirkDiggler/rpg-project/issues/2083), part of [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949). Base: `main` at [`ff4cd056d`](https://github.com/KirkDiggler/rpg-toolkit/commit/ff4cd056d).

## Shipped

- **Each domain's level-1 row (`classes.GetSubclassGrants`) gives what code gave:**
  - Light: the Warding Flare feature, and its `warding_flare` status;
  - Tempest: the Wrath of the Storm feature, its `wrath_of_the_storm` status, heavy armour and martial weapons;
  - Trickery: Blessing of the Trickster;
  - Life and Nature: heavy armour;
  - War: heavy armour and martial weapons;
  - Death, which is not offered: martial weapons.
- **`classes.StatusRef.From`:** what a held status records it came from, when that is not the row's own class or subclass. The domain reactions record their feature, as before. `givenFrom` reads it, for any row at any level.
- **Deleted:**
  - `bornHolding`'s cleric switch;
  - the three domain features in `compileFeatures`, which now reads the class's and subclass's level-1 rows;
  - both armour and weapon switches in `compileProficiencies`;
  - `choices.GrantedProficiencies` entirely, since its tools and skills were never set;
  - the offer sweep's `givenByCode`, its ceiling and `TestGivenByCodeOnlyShrinks`.

## Decided

- **No new kind.** `classes.Grant` already carried features, statuses, armour and weapons for any subclass at any level, and `choices.Gives` already derived an offer from it. What a subclass gives outright is its row's, never a modification. The modifications keep domain spells, cantrips, added choices and equipment options.
- **The offer changed where it was wrong or silent:**
  - Light, Tempest and Trickery now name their feature (and Light and Tempest their status).
  - A domain's armour and weapons are said before its domain spells, because row parts come before modification parts. `TestTheWarDomainsProficienciesAndSpellsPlay`'s comment already said that order.
  - The creation golden moved only in the cleric domains' `gives`.

## Found

- **Before and after, every class × subclass sheet at levels 1–3 is byte-identical.** That is 42 sheets, built through the public path and saved with `ToData` (timestamps zeroed).
  - Two lines stop early on both sides, because the probe's answer helper cannot answer them: ranger at level 2 and the Draconic Bloodline at 3. Every cleric domain runs 1–3.
  - The moved parts are on those sheets. Light's `warding_flare` still records `ref:dnd5e:features:warding_flare`.
- The creation sweep, exhaustive on this base, covers 25,232 drafts with 0 stranded.
- **Mutants, each tried and restored, all killed:**
  - `From` ignored;
  - Light's feature dropped;
  - Trickery's row dropped;
  - creation features read from the class's rows only;
  - Life's and Nature's heavy armour dropped;
  - War's martial weapons dropped.
- **A fault in my own mutant runner:** across several packages it reported SURVIVED whenever any package said `ok`. It now checks for a failure first.
