# Run — 2026-12-02 — A second question keeps the first scene S2 continuing roll window

Slice [rpg-project#1407](https://github.com/KirkDiggler/rpg-project/issues/1407) of story [rpg-project#989](https://github.com/KirkDiggler/rpg-project/issues/989). Base: `rpg-toolkit` `main` at [`124cd075`](https://github.com/KirkDiggler/rpg-toolkit/commit/124cd075).

## Shipped

- `RollWindowInput.Continues`: a roll window record that carries an earlier open window's scene and line and reads no reach or sight again — [rpg-project#1407](https://github.com/KirkDiggler/rpg-project/issues/1407).

## Decided

- The field is `Continues`, the earlier window's Seq, and it requires `For`, so the new line can be matched exactly on actor, target or prop or door, option and revision — [rpg-project#1407 Rests-on](https://github.com/KirkDiggler/rpg-project/issues/1407#issuecomment-7330278210).
- Close order (a): the continuing window is recorded before the first is closed, and the close is unchanged, because a closed record is deleted at close — [rpg-project#1407 Rests-on](https://github.com/KirkDiggler/rpg-project/issues/1407#issuecomment-7330278210).
- The new record copies the earlier record's reach; `For.Range` is not compared — [rpg-project#1407 Rests-on](https://github.com/KirkDiggler/rpg-project/issues/1407#issuecomment-7330278210).
- No new saved field: a continuing record saves as the `RollWindowData` of any other — [rpg-project#1407 Rests-on](https://github.com/KirkDiggler/rpg-project/issues/1407#issuecomment-7330278210).

## Found

- A closed roll window's scene is not readable: `CloseRollWindow` deletes the record — [rollscene.go](https://github.com/KirkDiggler/rpg-toolkit/blob/124cd075/rulebooks/dnd5e/encounter/rollscene.go#L474).
- Of the new tests, the target-down refusal passes before the production change too, because a fresh read refuses it as well; it pins what stays — [rpg-project#1407](https://github.com/KirkDiggler/rpg-project/issues/1407).

## Mistaken

- The first draft of the no-reach test used a precondition that expected the wrong error for a record naming no earlier window; the run showed ErrOutOfRange and the precondition now says so — [rpg-project#1407](https://github.com/KirkDiggler/rpg-project/issues/1407).
