# Run — 2026-12-13 — Status work: the offer of lines asks no sheet

Slice [rpg-project#1764](https://github.com/KirkDiggler/rpg-project/issues/1764) of story [rpg-project#1670](https://github.com/KirkDiggler/rpg-project/issues/1670). Base: `rpg-toolkit` `main` at [`200e69b8`](https://github.com/KirkDiggler/rpg-toolkit/commit/200e69b84ff74b1cf717f19595b541e1059ba3c4).

## Shipped

- `OptionsForHaving` still offers no lines for a down target, but never asks `Sheets`; an unreadable sheet or a speech hold on either member does not remove the encounter's authored offers — [slice](https://github.com/KirkDiggler/rpg-project/issues/1764).
- The unreadable-sheet regression and the two renamed offer tests pin that separation; the existing down, speech, `ChooseOption`, and `Reserve` controls still exercise the unchanged doors — [slice](https://github.com/KirkDiggler/rpg-project/issues/1764).

## Decided

- The offer of lines asks no sheet; a hold on speaking is refused at the door and explained by the host's offer · options: asking only the two members, which goes against “the roster is asked sorted and whole”; a narrower capability; swallowing a sheet error in the offer · because: the offer's own comment leaves the meaning of an absence to the offer side, and an offer that can fail on an unrelated sheet takes every offer with it — [slice](https://github.com/KirkDiggler/rpg-project/issues/1764).

## Found

- `Loot`, named `Unlock`, world-NPC `Interact`, and the shared door for creature lines and checked creature/prop options still ask whole-roster sheets; that includes `Speak`, `ChooseOption`, `Reserve`, the prop option arm of `Interact`, and checked window recording, continuation, and liveness, plus the lock's separate window path — [slice](https://github.com/KirkDiggler/rpg-project/issues/1764).
- The session's reported missing sheet for its placed captain still belongs to that fixture or host, not to an encounter offer or a change to the whole-roster contract — [session slice](https://github.com/KirkDiggler/rpg-project/issues/1763).

## Mistaken

- The speaking slice put a whole-roster sheet read inside the offer to hide lines for either speech hold; when a host cannot read a sheet the whole offer read then fails, not just the affected action, as `TestCompetingAttackOffersBlockAttackAsUnavailable` and `TestBadAttackCompilationBlocksAttackOnly` exposed on the session pins alone; the offer decision from #3024 is reversed here — [session finding](https://github.com/KirkDiggler/rpg-project/issues/1763).
