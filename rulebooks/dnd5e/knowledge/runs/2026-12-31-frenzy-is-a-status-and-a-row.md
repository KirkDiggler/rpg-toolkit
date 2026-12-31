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
- `NeedsATurn` gains a rule: a feature that marks itself turn-bound (`turnBound`, unexported). Frenzy is the first.
- The Berserker's row in `classes.GetSubclassGrants`: `{Level: 3, Features: [Frenzy]}`.

## Decided

- **One press, the rage and the frenzy together** (the follow-along page's pick). A press made while already raging would need frenzied given under the held raging's link, and nothing can name a held status's link.
- **The other reading, a choice made on entering a rage, is a data change.** Rage would list Frenzy's description as its second option (the `DescribesOptions` shape #3191 built for Step of the Wind), and the row would move. `frenzied` and Frenzy's description are unchanged.
- **Frenzy is not a named ability.** A named-ability entry would have given it `needsTurn`, but it also adds "frenzy" to every stat block's, kit's and item's vocabulary, with its pinned texts (the studio's offers, the kits' word lists). No content writes Frenzy. So the description is built by `Frenzy.Definition` directly, and the turn rule is a mark on the feature.
- **A filled hole is the number as written text reads it.** The raging that frenzied's Taken step names carries `damage_bonus` as `float64`, and the game gives it.

## Found

- **The long rest's order (rpg-project#2048).** One `long_rest` hearing drains exhaustion and ends raging. frenzied ends only when its link empties, after that hearing, so its level arrives after the drain: none before gives 1 (the rules give 0). 1 before gives 1, 2 gives 2, as the rules do. Pinned at `Held.Hear` as waiting on #2048.
- Left to #2016 (resolution): the press giving both under the activation's link; the grant carried and spent with rage damage and Reckless; each of raging's endings ending the frenzy with exhaustion told; the rest row; G5 departure.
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
  - the turn mark dropped;
  - the name not loaded;
  - the row at level 4;
  - `NeedsATurn` ignoring the mark.
