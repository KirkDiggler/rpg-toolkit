# Run — 2026-11-29 — what a member is shown S6d1 the shown act

Slice [rpg-project#1314](https://github.com/KirkDiggler/rpg-project/issues/1314) of story [rpg-project#989](https://github.com/KirkDiggler/rpg-project/issues/989). Base: `rpg-toolkit` `main` at [`93607311`](https://github.com/KirkDiggler/rpg-toolkit/commit/93607311).

## Shipped

- `ShowAct` and `ShowKind` (fade_out, words, fade_in), the `shown` beat in `familyOf` as `FamilyAct`, `showPiece` failing closed, and the never-shared rule in `sharedStory` — [rpg-project#1314](https://github.com/KirkDiggler/rpg-project/issues/1314).
- Pins moved: rules v0.254.0 to v0.256.0, encounter v0.267.0 to v0.269.0, resolution v0.88.0 to v0.89.0; tidy moved only those three go.mod lines and their six go.sum lines — [rpg-project#1314](https://github.com/KirkDiggler/rpg-project/issues/1314).
- Production files changed (4): `act_bodies.go`, `act_family.go`, `sharing.go`, `go.mod` (with `go.sum`); tests: `show_act_test.go` (new) — [rpg-project#1314](https://github.com/KirkDiggler/rpg-project/issues/1314).

## Decided

- The session's `ShowKind` is its own type, as `RelocateEnd` is, not the encounter's re-exported — [rpg-project#1314](https://github.com/KirkDiggler/rpg-project/issues/1314).
- The rule reads the beat with `peekBeat` on the friend's payload before the merge, since `headOf` runs after it; it skips a friend's `shown` whether or not the recipient holds that seq — [rpg-project#1314](https://github.com/KirkDiggler/rpg-project/issues/1314).
- Design 4: `party.storyFor` is the only caller of `sharedStory` and so asks the same rule; `acts_read.go` `storyOf(member)` reads the recipient's own story, and `sharing.go` `membershipsIn(storyOf(id))` reads only membership, so neither builds a story from friends' entries and neither needs it — [rpg-project#1314](https://github.com/KirkDiggler/rpg-project/issues/1314).
- Design 5: no type switch or table over act bodies outside `act_bodies.go`, `act_family.go` and `sharing.go`; `mergedRelocation` type-asserts `RelocateAct` only and `ShowAct` does not belong in it; no other module has one (grep over `rulebooks/dnd5e` printed nothing) — [rpg-project#1314](https://github.com/KirkDiggler/rpg-project/issues/1314).

## Found

- With the pins alone the suite fails in exactly one test, `TestEveryBeatHasAFamily` (`acts_test.go:372`: "Should be empty, but was [BeatShown (shown)]"); it passes unedited now — [rpg-project#1314](https://github.com/KirkDiggler/rpg-project/issues/1314).
- `no_beat_literal_test.go` forbids spelling a beat kind as a string literal in non-test source of this module; this slice writes the constant `encounter.BeatShown` only, and `ShowKind` values are constants of a named type, which it allows — [rpg-project#1314](https://github.com/KirkDiggler/rpg-project/issues/1314).
- A status that holds nothing passes the content check with these pins and is refused when given, until the next slice carries a status's pieces out; expected, not a gap — [rpg-project#1314](https://github.com/KirkDiggler/rpg-project/issues/1314).
- Proofs: (a) `shown` record-only fails the family, piece and sharing tests (alice has no ShowAct); (b) the never-shared rule removed fails the never-shared pair with bob holding alice's ShowAct and her seqs in his merged story; (c) words accepted on a fade fails the two fade cases of the malformed test — [rpg-project#1314](https://github.com/KirkDiggler/rpg-project/issues/1314).
- The no-words relocation test passes before any change, since `relocatePiece` never required words; it pins what the encounter now allows — [rpg-project#1314](https://github.com/KirkDiggler/rpg-project/issues/1314).

## Mistaken

- The first comment (Rests on) was posted after the code was written, though before any existing test was touched (none was) — [rpg-project#1314](https://github.com/KirkDiggler/rpg-project/issues/1314).
