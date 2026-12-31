# Run — 2026-12-31 — Classes to level 3: a fight's start says who it surprised

This is PR 1 of the surprise / yet-to-act design for [rpg-project#2066](https://github.com/KirkDiggler/rpg-project/issues/2066), whose Assassin is [rpg-project#2069](https://github.com/KirkDiggler/rpg-project/issues/2069). The design is in the [rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/2066#issuecomment-8255355011), and the lead's picks are in [their comment](https://github.com/KirkDiggler/rpg-project/issues/2066#issuecomment-8255371783). This PR touches the `rulebooks/dnd5e/encounter` module only.

## Shipped

- **`Boundary.Surprised`.** A `combat_started` told at formation now says whether its subject entered the fight unaware. That is the formation's own verdict, `FormInput.Surprised`. Every other kind, every other member, and a member who joins a fight already under way read false. ([rests-on](https://github.com/KirkDiggler/rpg-project/issues/2066#issuecomment-8255355011))
- **A boundary pause keeps it.** `CrossingData.Surprised` stores it, so starts still owed from a paused formation say the same thing after load. A stored crossing of another kind that says surprised is refused as one this build could not write. ([rests-on](https://github.com/KirkDiggler/rpg-project/issues/2066#issuecomment-8255355011))

## Decided

- **The flag says who was unaware. What that means is the rulebook's to say.** A subscriber gives statuses at a fight's start, and with this it does not have to read the `bubble-formed` beat to learn who was surprised. ([lead's picks](https://github.com/KirkDiggler/rpg-project/issues/2066#issuecomment-8255371783))

## Found

- **A swing from the dark starts no fight.** Alice has the drop: she sees the goblin and the goblin does not see her. She swings from there.
  - If the goblin is already hostile, nothing turns. The goblin stays on the world clock, and nobody is told a start.
  - If the goblin is neutral, the aggression law turns the pair hostile, and still no fight forms. The fight a turning starts takes only those who can see each other.
  - Either way, a status given at a fight's start never reaches a target struck from the drop, however often it is struck. trigger.go's `contactDrop` describes "attacking from here counting as initiation" as the designed behaviour, but it is not built.
  - This is a stronger form of the gap first named on the issue. The opening swing does not merely resolve before the start: it starts nothing.
  - Two finding tests pin it, and they choose nothing.
  ([gap](https://github.com/KirkDiggler/rpg-project/issues/2066#issuecomment-8255418428))
- **Today the surprise is recorded and acted on by nobody.** `FormInput.Surprised` reaches only the `bubble-formed` beat and `FormedBubble`, and the driver runs a surprised creature's first turn like any other. The statuses PR is what will make surprise cost a turn. ([rests-on](https://github.com/KirkDiggler/rpg-project/issues/2066#issuecomment-8255355011))
- **Mutants.** Six were tried and restored, and all six were killed:
  - the flag always false;
  - the flag always true;
  - formation passing no surprised members;
  - a joiner told it was surprised;
  - the pause validation dropped;
  - the pause validation refusing a surprised start too.
  ([rests-on](https://github.com/KirkDiggler/rpg-project/issues/2066#issuecomment-8255355011))

## Mistaken

- **An unprobed claim on the issue.** I wrote there that the struck target "was not unaware" at formation, without a probe, and withdrew it in the [next comment](https://github.com/KirkDiggler/rpg-project/issues/2066#issuecomment-8255421173). The probe here found something different: in the drop case no formation happens at all. A claim about what the encounter decides gets a test before it goes on an issue. ([correction](https://github.com/KirkDiggler/rpg-project/issues/2066#issuecomment-8255421173))
