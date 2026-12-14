# Run — 2026-12-14 — Status wiring: cannot notice

Slice [rpg-project#1771](https://github.com/KirkDiggler/rpg-project/issues/1771) of [rpg-project#1670](https://github.com/KirkDiggler/rpg-project/issues/1670). Base: `rpg-toolkit` `main` at [`48c6160`](https://github.com/KirkDiggler/rpg-toolkit/commit/48c6160e6c024012518f65b16243b15c0a471c71).

## Shipped

- Pinned rules `v0.311.0` and encounter `v0.337.0` alone; the whole session module passed before source changes — [pins commit](https://github.com/KirkDiggler/rpg-toolkit/commit/a4df7a54096f138311281a751f76554096019d63).
- Carried notice sources and the live passive answer. Played the guard and player cases through `Launch`, `Speak`, `Move`, `Unlock`, `SetSneaking`, `Wait`, `View`, `Acts`, and `EndTurn`; shared view still borrows story, never map cells — [slice #1771](https://github.com/KirkDiggler/rpg-project/issues/1771).

## Decided

- Copy cannot-notice sources to the encounter and read a conditioned creature's passive Perception from the sheet already loaded. Do not zero the fact in session or load every creature: the sheet owns the rule, and an unconditioned creature answers the stored stat-block number — [slice #1771](https://github.com/KirkDiggler/rpg-project/issues/1771).

## Found

- A table game's NPC passive check currently reads the stored stat block; matching the live answer would require reconstituting a conditioned monster with `monstertraits.LoadMonster`, which that path does not do. The table check and displayed template stay as written — [table checker at base](https://github.com/KirkDiggler/rpg-toolkit/blob/48c6160e6c024012518f65b16243b15c0a471c71/rulebooks/dnd5e/session/table_checker.go#L183-L196).
- The awake hostile guard and walker see each other and form a fight; with the hold, only the walker sees, gets the drop, and no fight forms or guard initiative turn runs. `contactBetween` assigns mutual sight to `contactMutual` and player-only sight to `contactDrop`; the drop is not acted on — [encounter v0.337.0 trigger](https://github.com/KirkDiggler/rpg-toolkit/blob/rulebooks/dnd5e/encounter/v0.337.0/rulebooks/dnd5e/encounter/trigger.go#L290-L342).
- The authored line was refused at launch before the pins. Pins alone let it play and already give the held player only their own cell, stop the guard's hail and Sneak judgment, and zero the player's passive; they neither suppress the guard's crash nor close the speech audience without session's facts — [slice #1771](https://github.com/KirkDiggler/rpg-project/issues/1771).
- A line addressed to the held guard still refuses with `ErrUnwitnessed`: `speak: target "guard" cannot see the actor: target did not witness the actor`. The server uses `FailedPrecondition` with that same message — [Speak door at base](https://github.com/KirkDiggler/rpg-toolkit/blob/48c6160e6c024012518f65b16243b15c0a471c71/rulebooks/dnd5e/session/social.go#L268-L271).
- NPCs do not receive the `heard` story row even when awake; the encounter keeps their sound as a fact for their machine. The forced-door run checks both the fact and the machine, and asserts that the guard never receives a player-only narration row — [encounter v0.337.0 hearing](https://github.com/KirkDiggler/rpg-toolkit/blob/rulebooks/dnd5e/encounter/v0.337.0/rulebooks/dnd5e/encounter/noise.go#L399-L421).

## Mistaken

- An early crash control used a passive of 9 across a one-hop door (DC 10). The played control uses a bandit's 10, proves the held sound and the consequent move while awake, and proves neither occurs during the hold — [encounter v0.337.0 hearing](https://github.com/KirkDiggler/rpg-toolkit/blob/rulebooks/dnd5e/encounter/v0.337.0/rulebooks/dnd5e/encounter/noise.go#L337-L347).
