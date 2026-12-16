# Run — 2026-12-16 — a next-turn ending ends outside a fight

Slice [rpg-project#1827](https://github.com/KirkDiggler/rpg-project/issues/1827) of [rpg-project#1670](https://github.com/KirkDiggler/rpg-project/issues/1670), for call 104. Base: `rpg-toolkit` `main` at [`af23b4791b9ef4b9c299e0b64848659b77d6a1af`](https://github.com/KirkDiggler/rpg-toolkit/commit/af23b4791b9ef4b9c299e0b64848659b77d6a1af).

## Shipped

- Pinned rules `v0.317.0` and resolution `v0.115.0`; encounter stayed `v0.340.0`. The one live landing consumes next-turn waits after the giving's own timer and the ordered count changes. It reads the holder's clock live and uses the same saved-sheet label, missing-record refusal, and named timer as any count arm — [rpg-project#1827](https://github.com/KirkDiggler/rpg-project/issues/1827).
- The authored practice yard proves a plain line followed by a Wait (R1), the sixth walking step (R2), the holder's turn rather than the round wrap (R3), the first world rise after Dissolve (R4), and the giver's one deadline for two receivers (R6). The reason stays `next_turn` and the tests check each player's own story; the encounter still chooses the audience — [rpg-project#1827](https://github.com/KirkDiggler/rpg-project/issues/1827).

## Decided

- Outside a fight a status waiting for its holder's next turn is given one round of world time; in a fight it is given none · options: arm always; arm never and leave the ending to a fight · because: a count armed in a fight ends the status at the top of the round before its holder's turn (R3), and never arming leaves it held past the next world round (R1) — [rpg-project#1827](https://github.com/KirkDiggler/rpg-project/issues/1827).

## Found

- A plain challenge can start a fight without raising world time. When the marked member gets the opening turn, the mark ends there and its leftover timer gives no duplicate ending (R5, as built) — [rpg-project#1827](https://github.com/KirkDiggler/rpg-project/issues/1827).
- A `starts over` giving kept by its giver with the same receivers clears the timer and does not announce a new wait; both receivers keep it across the next world rise (R7, as built) — [rpg-project#1827](https://github.com/KirkDiggler/rpg-project/issues/1827).
- No built-in rulebook condition binds the announcing next-turn part in these pins; built-in conditions with their own turn-start reactions do not announce this wait. A world-clock wait with no label gets the existing count-arm refusal, not an inferred name — [rpg-project#1827](https://github.com/KirkDiggler/rpg-project/issues/1827).
- The vocabulary label and the part's own sentence still say only “next turn” and belong to the rules follow-up. Turn-end saves still need a fight — [rpg-project#1803](https://github.com/KirkDiggler/rpg-project/issues/1803), [rpg-project#1827](https://github.com/KirkDiggler/rpg-project/issues/1827).

## Mistaken

- An opening attack can spend a world round, and a member's next Wait or a fight wrap can catch up without raising the high-water. The yard now starts the fight with a plain challenge and checks the actual rise in R3 and R4. Arming in combat then fails R3 at A's turn, not at H's — [rpg-project#1827](https://github.com/KirkDiggler/rpg-project/issues/1827).
