# Run — 2026-12-13 — Status wiring: again is judged for the giving

Slice [rpg-project#1776](https://github.com/KirkDiggler/rpg-project/issues/1776) of story [rpg-project#1670](https://github.com/KirkDiggler/rpg-project/issues/1670). Base: `rpg-toolkit` `main` at [`11b2872e0`](https://github.com/KirkDiggler/rpg-toolkit/commit/11b2872e07949d61a809235b4fece8aeaa3c6e57).

## Shipped

- Kept group giving judges a same-ID repeat at the keeper’s coordinator and reports every receiver in request order; changed-set restart remakes one application under the same ID using existing rules preflight and delivery — [rpg-project#1776](https://github.com/KirkDiggler/rpg-project/issues/1776).
- Added proof of the recipient-role filter, one recast for a genuinely new group, refusal before recast, both input forms set, a blank receiver, holds-nothing refusal, and the coordinator/benefit addresses in fresh effects — [rpg-project#1776](https://github.com/KirkDiggler/rpg-project/issues/1776).

## Decided

- For a status kept by its giver, `again` is judged for the giving · options: judge per member and join a newcomer to the live giving (requires the rules’ application to gain recipients), or refuse a mixed request (the interim from #1775) · because: the giver keeps one giving, the authored words already say what a second giving does, and its existing application lifecycle is enough — [rpg-project#1776](https://github.com/KirkDiggler/rpg-project/issues/1776).
- `ignored` returns a `Resolved` answer with no writes, and `NotGivenGivingStands` for each requested nonholder. `starts over` preserves the one-receiver precedent for an unchanged set: acts again, attached records untouched. For a changed set, preflight then remake the same application; a retained receiver gets `AlreadyHeld` and `StartedOver` with acts, a newcomer gets fresh delivery and acts, and an omitted benefit is reported ended once (`restarted`). Renewing this giving is not a concentration break; replacement by a different giving still is — [rpg-project#1776](https://github.com/KirkDiggler/rpg-project/issues/1776).
- How many receivers are named does not change the rule: `Member: x` and `Members: [x]` both answer for the standing giving · options: leave one receiver on the old road and require the caller to always pass two or more; refuse the one-receiver request against a standing giving · because: the caller asks for whoever is in sight, which may be one — [rpg-project#1776](https://github.com/KirkDiggler/rpg-project/issues/1776).

## Found

- For the unchanged set of one, `ignored` returns `AlreadyHeld` and an interaction with no dirty sheets; `starts over` returns `AlreadyHeld` and `StartedOver`, reruns acts, and makes no new attachment or concentration break. The session runs `armOrClear` after landing to re-arm authored rounds (`session/statuses.go:230–258,536–542`); the resolver does not arm timers — [rpg-project#1776](https://github.com/KirkDiggler/rpg-project/issues/1776).
- Session still uses the single-member answer; group adoption will need `Receivers`, per-receiver timers and actual recipient addresses. No session edit, live join, or dependency upgrade was needed here — [rpg-project#1776](https://github.com/KirkDiggler/rpg-project/issues/1776).

### max_hit_points finding

- A changed-set restart ends the old giving before remaking it. A retained receiver whose status raised `max_hit_points` is capped at the maximum without that raise (base maximum if there are no other raises) in between; unchanged-set restart does not remove the benefit and does not cap it this way. Left unchanged. In pinned dnd5e v0.307.0, `onConditionRemoved` filters out the benefit before capping current HP: [character/character.go:1719–1763](https://github.com/KirkDiggler/rpg-toolkit/blob/rulebooks/dnd5e/v0.307.0/rulebooks/dnd5e/character/character.go#L1719-L1763), [monster/monster.go:848–884](https://github.com/KirkDiggler/rpg-toolkit/blob/rulebooks/dnd5e/v0.307.0/rulebooks/dnd5e/monster/monster.go#L848-L884) — [review finding](https://github.com/KirkDiggler/rpg-toolkit/pull/3035#issuecomment-7681147658).

## Mistaken

- The first push judged `again` for the giving only when two or more receivers were named; the review found that the one-receiver path bypassed the standing giving and counted the keeper’s coordinator as receipt — [review](https://github.com/KirkDiggler/rpg-toolkit/pull/3035#issuecomment-7681147658).

- The mixed-refusal interim and the proposed join-on-ignored follow-up in the prior run record no longer describe the intended rule. The giving-level ruling supersedes both; there is no live join on an ignored giving — [rpg-project#1776](https://github.com/KirkDiggler/rpg-project/issues/1776).
