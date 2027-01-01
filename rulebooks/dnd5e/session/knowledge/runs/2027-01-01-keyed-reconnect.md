# Run — 2027-01-01 — Personal Story through a keyed opening

Slice [rpg-api#1438](https://github.com/KirkDiggler/rpg-api/issues/1438) of [rpg-project#1924](https://github.com/KirkDiggler/rpg-project/issues/1924). Session starts at the scoped draft [`e85f5883`](https://github.com/KirkDiggler/rpg-toolkit/commit/e85f5883ed8d85db93fd847ba354443bde63609e).

## Shipped

- Draft [#3313](https://github.com/KirkDiggler/rpg-toolkit/pull/3313): guarded typed checkpoints, standalone approach and keyed opening reads, from the real retained source and existing recipient Story. No release or API publication — [rpg-api#1438](https://github.com/KirkDiggler/rpg-api/issues/1438).

## Decided

- A checkpoint names a real supported complete head, not arbitrary Record progress; the early Hold and launch can remain unavailable for playback. Atlas comes from actual same-cut retained evidence; relayed layout is non-mutating and a target-only refetch notice is not an extra authored cue. Key use is intentionally not asserted by the personal cue — [rpg-api#1438](https://github.com/KirkDiggler/rpg-api/issues/1438).

- Adopt the provider-owned replay readers at encounter `5cd333fc47125e4cf70aef3e75467073a995261a`. A target-only marker can rely on a direct current open-door look without manufacturing attribution. The plain hall’s far-side Bob in own view passes; in shared view, Alice’s unsupported creature marker also reaches him and still gaps. The together-party scene supports checkpoint and resume.
- Accept only `cells_revealed` floor deliveries. A properly linked concealment receipt is valid evidence for a result this fold cannot represent (new secret, door and prop knowledge); a wrong floor link is invalid evidence. Both gap through Manager without leaking the reason or any partial opening.

## Found

- Normal pinned graph: `go test -race . -run '^(TestStandaloneWalkReplay|TestKeyed|TestPersonalReplayManager)' -count=1`, the exact Boundary suite test, and the multi-cell walk suite case passed. The Manager test runs real Hold, one-cell walk and Unlock; it exercises ownership, complete/private/cross-seat boundaries, Beginning, and injected failures in the stored Record. Real encounter pause, newly seen creature and concealed evidence are verified at their provider/fold seams.


- The exact gated fixture built with external encounter and session modfiles returns five keyed deliveries per seat, each last key matching the fresh guarded checkpoint. This proves the provider, not generated RPC acceptance; role/seat and public issuance remain server responsibilities — [rpg-api#1438 evidence checkpoint](https://github.com/KirkDiggler/rpg-api/issues/1438#issuecomment-8274225271).

## Mistaken

- The old trimmed-source fixture encoded a fixed retention count; the added Record-only rows kept a different suffix. The test now removes exactly the source and its prefix through the log segment API while retaining its actual dependent receipts — [rpg-api#1438](https://github.com/KirkDiggler/rpg-api/issues/1438).
