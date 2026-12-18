# Run — 2026-12-18 — Dodging rebuilt from parts

Slice [rpg-project#1870](https://github.com/KirkDiggler/rpg-project/issues/1870) of [rpg-project#1859](https://github.com/KirkDiggler/rpg-project/issues/1859), piece 3 of 3 of "Dodging rebuilt". Base: `rpg-toolkit` `main` at [`36f513314`](https://github.com/KirkDiggler/rpg-toolkit/commit/36f513314).

## Shipped

- The hand-written Dodging was printed first, as the judge: `Example_wishedDodging` at `d9518e3a` says, in seventeen steps, its rolls, what is told with each row's reason, its endings with their reason words, what is held, its display, and a save and load. Its output is kept as `conditions/testdata/wished/dodging_judge.txt`, and `TestTheRebuiltDodgingAnswersAsTheJudge` holds the rebuilt Dodging to every line, word for word — [rpg-project#1870](https://github.com/KirkDiggler/rpg-project/issues/1870).
- The registry's Dodging is one named list of parts in Go beside its entry, kept by its own record: disadvantage on attacks against its holder, advantage on its holder's `dex` saving throws, and endings at its holder's turn start (`turn_start`) and at a rest (`rest`). It bears on no own action, answers attacks against its holder, and carries the sentence "The target is dodging". The hand-written type, its saved data and its held rule are gone — [rpg-project#1870](https://github.com/KirkDiggler/rpg-project/issues/1870).
- A named entry that answers attacks against its holder may carry the sentence a person wrote for why its row applies; the registry refuses it on an entry not told from its parts against its holder — [rpg-project#1870](https://github.com/KirkDiggler/rpg-project/issues/1870).
- The Dodge ability gives Dodging through `CreateFromRef` with `combatabilities.DodgingIdentity`: member and address source the user, application the ability's id, origin the Dodge ability used by the user — [rpg-project#1870](https://github.com/KirkDiggler/rpg-project/issues/1870).
- A test holds `testdata/wished/dodging.json`'s parts equal to the entry's; a sheet saved with the hand-written Dodging is refused on load — [rpg-project#1870](https://github.com/KirkDiggler/rpg-project/issues/1870).

## Found

- Stages: the disadvantage on an attack against the holder entered the attack chain at `StageConditions` (through `applyHeldAttack`) and enters it at `StageFeatures` (the part's attachment); the advantage on a `dex` save entered and enters at `StageConditions`. No chain step in this module reads the edge lists while the chain runs, so no roll's outcome differs; with another edge added at conditions, Dodging's entry now comes earlier in the list — [rpg-project#1870](https://github.com/KirkDiggler/rpg-project/issues/1870).
- One judge line needed the new authored sentence: told before attacking the holder (and a self-attack, told against its target), the hand-written row said "The target is dodging" and a row from the part says "always" — [rpg-project#1870](https://github.com/KirkDiggler/rpg-project/issues/1870).
- Left different, outside the judge: the record's address now has a source (the holder) and its removal names it and the application ("member-1", "member-1-dodge"), where the hand-written one named neither; the stored `ref` is an object, where the hand-written one wrote a string; the status view names the holder as Dodging's `SourceMember`, where it named none; a refused removal publication leaves the record unattached, where the hand-written one stayed applied; its held rule's answer carries no attack mode; and a Dodging made from its ref with no config (an attack's `OnHit` naming it) is refused, "JSON value is required" — [rpg-project#1870](https://github.com/KirkDiggler/rpg-project/issues/1870).

## Mistaken

- None observed — [rpg-project#1870](https://github.com/KirkDiggler/rpg-project/issues/1870).
