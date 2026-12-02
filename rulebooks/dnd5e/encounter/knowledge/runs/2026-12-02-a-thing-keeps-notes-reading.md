# Run — 2026-12-02 — a thing keeps notes, S2 reading where it lies

Slice [rpg-project#1409](https://github.com/KirkDiggler/rpg-project/issues/1409) of story [rpg-project#1408](https://github.com/KirkDiggler/rpg-project/issues/1408), second half (reading). Base: `rpg-toolkit` `main` at [`e8f8109a`](https://github.com/KirkDiggler/rpg-toolkit/commit/e8f8109a).

One line per entry.

## Shipped

- A state's `give: { topic, from: <prop id>, to: itself }` reads what a prop holds on the topic: the creature comes to hold each note through `read`, with its value and its writer, and the prop is left as it was — [rpg-project#1409](https://github.com/KirkDiggler/rpg-project/issues/1409).
- The reader wakes when the note is new to him or its value changed, never on the same value again, through the rule a state's own give already has — [Rests-on](https://github.com/KirkDiggler/rpg-project/issues/1409#issuecomment-7331431106).
- The read-back says a read as a read; `from` is a said key — [rpg-project#1409](https://github.com/KirkDiggler/rpg-project/issues/1409).

## Decided

- A read goes through `holdTopic` once per subject, so the keep rule and the wake are the existing ones, with the writer carried in the payload's `by` — [Rests-on](https://github.com/KirkDiggler/rpg-project/issues/1409#issuecomment-7331431106).
- A read gives no value of its own: neither the compiler's value rule nor the engine's granted topics count it — [Rests-on](https://github.com/KirkDiggler/rpg-project/issues/1409#issuecomment-7331431106).
- A read relists the reader's listeners before it lands the wake, because the step that entered the state relists him only after its outcomes — [rpg-project#1409](https://github.com/KirkDiggler/rpg-project/issues/1409).
- A read that did not happen is a `behavior_work` record with status `not_read` and the reason, as a write's is — [issue item 10](https://github.com/KirkDiggler/rpg-project/issues/1409).

## Found

- A state's own give is judged by the listeners of the state the step left, not the one it entered; a read had to relist first — [rpg-project#1409](https://github.com/KirkDiggler/rpg-project/issues/1409).
- `Recognition.From` moves the castle's content hash by the same reflection walk as `In`; the castle file is byte-identical — [failing list](https://github.com/KirkDiggler/rpg-project/issues/1409#issuecomment-7331532153).
- The generic state-give read-back said a read as a note a creature takes, and no test caught it — [failing list](https://github.com/KirkDiggler/rpg-project/issues/1409#issuecomment-7331532153).

## Mistaken

- A fixture edit was written through a full disk and truncated the file to nothing; restored from git, and the cause was a 93G build cache — [rpg-project#1409](https://github.com/KirkDiggler/rpg-project/issues/1409).
