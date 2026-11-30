# Run — 2026-11-30 — a reply is refused when they see you differently than when you looked (slice 8b)

Slice [rpg-project#1366](https://github.com/KirkDiggler/rpg-project/issues/1366) of story [rpg-project#989](https://github.com/KirkDiggler/rpg-project/issues/989). Base: `rpg-toolkit` `main` at [`4d9c5168`](https://github.com/KirkDiggler/rpg-toolkit/commit/4d9c5168).

## Shipped

- The encounter pin moves `v0.275.0` to `v0.276.0`; the session then refuses a stale reply to a line with no conversation with no code change beyond the words — [rpg-project#1366](https://github.com/KirkDiggler/rpg-project/issues/1366).
- `ErrStaleOption` reads "They see you differently than when you looked; look again." and its doc, `SpeakOptionRow.Revision` and `SpeakInput.Revision` say both cases — [rpg-project#1366](https://github.com/KirkDiggler/rpg-project/issues/1366).
- Two tests in `front_gate_stale_test.go`, each a top-level test of its own: the refusal and the second look — [rpg-project#1366](https://github.com/KirkDiggler/rpg-project/issues/1366).

## Decided

- Test 3 is left out: bob cannot be arrested alone while alice stands in the guards' sight (everyone seen is taken), so the encounter's own test holds it — [rpg-project#1366](https://github.com/KirkDiggler/rpg-project/issues/1366).
- Test 4 is left out: no Speak fixture in `inspire_test.go`, `guidance_check_offer_test.go` or `post_roll_test.go`; the session sends no revision with a paused line's answer when it touches no conversation — [rpg-project#1366](https://github.com/KirkDiggler/rpg-project/issues/1366).
- The two tests that asserted a zero revision on a Speak row now assert it nonzero and compare the rest of the row — [rpg-project#1366](https://github.com/KirkDiggler/rpg-project/issues/1366).
- The sentinel carries `//nolint:staticcheck`, as `ErrInCustody` and `ErrNoRoom` do for a player's sentence — [rpg-project#1366](https://github.com/KirkDiggler/rpg-project/issues/1366).

## Found

- At the old pin Test 1 fails on its first assertion, a nonzero revision on the row; with the new pin and the old words it fails only on the words — [rpg-project#1366](https://github.com/KirkDiggler/rpg-project/issues/1366).

## Mistaken

none observed
