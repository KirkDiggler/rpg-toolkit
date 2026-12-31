# Run — 2026-12-31 — the offer shows what she cannot take

This run builds Kirk's ruling on the picture for [rpg-project#2077](https://github.com/KirkDiggler/rpg-project/issues/2077). The ruling is [comment 8263761036](https://github.com/KirkDiggler/rpg-project/issues/2077#issuecomment-8263761036). The picture it ruled on is [comment 8261672610](https://github.com/KirkDiggler/rpg-project/issues/2077#issuecomment-8261672610). The run starts from `main` at [`aa64acd3e`](https://github.com/KirkDiggler/rpg-toolkit/commit/aa64acd3e), after rpg-toolkit#3272 merged. It touches the `rulebooks/dnd5e` module only.

## Shipped

- **An equipment option that needs a proficiency is shown as unavailable, with the reason.** It is not hidden.
  - The cleric's warhammer and chain mail are data: `EquipmentOption.IfProficient`.
  - The offer marks an option she cannot take with `Unavailable`, the reason in her words: "needs Martial Weapons proficiency", "needs Heavy Armor proficiency".
  - The judge refuses a pick of that option in the same words: "Warhammer needs Martial Weapons proficiency".
  - The reason sits on the option. The question's label is unchanged.
  - `Unavailable` is the reason itself, with no boolean beside it. This is the shape of `combat/actions.SequenceStep.Disadvantage`.
- **Whether she is proficient is asked of what the draft holds at that step.** It does not matter what gave the proficiency: race training, class, subclass or background.
  - The check is one question, `choices.ProficiencyNeeded`, asked of the draft's compiled weapon and armour proficiencies. It names no class or race.
  - A Dwarf Trickery cleric may take the warhammer, through Dwarven Combat Training. A Human Trickery cleric sees it unavailable.
  - Armour gains `armor.Armor.CoveredBy`, beside `weapons.Weapon.CoveredBy`.
  - There is no Mountain Dwarf armour case. The only `if_proficient` armour is chain mail, which is heavy armour, and Mountain Dwarf training gives light and medium.
- **The Life domain's own chain-mail option and `validateLifeEquipment` are deleted.** Life holds heavy armour, so the class's own chain-mail option is available to a Life cleric. One option, one rule.
- **A repeated tool pick keeps the item, and the proficiency is not doubled.**
  - A background's artisan's tools or instrument stays offered when the draft already holds that tool.
  - The question says so: "Choose your artisan's tools (you already have the Smith's Tools proficiency)".
  - The judge does not refuse that pick, and the sheet holds the proficiency once.
  - A question whose every tool is already held is still asked, for the item.
  - This reverses the trim from rpg-toolkit#3272.
- **Two questions of one kind at one step each note the other's recorded pick.** Examples: "Choose 3 cantrips (Guidance is your Nature Domain cantrip pick)" and "Choose 1 druid cantrip (Nature Domain; Guidance is your cleric cantrip pick)".
  - The note covers cantrips, skills, tools and languages.
  - The option stays listed, and a pick in both questions is still refused.
- **The sweep has no known gaps.**
  - The Life warhammer stranding (820 answers in the full run) is gone, because the warhammer is now unavailable and the answerer does not take it.
  - The Nature Resistance stranding (1,463 answers) is gone, because the answerer reads the sibling note.
  - The answers tried and drafts enumerated are unchanged: 75,696 on 25,232.
  - Two drafts are added to `sweepPinned`: a Human Trickery cleric and a Hill Dwarf Trickery cleric. The default run moves from 210 to 228 answers, which is two drafts answered three ways each.

## Found

- **`main` let Light, Trickery and Knowledge clerics take the warhammer and chain mail without the proficiencies.** Only Life's warhammer was checked, by `validateLifeEquipment`. The sheets diff against `main` shows 250 non-Dwarf drafts per domain, answered with the last option, that carried both items. It also shows 51 Dwarf drafts per domain that carried chain mail; those keep the warhammer by their training.
- **The sheets diff against `main`, over every class, level-1 subclass, race, background and three answer modes (16,524 drafts), is explained line by line:**
  - Nature, last option: 301 drafts that were refused for "Resistance is chosen more than once" now finalize.
  - Life, last option: 250 drafts that were refused for "starting warhammer requires weapon proficiency" now finalize with the mace.
  - Light, Trickery and Knowledge, last option: 250 non-Dwarf drafts per domain take the mace and leather in place of the warhammer and chain mail, and 51 Dwarf drafts per domain take leather in place of chain mail.
  - Life Dwarf drafts, last option: 51 hold the same chain mail through the class option in place of the deleted Life option.
  - Held-first, for Guild Artisan (6 per class) and Folk Hero (3 per class) Dwarves: they now take the held Smith's Tools item. They gain that item, lose the alchemist's supplies they took before, and hold the Smith's Tools proficiency once. The monk's own tool pick moves with it.

## Follows

- **The replacement proficiency for a repeated tool pick is not built.** Kirk's ruling is that "c can follow".
- **Integration list:**
  - The contract (protos) and web need an equipment option's `unavailable` reason, shown greyed with its note.
  - `if_proficient` is data.
  - Nothing in rpg-api or web is in this change.
