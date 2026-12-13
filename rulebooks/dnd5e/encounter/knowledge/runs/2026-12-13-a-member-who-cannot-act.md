# Run — 2026-12-13 — Status work wiring step 3: a member who cannot act

Slice [rpg-project#1760](https://github.com/KirkDiggler/rpg-project/issues/1760) of story [rpg-project#1670](https://github.com/KirkDiggler/rpg-project/issues/1670). Base: `rpg-toolkit` `main` at [`771f39e3`](https://github.com/KirkDiggler/rpg-toolkit/commit/771f39e3d01247f454b9588b44a70414961cdfd7).

## Shipped

- `SheetFacts.CannotAct` carries ordered display names, rejects a blank, and refuses an encounter-priced action as `CannotActError`/`ErrCannotAct` at named `Unlock`, `Loot`, world-NPC `Interact`, and checked `replyDoor` — [slice](https://github.com/KirkDiggler/rpg-project/issues/1760).
- The small-room suite proves the refusals on both clocks and preserves the existing free verbs, offers, speech refusal, probe law and unoffered-line refusal — [slice](https://github.com/KirkDiggler/rpg-project/issues/1760).

## Decided

- Out of the paying door's reach, cannot act is refused at the verb's own door before anything is written, on either clock, and a wait is not refused · options: refusing in `spendWorldAction`; refusing a wait; a check in the session where a downed member is refused · because: the world's charge comes after the outcome has landed, nothing charges these verbs in a fight, a wait is a spent round nobody refuses (2026-11-22), and the encounter already refuses a held member's own move and a silenced member's line the same way — [slice](https://github.com/KirkDiggler/rpg-project/issues/1760).
- Ask the hold once the actor is known, after the probe law and before asking reach, witness, the lock's state or Loot's standing/turn; a checked reply must first be selected by the existing line door · options: after placement, which needs placement split from reach in Unlock and Loot; before the probe · because: no existing refusal moves and the probe law stays first — [slice](https://github.com/KirkDiggler/rpg-project/issues/1760).

## Found

The encounter methods below take or finish a member's voluntary verb without refusing `CannotAct`; their other validation still applies.

- `Wait` passes a round without moving — [`wait.go:51`](https://github.com/KirkDiggler/rpg-toolkit/blob/771f39e3d01247f454b9588b44a70414961cdfd7/rulebooks/dnd5e/encounter/wait.go#L51).
- `Speak` admits a plain line (with speech still required for a creature line) — [`option.go:736`](https://github.com/KirkDiggler/rpg-toolkit/blob/771f39e3d01247f454b9588b44a70414961cdfd7/rulebooks/dnd5e/encounter/option.go#L736).
- `Interact` admits a plain prop option — [`interact.go:140`](https://github.com/KirkDiggler/rpg-toolkit/blob/771f39e3d01247f454b9588b44a70414961cdfd7/rulebooks/dnd5e/encounter/interact.go#L140).
- `AdmitWalk` can give the approaching walker a seat in a fight — [`walkentry.go:46`](https://github.com/KirkDiggler/rpg-toolkit/blob/771f39e3d01247f454b9588b44a70414961cdfd7/rulebooks/dnd5e/encounter/walkentry.go#L46).
- `Step` still walks or dashes subject to the movement rules — [`step.go:92`](https://github.com/KirkDiggler/rpg-toolkit/blob/771f39e3d01247f454b9588b44a70414961cdfd7/rulebooks/dnd5e/encounter/step.go#L92).
- `OpenDoor` still pushes a door open — [`doorverbs.go:143`](https://github.com/KirkDiggler/rpg-toolkit/blob/771f39e3d01247f454b9588b44a70414961cdfd7/rulebooks/dnd5e/encounter/doorverbs.go#L143).
- `CloseDoor` still shuts a door — [`doorverbs.go:255`](https://github.com/KirkDiggler/rpg-toolkit/blob/771f39e3d01247f454b9588b44a70414961cdfd7/rulebooks/dnd5e/encounter/doorverbs.go#L255).
- `Hold` still takes a prop into the member's hands — [`hold.go:98`](https://github.com/KirkDiggler/rpg-toolkit/blob/771f39e3d01247f454b9588b44a70414961cdfd7/rulebooks/dnd5e/encounter/hold.go#L98).
- `SetSneaking` still chooses whether to sneak — [`sneak.go:145`](https://github.com/KirkDiggler/rpg-toolkit/blob/771f39e3d01247f454b9588b44a70414961cdfd7/rulebooks/dnd5e/encounter/sneak.go#L145).
- `EndTurn` can still give up the current turn — [`clocks.go:3624`](https://github.com/KirkDiggler/rpg-toolkit/blob/771f39e3d01247f454b9588b44a70414961cdfd7/rulebooks/dnd5e/encounter/clocks.go#L3624).
- `Exit` still takes the member out of the encounter — [`encounter.go:3190`](https://github.com/KirkDiggler/rpg-toolkit/blob/771f39e3d01247f454b9588b44a70414961cdfd7/rulebooks/dnd5e/encounter/encounter.go#L3190).
- `PassRounds` can pass time for a group standing still — [`relocate.go:355`](https://github.com/KirkDiggler/rpg-toolkit/blob/771f39e3d01247f454b9588b44a70414961cdfd7/rulebooks/dnd5e/encounter/relocate.go#L355).
- `RecordRest` still records the voluntary rest the host resolved, without a second hold check — [`rest.go:188`](https://github.com/KirkDiggler/rpg-toolkit/blob/771f39e3d01247f454b9588b44a70414961cdfd7/rulebooks/dnd5e/encounter/rest.go#L188).
- `RecordEquip` still records the voluntary equipment change the host made, without a second hold check — [`equip.go:130`](https://github.com/KirkDiggler/rpg-toolkit/blob/771f39e3d01247f454b9588b44a70414961cdfd7/rulebooks/dnd5e/encounter/equip.go#L130).
- Door-specific roll-window recording and liveness have their own paths, separate from `replyDoor`; the named `Unlock` landing checks the hold, but this slice does not add a lock-window precheck — [`rollscene.go:166–194,387–403`](https://github.com/KirkDiggler/rpg-toolkit/blob/771f39e3d01247f454b9588b44a70414961cdfd7/rulebooks/dnd5e/encounter/rollscene.go#L166-L194).

- Named `Unlock` now asks the whole roster, exposing the missing sheet for Keen in the existing door-fact fixture; the fixture supplies Keen's ordinary speed and keeps all audience assertions — [fixture at base](https://github.com/KirkDiggler/rpg-toolkit/blob/771f39e3d01247f454b9588b44a70414961cdfd7/rulebooks/dnd5e/encounter/doorfact_test.go#L125-L146).

## Mistaken

- The first test fixture fed absolute hex cells to member/prop inputs that wanted authored offsets, putting some positives out of reach; corrected before enforcement so the new cases failed for the missing hold and the controls passed — [slice](https://github.com/KirkDiggler/rpg-project/issues/1760).
