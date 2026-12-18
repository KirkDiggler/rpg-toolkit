# Run — 2026-12-18 — A rebuilt condition ends outside a fight as a status does

Slice [rpg-project#1879](https://github.com/KirkDiggler/rpg-project/issues/1879) of [rpg-project#1859](https://github.com/KirkDiggler/rpg-project/issues/1859). Base: `rpg-toolkit` `main` at [`94b753591`](https://github.com/KirkDiggler/rpg-toolkit/commit/94b753591), with `main` at [`32c9c369d`](https://github.com/KirkDiggler/rpg-toolkit/commit/32c9c369d) merged in.

## Shipped

- The session pins the rules at `v0.325.0` and the resolution at `v0.115.2`; its tests make Dodging through the rules' door and read a stored ref in either form — [rpg-project#1879](https://github.com/KirkDiggler/rpg-project/issues/1879).
- A rulebook condition that ends at its holder's next turn ends outside a fight at the next world rise, as a site's status does. `statusIDAtApplication` looks for it only when no record sits at the application's address, and asks three questions through `events`: is it its holder's own, does it belong to that application, and is its origin something other than a site status. No role is read and no `conditions` name is added. Its count's label is its condition ref — [rpg-project#1879](https://github.com/KirkDiggler/rpg-project/issues/1879).
- Before such a wait is armed or passed over, in a fight or out of one, `landNextTurnsAwaited` clears every count armed under its application — [rpg-project#1879](https://github.com/KirkDiggler/rpg-project/issues/1879).

## Found

- Taking Dodge outside a fight is itself a round of the world (the high-water rises by one), so Dodging ends at the round after the Dodge — [rpg-project#1879](https://github.com/KirkDiggler/rpg-project/issues/1879).
- A Dodge in free roam just before a fight left a count due at the first round's wrap. Without the clear, it ended a Dodging taken again on the holder's first turn, before the holder's next turn (D6) — [rpg-project#1879](https://github.com/KirkDiggler/rpg-project/issues/1879).
- A holder who takes Dodge outside a running fight and joins it before the active slot loses Dodging at the wrap, before their first turn, as a site's status does (D7, as built) — [rpg-project#1879](https://github.com/KirkDiggler/rpg-project/issues/1879).
- In a fight, a site status's wait now costs one read of its holder's stored conditions, to tell whether it is a rulebook condition's. It clears and arms nothing new, but the read can refuse the landing after the sheets are saved, and the only way it fails is a repository fault on re-reading a sheet the same landing has just saved — [rpg-project#1879](https://github.com/KirkDiggler/rpg-project/issues/1879).
- A member who takes Dodge again while still Dodging outside a fight is refused: "delivery must remove the exact existing address before replacement". No round is spent, and the first Dodging and its count stand (D9, as built) — [rpg-project#1879](https://github.com/KirkDiggler/rpg-project/issues/1879).

## Mistaken

- The first brief asked for the session to match a record kept by itself by its role; that went against the decision of 2026-12-14, and the session's guard list forbids the names. The rules added `events.ConditionApplicationProvider` ([rpg-project#1880](https://github.com/KirkDiggler/rpg-project/issues/1880)) instead — [rpg-project#1879](https://github.com/KirkDiggler/rpg-project/issues/1879).
