# Run — 2026-12-31 — who would hear a voice

This run adds the encounter's hearing read, step 1 of the hearing order for story [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949). It starts from `main` at [`ec567a737`](https://github.com/KirkDiggler/rpg-toolkit/commit/ec567a737) and touches the `rulebooks/dnd5e/encounter` module only. resolution and session are untouched. Resolution's capability comes next, then session's repin.

## Shipped

- **`Encounter.HearsVoiceOf(listener, speaker) (hears, known bool)`** and **`Encounter.VoiceHearers(speaker) ([]MemberID, bool)`**. These are two doors over one answer, `voice.go`.
  - The answer is the one a line said now at `speak` from the speaker's cell, to nobody, would deliver: `perceive`, the computation `utter` runs for every `say`.
  - A member hears when it would catch the words or notice the voice.
- **`facet.heardVoice`**, the one predicate for "this member heard the voice". `utter` lands the voice by it, `hearLine` wakes by it, and both doors read it. The line and the read cannot drift apart.
- **README**, in the Hearing section: the read and its answers.

## The brief assumed `hearersOf`; `say` does not use it

The brief asked for a read reusing `hearersOf` and the voice DC. But `say` never goes through `hearersOf`. That function lands deeds' sounds: clang, crash, boom. A spoken line goes through `perceive`, which has the voice's own rules:

- the words are caught flat in the speaker's room, with no passive check;
- speech carries thirty feet through an open doorway (rpg-project#953);
- shout and scream reach further;
- a sheet that cannot notice perceives nothing;
- only beyond the words does noticing the voice fall back to passive Perception against DC 5 plus 5 a room.

"Agrees with what `say` delivers" and "reuses `hearersOf`" cannot both hold, so the read is built on `perceive`. The brief's "passive 0 never hears" holds only beyond the words' reach. In the speaker's room, or just through an open door, a passive-0 listener catches the words, because that is what `say` delivers today. Changing that would be a new rule, which this piece must not add.

## The speaker

`HearsVoiceOf(her, her)` is true, known. `perceive` has the speaker perceive her own line, so no special case was written. Song of Rest counts the bard among those who hear her song, and finds her in `VoiceHearers` as it stands. Turn Undead asks only about the undead its area catches, and the area catches others, so the cleric is never asked about.

## Tests (`voice_test.go`)

The hall of `noise_test.go`, with alice speaking in room a:

- in the room with passive 0: hears;
- through the open door with passive 0: hears (the words carry);
- far in room b with passive 10: hears, with 9 or 0: does not;
- room c with passive 15: hears;
- down: does not;
- cannot notice: does not;
- door closed: the doorway listener, the passive-10 one and room c all stop hearing;
- the speaker hears herself;
- a listener or speaker who is no member is unknown.

Agreement: alice says a line to the one beside her, with the door open and then shut. The voice lands on exactly the members the read named, and reading first landed nothing.

- **Against a stub** (no one hears): five of six tests fail. The sixth, reading lands nothing, is a guard against a read that lands.
- **Mutants**, all killed:
  - words only;
  - noticed only;
  - the speaker left out;
  - no roster check on the listener;
  - shout, or whisper, in place of speak;
  - an error answered as known;
  - true answered as unknown;
  - false answered as true;
  - `utter` landing by words alone.
- **Dropped:** two checks whose mutants survived were redundant, because the roster and the map go together and `perceive` refuses an unknown speaker.
