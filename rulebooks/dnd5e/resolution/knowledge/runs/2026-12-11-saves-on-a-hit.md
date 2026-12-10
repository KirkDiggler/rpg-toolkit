# Run — 2026-12-11 — Status and effects S-hit any save asked on a hit is rolled and answered

Slice [rpg-project#1713](https://github.com/KirkDiggler/rpg-project/issues/1713) of story [rpg-project#1670](https://github.com/KirkDiggler/rpg-project/issues/1670). Base: `rpg-toolkit` `main` at [`eb9d42f8`](https://github.com/KirkDiggler/rpg-toolkit/commit/eb9d42f8).

## Shipped

- A follow-up a hit collects whose cause's trigger is not concentration is rolled with the save machine and answered as it says (OnSuccess on a success, OnFailure on a failure, as the owner's removal); only a roll whose trigger is concentration is told as a concentration check or matched to a break — [rpg-project#1713](https://github.com/KirkDiggler/rpg-project/issues/1713).

## Decided

- The concentration path is left alone and the other follow-ups get their own, the one the turn's end already used, lifted into `answerSave`: a contest delivers its removal on a failure only, and the existing tests call `followUpContest` directly — [rpg-project#1713](https://github.com/KirkDiggler/rpg-project/issues/1713).
- `FollowUpOutcome` carries the cause its question asked with, because a roll recorded without it cannot say whether it was concentration; the readers `checksFrom` and `checkFor` (and through them `breaksFrom` and `attributeToSteps`) take only concentration rolls — [rpg-project#1713](https://github.com/KirkDiggler/rpg-project/issues/1713).
- A hit's question naming neither answer is refused as `a follow-up by "<id>" names no owner for either answer to end`; the concentration path keeps `names no owner for its failure to end` — [rpg-project#1713](https://github.com/KirkDiggler/rpg-project/issues/1713).

## Found

- Before this slice a success on a non-concentration question refused the output (`made a concentration check while holding nothing this interaction can name`) and a success-only question refused the hit (`names no owner for its failure to end`) — [rpg-project#1713](https://github.com/KirkDiggler/rpg-project/issues/1713).
- Only the concentration part builds a question with the concentration trigger at v0.302.0, so the cause alone separates the two kinds — [rpg-project#1713](https://github.com/KirkDiggler/rpg-project/issues/1713).

## Mistaken

- None observed.
