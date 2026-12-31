# Run — 2026-12-31 — The session's integration branch: pins, #2020, #2000

Part of [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949). Module `rulebooks/dnd5e/session`, PR rpg-toolkit#3211 (draft, takes pins until the toolkit batch settles).

## Shipped

- **The pin.** rulebooks/dnd5e v0.337.14 and resolution v0.117.8, together (effects moves to v0.10.2 with them).
- **Green at the pin, with no assertion weakened.**
  - The level-up refusals read the rulebook's "X is not offered".
  - The free hand:
    - A fixture that only needs a known blow holds a shield (`withShield`): the healing scenes, the attack duel (at launch and in its rewind), the conceal fight, and the react and offer windows.
    - The warhammer facts test pins the two-handed d10 and the "Two-handed" grip, because the facts are its subject.
  - The selector tripwire: the effect's test and its seven parts are mechanical. They reach the selector already, through EffectProfile, which is reused whole. A client reads the test from the row's facts, never from the selector.
  - The option tie-break in `abilityRowLess` is pinned.
- **rpg-project#2020.** LevelUp loads through `playCharacter`, over the game `WorldOf`'s lookup names (`levelGame`). A seat whose run is gone is no world.
- **rpg-project#2000.**
  - A giving of a status whose Again is Deepen is asked under its own occurrence (`givingApplicationID`): `status:<session>:<status>:<member>:<giver>|occurrence:<act>[/window:<id>]/<n>`. Other Agains keep the per-giver id.
  - A deepened answer arms no rounds of its own (`statusLanding.deepened`).
  - A giving at the top (the rules' `Deepened.Unchanged()`) is landed and not told (interim review finding 3).
  - With no game, `givingApplicationID` refuses rather than reading an Again from nothing (finding 1).

## Decided

- **The occurrence comes from the act**, as a cast's application does. It never comes from the record's sequence, which R30 keeps off the wire. A window's answer adds its window, because it reopens the act.
- **An unchanged giving is not told.** It changed nothing, and with no level on the beat (G5) the table could not tell it from a real dose.
- **The thing door keeps the occurrence id for one id scheme.** Resolution's action door deepens even under the held copy's own link, and GiveStatus answers that link AlreadyHeld, so the id makes no difference there today. That difference is on rpg-project#2047.
- **No `Occurrence` field on the giving verbs** (lead's ruling). The primitive is an idempotency key on every mutating command (rpg-project#2047). A giving-only field nobody sends would make its zero value quietly mean "repeat".

## Found

- **A retry is a repeat.** A plain giving line keeps its Speak revision, so a line resent at the same revision is a second dose. The test pins what is true today (`TestALineRepeatedAtTheSameRevisionDeepensAgain`); rpg-project#2047 flips it.
- **The table is not told the count** (G5). Encounter's status-given result forbids Amount, Before and After.
- **A thing's deepening rides its activation beat.** It is told at the held copy's link, and the thing's split matches its own application's link.
- **A line's two identical grants arrive as one giving**, so no door gives one status twice from one giver in one verb. The `<n>` counter has no reachable case today.
- **The two-givers deepening was already written and told** before this run. That test pins current behaviour; it was never red.
- **The thing's second use deepens even under the per-giver id.** That test pins S4's ahead-check, which the issue asked for as tests only.

## Not built

- A cast still offering a target holding exhaustion: no cast gives a deepening status.
- An immune member refused ahead: no status word stops a giving of exhaustion.

## Mutants

Killed:
- LevelUp reading without its game, the original red;
- the gone-run arm dropped;
- the occurrence never formed (four tests);
- the deepened landing still arming rounds;
- the option tie-break `return false`.

Survived, and named:
- **The seat ignored in `levelGame`.** World words make only a flat `max_hit_points` amount (`changes: [{max_hit_points: N}]` compiles to `Bonus{Amount: N}`; no `amount_from`), and a flat raise reads the same before and after a level in either game. Only a level-scaled raise (draconic resilience's `sorcerer_level`) could tell them apart, and that is the rulebook's, in every game. It dies the day world words learn a level-scaled amount.
- **The thing door back on the per-giver id** (finding 2): resolution's action door deepens either way.
- **The `<n>` counter fixed at 1.** There is no reachable case, as above.
- **The window part dropped.** No test gives a deepening status inside a reopened act.

## Mistaken

- The first shield fix on the attack duel did nothing: `rewound()` writes the fixture sheets back after the launch. Both places now hold the shield.
