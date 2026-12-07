# Run — 2026-12-07 — A sender owns its words; a list says its sender (encounter)

Slice S3a of the one-door plan, story [rpg-project#1583](https://github.com/KirkDiggler/rpg-project/issues/1583), slice issue [rpg-project#1587](https://github.com/KirkDiggler/rpg-project/issues/1587). Base: `rpg-toolkit` `main` at `982c6cc4`.

## Shipped

- The `Sender` contract (`sender.go`): name, moments, notices, `Decode`, `CheckRow`, `Open`, `Kind`, `Words`; `SenderName`, `SenderWorld`, `SenderSet`, `NewSenderSet`, `WorldSender`, `ErrBadSender` — [rpg-project#1587](https://github.com/KirkDiggler/rpg-project/issues/1587).
- The world as the first sender: its legality rules (`worldSender.CheckRow`, the key-by-key word rules that lived in `validateEntry`) and its row wording in full and folded (`sender_words.go`, moved out of `readback`) — [rpg-project#1587](https://github.com/KirkDiggler/rpg-project/issues/1587).
- `BoundBehavior.Lists` (list to sender, omitted when empty); bind judges each list by its sender; `SetupInput.Senders`, `LoadEncounterInput.Senders`, `readback.OfWith` — [rpg-project#1587](https://github.com/KirkDiggler/rpg-project/issues/1587).
- The module pins mind/behavior v0.33.0; the castle read-back, in full and folded, reads word for word as before.

## Decided

- `CheckRow` takes the list's key and the row's index (`CheckRowInput`), because the world's rule is "a verdict list or a time list" and its refusals name the entry — [rpg-project#1587](https://github.com/KirkDiggler/rpg-project/issues/1587).
- `Words` returns what a leaf row does, not the whole sentence: the reader keeps the row's `when`, its fact, its weight and a group's rows, which are not a sender's — [rpg-project#1587](https://github.com/KirkDiggler/rpg-project/issues/1587).
- A non-world sender's wording is proven on its real rows at bind, not at registration: a row its sender cannot say, says empty, or says as anything but a lower-case verb phrase with no stop is refused by that reason — [rpg-project#1587](https://github.com/KirkDiggler/rpg-project/issues/1587).
- A group row is the encounter's to check; the sender's `CheckRow` and `Words` are asked about each leaf inside it, and only the world's `CheckGroup` judges a group's own header — [rpg-project#1587](https://github.com/KirkDiggler/rpg-project/issues/1587).
- A host row read where its sender was not given says so plainly instead of "does nothing" — [rpg-project#1587](https://github.com/KirkDiggler/rpg-project/issues/1587).

## Found

- The content hash moves twice, each proved alone: the mind/behavior v0.33.0 pin on a clean main moves `7a1b977d` to `3008bb96`; `BoundBehavior.Lists` moves that to `aca6cca1`.
- `CheckBehaviors` and the field-level member check have no encounter to hold senders, so they take none yet; S3b and S6b decide how a host hands senders to the compile.

- A group's own `when` under a verdict list had no test of its own on main either; it has one now.

## Mistaken

- The first `worldSender.CheckRow` dropped the `play` and `table`-key rules and the full gate caught it (`TestTheTableKeyTakesOnlyPlayInTheEncounter`); I had read the rules from a stale copy of the file. The existing validation tests are what pinned it.
