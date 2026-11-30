# Run — 2026-11-30 — a line is offered at what he has noted about you

Slice [rpg-project#1365](https://github.com/KirkDiggler/rpg-project/issues/1365) of story [rpg-project#989](https://github.com/KirkDiggler/rpg-project/issues/989). Base: `rpg-toolkit` `main` at `cb7584be`.

## Shipped

- `noteRevision` (recognition.go): a 64-bit FNV-1a over the named-topic notes a holder holds about a subject; `offerOf` fills it for a line said to a creature that touches no conversation, and `lineDoor` refuses an older nonzero one with `ErrStaleOption` — [rpg-project#1365](https://github.com/KirkDiggler/rpg-project/issues/1365).
- Production files: `recognition.go`, `interaction_hold.go`, `option.go` (threads asker and creature to `offerOf`; `SpeakInput.Revision` doc), `errors.go` (`ErrStaleOption` doc only) — [rpg-project#1365](https://github.com/KirkDiggler/rpg-project/issues/1365).
- Tests: `note_revision_internal_test.go`, Tests 1 to 11 — [rpg-project#1365](https://github.com/KirkDiggler/rpg-project/issues/1365).

## Decided

- A note is told from a sighting by its topic: the default topic is empty, a note's is named — [issue Design 1](https://github.com/KirkDiggler/rpg-project/issues/1365).
- A reply with no revision is judged as things are now — [issue Design 4](https://github.com/KirkDiggler/rpg-project/issues/1365).

## Found

- F1 to F6 hold; one existing test asserted a zero revision for such a line (`interaction_hold_test.go` greet) and was edited — [first comment](https://github.com/KirkDiggler/rpg-project/issues/1365#issuecomment-7269383218).
- Proof (a) as worded (the default topic's topic and value) adds only constant bytes, so it cannot fail Test 8; it was made to bite by also mixing the sighting's payload, and then Test 8 failed — [rpg-project#1365](https://github.com/KirkDiggler/rpg-project/issues/1365).
- Proof (d), refusing a reply with no revision, failed 87 test lines across the module — [rpg-project#1365](https://github.com/KirkDiggler/rpg-project/issues/1365).

## Mistaken

- none observed — [rpg-project#1365](https://github.com/KirkDiggler/rpg-project/issues/1365).
