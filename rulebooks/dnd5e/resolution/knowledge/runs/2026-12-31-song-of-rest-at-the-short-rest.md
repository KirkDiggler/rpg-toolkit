# Run — 2026-12-31 — Classes to level 3: Song of Rest at the short rest

Story [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949), Kirk's call 19: a party-wide rest for now. The bard sings; the song is a status that listens for its holder's short rest, has a timeout, and pays if she rests. This is resolution's half of [rpg-toolkit#3308](https://github.com/KirkDiggler/rpg-toolkit/pull/3308), and it meets that PR's hard conditions. Base: `main` at `fbcf467c1` (resolution v0.118.2). Module `rulebooks/dnd5e/resolution` only.

## Shipped

- **The pin moves to `rulebooks/dnd5e` v0.349.0**, which carries Song of Rest (#3308) and Cutting Words ([rpg-toolkit#3312](https://github.com/KirkDiggler/rpg-toolkit/pull/3312)). Encounter stays at v0.350.0: it does not import the rulebook, and every module the rulebook requires is at or below the pinned set, so the set is consistent. `go mod tidy` leaves the set as pinned. `SkillChecks` now returns an error, and `jack_of_all_trades_test.go` takes it.
- **Failing first.** `TestALevel2BardsShortRestSingsToHerself` was written before any fill. At this rulebook it was red with `ErrBadStep`: "singing-bard's song_of_rest names "hearers", who is not here".
- **`ShortRestInput.Voices`** (`VoiceHearing`, one method: `VoiceHearers`). `*encounter.Encounter` answers it.
  - When a status the rester holds gives, as the rest passes, to `status.PartHearers`, the encounter is asked who hears her.
  - The hearers are the rester first, then every other hearer the encounter names, each once. A solo rest is the bard alone.
  - A rest where no held status names hearers never asks, and needs no encounter. This covers every rest but a bard's.
- **With no encounter to ask, the rest is refused in words** (`ErrUnknownHearers`: "song_of_rest gives to everyone who hears singing-bard, and no encounter was handed in to tell who does"). An encounter that cannot tell is refused the same way. Nothing is rolled or spent.
  - The other pick, "the resters present", reduces here to the bard alone: this entry rests one character and knows no other rester. It would silently take the song from every ally of a host that forgot to wire `Voices`. That is the throwaway, so I did not take it.
- **A hearer not handed in:**
  - one named in `NotHandedIn` (a seated monster with no sheet) holds nothing and is passed over;
  - one neither handed in nor named refuses the rest with a `HolderNotHandedInError` naming the song and who is missing.
- **Order.** The rest leaves the fight and hears `short_rest` with its hearers, so the song is given to everyone before any hit die is rolled. Then the sheet recovers, and the song pays on the roll. Then the rester's statuses hear `short_rest_finished`, so the song ends after it has paid. Resolution fires it; the sheet-level rest does not. `restInOrder` and `hearAtEntry` carry the parts; the long rest and a departure pass none.
- **The shared link is not a tie** (hard condition 5, `landReach`, reach_status.go). The bard holds her own song under the link `song_of_rest`, and `landReach` marks it as reaching her allies. When her song ends, her allies hear `link_ended`. `rest_song` does not listen for that, so their songs are still held.
  - `TestTheBardsSongEndingLeavesHerAllysSongToPay` runs the party's rest, the bard first. Her song pays and ends. Her ally's sheet comes back dirty, holding a song the bard gave. The ally's own rest then pays it (6 + 2 + 3, a line named Song of Rest sourced to the bard) and ends it.
  - The link stays as it is.
- **The song's hour reaches the host** (review 6581373698, I1). `rest_song` starts a 600-round count as it is taken. The courier kept that count in `cast.counts`, but only a Resolve handed it out, so a song given at a rest had no timeout: a hearer who did not rest kept it, and her next short rest, whenever it came, paid it. A monster kept it for good. `ShortRestOutput` and `LongRestOutput` now carry `StatusRoundCountChanges`, the same shape `Output` has. A song given to a hearer begins its hour there; the bard's own song, paid and ended, begins and then clears its count.
  - Failing first: `TestAHearerWhoDoesNotRestHasTheSongsHourHandedOut` was red with the field nil.
  - The long rest had the same gap for any count a rest begins or clears. A song still held at a long rest ends, rested, and its clearing is now handed out (`TestALongRestEndsAHeldSongAndClearsItsHour`).
  - Nothing on a rest's bus publishes a count, so the courier's counts are the whole list.
- **A count begun and cleared within one call is not handed out** (closure review 6581469470, I3). The bard's own song began its hour on Taken, paid, and ended at the finish, so her rest's list said `[begin 600, clear]` for one count. Session's landing applies clears first and then checks each begin against the sheet (land.go:286, :295). She no longer holds the song, so the begin was refused on every bard rest, or armed against a later bard's song held under the same link.
  - `netCounts` (status_round_counts.go), one helper, is applied where each list is built: `ShortRestOutput`, `LongRestOutput` and `Resolve`'s `Output`. A begin and a later clear of the same {member, application, count} cancel, along with any scaling of that count between them.
  - What stays: a clear with no begin before it in the list (a count an earlier call began: the ally's clear in her own rest); a begin with no later clear; a begin after a clear (a new count). The order is otherwise kept, and nothing left is nil.
  - Failing first: `TestAHearerWhoDoesNotRestHasTheSongsHourHandedOut` now expects nothing for the bard. Without the netting it was red with her begin and clear.
  - `NetCountsTestSuite` pins:
    - a hearer's begin survives;
    - a lone clear survives;
    - begin, clear, begin leaves the last begin;
    - clear then begin keeps both;
    - a second clear after a cancelled pair stays;
    - another member, application or name never cancels.
  - **Resolve can produce the same pair**: a status given twice in one interaction, the second replacing the first, said `[begin, clear, begin]`. `TestAStatusGivenAndReplacedInOneResolveAsksOneCount` pins it netted to one begin. No existing Resolve test produced such a pair, so the netting changes no other test.
- **The read a host orders its resters by** (I2): `GivesAtShortRest(ctx, game, record) (bool, error)`. It answers "does a status this sheet holds give, as its short rest passes, to everyone who hears it?". It is the same asking `ShortRest` does before it asks the encounter (`givesToHearers`), put to one sheet alone on its own surface. Nothing is written and no encounter is asked.
  - Tests: a level-2 bard, yes; a fighter, no; a status that gives to its holder alone, no; a status that cannot answer the rest, `ErrStatusCannotAnswer` in the game's words ("seen is missing"); no record or no game is refused. The read's own nil-game check and its no-courier branch were unreachable: with no game the attach refuses `ErrNoGame`, and with one it always builds the courier. Both are removed. The no-game test still pins the attach's refusal.
  - `TestAPartySortedByTheReadGivesEveryoneTheSong` starts from the party `[fighter, bard]` and stable-sorts the givers first, which puts the bard first. The fighter, rested second, is paid her song.
  - The per-rester entry stays. When a song is later given by an act (a Perform act, where the order is by design), the same read tells the host who gives.
- **The long rest takes no hearers** (m2). No status gives to hearers at a long rest; Song of Rest sings at a short one. So no encounter is asked, and a step that named hearers would be refused in words rather than given to nobody. This is pinned by `TestALongRestHasNoHearers`.
- The run record for rpg-toolkit#3311 now says the caster's preview reads `CasterTold()` and the record waits on its hard condition (call 22).

## Found

- **The song goes to the bard's whole audience, not only friends.** The rulebook's Detail says "you and friendly creatures who hear", but `song_of_rest` gives to `hearers` with no stance, and `VoiceHearers` names everyone. A monster with a sheet that hears the bard's rest takes a song. It rolls no hit dice, so the song pays nothing, and once the host lands the rest's counts it lapses in its hour. `out.Given` names every recipient, the unseen included, so telling those givings would tell who was listening (session's list, 3). Narrowing by stance is a rulebook follow-up: a stance on `Apply.To` (or a `friendly_hearers` part). Not built.
- **A rester who rests before the bard gets no song from this rest.** Session rests each rester in the order it is given. The song is given in the bard's own rest, so a hearer rested earlier has already rolled. Session cannot order resters by a status id without putting a rule in the seam. `GivesAtShortRest` is the read that lets it (above).
- **The ally's song ending needs its giver handed in.** When a hearer's song ends in her own rest, `releaseReach` tells the bard. Session already passes every sheet of the run as `Others`.

## Evidence

- **Mutants**, each tried and restored, 27 of 27 killed (`-run 'TestSongOfRestSuite|TestShortRestSuite|TestLongRestSuite|TestLongRestOrderSuite|TestNetCountsSuite'`, and the whole suite for the Resolve netting). The first round listed a "nil game" mutant as killed. Under the whole suite the reviewer's survived, because the attach refuses a nil game anyway. That check is now gone, so the mutant is gone with it. The mutants:
  1. no `short_rest_finished` hearing;
  2. finished heard before recovery;
  3. no parts passed to the rest's hearing;
  4. the bard not put first;
  5. no `Voices` passes silently;
  6. "cannot tell" ignored;
  7. a `NotHandedIn` hearer not passed over;
  8. the handed-in check dropped;
  9. the encounter asked whenever anything answers the rest;
  10. no de-duplication;
  11. asking the long rest's subject;
  12. hearers written under another part;
  13. the short rest's counts dropped;
  14. the read always "no";
  15. the read swallowing a status that cannot answer;
  16. the read passing a nil record;
  17. any apply counted as a giving to hearers;
  18. the long rest's counts dropped;
  19. the long rest heard with hearers;
  20. a clear never cancelling;
  21. the cancelling clear kept;
  22. a cancelled begin left open (a second clear dropped);
  23. a scaling between them kept;
  24. the key ignoring the count name;
  25. the key ignoring the application;
  26. nothing left as an empty list, not nil;
  27. Resolve's list not netted.
- **Gates:** `go test -race ./...` green, golangci-lint 0 issues, and `go fmt` / `go mod tidy` leave the tree clean.

## What session must do to pass

1. **Rest the givers first.** Before resting, ask `GivesAtShortRest(ctx, game, record)` of each rester and stable-sort the ones it names to the front. Session needs to know no rule and no status id. Then every hearer holds the song before rolling.
2. **Land each rest's counts, then jump the hour.** For each rester's rest, in the order the rests were taken, land that rest's `StatusRoundCountChanges` once, in list order. Resolution has already netted out every count begun and cleared within the rest, so session's existing Resolve landing takes the list as it stands. After every rest's list is landed, jump the rest's hour once (`RecordRest`). Then hear the lapses the jump sends back, so the hour of a song nobody spent in this rest runs out in it. Land `LongRestOutput.StatusRoundCountChanges` the same way. I did not check the arithmetic of the hour jump against a 600-round count.
3. **Do not tell the `rest_song` givings of unseen or non-party hearers.** `VoiceHearers` names everyone in earshot, and `out.Given` names each recipient. Telling a giving to, or of, a member the party does not see would tell who was listening. Session tells no rest givings today; keep it that way for these.
4. **Pass `Voices: scope.enc`** (the run's `*encounter.Encounter`, which answers `VoiceHearers` from encounter v0.350.0) in `restOne`'s `ShortRestInput`. Without it, a level-2 bard's rest is refused in words (`ErrUnknownHearers`); every other rest is unchanged.
5. Keep passing every sheet of the run as `Others`, and every sheetless member as `NotHandedIn`, as it does today. A hearer in neither refuses the rest, and an ally's song ending needs the bard who gave it handed in.
6. Take the rulebook's words for the `rest_song` row. It is titled Song of Rest and carries the bard as its Giver.
