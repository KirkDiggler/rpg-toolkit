# Run — 2026-12-30 — Barbarian two senses danger

PR [rpg-toolkit#3174](https://github.com/KirkDiggler/rpg-toolkit/pull/3174), slice S20b, [rpg-project#1989](https://github.com/KirkDiggler/rpg-project/issues/1989), of [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949). It rests on S20, the save's `seen` fact ([rpg-toolkit#3172](https://github.com/KirkDiggler/rpg-toolkit/pull/3172), module `rulebooks/dnd5e/resolution`, not merged when this was written).

## Shipped

- `danger_sense`: advantage on a Dexterity save when its holder sees the creature the save came from (`{ability: dex, seen: yes}` → Mode advantage) — `TestDangerSenseGivesAdvantageOnASeenDexteritySave`.
- The barbarian's level 2 row gives it beside the Reckless Attack feature. It survives save and load, and `StatusesAtLevel` names it at level 2 and not at 1 — `TestABarbarianTakesLevelTwoAndHoldsDangerSense`, `TestALevelTwoBarbariansDangerSenseSurvivesSaveAndLoad`, `TestStatusesAtLevelGivesALevelTwoBarbarianDangerSense`.
- `refs.Statuses.DangerSense()`.

## Decided

- With `seen` left out the status answers Depends. It is not a plain roll (law 9). The issue's "with seen absent it is normal" was changed by the lead's ruling before building — [comment](https://github.com/KirkDiggler/rpg-project/issues/1989#issuecomment-8235603979).
- Departures from 5e are named on the status: traps (a place is no creature, so its save says no), deafened (no status), incapacitated (no facet, rpg-toolkit#1963). Blinded needs no check of its own.
- `TestGetGrantsGainedAtLevel_BarbarianTwoIsRecklessAttackAlone` pinned the old row and is renamed to name both grants.

## Found

- The sweep before building found that an authored place's Dexterity save would have refused a Danger Sense holder in ordinary play. The place named itself as the source, sight was unknown, so the status depended. It was fixed in S20 (a place says no) before this slice — [ruling](https://github.com/KirkDiggler/rpg-project/issues/1988#issuecomment-8235593926).
- A member-held status that asked a save named the saver, so Wrath of the Storm's Dexterity save on an attacking barbarian would have said `seen: no`. S20 fixed it in review (the save names the cleric who holds the storm), so it is no rough edge here — [review thread](https://github.com/KirkDiggler/rpg-toolkit/pull/3172#discussion_r5103555209).
- A real creature off the map leaves `seen` out, and a Danger Sense holder's Dexterity save from such a source is refused, as an attack is (a call with no visibility is a broken world before that). It is under Known rough edges in `docs/status.md` and pinned by the resolution follow-on's test.
- Independent review found that a death save's `save` event carried no facts, so a downed Danger Sense barbarian could not make a death save. S20 now has the death save say `seen: no`, which refuses Danger Sense; the proof is in S20 and the resolution follow-on — [review thread](https://github.com/KirkDiggler/rpg-toolkit/pull/3174#discussion_r5103607951).

## Mistaken

- The sweep before building had no death-save row, so it missed the death save's empty event. The Detail kept 5e's wider sentence ("effects you can see") and promised traps the status does not give; it now says "an effect from a creature you can see". The S20 mistakes are in its own run record.
