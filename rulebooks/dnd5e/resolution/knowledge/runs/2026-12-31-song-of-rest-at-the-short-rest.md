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
- **The shared link is not a tie among the statuses** (hard condition 5, `landReach`, reach_status.go). It IS a tie in the host's timers (Found, first item). The bard holds her own song under the link `song_of_rest`, and `landReach` marks it as reaching her allies. When her song ends, her allies hear `link_ended`. `rest_song` does not listen for that, so their songs are still held.
  - `TestTheBardsSongEndingLeavesHerAllysSongToPay` runs the party's rest, the bard first. Her song pays and ends. Her ally's sheet comes back dirty, holding a song the bard gave. The ally's own rest then pays it (6 + 2 + 3, a line named Song of Rest sourced to the bard) and ends it.
  - The link stays as it is.
- **The song's hour reaches the host** (review 6581373698, I1). `rest_song` starts a 600-round count as it is taken. The courier kept that count in `cast.counts`, but only a Resolve handed it out, so a song given at a rest had no timeout: a hearer who did not rest kept it, and her next short rest, whenever it came, paid it. A monster kept it for good. `ShortRestOutput` and `LongRestOutput` now carry `StatusRoundCountChanges`, the same shape `Output` has. A song given to a hearer begins its hour there; the bard's own song, paid and ended, hands out only its clear (netted, below).
  - Failing first: `TestAHearerWhoDoesNotRestHasTheSongsHourHandedOut` was red with the field nil.
  - The long rest had the same gap for any count a rest begins or clears. A song still held at a long rest ends, rested, and its clearing is now handed out (`TestALongRestEndsAHeldSongAndClearsItsHour`).
  - Nothing on a rest's bus publishes a count, so the courier's counts are the whole list.
- **A clear drops the begins before it: `NetRoundCounts`** (closure reviews 6581469470 I3 and 6581561106 I4).
  - **The problem, in one rest:** the bard's own song began its hour, paid and ended, so her list said `[begin 600, clear]`. Session's landing applies clears first and then checks each begin against the stored sheet (land.go:286, :295, statuses.go:288). That begin was refused.
  - **The same problem across the party:** a hearer's song is begun in the bard's list and cleared in the hearer's later list. Landed after the saves, the bard's begins for hearers who have spent their songs are refused. Landed per rester before the saves, every begin is refused.
  - **The fix:** one exported function, `NetRoundCounts(changes ...)`. A clear drops every begin of its count (the same member, application and count name) since that count's last clear, and every scaling of it between them. The clear itself stays, since stopping a count that is not running is no error for the host (encounter `ClearStatusLapse`). Keeping it means a count an earlier call began under the same key is still stopped. Order is kept, and nothing left is nil.
  - **Where it runs:** each entry calls it on its own list (`ShortRestOutput`, `LongRestOutput`, `Resolve`'s `Output`). A host runs the same function over the party's lists joined in rest order.
  - **Failing first, per call:** the hearer test expected nothing for the bard and was red with her pair; she now hands out her lone clear.
  - **Across calls:**
    - `TestThePartysListsNetToTheSongsStillHeld`: for `[bard, fighter]`, the bard's list begins the fighter's song, and netted with the fighter's list it begins none.
    - `TestAPartyWithTwoBardsAndListenersNetsToTheSongsStillHeld`: bard 1, bard 2 and a fighter rest, while an idle member and a monster hear. The netted party list begins exactly the songs still held: the idle member's, the guard's, and bard 1's.
  - **`NetCountsTestSuite` pins:**
    - a hearer's begin survives;
    - a lone clear survives;
    - a count an earlier call began, re-begun and cleared, keeps its clear;
    - `[begin, begin, clear]` leaves the clear;
    - begin, clear, begin leaves `[clear, begin]`;
    - a lone scaling survives;
    - another member, application or name never drops a begin.
  - **Resolve:** a status given twice in one interaction, the second replacing the first, said `[begin, clear, begin]` and now says `[clear, begin]` (`TestAStatusGivenAndReplacedInOneResolveAsksOneCount`). Session's landing takes a replacement's clear before its start.
- **The read a host orders its resters by** (I2): `GivesAtShortRest(ctx, game, record) (bool, error)`. It answers "does a status this sheet holds give, as its short rest passes, to everyone who hears it?". It is the same asking `ShortRest` does before it asks the encounter (`givesToHearers`), put to one sheet alone on its own surface. Nothing is written and no encounter is asked.
  - Tests: a level-2 bard, yes; a fighter, no; a status that gives to its holder alone, no; a status that cannot answer the rest, `ErrStatusCannotAnswer` in the game's words ("seen is missing"); no record or no game is refused. The read's own nil-game check and its no-courier branch were unreachable: with no game the attach refuses `ErrNoGame`, and with one it always builds the courier. Both are removed. The no-game test still pins the attach's refusal.
  - `TestAPartySortedByTheReadGivesEveryoneTheSong` starts from the party `[fighter, bard]` and stable-sorts the givers first, which puts the bard first. The fighter, rested second, is paid her song.
  - The per-rester entry stays. When a song is later given by an act (a Perform act, where the order is by design), the same read tells the host who gives.
- **The long rest takes no hearers** (m2). No status gives to hearers at a long rest; Song of Rest sings at a short one. So no encounter is asked, and a step that named hearers would be refused in words rather than given to nobody. This is pinned by `TestALongRestHasNoHearers`.
- The run record for rpg-toolkit#3311 now says the caster's preview reads `CasterTold()` and the record waits on its hard condition (call 22).

## Found

- **BLOCKING: the shared link `song_of_rest` ties the songs' hours in the host's timers.** It does not tie them in `landReach`. The encounter keeps one timer per {application, count}, with no member in the key (encounter v0.350.0 `lapseKey`, status_lapse.go:265; `ArmStatusLapse` replaces "the timer with the same application and count"). Every song's count is {`song_of_rest`, `song of rest`}.
  - A probe against this resolution's encounter, run and then deleted: arming the hero's song and then the bard's left one timer, the bard's. Clearing the hero's was refused: `count "song of rest" is held by "bard", not "hero": encounter: invalid encounter data`.
  - So a party's netted list that begins the idle member's, the guard's and bard 1's songs arms one timer, and the other two songs never lapse. A clear for one member while another holds the timer fails session's landing.
  - `ArmStatusLapseInput.Application` is documented as "the host's id for this status on this holder". A link shared across holders is not that.
  - Remedy, per #3308's own hard condition ("if it does tie them, the link is made per giving"): the rulebook gives the song under a link unique to each holder, for example `song_of_rest:<holder>` through a hole. The other remedy is for the encounter to key a lapse by member as well. Either is another module's PR, and the pick is the lead's. Not built here.

- **The song goes to the bard's whole audience, not only friends.** The rulebook's Detail says "you and friendly creatures who hear", but `song_of_rest` gives to `hearers` with no stance, and `VoiceHearers` names everyone. A monster with a sheet that hears the bard's rest takes a song. It rolls no hit dice, so the song pays nothing, and once the host lands the rest's counts it lapses in its hour. `out.Given` names every recipient, the unseen included, so telling those givings would tell who was listening (session's list, 3). Narrowing by stance is a rulebook follow-up: a stance on `Apply.To` (or a `friendly_hearers` part). Not built.
- **A rester who rests before the bard gets no song from this rest.** Session rests each rester in the order it is given. The song is given in the bard's own rest, so a hearer rested earlier has already rolled. Session cannot order resters by a status id without putting a rule in the seam. `GivesAtShortRest` is the read that lets it (above).
- **The ally's song ending needs its giver handed in.** When a hearer's song ends in her own rest, `releaseReach` tells the bard. Session already passes every sheet of the run as `Others`.

## Evidence

- **Not verified:** no session has run against this resolution, because session's pin predates #3308. The hour jump and the hearing of lapses are session's. The timer-key finding comes from the probe above and from reading the encounter; session's landing comes from reading land.go and statuses.go.
- **Mutants**, each tried and restored: 30 of 30 killed (`-run 'TestSongOfRestSuite|TestShortRestSuite|TestLongRestSuite|TestLongRestOrderSuite|TestNetCountsSuite|TestResolveNetsCountsSuite'`; the whole suite for Resolve's netting). An earlier round listed a "nil game" mutant as killed. Under the whole suite the reviewer's survived, because the attach refuses a nil game anyway, so that check is removed and its mutant with it. The mutants:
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
  20. a clear dropping nothing;
  21. the clear itself dropped;
  22. the run left open after a clear;
  23. a scaling in the run kept;
  24. the key without the count name;
  25. the key without the application;
  26. the key without the member;
  27. a second begin resetting the run;
  28. a lone scaling dropped;
  29. nothing left as an empty list, not nil;
  30. Resolve's list not netted.
- **Gates:** `go test -race ./...` green, golangci-lint 0 issues, and `go fmt` / `go mod tidy` leave the tree clean.

## What session must do to pass

1. **Rest the givers first.** Before resting, ask `GivesAtShortRest(ctx, game, record)` of each rester and stable-sort the ones it names to the front. Session needs to know no rule and no status id. Then every hearer holds the song before rolling.
2. **Net the party's counts and land them once.**
   1. Join every rester's `StatusRoundCountChanges` in the order the rests were taken.
   2. Net the joined list with `NetRoundCounts`.
   3. Land the result once, after the pending sheets are saved and before `RecordRest` jumps the rest's hour.
   4. Then jump the hour.
   5. Then hear the lapses the jump sends back.

   Land `LongRestOutput.StatusRoundCountChanges` the same way. **This is blocked today by the host's timer key** (Found, first item): the netted list begins several songs under one application and count.
3. **Do not tell the `rest_song` givings of unseen or non-party hearers.** `VoiceHearers` names everyone in earshot, and `out.Given` names each recipient. Telling a giving to, or of, a member the party does not see would tell who was listening. Session tells no rest givings today; keep it that way for these.
4. **Pass `Voices: scope.enc`** (the run's `*encounter.Encounter`, which answers `VoiceHearers` from encounter v0.350.0) in `restOne`'s `ShortRestInput`. Without it, a level-2 bard's rest is refused in words (`ErrUnknownHearers`); every other rest is unchanged.
5. Keep passing every sheet of the run as `Others`, and every sheetless member as `NotHandedIn`, as it does today. A hearer in neither refuses the rest, and an ally's song ending needs the bard who gave it handed in.
6. Take the rulebook's words for the `rest_song` row. It is titled Song of Rest and carries the bard as its Giver.
