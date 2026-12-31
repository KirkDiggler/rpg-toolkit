# Run: 2026-12-31: Classes to level 3: a subclass says its level 1 features

Issue [rpg-project#2084](https://github.com/KirkDiggler/rpg-project/issues/2084) of story [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949). Before code, the [note on the issue](https://github.com/KirkDiggler/rpg-project/issues/2084#issuecomment-8259569617) lists, for each feature: what is already ruled, what it is in 2014, what it becomes, and whether it plays. Branched from `main` 8d013f3c8; `main` f3b8dd2d0 (#3273) taken in. Module `rulebooks/dnd5e` only.

## Shipped

- **War Domain: War Priest** is a mark in the row (`war_priest`), and its words say it does not play yet.
  - Its working shape is an offer answering its holder's Attack action, paying a pool use and the bonus action for one more strike.
  - A strike banked for an action to make does not exist yet. That is rpg-project#2060, the gap Flurry of Blows waits on.
  - No pool is given while nothing spends it.
- **Draconic Bloodline: Dragon Ancestor** is a mark in the row (`dragon_ancestor`), and its words say it does not play yet. Its pick is a dragon type, a kind of choice that does not exist.
- **Life Domain: Disciple of Life** is a mark in the row (`disciple_of_life`) that plays.
  - `Character.CastDefinition` used to read the subclass id. It now reads the mark by its id.
  - It is named in `marksReadByName`.
  - A status that changes a cast stays rpg-project#1951's.
- **Knowledge Domain: Blessings of Knowledge** already gave expertise (`shared.Expert`). Its choice's label now says the proficiency bonus is doubled.

## Evidence

- **Sheets on main vs head**, every offered class × subclass at levels 1 to 3 (a scratch dump of `ToData` and `SubclassGives`, diffed field by field; timestamps left out). The only differences:
  - the Life cleric: `disciple_of_life` on the sheet and in the offer, plays;
  - the War cleric: `war_priest`, does not play;
  - the Draconic sorcerer: `dragon_ancestor`, does not play;
  - the Knowledge cleric: the skill choice's words.
  
  The Knowledge cleric's two picks are held at rank 2. The Draconic sorcerer's level 3 is not reached by the dump's `firstAnswers`, the same on main.
- **`-sweep.full`:** 25,232 drafts swept of 25,232 enumerated, 0 stranded. #3272's `knownGaps` is not merged yet.
- **Mutants:** 7, all killed:
  - each row dropping its mark (three);
  - War Priest and Dragon Ancestor saying they play (two);
  - casting also reading the subclass id;
  - Knowledge losing its expertise.

## Left

- **The domains' level 2 Channel Divinity options:** they are options of one feature, and that shape is open on rpg-project#1949. The cleric's own Channel Divinity and Turn Undead have no class row either.
- **War Priest's pool and offer**, after rpg-project#2060.
- **Dragon Ancestor's dragon-type choice, and Draconic**, when that choice exists.
