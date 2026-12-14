# Run — 2026-12-14 — Status wiring: one kept giving

Slice [rpg-project#1778](https://github.com/KirkDiggler/rpg-project/issues/1778) of [rpg-project#1670](https://github.com/KirkDiggler/rpg-project/issues/1670). Base: `rpg-toolkit` `main` at [`6c92d8c82`](https://github.com/KirkDiggler/rpg-toolkit/commit/6c92d8c820e732f3b5a5f9cd60a593f8bb135b98).

## Shipped

- Pinned rules `v0.312.0` and resolution `v0.110.0` with only their requirements and checksums changed; the whole session module passed on the pins alone — [pins commit](https://github.com/KirkDiggler/rpg-toolkit/commit/1626fd89f5fee51bf9e35a9035a5063ab191da4e).
- Adopted resolution `v0.111.0` and encounter `v0.338.0`; these pins alone leave the same four restart subtests red until the session reads the address — [second pins commit](https://github.com/KirkDiggler/rpg-toolkit/commit/89c46d92dad5837a3fc18077ed075ff8a9f11b2f).
- Land one line or state giving once, arm one keeper count, carry out pieces together and refuse a sheetless keeper. Fresh and restarted kept tellings both use the returned receiver address; ordinary telling, used-item identity and audience rules stay as before — [slice #1778](https://github.com/KirkDiggler/rpg-project/issues/1778).

## Decided

- Ask a status kept by its giver once per giving under an ID of session, status and giver. Options: one ID per status in a session whoever gives it, refusing a second giver; keep the member-ended ID and join the answers. The giver keeps one giving and `again` is judged for it; two givers are two givings in the rules — [slice #1778](https://github.com/KirkDiggler/rpg-project/issues/1778).
- Arm a kept giving's count on the giver. Options: arm every receiver or teach the lapse to find the giver. The ending listening for a lapse sits on the giver's record — [slice #1778](https://github.com/KirkDiggler/rpg-project/issues/1778).

- Land pending answers before asking against sheets they have changed. Options: retain the receiver-only overlap check, or try to predict every affected receiver and keeper. A kept giving can touch its giver and old receivers it does not name, so it is asked and landed alone; ordinary receiver-only answers for distinct members are still asked together — [review, point 1](https://github.com/KirkDiggler/rpg-toolkit/pull/3039#issuecomment-7682462331).
- Keeping a giving is not holding the status. `events.ConditionHoldingProvider.IsHeldByHolder()` at rules `v0.313.0` supplies the answer to one filter for sheet facts and machine moments; a condition without the interface is counted as held. Options: list every record with the status origin, or infer roles or parts in session. The origin is shared, and a mark can have no change parts; the rules know which record counts — [rules holding answer](https://github.com/KirkDiggler/rpg-toolkit/pull/3040).

## Found

- The earlier resolution omitted retained receiver records from delivery; its per-receiver `Address` now supplies the actual benefit even for a retained receiver or self-receipt. Missing addresses on a kept answer that would be told refuse before landing; no session code inspects linked conditions or constructs recipient keys — [resolution receiver address](https://github.com/KirkDiggler/rpg-toolkit/pull/3038).
- Two creatures give Alice the same held status under distinct applications. She holds two recipient records; each five-point maximum-HP increase applies, for +10 together. Damaging the first giver removes its record and five points only; damaging the other removes the second and returns her maximum to baseline. No stacking rule was added — [slice #1778](https://github.com/KirkDiggler/rpg-project/issues/1778).
- `TestKeptGivingFromATableRecordsTheGiverReason` now loads `kept_by` from the written contest YAML and reaches the runtime refusal. Line, state and prop fixtures were already compiled fixtures and still supply authored JSON directly — [dungeonspec support](https://github.com/KirkDiggler/rpg-toolkit/pull/3037).
- If a creature enters the same state twice in one drain and gives the same kept status to different disjoint sets, the flat due stream is read as one giving to both sets: a row carries giver, state and grant, not an entry identity. Were they distinguishable, entry two would do nothing under `ignored`, or remake the giving for its set under `starts over`. The encounter is unchanged — [due row and emission](https://github.com/KirkDiggler/rpg-toolkit/blob/rulebooks/dnd5e/encounter/v0.338.0/rulebooks/dnd5e/encounter/status_grant.go#L133-L182).
- The telling-only commit exposes the old batch's stale cast: the saved giver record links Bob only, with Alice's benefit lacking live owner membership. Wait works; Attack refuses the orphan. It is not two simultaneous saved coordinators, or a recast that strips Alice while landing — [telling-only commit](https://github.com/KirkDiggler/rpg-toolkit/commit/fbb5466264150cc1b335c95daacea22e9748379a).
- The encounter's existing ending path can also tell a keeper's removal; it is not a status-applied row on the keeper. Attack's concentration-break telling can reach the party member out of sight. Giving, ending, and concentration audiences are unchanged — [slice #1778](https://github.com/KirkDiggler/rpg-project/issues/1778).

- Unchanged: on a store with no fence, when an earlier giving in a batch landed and a later one is refused, the error is returned plain, not as the `SaveError` that names what was saved — [review](https://github.com/KirkDiggler/rpg-toolkit/pull/3039#issuecomment-7682462331).

## Mistaken

- The prior batch cut looked at requested receiver overlap, not sheets an answer could change. Two disjoint kept answers clobbered the giver’s first record; a kept remake followed by an ordinary give restored a dropped benefit. The played state exercises both, and both players can attack after the fix — [review, point 1](https://github.com/KirkDiggler/rpg-toolkit/pull/3039#issuecomment-7682462331).
- The held readers treated every record of site-status origin as a held status. A keeper-only cook therefore passed `status:held` and heard both false moments. The rules-only pin left all four assertions red; asking the new interface turned them green, and the cold-manager read still finds Alice's stored holding but not the cook's keeper record. Ordinary, mark, kept receiver and self-receiver controls stay green — [review, point 2](https://github.com/KirkDiggler/rpg-toolkit/pull/3039#issuecomment-7682462331).

- The initial pins-only expectation put the count and party behavior after a giving that failed before landing. The lead authorized committing the original reds, then the telling fix alone, then isolating the remaining failures on that commit — [telling-only commit](https://github.com/KirkDiggler/rpg-toolkit/commit/fbb5466264150cc1b335c95daacea22e9748379a).
