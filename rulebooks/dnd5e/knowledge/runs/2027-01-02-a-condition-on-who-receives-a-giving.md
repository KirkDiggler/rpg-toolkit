# Run — 2027-01-02 — a condition on who receives a giving

Part of story [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949), call 27a: a condition on who receives a giving, and "friendly" means on the giver's side only. It comes from the session review of [rpg-toolkit#3211](https://github.com/KirkDiggler/rpg-toolkit/pull/3211), I2: a neutral guard who overheard Song of Rest held `rest_song`. Base: `rpg-toolkit` `main` at [`8576cea84`](https://github.com/KirkDiggler/rpg-toolkit/commit/8576cea84).

## Shipped

- **`status.Apply` gains `Only effects.When`**, conditions that each recipient its part names must meet, read with `When.Covers`. Nil gives to everyone, as before ([kinds.go](../../status/kinds.go)).
- **Only names facts from a closed set, `status.OnlyFacts()`**, handed out as a copy. Today that is one fact, `status.FacetRecipientAlly` (`recipient_ally`), which may ask only `yes`: `no` is refused in words until a use case brings it. The giver always receives.
- **A recipient with no answer for a fact is LEFT OUT.** `Covers` does not cover a missing fact, so it is never "depends" and never told.
- **Decode and `Game.Check` refuse, in words** ([decode.go](../../status/decode.go)):
  - a fact outside the set;
  - a value outside the fact's values, or named twice;
  - a fact asking no value;
  - an empty Only;
  - any condition on a giving to `holder`.
- **Song of Rest gives `rest_song` to hearers with `Only: {recipient_ally: [yes]}`.** Its row says "gives rest_song to hearers on the giver's side" ([rulebook_bard.go](../../status/rulebook_bard.go), [rows.go](../../status/rows.go)).

## Decided

- **The container is an `effects.When`, not a list of words** ([review 6587989156](https://github.com/KirkDiggler/rpg-toolkit/pull/3330#pullrequestreview-6587989156)). The next members each take a value (a creature type, within some feet, perceives the giver), and a When already carries a fact with its values. Its `Covers` leaves out a missing fact, which is exactly 27x1: unknown and neutral are not allies.
- **The word is `recipient_ally`.** In the facts' grammar, `<who>_ally` names the one judged (`roller_ally` means the one rolling is your ally). The stance read is the giver's toward the recipient ([kinds.go](../../status/kinds.go)).
- **`recipient_ally` takes only `yes`** ([review 6588064450](https://github.com/KirkDiggler/rpg-toolkit/pull/3330#pullrequestreview-6588064450), S1). Kirk ruled only "the giver's allies". `no` would allow "only those not on the giver's side", and `yes` with `no` "anyone whose side is known"; nothing uses either. A use case brings `no` as one more value.
- **A filled step's `Only` is the rulebook's own.** What a status says is shared by every giving and never written (`copyStatus`), so a resolver reads `Only` and never writes it; Fill hands out no copy ([template.go](../../status/template.go)).
- **A condition on a giving to `holder` is refused.** The courier names the holder as the giver when the giving names none, and the giver always receives. So the condition would leave no one out while reading as though it did ([apply_only_test.go](../../status/apply_only_test.go)).
- **The contract for resolution:**
  - it answers `recipient_ally` per recipient, yes or no, or gives no answer when the side is not known;
  - only a covered recipient receives;
  - neutral answers no;
  - the giver is never left out;
  - it answers Only before the part expands to ids;
  - it refuses a fact it does not know (fail closed).

  ([rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949))

## Found

- **An author cannot write it today.** The author's format has no step that gives a status to others: it compiles applies only for its own group, concentration and a place's marker. So there is no door to hold back ([compile_status.go](../../status/compile_status.go)).
- **`CastAffects` (combat/actions) narrows a cast's recipients the same way**, by creature type and perceiving the caster, and resolution marks a recipient it leaves out `Unaffected` with `UnaffectedWhy`. It could later become `Only` facts (a recipient's creature type, perceives the giver), each a key with its values in the same When. Not built ([kinds.go](../../status/kinds.go)).
- **Only `song_of_rest` moves.** A per-status sha256 of `status.Rulebook()`, main against head, differs for `song_of_rest` alone; the other 68 are identical ([rulebook_bard.go](../../status/rulebook_bard.go)).

## Mistaken

- **The first push named the condition as a list of words (`giver_ally`)**, which would have to be replaced, not grown, and whose word named the wrong one as judged ([review 6587989156](https://github.com/KirkDiggler/rpg-toolkit/pull/3330#pullrequestreview-6587989156)).

- **The song's data was wider than its own words.** Its Detail said "friendly creatures", and its giving reached every hearer ([rpg-toolkit#3211](https://github.com/KirkDiggler/rpg-toolkit/pull/3211)).
