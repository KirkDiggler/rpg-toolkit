# Statuses

A **status** is anything that changes a creature, or a place, for a while
or until something ends it: a condition of the rules (prone, poisoned), a
spell's lasting effect (Bless, Sanctuary), a feature's running state
(raging), a monster's trait (pack tactics), an author's blessing ("Kathy's
blessing"), a cloud of fog. Every one is the same shape,
`status.Status`, which is `effects.Status[Do]` from
[`mechanics/effects`](../../../mechanics/effects/README.md) with this
rulebook's kinds.

A status is data. It never carries out its own step: the courier asks it
what a roll, a sheet or a giving asks ("does this attack have
advantage?"), it answers, and it says what is to be done (deal damage, end
a link, set its holder down somewhere else). The courier does it.

Every example on this page is compiled and given by
[`readme_test.go`](readme_test.go), which also holds the word table below to
the released one and every link on this page to a file that exists.

## Where a status lives

A game's statuses are two lists, joined by id:

- **The rulebook's**, written in Go: `Rulebook()`, one family per file
  (`rulebook_standard.go`, `rulebook_martial.go`, ...). `RulebookGame()` is
  the rulebook alone, built once.
- **The world's**, written in an author's words: `Game.WithWorld(words)`,
  or `GameInput.World`. An entry is compiled the first time it is asked
  for, so one entry that does not compile fails its own giving and no
  other.

A site names a status by id and owns none. An id the rulebook does not have
is the world's, with no prefix. `CheckAuthored` checks a site's blocks
against the list, and `CheckWorld` checks one entry, both where they are
written.

What a game is asked:

| Door | What it does |
|---|---|
| `Has(id)` | the rulebook's or the list's. A list entry that does not compile is had, so its giving fails loudly |
| `Give(&GiveInput{ID, With})` | fills the status's holes from `With` and returns it, or refuses in words |
| `RefusesGiving(held, id)` | whether a giving is refused before anything is paid: a second giving of a status whose again is `refused`, or a held status that stops it |
| `Load(&LoadInput{Saved})`, `LoadHeld(saved)` | gives a saved status again |
| `Check()` | the whole set: a kind on an event that can never deliver it is refused |

`Give` refuses with one of four errors, each in its own words:
`ErrNotInGame` (no status called that), `ErrBroken` (on the list, does not
compile), `ErrNothingGiven` (a hole only a giving fills was left out),
`ErrCannotRead` (anything else). A word the shape cannot say yet is
`ErrStatusGap` at compile time.

### A held status that cannot play

A saved status whose id is not the rulebook's loads **inert** when it
cannot play: it is held, it answers nothing, and it blocks nobody.
`InertOf` says why, as an `InertReason`:

| Reason | When |
|---|---|
| `gone` | its id is on neither the rulebook nor the list |
| `broken` | its entry is on the list and does not compile |
| `changed` | it compiles, and no longer fits what was saved |
| `clash` | the rulebook now has its name |

`Game.Unknown(saved)` names the gone ids, so a typo in a rulebook id is
loud where it matters.

## Holes, and what a giving fills

A string in a status that starts with `$` is a **hole**: `"$giver"`,
`"$link"`, `"$place"`, `"$type"`. Only a giving fills one, from `With`.
`Give` refuses a giving that leaves one out (`ErrNothingGiven`), naming the
hole. An author never writes a hole: author text that starts with `$` is
refused, and a `$` inside text is text.

The giver's own numbers are holes too, not words: how many rounds a
status the giver gives lasts, how many of the holder's turns, the saving
throw a holder makes to throw it off. `CompileInput.Until` sets them for a
status compiled on its own.

## Writing a status in words

An author picks words from a table and cannot invent one. A site writes
them in YAML; a world's list holds the same words as JSON, and that is what
these examples are.

### Drunk, and the coffee that ends it

<!-- give: drunk -->
<!-- give: coffee -->
```json
{
  "drunk": {
    "name": "Drunk",
    "changes": [{"disadvantage": "saves"}, {"disadvantage": "attacks"}],
    "maintenance": [
      {"ends_on": "rest"},
      {"ends_after_given": {"status": "coffee", "rounds": 4}},
      {"rounds_halve_when_given": "coffee"}
    ],
    "again": "refused",
    "when_refused": "already drunk"
  },
  "coffee": {
    "name": "Coffee",
    "when_given": [{"heal": 1}]
  }
}
```

Drunk gives disadvantage on saving throws and on the holder's attacks. A
rest ends it. Four rounds after its holder is given coffee it ends, and
each coffee halves the rounds it has left. A second giving while it is held
is refused, told as "already drunk".

Coffee holds nothing: it is only what it does when given, so it writes no
maintenance and no again, and every giving heals one hit point.

### Asleep, and Shaken

<!-- give: asleep -->
<!-- give: shaken -->
```json
{
  "asleep": {
    "name": "Asleep",
    "changes": [{"cannot": ["move", "act", "notice", "speak"]}],
    "maintenance": [
      {"ends_on": "rest"},
      {"ends_on": "damaged"},
      {"ends_when_given": "shaken"}
    ],
    "again": "one applies"
  },
  "shaken": {
    "name": "Shaken",
    "changes": [{"disadvantage": "checks"}],
    "maintenance": [{"ends_on": "next turn"}],
    "again": "starts over"
  }
}
```

Asleep takes away moving, acting, noticing and speaking; damage or being
shaken awake ends it. Shaken lasts until its holder's next turn starts, and
a second shake starts it over.

### Kathy's blessing, kept up by its giver

<!-- give: blessing {"link": "kathy-1", "giver": "kathy"} -->
<!-- give: blessing-kept {"link": "kathy-1", "giver": "kathy"} -->
```json
{
  "blessing": {
    "name": "Kathy's blessing",
    "kept_by": "giver",
    "changes": [{"advantage": "saves"}],
    "maintenance": [
      {"ends_on": "rest"},
      {"ends_on": "damaged"},
      {"ends_on": "dropped to zero"}
    ],
    "again": "refused"
  }
}
```

`kept_by: giver` splits the status in two under one link: `blessing` on
each receiver holds the change, and `blessing-kept` on the giver holds the
endings. "Its holder" in each ending is the giver: the blessing ends when
Kathy rests, takes damage or goes down, and the kept record ends itself
when its last receiver has left. `Game.KeptRecordOf("blessing")` names the
record.

### Well fed, with narrowed changes and a save

<!-- give: well_fed -->
```json
{
  "well_fed": {
    "name": "Well fed",
    "changes": [
      {"advantage": "checks", "when": {"ability": "charisma"}},
      {"resistance": ["cold"]},
      {"damage": 1, "when": {"attack": "melee"}},
      {"max_hit_points": 5}
    ],
    "maintenance": [
      {"ends_on": "rest"},
      {"save_when": {"on": "turn ends", "ability": "constitution", "dc": 12, "ends_on": "failure"}}
    ],
    "again": "stacks"
  }
}
```

A `when` narrows the change beside it: advantage only on Charisma checks,
one more damage only on melee attacks. At each of the holder's turn ends it
asks a Constitution saving throw against 12, and a failure ends it. A
second helping is held beside the first, and both count.

A status that reads whether its holder sees the creature a save came from
(the save's `seen` fact, as `danger_sense` does) is refused on a save whose
source creature is off the map, because the sight cannot say: a player sees
`<status> cannot answer "save": seen is missing`, and the save is not made
([Known rough edges](../../../docs/status.md#known-rough-edges)).

### The feast, which moves its guests

<!-- give: feast {"place": "great-hall"} -->
```json
{
  "feast": {
    "name": "The feast",
    "when_given": [
      "fade_out",
      {"words": "You eat until the candles gutter."},
      {"rounds": 60},
      {"heal": 5},
      "relocate",
      "fade_in"
    ]
  }
}
```

The acts run in the order written. `fade_out`, `fade_in` and `relocate` are
written alone, with no value. A `fade_out` is closed by a `fade_in` before
another opens, and words are shown only between them: words written outside
a fade are refused. For `relocate`
the place is the giving's (`With{"place": ...}`), never the
status's, since a world's status names no one site's region. A giving that
names no place is refused.

### Fog, and a fire in the hearth

<!-- give: fog -->
<!-- give: hearth_fire -->
```json
{
  "fog": {
    "name": "Fog",
    "obscures": "heavy",
    "maintenance": [{"ends_on": "doused"}]
  },
  "hearth_fire": {
    "name": "Hearth fire",
    "occupants": {
      "on": ["entered", "turn starts"],
      "damage": {"dice": "1d6", "type": "fire"},
      "save": {"ability": "dexterity", "dc": 13, "success": "half"}
    },
    "maintenance": [{"ends_on": "doused"}]
  }
}
```

A status that writes `occupants` or `obscures` is a place's
(`Game.ForPlaces`): it writes no changes, when_given or kept_by. Fog takes
sight away from whoever looks through it. The hearth hurts whoever enters
it or starts a turn in it, once a turn, and a Dexterity save takes half.

### A mark no player is told of

A status that writes `told: never` is a mark: it changes nothing, and other
statuses ask of it (`when: {target_holds: <id>}`). No sheet lists it and no
words name it. A status whose words name another by its id (`target_holds`,
`ends_when_given`, the halvings, `ends_after_given`'s `status`) is said
with the game's list (`Game.SayGiven`, or `Say` given a `Game`). The
words name a status players are told of by its name, and a quiet one as
"something about the target you are not shown" or "something you are not
shown". `Say` with no game says them with the rulebook's game, which has
no world status, so it names none ("a status this names").

Quiet hides a mark from sheets and words, not from what it does. A status
that asks a quiet mark makes the mark knowable to anyone who sees that
status act and knows its rule. Hunting's +2 shows on the blow, and a
missing +2 says the mark is absent.

## Every word

This table is the released one ([`testdata/released_words.json`](testdata/released_words.json),
built from [`words.go`](words.go)), and the test holds this page to it.

| Where | Word | Takes | What it says |
|---|---|---|---|
| status | `name` | text | the name players see |
| status | `changes` | list | what the status changes |
| status | `maintenance` | list | what ends the status; any one rule ends it |
| status | `when_given` | list | what happens when the status is given |
| again | `again` | one of: `refused`, `starts over`, `stacks`, `one applies` | what a second giving does |
| status | `when_refused` | text | a refused second giving is told: {value} |
| status | `kept_by` | one of: `giver` | who keeps it up |
| status | `told` | one of: `never` | whether players are told of it |
| status | `occupants` | entries | what the place does to whoever is in it |
| status | `obscures` | one of: `heavy`, `light` | the place {value} |
| change | `advantage` | one of: `checks`, `saves`, `attacks`, `attacks against you` | advantage on {value} |
| change | `disadvantage` | one of: `checks`, `saves`, `attacks`, `attacks against you` | disadvantage on {value} |
| change | `resistance` | list of: `acid`, `bludgeoning`, `cold`, `fire`, `force`, `lightning`, `necrotic`, `piercing`, `poison`, `psychic`, `radiant`, `slashing`, `thunder` | resistance to {value} damage |
| change | `damage` | whole number (-1000 to 1000) | {value} to the damage the holder deals |
| change | `max_hit_points` | positive whole number (1 to 1000) | raises the holder's hit point maximum by {value} |
| change | `initiative` | positive whole number (1 to 1000) | adds {value} to the holder's initiative |
| change | `cannot` | list of: `move`, `act`, `notice`, `see`, `speak` | the holder cannot {value} |
| change | `body_does` | text | its body does {value} |
| change | `drawn_on` | text | drawn on it: {value} |
| change | `when` | entries | narrows the change it sits beside |
| when | `ability` | one of: `strength`, `dexterity`, `constitution`, `intelligence`, `wisdom`, `charisma`, `no ability` | only when the ability is {value} |
| when | `attack` | one of: `melee` | only for {value} attacks |
| when | `target_holds` | text | only against a target under {value} |
| maintenance rule | `ends_on` | one of: `run`, `rest`, `fight starts`, `fight ends`, `relocated`, `next turn`, `dropped to zero`, `damaged`, `doused` | ends when {value} |
| maintenance rule | `ends_when_given` | text | ends when its holder is given {value} |
| maintenance rule | `rounds_halve_when_given` | text | each time its holder is given {value}, the rounds it has left are halved, an odd number rounding down, and with one left it ends |
| maintenance rule | `ends_after_given` | entries | ends {rounds} rounds after its holder is given {status} |
| maintenance rule | `concentration` | one of: `strength`, `dexterity`, `constitution`, `intelligence`, `wisdom`, `charisma` | the one keeping it up concentrates; the value is the saving throw it makes when it takes damage |
| maintenance rule | `one_at_a_time` | text | a new giving of the group {value} by the same keeper replaces it |
| maintenance rule | `save_when` | entries | when {on}, it asks its holder for a {ability} saving throw against {dc}, and {ends_on} ends it |
| save when | `on` | one of: `turn ends`, `damaged` | when it asks |
| save when | `ability` | one of: `strength`, `dexterity`, `constitution`, `intelligence`, `wisdom`, `charisma` | the saving throw it asks for |
| save when | `dc` | number or words: `half the damage` | how hard the saving throw is: a number, or half the damage of the hit |
| save when | `ends_on` | one of: `success`, `failure` | which answer ends the status |
| ends after given | `status` | text | the id of the status it waits for |
| ends after given | `rounds` | positive whole number (1 to 1000) | how many rounds of the world pass once it is given |
| when given | `heal` | positive whole number (1 to 1000) | heals the holder by {value} when given |
| when given | `fade_out` | alone | fades the holder's screen to black when given |
| when given | `words` | text | shows the holder the words "{value}" when given |
| when given | `rounds` | positive whole number (1 to 1000) | lets {value} rounds of the world pass when given |
| when given | `relocate` | alone | sets the holder down in the place its giving names when given |
| when given | `fade_in` | alone | fades the holder's screen back in when given |
| occupants | `on` | list of: `entered`, `turn starts` | when {value} |
| occupants | `damage` | entries | deals {dice} {type} damage to whoever is in it, once a turn |
| occupants | `save` | entries | whoever is in it makes a {ability} saving throw against {dc}, and a success takes {success} |
| occupant damage | `dice` | dice | the dice rolled |
| occupant damage | `type` | one of: `acid`, `bludgeoning`, `cold`, `fire`, `force`, `lightning`, `necrotic`, `piercing`, `poison`, `psychic`, `radiant`, `slashing`, `thunder` | {value} damage |
| occupant save | `ability` | one of: `strength`, `dexterity`, `constitution`, `intelligence`, `wisdom`, `charisma` | the saving throw it asks for |
| occupant save | `dc` | number or words | how hard the saving throw is: a number from 1 to 30 |
| occupant save | `success` | one of: `half`, `nothing` | what a success takes |

`HeldBackWords()` lists what sites cannot write yet:
- the `turns` key of `ends_after_given`;
- `turns_halve_when_given`;
- `heal_to: half` on `when_given`. It heals the holder up to half its hit point
  maximum (a shrine that mends to half), as a `heal` step with a `Ceiling`. It
  is held back until resolution carries the heal out by `Heal.Regains`.
- `react` in `cannot` ("cannot take reactions"). It is held back until the
  reaction offers ask `CanReact`.

Each of these is released by deleting its line in `held_back.go`.
`CompileInput.AllowUnreleased` lets the rulebook's own code compile them.

## The four agains

What a second giving of a held status does is one choice per status, the
leaf's ignore, replace, stack and overlap:

| Again | Leaf | A second giving |
|---|---|---|
| `refused` | `effects.Ignore` | is refused in words before anything is paid; `when_refused` says the words |
| `starts over` | `effects.Replace` | ends every copy held and is given again |
| `stacks` | `effects.Stack` | is held beside the first, and both count |
| `one applies` | `effects.Overlap` | is held beside the first, and only the first given counts while it lasts |

## A status written in Go

The rulebook writes its statuses as Go values. This one is compiled in
[`readme_test.go`](readme_test.go) and given there:

```go
var battleFury = status.Status{
	Name:  "battle_fury",
	Title: "Battle fury",
	Again: effects.Replace,
	Ends: []effects.Ending{
		{On: []effects.Subject{status.LongRest}, Why: status.ReasonRested},
	},
	Effects: []status.Effect{{
		Name: "hits harder", On: []effects.Subject{status.Damage},
		When: []effects.When{{status.FacetReach: {status.Melee}}},
		Do:   []status.Do{status.Bonus{Amount: 2}},
	}},
}
```

`On` names the events a status hears or the questions it answers
([`subjects.go`](subjects.go)); `When` reads a fact the event carries;
`Do` is one of this rulebook's kinds ([`kinds.go`](kinds.go)): an answer
such as `Mode`, `Bonus` or `Resistance`, or a step such as `Apply`,
`DealDamage` or `End`. Each kind's godoc is the courier's contract for it.

## What the courier reads

| File | Holds |
|---|---|
| [`game.go`](game.go) | `Game`: the doors above, `Data`, `ToData` |
| [`world.go`](world.go) | the world's list, `CheckWorld`, `CheckAuthored`, inert loading |
| [`compile_status.go`](compile_status.go) | `CompileStatus`, the one compiler of an author's words |
| [`decode.go`](decode.go) | `Decode` and `Encode`: a status as JSON, each do named by `"kind"` |
| [`fill.go`](fill.go), [`template.go`](template.go) | holes, and the numbers filled at fire time |
| [`answers.go`](answers.go) | `Tally`, `ArmorClassOf`, `CritFrom`, `UseOf`, `CannotAny`, `SeenFrom`, `CompelledBy` |
| [`host.go`](host.go) | what a host reads of what a creature holds: `Find`, `ReadSheet`, `ReadLimits`, `View` |
| [`rows.go`](rows.go), [`say.go`](say.go), [`fact_words.go`](fact_words.go) | a status in a player's words: `Rows`, `SayDo`, `SayGiven`, `WhyInWords` |
| [`places.go`](places.go) | a place's statuses and what they veil: `ReadVeils` |
| [`refusal.go`](refusal.go) | `AgainOf`, `RefusesGiving` |
| [`reach.go`](reach.go), [`address.go`](address.go), [`from.go`](from.go) | who a spell reached, a held copy's address, where a giving came from |

## Read the code in this order

1. [`kinds.go`](kinds.go) and [`subjects.go`](subjects.go): the shape's words.
2. [`rulebook_standard.go`](rulebook_standard.go): the conditions of the rules as statuses.
3. [`game.go`](game.go): giving, saving and loading.
4. [`words.go`](words.go) and [`compile_status.go`](compile_status.go): an author's words.
5. [`world.go`](world.go): the world's list and inert loading.
6. [`host.go`](host.go) and [`rows.go`](rows.go): what is read and shown.

## What is not here

- A status never runs its own step and never touches a bus; the courier
  (`rulebooks/dnd5e/resolution`) carries each out.
- Where a place is, and who stands in it, is the encounter's.
- `turns_halve_when_given` is held back and refused as a gap
  (`ErrStatusGap`) until a use case brings a halving amount to the leaf's
  pools.
- There is no conditions package, no part library and no second shape.
  [Statuses](../../../docs/architecture/components/rulebook-dnd5e-status-effects.md)
  draws where a status lives and what a giving is.
