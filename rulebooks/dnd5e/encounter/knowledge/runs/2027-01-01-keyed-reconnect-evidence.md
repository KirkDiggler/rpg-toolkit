# Run — 2027-01-01 — Keyed reconnect evidence

Slice [rpg-api#1438](https://github.com/KirkDiggler/rpg-api/issues/1438) of [rpg-project#1924](https://github.com/KirkDiggler/rpg-project/issues/1924). Base: encounter `v0.350.0` at [`3879ef99`](https://github.com/KirkDiggler/rpg-toolkit/commit/3879ef990c20848d99f15aed0e0816f0dfed2075).

## Shipped

- Draft [#3315](https://github.com/KirkDiggler/rpg-toolkit/pull/3315): retained complete recipient atlas results at keyed floor cuts and explicit sight coverage and operation closure in the existing Record; no release or service enablement — [rpg-api#1438](https://github.com/KirkDiggler/rpg-api/issues/1438).

## Decided

- Take the same-cut owner result rather than a live reread or cursor-side state cache; use normal shared entry-count retention, without changing configured limits — [rpg-api#1438 evidence gap](https://github.com/KirkDiggler/rpg-api/issues/1438#issuecomment-8273765484).
- Retain a standalone voluntary approach's real executed ends and changed personal result instead of treating the legacy landing as a whole alpha3 movement delivery — [rpg-api#1438](https://github.com/KirkDiggler/rpg-api/issues/1438).

- Scope the cut to an `EndWalk` step in a `move:` act. Session only opts in at the start of a one-cell path; multi-cell paths are unsupported. Any intervening refresh beat withholds every cut, including the mover’s, rather than dropping an observer transition.
- Encounter owns decoding of all retained shapes; decoding never replaces source or audience checks. Review coverage pins paused closure, first creature sight, positive sweep/target and remembered origin.

## Found

- The keyed fixture adds five private entries: two atlas results (11,868 and 11,872 encoded payload bytes), two sight coverage records (137 and 135 bytes) and one closure (75 bytes), totalling 24,087 JSON payload bytes before Record envelope or storage overhead. The existing scope of the sight pass is unchanged. Session Launch uses `encounter.RetentionUnbounded`; finite retained windows can expire earlier in multi-entry keyed actions — [rpg-api#1438](https://github.com/KirkDiggler/rpg-api/issues/1438).
- The real pre-opening approach with the local session selector adds two private payloads (1,042 bytes for Alice's position and sweep; 323 bytes for Bob's witnessed approach and captured sight) before Record overhead; landing-only can still appear in legacy Story but cannot establish an alpha3 anchor — [rpg-api#1438](https://github.com/KirkDiggler/rpg-api/issues/1438).

## Mistaken

- Direct `Atlas` marshaling encoded the sealed orientation as `{}`; the focused save/load check failed. The private retained layout now encodes its named orientation alongside the complete atlas fields — [rpg-api#1438](https://github.com/KirkDiggler/rpg-api/issues/1438).
