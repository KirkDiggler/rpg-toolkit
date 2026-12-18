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
- Left different, outside the judge — a wait: the hand-written Dodging announced no next-turn wait; the rebuilt one announces `NextTurnAwaited` (its holder, its application, `next-turn`) when it is first attached and again when its holder's fight ends — [rpg-project#1870](https://github.com/KirkDiggler/rpg-project/issues/1870).
- Left different — chain keys: the hand-written Dodging added its steps as `dodging_disadvantage` and `dodging_dex_advantage`; the rebuilt one adds them under each part's output id. No code reads a key but the chain itself — [rpg-project#1870](https://github.com/KirkDiggler/rpg-project/issues/1870).
- Left different — the status view: it named no source member for the hand-written Dodging; it names the holder for the rebuilt one — [rpg-project#1870](https://github.com/KirkDiggler/rpg-project/issues/1870).
- Left different — the removal: the hand-written one named the member and the ref; the rebuilt one also names a source (the holder) and an application (the Dodge ability's id) — [rpg-project#1870](https://github.com/KirkDiggler/rpg-project/issues/1870).
- Left different — a refused removal: the hand-written Dodging stayed applied when its removal's publication was refused; the rebuilt one is detached — [rpg-project#1870](https://github.com/KirkDiggler/rpg-project/issues/1870).
- Left different — the told answer: the hand-written held rule's answer carried the attack mode `disadvantage`; the rebuilt one's carries none, and no row shows it — [rpg-project#1870](https://github.com/KirkDiggler/rpg-project/issues/1870).
- Left different — the roll's frame: the hand-written Dodging applied from the frame's list of what its holder holds; the rebuilt part also needs the frame to carry the holding's detail, and refuses the roll without it. Both fail closed — [rpg-project#1870](https://github.com/KirkDiggler/rpg-project/issues/1870).
- Left different — the saved shape: the hand-written Dodging stored its ref as a string with its member; the rebuilt one stores the ref as an object, with its role, origin, parts and their states — [rpg-project#1870](https://github.com/KirkDiggler/rpg-project/issues/1870).
- Left different — making it from its ref: the hand-written Dodging could be made from its ref alone (as an attack's `OnHit` would); the rebuilt one is refused, "JSON value is required" — [rpg-project#1870](https://github.com/KirkDiggler/rpg-project/issues/1870).

## Mistaken

- None observed — [rpg-project#1870](https://github.com/KirkDiggler/rpg-project/issues/1870).
