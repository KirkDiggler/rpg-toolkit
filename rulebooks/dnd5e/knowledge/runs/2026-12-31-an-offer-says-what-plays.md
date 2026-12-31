# Run — 2026-12-31 — an offered subclass says what it gives, and what of it plays, before the pick

Two reviews named the gap. Thin subclasses were offered with no word that some of their parts do not play. And before the pick, the offer showed only "Assassin" and a line of flavour: "Not yet implemented." appeared only afterwards, on the sheet ([rpg-project#2081](https://github.com/KirkDiggler/rpg-project/issues/2081), [the rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/2081#issuecomment-8252545403)).

This run is part of [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949), starts from `main` at [`4ce63971d`](https://github.com/KirkDiggler/rpg-toolkit/commit/4ce63971d), and touches the `rulebooks/dnd5e` module only.

## Shipped

- **`choices.Gives` / `choices.SubclassGives`.** Each part a level's rows and a creation subclass's modifications give:
  - in a player's words: the status's title, the feature's name, the spell's name, the tool's name, the choice's label;
  - with `Plays` read from the rulebook's own marks: `status.SaysNotInPlay`, `features.NotInPlay`, `spells.Data.NotYetImplemented`.

  ([rpg-project#2081](https://github.com/KirkDiggler/rpg-project/issues/2081))
- **`SubclassRequirement.Gives`.** It is filled where the offer is built, one entry per offered subclass and none for a held-back one, so creation, a level and `NextLevelRequirements` all carry it. ([rpg-project#2081](https://github.com/KirkDiggler/rpg-project/issues/2081))
- **`Character.SubclassGives`.** It is the same derivation, level by level, for the subclass the sheet holds. ([rpg-project#2081](https://github.com/KirkDiggler/rpg-project/issues/2081))
- **A sweep over every offered subclass** (12 today). Each is taken through the public path, and the offer must equal what the level puts on the sheet: statuses, features, armour, weapon and tool proficiencies, and every offered spell held. The creation golden moved only by the new field. ([rpg-project#2081](https://github.com/KirkDiggler/rpg-project/issues/2081))

## Decided

- **This level only, not through 3.** No subclass has a row past the level it is chosen at; only domain spells come at 3 and 5, and they arrive as those levels are taken. A list "through 3" would show nothing more and would read as complete. Later features become honest once they are rows. ([rpg-project#2084](https://github.com/KirkDiggler/rpg-project/issues/2084))
- **One primitive, at the offer's home.** "An offer says what it gives and what of it plays" is `Gives` over grants. It serves:
  - a class offered at creation;
  - the level a sheet is about to take (monk 2: Flurry of Blows, not in play; **corrected:** Deflect Missiles is a monk 3 row, beside the tradition);
  - a feature's options.

  Only the subclass offer and the sheet use it now; the other uses are named. ([rpg-project#2081](https://github.com/KirkDiggler/rpg-project/issues/2081))
- **The martial domains' weapon proficiency says "martial"**, what the sheet holds, not the picker's "martial-melee"/"martial-ranged". Nothing else read that field. ([rpg-project#2081](https://github.com/KirkDiggler/rpg-project/issues/2081))

## Found

- **Three domains give parts in code, not rows:**
  - Light: Warding Flare (the status and the feature);
  - Tempest: Wrath of the Storm (both);
  - Trickery: Blessing of the Trickster.

  The sweep allows exactly these as `givenByCode`, a list that can only shrink. ([rpg-project#2083](https://github.com/KirkDiggler/rpg-project/issues/2083))
- **A 2014 feature with no row cannot be derived** (War Priest, Dragon Ancestor). Saying it needs a mark in the row. ([rpg-project#2084](https://github.com/KirkDiggler/rpg-project/issues/2084))
- **The wire drops it.** Session's level choice and the protos' subclass option carry no parts, and rpg-api creation keeps a second list of subclasses. This is named for the integration list, not built. ([rpg-project#2081](https://github.com/KirkDiggler/rpg-project/issues/2081))
- **rpg-project#1949 holds 100 sub-issues, GitHub's limit.** #2084 is filed under #2081 instead. ([rpg-project#2084](https://github.com/KirkDiggler/rpg-project/issues/2084))

## Mistaken

- **The first sweep diffed the whole level.** At monk 3 that counted the class's own Deflect Missiles row as the tradition's. The sweep now takes away what the class rows give at that level. ([rpg-project#2081](https://github.com/KirkDiggler/rpg-project/issues/2081))
