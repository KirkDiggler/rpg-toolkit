# Run — 2026-12-10 — S21b a status lands on the creature's own machine (session half)

Slice [rpg-project#1656](https://github.com/KirkDiggler/rpg-project/issues/1656), ruling 38 on rpg-project#851. Base: `rpg-toolkit` `main` at `23caf24e`; pins `rulebooks/dnd5e/encounter` v0.332.5.

## Shipped

- At commit, after the sheets are final and before the save: for each monster sheet the verb wrote, the held list the status word reads (site statuses and rulebook conditions) before and after; what changed lands through the encounter's `LandStatusChanges` (ends before gives); the creature's machine steps in the same verb, saved with it. A second giving changes nothing and lands nothing. A player's character lands nothing.
- One pass per verb across commits: after landing, what a creature holds is taken in as seen, and so is what answers made due (given in `giveDueStatuses`), so no status lands twice in a verb and no pair of creatures can pass statuses back and forth.
- `status-landing-cut` is a record-only beat (R9). `LoadJSON` and the existing names joined the no-check allow-list.
- Production files changed: 3 (`status_landing.go`, `write.go`, `act_family.go`).

## Decided

- "Before" is the stored conditions blob a monster sheet had when the verb first replaced it; the held list is read by decoding the blobs (`conditions.LoadJSON`, bus-free), so no monster is loaded and the load-count pins hold.
- The giver is named only when the condition records one and the creature could perceive them (`ObservedContext`); never for oneself.
- A landing never fails the verb: a fault goes on the report.

## Found

- The test driver `session.Pass{}` never consults a creature's machine; a scene whose guard must step uses `session.Driver()`.
- A site status's condition records no giver (its origin's entity is the receiver), so a row on `status_given:` answers to the room for a given site status; only a condition with a source member (a Bless) can name one.
- Statuses end for a monster by a lapse, a fight, or the machine; a player's rest does not end a monster's.
- Contest tests (the whole contest through `TableMove`) pass unchanged with guards reacting at once; a contest test with a listening guard is added.
- Review gaps: `play` was already in `needsATime` on main (now pinned beside the roll and the show, mutant run); the reload test now plays its two runs side by side (6.4 s to 3.6 s under -race), the contest test stays 3.3 s.

## Mistaken

- none observed.
