# Run — 2026-12-11 — A status says how its holder is seen

Slice: step 1 of [rpg-project#1715](https://github.com/KirkDiggler/rpg-project/issues/1715), slice issue [rpg-project#1718](https://github.com/KirkDiggler/rpg-project/issues/1718). Rules level only.

## Shipped

- A while-held part kind `seen_as`, in the form of `cannot`: it changes no roll, takes no guard and no amount, only answers a question, and says ONE of what its holder's body does (`does`, an activities id) or what is drawn on it (`drawn`, a visuals id). The ids are checked by shape only; this module keeps no list.
- `conditions.SeenAs` and `Character.SeenAs`: from everything a member holds, the one thing its body does (the status given last plays; when it ends the earlier one plays again) and everything drawn on it, each once, naming the statuses. A keeper of a status kept up by its giver is seen as nothing because of it.
- Two held-back change words, `body_does` and `drawn_on`; the part says itself; the bench asks the sheet. Five stories.

## Decided

- The order is read from the held list, which is in giving order and stays so through a save and a load; nothing is stored.

## Found

- Nothing outside the module enumerates part kinds, so a new benefit kind breaks no reader.
- The refusal "one change per entry, got X and Y" names the two words in whichever order the map yields them; a test of it would be flaky, so none is written.

## Mistaken

- None.
