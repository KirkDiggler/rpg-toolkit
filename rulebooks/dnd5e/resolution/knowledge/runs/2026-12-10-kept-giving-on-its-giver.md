# Run — 2026-12-10 — Status and effects S-kept a status kept up by its giver is kept on its giver

Slice [rpg-project#1699](https://github.com/KirkDiggler/rpg-project/issues/1699) of story [rpg-project#1670](https://github.com/KirkDiggler/rpg-project/issues/1670). Base: `rpg-toolkit` `main` at [`cf375bdf`](https://github.com/KirkDiggler/rpg-toolkit/commit/cf375bdf).

## Shipped

- `GiveStatus` binds the giver (`SourceID`) as the definition's user and the receiver as its recipient, so a status kept by its giver has its own record on the giver; a kept status whose giver is not in the cast with a sheet is refused whole — [rpg-project#1699](https://github.com/KirkDiggler/rpg-project/issues/1699).

## Decided

- Who keeps it is read from the binding itself, not from the compiled library: a `CompiledDefinitions` has no accessor for its coordinator role, and `BindDefinition` already answers it (the user for `user`, the recipient for `recipient`); `GiveStatusInput` does not change — [rpg-project#1699](https://github.com/KirkDiggler/rpg-project/issues/1699).
- The refusal reads `status "<id>" is kept up by its giver "<giver>", who has no sheet to keep it on`, wrapping `ErrBadAction` like this file's other refusals, and sits in `bind` so it comes before admission — [rpg-project#1699](https://github.com/KirkDiggler/rpg-project/issues/1699).

## Found

- The pin from rulebooks/dnd5e v0.296.0 to v0.298.0 alone changes no answer in this module and moves nothing else — [rpg-project#1699](https://github.com/KirkDiggler/rpg-project/issues/1699).
- A giver hurt through the strike door ends the status for both sheets, but the strike outcome carries no ended list, so the sheets are the proof — [rpg-project#1699](https://github.com/KirkDiggler/rpg-project/issues/1699).

## Mistaken

- None observed.
