---
name: mechanics modules
description: Generic resources and effect composition, with rulebook meaning supplied by consumers
updated: 2026-12-30
---

# Mechanics

This layer contains [`mechanics/resources`](../../../mechanics/resources/) and
[`mechanics/effects`](../../../mechanics/effects/). The
[checked module map](../../../knowledge/map.md) is the module census.

## Resources

`Resource` holds an ID, a current balance and a maximum. It supports spending,
restoring and setting the balance. `Counter` holds a count with an optional
limit. `Pool` groups resources and counters by ID. The module imports the
standard library only in production; it has no event bus or rulebook dependency.

It does not decide what a balance means, what an action costs, or when a rest
restores it. Those are the rulebook's rules.

## The live consumer

`rulebooks/dnd5e` does not import this module: a character's class pools
are one [`mechanics/effects/pools`](../../../mechanics/effects/pools/) pool
on the sheet, written as data on the class rows and filled by their refill
lines (see
[the character component](rulebook-dnd5e-character.md#every-class-pool-comes-from-a-row)).
`rulebooks/dnd5e/resolution` and `rulebooks/dnd5e/session` require it only
indirectly, through the rulebook version each pins. The examples under
`examples/items` and `examples/world` require it directly.

The API consumes the session/rulebook modules and receives resources as a
transitive dependency. Absence of a direct API import is not evidence that a
module is unused.

## A pool's refill lines

[`mechanics/effects/pools`](../../../mechanics/effects/pools/) holds a
status's own counts. A `Resource` may carry refill lines, each a `Refill` with
an event name `On` and an `Amount` to `Fill`. `Pool.Raised(event, numbers)`
returns a new pool in which each resource with a line on that event is filled
by the line's amount, up to its `Max`; the amount is a number, all of it, or a
number named in `numbers`. An event is only a name: the package knows no
rulebook word, and one event never stands for another. The pool
keeps no subscription; its caller tells it which event was raised.
`Pool.Check` refuses a line with no event, an amount that sets more than one
of `N`, `All` and `From` or a negative `N`, and two lines on one event.

<details><summary>Proof: 9 claims</summary>

| Claim | Proof |
|---|---|
| A line filling all of it fills on its event and not on another. | `TestAllFillsOnItsEventAndNoOther` |
| Each line fills on its own event; a line on one event does not fill on another. | `TestEachLineFillsOnItsOwnEvent` |
| A named number fills by that number, up to `Max`; a name missing from `numbers`, or a negative number, fills nothing. | `TestANamedNumberFillsUpToMax` |
| A full resource stays full. | `TestAFullResourceStaysFull` |
| Only a resource with a line on the event changes. | `TestOnlyAListeningResourceChanges` |
| `Raised` and `Apply` leave the pool handed in alone, and the returned pool's lines are copies. | `TestRaisedLeavesThePoolHandedInAlone`; `TestApplySharesNoLinesWithThePoolHandedIn` |
| On a pool `Check` refuses, the first of two lines on one event fills. | `TestEachLineFillsOnItsOwnEvent` |
| A resource still sized by `From` fills nothing and stays unresolved. | `TestAResourceStillSizedByFromFillsNothing` |
| `Check` refuses each bad line, naming the resource, after the resource's size. | `TestCheckRefusesABadLine` |

</details>

## Effects and the state machines

[`mechanics/effects`](../../../mechanics/effects/) composes configured outputs
around its own event-driven `machine` package. [`mind/machine`](../../../mind/machine/) is the
separate bus-free machine used by encounter scheduling. They remain separate
implementations; a possible shared base is not a current dependency.

The composer is the replacement implementation at this module path, not the old
legacy API. Its source movement does not itself prove a published release or
production rulebook adoption; that evidence belongs to [the extraction slice](https://github.com/KirkDiggler/rpg-project/issues/705).
Item consumers drive this extraction before existing condition migration.
D&D effect meanings and named condition definitions remain rulebook-owned.

## Verification

```sh
cd mechanics/resources
go test -race ./...
```

Run `scripts/check-knowledge-map.sh` from the repository root when module
membership changes. Retirement evidence and historical context are linked from
[rpg-project#853](https://github.com/KirkDiggler/rpg-project/issues/853); earlier
ADRs and journey records are not current import guidance.
