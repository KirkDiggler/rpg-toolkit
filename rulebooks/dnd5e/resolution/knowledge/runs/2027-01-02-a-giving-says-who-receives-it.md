# Run: 2027-01-02: A giving says who receives it

This run covers call 27a x1 on story [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949) (comment 8298218986): a giving can say who receives it. The first condition is "only the giver's allies". Friendly means on the giver's side only, so a neutral is left out. Where sides are not known, only the singer gets it.

The rulebook declared the condition in rpg-toolkit#3330 (rulebook v0.349.6). This is resolution's part, and it touches the `rulebooks/dnd5e/resolution` module only.

## The rule

- `status.Apply.Only` is an `effects.When` over `status.OnlyFacts()`. Today that set is `{recipient_ally: [yes]}`.
- **Resolution answers `recipient_ally` for each recipient**, from the giver's stance toward that recipient. It uses the same read that answers `roller_ally` (`authoritativeStance`, in `bystander.go`):
  - Allied is yes.
  - Neutral, hostile, or no side is no.
  - Unknown is no answer. That happens when no encounter is lent, or when the recipient is not a member.
- **The read is `When.Covers`.** A missing fact is not covered, so a recipient whose side is unknown is left out.
- **The giver always receives what it gives.**
- **`courier.recipients` is the one place a status's giving becomes ids.**
  - It judges the condition per recipient, while the giving still carries it.
  - It reads the rulebook's `Only` map and never writes it.
- **A recipient left out** is given nothing and told nothing, and no count is begun for it. It is reported as an `UnaffectedRecipient`, the giving's twin of a cast's `Unaffected` and `UnaffectedWhy`. It carries the recipient, the status, the giver, the link and why:
  - "not on the giver's side"
  - "its side toward the giver is not known"
- **Fail closed.** A condition naming a fact resolution has no answer for is refused with `ErrBadStep`, in words, before anyone is named. `TestEveryOnlyFactHasAnAnswer` fails when the rulebook adds a fact to `OnlyFacts()` with no entry in `onlyAnswers`.

## Where a giving becomes recipients

- **`courier.give`** is the only path for a status's own Apply step: `courier.step` → `giveOne` → `give` → `recipients`. It now calls `recipients` instead of `resolveTo`.
- **The other `status.Apply{...}` literals** resolution builds come from types that carry no condition. Each names one id, never a part:
  - `courier_kept.go:68` (the kept record, to its keeper);
  - `give_status_statuses.go:279` (one receiver);
  - `cast_status.go:544`, `782`, `903`, `957`;
  - `contest_status.go:142`;
  - `strike_on_hit_status.go:102`, `172`;
  - `effect_give_status.go:113`;
  - `activate_status.go:286`;
  - `obey.go:231`.
- **Those rebuilds carry no `Only`.** Where they are given through `give`, `recipients` names exactly whom `resolveTo` names, as before.
- **`TestEveryGivingExpandsThroughItsCondition`** reads the package's source and fails when:
  - a function that takes a `status.Apply` calls `resolveTo` anywhere but in `recipients`;
  - a rebuilt Apply takes its `To` from another giving's `To`;
  - any code writes a giving's `Only`.

## What sides a short rest knows

`ShortRest` installed no world before: `installTruth(ctx, nil, cast, nil)`.
- **`ShortRestInput.Live`** is new, in the same idea as `CheckInput.Live`. It lends the encounter, installs no room, and is passed through `lentOrNone`.
- With Live lent, players are of `FactionParty` and are Allied to each other. A monster takes its faction's declared stance; a default monster is hostile.
- With nothing lent, every side is unknown, and the song reaches the singer alone.
- **`GivesAtShortRest` reads no side.** It asks only whether a sheet's rest gives to hearers, so it is unchanged.

## What session must do

- **Lend the encounter** to each short rest it stages, as `ShortRestInput.Live`. It is the same loaded encounter it already passes as `Voices`.
  - Without it, a party's song reaches only the bard.
  - The ally, and everyone else, is reported in `ShortRestOutput.Unaffected` with "its side toward the giver is not known".
- **Re-pin `session/song_of_rest_test.go:143–171`** on #3211's branch. The neutral guard does NOT hold the song, and its song ending tells nobody anything. A party member and a friendly NPC do hold it.

## What moved

- **Tests that moved: only the song's.** Each song test that rested a party now lends a camp (the party as players):
  - `TestTheBardsSongEndingLeavesHerAllysSongToPay`
  - `TestAHearerWhoDoesNotRestHasTheSongsHourHandedOut`
  - `TestAPartySortedByTheReadGivesEveryoneTheSong`
  - `TestThePartysListsNetToTheSongsStillHeld`
  - `TestAPartyWithTwoBardsAndListenersNetsToTheSongsStillHeld`: its skeleton guard is now a friend of the party, so its pins stand.
- **Every other giving carries no `Only`.** Those tests pass unchanged.
- **Pins:** rulebook v0.349.4 → v0.349.6 and encounter v0.350.4 → v0.350.5. The whole suite was green on the bump before any change.

## Named, not built

- **A side that changes after the giving.** The recipient keeps the song until its hour runs out or its rest ends.
- **`Unaffected` is carried on `Output`, `CheckOutput`, `DepartOutput` and `LongRestOutput` too**, but only the short rest's is pinned by a test. No shipped giving with `Only` is heard at those doors.
- **A pause.** The left-out list is not frozen across a pause. No giving that pauses carries `Only` today.
- **`Voices` and `Live` are two fields for one encounter.** Folding `Voices` into `Live` (which has `VoiceHearers`) would change `ErrUnknownHearers`' wording for a host, so it is not folded here.
