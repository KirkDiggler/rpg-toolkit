# Run — 2026-12-31 — the strike carries what the target holds, and a quiet status is told nowhere

Resolution's half of [rpg-project#2066](https://github.com/KirkDiggler/rpg-project/issues/2066), story [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949). The rulebook half is [rpg-toolkit#3289](https://github.com/KirkDiggler/rpg-toolkit/pull/3289) (`rulebooks/dnd5e` v0.341.0). Base: `main` at `20d78fef5`. Module `rulebooks/dnd5e/resolution` only.

## Shipped

- **The pin moves to rulebook v0.341.0.** What it broke moves onto the call's game (`Input.Game`, the world's game when the host built one). Resolution builds no rulebook-only game for any of these reads, and every call already refuses a missing game (`ErrNoGame`), so there is no door where a world game is not at hand. The one rulebook read left is the static rulebook list `seenHolding` titles a sighting's told ids from. A told world status that cannot be given again there is titled by its id in words, not its author's name.
  - `IsBookkeeping` becomes the record's own `quiet`. A giving records it from the copy given, and an ending from the copy that left (`Game.QuietHeld`, so a copy whose world entry is gone or broken keeps its own). `untold` reads it.
  - The preview's rows are the call's game's `Rows`.
  - `answerable` words a refusal with the game's `WhyInWords`.
  - The `FacetTargetMarked` lines leave the facts tests: the facet is gone.
- **Every door that words a giving, a removal or a refusal asks quietness first.** A quiet status is never named:

  | Door | A quiet status |
  |---|---|
  | given lists (`appliedStatuses`, `givenEffects`, `untoldGivings`) | no entry |
  | ended lists, a place's endings, a break's removals | no entry |
  | a concentration break whose root cause is quiet (a kept record) | worded as concentrating's ending, not the record's (the bump turned two break tests red) |
  | a contest's stake | the first told status, then the damage; otherwise a stake with no ref and no words |
  | a contest's removal | ended, told as nothing; its reason is checked against the shared table |
  | a refusal by a quiet copy that cannot answer | no status, title, link or step, and the engine's words name none |
  | a sighting naming a quiet id | no row and no unread row |
  | the preview's rows | the world game's, so the actor's own quiet mark has no row |
  | `takeStatus`'s Holdable refusal, `wieldedProfile`'s Use titles | none by construction: a quiet status answers nothing |

- **The facts maker fills `target_holds`** on the ten events the rulebook's table names. It covers every id the game's statuses ask (`AsksHolding`, read once per call) and uses what the target holds in the call, a quiet mark included, since the strike is real.
  - It is left out for a target not in the cast and for an unknown target.
  - The wield-time ask has no target, so it stays depends.
  - `rolled` strips what its base carried, because the table leaves `rolled` out.
  - The test reads the table from the rulebook's own refusal (`status.Decode`), not from a copy.
- **The preview fills `target_holds` from what the actor saw.** It covers told ids only: yes when the target was seen holding one, no when its holdings were seen without it. A quiet id is never filled, so a when that asks it depends before she strikes.
- **The authored world statuses are proved through the real doors:**
  - "advantage on attacks when target_holds: poisoned": the roll keeps the higher die against a poisoned target and rolls one die otherwise, and the preview's reason reads "The target is under Poisoned".
  - "+2 damage when target_holds: hunted" (hunted is an authored `told: never` mark): the blow is 8 against a hunted target and 6 otherwise. The preview reads "Depends on something about the target you are not shown" whether or not the goblin is hunted.
  - Nothing told (outcome, lists, the encounter's record) contains the mark.

## The seam: what one creature's turn learns about another through resolution

- **Facts:** stay inside resolution. A strike's events carry yes or no for every asked id, from the target's true statuses.
- **Words:** a told status is named by its title, a world author's included. A quiet one is "something about the target you are not shown".
- **Effects:** a status of hers that applies changes her roll and is named in her calculation (Hunting +2). Striking therefore tells her that the condition held, because the rule fired. Hunting's own words never name the mark.
- **Previews:** built from her sightings alone. A quiet status is never seen, never has a row, and never fills a fact, so the preview reads the same whether the target holds it or not.
- **Refusals:** never name a quiet status.
- **The log:** none of the call's told lists or outcomes, nor the encounter's record, names a quiet status. The sheets written back (the store) still hold the quiet copy as saved data. Session must show those through the world game's `View`.

## Found

- **A quiet status's own steps would be sourced by its title** (`courier.titleOf` for a status's damage, heal, save or offer). None does today: an authored quiet status is a mark with no effects, `yet_to_act` has no steps, a record's steps end and give, and a place marker's damage is the place's. The rulebook has no word for an unnamed source yet. ([rpg-project#2066](https://github.com/KirkDiggler/rpg-project/issues/2066))
- **The contest validated a removal's reason by wording the owner**, which a quiet owner refuses. The reason is now checked against the table every status shares. A test found this.
- **Two test fixtures relied on the old by-name rule:** a hand-written shape site whose kept record did not declare `told: never`, and hand-built given records. Both now state their quietness, as the compiler writes it.

## Mutants

22 tried; 19 killed. The first round left two more alive (the inert copy's own quietness at its ending, the cast-membership check on the facts), and each now has a test that kills it. Survivors:
- **The fallback for a gone record with no matched copy** (`quiet: c.game.Quiet(id)`). No door ends a status the holder did not hold.
- **A giving ignored because the holder already holds a quiet status, and a deepening of one.** No door reaches either with a quiet status today: a second giving is refused before it is made, and no quiet status deepens.

## Mistaken

- **The courier's fixes were written before their tests.** Each door's test is shown failing by its mutant (the fix reverted), not by a red run before the fix. The exceptions are the break words, the rolled strip and the contest's removal check, which were red before their fix. ([rpg-project#2066](https://github.com/KirkDiggler/rpg-project/issues/2066))
