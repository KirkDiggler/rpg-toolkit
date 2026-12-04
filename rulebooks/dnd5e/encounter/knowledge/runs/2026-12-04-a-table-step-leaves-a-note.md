# Run — 2026-12-04 — a table step can leave a note with those who saw it

Slice [rpg-project#1527](https://github.com/KirkDiggler/rpg-project/issues/1527) of story [rpg-project#1458](https://github.com/KirkDiggler/rpg-project/issues/1458), the encounter and `dungeonspec` PR.

## Shipped

- `TableStepDetail.Note *TableNote` (`json:"-"`), `TableNote{Topic, Subject, Holders}`: after the step's beat each holder, in sorted order, holds the topic about the subject by sight through `holdTopic` — [rpg-project#1527](https://github.com/KirkDiggler/rpg-project/issues/1527).
- `recognitionLine.quiet` and `recognitionLine.table`: a quiet note is held and wakes the holder's machine and appends no `recognized` beat; the testimony carries `table` — [rpg-project#1527](https://github.com/KirkDiggler/rpg-project/issues/1527).
- `noteRevision` skips a holding whose testimony names a table — [rpg-project#1527](https://github.com/KirkDiggler/rpg-project/issues/1527).
- `GameTableSpec.CaughtTopic` / `CompiledGameTable.CaughtTopic` (`caughtTopic`, omitted when empty); `lineGrantedTopics` (and so `grantedTopicsOf`) counts it — [rpg-project#1527](https://github.com/KirkDiggler/rpg-project/issues/1527).

## Decided

- The table's topic is counted in `lineGrantedTopics`, not only in `grantedTopicsOf`, because a line's `noted` requirement reads the first and an `on: topic:<word>` the second; the issue names both readers — [rpg-project#1527](https://github.com/KirkDiggler/rpg-project/issues/1527).
- A note with no holders is allowed and does nothing; the issue lists no refusal for it — [rpg-project#1527](https://github.com/KirkDiggler/rpg-project/issues/1527).
- A stranger holder or subject is refused with both `ErrInvalidData` and `ErrNotMember`, so a caller may match either — [rpg-project#1527](https://github.com/KirkDiggler/rpg-project/issues/1527).
- `caughtTopic` gets no word rule beyond being omitted when empty: a line's `give: topic` has none either — [rpg-project#1527](https://github.com/KirkDiggler/rpg-project/issues/1527).

## Found

- A table's note met a line's note on the same topic in both orders and was wrong in both: it replaced a line's value with none and moved the revision, and a line landing on a table's note was kept out of the revision. Now a table's note never replaces a holding (the machine still wakes) and a line replaces a table's and clears its mark — [review](https://github.com/KirkDiggler/rpg-toolkit/pull/2763#pullrequestreview-6181298903).
- A fixture guard at a fight's hostile stance put the actor in a bubble, where `spendWorldAction` raises nothing and no wake is stepped; the fixture's second guard is a neutral listener — [rpg-project#1527](https://github.com/KirkDiggler/rpg-project/issues/1527).
- No hash pin moved: no committed site writes a table, and the key is omitted when empty. The one pin that moved is the `TableStepDetail` field list in `outcome_test.go`, which gains `Note` — [rpg-project#1527](https://github.com/KirkDiggler/rpg-project/issues/1527).

## Mistaken

- The first cut wrote a table note through the same keep-the-first-payload rule as a line, which was right only for a note nobody else had given; nothing tried the two orders until review — [review](https://github.com/KirkDiggler/rpg-toolkit/pull/2763#pullrequestreview-6181298903).
