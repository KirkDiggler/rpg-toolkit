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
    Capabilities: encounter.Capabilities{
        // Initiative, Participation, Sight, Equipment, Conditions, Sheets, Driver, Roller...
        Actors: resolution.Actors,
    },
})
```

Order:

1. validate input;
2. load the active encounter world and take its room;
3. attach all sheets/effects on one instrumented bus;
4. install the game context through the one door, `installTruth` — the room,
   the cast, and the reaction readiness derived from that cast;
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
or mutate. Invalid definitions, participants, delivery range, or condition
construction therefore consume nothing.

## Cast

A cast validates the complete ordered target list before the resolution door
pays. Cardinality, empty/duplicate IDs, participant eligibility, range, save
construction, and condition construction are all preflight-only. After one
payment, a concentration recast removes only the caster's qualified old owner
and children, resolves each target in caller order, and installs one qualified
new owner even when every target saves and it owns zero children.

Each save asks its recipient's current condition owner for contributions when
that save executes. Descriptions are never cached during whole-cast preflight,
so a recast cannot apply a contribution from the concentration it just ended.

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

A giving that is carried out counts as given. A fresh attachment or a
changed-set restart speaks through the recipient's `ConditionAppliedEvent`.
A restart that keeps the same receivers, or a status that holds nothing,
publishes one `ConditionGivenEvent` per receiver after its acts, with no
reapplication. An ignored repeat, `NotGivenGivingStands`, or a refusal publishes
neither. A site status counts under its authored origin ID on either path.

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

A save-gated condition requests Contest. The declaration names the condition,
parameters, and `SaveGate`; the condition implementation owns executable
behavior and lifecycle.

A rolled follow-up save names what asked for it in `FollowUpOutcome.Source`, on a hit or at turn end, whether or not it ends the status.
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
