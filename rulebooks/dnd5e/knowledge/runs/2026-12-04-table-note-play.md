# Run — 2026-12-04 — Table games a caught turn names who saw it (tableplay)

Slice: the tableplay PR of [rpg-project#1527](https://github.com/KirkDiggler/rpg-project/issues/1527), story [rpg-project#1458](https://github.com/KirkDiggler/rpg-project/issues/1458). Base: `rpg-toolkit` `main` at [`e17236e5`](https://github.com/KirkDiggler/rpg-toolkit/commit/e17236e5).

## Shipped

- `Settings.CaughtTopic` and `Step.Note` (`StepNote{Topic, Subject, Holders}`), set on the record-only `compared` step when the topic is written and a seat beat the cheat — [https://github.com/KirkDiggler/rpg-project/issues/1527](https://github.com/KirkDiggler/rpg-project/issues/1527).

## Decided

- `Step.Note` is `json:"-"`, so the recorded step data does not change and no seat can read it; the session copies it into the encounter's table detail — [slice issue](https://github.com/KirkDiggler/rpg-project/issues/1527).
- `Holders` is `Beaten` in table order, guards included, and the subject is the turner — [slice issue](https://github.com/KirkDiggler/rpg-project/issues/1527).
- tableplay does not judge the topic word: the encounter compiler refuses a malformed one — [slice issue](https://github.com/KirkDiggler/rpg-project/issues/1527).

## Found

- A step's view, story and recorded data are identical with the topic written and unwritten; `Settings` is the only place the word lives, and `View` carries no `Settings` field of it — [slice issue](https://github.com/KirkDiggler/rpg-project/issues/1527).

## Mistaken

- none observed — [https://github.com/KirkDiggler/rpg-project/issues/1527](https://github.com/KirkDiggler/rpg-project/issues/1527).
