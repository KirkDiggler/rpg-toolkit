# Run — 2026-12-08 — the encounter tells what was given to someone, with no actor

Slice [rpg-project#1600](https://github.com/KirkDiggler/rpg-project/issues/1600) of story [rpg-project#1448](https://github.com/KirkDiggler/rpg-project/issues/1448). Base: `rpg-toolkit` `main` at `a843b5a1`.

## Shipped

- `Encounter.TellGiven(*TellGivenInput{Given []ActivationResult})`, beside `TellEnded`: one `activation-result` beat per condition-applied entry, in or out of a fight, with no actor, no price and no "uses" beat. A party member's (`KindPlayer`) giving is told to them and whoever sees them; anyone else's is in the run's record and told to no member — [rpg-project#1600](https://github.com/KirkDiggler/rpg-project/issues/1600).

## Decided

- The beat's `actor` key is the member who holds it, as `TellEnded` writes it; no new beat kind, no new field — [Rests on, F5](https://github.com/KirkDiggler/rpg-project/issues/1600#issuecomment-7498355839).
- "In the encounter now" is the member set, seated or not placed on the map; only a party member must be placed, since only they are told by sight — [Rests on, F3](https://github.com/KirkDiggler/rpg-project/issues/1600#issuecomment-7498355839).
- A party member's audience is `audienceOf`, the function `TellEnded` uses, so it includes any creature that sees them.

## Found

- `TellEnded` on a creature the party does not play tells it to whoever sees the creature; it is unchanged here, and a creature's ending is a separate decision — [Rests on, F3](https://github.com/KirkDiggler/rpg-project/issues/1600#issuecomment-7498355839).

## Mistaken

- none observed
