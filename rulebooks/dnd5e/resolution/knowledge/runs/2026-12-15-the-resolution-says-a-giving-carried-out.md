# Run — 2026-12-15 — The resolution says a giving carried out

[rpg-project#1795](https://github.com/KirkDiggler/rpg-project/issues/1795), part of [rpg-project#1670](https://github.com/KirkDiggler/rpg-project/issues/1670). Base: `rpg-toolkit` `main` at `328f8729eb038ea589ebb06687e383fddbd94e28`.

## Shipped

- An ordinary restart, an unchanged-set kept restart, and a giving that holds nothing announce `ConditionGivenEvent` once per receiver after their acts. First and changed-set deliveries still speak through their attachments alone. Ignored and refused givings say nothing.

## Decided

- Resolution says a giving that applied no condition, once per receiver it was carried out for. The session saying it after landing would miss the bus and the ending would not ride the same answer. Publishing `ConditionAppliedEvent` again would make sheets and displays take a condition on twice. Resolution is the party that carries the giving out and the only one on the bus — [rpg-project#1795](https://github.com/KirkDiggler/rpg-project/issues/1795).

## Found

- `TestWhichCupsAreHeard` now hears both held `starts over` cups and both cups that hold nothing. A held `ignored` cup is still not heard on the repeat. A changed-set restart is already heard once per retained or new receiver through its attachments.
- The dnd5e pin moved from v0.314.0 to v0.316.0 with only its two checksum entries; the pin-alone suite was green.
- Session v0.285.1 already lands and tells `Output.Ended` from `GiveStatus`, so a repeated curing dose can ride that path without a session change; no test at that tag pins the old silence. No session pin or timer consumer is changed here.

## Mistaken

- The initial group listener fixture used only a scale as maintenance. A scale is not an ending; adding a rest ending made the fixture exercise delivery rather than compiler refusal.
