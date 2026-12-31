# Run — 2026-12-31 — Classes to level 3 S34: Frenzy, the frenzied status and the Berserker's level 3 row

Slice [rpg-project#2014](https://github.com/KirkDiggler/rpg-project/issues/2014) of story [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949). Base: `rpg-toolkit` `main` at [`836ef7035`](https://github.com/KirkDiggler/rpg-toolkit/commit/836ef7035). Module `rulebooks/dnd5e` only.

## Shipped

- `refs.Features.Frenzy()` and `refs.Statuses.Frenzied()`.
- `frenzied` (`status/rulebook_martial.go`), all data, Again Ignore:
  - "rages" on Taken: applies `raging` with `damage_bonus` passed on, under `$link`;
  - "strikes again" on TurnStart: grants one bonus melee attack;
  - "spent" on Ends: applies `exhaustion`, unlinked, so it deepens;
  - one ending, the link emptying (`linkEmptied`).
- `features.Frenzy`, a `Described` feature: a bonus action and one rage charge (none at barbarian 20), giving `frenzied` with the rage bonus of her level. It refuses an owner raging, frenzied, or with no barbarian level; `Activate` refuses with `ErrUsedFromItsDescription`.
- Frenzy is an **unlisted** named-ability entry (`frenzyAbility`, `needsTurn`), and `Frenzy.Definition` is `DescribeFromRef` plus the owner's numbers, as Rage's is.
  - The table's flag `giveOnly` is renamed `unlisted`, with its doc saying what is now true: an entry no author names with `use`, reached only by its ref. Heal and Status are written in place with `give`; Frenzy is given by a class row.
- Frenzy's turn-menu row: a bonus action on herself (`targetKindForRef`), showing the rage charges it spends (`featureResourceInfo`, beside Rage, as the Ki features show the Ki they spend).
- The Berserker's row in `classes.GetSubclassGrants`: `{Level: 3, Features: [Frenzy]}`.

## Decided

- **One press, the rage and the frenzy together** (the follow-along page's pick). A press made while already raging would need frenzied given under the held raging's link, and nothing can name a held status's link.
- **The other reading, a choice made on entering a rage, is NOT only a data change** (corrected after review 6570531219). `frenzied` and Frenzy's description would carry over unchanged, but:
  - moving Rage to options is Go: Rage becomes a `DescribesOptions` (in the reviewer's throwaway, four tests fail, including `TestNoFeatureBothDescribesAndHasOptions`);
  - Rage would have to know that its owner holds Frenzy. That is a missing primitive: **a feature adding an option to another feature's row.**

  It does not block, under the own-button ruling.
- **One mechanism, honestly named.** A first cut built Frenzy's description by hand and gave `NeedsATurn` a second rule (a turn-bound mark on a feature). The reason given was that a named entry adds "frenzy" to every vocabulary, but that is true only of a listed entry. The table already had the flag that hides one (`giveOnly`, used by Heal and Status). Frenzy uses it, and the flag is renamed `unlisted`, since "written with give" no longer covers every user.
- **A row's pool is still a switch by ref.** A feature row shows a pool it spends but does not own through `featureResourceInfo`'s per-ref switch, the method the three Ki features use for Ki. Frenzy joins Rage's case there. The missing primitive, named and not built: **a row reads the pool its own description's price names.**
- **A filled hole is the number as written text reads it.** The raging that frenzied's Taken step names carries `damage_bonus` as `float64`, and the game gives it.

## Found

- **The long rest's order (rpg-project#2048).** One `long_rest` hearing drains exhaustion and ends raging. frenzied ends only when its link empties, after that hearing, so its level arrives after the drain: none before gives 1 (the rules give 0). 1 before gives 1, 2 gives 2, as the rules do. Pinned at `Held.Hear` as waiting on #2048.
- Left to #2016 (resolution): the press giving both under the activation's link; the grant carried and spent with rage damage and Reckless; each of raging's endings ending the frenzy with exhaustion told; the words shown for the ending reason `members_empty`; a real strike to 0; the rest row; G5 departure.
- Mutants, each tried and restored, all killed:
  - no ending;
  - "rages", "strikes again" and "spent" on the wrong subject;
  - two bonus attacks granted;
  - exhaustion linked;
  - raging unlinked;
  - Again replace;
  - either refusal dropped;
  - the level-20 line moved;
  - a fixed bonus;
  - every owner allowed;
  - the entry not needing a turn;
  - the entry listed;
  - the row's action type standard;
  - the row's charges not shown;
  - the row's target kind dropped;
  - Frenzy's description and frenzied's detail changed;
  - the name not loaded;
  - the row at level 4.
