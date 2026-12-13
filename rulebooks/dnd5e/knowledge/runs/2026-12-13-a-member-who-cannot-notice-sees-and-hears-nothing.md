# Run — 2026-12-13 — Status wiring S3: a member who cannot notice sees and hears nothing

Slice [rpg-project#1768](https://github.com/KirkDiggler/rpg-project/issues/1768) of story [rpg-project#1670](https://github.com/KirkDiggler/rpg-project/issues/1670). Base: `rpg-toolkit` `main` at [`44ec1ef35d34e93d8f1e8d5cc99ce1689aab9f2a`](https://github.com/KirkDiggler/rpg-toolkit/commit/44ec1ef35d34e93d8f1e8d5cc99ce1689aab9f2a).

## Shipped

- Character and monster `SightFeet` and `PassivePerception` answer zero when the holder cannot notice or the held conditions cannot be read; nothing is written, the answers return when the hold ends, and `notice` stays held back — [slice](https://github.com/KirkDiggler/rpg-project/issues/1768).

## Decided

- Cannot notice is answered where the sheet says how far it sees and how well it hears · options: a check at every sight or hearing call site; a zero stored on the sheet · because: the meaning is “neither sees nor hears,” consumers of these two sheet answers pull them fresh, and an answer leaves nothing to restore; the session's raw reads and the encounter's spoken words are follow-up work — [slice](https://github.com/KirkDiggler/rpg-project/issues/1768).
- Zero is a stated sight answer for a holder that cannot notice, not the default for an unstated range; the sheet still supplies the ordinary 120 feet in that case — [sight contract](https://github.com/KirkDiggler/rpg-project/issues/1768).

## Found

- Before the fix the held character gave 120 feet and passive 11; the held monsters with and without darkvision gave 60/15 and 120/12, respectively, even on reload; the unchanged controls included all three other restrictions and the authored monster senses — [slice](https://github.com/KirkDiggler/rpg-project/issues/1768).
- The session sight seam already forwards zero to the encounter, but live creature facts and table reads use stored passive Perception, and a separate template projection displays it; `monster.Data` has no sight or passive-Perception method of its own — [slice census](https://github.com/KirkDiggler/rpg-project/issues/1768).

## Mistaken

- No implementation mistake observed; the red run reproduced that the four readers did not yet consult the held notice restriction — [slice](https://github.com/KirkDiggler/rpg-project/issues/1768).
