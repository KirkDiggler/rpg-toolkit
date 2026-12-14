# Run — 2026-12-12 — Status and effects wiring: a rolled save names what asked for it

Slice [rpg-project#1750](https://github.com/KirkDiggler/rpg-project/issues/1750) of story [rpg-project#1670](https://github.com/KirkDiggler/rpg-project/issues/1670). Base: `rpg-toolkit` `main` at [`c392dcc80`](https://github.com/KirkDiggler/rpg-toolkit/commit/c392dcc80e3b8531f512230ce029933c7ba8a629).

## Shipped

- `FollowUpOutcome.Source` carries the identity on damage and turn-end saves; eight regression tests cover both results, concentration check/break parity, an earlier ending and an unreadable name — [work PR](https://github.com/KirkDiggler/rpg-toolkit/pulls?q=is%3Apr+head%3Afeat%2Fa-rolled-save-names-what-asked).
- The resolution README documents the name on the roll and the unreadable-name error — [work PR](https://github.com/KirkDiggler/rpg-toolkit/pulls?q=is%3Apr+head%3Afeat%2Fa-rolled-save-names-what-asked).

## Decided

- A rolled follow-up save names what asked for it, whether or not it ends the status; use `Source encounter.SpellIdentity` instead of inferring an identity from an ending or adding a second identity type, because a status can stay held and concentration already uses this shape — [rpg-project#1750](https://github.com/KirkDiggler/rpg-project/issues/1750).
- A status name that cannot be read is an error, never the machinery's name; use the same holder-entry reader as endings, and the heard names for an earlier ending, because neither a ref ID nor the linked-condition catalog names the authored status — [rpg-project#1750](https://github.com/KirkDiggler/rpg-project/issues/1750).

## Found

- Resolution's pinned encounter `v0.188.0` already carries `SpellIdentity{Ref, Name}`; no pin changes are needed — [pinned encounter type](https://github.com/KirkDiggler/rpg-toolkit/blob/rulebooks/dnd5e/encounter/v0.188.0/rulebooks/dnd5e/encounter/cast.go#L168-L171).
- The Held Fast fixture supplies `site:statuses:well-fed` as its origin, so the failed-save proof carries that ref and the distinct holder-entry name `Held Fast`; the roll calculation and cause remain unchanged — [work PR](https://github.com/KirkDiggler/rpg-toolkit/pulls?q=is%3Apr+head%3Afeat%2Fa-rolled-save-names-what-asked).

## Mistaken

- The first turn-end failure test assumed one stored entry; the fixture has two, so the test now compares the exact pre-save and post-save held records, and was confirmed red for the missing identity before implementation — [work PR](https://github.com/KirkDiggler/rpg-toolkit/pulls?q=is%3Apr+head%3Afeat%2Fa-rolled-save-names-what-asked).
