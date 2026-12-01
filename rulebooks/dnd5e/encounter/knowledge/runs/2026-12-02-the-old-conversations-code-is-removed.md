# Run — 2026-12-02 — retirement R2b the old conversation's code is removed from the engine

Slice [rpg-project#1395](https://github.com/KirkDiggler/rpg-project/issues/1395) of story [rpg-project#989](https://github.com/KirkDiggler/rpg-project/issues/989). Base: `rpg-toolkit` `main` at [`d15002cd`](https://github.com/KirkDiggler/rpg-toolkit/commit/d15002cd).

One line per entry.

## Shipped

- `interaction.go` is deleted, with the run-wide conversation: its state, its stepping (`TriggerInteraction`, `Advance`, `BeatInteraction`), its saved form and `FieldInput.Interactions` — [rpg-project#1395](https://github.com/KirkDiggler/rpg-project/issues/1395).
- The reservation of a line is deleted from `interaction_hold.go` (`Reserve`'s hold, release, abandon, sweep, the kept scene, `ErrReserved`, `ErrNoReservation`); the door every reply comes through, the offer of a line and the stale reply from what a creature has noted stay — [rpg-project#1395](https://github.com/KirkDiggler/rpg-project/issues/1395).
- A line's heard words read no conversation: the others who caught the words are the only carriers — [rpg-project#1395](https://github.com/KirkDiggler/rpg-project/issues/1395).
- The word for `approached` says only a creature's own hail — [rpg-project#1395](https://github.com/KirkDiggler/rpg-project/issues/1395).

## Decided

- `Reserve` stays as the door a checked line is asked through, with an empty output: the one thing it still refuses that `ChooseOption` does not is a line that rolls no check — [F8](https://github.com/KirkDiggler/rpg-project/issues/1395#issuecomment-7323815774).
- The recognised-topic and grant-target checks inside `validateOptionInteractions` and `validatePropInteractions` stay as `validateOptionTopics` and `validatePropTopics`, because they are not the conversation's — [the gap](https://github.com/KirkDiggler/rpg-project/issues/1395#issuecomment-7324320572).
- `recognitionLine.state` and `recognitionTestimony.State` stay, because a creature's own note names the state it was given in — [the gap](https://github.com/KirkDiggler/rpg-project/issues/1395#issuecomment-7324321129).
- The castle's content hash is recomputed because the hash walks compiled fields by reflection; the castle's file is byte-identical — [the failing tests](https://github.com/KirkDiggler/rpg-project/issues/1395#issuecomment-7324313901).
- The claim fixture of the recognition tests is a plain line whose row grants, so the tests of recognition keep their assertions without a conversation — [the failing tests](https://github.com/KirkDiggler/rpg-project/issues/1395#issuecomment-7324313901).
- `TestARoutineWakesOnATopicItComesToHold` gives its topic through `holdTopic`, the path a state's outcome takes, because a Speak's row notes at once and the test is about the round it waits for — [the failing tests](https://github.com/KirkDiggler/rpg-project/issues/1395#issuecomment-7324313901).

## Found

- `snapshotbytes_test.go` is mixed, not entirely old, and `interact_prop_internal_test.go` is untouched by the removal; the issue expected both entirely old — [the failing tests](https://github.com/KirkDiggler/rpg-project/issues/1395#issuecomment-7324313901).
- Twenty test files built only through fixtures in `address_test.go`, `recognition_internal_test.go` and `vouch_internal_test.go`; they pass with no edit once those fixtures are made again — [the failing tests](https://github.com/KirkDiggler/rpg-project/issues/1395#issuecomment-7324313901).
- The session names `BeatInteraction`, `BeatInteractionHeld`, `ErrReserved`, `Field.Interactions`, `OfferedOption.Pending`, `.PendingOn`, `.Interaction`, `AbandonReservation`, `ReleaseReservation` and `Reserve`'s output; R3 moves its pin — [F3](https://github.com/KirkDiggler/rpg-project/issues/1395#issuecomment-7323815774).

## Mistaken

none observed — [rpg-project#1395](https://github.com/KirkDiggler/rpg-project/issues/1395).
