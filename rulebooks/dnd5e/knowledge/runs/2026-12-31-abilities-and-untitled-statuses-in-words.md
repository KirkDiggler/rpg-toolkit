# Run — 2026-12-31 — abilities and untitled statuses in words

Base: `main` at `33a31f60f`. Issue [rpg-project#2085](https://github.com/KirkDiggler/rpg-project/issues/2085), found by the review of rpg-toolkit#3253. The plan is in the [rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/2085#issuecomment-8253486807).

## Shipped

- **`SayDo` names abilities as a player reads them.**
  - Both the `Use` ability list and `AskSave`'s ability go through `abilities.Ability.Display`, the rulebook's one name for an ability. Examples: "may use Dexterity", "attacker saves with Wisdom".
  - A hole not yet filled (`$ability`) is said as "the ability it was given", as `SayDo`'s doc promises, never by the hole's name.
- **A status with no title is named in words made from its id** (`status.NameOf`: "giant_grip" is "Giant Grip"). `TitleOf`, `UseConflict`'s words and `RefusesGiving`'s words read it.
  - The held-twice error and the omit rule's comparison (`cmpTitle`) keep the id. They are engine words and a saved-shape rule, and no player reads them.
  - The other choice, refusing an untitled world status at decode, refuses world content, which makes it a product call. It is not taken.
- **One choice for an untitled status, everywhere** (review 6574148396):
  - `NameOf` capitalizes the first letter, not the first byte, so "élan_vital" reads "Élan Vital". Every letter and digit `core.Ref` accepts is swept, and each one gives valid UTF-8, capitalized as a title.
  - `TitleOf` reads, in order: the held copy's title, then the rulebook's own title, then `NameOf`. So a status that is not held but the rulebook titles reads "Bardic Inspiration", not "Inspired". All 58 rulebook ids are pinned.
  - A copy titled by its own id (an inert copy that saved no title) counts as untitled. "drunk" reads "Drunk" and the rulebook's "dodging" reads "Dodging". Nothing new is saved.
  - `Game.SayGiven` names an untitled shape with `NameOf`. `EndedWords` with an untitled `GivenBy` no longer refuses "has no title to name it by": it says "Giant Grip was given to its holder".

## Found

- **The sweep.** Every `SayDo` line over the rulebook's statuses, plus each status's `TitleOf`, before and after: 157 lines, 8 changed, all of them ability lines. No rulebook status lacks a title, so no title line moved.
- **Resolution at its bump.** Twelve assertion lines newly fail at main `3000a2eb8`; five of those arrived with rpg-toolkit#3253 ("may use dex", "wis"). Every one is a word now said as a player reads it. The first seven:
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
  - number names in `Base` ("armor class 10 + dex_mod + con_mod");
  - a sense's `What` ("sees through magical_darkness");
  - `End`'s `Why` reason id ("(concentration_broken)", "(as_ended)");
  - true_strike's "outside a fight outside a fight".

## Mistaken

- `NameOf` first capitalized `w[:1]`, one byte. That split a multi-byte first letter into invalid UTF-8 for an id `core.Ref` accepts ("élan_vital"), where main had shown the id intact. Review 6574148396 found it; the fix decodes the first rune, and a sweep over every letter and digit holds it.
- My first round left two places refusing or showing the id (`SayGiven`, `EndedWords`), and a not-held status ignoring its rulebook title. They now make the same choice as `TitleOf`.

- I first routed `cmpTitle` through the new words too. The mutant restoring it survived: nothing a player reads goes through it, and changing it would move the saved-title omit rule for an untitled rulebook status. I reverted it.
