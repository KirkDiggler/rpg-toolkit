# Run — 2026-12-31 — abilities and untitled statuses in words

Base: `main` at `33a31f60f`. Issue [rpg-project#2085](https://github.com/KirkDiggler/rpg-project/issues/2085), found by the review of rpg-toolkit#3253. The plan is in the [rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/2085#issuecomment-8253486807).

## Shipped

- **`SayDo` names abilities as a player reads them.**
  - Both the `Use` ability list and `AskSave`'s ability go through `abilities.Ability.Display`, the rulebook's one name for an ability. Examples: "may use Dexterity", "attacker saves with Wisdom".
  - A hole not yet filled (`$ability`) is said as "the ability it was given", as `SayDo`'s doc promises, never by the hole's name.
- **A status with no title is named in words made from its id** (`status.NameOf`: "giant_grip" is "Giant Grip"). `TitleOf`, `UseConflict`'s words and `RefusesGiving`'s words read it.
  - The held-twice error and the omit rule's comparison (`cmpTitle`) keep the id. They are engine words and a saved-shape rule, and no player reads them.
  - The other choice, refusing an untitled world status at decode, refuses world content, which makes it a product call. It is not taken.

## Found

- **The sweep.** Every `SayDo` line over the rulebook's statuses, plus each status's `TitleOf`, before and after: 157 lines, 8 changed, all of them ability lines. No rulebook status lacks a title, so no title line moved.
- **Resolution at its bump.** Seven tests newly fail against this rulebook, and every one is a word now said as a player reads it:
  - "helped" is now "Helped" (copy title);
  - "paralyzed" and "stunned" are now titled (save courier);
  - "never_authored" is now "Never Authored";
  - "saves with wis" is now "saves with Wisdom";
  - three wield-row tests key a map by an untitled world status's name, now "Honed Edge" and "Searing".
  - The other ten resolution failures are already failing against rulebook main.
- **Encounter and session are green** against this rulebook.
- **Still said as ids or holes** (named on the issue, not taken here):
  - `$type`, `$die`, `$link`, `$word`/`$giver`;
  - a status id in `Apply`/`End` ("gives raging to holder");
  - number names in `Base` ("armor class 10 + dex_mod + con_mod").

## Mistaken

- I first routed `cmpTitle` through the new words too. The mutant restoring it survived: nothing a player reads goes through it, and changing it would move the saved-title omit rule for an untitled rulebook status. I reverted it.
