# Run: 2026-12-31: Classes to level 3: the giving guard walks every call

Slice [rpg-project#2072](https://github.com/KirkDiggler/rpg-project/issues/2072) of story [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949). It answers the Minor left by review 6575987503 of [rpg-toolkit#3264](https://github.com/KirkDiggler/rpg-toolkit/pull/3264). Branched from `main` 8d013f3c8. Module `rulebooks/dnd5e` only, test files plus this record.

## Shipped

- **The walk sees every giving.** `givingsIn` used to stop at an assignment's right-hand side, which left two false greens:
  - a giving inside an assigned closure;
  - a giving nested in another call's arguments on an assignment.
  
  It now walks every call in the body, closures and nested arguments included, the way resolution's landing guard walks. A giving is asked only when its result is assigned straight to a name.
- **Two judgement calls, tightened:**
  - An ask whose answer is thrown away (a statement of its own, or assigned only to `_`) is no ask.
  - An ask counts only after its giving and before that name is given to again. A reused name is no longer excused by an earlier ask.
- **The blind spot, said truthfully:** a giving through a method or function value. #3264's record and guard said a copied name was "a false red, never a false green". That was not true: both false greens above existed. The phrase is gone from the guard.
- **`TestTheGivingWalkSeesEveryGiving`** is a table of 15 body shapes run through the walk. Six went red against the old walk: the closure, the nested giving, a thrown-away ask, an ask as a statement, a reused name, an ask before its giving.

## Mutants

All were tried and restored with `cmp`:
- the walk skipping closures: killed;
- a thrown-away ask counted: killed;
- an ask before its giving counted: killed;
- no bound at the next giving to the same name: killed, by the "given again before it is asked" row, which was added when this mutant first survived.

## Not verified

No module outside `rulebooks/dnd5e`. Resolution's guard is a separate test in a separate module. Both now walk every call, which makes them a candidate for one shared test helper later; it is not built here.
