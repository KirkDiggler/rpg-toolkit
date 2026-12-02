# Run — 2026-12-02 — a thing keeps notes, S1 writing where it lies

Slice [rpg-project#1409](https://github.com/KirkDiggler/rpg-project/issues/1409) of story [rpg-project#1408](https://github.com/KirkDiggler/rpg-project/issues/1408), first half (writing). Base: `rpg-toolkit` `main` at [`124cd075`](https://github.com/KirkDiggler/rpg-toolkit/commit/124cd075).

One line per entry.

## Shipped

- A state's `give: { topic, as, to: <prop id>, about }` writes a note in a prop of the field, in the store creatures keep theirs in, under the prop's own key, saying who wrote it — [rpg-project#1409](https://github.com/KirkDiggler/rpg-project/issues/1409).
- The load check admits a prop of the field as an observer holding named topics only, and refuses a prop holding a sighting, a prop the field lacks, and any other non-member — [rpg-project#1409](https://github.com/KirkDiggler/rpg-project/issues/1409).
- The compiler refuses an unknown prop id, a prop id that is also a who-word, a `heard_by` on a write, and every `from:` reading, and the read-back says a write truthfully — [rpg-project#1409](https://github.com/KirkDiggler/rpg-project/issues/1409).

## Decided

- The writer's channel is `ChannelJudgement`; the issue adds only a `read` channel, and that is the second half's — [Rests-on](https://github.com/KirkDiggler/rpg-project/issues/1409#issuecomment-7330315467).
- A note already in the thing follows `holdTopic`'s keep rule: the same value keeps its first payload and its first writer, another value replaces it — [issue item 6](https://github.com/KirkDiggler/rpg-project/issues/1409).
- A write that did not happen is a `behavior_work` record with status `not_written`, the thing, the topic and a reason (down, carried, out of reach, not on the floor within reach), so the session's beat families are untouched — [issue item 10](https://github.com/KirkDiggler/rpg-project/issues/1409).
- Writes are not counted as gives of a topic for guards, but the compiler's value rule still counts them, so the reference site's own give carries `as: yes` too — [the gap](https://github.com/KirkDiggler/rpg-project/issues/1409#issuecomment-7330564997).
- A valid `from:` is refused with a sentence until the second half — [the gap](https://github.com/KirkDiggler/rpg-project/issues/1409#issuecomment-7330565559).
- A line row's `from:` is refused at its own path, because `from` joined `giveKeys` and a row would otherwise compile and drop it — [amendment](https://github.com/KirkDiggler/rpg-project/issues/1409#issuecomment-7330805770).

## Found

- The castle's content hash walks compiled fields by reflection, so a new field moves it though the file is byte-identical; the Rests-on said no pin would move — [failing list](https://github.com/KirkDiggler/rpg-project/issues/1409#issuecomment-7330560550).
- Every guard on the reference site hears a claim said to one of them, so a test about the guard out of reach moves the near guard away too — [rpg-project#1409](https://github.com/KirkDiggler/rpg-project/issues/1409).
- A down creature is never stepped by a heard beat, so the writer-is-down check is asked of its one door in an internal test — [rpg-project#1409](https://github.com/KirkDiggler/rpg-project/issues/1409).

## Mistaken

- A row's `from:` compiled and was dropped: adding a key to `giveKeys` made it known to every reader of a give, and only the state's reader was checked; found by the steward's review — [review](https://github.com/KirkDiggler/rpg-project/issues/1409#issuecomment-7330797798).
- Three test files were edited before the failing-test list was posted, against the order of work; the list was written from the run printed before the edits — [failing list](https://github.com/KirkDiggler/rpg-project/issues/1409#issuecomment-7330560550).
- The Rests-on F7 answer was wrong about the content hash pin, found by the first full run — [failing list](https://github.com/KirkDiggler/rpg-project/issues/1409#issuecomment-7330560550).
