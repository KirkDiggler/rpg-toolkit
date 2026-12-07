# Run — 2026-12-07 — A row tests what he noted about the one a moment names (encounter)

Slice S5b of the one-door plan, story [rpg-project#1583](https://github.com/KirkDiggler/rpg-project/issues/1583), slice issue [rpg-project#1591](https://github.com/KirkDiggler/rpg-project/issues/1591). Base: `rpg-toolkit` `main` at `09f1b0c6`.

## Shipped

- The module pins mind/behavior v0.34.0 (`When.Noted`, `Facts.NotedAbout`); the castle content hash moves from the pin alone, `aca6cca1…` to `a4878fa5…` — [rpg-project#1591](https://github.com/KirkDiggler/rpg-project/issues/1591).
- `Encounter.notedAbout` fills `Facts.NotedAbout` for the one a moment names, for every moment that picks with someone named (`Land`'s `About`, and the world's `seen`, `barred` and `approached`), from the same holdings `recognizes` reads for a guard's `noted:`.
- The dialect writes `when: [{ noted: <topic> }]` (`/…/` is a pattern) and the read-back words it: "has noted `x` about the one the moment is about", folded "noted `x` about them".
- The site check refuses a `noted` row in a list that a moment naming nobody picks, in the guard side's voice, and the world's own `time` list counts as picked by `time` and `turn`.
- `TestEveryWhenWordTheFullWordingSaysIsSaidInTheFoldToo` walks the fields of `behavior.When` and fails by name for one with no full or folded wording (closes [rpg-toolkit#2840](https://github.com/KirkDiggler/rpg-toolkit/issues/2840)).

## Decided

- Nobody named reads as nothing noted, as the guard reads false with nobody named; so a `time` row can never hold a `noted`, and the site check says so rather than letting it sit unreachable.
- A list nothing picks is not judged: only a list some moment picks can be refused by that moment.

## Found

- The two hand-written sentences that list a `when`'s words (`dungeonspec/spec.go`: "a `when` is one of …" and "is not a deed this build knows (and …)") both gain `noted`; the three tests that pin the second by substring follow (`hit_points_test.go`, `status_word_test.go`, `number_word_test.go`). mind/behavior's own list (`table.go`) already says `noted`. They are written by hand in three places and could be derived from one list of the dialect's condition words; noted, not done.

## Mistaken

- None this run.
