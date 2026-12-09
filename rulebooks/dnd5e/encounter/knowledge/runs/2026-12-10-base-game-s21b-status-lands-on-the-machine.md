# Run — 2026-12-10 — S21b a status given or ended lands at once on his own machine (encounter half)

Slice [rpg-project#1656](https://github.com/KirkDiggler/rpg-project/issues/1656), ruling 38 on rpg-project#851. Base: `rpg-toolkit` `main` after rpg-toolkit#2908.

## Shipped

- Two open-slot beats, `status_given:<id>` and `status_ended:<id>`, in the machine-word table beside `topic:<id>`: they name the giver when known and may pick (a row answers). The site check refuses an id that is neither a declared status nor, with the rulebook's names, a condition, with the nearest names.
- `Encounter.LandStatusChanges`: the verb the session calls with what changed on a member's sheet. Ends before gives, by id, each once; steps the creature's machine at once through the world's own `react`; a row on the moment answers through the opportunity path.
- Loop guard: a status given while answers are carried out stays due for the session and lands no moment in this verb; `LandStatusChangesOutput.GivenDuring` and a record-only `status-landing-cut` entry name it.
- Production files changed: 7.

## Decided

- NOT through `Land`: it refuses the world as sender by design. `react` is the topic-told path; the two beats join `barred` and `approached` on the opportunity list so a row may answer (ruling 38's authorization).
- No machine, nobody listening, or down or in a fight lands nothing and refuses nothing; the last is also traced record only.
- A moment about no one (an end, a lapse) still answers; the row's answer is said to the room.
- A state cannot give a status to itself (only the one named, the party in sight, or the gone), so the loop guard is tested on the one named.

## Found

- Mechanical consequences, no meaning changed: every sentence that lists the beats that name someone or may pick, and the word-table pins, gain the two words (expected lists extended in 15 tests, listed in the commit).
- Existing sites compile byte-identically: the castle hash pin and the goldens pass unchanged.

## Mistaken

- none observed.
