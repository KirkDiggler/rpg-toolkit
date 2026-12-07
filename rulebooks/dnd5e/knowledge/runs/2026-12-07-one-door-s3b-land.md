# Run — 2026-12-07 — Any sender lands a moment and gets its answer back (encounter)

Slice S3b of the one-door plan, story [rpg-project#1583](https://github.com/KirkDiggler/rpg-project/issues/1583), slice issue [rpg-project#1588](https://github.com/KirkDiggler/rpg-project/issues/1588). Base: `rpg-toolkit` `main` at `020787ee`. Supersedes draft [rpg-toolkit#2832](https://github.com/KirkDiggler/rpg-toolkit/pull/2832).

## Shipped

- `Encounter.Land(*LandInput) (*LandOutput, error)`: a registered sender lands one of its moments, his machine steps, the firing step may pick from a list that answers to that sender, and the row's answer comes back unread. It opens no act, spends no clock and rolls only the die it is handed — [rpg-project#1588](https://github.com/KirkDiggler/rpg-project/issues/1588).
- A sender's moments join the machine vocabulary (whole, untimed words, so a sleeping machine still steps); `BeatWord.Sender` says whose; a moment that names who it is about reads `noted:` of that one.
- The pick rule at bind is the beat's and the list's: a world moment picks only world lists, a sender's moment only its own sender's, and only when the sender says it carries the answer out.
- Registration refuses a timed moment, a repeated or world-owned moment word, a family-shaped word and a blank notice, each by its reason.
- The answered record of a landing carries sender, moment, the sender's folded words, about, routine, list and the numbers handed; the table beat carries a host row as authored.

## Decided

- The door's two questions are split: `moment.picks` is whether the beat may pick at all (the beat's own rule), `landWith.answer` is whether the caller wants the answer back — [rpg-project#1588](https://github.com/KirkDiggler/rpg-project/issues/1588).
- Who is told of what a landing writes is the sender's: the state and role-state beats go to the landing's audience, nil is the record only; the world's landings keep today's audiences (G3).
- A step whose list has no open row commits for a sender when it says so (`CommitWithoutRow`) and keeps the world's retry rule otherwise (G2).
- Land reads the creature's facts through `factsFor`; unifying the two fact doors is S4's.
- A notice a sender does not declare is refused: the sender owns what it hands him.
- "No row" is the moment's meaning, not the call's: `BeatWord.StepStands` (the world's moments declare false); `LandInput.CommitWithoutRow` and `LandInput.Open` are gone, the sender's `Open` sees the landing's notices in his facts.
- The lead's reading, for the operator to overturn: entering a state has the same outcomes whoever landed the moment (they are his machine's, not the sender's answer), so a note about the one named is written and a status is made due as for a world beat, and what such an outcome writes goes to the landing's audience, none meaning the record only.
- A creature the world would not step (down, or in a fight) is not stepped by a landing.
- A landing writes a record-only decide trace saying answered, no open row, no step picked or no routine.

## Found

- No pin moved: nothing compiled gained a field, so the castle content hash is as S3a left it.
- `MachineWordsWith` and the sender notion in the served machine words are left for S6d; this slice adds `BeatWord.Sender` only.
- A status a state gives is held due in memory and not saved, so a save between a landing and the host's take loses it, as it does for a world beat; the state itself survives.
- A state's note written into a thing (`In`) and a read from a thing keep the world's own audiences under a landing; nothing in this slice exercises them.

## Mistaken

- None this run.
