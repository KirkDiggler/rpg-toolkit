# Run — 2026-12-31 — Classes to level 3: an ending has words for why it ended (rulebook half)

This run covers the rulebook half of [rpg-project#2059](https://github.com/KirkDiggler/rpg-project/issues/2059), part of story [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949). It is step two of the staging in rpg-toolkit#3232, which lets the record carry an ending's words.

- Module: `rulebooks/dnd5e` (`status`) only.
- The rests-on comment was posted before any code ([comment](https://github.com/KirkDiggler/rpg-project/issues/2059#issuecomment-8248596823)).

## Shipped

- **`status.Game.EndedWords(*EndedWordsInput) (*EndedWordsOutput, error)`.** It takes the status, the reason, and optionally the status whose giving ended it, and returns the words.
- **The answer, in order:**
  - a giving's ending reads "<Title> was given to its holder", with the title as the game says it (a world status's author name included);
  - else the status's own line for the reason (`endedWordsOf`: Frenzied's `members_empty` is "the rage it came with ended");
  - else the reason's line (`endedWords`).
- **No fallback to the id.** Each of these is an error:
  - an unknown reason;
  - a missing status or reason;
  - a giver named on a reason other than `given`;
  - a giver the game cannot say.
- **`docs/status.md`:** Dash cannot join `describedAs` until the builder describes a body-less action (review Minor on rpg-toolkit#3227).

## Decided

- **One table plus per-status overrides, owned by `status`. Not words on each ending, and not words on `Gone`.**
  - `Gone` and `Status` are the generic leaf's types, so words there would teach a rulebook-agnostic module the rulebook's words.
  - The leaf's reasons and resolution's endings come from no authored ending.
  - A world author's vocabulary cannot word endings, and its `ends_on` words compile only to the closed reasons, so the table words a world status's endings too.
- **One voice.** The words are a clause after "<Title> ended: ", about "its holder", for holder and observer alike. The record tells one beat to many readers, so a second-person form would need a reader resolution does not have.
- **`given_<status>`:** the rulebook now owns the words, from the giver's title. The composed id should become the plain `given`, with the giver carried as a typed field. That is resolution's change, not built here.

## Proof

- **Sweep:** every reason in `reasons` and `leafReasons` has words, none empty, none the id, none with an underscore.
- **The rest of the internal tests:**
  - every line in the table is a reason;
  - every override names a rulebook status and a reason;
  - every ending and End step of every rulebook status is worded. An End that passes on its own status's reason writes none of its own.
- **Door tests:**
  - Frenzied's override, and that it applies to its own reason only;
  - the holder voice;
  - a giving's words from a rulebook title and from a world author's name;
  - a world status ending with the table's words;
  - every refusal.
- **Mutants**, each tried and restored:
  - killed:
    - a rulebook line dropped, and a leaf line dropped;
    - the override ignored, or applied to every reason;
    - the giver worded by id, or allowed on any reason;
    - a fallback to the id;
    - the status not required;
    - an unknown giver allowed;
    - a line that reads as an id.
  - Equivalent: dropping the empty-reason check. The table has no "" line, so the call still refuses.
- **Consumers:** resolution at main with a replace onto this branch fails exactly the tests it fails with main's own rulebook. It reads no words yet. Those failures predate this branch:
  - the base Hide rows, which rpg-toolkit#3229 rewrites;
  - six Martial Arts die rows, which appear with main's rulebook after rpg-toolkit#3226.

## Next, not built here

- **Resolution:**
  - call `EndedWords` beside `endedReason`, and put the words on `goneRecord.removal()` (encounter's `Description`) and on `PlaceEnded`;
  - pass `GivenBy` for a giving's ending;
  - test one row per door that ends a status;
  - an ending with no words is resolution's own loud refusal.
- **Then encounter** may require `Description` on status-ended (step four).
