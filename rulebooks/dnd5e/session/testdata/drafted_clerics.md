# Drafted cleric fixtures

`drafted_tempest_cleric.json`, `drafted_light_cleric.json` and
`drafted_light_cleric_wis_8.json` are the unedited `Character.ToData()` JSON of
a level 1 cleric made through the real draft at the rulebook this module pins
(`rulebooks/dnd5e v0.337.4`). Session cannot own or import a bus, including in
tests (`TestNoBusLivesInThisModule`), so finalization happens outside this
module and the saved host input is checked in. Nothing on a saved sheet is
written by hand.

Each draft is `character.NewDraft(&character.DraftConfig{ID: "cleric-draft",
PlayerID: "player-cleric"})`, then:

- `SetName`: Mercy.
- `SetRace`: human, Dwarvish.
- `SetClass`: cleric, with the domain below; skills Medicine and Religion;
  spells Bane, Command, Healing Word, Sanctuary; equipment
  `choices.ClericWeaponMace`, `ClericArmorChainMail`, `ClericSecondaryShortbow`,
  `ClericPackExplorer`, `ClericHolyAmulet` (the option ids `cleric-weapon-a`,
  `cleric-armor-c`, `cleric-secondary-a`, `cleric-pack-b`, `cleric-holy-a`).
- `SetBackground`: hermit.
- `SetAbilityScores`, point-buy: STR 14, DEX 10, CON 13, INT 12, WIS as below,
  CHA 12 (human adds one to each).

| file | domain | cantrips | WIS chosen | pool the draft gives |
|---|---|---|---|---|
| `drafted_tempest_cleric.json` | Tempest | Sacred Flame, Guidance, Light | 16 | `wrath_of_the_storm` 3 of 3 |
| `drafted_light_cleric.json` | Light | Sacred Flame, Guidance, Resistance | 16 | `warding_flare` 3 of 3 |
| `drafted_light_cleric_wis_8.json` | Light | Sacred Flame, Guidance, Resistance | 8 | `warding_flare` 1 of 1 |

Light is the Light domain's own cantrip, so a Light cleric chooses Resistance
in its place, as the rulebook's own draft tests do.

Finalize with `draft.ToCharacter(context.Background(), "cleric",
events.NewEventBus())`, then `json.MarshalIndent(data, "", "  ")` of
`ToData()`. Creation and update timestamps differ on every run; nothing else
does.
