# Run — 2026-12-15 — A giving carried out is heard

Slice [rpg-project#1794](https://github.com/KirkDiggler/rpg-project/issues/1794) of [rpg-project#1670](https://github.com/KirkDiggler/rpg-project/issues/1670). Base: `rpg-toolkit` `main` at [`c1005d4fe9ff8e6acd2f2f4200943da19cb87153`](https://github.com/KirkDiggler/rpg-toolkit/commit/c1005d4fe9ff8e6acd2f2f4200943da19cb87153).

## Shipped

- The rules hear `ConditionGivenEvent` / `ConditionGivenTopic` for a giving that attaches nothing, through the same recipient guard used for `ConditionAppliedEvent`; only the tests publish the new event in this slice — [rpg-project#1794](https://github.com/KirkDiggler/rpg-project/issues/1794).
- Two stories show a holds-nothing Antidote curing Poisoned and a repeat cup of held Coffee halving the rounds again; the tests cover all five forms, mismatches, keeper ownership, and the transport twin of every giving transition — [rpg-project#1794](https://github.com/KirkDiggler/rpg-project/issues/1794).

## Decided

- A giving is heard when carried out, whether or not a condition is applied · options: leave it as it was, making an author end a named status before the next counts and preventing a status that holds nothing from being heard; hear ignored repeats, so `again: ignored` stops nothing for these words · because: the operator said every cup really given, and the author names the thing, not what it leaves on the sheet — [rpg-project#1794](https://github.com/KirkDiggler/rpg-project/issues/1794).
- One logical beat is bound to two private runtime paths with identical guards and selectors, each with its own subscription ID · options: add subscription grouping to `mechanics/effects` or bridge through the bus · because: the lead chose binding-time twins so ordinary rollback and detachment own both subscriptions without changing another module or faking an attachment — [rpg-project#1794](https://github.com/KirkDiggler/rpg-project/issues/1794).

## Found

- The compiler's holds-nothing output has no `DefinitionID`; the publisher needs the authored ID from the giving request, not the compiled library — [`status/compile.go` at base](https://github.com/KirkDiggler/rpg-toolkit/blob/c1005d4fe9ff8e6acd2f2f4200943da19cb87153/rulebooks/dnd5e/status/compile.go#L296-L307).
- Existing test controls match before and after: a read-only Go overlay captured 495 compiled library entries and 656 stored condition entries from the existing status test corpus, and `cmp` found the captures byte-identical — [rpg-project#1794](https://github.com/KirkDiggler/rpg-project/issues/1794).

## Mistaken

- The first Antidote fixture predicted the bench would suppress a duplicate ending; it instead skipped the coordinator's bookkeeping before deduplication, so the final fixture tells only the recipient's ending — [rpg-project#1794](https://github.com/KirkDiggler/rpg-project/issues/1794).
