# Run — 2026-12-04 — items, coins and keys S-session a thing used from the pack is gone when spent

Slice [rpg-project#1537](https://github.com/KirkDiggler/rpg-project/issues/1537) of story [rpg-project#1448](https://github.com/KirkDiggler/rpg-project/issues/1448). Base: `rpg-toolkit` `main` at [`966a8f66`](https://github.com/KirkDiggler/rpg-toolkit/commit/966a8f66).

Stage one: built and pushed on `feat/a-thing-is-used-up`, no pull request yet; the links point at the slice issue until it opens.

## Shipped

- The session reads `resolution.Output.UsedUp` where it lands an output and shows each named member "You use up: <name>." alone, as a words beat beside "You receive:" — [rpg-project#1537](https://github.com/KirkDiggler/rpg-project/issues/1537).
- The site `testdata/a-thing-is-used-up-walk.yaml` and eight tests on it (offered from the pack, told to the user alone, off the sheet, in a fight, two draughts, a tonic that stays, a line that asks for it, kept between runs) — [rpg-project#1537](https://github.com/KirkDiggler/rpg-project/issues/1537).
- Pins: dnd5e v0.271.0, encounter v0.308.0, resolution v0.96.0 — [Amendment 1](https://github.com/KirkDiggler/rpg-project/issues/1537#issuecomment-7398743350).

## Decided

- The telling is in `land`, the one landing every resolution door shares, after the record step, so the activation's own beat reads first — [Amendment 1](https://github.com/KirkDiggler/rpg-project/issues/1537#issuecomment-7398743350).
- The shown beat's cause is the used thing's id on the sheet as a site item; the authored id is not in the entry — [Amendment 1](https://github.com/KirkDiggler/rpg-project/issues/1537#issuecomment-7398743350).
- A member is hurt in a test through a decided critical blow from another member (free roam) or the sparrer (fight), because a launch starts a member at full health — [rpg-project#1537](https://github.com/KirkDiggler/rpg-project/issues/1537).

## Found

- The session never held the paying character, so `UsedUpItems` could not be asked there; resolution now passes the saying on — [gap](https://github.com/KirkDiggler/rpg-project/issues/1537#issuecomment-7398500262).
- No session check required a worn item; the rulebook's offer already carries a no-slot giver, so no production change was needed for the offer — [rpg-project#1537](https://github.com/KirkDiggler/rpg-project/issues/1537).
- Attacking in free roam does not form a fight, so a member can be hurt by another and lines and rests still work — [rpg-project#1537](https://github.com/KirkDiggler/rpg-project/issues/1537).

## Mistaken

- The first tests wrote hit points on the saved sheet before the launch; a launch restores full health, so the heal could not be seen, and the fixture became a decided blow — [rpg-project#1537](https://github.com/KirkDiggler/rpg-project/issues/1537).
