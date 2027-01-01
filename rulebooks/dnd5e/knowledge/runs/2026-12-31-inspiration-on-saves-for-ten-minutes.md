# Run — 2026-12-31 — Inspiration on saves, for ten minutes

This run makes Bardic Inspiration's `inspired` status follow 2014, as the first build item of the bard picture ([rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949), call cards 14–17). It starts from `main` at [`77ed90617`](https://github.com/KirkDiggler/rpg-toolkit/commit/77ed90617) and touches the `rulebooks/dnd5e` module only. It also folds in three nits from review 6579937229 on rpg-toolkit#3297.

## The shape found

- **The save offer already had a shape.** `resistance` offers on `Rolled` with roll kind `save`, and its yes adds the die through `Choice`. `inspired` had the same effects, but its roll kinds left out `save` (the old code's "does not yet fold on saving throws").
- **Ten minutes already had a shape too.**
  - Rage starts a `Count{Name: "rage", Rounds: 10}` as it is taken, and ends on that count's `Lapsed`.
  - A lasting spell counts its rounds the same way.
  - The host keeps the count on whichever clock the holder is on: fight rounds in a fight, world rounds in free roam.

## Shipped

- **`inspired` is offered on attack rolls, ability checks and saving throws.** Its Detail and the offer's Says name all three.
- **`inspired` lasts ten minutes.**
  - As it is taken it starts `Count{Name: "inspiration", Rounds: 100}`.
  - That count's `Lapsed` ends it, with the reason expired.
  - The fight-end ending is gone.
  - It still ends when its die is used (`EndsWhenEmpty`), and on either rest.
- **The expertise words promise only skills.** The answer can hold only skills (`ExpertiseSelection []skills.Skill`), and tool expertise is not built.
  - The rogue's level-1 label is now "Choose 2 skills for expertise". The creation golden moves by that one line.
  - An unanswered expertise is refused with "Must choose N skills for expertise".
- **The offer sweep's stand-in is scoped to bard 3.** `TestEveryOfferSaysWhatTheLevelGives` drops a short spell question at bard 3 only, so it cannot hide another class's gap.

## Evidence

- **Failing first:**
  - `SpellscreatureSuite`: the save offer, the count and the fight's end, and the Detail.
  - `ExpertiseWordsSuite`: the rogue label and the missing-expertise words.
  - Each failed for its stated reason on `main`, then passed.
- **Through the real door, probed and not committed.** In `resolution` at `main` with a replace to this branch, Bardic Inspiration was activated on an ally:
  - The output asks the host for `{ally, use-1, "inspiration", 100}`. On `main` it asks for nothing.
  - A `CombatEnded` boundary leaves the status. On `main` it ends, `fight_ended`.
  - The count's lapse ends it, expired, told as "its time ran out".
- **Sheet diff, `main` against this branch:** creation (15,606 sheets) and the level 1–3 ladder (901 rows) are identical apart from timestamps. No created or levelled sheet holds `inspired`; it is given in play.
- **Mutants, all killed:**
  - the save is dropped;
  - the count is dropped;
  - the count is 10 rounds;
  - the fight-end ending is put back;
  - the lapse hears another count;
  - the rest endings are dropped;
  - the old words are put back.
- **Consumers.** These are the tests that pinned the old behaviour; each is the expected change.
  - `resolution` at `main` (pins v0.341.0), with a replace to this branch:
    - `boundary_statuses_test.go:221` "fight end ends inspired" (`TestABoundaryIsRaisedOnlyAtItsHolder`) pinned the fight-end ending.
    - `save_status_test.go` `TestBardicInspirationIsNotOfferedOnASave` pinned no offer on a save.
    - Everything else is green.
  - `session` at rpg-toolkit#3211's head (`8917c9de2`, pins v0.340.2), against v0.340.2 with this run's source applied:
    - `window_information_test.go:143` (`TestPostRollWindowCarriesProseAcrossReload`) pinned the old offer words.
    - Everything else is green.
  - Each changes when its module adopts this rulebook.

## Not in this run

- Lore's Bonus Proficiencies, Jack of All Trades, Song of Rest and Cutting Words wait on Kirk's calls (14–17).
- Tool expertise (the rogue's thieves' tools) is not built. The label now says what the answer can hold.
