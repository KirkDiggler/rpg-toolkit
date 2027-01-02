# Run — 2027-01-02 — a condition on who receives a giving

Part of story [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949), call 27a: a condition on who receives a giving, and "friendly" means on the giver's side only. It comes from the session review of [rpg-toolkit#3211](https://github.com/KirkDiggler/rpg-toolkit/pull/3211), I2: a neutral guard who overheard Song of Rest held `rest_song`. Base: `rpg-toolkit` `main` at [`8576cea84`](https://github.com/KirkDiggler/rpg-toolkit/commit/8576cea84).

## Shipped

- **`status.Apply` gains `Only []string`**, a condition on each recipient its part names. Every listed condition must hold. Nil gives to everyone, as before ([kinds.go](../../status/kinds.go)).
- **The conditions are a closed, named set, `status.OnlyConditions()`**, handed out as a copy. Today it has one member: `status.OnlyGiverAlly` (`"giver_ally"`). The giver always receives.
- **Decode and `Game.Check` refuse what no resolver answers, in words** ([decode.go](../../status/decode.go)):
  - a condition outside the set;
  - one named twice;
  - an empty list;
  - any condition on a giving to `holder`.
- **Song of Rest gives `rest_song` to hearers with `Only: [giver_ally]`** ([rulebook_bard.go](../../status/rulebook_bard.go)).

## Decided

- **The name `only`** reads as the giving says it: give rest_song to the hearers, only the giver's allies. **The word `giver_ally`** takes the shape the facts already use for an ally (`roller_ally`, `target_ally`), so no parallel vocabulary is made ([kinds.go](../../status/kinds.go)).
- **A condition on a giving to `holder` is refused.** The courier names the holder as the giver when the giving names none, and the giver always receives. So the condition would leave no one out while reading as though it did ([apply_only_test.go](../../status/apply_only_test.go)).
- **The contract for resolution:**
  - it answers each recipient ally yes, no or unknown;
  - unknown is not an ally: where sides are not known, only the singer receives;
  - neutral is not an ally;
  - the giver is never left out.

  ([rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949))

## Found

- **An author cannot write it today.** The author's format has no step that gives a status to others: it compiles applies only for its own group, concentration and a place's marker. So there is no door to hold back ([compile_status.go](../../status/compile_status.go)).
- **`CastAffects` (combat/actions) narrows a cast's recipients the same way**, by creature type and perceiving the caster, and resolution marks a recipient it leaves out `Unaffected` with `UnaffectedWhy`. It could later become `Only` members (a creature type, perceives the caster), but those take a value, which the one-word set does not yet carry. Not built ([kinds.go](../../status/kinds.go)).
- **Only `song_of_rest` moves.** A per-status sha256 of `status.Rulebook()`, main against head, differs for `song_of_rest` alone; the other 68 are identical ([rulebook_bard.go](../../status/rulebook_bard.go)).

## Mistaken

- **The song's data was wider than its own words.** Its Detail said "friendly creatures", and its giving reached every hearer ([rpg-toolkit#3211](https://github.com/KirkDiggler/rpg-toolkit/pull/3211)).
