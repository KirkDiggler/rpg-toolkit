# Run: 2026-12-31: Classes to level 3: a Dash at speed 0 says 0, and the rider guards are pinned

This repairs merged work (rpg-toolkit#3278) on slice [rpg-project#2072](https://github.com/KirkDiggler/rpg-project/issues/2072) of story [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949), from review 6577285556. Module `rulebooks/dnd5e/resolution` only.

## Shipped

- **A Dash at speed 0 says "0 feet of movement".** Examples: an exhausted monk at level 5, or anyone at exhaustion 5.
  - Before, the gift told an empty granted effect while the ki and the bonus action were spent.
  - **PICK, Kirk's to change:** the player paid and reads what they got. The alternative is to tell no effect at all. Whether a Dash at speed 0 is offered at all is his separate open call.
- **The rider guards are pinned or gone:**
  - **A rider to a place, or to an id with no sheet, is asked nothing.** This is pinned: a place holds what it is given, as at the landing.
  - **A gift the door charged nothing for refuses as a bad step.** This is pinned, by running the step with no payment.
  - **`riderRefusal`'s branch for "a Holdable error that is not a refusal" is deleted.** Both of `status.Holdable`'s error returns wrap `status.ErrCannotHold`, so the branch could not run.

## Evidence

- Mutants killed:
  - the zero not said;
  - the payment guard dropped;
  - a place asked `Holdable`.

## Left

- **Who says "0 feet of movement":** resolution writes it, mirroring the rulebook's `GrantedWords` (which leaves a zero grant unsaid). If a second reader needs it, the words move to the rulebook.
