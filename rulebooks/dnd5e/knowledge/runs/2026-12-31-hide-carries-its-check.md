# Run — 2026-12-31 — Classes to level 3: the rulebook hands out Hide with its check

Slice [rpg-project#2027](https://github.com/KirkDiggler/rpg-project/issues/2027) of story [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949). Base: `rpg-toolkit` `main` at [`5de02f0df`](https://github.com/KirkDiggler/rpg-toolkit/commit/5de02f0df). Module `rulebooks/dnd5e` only.

## Shipped

- `combatabilities.HideCheck()` is the one definition of Hide's check: Stealth against the passive Perception of the watchers. `combatabilities.HideGiving()` is `hidden` on the user, waiting on that check.
- `Hide.StatusGiven()` is `HideGiving()`.
- Cunning Action's third option, "Cunning Action: Hide", costs one bonus slot, and its body is `HideGiving()`. Its prose says what follows a pass; the check's words are the description's facts (`Describe` → `Facts.Test`).
- `CheckOfWatchers` now names everyone not on the user's side who can see her (rpg-project#2051). Its player words are "everyone not on your side who can see you".
- `CheckGate`'s doc says resolution reads the gate.
- The guard `TestNoDescriptionTheRulebookHandsOutWaitsOnATestYet` becomes `TestEveryTestTheRulebookHandsOutIsHidesCheck`.

## Decided

- **The gate lives beside the Hide action.** 5e words Cunning Action's Hide as taking the Hide action as a bonus action, so `features` takes the Hide action's giving from `combatabilities`. No cycle.
- **The guard pins what is handed out to the check resolution reads.** The rulebook cannot ask resolution what it reads, because resolution imports the rulebook. So the test asserts every test handed out equals `HideCheck()` and pins the carriers to exactly two. Resolution's own preflight refuses an unread arm, passive skill or Of word before the charge. A resolution test that sweeps the rulebook's descriptions through that preflight is the missing half, named.
- **The base Hide is refused on the activation path, not run at DC 0.** It is used from its description with rpg-project#2033 and #2030, and its old roll is deleted with #2032.

## Found

Session's integration branch (rpg-toolkit#3211 at `2b92b1d6e`), built with a replace to this rulebook. It has no test that presses Hide, so two throwaway tests were added and not kept:
- **resolution v0.117.10** (its pin): the base Hide gives `hidden` (DC 0, rpg-project#2034), and "Cunning Action: Hide" gives `hidden` with no check. Both pass quietly, which is why session takes this rulebook only with resolution v0.117.11 or later.
- **resolution v0.117.11:** the base Hide is refused by name ("carries the part "test", which the activation path does not read"). "Cunning Action: Hide" spends the bonus action and runs the check. In that run it gave no `hidden`, and session's output tells no check (rpg-project#2029).
- The whole session suite is otherwise unchanged at both pins. The only failure is the existing `TestEveryBeatHasAFamily`, which also fails without this PR.

Resolution at `main` with this rulebook: `TestAFailedHideGivesNothing` and `TestDodgeDisengageAndHideGiveTheirStatusAndNoCondition/hidden` go red. Both press the base Hide on the activation path, and the next resolution PR that pins past this tag carries them.

Mutants, each tried and restored, all killed:
- the passive skill or the rolled skill changed;
- the base Hide's giving without the check;
- the option's body without the check, or drifted to DC 15;
- the option costing an action;
- no Hide option;
- the old words;
- a second test handed out (Medicine at DC 10 on Disengage);
- `HideGiving` sharing one check across calls.

A literal copy of the gate equal to `HideCheck()` would pass the guard. A copy that never drifts is harmless; one that drifts is killed.

— platform agent, on behalf of KirkDiggler
