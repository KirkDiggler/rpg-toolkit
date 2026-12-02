# Run — 2026-12-02 — the gate's claims S2 a telling wakes its hearer

Slice [rpg-project#1413](https://github.com/KirkDiggler/rpg-project/issues/1413) of story [rpg-project#1408](https://github.com/KirkDiggler/rpg-project/issues/1408). Base: `rpg-toolkit` `main` at [`c0a8505a`](https://github.com/KirkDiggler/rpg-toolkit/commit/c0a8505a2a72787803375ec5b0314649cf4f33bc).

## Shipped

- A step may wait for one topic, `on: topic:<id>`; the wake carries the topic and the value told, and a saved landed beat keeps both — [rpg-project#1413](https://github.com/KirkDiggler/rpg-project/issues/1413).
- A line's row that tells a note wakes the one spoken to and each carrier who caught the words every time it is told, a note already held too, with the first payload kept — [rpg-project#1413](https://github.com/KirkDiggler/rpg-project/issues/1413).
- A small gate fixture (one shared claim topic, a routine that counts by its own states) and one test that adds a third claim as one line's rows — [rpg-project#1413](https://github.com/KirkDiggler/rpg-project/issues/1413).

## Decided

- A repeated telling wakes only `topic:<id>`; the bare `topic` beat and a state's own give keep news-only, so no authored site changes — [the issue's decided paragraph](https://github.com/KirkDiggler/rpg-project/issues/1413).
- The beat is a new open word `topic:` in the words table (Names), so `noted:` and `noted.as:` are read on it and the guard `topic:<id>` stays refused by where it is written — [rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/1413#issuecomment-7331064616).
- A `topic:<id>` beat for a topic nothing gives is refused at the step's `on` in a sentence, since it could never wake — [rpg-project#1413](https://github.com/KirkDiggler/rpg-project/issues/1413).
- A telling is a line's row (`line.option` set, not `holdersOnly`); an outcome granting without a line wakes on news alone, as before — [rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/1413#issuecomment-7331064616).
- The fixture is Go-built in an internal test, not a site file, because the landed beats and the machine blob are the composition's own — [rpg-project#1413](https://github.com/KirkDiggler/rpg-project/issues/1413).

## Found

- Eleven pins listed the beats `noted:` is read on as a sentence or list; each gains `topic:` after `topic` and nothing else moved — [failing-tests comment](https://github.com/KirkDiggler/rpg-project/issues/1413#issuecomment-7331143836).
- No byte pin, hash pin or golden holds a landed `topic` beat, so the castle and every saved form are unchanged — [rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/1413#issuecomment-7331064616).
- The states dialect has no check that a `noted` guard's topic is given anywhere; `on: topic:<id>` there is only checked by the engine's beat word — [rpg-project#1413](https://github.com/KirkDiggler/rpg-project/issues/1413).

## Mistaken

- The failing-tests comment said the Names list in `TestMachineWords_WhereAllowedIsPinned` moves; only `noted:`'s allowed list does, since the Names list holds whole words — [failing-tests comment](https://github.com/KirkDiggler/rpg-project/issues/1413#issuecomment-7331143836).
