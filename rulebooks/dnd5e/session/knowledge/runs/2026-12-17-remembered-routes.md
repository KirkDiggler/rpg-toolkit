# Run — 2026-12-17 — Pass route demand through compelled turns

Slice [#1832](https://github.com/KirkDiggler/rpg-project/issues/1832) of [#879](https://github.com/KirkDiggler/rpg-project/issues/879). Base: toolkit main [4040b126](https://github.com/KirkDiggler/rpg-toolkit/commit/4040b126).

## Shipped

- `compelledDriver` reports whether it delegates to the canonical behavior driver. Imposed turns use Self — [#3087](https://github.com/KirkDiggler/rpg-toolkit/pull/3087).

## Decided

- Check the actual delegate at use rather than table presence because a host can inspect remembered paths even alongside authored behavior — [#3087](https://github.com/KirkDiggler/rpg-toolkit/pull/3087).

## Found

- `TestCompelledDriverRouteDemand` distinguishes canonical and host delegates on the same scope and failed before the wrapper made the optional promise — [review](https://github.com/KirkDiggler/rpg-toolkit/pull/3087#pullrequestreview-6397284878).

## Mistaken

- The initial provider upgrade also required migrating five lock fixtures to full tool references. The released provider reproduced the failures; session adoption cleared them — [#3078](https://github.com/KirkDiggler/rpg-toolkit/pull/3078).
