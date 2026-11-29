# Run — 2026-11-29 — a status given to several S7h carried out together

Slice [rpg-project#1342](https://github.com/KirkDiggler/rpg-project/issues/1342) of story [rpg-project#989](https://github.com/KirkDiggler/rpg-project/issues/989). Base: `rpg-toolkit` `main` at [`1c2327cd`](https://github.com/KirkDiggler/rpg-toolkit/commit/1c2327cd).

## Shipped

- The pieces of one giving to several are carried out together, piece by piece: one fade out per member, one words per member, one `PassRounds` for all, one `FreeCellsIn` and one `Relocate` for all, then the fades in; the going-quietly test lost its skip — [rpg-project#1342](https://github.com/KirkDiggler/rpg-project/issues/1342).

## Decided

- `carryOut` and `relocateTo` are folded into `carryOutTogether` and `relocateAll`; a party of one is the same code with one member, so there is no second path — [rpg-project#1342 Design 3](https://github.com/KirkDiggler/rpg-project/issues/1342).
- A refused group call is retried one member at a time only when the party has more than one member; a party of one ends at once, as before — [rpg-project#1342 Design 4](https://github.com/KirkDiggler/rpg-project/issues/1342).
- Test 4 is built on a line (`to: party_in_sight`) with the sentry's fight forming around bob alone during the five rounds, so the group set down is refused and retried — [rpg-project#1342 Test 4](https://github.com/KirkDiggler/rpg-project/issues/1342).

## Found

- Two receivers in the state-given march both end in the same fight when both are seen by the sentry, so a state's status cannot hold one receiver out of the fight there; a line's status can, because a line has no ahead check for a fight — [rpg-project#1342 Test 4](https://github.com/KirkDiggler/rpg-project/issues/1342).
- Rounds passed per member instead of once do not change the ticks or the world's clock (a member behind the high-water pays without raising it), so no test can tell once from per member; the exact five ticks and the clock rising by five hold either way — [rpg-project#1342 proof b](https://github.com/KirkDiggler/rpg-project/issues/1342).
- Before the change bob was shown five rounds late: his story began with alice's five ticks and her set down, then his fade out, words and set down with no round between — [rpg-project#1339](https://github.com/KirkDiggler/rpg-project/issues/1339#issuecomment-7253140823).
- The newest `rulebooks/dnd5e/session` tag was `v0.230.2` at build time, not `v0.230.0` — [rpg-project#1342](https://github.com/KirkDiggler/rpg-project/issues/1342).

## Mistaken

none observed — [rpg-project#1342](https://github.com/KirkDiggler/rpg-project/issues/1342).
