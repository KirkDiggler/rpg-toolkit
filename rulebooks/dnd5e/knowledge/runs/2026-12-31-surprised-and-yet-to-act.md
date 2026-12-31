# Run — 2026-12-31 — Classes to level 3: surprised and yet to act

This is PR 2 of the surprise / yet-to-act design for [rpg-project#2066](https://github.com/KirkDiggler/rpg-project/issues/2066), whose Assassin is [rpg-project#2069](https://github.com/KirkDiggler/rpg-project/issues/2069). The design is in the [rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/2066#issuecomment-8255355011), and the lead's picks are in [their comment](https://github.com/KirkDiggler/rpg-project/issues/2066#issuecomment-8255371783). This PR touches the `rulebooks/dnd5e` module only (status and refs). Nothing gives either status yet: resolution's PR 3 gives them at `combat_started`, and encounter's `Boundary.Surprised` is [rpg-toolkit#3265](https://github.com/KirkDiggler/rpg-toolkit/pull/3265).

## Shipped

- **`surprised`.**
  - Its holder cannot move or act (`CanMove`, `CanAct`).
  - It ends at its holder's turn end (`expired`, worded "its holder's first turn ended") and when the fight ends.
  ([picks](https://github.com/KirkDiggler/rpg-project/issues/2066#issuecomment-8255371783))
- **`yet_to_act`.**
  - It takes nothing away.
  - It ends at its holder's turn start (`next_turn`, worded "its holder took its first turn") and when the fight ends.
  ([picks](https://github.com/KirkDiggler/rpg-project/issues/2066#issuecomment-8255371783))
- **`target_surprised` and `target_yet_to_act`.** These are attack facets, Yes/No, each with words. Nothing sets them yet. ([rests-on](https://github.com/KirkDiggler/rpg-project/issues/2066#issuecomment-8255355011))
- **Refs:** `refs.Statuses.Surprised()` and `refs.Statuses.YetToAct()`. ([rests-on](https://github.com/KirkDiggler/rpg-project/issues/2066#issuecomment-8255355011))

## Decided

- **A turn is taken at its START.** That is the lead's pick, for the operator to overturn. So `yet_to_act` ends at the first turn start, and `surprised` lasts to the first turn's END, by the text. ([picks](https://github.com/KirkDiggler/rpg-project/issues/2066#issuecomment-8255371783))
- **`CanAct` is one hold over actions, bonus actions and reactions.** So a surprised creature takes no bonus action on that turn either. The text names actions and reactions only. ([rests-on](https://github.com/KirkDiggler/rpg-project/issues/2066#issuecomment-8255355011))
- **A joiner is given `yet_to_act` too, and never `surprised`.** It has not taken a turn in that fight either. This is my reading of the design, and PR 3 is where it is wired. ([rests-on](https://github.com/KirkDiggler/rpg-project/issues/2066#issuecomment-8255355011))

## Found

- **(a) Noise.**
  - The one quiet way to hold a status is bookkeeping (`status.IsBookkeeping`): resolution tells none of its givings or endings, and a sheet lists none.
  - It is decided by the id's shape alone: a kept record, a group's record, or a place's marker.
  - `yet_to_act` is none of those. So it is told and listed like any status: one given beat and one ended beat per creature per fight, and a sheet row through round one. A finding test pins this.
  - Nothing new was invented; a fourth quiet shape is the lead's call.
  ([rests-on](https://github.com/KirkDiggler/rpg-project/issues/2066#issuecomment-8255355011))
- **(b) Turn's end.** A Go rulebook status ends at its holder's turn end with a plain `TurnEnd` ending. Disengaging already does this. No new word is needed. The site words cannot say it, as a probe showed:
  - `ends_after_given {turns: 1}` waits for another status's giving. It refuses its own id ("a status cannot wait to be given itself"), and `turns` is held back from sites.
  - `ends_on` has no turn-end word.
  ([rests-on](https://github.com/KirkDiggler/rpg-project/issues/2066#issuecomment-8255355011))
- **(c) Checks and holders.**
  - Both statuses pass `Check`.
  - On rpg-toolkit#3264's head (9ddce77a0) merged with this branch, `AnyoneCanHold` is nil for both: they read no holder fact. That was a probe, not kept.
  ([rests-on](https://github.com/KirkDiggler/rpg-project/issues/2066#issuecomment-8255355011))
- **(d) Monster turns.**
  - A monster that holds a cannot-act status has its turn pass with no strike and no error. Session reads its slots over its statuses, so it has no action to plan.
  - `session/cannot_act_live_test.go` `TestAnAsleepMonstersTurnEndsWithNoStrike` already holds this on main, with a driver that would otherwise swing.
  - Encounter's driven `Attack` does not itself ask `CannotAct`; the sheet's empty economy is the guard.
  ([rests-on](https://github.com/KirkDiggler/rpg-project/issues/2066#issuecomment-8255355011))
- **Mutants.** Nine were tried and restored, and all nine were killed:
  - no act hold;
  - no move hold;
  - surprise ending at turn start;
  - yet-to-act ending at turn end;
  - either one without its fight-end ending;
  - surprised's words dropped;
  - a facet unknown;
  - `Again` replace.
  ([rests-on](https://github.com/KirkDiggler/rpg-project/issues/2066#issuecomment-8255355011))

## Mistaken

- **A test expected a sheet's cannot list to hold titles.** `ReadSheet` names ids, and the first run caught it. ([rests-on](https://github.com/KirkDiggler/rpg-project/issues/2066#issuecomment-8255355011))
