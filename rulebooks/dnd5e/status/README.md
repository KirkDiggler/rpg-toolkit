# Statuses: the way in

A status is a named effect that an author writes and the rules run: "Drunk",
"Asleep", "Kathy's blessing". This package turns the author's words into the
pieces the rules run. This page is the way in: what an author can write, what
each word becomes, how to watch a status happen, and the order to read the code
in. [How it all fits together](../../../docs/architecture/components/rulebook-dnd5e-status-effects.md)
follows one status from its words to its ending and explains every term used
here.

## What a status is

A status is a name and a list of pieces.

- **What it changes while it is held:** advantage or disadvantage on a roll,
  resistance, a bonus to damage, something the holder cannot do. These are the
  status's `changes`.
- **What ends it:** a rest, the end of a fight, being given another status, a
  count of turns, a saving throw. These are its `maintenance`. Any one of them
  ends the status.
- **What it does when it is given:** heal, show words, move the holder. These
  are its `when_given` acts.

An author picks words from a table; an author cannot invent a word. The table
is in [`words.go`](words.go). [`Compile`](compile.go) reads only that table and
returns a library of parts for the conditions package to run.

## Three statuses as an author writes them

A site writes a status in YAML. The tests write the same words as JSON text in
Go constants, which is what `Compile` reads.

### Drunk, with coffee

The story is [`drunk_both_round_counts.txt`](testdata/stories/drunk_both_round_counts.txt);
the words are the constant `drunkBothRounds` in
[`coffee_rounds_stories_test.go`](coffee_rounds_stories_test.go).

```yaml
name: Drunk
changes:
  - disadvantage: saves
  - disadvantage: attacks
maintenance:
  - ends_on: rest
  - ends_after_given: { status: coffee, rounds: 4 }
  - rounds_halve_when_given: coffee
again: ignored
```

| Word | What it compiles to |
|---|---|
| `name` | the name players see, `CompileOutput.Name` |
| `disadvantage: saves` | a `disadvantage` part on the receiver's record: two d20s on saving throws, the lower kept |
| `disadvantage: attacks` | a second `disadvantage` part, on the attacks the holder makes |
| `ends_on: rest` | an `end_on` part on the giving's own record: the giving ends at a rest |
| `ends_after_given: { status: coffee, rounds: 4 }` | an `end_after_given` part: it waits for its holder to be given `coffee`, then asks world time to arm its own count of 4 rounds |
| `rounds_halve_when_given: coffee` | names `coffee` on the giver's `lapse` part: each time its holder is given `coffee`, world time halves the rounds left on the giver's count, rounding down |
| `again: ignored` | `CompileOutput.Again`: a second giving does nothing. No part; whoever gives the status reads it |

The 6 rounds the story gives Drunk are the giver's number, not a word in
Drunk itself; see [The giver's numbers](#the-givers-numbers). The four rounds
started by the coffee are a separate count.

### Asleep, and Shaken

The story is [`asleep_composed.txt`](testdata/stories/asleep_composed.txt); the
words are the constants `asleepComposed` and `shaken` in
[`ends_on_damaged_stories_test.go`](ends_on_damaged_stories_test.go). All four
`cannot` values in the fixture are released.

```yaml
statuses:
  asleep:
    name: Asleep
    changes:
      - cannot: [move, act, notice, speak]
    maintenance:
      - ends_on: rest
      - ends_on: damaged
      - ends_when_given: shaken
    again: ignored
  shaken:
    name: Shaken
    maintenance:
      - ends_on: next turn
```

| Word | What it compiles to |
|---|---|
| `cannot: [move, act, notice, speak]` | one `cannot` part on the receiver's record. The sheet answers, for each of the four, whether it is taken away and by which statuses (`Character.CannotMove`, `CannotAct`, `CannotNotice`, `CannotSpeak`) |
| `ends_on: damaged` | an `end_on` part that reacts to damage that lands on its holder |
| `ends_when_given: shaken` | an `end_when_given` part: it ends when its holder is given a status or condition whose id is `shaken` |
| `ends_on: next turn` (Shaken) | an `end_on` part that ends on its holder's next turn start or on a lapse for the part's own named count |

In a fight, the status ends when the holder's next turn starts. Outside a
fight, the session starts a one-round count on a fresh giving or when the
holder's fight ends before their turn, so the next rise of the world clock ends
it (see [Shaken's named lapse](testdata/stories/next_turn_awaits_its_own_count.txt)).
[Two limits remain](https://github.com/KirkDiggler/rpg-project/issues/1803): a
holder who joins a fight after receiving the status outside can lose it at the
top of the round, and a status that starts over while held waits for a fight.

Shaken has a name and an end and no changes. A status like that is a **mark**: it
is held, it changes nothing, and it can still be waited for by another status.

### Kathy's blessing, kept up by its giver

The story is
[`kathy_keeps_a_blessing_up_for_alice.txt`](testdata/stories/kathy_keeps_a_blessing_up_for_alice.txt);
the words are the constant `keptBlessingDoc` in
[`kept_by_test.go`](kept_by_test.go).

```yaml
name: Kathy's blessing
kept_by: giver
changes:
  - advantage: saves
maintenance:
  - ends_on: rest
  - ends_on: damaged
  - ends_on: dropped to zero
again: ignored
```

| Word | What it compiles to |
|---|---|
| `kept_by: giver` | the definition's coordinator is `user`, so whoever gives the status holds the giving's own record. `Compile` also adds an `until_empty` part to that record, so it ends when its last receiver has left. `CompileOutput.KeptByGiver` is true |
| `advantage: saves` | an `advantage` part on the receiver's record |
| `ends_on: rest`, `damaged`, `dropped to zero` | `end_on` parts on the giving's own record, which the giver holds. "Its holder" in each is the giver: the blessing ends when Kathy rests, takes damage or goes down. It does not end when Alice does |

## Every word, in one table

The table below is built from [`words.go`](words.go) (the `table` variable) and
[`held_back.go`](held_back.go) (the `heldBack` variable). To check it, read
those two files, or call `status.AllWords(&status.WordsInput{})` for the whole
table and `status.HeldBackWords()` for the list of what is held back.
*Released* means a site may write it; *held back* means a site that writes it is
refused (see [Held back from sites](#held-back-from-sites)).

A word's *place* is where it is written. Words written on the status itself are
in `status`; words inside a `changes` entry are in `change`; and so on.

| Word | Place | Becomes | Released |
|---|---|---|---|
| `name` | status | the name players see | released |
| `changes` | status | a list of change words, each one part on the receiver's record | released |
| `maintenance` | status | a list of ending words, each one part on the giving's own record | released |
| `when_given` | status | a list of acts, returned as `CompileOutput.WhenGiven`; no part | released |
| `again` | status | `CompileOutput.Again`; no part | released |
| `kept_by` (value `giver`) | status | coordinator `user` and an `until_empty` part ([`end_parts.go`](../effects/end_parts.go)) | released |
| `advantage`, `disadvantage` (values `checks`, `saves`, `attacks`, `attacks against you`) | change | kind `advantage` or `disadvantage` ([`attach.go`](../effects/attach.go), [`attack_advantage.go`](../effects/attack_advantage.go)) | released |
| `resistance` (a list of damage types) | change | kind `resistance` ([`resistance_part.go`](../effects/resistance_part.go)) | released |
| `damage` (a number) | change | kind `damage_bonus` ([`payload_parts.go`](../effects/payload_parts.go)) | released |
| `max_hit_points` (a number) | change | kind `hit_point_maximum` ([`held_bonus.go`](../effects/held_bonus.go)) | released |
| `initiative` (a number) | change | kind `initiative_bonus` ([`held_bonus.go`](../effects/held_bonus.go)) | released |
| `cannot` values `move`, `act`, `notice`, `speak` | change | kind `cannot` ([`cannot.go`](../effects/cannot.go)) | released |
| `when` (`ability`, `attack`) | change | a guard on the change's part: the change applies only when the roll matches | released |
| `ends_on` values `run`, `rest`, `fight starts`, `fight ends`, `relocated`, `next turn`, `dropped to zero` | maintenance rule | kind `end_on` ([`end_parts.go`](../effects/end_parts.go)) | released |
| `ends_on` value `damaged` | maintenance rule | kind `end_on` on the damage beat | released |
| `ends_when_given` (an id) | maintenance rule | kind `end_when_given` ([`end_parts.go`](../effects/end_parts.go)) | released |
| `ends_after_given` (`status`, `rounds` from 1 to 1000) | maintenance rule | kind `end_after_given` ([`end_after_given_part.go`](../effects/end_after_given_part.go)); waits for the named giving, then asks world time to arm a named round count | released |
| `ends_after_given` (`status`, `turns` from 1 to 1000) | maintenance rule | same kind; counts the holder's turns after the named giving | held back |
| `turns_halve_when_given` (an id) | maintenance rule | names the id on the `duration` part ([`duration_part.go`](../effects/duration_part.go)); no part of its own | held back |
| `rounds_halve_when_given` (an id) | maintenance rule | names the id on the giver's `lapse` part ([`end_parts.go`](../effects/end_parts.go)); asks world time to halve the giver's remaining rounds, rounding down; with no giver's round count it has nothing to halve | released |
| `concentration` (value: one of the six abilities, as `constitution`, `wisdom`) | maintenance rule | kind `concentration` ([`concentration_part.go`](../effects/concentration_part.go)); `constitution` is no parameter, any other ability is the one parameter `ability`; whoever holds the giving's own record concentrates | released |
| `one_at_a_time` (a group name, a short id) | maintenance rule | kind `one_at_a_time` ([`one_at_a_time_part.go`](../effects/one_at_a_time_part.go)), parameter `group`; not an ending; the keeper keeps one giving of the group, and a new one by the same keeper replaces the older | released |
| `save_when` (`on`, `ability`, `dc`, `ends_on`, all written) | maintenance rule | kind `end_on_save` ([`end_on_save_part.go`](../effects/end_on_save_part.go)) with parameters `on` (`turn_end` or `damaged`), `ability`, `dc` (a number, or `dc_from: damage` for 10 or half the damage), `ends_on` (`success` or `failure`); an ending; once per status | released |
| `body_does` (an activity id) | change | kind `seen_as` ([`seen_as.go`](../effects/seen_as.go)), parameter `does`; what its holder's body does, one at a time on a body; the type segment is `activities`; no `when`; once per status | released |
| `drawn_on` (a visual id) | change | kind `seen_as`, parameter `drawn`; what is drawn on its holder's body, stacking with everything else drawn; the type segment is `visuals`; no `when`; each visual once per status | released |
| `heal`, `fade_out`, `words`, `rounds`, `relocate`, `fade_in` | when given | acts in `CompileOutput.WhenGiven`; no part. The resolution runs `heal`; the caller runs the rest | released |

A status writes `name` and then takes one of three shapes:

- **It changes something.** It writes `changes`, and with them `maintenance` and
  `again`. It may also write `when_given`.
- **It is a mark.** It writes `maintenance` and no `changes` and no `when_given`.
  It is held, it changes nothing, and it needs an ending.
- **It holds nothing.** It writes `when_given` and no `changes`. It is only what
  it does when given: it writes no `maintenance` and no `again`, and it compiles
  to its acts and no library.

## The giver's numbers

`CompileInput.Until` carries three numbers that belong to the one who gives a
status, not to the status:

| Field | What it becomes | Part |
|---|---|---|
| `Until.Rounds` | the giving ends when the world says its rounds are up | `lapse` ([`end_parts.go`](../effects/end_parts.go)) |
| `Until.Turns` | the status counts that many of its holder's own turns and ends at the last | `duration` ([`duration_part.go`](../effects/duration_part.go)) |
| `Until.Save` (`Ability`, `DC`) | at the end of each of its holder's turns the holder makes a saving throw; a success ends the status | `end_on_save` ([`end_on_save_part.go`](../effects/end_on_save_part.go)) |

They are fields only a caller sets. An author never writes them in a status, so
they are not words, they are not in the table, and they are not held back. The
session sets `Until.Rounds` from a site's grant and sets neither of the other
two. Each is added to the endings the status writes; whichever comes first ends
it.

## Held back from sites

Two turn forms are built in the rules and not released to sites: the `turns`
key inside `ends_after_given`, and the maintenance word `turns_halve_when_given`.
The list is `heldBack` in [`held_back.go`](held_back.go), and
`status.HeldBackWords()` returns it. `ends_after_given` with `status` and `rounds`,
and `rounds_halve_when_given`, are released in this compiler. The session must
wire the world-time messages before a server uses the release.

`cannot: [act]` is released: [the fight ledger](../character/ledger.go) answers
zero for turn slots and action-banked capacity without spending them, the
[character sheet](../character/action_economy.go) refuses and stops offering
its turn-slot activations, and the [encounter](../encounter/cannotact.go)
refuses unlock, loot, world interaction, and rolled lines.
`cannot: [speak]` is released: the [encounter's line door](../encounter/interaction_hold.go)
refuses a line when its speaker cannot speak or its recipient cannot answer
because it cannot speak.

`cannot: [notice]` is released in this compiler. The character and monster
sheets answer zero from `SightFeet()` and `PassivePerception()` while the
status is held, without changing the ordinary range or score. The
[encounter's spoken-line reader](../encounter/utterance.go) gives a listener
who cannot notice none of the words. The next session slice forwards the
notice fact and asks the creature sheet for passive Perception; sites need a
server pinned to a session with that wiring.

`kept_by: giver` is released in this compiler: the giver holds the giving's
own record with its endings until it ends or the last receiver leaves (see
[the kept-status run record](../knowledge/runs/2026-12-10-a-status-can-be-kept-up-by-its-giver.md)).
The giver must be a member with a sheet, because that sheet holds the record.
The next session slice wires the shared giving and its timer; sites need a
server pinned to a session with that wiring.

**What a site sees.** `status.Words()` lists only released words and values. A
host serves that list to its authoring form (the game server's `GetStatusWords`
does), so a studio offers only those. A site caller leaves `AllowUnreleased`
false; `status.Compile` refuses a held-back word with a sentence such as

```
status: not a status this engine can run: maintenance[1].turns_halve_when_given: "turns_halve_when_given" is built in the rules and not yet released to sites
```

A refusal that lists the words an author may write lists only the released ones.

**Where the check runs.** `checkReleased` in [`held_back.go`](held_back.go) runs
inside `Compile` before any word is turned into a part. `endsAfterGiven` checks
its unit choice before checking the chosen key against the same hold. The
refusals that list words go through the `lex` type in [`words.go`](words.go),
which is the whole table when `AllowUnreleased` is true and the released words
otherwise.

**How a word is released.** Delete its line from `heldBack`. The test that pins
the list exactly (`TestTheHeldBackListIsPinnedExactly` in
[`held_back_test.go`](held_back_test.go)) and the test that compares `Words()`
with the checked-in released table must change with it, so a word cannot be
released by accident. A word added to the table without a decision fails a test
that asks of every word and value whether it is released or held back.

This module's own tests and the story bench set `AllowUnreleased` to true.

## The stories

A **story** is a plain-words record of one status happening. Each story is a text
file in [`testdata/stories/`](testdata/stories/): a title, then one block per
thing that happens ("Alice is given Drunk.", "Alice's turn ends."), each
followed by what every member holds and what ended. A person who has never read
Go can read a story and see what the rules do.

A story is compared whole against its file, so a change in any line fails the
test. The file is the expected result.

**How the bench plays one.** [`story_test.go`](story_test.go) holds the *bench*:
two or three characters on one event bus, the application binding over them, and
the story told so far. A test lists the happenings:

```go
runStory(t, "she_throws_it_off", "Held Fast, given to Alice ...",
    givesSaving("Alice", "Held Fast", heldFastDoc, 0, 0, conSave13),
    benchRolls("Alice", 9, 15),
    turnEndsAsking("Alice"),
    turnEndsAsking("Bob"),
    turnEndsAsking("Alice"),
)
```

The happenings are functions that return a `step`: `gives`, `givesFor`,
`givesSaving`, `givesFrom`, `givesCondition`, `turnEnds`, `turnEndsAsking`,
`turnStarts`, `rests`, `takesDamage`, `hitForNothing`, `fightEnds`, `roundsUp`, `saved`
and `asks`. The bench gives a status and raises its events the way the
resolution does, then prints what each member holds from the rules' own
read-back (`conditions.DescribeCondition`).

**What the bench keeps itself, and says so.** Hit points (`takesDamage` tracks them and
decides when a hit is the last one), the dice a story gives for a saving throw
(`benchRolls`; the bench rolls a bare die and adds nothing), and saving and
loading every sheet together (`saved`). Each of these adds a closing line to the
story saying what the bench did, so a story never claims the rules did what the
bench did.

**Run them.**

```sh
go -C rulebooks/dnd5e test ./status -count=1                      # every test and story
go -C rulebooks/dnd5e test ./status -count=1 -run TestStory       # every story
go -C rulebooks/dnd5e test ./status -count=1 -run TestStoryDrunkBothCoffees
```

**Regenerate one.** Run the same command with `-update`; the bench rewrites the
story file instead of comparing. Read the file and the `git diff` before keeping
it.

```sh
go -C rulebooks/dnd5e test ./status -count=1 -update -run TestStoryDrunkBothCoffees
```

**Six stories to read first, one per use case:**

| Use case | Story |
|---|---|
| Drunk, and coffee | [`drunk_both_coffees.txt`](testdata/stories/drunk_both_coffees.txt) |
| A curse and the one who lifts it | [`curse_lifted_by_blessing.txt`](testdata/stories/curse_lifted_by_blessing.txt) |
| Asleep until damaged or shaken | [`asleep_composed.txt`](testdata/stories/asleep_composed.txt) |
| The rulebook's Poisoned and its cure | [`poisoned_and_its_cure.txt`](testdata/stories/poisoned_and_its_cure.txt) |
| A save at the end of each turn | [`she_throws_it_off.txt`](testdata/stories/she_throws_it_off.txt) |
| A blessing kept up by its giver | [`kathy_keeps_a_blessing_up_for_alice.txt`](testdata/stories/kathy_keeps_a_blessing_up_for_alice.txt) |

## Read the code in this order

Ten stops, from an author's words to a status's ending. Each says what to open,
what to look for, and which story shows it happening.

1. **The words.** Open [`words.go`](words.go) and read the `table` variable: one
   row per word, with where it is written, what it takes and its plain label.
   Then read `heldBack` in [`held_back.go`](held_back.go). Story: any; the first
   lines of each story say the status in the table's labels.
2. **Words to a library.** Open [`compile.go`](compile.go) at `Compile`. Follow
   `(*compiler).status`, then `holds`, then `change` and `rule`, then `library`.
   Look for where each word becomes a part in `c.parts` and where `coordinator`
   is written. Story: [`drunk_both_coffees.txt`](testdata/stories/drunk_both_coffees.txt).
3. **A library to two kinds of record.** Open
   [`../conditions/definition_bind.go`](../conditions/definition_bind.go) at
   `BindDefinition`. Look for `coordinator := in.UserID`, switched to the
   recipient for an ordinary status. That line decides who holds the giving's own
   record. Story: [`kathy_keeps_a_blessing_up_for_alice.txt`](testdata/stories/kathy_keeps_a_blessing_up_for_alice.txt).
4. **A giving on the sheets.** Open
   [`../conditions/application.go`](../conditions/application.go) at
   `PrepareApplication`, `CreateApplication` and `CreateRecipient`, then
   [`../conditions/application_binding.go`](../conditions/application_binding.go)
   at `onRemoved` and `endOwner`. Look for what happens to every record when the
   giving's own record ends. Story:
   [`poisoned_and_its_cure.txt`](testdata/stories/poisoned_and_its_cure.txt).
5. **A part is built.** Open [`../effects/parts.go`](../effects/parts.go) at
   `BindPart` and [`../effects/kinds.go`](../effects/kinds.go) at `kindTable`:
   each kind has one row saying how to validate it, bind it and read its state.
   Story: any.
6. **A part that counts.** Open
   [`../effects/duration_part.go`](../effects/duration_part.go) at
   `bindDurationPart`. Look for the recipe: states, a bag with one key, and
   transitions on the turn-end beat. Story:
   [`coffee_halves_what_is_left.txt`](testdata/stories/coffee_halves_what_is_left.txt).
7. **A part that waits for a giving.** Open
   [`../effects/end_parts.go`](../effects/end_parts.go) at `bindEndWhenGivenPart`
   and [`../effects/vocabulary.go`](../effects/vocabulary.go) at
   `givenAsRecipient`. The guard matches a giving to the recipient, not the
   coordinator's bookkeeping. "Given" means the giving was carried out: a
   first application, a repeat that starts over, or a status that holds
   nothing. An ignored repeat is not a giving. For a giving that attaches
   nothing, the rules subscribe to `ConditionGivenEvent`; the caller that
   carries out the giving must publish it with the recipient and the bare id
   named by the rule. The rules do not publish it themselves.
   Stories: [`an_antidote_that_holds_nothing_still_cures.txt`](testdata/stories/an_antidote_that_holds_nothing_still_cures.txt),
   [`a_second_cup_of_coffee_still_held_halves_again.txt`](testdata/stories/a_second_cup_of_coffee_still_held_halves_again.txt),
   and [`a_keeper_is_not_given_what_she_keeps.txt`](testdata/stories/a_keeper_is_not_given_what_she_keeps.txt).
8. **A part the machine cannot write.** Open
   [`../effects/end_on_save_part.go`](../effects/end_on_save_part.go) at
   `attachEndOnSave`, then
   [`../resolution/boundary_checks.go`](../resolution/boundary_checks.go) at
   `turnEndChecks`. Look for the follow-up a part appends and the real saving
   throw that answers it. Story:
   [`she_throws_it_off.txt`](testdata/stories/she_throws_it_off.txt).
9. **A status says itself.** Open [`../effects/say_part.go`](../effects/say_part.go)
   at `SayPart` and `SayEndReason`, then
   [`../conditions/linked_info.go`](../conditions/linked_info.go) at
   `DescribeCondition`. Look for the `Does`, `Ends` and `Left` fields: the
   words under "holds" in every story. Story: any.
10. **The rulebook's own condition from the same parts.** Open
    [`../conditions/poisoned.go`](../conditions/poisoned.go) at `poisonedParts`.
    Look for three part declarations written in Go: the same kinds an author's
    words become. Story: [`poisoned_and_its_cure.txt`](testdata/stories/poisoned_and_its_cure.txt).

## What is not here

- Session wiring for the released `cannot: [notice]`: the sheets answer
  both sense reads and the encounter gates spoken lines, but forwarding the
  notice fact and using the creature sheet's passive Perception answer are
  session work, not compiler work.
  The released `cannot: [act]` is enforced by the fight ledger, the character
  sheet's turn-slot activation and availability, and the encounter verbs
  [listed above](#held-back-from-sites); it does not itself take away movement,
  the free object interaction, or death saves.
  The released `cannot: [speak]` is enforced at the
  [encounter's line door](#held-back-from-sites), not by the status compiler.
- A site setting a count of turns or a saving throw: the session sets only
  `Until.Rounds`.
- A count of turns on the world's clock or on a table's turns: a turn count
  follows its holder's turn ends, which happen in a fight. A round count is
  different: the keeper of world time counts it, in or out of a fight. For
  `ends_after_given: { status: coffee, rounds: 4 }`, the record sends
  `StatusRoundCountChangedEvent` once on the triggering giving to arm its
  named count; `rounds_halve_when_given` asks to scale only the giver's
  unnamed count. `StatusLapsedEvent` selects the application and count that
  are up. Wiring the round-count messages through the session is separate
  work; until then, the rules accept the round forms but a run does not arm
  or scale a count from them.
- A second giving restarting a count of turns.
- A difficulty an author sets for concentration: it is always 10 or half the
  damage, the higher.
- An ending about the receiver of a status kept up by its giver.
- Anything above the rules reading how a creature is seen: the sheet answers (`Character.SeenAs` and `Monster.SeenAs`: the body does the one thing given last, the earlier one plays again when it ends, and everything drawn is drawn, each once, naming the statuses), and the bench asks it. Carrying it to whoever sees the creature, a list of activities or visuals, and a body's walk are not built.
- Telling a saving throw asked on a hit that is not concentration. The
  resolution rolls it and does what its answer says, and keeps the roll on the
  hit's outcome; nothing tells it to players. A status that a hit's save ends is
  removed and not told either.
- The rulebook's other conditions that have a ref and no behaviour yet (for
  example frightened and incapacitated).
- Releasing the two turn forms to sites.

## The kinds and a game's statuses

This package now also holds what the 5e rulebook brings to the statuses of
`mechanics/effects`, the shape worked out in
[`docs/ideas/statuses-are-data/`](../../../docs/ideas/statuses-are-data/)
(its design and plan). The word compiler above still compiles to the
conditions library; it moves onto these statuses in the plan's task 3.

| File | Holds |
|---|---|
| [`subjects.go`](subjects.go) | the events a status hears and the facts a `when` reads, as typed constants |
| [`kinds.go`](kinds.go) | the kinds a `do` can be: answers (`mode`, `bonus`, `resistance`, `immunity`, `vulnerability`, `auto_fail`, `become`, `reroll`) and steps (`apply`, `end`, `save`, `roll`, `offer`, `strike`, `damage`, `cancel`, `move`, `show`); `Of`, `Cancel`, `Sum`, `Taken` |
| [`decode.go`](decode.go) | `Decode` and `Encode`: a status as the JSON saved with a game, each do named by `"kind"` |
| [`fill.go`](fill.go) | `Fill`: named and stepped amounts at fire time; the `$name` holes filled at a giving |
| [`rows.go`](rows.go) | `Rows` and `SayDo`: answers as lines a player can be shown |
| [`game.go`](game.go) | `Game`: the rulebook's statuses (Go values) and a site's (JSON) joined by id, a site id that is a rulebook id refused; `Check`, the whole-set check; `Give`; `Data`, `ToData` and `Load` |

A status written as a Go value looks like this (the `kinds_go_value_test.go`
suite gives and fires it):

```go
var rage = status.Status{
	Name:  "rage",
	Again: effects.Replace,
	Ends: []effects.Ending{
		{Name: "keeps going", On: []effects.Subject{status.TurnEnd}, Unless: []effects.Subject{status.Attack, status.Damaged}},
	},
	Effects: []status.Effect{{
		Name: "hits harder", On: []effects.Subject{status.Damage},
		When: []effects.When{{status.FacetReach: {status.Melee}, status.FacetAbility: {status.Str}}},
		Do:   []status.Do{status.Bonus{Amount: 2}},
	}},
}
```

### The words the conditions need

| Event | Asked or fired | What answers it |
|-------|----------------|-----------------|
| `can` (fact `what`: move/act/notice/speak/unequip) | asked | `cannot` — read with `CannotAny` |
| `appearance` | asked | `show` with `does` (activity id) or `drawn` (visual id) — read with `SeenFrom` |
| `armor_class` | asked | `base` (a whole formula) then `bonus` — read with `ArmorClassOf` |
| `weapon` (Go: `Wield`) | asked before the attack rolls | `use` (abilities offered, a replacement damage die, magical) — read with `UseOf` |
| `attack` | asked | `crit_range` too — read with `CritFrom` |
| `damaged` (fact `to_zero`) | asked before the damage lands | `leave_at`, or a step whose result returns one while the damage is pending |
| `dropped_to_zero` | fired after the holder fell to 0 | steps, endings |
| `targeted` (facts `attacker`, `harms`) | fired before any roll | steps; a `cancel` from their results loses the attack |
| `sheet` | asked by the turn driver | `compelled` (word, by) — read with `CompelledBy` |
| `rolled` (fact `roll_kind`) | fired after the d20 is seen | `offer`; the `choice` it brings back adds to the pending roll |
| `other_attacked`, `leaving_reach` | fired | `offer`; `cancel` (provokes nothing) |
| `initiative`, `max_hit_points` | asked | `bonus` |
| `fight_start`, `fight_end`, `run_end`, `relocated`, `lapsed` (fact `count`) | fired | steps |

Steps added: `heal`, `pass` (world rounds), `relocate` (to a region), and
`show` with `screen` `fade_out` / `words` / `fade_in`. `bonus` gains
`subtract` (bane's -1d4), `type` (divine favor's radiant), `die_from` with
`count` and `no_crit` (brutal critical), and `at_least` (two-weapon
fighting); `reroll` gains `weapon` (great weapon fighting). `Game.Check` refuses an answer away from its event, a step on a
question, and an answer on `ends`.

### What a status form carries besides its effects

`title` and `detail` are what players are shown (a `Row`'s `Title` falls back
to the id). `fleeting: true` makes a status that is never held: it does its
steps on `taken` and is gone (the castle's "Marched to the cells"). An ending
with `grace` is put off the first time it comes up (rage). `once_per` is an
event or a list of them. A resource may start empty and be filled later
(Drunk's coffee timer). An offer must not cost one of its own
`ends_when_empty` resources: paying the last of it ends the status before it
hears the yes, so such a status drains on its `choice` instead.

### What the courier reads

`RefOf(id)` is the ref a status is named by (`dnd5e:statuses:<id>`);
`CheckID` says whether an id can be one, and `NewGame` refuses a rulebook id
that cannot. `EncodeDos`/`DecodeDos` write down the steps still to carry at
a pause. `damaged` is a question asked per damage component (resistance,
immunity, vulnerability, `leave_at`); `hurt` is heard once per blow and is
where steps and endings on damage go. `declares_attack` comes before the
target's `attacked`, and `attack` only when the attack proceeds. A cost may
name `turn` (`action`, `bonus_action`, `reaction`, `movement`), which no
status holds; `SplitCost` separates it. `FillFor` adds the numbers a status
was given with (they win over the event's). `NewGame` refuses a site id
`CheckID` refuses too.

A `Bonus` with both `by` and `amount_from` is the stepped amount plus the
named number. A resource written `{"from": "turns"}` takes its max and
start from the giving's number. `weapon_die`, `damage` and
`roll` are the numbers the courier supplies (`NumberWeaponDie` and the
rest). An ending's `why` is one of the `Reason*` values: the author words'
reasons as released, plus the old conditions' own. `count` starts a host
round count for the status, whose running out it hears as `lapsed`: "ten
rounds from when it was given". An offer's `says` is the sentence its
chooser reads. A filled hole is held to its fact's values (`Values`); an
unfilled `"$hole"` is let through, so a Go value with one round-trips.

`Rulebook()` is the rulebook's statuses as Go values. Raging is given
with `damage_bonus` and lasts a `count` of ten rounds; improved critical
with `crit_from`; blade ward and commanded with `turn_ends`, which sizes
their `turns`. Guiding bolt, sanctuary and commanded stack, and end on
`given` of their own name by the same giver (`recast`), which is the old
replace-by-caster.

A `damage` step may carry `dice` ("2d8"), rolled by the courier, and
`half`: a save for half damage is two `save_result` effects, the passed
one with `half`. Warding flare and wrath of the storm are given with
`uses`, which sizes their `uses` pool, the uses' one home. `within_30ft` on
`attacked` is the courier's (warding flare's range). A status's own save
reads the holder's current spell save DC from the event's `save_dc`
(`NumberSaveDC`, wrath of the storm); a DC that is another creature's
(sanctuary, the caster's) is given with the status, and the giving's
number wins.

`CompileStatus` turns an author's words into statuses: the same reading
and refusals as `Compile`, which name the first wrong word in order. A
`count` with `halve` halves the running count of its name (the courier's
world time); halved to nothing it lapses at once with `halved` yes.
`rounds_halve_when_given` is that halving on `given`, ending as `given`.
`one_at_a_time` gives the keeper a `group-<name>` status, again replace:
a second of the group by the same keeper ends the first and everything on
its link. A count of turns ends on the turn end that takes the last, with
the word's reason. `turns_halve_when_given` is deferred: held back and
unused, it stays a gap until a use case brings a halving amount to the
leaf's pools. `caster_save_dc` is sanctuary's caster's DC, given only;
a giving that lacks a given-only number its status reads (`caster_save_dc`,
`damage_bonus`, `crit_from`) is refused.

`concentrating` is a rulebook status: one at a time, a save on `hurt`
against 10 or half the damage, ending on a failure, on dropping to zero
and once its link is empty, and ending its link as it goes. The castings
of the concentration spells give it, and `CompileStatus` applies the
rulebook's, never its own. `RulebookGame()` is the rulebook's game built
once; `WithSite` joins a site's statuses to it. A `strike` may carry
`reach` and `opportunity`: the opportunity attack swings melee, as an
opportunity attack.

**Host readers (round 8, C0).** `host.go` is what a host reads of what a
creature holds, without owning a rule. By id, with no game: `Find(saved, id)`
(the first held status with that id; its `Link` and `With` carry the rest,
so it replaces `HoldsRef` and the concentration query), `FreeReactions()`
(`[{ID: "opportunity_attack"}]`) and `StatusNames()` (the rulebook's titles
by id). By the rulebook's questions: `Game.LoadHeld(saved)` loads the held
list, and `ReadSheet(held)` asks `can` (move, act, notice, speak),
`appearance`, `sheet`, `initiative` and `max_hit_points` and returns
`Cannot`, `Seen`, `Compelled`, and the initiative and hit-point bonuses as
`[]Sourced{Status, Title, Amount}`. An answer that depends on a fact is an
error: a sheet question has none to give. An attack on a holder that goes
ahead is heard by it as `attack_proceeds`, after the attacker's `attack`;
guiding bolt spends there, so a warded attack keeps the glow.

## No site statuses (rpg-project#1932)

A game's statuses are the rulebook's and the world's list, nothing else
(the operator's ruling: "there are no site effects anymore, they are all in
the world list. They can be listed in a site but they are owned by the
world"). This supersedes every line above that joins "a site's statuses"
to a game: `GameInput.Site` and `WithSite` are gone, and so is the
`world:` prefix. An id the rulebook does not have is the world's.

- **A world entry whose name the rulebook has** is left out by `NewGame`
  and `WithWorld`, not refused, so a toolkit release that takes a world's
  name stops no game. A held copy loads as the rulebook's status when it
  fits it, and inert with `InertClash` when it does not. `CheckWorld` and
  `CheckAuthored` refuse the clash where the entry is written.
- **Reserved names** stay refused in a world id: `turn`, a `-kept` ending
  and a `group-` start (law 16).
- **Inert loading covers every id that is not the rulebook's**: gone,
  broken, changed or clashing, it goes quiet and blocks nobody. A kept
  record whose entry is gone goes quiet like its receivers, and nothing
  ends.
- **The cost**: an id that is neither the rulebook's nor on the list (a
  rulebook typo, a renamed rulebook status) also loads inert as gone.
  `Game.Unknown(saved)` names such ids; the root's sweeps of what the
  catalog monsters hold and what every spell gives assert it is empty.
- **`CheckAuthored(world, authored)`** is the one check of a site's
  blocks, together: rulebook names refused, one name written two ways
  refused naming both places, a name the world's list writes otherwise
  refused, then the rules' check over the rulebook, the list and the
  blocks. A host's content check and its launch share it.
- **`WithShapes`** joins statuses written in the rules' own shape, for
  code (a kind's test, a rulebook status in the making), never authored
  content. `CompileStatusOutput.Site` is now `.Statuses`.
- **Readers over saved statuses** read an inert one as nothing in their
  game: `Game.ReadLimits` (and so a character's or monster's limits,
  maximum hit points and initiative read in their game) no longer refuses
  a held id the game lacks. Out of play, with no game handed,
  `RulebookLimits` and `RulebookSheet` still fail closed on a status the
  rulebook does not have. `WithShapes` lists the world again as it was
  handed, so a clash survives it either way round.
- **`when_refused`** is an author word beside `again`: the words a refused
  second giving is told in (`"when_refused": "already full"`). Only a
  status whose `again` is `refused` may write it. It compiles to a
  `"refused"` field beside the status's text, where the rulebook's own
  words (`already raging`, `already inspired`) are written too, and
  `Game.RefusesGiving` reads it before its `already holding <title>`
  fallback. A `Status` value does not carry it; `Decode` reads past it.
- **Why a status ended.** A status's own endings already carry their
  reason (`expired` for a count of turns or rounds run out, `consumed`,
  `departed`, `recast`, `members_empty`, the leaf's `emptied` for a pool
  used up, …). What carried none was a status ended through its link: the
  courier ended it as the leaf's `ended`. An `End` step now has a `Why`:
  concentrating's says `concentration_broken`, an author's kept record's
  `let_go`, and a lasting spell's and a group keeper's `as_ended` (the
  reason the keeper itself ended with: `expired`, `rested`,
  `fight_ended`, `replaced`). `End.Reason(ended)` is the value the
  courier passes to `Leave`.
- **Blinded** is a rulebook status (the old conditions named it and built
  nothing). It takes away seeing (`CanSee`, `Cannot{What: [see]}`), a
  thing apart from noticing: `SheetRead.SightFeet` gives a holder that
  cannot see only its blindsight (`WithoutSight`), and one that cannot
  notice at all (asleep, unconscious) zero, blindsight or not.
  `PassivePerception` is zeroed only by not noticing. Blinded's attacks
  have disadvantage and attacks against it advantage; its length is its
  giver's, through the link; again is overlap.
- **`cannot: ["see"]`** is a released author word: an author writes
  blindness, read as blinded's `CanSee` is.
- **A kept record's receivers** end with `as_kept_ended`: as the record
  did when a time or an occasion ended it (`expired`, `rested`,
  `fight_ended`, `fight_started`, `run_ended`, `departed`), and as
  `let_go` when anything else did (a giving that ends it, a replacement,
  an `End`, its keeper damaged or downed). This supersedes the plain
  `let_go` above.
- **Repeat words (rpg-project#1932):** Blade Ward and Vicious Mockery
  overlap and True Strike stacks, so two casters' copies both stand; the
  six fighting styles ignore a second grant, silently (a grant is not a
  chosen door, so it has no refusal words).
- **Guidance and Resistance** are refused a second giving ("already
  guided", "already holding a Resistance die"): the first die and its
  caster's concentration stay. A cast asks `RefusesGiving` of each of
  its effects' statuses against that effect's recipient; the statuses
  in the catalogue that can refuse are guided, resistance and
  sanctuary_immune.
- **Senses** are statuses: `darkvision`, `blindsight`, `blindsight_only`
  (blind beyond its radius: it cannot see, so `SightFeet` answers its
  feet) and `truesight`, each given with its range as `feet`
  (`NumberFeet`, read through `SeesThrough.FeetFrom`). A catalogue
  monster holds the senses its SRD block lists; a character is born
  holding the senses its race's traits list (`races.Trait.Feet`).
  Tremorsense is not a status: it perceives what touches the ground, a
  fact about each creature perceived, which no `SeesThrough` can say.
- **Why, in a player's words.** A row's `Why` is `WhyInWords`: the fact
  the effect turned on (the leaf's `Answer.Facet` and `Answer.Got`)
  through its `FactWords` in `fact_words.go`, one entry per facet: what
  it depends on when the event did not carry the fact ("Depends on
  whether you have advantage"), and what is so when it refused ("The
  attacker is not within 5 feet of the target"). A status's own pool
  says how much is left ("No dice left"). The leaf's text stays where no
  fact decided (an older overlapping status, a spent once-per, a From
  not held) and for an author's value the words do not name.
- **Two voices and the causes.** `WhyInWords(a, holder)` speaks to the
  holder when holder is empty ("You wear no armor") and names it
  otherwise ("Grik wears no armor"): an entry that says you carries
  `Theirs`, the same words with "{holder}". A why no fact decided has
  words by the leaf's `Answer.Because` (overlap, once_per,
  from_not_held, short), both ways; `short` and a pool's own words both
  end in "left".
- **Offers say their die; a bare sighting has words.** An `Offer`'s `Adds`
  is what taking it adds to the roll (dice, a number, or a hole such as
  `$die` the giving fills); `SayDo` shows it beside the label ("offers
  Bardic Inspiration (+1d8): After seeing the roll, ..."). A status seen
  without what it was given with is refused by `Game.Give` wrapping
  `ErrNothingGiven`; its row's Why is `WhyNotGiven(holder)` ("Depends on
  how it was given to you" / "... to Grik").
- **Copies read apart.** `Resistance`, `Immunity` and `Vulnerability` carry
  the `Type` they answer when they answer one (the trait's `$type`, filled
  at the giving; an authored resistance of one type), and `SayDo` names it:
  "no poison damage", "no psychic damage".
- **Wrath of the Storm is asked after the blow.** It hears `Hurt` from a
  blow delivered by an attack roll (`FacetBy` `ByAttackRoll`), not `Hit`:
  at the pause the hit, its damage and the concentration save it set off
  are already told. No rulebook status hears `Hit` now.
- **Two dice for one weapon is a conflict.** `UseOf` takes `[]SourcedUse`
  and returns `(Use, error)`: two sources that set different dice are a
  `*UseConflict` (`ErrUseConflict`) whose words name both ("Martial Arts
  (1d6) and Shillelagh (1d8) set different dice for the same weapon");
  the same die twice folds. Picking a die is a rules call, not the order.
- **A refused giving is told apart.** Every `Game.Give` refusal is
  `ErrNothingGiven` (a hole, a sizing count, a giving-only number or a
  host-read text left out) or `ErrCannotRead` (anything else); each keeps
  its own words. `WhyCannotRead(title, holder)` ("Sanctuary on you cannot
  be read here") and `WhyNoLongerKnown(title, holder)` (an `InertGone`
  status: "coffee on Grik is no longer known") are the rows' sentences.
- **A typed damage answer is titled by its type.** A status titled "Damage
  Immunity", "Damage Resistance" or "Damage Vulnerability" whose damage
  answers all name one type is titled by it at the giving ("Poison
  Immunity"); no type, more than one, or an author's own title stands.
  `Rows`, `ReadWield`, the sheet's sourced numbers and `View` title each
  row by the copy that answered, so two copies of one id read apart.
- **Competing weapon offers fail closed (R22).** Supersedes the dice-only
  conflict above: `UseOf` refuses when two statuses offer different
  abilities or different dice for one weapon ("Martial Arts and Shillelagh
  both change how this weapon attacks; the choice is yours and none was
  made", `ErrUseConflict`). Identical offers fold, and one status's own
  answers still combine. Which offer the swing takes is the player's pick,
  not the rulebook's.
- `Character.SeenAs` and `Monster.SeenAs` are gone: nothing above the rules
  asked a sheet any more. How a status says its holder is seen is
  `conditions.SeenAs` over held conditions, and a status's own answer.
- **The conditions package is deleted.** `Compile` and `CompileOutput` are
  gone with it; `CompileStatus` is the one compiler of an author's words.
  The story files under `testdata/stories/`, the bench in `story_test.go`
  and every test that ran the old runtime (the `*_stories_test.go` files,
  `poisoned_test.go`, `behaviour_test.go`, the world-driven halves of the
  others) went with it; links to them above are history. How a holder is
  seen is a status's own answer: `conditions.SeenAs` is gone too.
- **A moment's rows (`Rows(*RowsInput)`).** The courier hands one holder's
  `Held`, the subjects the moment asked (`Asked`: Attack and Damage for the
  actor, Attacked and Damaged for a target, OtherAttacked for a bystander),
  and each event's `Preview` answers and Gones. Rows come back grouped by
  held status: a row per answer; a `NotBearing` row for each effect that
  answers a question none of the asked subjects reach (Rage's advantage on
  Strength saves on a swing), with no when weighed; and an "ends" row when a
  Gone names the status (Sanctuary on its holder's declared attack, Guiding
  Bolt when the attack goes ahead and spends its use). An applying answer
  that does nothing a player sees (a drain) has no row, and a refused
  alternative has none when a sibling of the same copy applies (Prone's
  beyond-5-feet disadvantage beside its within-5-feet advantage). Each row
  carries an `ID` for its copy's answer (`who:status@link:effect`, or
  `who:status#at:effect` for a copy with no link), the status's `Detail`,
  `To` (what the effect does it to, in words), `Takes` (`now`, or `choice`
  for an offer) and a `Why` on an applying row too: what its when met.
- **A spell remembers who it reached (rpg-project#1932).** Each hold the
  giver keeps under a spell's link (`concentrating`, `spell_lasting`, a kept
  record `<id>-kept`) carries a mark per holder the spell reached:
  `ReachPrefix` and the holder's origin text, `reach member:goblin-1` for a
  creature and `reach place:fog-cloud-3` for a place (Fog Cloud's), the
  place's id verbatim. `AddReach` and `DropReach` are pure functions on a
  status's marks; `ReachOf(st)` reads them back as origins. The courier
  writes, drops and reads them; no effect does. `HoldersNamed(holder,
  saved)` is the address read a host walks a sheet's saved statuses with:
  a giver's hold names its reach, a linked copy given by someone else names
  its giver (the place it came from when its origin is that place, else
  the member), and a status with no link names no one.
- **An unnamed effect's row ID names its index.** `who:status#0:#2` is the
  third effect of an unlinked copy when that effect has no name, so two
  unnamed effects of one copy never share an ID.
- **A row never speaks a number's name.** `RowsInput.Numbers` carries the
  holder's own numbers (ability modifiers, levels); every row's dos are
  filled from them and the status's given numbers (`FillFor`) before they
  are said, so a darkvision row not bearing reads "sees through darkness for
  60 feet" and Rage's "+2". `SayDo` says a do still naming a number it was
  not filled from without that number ("sees through darkness", "a bonus",
  "+2 dice", "holder saves with con"), never "for feet feet".
- **The part vocabulary is gone.** `rulebooks/dnd5e/effects` (parts, their
  kinds, `DescribeMaintenance`, `SeenWords`, `SayEndReason`) is deleted; the
  links into `../effects/` above are history. A cast's maintenance is the
  statuses it gives its caster (`CastProfile.Concentrating`, `Lasting`), and
  `CastFacts.Concentration` says whether it is held by concentration.
  Initiative's Dexterity rule is `InitiativeOf`'s own: the Dexterity
  modifier, under `dnd5e:rules:dexterity-initiative`, when the sheet states
  Dexterity.
- **A row names its giver, and a status that cannot be read has one
  row.** `Row.Giver` is who gave the copy (its `giver`, as `StatusRow.Giver`
  says it), on every row `Rows` makes. `UnreadRow(&UnreadInput{Who, Status,
  Link, At, Title, Why})` is the row for a held copy whose status cannot be
  read (`WhyNoLongerKnown`, `WhyNotGiven`, `WhyCannotRead`): its ID is the
  copy's with `(unread)` for the effect, its State `Depends`, its Takes
  `TakesUnknown` ("unknown"), so no caller composes a row ID or leaves
  Takes empty.
- **A held copy has an address.** `Address{Holder, Status, Link}` names one
  copy on one creature: the bare id, and the link exactly (empty is a copy
  given under none, never a wildcard). `AddressOf(holder, data)` reads it
  off a saved copy. It replaces `events.ConditionAddress`;
  `events.Consequence` names its `Remove` and `Owner` by it.
- **A status is read once, not at every giving.** A game reads each status
  it has written when it gets it: one with no holes is decoded then, and a
  giving or load copies only its own resources and marks and shares what
  the status says; one with holes has the giving's values written over
  them in place and is decoded, without reading the text into a tree and
  writing it out again. Refusals still come from the tree, worded as
  before. `Character.StatusLimits` / `Monster.StatusLimits` read every
  limit in one load, for a caller asking several (`CannotMoveOf` and the
  rest read each from it).
- **An author places fog or fire.** A status an author writes with
  `occupants{on, damage{dice, type}, save{ability, dc, success}}` or
  `obscures: heavy` is a place's (`Game.ForPlaces`): it writes no changes,
  when_given or kept_by, and its maintenance ends it (`ends_on: doused`
  on `Doused`, `ReasonDoused`). `occupants` compiles to the place's
  `Apply` of a marker, `<id>-touched` (`TouchedSuffix`, reserved,
  bookkeeping), to the occupant on `Entered` and on `OccupantTurnStart`
  plus `OccupantRound` (a world round outside a fight; the host lapses
  counts first); the marker deals the dice, or asks the save and deals
  them on a failure and half on a success that takes half, and is held
  until any turn ends or, outside a fight, a world round, so it hurts once
  a turn. Dice are `ShapeDice`. `obscures: light` is held back and a gap:
  what lightly obscured does is not ruled. Every place word is held back
  until the session refuses a place's status given to a creature.
- **The place words are released.** `occupants`, `obscures: heavy` and
  `ends_on: doused` are in `Words` (`obscures: light` stays held back, not
  ruled). A world's list carries a floor's `-touched` marker as the
  entry's own: looked up, checked (`CheckWorld`, `CheckAuthored`) and
  given with it; no world entry may take a marker's name.
- **Thin smoke follows the rulebook** (rpg-project#1932, ruled 2026-12-25).
  `obscures: light` is released: an `Obscures` of `VeilLight`. It takes no
  sight away (`ReadVeils` lists it in `Dimmed`, never `Veiled`); a Wisdom
  (Perception) check that relies on sight, of something in it, is at
  disadvantage (`Veils.NoticeAtDisadvantage`), unless the observer perceives
  it without sight (blindsight's reach, `Veils.Dims`). Darkvision and
  truesight do not counter it: they are about darkness.
- **A notice in thin smoke, active or passive.** `Veils.Notice(*NoticeInput)`
  replaces `Veils.NoticeAtDisadvantage` and answers both forms in one
  `NoticeRead`: a rolled notice is at disadvantage; a passive one (the score
  a sneak's Stealth must beat) is shifted by `PassiveDisadvantage`, the
  rulebook's minus five. `BySight` stays the caller's per approach: the
  rulebook dims only Wisdom (Perception) checks that rely on sight.
- **A spell's lasting is rounds on its caster's clock** (rpg-project#1932,
  2026-12-25). `spell_lasting` starts a `Count` called `lasting` as it is
  taken, its rounds from `NumberRounds` (given-only), and ends expired on
  that count's `Lapsed`: a fight's rounds in a fight, the world's in free
  roam. It no longer counts turn ends and a fight's end no longer ends it;
  a rest and `members_empty` still do, and its ending still ends the whole
  link. True Strike gives no `spell_lasting`: `true_strike` counts its
  caster's two turn ends itself (`turn_ends`, expired at the last) and,
  outside a fight, goes after one round (a one-round `OutsideFight` count).
- **A sheet read out of play follows the sheet's one rule.**
  `Game.ReadSheetOf(saved, facts)` is `RulebookSheet` over a given game: a
  held status that cannot play there loads inert and its row says why
  (`StatusRow.Inert`), so a world status gone from the list never refuses
  the read. `RulebookSheet` is it over `RulebookGame` with the fail-closed
  check first. A character's `HeldStatusView` now reads over the game set by
  `ReadStatusesIn`, as `StatusLimits` and `StatusView` already did, and over
  the rulebook alone (failing closed, `ErrNotInGame`) only when none is set.
- **A roll's source says "status" and carries its origin.** A term a held
  status contributes is of kind `events.DamageSourceStatus` (`"status"`);
  `DamageSourceCondition` and `DamageSourceMonsterTrait` are gone. Its
  `contributions.Source` (`events.RollSource`) keeps `Ref` as the status and
  gains `Origin status.Origin`, what the status's giving recorded it came
  from (`OriginOf(st)`), zero when none. Nothing maps a status to a spell
  or feature, and nothing chooses between the two.
- A held status that stops a giving refuses it before payment.
  `Game.RefusesGiving(held, id)` refuses a giving of `id` when the status's
  again is "refused" and one is held (as before), or when a held status,
  asked `Given` with `FacetStatus` `id` alone, answers a `Stop`, in the
  stopping status's words. `sanctuary_immune` refuses a sanctuary as
  "cannot receive another Sanctuary yet", so a cast at a creature under the
  cooldown is refused whole before anything is paid.
  `features.RefuseHeldStatuses` asks the same rule whether or not the user
  holds the status it gives. `CastProfile.RecipientBlockedBy` and
  `AllowsRecipient` are gone: there is one door. A Stop whose When needs
  the giver does not refuse here, and still stops the giving where it is
  given.
- The root's words for a held status's category say "status": `combat.ACSourceStatus`
  ("status") replaces `ACSourceCondition`, `combat.StageStatuses`
  ("statuses") replaces `StageConditions`, and `dnd5e.EntityTypeCondition`
  is gone, used by nothing.
- A cleric domain's reaction has one count of uses: the "uses" pool of
  the status it holds (`warding_flare`, `wrath_of_the_storm`).
  `Game.UsesOf(held, id)` reads it (left, most, held). A character is no
  longer granted the `resources.WardingFlare`/`WrathOfTheStorm` sheet
  resources; the features' sheet rows keep those keys and read the
  status's pool, which the courier spends and the status's long-rest fill
  refills. A sheet still carrying either resource is refused by the status
  view's owner catalog. Rage, Second Wind, Action Surge, Ki and Bardic
  Inspiration keep their sheet resources: no status of theirs holds uses.
- A giving of a status the game does not have is refused in one form
  everywhere: `Game.RefusesGiving` (and so `features.RefuseHeldStatuses`)
  and `Game.UsesOf` on a status gone from the world's list return the error
  `Game.Give` returns, "no status called … on the world's list", which is
  `ErrNotInGame` to `errors.Is`.
- A status's ref has one home: `refs.Statuses` ("dnd5e:statuses:<id>")
  replaces `refs.Conditions` and `refs.MonsterTraits`, and
  `refs.TypeStatuses` ("statuses") replaces `TypeConditions` and
  `TypeMonsterTraits`. `RefModule` and `RefType` are `refs.Module` and
  `refs.TypeStatuses`, so `RefOf(id)` and `refs.Statuses.X()` are one ref.
  Every entry names a rulebook status (a test holds it); refs naming no
  status are gone: `unarmored_movement`, `linked-effects`, `in_fog`,
  `charmed`, `deafened`, `frightened`, `grappled`, `incapacitated`,
  `invisible`, `paralyzed`, `petrified`, `restrained`, `stunned`,
  `exhaustion`. `combat/actions.ConditionApplication` keeps its
  "dnd5e:conditions:<id>" ref as the one remaining true-condition path;
  nothing in the rulebook declares one.
- The old on-hit condition rider is gone: `combat/actions.ConditionApplication`
  and `AttackProfile.OnHit` (json `on_hit`) are removed, with the
  `OnHitSave`-beside-`OnHit` refusal. A hit gives statuses through
  `OnHitStatuses`, gated by `OnHitSave` (the wolf's prone).
  `features.RefuseHeldStatuses` passes a status the game does not have
  through as it is (`ErrNotInGame`, "no status called … on the world's
  list"); a status that does not read keeps its "cannot tell" words and
  CodeInvalidArgument.
- `contributions.HeldCondition` is `contributions.HeldStatus`, and
  `MemberHeld.Conditions` is `MemberHeld.Statuses`: what a frame lists a
  member holding is its statuses.
- `relocate` is written alone (`- relocate`): it sets the holder down in
  the place its giving names, `With{"place": <region>}` (`PlaceHole`), so
  a world's status names no site's region. A written value
  (`relocate: region-cells`) is refused by the word table; a giving with
  no place, an empty one or one that is not text is refused as
  "<id>: sets its holder down where its giving says, and this giving names
  no place" (`ErrNothingGiven`); `Decode` refuses a relocate to no place.
  Author text that starts with "$" is refused: it would be a hole.
- `combat/actions.CastEffect` gives a status and only a status: its
  condition half (`Ref`, `Parameters`, `CounterpartKey`, `OptionKey`,
  `SaveDCKey`) and `EffectFact.Ref` are removed.
- A world entry that is on the list and does not compile is had
  (`Game.Has`), so a giving of it is made and fails loudly; what it would
  compile to beside itself (its kept record, its marker) is not had, and
  `KeptRecordOf` answers no record. Every door that gives it or asks
  about giving it (`Give`, `RefusesGiving`, `ForPlaces`, `AgainOf`,
  `SayGiven`) refuses with `ErrBroken` in the compiler's words, never
  `ErrNotInGame` and never "nothing to give"; one already held loads
  inert as `broken`. `features.GiveStatus` says "whose entry on the
  world's list does not compile".
