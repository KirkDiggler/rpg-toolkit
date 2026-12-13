# Run — 2026-12-14 — Status wiring: one kept giving

Slice [rpg-project#1778](https://github.com/KirkDiggler/rpg-project/issues/1778) of [rpg-project#1670](https://github.com/KirkDiggler/rpg-project/issues/1670). Base: `rpg-toolkit` `main` at [`6c92d8c82`](https://github.com/KirkDiggler/rpg-toolkit/commit/6c92d8c820e732f3b5a5f9cd60a593f8bb135b98).

## Shipped

- Pinned rules `v0.312.0` and resolution `v0.110.0` with only their requirements and checksums changed; the whole session module passed on the pins alone — [pins commit](https://github.com/KirkDiggler/rpg-toolkit/commit/1626fd89f5fee51bf9e35a9035a5063ab191da4e).
- Local checkpoint, not published: one landing for each line and state giving, one keeper count, grouped when-given pieces and sheetless-giver refusals. Ordinary status, used-item identity and audience rules remain as before. Kept restart telling is blocked on the provider's address — [slice #1778](https://github.com/KirkDiggler/rpg-project/issues/1778).

## Decided

- Ask a status kept by its giver once per giving under an ID of session, status and giver. Options: one ID per status in a session whoever gives it, refusing a second giver; keep the member-ended ID and join the answers. The giver keeps one giving and `again` is judged for it; two givers are two givings in the rules — [slice #1778](https://github.com/KirkDiggler/rpg-project/issues/1778).
- Arm a kept giving's count on the giver. Options: arm every receiver or teach the lapse to find the giver. The ending listening for a lapse sits on the giver's record — [slice #1778](https://github.com/KirkDiggler/rpg-project/issues/1778).

## Found

- Resolution does not return the retained receiver's condition address when a kept giving restarts. The session neither inspects linked conditions nor constructs recipient keys; kept restart telling must wait for the per-receiver address from the provider — [resolution v0.110.0 restart answer](https://github.com/KirkDiggler/rpg-toolkit/blob/rulebooks/dnd5e/resolution/v0.110.0/rulebooks/dnd5e/resolution/give_status_group.go#L90-L104).
- Two creatures give Alice the same held status under distinct applications. She holds two recipient records; each five-point maximum-HP increase applies, for +10 together. Damaging the first giver removes its record and five points only; damaging the other removes the second and returns her maximum to baseline. No stacking rule was added — [slice #1778](https://github.com/KirkDiggler/rpg-project/issues/1778).
- The pinned dungeonspec refuses the top-level `kept_by` word in YAML; the runtime tests for lines, states, prop and table use the site's status at the compiled JSON boundary, not a new session reader — [encounter v0.337.0 status words](https://github.com/KirkDiggler/rpg-toolkit/blob/rulebooks/dnd5e/encounter/v0.337.0/rulebooks/dnd5e/encounter/dungeonspec/statuses.go#L61-L110).
- If a creature enters the same state twice in one drain and gives the same kept status to different disjoint sets, the flat due stream is read as one giving to both sets: a row carries giver, state and grant, not an entry identity. Were they distinguishable, entry two would do nothing under `ignored`, or remake the giving for its set under `starts over`. The encounter is unchanged — [due row and emission](https://github.com/KirkDiggler/rpg-toolkit/blob/rulebooks/dnd5e/encounter/v0.337.0/rulebooks/dnd5e/encounter/status_grant.go#L133-L182).
- The telling-only commit exposes the old batch's stale cast: the saved giver record links Bob only, with Alice's benefit lacking live owner membership. Wait works; Attack refuses the orphan. It is not two simultaneous saved coordinators, or a recast that strips Alice while landing — [telling-only commit](https://github.com/KirkDiggler/rpg-toolkit/commit/fbb5466264150cc1b335c95daacea22e9748379a).
- The encounter's existing ending path can also tell a keeper's removal; it is not a status-applied row on the keeper. Attack's concentration-break telling can reach the party member out of sight. Giving, ending, and concentration audiences are unchanged — [slice #1778](https://github.com/KirkDiggler/rpg-project/issues/1778).

## Mistaken

- The initial pins-only expectation put the count and party behavior after a giving that failed before landing. The lead authorized committing the original reds, then the telling fix alone, then isolating the remaining failures on that commit — [telling-only commit](https://github.com/KirkDiggler/rpg-toolkit/commit/fbb5466264150cc1b335c95daacea22e9748379a).
