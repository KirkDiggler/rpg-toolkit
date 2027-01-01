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
- The run record for rpg-toolkit#3311 now says the caster's preview reads `CasterTold()` and the record waits on its hard condition (call 22).

## Found

- **The song goes to the bard's whole audience, not only friends.** The rulebook's Detail says "you and friendly creatures who hear", but `song_of_rest` gives to `hearers` with no stance, and `VoiceHearers` names everyone. A monster with a sheet that hears the bard's rest takes a song. It rolls no hit dice, so the song pays nothing and lapses in its hour. Narrowing by stance is the rulebook's to say. Not built.
- **A rester who rests before the bard gets no song from this rest.** Session rests each rester in the order it is given. The song is given in the bard's own rest, so a hearer rested earlier has already rolled. The song then waits on her record for its hour, as Kirk's ideal song does. Session cannot order resters by a status id without putting a rule in the seam, so putting the singer first needs a read from here, or a party-rest entry. This is a question for the lead.
- **The ally's song ending needs its giver handed in.** When a hearer's song ends in her own rest, `releaseReach` tells the bard. Session already passes every sheet of the run as `Others`.

## Evidence

- **Mutants**, each tried and restored, 12 of 12 killed (`-run 'TestSongOfRestSuite|TestShortRestSuite'`):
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
  12. hearers written under another part.
- **Gates:** `go test -race ./...` green, golangci-lint 0 issues, and `go fmt` / `go mod tidy` leave the tree clean.

## What session must do to pass

1. Pass `Voices: scope.enc` (the run's `*encounter.Encounter`, which answers `VoiceHearers` from encounter v0.350.0) in `restOne`'s `ShortRestInput`. Without it, a level-2 bard's rest is refused in words (`ErrUnknownHearers`); every other rest is unchanged.
2. Keep passing every sheet of the run as `Others`, and every sheetless member as `NotHandedIn`, as it does today. A hearer in neither refuses the rest.
3. Rest a singer before her hearers. How session learns who sings is open (see Found).
4. Take the rulebook's words for the `rest_song` row. It is titled Song of Rest and carries the bard as its Giver.
