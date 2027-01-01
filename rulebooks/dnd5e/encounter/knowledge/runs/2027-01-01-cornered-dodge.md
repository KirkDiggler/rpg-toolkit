# Run — 2027-01-01 — a cornered compulsion dodges, and a run is priced only when it can run

This run is the encounter's part of call 21b for story [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949): a compulsion's shape is data, and Dodge becomes something every creature can do. The resolution half is rpg-toolkit#3321, which adds `MoveDirective.Dash` and `Cornered`. It starts from `main` at `c00d58a69` and touches the `rulebooks/dnd5e/encounter` module only.

## Shipped

- **`Routed.Cornered`** (`CorneredAnswer`: `stand` or `dodge`; the zero value stands). It is the compulsion's answer, handed in by the host.
  - An answer this module does not know aborts the verb with `ErrBadCornered`, as an unknown move kind does.
- **Cornered means an empty route.** No cell the walker can reach and stand on this turn is strictly farther from whom it flees (or nearer whom it approaches). The route is asked for the reach the run would give.
  - A walker that gets any distance is not cornered (Kirk's 21x: ending farther away is enough for now).
  - This is the existing branch that writes the stayed beat.
- **`Dodger`** (an optional actor, like `Dasher`) has the sheet take the Dodge: it spends the action and gives the dodging status. On a turn it is ask, then spend, then tell.
  - With no action left, it is refused in words: "<route's sentence>: it cannot dodge: its action is spent".
  - With no Dodger wired, it is refused in words: "... nobody can be paid for its dodge".
  - After either refusal the walker stands.
  - A Dodger that fails aborts the verb with nothing told.
  - A paid Dodge's stayed beat names the compulsion's cause and the route's sentence, and carries `"dodged": true`.
  - On the world clock a cornered walker stands whatever its answer: there is no action to pay with and no swing to dodge.
- **A routed run is routed first, then priced.** `refuseUnpaidDash` now runs after the route has a step, so a cornered runner never pays for a run it cannot use. It keeps its action for the Dodge. A runner with somewhere to go is charged exactly as before, and walks exactly as before.
- **A monster takes the Dodge by this path.** The encounter asks the host's Dodger for any member; the sheet is the host's.

## Tests

`cornered_test.go`, red at `main` for the stated reasons. World-clock, no-answer and somewhere-to-go pins were green at main by design.

1. A cornered goblin (a monster) running with `dodge` takes the Dodge:
   - the Dodger is asked once;
   - the one action is spent;
   - no Dash is charged;
   - the beat is exactly `{stayed, goblin, statuses:turned, "nowhere farther ...", dodged: true}`.
2. A cornered runner with `stand` stands, with no Dash charged and no action spent. The beat is today's bytes.
3. A Dodge with no action, or with no Dodger, is refused in words and the walker stands. A failing Dodger aborts the verb with nothing told.
4. A runner with somewhere to go Dashes as today: charged once, twelve cells, no Dodge.
5. A run cut short after two cells, and a walk of one cell, are not cornered: neither Dodges.
6. The zero answer stands as before, even with a Dodger wired.
7. An unknown answer aborts the verb with `ErrBadCornered`.
8. On the world clock a cornered walker with `dodge` stands, with today's beat.

Existing tests changed:
- `TestRebindBindsEveryCapability` gains a quiet Dodger.
- `TestRefusingCapabilitiesLeaveNoInterfaceSlotNil` lists Dodger as optional.

Both were needed because a capability was added. Every behavioural expectation is unchanged.

**One behaviour moved, pinned by no test before:** a cornered runner whose Dash could not be paid (no action, or no Dasher) used to stand with the run's refusal (`encounter:table:dash`, "its action is spent"). It now never asks for the run, and gives its cornered answer under the compulsion's cause.

## What session must do

`session/compelled.go` builds the `Routed`. It must:
- carry `resolution.MoveDirective.Dash` into `Routed.Dash`;
- carry `MoveDirective.Cornered` into `Routed.Cornered` (`encounter.CorneredAnswer(directive.Cornered)`; the values are the same words);
- wire an `encounter.Dodger` that spends the price (`monster.CostOfDodge` for a monster, the action for a character) and gives the rulebook's `dodging` status, as its Dasher spends the run.

## Not verified

- No session run: the real Dodger does not exist yet, and nothing here walks in play.
- That the dodging status lasts until the walker's next turn and imposes disadvantage is the rulebook's, not exercised here.
- A grappled turned creature Dodges where 2014 tries to escape first (`Cornered` can grow `escape`). It is named on the story and not built.
