# Run — 2026-12-17 — Pass route demand through compelled turns

[Slice #1832](https://github.com/KirkDiggler/rpg-project/issues/1832)

## Shipped

`compelledDriver` tells encounter when its delegate is the canonical behavior driver. Imposed turns use Self. Host drivers still receive the previous remembered paths.

## Decided

Check the actual delegate at use, not the presence of an authored table. `TestCompelledDriverRouteDemand` changes the delegate on the same scope and checks both answers.

## Found

The test failed before the wrapper made the optional promise. Upgrading encounter also exposed five lock fixtures using bare tool IDs; the same failures reproduced on the released provider alone. Session adoption in #3078 cleared that dependency.

## Mistaken

The initial encounter pin could not be used in isolation from the full tool reference migration.
