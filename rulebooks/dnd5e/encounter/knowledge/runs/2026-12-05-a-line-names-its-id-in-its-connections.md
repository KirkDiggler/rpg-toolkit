# Run — 2026-12-05 — the read-back's line statements carry the line's id (dungeonspec/readback)

For the studio timeline, which wants to say a guard "was offered a status by the line …": a recorded `spoke` beat names the line in its `option` key, and until now the read-back said that id only inside a sentence.

## Shipped

- A `line` statement and each `line.grant` statement of that line carry a connection `{kind: option, id: <line id>, role: of}`. The `spoke` beat's `option` is `Option.ID`, the same value, so the join is on equal ids. A line's id is its target's own, so the join is the id plus the statement's subject (the creature or prop; for a line written once under a conversation, the conversation).
- A note's give already carried the line as the `on` connection of its cause, and is left as it was: no second `option` connection on it. A line with no id adds none.

## Decided

- The conversation id is NOT added to the grants. A line written once is already said to its conversation (`said-to`, kind `shared-lines`), the grant's path names it, and a conversation's statements are exactly its copies on each carrier (`sharedlines_edges_test.go`), which are of no conversation: adding it breaks that.

## Found

- Pins that moved, additive only (no deletions): `readback/testdata/hail-site.readback.json` (one connection) and `readback/testdata/conversations-site.readback.json`. Text and folded goldens did not move; no sentence changed.
