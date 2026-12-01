# Run — 2026-12-02 — retirement R2a the address, the arrest and custody are removed from the engine

Slice [rpg-project#1394](https://github.com/KirkDiggler/rpg-project/issues/1394) of story [rpg-project#989](https://github.com/KirkDiggler/rpg-project/issues/989). Base: `rpg-toolkit` `main` at [`18601232`](https://github.com/KirkDiggler/rpg-toolkit/commit/18601232).

One line per entry.

## Shipped

- `address.go`, `arrest.go`, `jail.go` and `wanted.go` are deleted, with the address, the arrest, the jail, the wanted and custody they held — [rpg-project#1394](https://github.com/KirkDiggler/rpg-project/issues/1394).
- A creature's own hail, a relocation and a line's heard words stand: `beatApproached`, `inFight` and `sees` moved into `ownhail.go`, `carries` into `recognition.go` — [rpg-project#1394](https://github.com/KirkDiggler/rpg-project/issues/1394).
- `arrested`, `wanted` and `jailed` are ordinary topics an author may give, with or without a value — [rpg-project#1394](https://github.com/KirkDiggler/rpg-project/issues/1394).

## Decided

- `InteractionInput.Approach`, `InteractionData.Approach`, `Address` and `Arrest`, `Consequence.Arrest` and `Jail` go whole, because every reader of them was the address or the arrest — [F5](https://github.com/KirkDiggler/rpg-project/issues/1394#issuecomment-7323109546).
- `hasNoted` is removed and its callers read `recognizes`, because without the arrested rule the two bodies are the same — [F2](https://github.com/KirkDiggler/rpg-project/issues/1394#issuecomment-7323109546).
- `holdTheHeldInPlace` and `HeldInPlace` (cast.go) go with custody; they existed only for it — [F2](https://github.com/KirkDiggler/rpg-project/issues/1394#issuecomment-7323109546).
- `ReservedScene.PartyAt` and the reservation's `partyAt` go with `arrestPartyCells`; the arrest was their only reader, and they sit in `interaction_hold.go`, which the issue does not list — [F2](https://github.com/KirkDiggler/rpg-project/issues/1394#issuecomment-7323109546).
- The castle's content hash is recomputed because the hash walks compiled fields by reflection; the castle's file is byte-identical — [the failing tests](https://github.com/KirkDiggler/rpg-project/issues/1394#issuecomment-7323317145).
- `escape_internal_test.go` keeps its fixture as `hall_internal_test.go` without the custody argument, because four kept tests are cut from it — [the failing tests](https://github.com/KirkDiggler/rpg-project/issues/1394#issuecomment-7323317145).
- The machine word for `approached` is left as it is — [the gap](https://github.com/KirkDiggler/rpg-project/issues/1394#issuecomment-7323445386).

## Found

- `StepInput.Reach` is read by nothing now, and `RelocateInput.Reach` only for a negative check; the session still sets both until R3 — [rpg-project#1394](https://github.com/KirkDiggler/rpg-project/issues/1394).
- `machinewords.go:458-460` still says a conversation's carrier is hailed under the conversation's hail rule, which no longer exists — [the gap](https://github.com/KirkDiggler/rpg-project/issues/1394#issuecomment-7323445386).
- The two `address_test.go` tests that speak a hail to the mover ran only through the conversation's approach, so they were old although they compiled — [the failing tests](https://github.com/KirkDiggler/rpg-project/issues/1394#issuecomment-7323317145).

## Mistaken

- Two tests found failing at run (`TestTheHailIsSpokenToTheMover`, `TestASilentHailIsSpokenToNobody`) were listed on the issue and not deleted in my first pass; the suite's first run caught it — [rpg-project#1394](https://github.com/KirkDiggler/rpg-project/issues/1394).
