# resolution

The one place an interaction event bus exists.

A `Resolve` call validates data, loads the world, attaches every participant,
purely preflights the machine, pays any cost, drives sealed steps, tears down,
and returns data. Nothing runtime survives the call.

See the [D&D 5e layer overview](../overview.md) for how resolution composes with
`encounter`, `session`, rulebook content, and the reusable `play/*` leaves.

## Actions are shared data

Producers hand resolution a `combat/actions.Definition`:

```go
machine, err := resolution.NewAction(&resolution.ActionInput{
    Definition: definition,
    AttackerID: "wolf",
    TargetIDs:  []string{"hero"},
    Roller:     roller,
})
```

`NewAction` validates the definition and dispatches by populated profile arm.
Content identity is attribution, never routing. An unknown monster/weapon ref
with a valid Attack profile still resolves through Strike. `TargetIDs` is the
canonical ordered list for both attack and cast profiles. The deprecated
`TargetID` remains a working single-target alias; callers must not populate both
forms. Resolution normalizes the public input while the lower-level
`StrikeInput` stays genuinely single-target.

Character definitions come from `character.AssembleAttack`; monster factories
persist the same definitions directly. Resolution owns no producer compiler,
action config decoder, or `AttackProfile` type.

## One call

```go
out, err := resolution.Resolve(ctx, &resolution.Input{
    World: worldData,
    Participants: []resolution.Participant{
        {Character: heroData},
        {Monster: skeletonData},
    },
    Machine: machine,
    Cost: cost,
    Game: game, // the host's statuses; every call is given it (ErrNoGame)
    Capabilities: encounter.Capabilities{
        // Initiative, Participation, Sight, Equipment, HeldStatuses, Sheets, Driver, Roller...
        Actors: resolution.Actors,
    },
})
```

Order:

1. validate input;
2. load the active encounter world and take its room;
3. attach all sheets on one instrumented bus, each reading its statuses in the
   call's game, and load every participant's held statuses into the courier;
4. install the game context through the one door, `installTruth` — the room
   and the cast;
5. call `Machine.Start` as pure preflight;
6. pay the declared cost only after preflight succeeds;
7. drive `Gather | Request | Done` steps;
8. tear down newest-first;
9. return world, dirty sheets, outcome, hook ledger, and interaction-wide facts.

`Output.StatusRoundCountChanges` lists every round count that begins or scales on
this interaction's bus, in publication order. The list has the same home for
status givings, actions, casts, strikes, contests, and boundaries. It is empty if
nothing was published; an error returns no output.

`Output.NextTurnsAwaited` separately lists when a held status starts waiting
for its holder's next turn: on first attachment or when the holder's fight
ends while it still waits, not on reload. Entries are in publication order.
They arm nothing. A caller that keeps world time may count one round under
that application and count name outside a fight only; in a fight the holder's
turn can end the wait. An entry can outlive a status that ends in the same
interaction, so a later lapse may have nothing to end.

The caller that keeps world time arms a named count for `Rounds` on the given
member and application, or scales the giving's unnamed count by `Numerator` over
`Denominator`, rounding down when `RoundDown` is set. When a count runs out, pass
its `Lapse` to `NewBoundary`: supply `CountName` for a named count, or leave it
empty for the giving's own count. If scaling depleted the count, echo `Cause`.
Lapse endings are read at `BoundaryOutcome.Ended`, not `Output.Ended`.

`Start` may validate and read attached sheets. It may not roll, spend, publish,
or mutate. Invalid definitions, participants, delivery range, or a status giving
the statuses path does not carry therefore consume nothing.

## Cast

A cast validates the complete ordered target list before the resolution door
pays. Cardinality, empty/duplicate IDs, participant eligibility, range, and the
statuses the spell gives are all preflight-only: a save delivers at most one
effect, and only to its target. After one payment the cast gives each target
its statuses in caller order, under the cast's link.

Each save is answered by the saver's held statuses when it is rolled. Nothing
is read ahead during whole-cast preflight, so a status a cast ends before a
save is not heard by it.

## Giving statuses

`GiveStatus` returns a receipt per receiver in `GiveStatusOutput.Receivers`.
To tell a giving, read the receipt's `Address` from that list, not from
`Effects`. The address names the held record after the interaction: the
receiver's benefit for a giver-kept status (including when the giver receives
it), or the receiver's application coordinator for an ordinary status.

An ignored repeat that is already held and a restart both carry this address
without requiring a fresh effect. `NotGivenGivingStands` and a status that
holds nothing have a zero address; an omitted receiver has no receipt.
`Effects` still describes delivery, not the records that simply stood or were
renewed.

A giving the courier carries out is heard by the receiver's held statuses as
`status.Given` before it lands: a status that stops it refuses that giving and
the receiver keeps what it holds, and a cure that ends on a giving ends. What
landed is told in the call's own outcome — these receipts for `GiveStatus`, a
strike's or cast's `Statuses` — never by a published condition event.

A giver-kept status whose giver has no sheet is refused before anything lands.
`errors.Is` matches both `ErrNoStatusKeeperSheet` and `ErrBadAction`. Other
bad givings do not match the keeper-specific error.

## Strike

Strike interprets `Definition.Attack`:

- melee reach and ranged normal/long range are enforced against the installed
  room, converting authored feet at the comparison boundary;
- long-range attacks seed attributable disadvantage;
- attack/damage events carry the actual delivery kind;
- ordered typed damage pools fold once and apply once;
- a status-only attack skips damage and still gives its on-hit statuses;
- an on-hit giving the path does not carry is refused during Start, before payment;
- automatic and save-gated on-hit statuses are given in declaration order and
  produce ordered `StrikeOutcome.Statuses`;
- attack, ordinary save, concentration save, and death-save results carry a
  strict sourced calculation; selected contribution dice retain positive faces
  and a separate add/subtract operator;
- post-roll Inspiration freezes strike version 2 with that settled calculation.
  Keep reuses it unchanged; spend appends only the offered die component.

A save-gated on-hit status (`OnHitSave`) has the target save through the one
save door before `OnHitStatuses` are given; the status itself owns what it does
and how it ends.

A save a held status asked for, on a hit or at turn end, names what asked in
`SaveToTell.Source`, whether or not it ends the status.
The saves to tell come back once each in roll order in one list, `Output.Saved` for an interaction or `BoundaryOutcome.Saved` for turn-end saves.
Concentration questions stay out of that list because their rolls are already told as concentration checks or inside their breaks.
A status name that cannot be read is an error, never the machinery's name.

## Contracts

- [ADR-0038](../../../docs/adr/0038-resolution-owns-the-bus.md): one bus and
  sealed machine steps.
- [ADR-0039](../../../docs/adr/0039-the-save-gate.md): contestability is data.
- [ADR-0041](../../../docs/adr/0041-composable-attack-damage.md): ordered typed
  damage pools.
- ADR-0045 is tracked in PR #1214 until the implementation record lands.

See [doc.go](doc.go) for laws R1–R7 and [ARCHITECTURE.md](ARCHITECTURE.md) for
the cross-cutting map.
