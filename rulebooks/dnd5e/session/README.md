# session

**Charter: the game server's single point of contact with the toolkit.**

A host implements four repositories, a locker and an event stream and, from then on, holds
no domain object at all — it names things and calls verbs.

## What it is

A composer of composers. The encounter composition is *the world* — geometry,
placement, perception, story, endings. This is *the table*: it holds what is not
the world, wires the pieces together, and presents one verb surface.

It owns wiring and lifetime. It owns no rules. **The moment a rule lives here
rather than in the module that owns that rule, this package has been misused** —
and the fix is to push it down, never to special-case it up.

## What it is not

- **Storage.** The host owns that, behind repositories.
- **Authoring.** Worlds and monster definitions come from content pipelines.
- **Transport.** gRPC, protos, and streams belong to the game server.
- **Presentation.** It returns facts rich enough to narrate; it never narrates.

## Why it exists

So the toolkit's insides can be replaced without the host changing a line. Inner
types never cross the boundary, so a module underneath can change shape — or be
swapped out entirely — while the host only ever bumps a version.

That promise is enforced rather than intended: `boundary_test.go` parses this
package's own source and fails if any toolkit type is reachable from an exported
declaration, and `gorelease` gates every release.

## Contents

| File | Role |
|---|---|
| `session.go` | `Config`, `Manager`, total construction |
| `repositories.go` | What the host implements for storage, and the constraints on it |
| `checkpoint.go` | The optional storage capabilities: the fenced save, the appended record (`AppendingEncounterRepository`: the rest plus the segment the store lacks), and the rest as pieces (`PiecesEncounterRepository`: only the pieces whose mark moved, the marks held beside the record baseline) |
| `residency.go` | The resident copy: a write verb's encounter kept between verbs, checked against the store's checkpoint version (`CheckpointVersionReader`), rebound per verb, bounded in process (`Config.Residency`, `NewResidency`) |
| `data.go` | What this package persists |
| `types.go` | What this package returns |
| `convert.go` | The converter layer: inner shapes → ours |
| `read.go` | `Roster`, `Atlas`, `Status`, `View`, `Story`, and the shared load path |
| `conceal.go` | The two concealment capabilities: the check resolver and the witness |
| `loot.go` | `Loot` — take from a downed member or move a placed item off the floor and onto the looter's sheet |
| `loot_preview.go` | `LootPreview` — privately inspect the available items and held props before taking |
| `hold.go` | `Hold` — a holdable prop picked up off the floor |
| `stream.go` | Per-recipient dense numbering: each member's delivered stream, counted for them |
| `write.go` | `Join`, `Exit`, `End`, and the save/publish seam |
| `move.go` | `Move` (walking a path) and `Traverse` |
| `continuation.go` | The runner a host gives the rest of a verb to, after its answer |
| `launch.go` | `Launch` — the whole board, the party seated and rested, one load-act-save |
| `seats.go` | The seat: which run holds a character, and the guard a character verb acts under |
| `store.go` | One sheet store per verb: the only caller of the character repository |
| `equip.go` | `Equip` / `Unequip` along the path the seat decides |
| `rest.go` | `Rest` — the party's short rest, one hour on the world clock |
| `events.go` | Per-recipient fan-out |
| `cmd/session-workbench` | Drives a whole session; run it |

## A walk's commits

A verb commits once: it settles, saves, and only then delivers (publish only
after the save lands). A walk handed to a `ContinuationRunner` is the one verb
that commits more than once. It answers before the first step that pays a world
round; the rest then commits at **each pace boundary** (rpg-project#879 R7):
after every step that paid a round, that round's raise is settled, saved in one
fenced save and delivered at once, and the walk's remaining steps go in the next
commit. A listener hears the raise without waiting for the walk to end.

Each commit settles, saves and delivers from where the last landed one stopped,
so nothing is paid or told twice. Only the last commit closes the walk's act.
A save refused stale mid-walk fails closed: the commits already landed stand
and were delivered, nothing is retried, and the steps after them never happen.

## Current reads without the story

`Manager.Where` takes the session guard and projects the live roster through
`standsAt`, just as movement does. A host implementing `CurrentEncounterReader`
returns current pieces together, including the world journal and log head,
without the story entries. `TestCurrentPositionAfterMove` checks that this
works cold and that repository errors do not trigger a second load. Hosts
without this capability use the full load.

`Manager.View` uses the same current load under the session guard. `projectView`
still reads the observer's stored testimony, including remembered sightings,
and projects visible cells for that viewer. `TestGhostSeenStandingIsWhatItLastSaw`
compares a cold view to the full read after an unseen change.

A member's `Atlas.Placed` lists fixed layout, not holdable or lootable
placements. `View.Props`, also returned through `Knowledge`, carries the
member's current, remembered, or observed-empty sightings of those placements.
`Lootable` on a placed shape lets a client offer `Loot` by placement ID; it
neither describes the item nor grants permission to take it. Offer the action
from a current, non-empty sighting, not from remembered or empty space.
`TestSeenLootablePlacementIsASightingNotFixedLayout` checks the split and
`TestNeverSeeingTheLootablePlacementTellsTheMemberNothing` checks who sees it.
After Loot, `TestLootablePlacementBecomesObservedEmptyAfterLoot` checks that
the witness is told the space is empty rather than shown the old rectangle.
`TestPlacedLootActNamesThePlacementToLooterAndWitness` checks that both the
looter and the witness receive `LootAct.From` as a prop party with the
placement ID. For a body, `From` is a member party. The act does not carry
the item ref or name.

`Turn` projects the member's current clock and participants. `Afford` reads
open windows from the session ledger, not from story entries. Both use the
same current load. `TestCurrentReactionSelectorsSurviveOnlyTheirWindow`
checks that full writes accept fresh selectors and refuse an earlier window's
selector.

`Tables` checks membership even for an empty list. It uses current sight
and clocks alongside the saved sittings and purses. The game supplies each
viewer's hand and offers. `TestATableReadHidesAnotherSeatsCup` compares the
current and full answers without revealing another seat's roll.

`Launch` builds each authored table from its compiled stake, payout and seats.
A game names a pot when it has an `open` step into a score, or a `settle` step; such a game needs a stake in
coins, `payout: pot` and a guard seat. A game that names no pot takes an empty
stake (stake 0), an empty payout and no seats; a stake written on such a table is
refused by the table by name. A table that seats no guard is nowhere in
particular: every player of the run sees it and may sit at it, from anywhere, since it has no guard to reach.
`TestTheKitchenLaunchesATableWithNoStakeAndNoGuard` and
`TestAGameWithAPotStillRefusesNoStakeNoPayoutAndNoSeatsAtLaunch` pin both.

The host answers a skill check or a saving throw with a `tableplay.Reading` whose
`Edge` is what the roll added to its kept d20: the total less that die, so a
modifier and any die an effect adds (Bless's d4) both count. The game breaks a tie
between equal totals by the higher edge, then by who rolled first.
`TestEqualTotalsAreWonByTheHigherModifierEvenWhenRolledLater` plays it through the
session. A table's `group_resolved` step is handed on as the table tells it, a
`tableplay.Step`, to every seat and to the record, and the session writes no
sentence for it.

No save, resident copy or history integrity check uses partial data.

## The resident copy

A fenced host that can read its checkpoint version (`CheckpointVersionReader`)
gets its write verbs' encounters kept in memory between verbs (rpg-project#879
S6, R6). The copy is a cache; the store is the authority. A verb takes the
copy, reads the store's version once, and runs on the copy only when the
version is the one the copy's own save left; otherwise it loads, as every
verb did before. Only a verb whose final save landed puts a copy back, when
its guard is released. Every other exit leaves nothing resident, and the next
verb pays one load. `Config.Residency` bounds how many copies, and how many
estimated bytes, a process keeps; nil is the in-process default.

## The site check

`CheckContent` checks a compiled site without launching it. Studio saves report
its refusals by path and message; `Manager.Launch` refuses with the first status
refusal if there is one. A prop option or table game cannot give a status that
is kept up by its giver, because neither has a sheet to keep it on. The check
names the prop and its option at `statuses.<id>`, or the game at
`games.<game>.<id>`. A creature also giving the same status does not make either
giving valid. Kept statuses given by creatures or by a thing's user, and
ordinary statuses, are not refused by this rule.

The site check cannot tell whether a creature has a stored sheet in a run.
Play still refuses a kept giving without a giver sheet, including when content
changes under a running session.

For rulebook items, hosts pass `ItemNames()` to the site loader and read-back.
An authored `item:` names a full ref, such as `dnd5e:weapons:longsword`;
`CheckContent` checks that ref against the equipment catalogue rather than
compiling a custom block. `Loot` adds the catalogue entry to the acting
member's inventory with the authored count (one if omitted). `ToolNames()`
keys the tool catalogue by full refs such as `dnd5e:tools:thieves-tools`.
`Unlock` reads that entry from the acting member's sheet; a lock that names
one of the site's custom items still checks for a copy from that site.

## Arming and looting a creature

`Launch` starts with the rulebook stat block. A creature template's `weapons:`
replaces that list, then `addWeapons:` and `removeWeapons:` apply in that order.
The room binding applies its own replacement, additions and removals last.
These are catalogue weapon refs, not action refs. The resulting attacks and
any template `armor:` are assembled on the monster's sheet at spawn;
`LaunchTemplateSuite` checks the arming order.

`bodyEquipment` seats one grant per surviving weapon the author named and one
for the template's armor when written, alongside the binding's custom
`equipment:`. A weapon or armor supplied only by a stock stat block is not
loot. The grants neither equip the living creature nor change its attacks,
armor class, abilities or statuses. Its presented weapon still comes from its
sheet's attacks.

`Loot` lets the encounter move a downed creature's grants to a player once.
Rulebook grants land as catalogue inventory entries; custom items land as
stamped copies. Held props still transfer as holdings. The ordinary body
`looted` beat names only the looter and body; each `taken` beat is private to
the looter. `TestBodyArmsLoot` and `TestBodyArmsTakenBeatsArePrivate` exercise
the saved inventory and the two audiences.

`LootPreview` takes the same member, target and range as `Loot`. The host binds
`Member` to the caller and returns the preview only to that caller. It lists a
body's grants or a placed item's grant: one row per original grant ID (a full
rulebook ref or a site item ID), with its name, total count (one for each
omitted count), and whether the looker owns that one-per-character item. Held
props list their IDs and labels. The preview neither saves nor writes or
publishes a record or act. It checks the same down, reach and placement
visibility gates as `Loot`, without requiring the member's turn; those gates
can read roster sheets, but the ownership flag uses only the looker's sheet.
`TestLootPreviewListsBodyWithoutSavingOrTelling` checks the private read and
`TestLootPreviewRefusesWithLootSentinels` checks the refusal boundary.

`LootInput.Leave` excludes whole item IDs from a body's equipment in addition
to the unique items the looter already owns. Unknown IDs add no exclusions;
nil or empty leaves only those already owned. The list does not affect placed
items or held props. `TestLootLeavesChosenAndOwnedItemsForTheNextLooker`
checks both kinds of exclusion against the saved sheet and both players'
previews.

## Giving a status

The session compiles the site's status and asks resolution before landing it.
The YAML loader accepts `kept_by: giver` on a status. An ordinary status starts
one application per receiver. For a giver-kept status, one line or state gives
one application to all its receivers. The session lands that answer once and
tells each receiver who was given it using the condition address in that
receiver's resolution answer, not the giver's record or the delivery effects.
The encounter decides who sees those rows and any endings. Ignored repeats
don't land or reset anything; a restart is shown to retained receivers and can
end the benefit on someone left out. A status waiting for a named giving
reacts to a first giving, a giving that starts over, or a giving that holds
nothing. An ignored repeat does not count as given.

### A status's count

A giving's `until: { rounds: N }` counts world rounds. A fresh giving or one
that starts over clears all counts of its application before arming its own
count. An ignored repeat does not touch a timer. A counted kept giving's
lapse belongs to the giver, so it ends the whole giving. An ordinary count
belongs to the receiver; an item used on oneself counts on its user.

After saving the sheets and setting the giving's own timer, `land` applies
the rules' count changes in order. A status with `ends_after_given` can start
a separate named count after the holder receives the named status. With
`rounds_halve_when_given`, only the giving's own remaining count halves,
rounding down; no timer means nothing to scale. On a giver-kept status it is
the giver's cup that counts. When scaling leaves no rounds, the encounter
announces the lapse in the same verb, after the causing beat. The announcer
passes the count name and cause back to resolution; endings use the existing
audience. `TestCoffeeRoundsWithOneLeftEndsInTheCupVerb` plays that order.

The same landing takes each next-turn wait from resolution. If the holder
is on the world clock, it arms one round for the application and count the
rules named. It does this on a fresh giving and when the holder's fight
ends with the wait still active. In a fight it arms nothing: the holder's
turn start ends the status instead. Both endings say `next_turn`. For a
kept giving the wait is on the giver, and its lapse ends all the receiver
records. A restart with the same kept receivers clears the count without
announcing a new wait; it stays held across the next world round as built.

A rulebook condition made of the same parts, such as Dodging, waits too.
Its record is not at the application's address, so it is found only when
that first look finds nothing. The session asks the record, through
`events` alone, whether its holder holds it, whether it belongs to the
application, and whether its origin is something other than a site status.
The count's label is the condition's ref. Its application is the same on
every use, so before such a wait is armed or passed over, in a fight or
out of one, every count under that application is cleared. Telling the two
kinds of wait apart reads the holder's stored conditions for every wait, a
site status's in a fight too; that read can refuse the landing after the
sheets are saved, only on a repository fault re-reading a sheet the same
landing has just saved.

## Save rows in `Acts`

A save stays inside an open cast or activation only when its source is that cast's spell or that activation's ability: compare refs when both are present, otherwise compare exact non-empty names.
Every other save is its own `SaveResult` row, keeping its act ID without replacing the body a later segment continues from.
One roll has one account.

The encounter tells a standalone status save to the saver and those who see them, and tells a concentration check to every member.
On shared view, `Acts` also gives party members the entries they read through friends; on own view, they read only their own story.

## Projecting a keyed opening

`projectKeyedOpening` reads one unlock act for one player from the original
encounter Record and that player's authorized Story over the same window.
It uses the existing Act decoders for attributed action, layout, reveals and
world ticks. `Via` still identifies what comes through a friend; it never
updates the recipient's personal visibility. The source link verifies which
opening a receipt describes, not who may read the opener or key.

The projection keeps the retained floor evidence before the opening apart
from ordered observations and Story entries during it. It keeps two looks
in the same phase when the Record contains both, with the reveal in between.
An omitted floor sweep keeps the last set in this opening, if any; an
omitted door means no testimony at that cut. Observation time zero is valid.
A reveal can come from another door in the same concealment without leaving
a second keyed look; the projection renders neither this absence nor a wake
resumed by a later command from the live world. A missing source fails the
projection. First-light floor and earlier trimmed floor are not reconstructed
from Story deltas.

`Manager.PersonalStory` supports a quiet world-clock subset, not general
Act replay. A one-cell voluntary approach needs a retained owner result or
current witness testimony at both ends; a landing-only witness, multi-cell
path, crossing, interruption, or other effects do not qualify. An unrolled
keyed opening needs the complete same-act evidence and one final world tick.
The encounter owns the private receipt readers; session still verifies the
original source, seat, and Story audience.

Only `cells_revealed` is supported for floor replay. The recipient's own
floor carries its same-cut complete atlas; friends' floor stays testimony
with `Via`. A valid `concealment_revealed` source is different from a broken
floor link, but it still stops replay: an atlas alone cannot apply the newly
learned secret, door, and prop facts. No concealed source is remapped to
ordinary floor or filled in from the live map.

A legacy sight marker is not an authored occurrence. It can be covered by
positively linked target-only evidence and an independent direct current
open-door result, even for a far-side witness not told the attribution. If
an attributed cue is relayed it keeps `Via`; no cue is synthesized and no
cue discloses the key. New creature sightings, other unrepresented direct
sight changes, or unsupported relayed markers stop that seat's interval.
Missing evidence, paused wakes, launch and Hold also stop replay rather
than emitting a partial result.

`Manager.PersonalCheckpoint` requires a real supported complete head and
reads the owner sheet, personal knowledge and quiet scene under one guard.
`PersonalStory` resumes only at a complete delivery in that seat's scope;
private receipts that did not become deliveries are not boundaries. Neither
method issues public cursors. `TestPersonalReplayManagerResumesOnlyPersonalCompleteEvidence`
exercises the public Manager seam, while `TestKeyedDeliveriesAcrossRealHallCuts`
and `TestKeyedDeliveriesSeparateConcealmentFromInvalidFloorLink` verify
coverage and secure refusal before and after provider save/load.

## Reading it

Start with `doc.go` for the laws, then `example_session_test.go` — the
acceptance story, executable, with a transcript `go test` re-proves.

```
go run ./cmd/session-workbench
./scripts/verify.sh rulebooks/dnd5e/session
```

## Deliberately not here

This file carries the **charter**, which barely changes. What is *currently
implemented* lives in `doc.go` beside the code; what is *verified* lives in the
tests; how healthy it is lives in `docs/quality.md`. A README that tracks
progress is a README that lies, and it lies quietly.
