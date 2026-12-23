# Prototype notes: the effects leaf

The way of working is the skill `prototype`. Read it first, whole:
`rpg-project/.agents/skills/prototype/SKILL.md` (merged in rpg-project#1898).

This file holds only what is particular to this prototype: Kirk's starting
questions and dated facts about what is there today. Then wait for his first
shape.

## Where he wants to start

His questions of 19 December, about the leaf:

> "to me what are the mechanics/effects on an rpg level what shared
> functionality is there? at min that layer is a type or interface. adv
> disadvantage as an idea seems right. how adv or disadv is implemented is very
> rulebook. when implementing dnd5e adv disadv what is helpful. what other
> things like adv are there. abilities are the str, dex etc base across most
> rulebooks? is it a contract or type that is needed? i think the leaf node is
> the most precious and most susceptible to being leaky or try to do too much.
> starting with a simple type there i think makes the most sense to me. that
> type just being used in the implementations helps."

## What is there today (counted on `main` at `c2d6d2664`, code that is not a test)

| Package | Lines | What it exposes | What it imports beyond the standard library |
|---|---|---|---|
| `play/intel` (his reference) | 939 | 8 methods, 2 functions, 18 types | `core` |
| `mechanics/effects/machine` | 1,885 | 7 functions, 42 methods, 33 types | `core`, `events`; it takes a `context.Context` |
| `mechanics/effects` | 3,364 | 12 functions, 75 methods, 72 types | `core`, `events`, `machine`; it takes a `context.Context` |
| `rulebooks/dnd5e/effects` | 4,935 | 18 functions, 3 methods, 43 types | both packages above, and more |

- The repository already states what a leaf is, for `play/*` (root `CLAUDE.md`,
  "How live play is layered"): one concern, depends only on `core`, no
  `context.Context`, returns its results as values and never publishes, never
  interprets what it holds. Neither `mechanics/effects` nor its machine meets
  that today: both import `events` and take a context.
- `mechanics/effects` says of itself: "Package effects is the composer. It
  builds a condition from a recipe by running a machine ... and attaching the
  current state's outputs to the chains". That is how it works, not what an
  effect is in a role-playing game.
- A kind is already a named type: `type KindName string` in
  `mechanics/effects/output.go`, and the field reads `Kind KindName`. What a
  kind carries is not: its fields are raw JSON (`Params`), so the rebuilt
  Dodging writes `json.RawMessage(`{"on":"attack","side":"against_holder"}`)`
  inside a Go literal. About 40 exported struct fields under
  `mechanics/effects` are a bare `string` (a text search, so roughly).
- Advantage is not a type anywhere under `mechanics/effects`. The word is in
  comments only. It exists as a kind in `rulebooks/dnd5e/effects`.
- The leaf carries the rulebook's ideas: an amount may be `by_class_level` or
  `ability_modifier`, and 31 lines under `mechanics/effects` name Rage, class
  level or dnd5e.
- The seams around `rulebooks/dnd5e/conditions`: it asks 64 names of
  `rulebooks/dnd5e/effects`, 33 of `mechanics/effects` and 20 of the machine;
  the resolution asks 67 names of it, the session 10.

## To start

`prototypes/` holds this file and nothing else. A prototype is its own Go
module in its own directory under `prototypes/`, so nothing in the real modules
depends on it.

## Steps so far

- 2026-12-20, `prototypes/effects` (commit bd9ee22c9): the leaf as a tool. A
  `Counter` is a name the rulebook gives a number (str, ac); a `Change` adds an
  amount to one counter; an `Effect` is a name and its changes; `Total` sums
  one counter over the held effects. Imports nothing. The example's made-up
  rulebook reads advantage and disadvantage as "above zero" and cancels them.
  Open: is advantage a counter at all; `Effect.Name` is a bare string.
- 2026-12-19, `prototypes/effects/status`: Kirk's three layers named as
  mechanics/effects -> status/effects -> conditions; conditions are not a
  package, tests compose them. Status first, concrete 5e: Advantage,
  Disadvantage (roll + side), AutoFail (save ability), SpeedZero,
  Incapacitated, AutoCrit (within feet). The example composes paralyzed and
  blinded as `[]any` and asks with type switches in the test. The leaf is
  whatever repeats once more effects are written; `Counter` stays aside as a
  candidate grab-bag leaf, not as what an effect is.
- 2026-12-20, `status`: Kirk picked B (the 5e building blocks of conditions)
  with `status.Effect` over `any`. `Effect` is a closed interface; added
  RollBonus (dice, a bare string for now), AbilityBonus, Resistance,
  SpeedChange, DamageType. Example_barbarian holds rage, bless, giant strength
  and ray of frost. Seen: six query helpers in the test, each a loop with a
  type switch; three are sums, two are any-match, one is cancel. Roll + Side
  repeats in Advantage, Disadvantage, RollBonus. Rage cannot be said yet:
  Advantage has no ability, there is no damage bonus.
- 2026-12-20, `status`: Kirk wanted to see what effects apply to. `Target`
  (Roll, Side, Ability; an empty field means any) with `Covers(roll Target)`;
  the roll being made is itself a Target. Advantage, Disadvantage, AutoFail
  and RollBonus now carry `On Target`; AutoFail lost its own Save field. Rage
  now says advantage on str checks and str saves. Still unsaid: rage's +2
  melee damage (damage is not a d20 roll; melee is not in Target).
- 2026-12-20, `mechanics` + `status`: Kirk chose B (effects are data).
  `mechanics.Target` is `map[Facet]Value` with `Covers`; a missing facet is
  any. 12 lines, imports nothing; its example uses made-up words. `status`
  names seven facets and their values; Ability, Roll and Side are aliases of
  `mechanics.Value`, so the compiler no longer tells a Roll from an Ability.
  `RollBonus` gains a flat Amount; `status.Decode` reads JSON, fails closed on
  an unknown kind or field, and reads only roll_bonus. Example_classes writes
  rage's damage, archery, dueling and sneak attack as JSON. Equality alone is
  wrong twice: dueling with a shield gets nothing (needs "empty or shield"),
  a thrown dagger gets sneak attack twice (finesse and ranged were written as
  two entries; needs "or", and once per turn). Sneak attack's advantage-or-ally
  is not written at all.
- 2026-12-20, `mechanics`: one-of values. The roll being made is now
  `Facts` (map[Facet]Value); an effect's `Target` is map[Facet][]Value, each
  named facet listing the values it accepts; a facet named with no values
  accepts none. JSON writes every target value as a list, one way. Dueling is
  right: shield +2, a second weapon nothing. Correction to the step before:
  one-of values do not fix sneak attack; finesse OR ranged spans two facets,
  so the thrown dagger still gets 1d6 twice. That needs alternatives across
  facets (one effect, several targets), a different shape. 14 lines.
- 2026-12-20, `mechanics`: alternatives. `Targets []Target` covers a roll
  when any one target does, and pays once; an empty list covers nothing, so
  an effect written without `on` applies to nothing (it used to apply to
  everything). Every effect's `On` is `Targets`; JSON "on" is always a list.
  Sneak attack is one entry with two targets (finesse, or ranged): the thrown
  dagger gets 1d6 once. All six class rolls now match 5e. Left from the use
  case: once per turn (a limit on use, not a target) and advantage-or-ally
  (about the situation). Leaf 23 lines, imports only slices.
- 2026-12-20, `status`: sneak attack's whole rule as four flat targets
  (finesse or ranged) x (advantage, or an ally beside the target with no
  disadvantage). Two 5e facets: `mode` (advantage / disadvantage / normal,
  after cancelling; a damage roll carries its attack's) and
  `ally_beside_target` (yes / no). "No disadvantage" is `mode` accepting
  advantage or normal. The leaf did not change. Seven rolls, all right for 5e;
  the expansion costs 4 targets for one rule (2 x 2). Still outside the target:
  once per turn. Open: who computes mode and the ally fact before the damage
  roll's facts are built.
- 2026-12-20, `status`: Kirk's correction: the rule is "another enemy of the
  target", not the attacker's ally; anyone hostile to the target counts. The
  facet is now `enemy_beside_target`. The fact is about the target's enemies,
  so whoever builds it reads hostility from the target's side.
- 2026-12-20, `status` (A of A-then-B): every effect is data. `Decode` routes
  each record by "kind" to a reader for its type (all ten kinds), refusing a
  field the kind does not have; runtime structs carry no JSON tags.
  conditions_test.go holds paralyzed, blinded, rage (all of it), bless, giant
  strength and ray of frost as JSON; the examples load them by name. One-of
  values shrank them: paralyzed's two auto-fails are one (ability str or
  dex), bless is one (attack or save). Found by writing them: a missing field
  decodes to its zero silently (speed_change with no feet is 0; advantage
  with no on applies to nothing); field names match in any case ("Feet" is
  accepted); resistance takes one damage type per entry, so rage needs three;
  holder effects (ability_bonus, speed_change, resistance) have their own
  fields and no target. status.go 149 lines.
- 2026-12-20, `mechanics` + `status`: Kirk's shape: on something, when it
  applies, do something; "on has to be the thing it is on". The leaf now has
  `Subject` (what fired, from the holder's side), `Event` (subject + facts),
  `When` (accepted values per facet), `Target` (map[Subject]When; several
  subjects are alternatives) and `Targets` (alternatives, pay once). 33
  lines, imports only slices. 5e subjects: attack / attacked, damage /
  damaged, save, check. Dealt vs taken is two subjects, Kirk's call, so the
  `side` and `roll` facets are gone. Resistance listens to damaged with
  `type`: rage's three entries are one. The kind and its fields are the "do".
  Still not on anything: ability_bonus, speed_change, speed_zero,
  incapacitated, auto_crit (a number or a state, not an event).
- 2026-12-21, `status`: Kirk: the kind is the do, the on is where. `roll_bonus`
  is `bonus`; a number of the holder's being worked out is an event too, so
  `ability_score` and `speed` are subjects. `ability_bonus` and
  `speed_change` are gone: giant strength is a bonus on ability_score (str),
  ray of frost a bonus of -10 on speed. Ten kinds are eight. Not on anything
  still: speed_zero (a set, not an add), incapacitated, auto_crit.
- 2026-12-21, `status`: Kirk: a kind nothing asks about is a placeholder that
  steers toward early thoughts. `speed_zero`, `incapacitated` and `auto_crit`
  are removed; paralyzed keeps only what an example asks (auto-fail, attacked
  with advantage). Eight kinds are five, every one on an event.
- 2026-12-21, `status`: the questions moved out of the tests into the
  package: `Mode`, `Bonuses`, `Resists`, `AutoFails`. walk_test.go follows one
  attack: a blinded rogue attacks an ogre; the attack's mode is produced and
  then carried on the damage event as a fact, not typed in. Found by walking
  it: one roll is asked of two holders, each from its own side (the rogue's
  effects on `attack`, the ogre's on `attacked`), and cancelling has to see
  both before it answers, so `Mode` takes `Side`s (held + event). Advantage
  and disadvantage are two kinds behind one question. Still typed in by the
  test: `enemy_beside_target`, and copying the weapon's facts onto damage.
- 2026-12-21, `status`: Kirk: advantage and disadvantage are two sides of a
  coin; "a push and a combine rule" is what a kind knowing how to run means.
  Tried it. `advantage` and `disadvantage` are one kind, `mode`, with a
  `toward`. Running split in two: `Pushes[E](sides...)` is the data half
  (which held effects of a kind cover the event), the same for every kind;
  `Cancel` (modes) and `Sum` (bonuses) are the combine half, 5e's own.
  `Effect` is now "something with an on" (all four kinds have one), not a
  marker. Four kinds: mode, bonus, auto_fail, resistance. Resistance and
  auto-fail have no combine rule yet: the examples only ask "is there one".
  Not tried: vulnerability and immunity beside resistance; auto-succeed.
  `toward` accepts any string.
- 2026-12-21, `status`: Kirk: conditions have an internal tracker (rage's
  contact in the round); sneak attack could use one. Tried the smallest
  memory: a fifth kind `remember` (fact, value, on), a `Memory` of facts on
  each `Side` read beside the event's facts, and `Remembered` (last write
  wins, returns a new memory). memory_test.go: a rogue hits twice in a turn
  (1d6, then nothing), turn start forgets, the next hit pays. New subject
  `turn_start`. The leaf did not change. Found: with no starting memory the
  first hit pays nothing (probe, deleted), so remembered facts need declared
  starting values; the remember effect repeats the bonus's whole `when`; the
  fact's name (`sneak_attack_used`) is the content's word, not one status
  names; the caller must ask the bonus before it applies the memory. Not
  tried: rage ending (removing a condition is not a push).
- 2026-12-21, `mechanics` + `status`: Kirk: build the condition store; the
  when can read what is stored; it reads on / when / do; rules compose a
  condition; the leaf may grow while it serves a purpose. Built. The leaf now
  holds the rule shape: `Rule[D]` (On events, When alternatives, Do, Set,
  End), `Condition[D]` (a store and rules) and `Held[D]`; `Fire` returns what
  the rules do, the condition after its sets, and whether it ended, and
  changes nothing. `Target` and `Targets` are gone: "or" is spelled once in
  each place (a list of events, a list of whens). A when is checked against
  the event's facts beside the store as it was before the event, so rule
  order does not decide who applies. `status` is 5e's words, four dos (mode,
  bonus, resistance, auto_fail), `Decode` for one condition, `Of`, `Cancel`,
  `Sum`. `remember`, `Side` and `Pushes` are gone. Set and end are fields of
  the rule, not kinds: the leaf owns the store whole. Every condition is
  rewritten; sneak attack's rule is written once and pays once per turn;
  rage ends on a turn with no attack and no hit. Asking is firing and not
  keeping the result. Leaf 33 -> 72 lines, status 189 -> 169.
- 2026-12-21, `mechanics`: Kirk: a set of an invalid name should return an
  error. `Condition.Check` refuses a rule that sets a name the store does not
  declare; `status.Decode` calls it at load. `Fire` still returns no error.
  A when that reads an undeclared name is not checked: a when reads event
  facts too, and the leaf does not know which names those are.
- 2026-12-21, `mechanics` + `status`: Kirk: sneak attack is a resource that
  refreshes every round; payment is one cost line, before the effect; rage
  has a continuation that an attack or a hit refills. "When we see
  complications in a prototype that probably means structurally something
  needs to shift." Built. The string store, `set` and the rule's `end` are
  gone. A condition is `Resources` (max, have, refresh events) and rules; a
  rule reads on, when, cost, else, do, gain. A rule that cannot pay does
  nothing, or ends the condition when its else is "end". A when reads only
  the event's facts again. `Check` refuses an undeclared resource in a cost
  or gain, an unknown else, and a start outside 0 to max. Sneak attack: one
  rule, no `used` in any row, no turn_start rule. Rage's upkeep: two rules
  and one resource, where it was four rules and two notes. Rules now pay in
  rule order, each from what the ones before left. Leaf 72 -> 128 lines
  (Check is 22 of them), status 169 -> 183.
- 2026-12-21, overview page: redrawn as four drawings in the manner of
  Kirk's "Shape Map Sketch" (boxes are real types with real fields, lines are
  relationships, an example goes through, red is what does not exist). Kirk:
  "I can easily see how things are connected and there is room to annotate."
  Seen by drawing it: the leaf is two clusters, matching and bookkeeping,
  joined only at `Rule`; `Rule.On` and `Resource.Refresh` both listened;
  the whole attack walk is test code; mode is the one loop.
- 2026-12-21, `mechanics`: Kirk: "even leafs can lean on things"; the two
  listeners are what he noticed too. `Resource.Refresh` is gone: a rule is
  the only thing that listens. Sneak attack refills by a rule (on turn_start,
  gain 1; gain stops at Max).
- 2026-12-21, survey: Kirk: think about the effects levels 1 to 3 will want,
  and custom items; see how they fit; review together. survey_test.go writes
  ten more in today's shape with nothing added to either package, and runs
  them: Defense, Shield of Faith, Danger Sense, Hunter's Mark, Colossus
  Slayer, Divine Favor, Dodging, Guiding Bolt's mark, and two items
  (Stormcaller's Ring, Coward's Buckler). Started from the story's own check
  (rpg-project#1859, comment of 17 December). Found by writing them: armor
  class is a new event name and nothing else; ending with no cost can only be
  said as a cost that can never be paid (Dodging); a mark used once stays
  held, spent (Guiding Bolt); the buckler's bonus works only because asking
  spends nothing. Did not fit, by reading, not tried: amounts that are worked
  out (level, ability, proficiency, a resource, a spell slot); the holder
  choosing; someone else's event; resources the creature owns; new kinds
  (critical range, reroll, set, times 0 or 2, auto-crit, auto-succeed);
  things that are not a push (Cunning Action, Second Wind, Action Surge).
- 2026-12-21, survey: Kirk: find a complex thing like sneak attack at levels
  1 to 3, spells and monster actions too, to push the boundaries. Read, not
  built: Hex, Armor of Agathys, the Battle Master's Trip Attack, Mirror
  Image, the zombie's Undead Fortitude. Run: the wolf's Pack Tactics, which
  fits today (one rule; its fact is sneak attack's seen from the other
  side). What the hard ones ask for that the first survey did not show: a do
  aimed at someone else (damage back, a condition given); asking a save as a
  do; an amount or a cost taken from the event; replacing what happened; two
  conditions tied together; a roll inside a rule.
- 2026-12-21, Armor of Agathys built: Kirk picked it, and asked why there is
  no kind "move" for Command or a bard's Dissonant Whispers. Four additions
  to the leaf, each forced by the spell: Event.Numbers (the damage taken);
  Rule.Drain (spend a resource by a number the event carries, or all that is
  left); Rule.Need (must have, does not spend); Resource.WhenEmpty (empty
  ends the condition). Two new kinds in status, deal damage and move. They
  are a second family: mode and bonus answer a question about the event;
  these make something else happen, and the caller carries it out. Fixed on
  the way: Dodging and Guiding Bolt's mark now end by when_empty, the
  buckler uses need. mechanics 158 lines, status 198. Not done: the ward
  does not take anything off the damage (no kind for it); the ward's 5 and
  the cold 5 are fixed, not 5 per slot level; nothing carries out a deal
  damage or a move; "attacker" and "giver" are bare strings nobody resolves.
- 2026-12-21, rename: Kirk: "On the leaf we have Conditions. That should be
  Effects. A condition is a composition of effects." mechanics.Condition is
  now mechanics.Effect, and status.Effect is its alias. Nothing else moved.
  Open, his to say: what a condition is in code. Today every example is one
  effect (rage is one effect of five rules, held together by the resource
  they share), so nothing composes yet.
- 2026-12-21, rename again: Kirk: "Our rules are really the effects. I think
  an effect has a kind and does things. That is what we have for Rules now."
  So mechanics.Rule is now mechanics.Effect, and the thing that holds
  resources and effects is mechanics.Condition again; the data says
  "effects" where it said "rules". A condition is a composition of effects,
  literally: Condition{Resources, Effects}. The entry above is superseded.
  Open: he says an effect "has a kind"; today an effect's do is a list that
  may hold several kinds.
- 2026-12-21, Status: Kirk: "condition is a loaded term"; of the names
  offered, Status resonated: "Burning as a status does a number of things
  including visual effects. It has the resource pool until it ends. The
  rulebook is not set in stone." mechanics.Condition is now mechanics.Status:
  a status is its resources and its effects. Burning written as one and run
  (Example_burning): three turns, 3 fire to the holder each, a new kind
  "show" for what is seen, ends when its turns run out or it is doused.
  Found: emptying a resource outright cannot be said (douse is three effects
  paying 3, 2 and 1); the 5e package is still named status, so its alias
  reads status.Status.
- 2026-12-21, resources: Kirk: "drain: all no good? Would we have fill and
  drain"; "require is a good word. Is this a resource concern? I would hope
  a resource package would simplify this." It is, and it does. New leaf
  prototypes/effects/resources (91 lines): Pool, Resource{Max, Have}, and
  one Change{Require, Drain, Fill}; an Amount is a number, "all", or a named
  number the caller supplies; Pool.Apply returns a new pool and whether what
  was required was there. It knows no events and no endings. mechanics fell
  from 158 to 102 lines: an Effect embeds a Change and Fire asks the pool.
  cost, need and gain are gone: cost is require plus drain, gain is fill.
  "Ends when empty" moved from the resource to the status
  (ends_when_empty), since a pool does not know what ending is. Dousing is
  one effect now (drain all). status 204. The real mechanics/resources has
  Resource (Use, Restore, RestoreToFull), Counter and Pool, mutable and by
  pointer; it has no Change and no named amount.
- 2026-12-21, params: Kirk floated an effect with an input and an options
  list, and a lifecycle set up front; then dropped lifecycle ("a reach") and
  said what he wants is "a way to pass params and have those parameters
  decide what fires". That is what when already does, so the experiment is
  small: Status.Params, facts a status is given with (With), read by every
  when beside the event's facts. Example_params: Armor of Agathys given at
  slot 1 deals 5 cold back, at slot 2 deals 10. Bends: one effect per slot,
  the whole do repeated; the ward is 10 at every slot, because a param
  decides what fires and cannot set a resource's size or an amount; slot 3
  silently does nothing. require is untouched, and he says it is in the way.
- 2026-12-21, holes: Kirk: "I was just thinking configuration driven design
  really. I think we can keep exploring." Tried "the same thing, but
  bigger" as configuration: a status is written with holes ("$ward",
  "$cold", "$rage_damage", "$dice") and status.Give fills them from params
  before Decode. The giver does the arithmetic; the status holds none.
  Example_give: Armor of Agathys at slots 1 to 3 has a ward of 5, 10, 15
  and deals that much cold back; rage given +2, +3, +4; sneak attack given
  2d6. A hole nothing fills is an error. 44 lines in status, nothing in
  either leaf. Bends: a wrong type in a hole gives a Go decoding error, not
  a sentence; nothing says which holes a status has; it is a second way to
  pass params beside Status.Params (facts that decide what fires), and the
  two overlap; a number that changes after the status is given (a level
  gained while raging) is not covered.
- 2026-12-21, must: Kirk: require is in the way; "can we have a parent flag
  or something on a resource that says nothing left you get a typed error
  and if we want it required we just handle that err type". Done. require
  is gone. A resource may be "must": draining more from it than it has
  takes nothing and Pool.Apply returns a *resources.Short; any other
  resource gives what it has. mechanics handles Short by the effect's else
  (skip, or end). Must on: sneak_attack, continuation, colossus slayer's
  use, the ring's charge. Off: Armor of Agathys' ward, turns, marks. One
  status broke and is left showing it: Coward's Buckler ("+2 armor class
  until you attack") needed to have the guard without spending it, and now
  gives +2 after attacking. Also true: forgetting "must" fails open (sneak
  attack on every hit); the flag is on the resource, so one resource cannot
  be drained strictly by one effect and loosely by another.
- 2026-12-21, the amount decides: Kirk: "Oh I like that draining returns
  the thing we check against." Took that as the direction and dropped the
  must flag (my guess at his meaning; he was not asked twice). Draining an
  exact number from a resource with less takes nothing and returns
  *resources.Short; draining "all" or a named number takes what is there.
  No flag to forget. Every status ran unchanged. Coward's Buckler is still
  wrong: it needs when to read what is left in the pool.
- 2026-12-21, the buckler ends: Kirk: "We cannot end the buckler when
  short?" We can, and it is simpler: the bonus is an effect with no drain,
  attacking drains the guard, and the status ends when the guard is empty.
  +2, then +0 after attacking, correctly. No "have it without spending it"
  is needed, so when does not need to read the pool for this. What is left
  over is outside the status: it does not come back next turn, because the
  buckler would have to give it again and nothing gives a status.
- 2026-12-21, apply: Kirk: "Yeah I think Apply(status) is a powerful
  thing." Built: kind "apply" (a status's name, and to whom: "holder" or a
  part the event names); status.Book, statuses by name, whose Give names
  what it gives; Status.Name on the leaf, carried and never read. The thing
  that carries an apply out is test code, a 30-line "table": who holds
  what, fire an event at someone, give each applied status to its target,
  replacing one of the same name. Example_apply: the buckler is an item
  status that gives "guard up" each turn start; attacking ends guard up;
  next turn it is back. The wolf's bite gives its target "prone", and the
  next melee attack on it has advantage; standing ends prone. Decided in
  the table, and Kirk's to check: a status given to someone who holds one
  of that name replaces it. Not there: a save before the apply; params for
  the applied status; who "target" is comes from a map the test types in.
- 2026-12-21, stacks: Kirk: "I could see a use case for letting a status
  stack or not. Probably mostly not but in a different rulebook they might
  wanna go wild." So it is the status's own choice, off unless it says so:
  "stacks": true. The rule moved from the test's table into the leaf as
  Held.Give: a status that does not stack takes the place of one of its
  name. Example: "bleeding" stacks, two cuts deal 1 twice at turn start;
  "guard up" does not, given twice is still +2.
- 2026-12-21, again: Kirk: "Is it only stacks or replaces? Is that more
  like an enum or am I future proofing a future not in our universe?" An
  enum, and not future-proofing: 5e's own rule for the same spell cast
  twice is a third answer (both last, only the most potent counts), and
  "keep the one held and ignore the new" is a fourth (immune to a dragon's
  fear for a day once saved). The bool is now "again": nothing (replace) or
  "stack"; an unknown word is refused at load. The other two are not
  added: no status we have written needs them.
- 2026-12-21, slow and steady, step 1 of 4: Kirk raised saves for half
  damage, step results that affect other statuses, params on apply, and
  concentration's linkage; agreed order: (1) apply passes params, (2) an
  end kind and something a status does when it ends, (3) Bless with
  concentration, (4) a save's result as a fact. Step 1 done: Apply.With
  fills the given status's holes; one field on the kind, one argument in
  the test's table, nothing in either leaf. Example_applyWith: burning has
  holes for its turns and its damage; alchemist's fire gives 2 turns of 1,
  dragon's breath 3 of 5. Found: a hole inside a with is filled when the
  applier itself is given, so a flame tongue given heat 4 passes it
  straight through to the burning it applies, with no code for it. A with
  that leaves a hole empty fails only when the apply is carried out, in
  play, not when the applier is loaded.
- 2026-12-21, findings filed: Kirk: file an issue with what is working in
  this session that the prototype skill does not say; another session will
  update the skill. Filed as rpg-project#1925.
- 2026-12-21, step 2 of 4, endings: a status does something as it ends by
  listening for it: an effect on "ends". Ends is the one subject the leaf
  names. Status.Fire adds those dos when the status ends; Held.End(name)
  ends statuses by name and returns what they did on the way out. New kind
  "end" (a status name, and whose). The test's table now carries out apply
  and end, and what an ended status did, recursively. Example_end: a
  frenzy lasts two turns and leaves exhaustion when it runs out; calmed
  early by a cleric it leaves exhaustion too, through the same effect.
  mechanics 158 lines, status 275. Not handled: a status replaced by
  Held.Give does not say its last word; the table can go round forever;
  end is by name only, so it cannot yet end "the ones this spell gave".
- 2026-12-21, pushed: Kirk: "we can go official push up". Branch
  prototype/effects pushed at c9f3b29f. No pull request opened.
  MAINTENANCE: rpg-project#1925 points at this notes file. It is pinned to
  commit c9f3b29f in a comment there. When this branch merges it is
  deleted: update #1925 to point at prototypes/SESSION.md on main.
- 2026-12-21, step 3 of 4, concentration: Kirk: "I think end can end, apply
  a new status and possibly other things. Yes I am ready to see
  concentration inside our idea here." A spell gives its statuses and
  "concentrating" under one link; concentrating's effect on "ends" ends
  everything on everyone that carries its link. Added: Status.Link on the
  leaf (carried, never read); Apply.Link; End takes a status name, a link,
  or both, and "everyone"; a part of the event can be several creatures
  ("targets"); Held.End takes a match. Decided, because concentration
  needs it: being replaced is an ending, so Held.Give returns what the
  replaced status did on its way out. That is how casting a second
  concentration spell drops the first, with no rule written for it.
  Example_concentration: Bless on two allies; the cleric is hit and holds
  on; hit again and fails, and all three statuses go; Bless again then
  Hex, and the blesses go while the ogre stays hexed. Leaf unchanged in
  size (158). Typed in by the test, not built: the link's value
  ("bless#1"), the save's result as a fact, and the casting itself (the
  spell is given to the caster, fired, and taken away). Consequence to
  check with Kirk: a frenzy given again while one is held now leaves
  exhaustion, because the first one ended.
- 2026-12-21, cleaned: the facts-as-params experiment is gone
  (Status.Params, With, its test); holes do that job. An event or fact name
  the rulebook does not have is refused when a status is read (two lists in
  status; several words have no constant yet). Left as they were:
  resistance and auto_fail, still with no fields and no combine rule.
- 2026-12-21, step 4 of 4, saves that change things: a save is a step. An
  effect asks for one (kind "save": who, ability, DC, and what it is for);
  the table asks the saver's own statuses about the save (mode, bonus,
  auto-fail), rolls, and fires "save_result" back at the status that asked,
  with the facts "save" (passed or failed) and "for"; the asker's other
  effects go on from there by an ordinary when. The saver comes back as a
  part of the event, "saver". Nothing in either leaf. Example_saves: the
  wolf's bite knocks prone only on a failed save; burning hands deals 6 or
  3 by the save, the barbarian's danger sense gives it advantage, and a
  paralyzed ghoul fails on a 19; concentration now asks its own save. The
  table also logs damage, its first carrying out of that kind. Not done:
  "half" is a number the caster gives ($half), not half of what was rolled;
  bonus dice on a save are not rolled (bless's 1d4 is ignored); no ability
  modifier or proficiency; the DC is fixed in the data. The table is 80
  lines of test code and now holds real 5e rules (how a save is resolved).
- 2026-12-21, the exit list. Kirk: "we should make a list for this
  prototype goal. When do we know to start building it in?" Agreed list;
  he said "Your list looks good and we should proceed as you have
  outlined." Rule: build it in when the prototype has stopped teaching us
  about the shape and only teaches us about 5e.
  Shape: (1) the words hold: done. (2) statuses are data: done. (3) they
  compose: done. (4) a step's result feeds the next step: done for saves,
  the attack walk is by hand. (5) a half-spent status saves and loads.
  (6) the holder chooses (Bardic Inspiration, Divine Smite, Trip Attack).
  (7) five statuses the session did not pick fit, or we know why not.
  (8) a whole round with several creatures. (9) the table has a seam.
  Hand-off: (10) against the real mechanics/effects and machine, (11)
  against the real mechanics/resources, (12) the class list sorted.
  Not needed first: combining resistance, vulnerability, immunity; real
  dice, modifiers, DCs; "strongest" and "keep"; carrying out move and show.
  5, 6 and 9 can still change the shape; 7 and 8 are checks.
  DECIDED by Kirk for item 10: "We will be doing a wholesale replace on
  mechanic effects in the D&D 5e effects.status vs status.effects. Either
  way, we're rewriting the whole thing so that'll come in one sweeping
  change." The package name (effects.Status or status.Effects) is open.
- 2026-12-21, exit list item 5, saving: a held status is stored as which
  one it is and where it has got to, not as what it is: status.Data{name,
  link, with, have}. ToData writes it; Book.Load gives the status from the
  book again with the same params and puts each resource back. Follows the
  toolkit's ToData and load-by-ref pattern. Example_saved: Armor of
  Agathys given a ward of 10, hit for 4, stored as 80 bytes, loaded with
  6 of 10, and it goes on correctly; concentrating keeps its link. The
  four words did not change. What it took: the leaf has to remember what a
  status was given with (Status.Given), a third field it carries and
  never reads, after Name and Link. Found: the link is stored twice, as
  the status's link and as the param that fills "$link"; a status that did
  not come from a book has no name and cannot be saved; if the book's
  entry changes between save and load, the status comes back as the new
  entry (a fix reaches held statuses, and a removed resource is an error).
- 2026-12-21, exit list item 6, the holder chooses: it is the save's shape
  again. An effect offers (kind "offer": to whom, and what for); the table
  asks, and fires "choice" back at the status that offered with the facts
  "choice" (yes or no) and "for"; another effect of the same status spends
  and does, on yes. Nothing in either leaf. Example_choice: a Battle
  Master with 2 dice is offered Trip Attack on each weapon hit: yes adds
  1d8, spends a die, and the ogre saves or falls prone; no spends nothing;
  a short rest fills the dice. Bardic Inspiration: the bard spends a use
  to give an ally "inspired" with the die as a param; the ally is offered
  it on a roll and it is gone once used. Also answers "a resource the
  creature owns", in part: a long-lived status holds the pool (the dice,
  the bard's uses), and its effects share it. The table now returns what
  the follow-up events did, so a bonus from a "choice" reaches the roll
  that set it off. Bends: with no dice left the fighter is still offered,
  says yes, and nothing happens, because an offer cannot see the pool
  (the old require question, back); a pool shared by two statuses cannot
  be said (Divine Smite and spells both spend slots); when in the roll an
  offer is made (before or after the die) is the table's business, and the
  table is 98 lines of test code.
- 2026-12-22, when reads the pool: three ideas were put for "an effect
  cannot see its pool" (take and put back; the offer states its cost; when
  reads the pool). Kirk: "I think 2 makes sense but I would like to know
  if when could read a pool could work. I think that could unlock some
  things." Tried: each resource of the status is one more fact for its
  effects' whens, by the resource's name, "empty" or "some". 20 lines in
  the leaf; the rulebook's fact check lets a status's own resource names
  through, and still refuses a typo. Example_pool: Trip Attack is offered
  only with a die left; the buckler works as ONE status again (+2 while
  the guard is there, attacking empties it, turn start fills it), with no
  apply and no ending; every earlier test passes unchanged. Surprise:
  order. A when reads the pool as the effects before it left it, so
  "desperate" (spend a luck on each attack; advantage once luck is empty)
  gets advantage on the attack that spends the last luck, not the one
  after. Reading the pool as it was when the event arrived would give the
  other answer. Also true: there are now two ways to say "only if I have
  it" (a when on the pool, and an exact drain that comes back short), and
  only "empty" and "some" can be asked, not a count (Mirror Image's 3, 2,
  1 images).
- 2026-12-22, two rulings. Kirk agreed a when should see the pool as it
  was when the event arrived ("Ok I agree"), and that an offer stating its
  cost "also has value". Done: Fire works the pool's levels out once,
  before any effect, so the order effects are written in no longer decides
  which apply; "desperate" now has advantage from its third attack, not
  its second. Offer has Costs, what saying yes will spend, shown to
  whoever is asked; it spends nothing itself. Open: the cost is written
  twice, on the offer and as the drain of the effect that answers it, and
  nothing checks they agree.
- 2026-12-22, else is gone. Kirk: "If a when can check the pool so we need
  the other way?" Half of it, no. "else": "end" had one user, rage's
  upkeep; with a when on the pool it is two plain effects (turn_end with
  continuation: spend it; turn_end without: empty "raging", and the status
  ends when raging is empty). Else, Skip and End are removed from the leaf;
  an effect is five fields: on, when, drain, fill, do. A status now ends
  in exactly one way, a resource in ends_when_empty running out (or by
  someone's end). Kept: an exact drain that is short still skips the
  effect, quietly. It is the same check a when could make, but it fails
  closed for whoever forgets the when. Rage costs a second resource for it.
- 2026-12-22, B, a pool two statuses share: it is the step pattern a third
  time. The slots are a status of their own ("spell slots", filled by a
  long rest). Another status does kind "spend" (from which status, which
  resource, how many, what for); the table drains that status's pool and
  fires "spent" (yes or no) back; the asker goes on with an ordinary when.
  Example_sharedPool: a paladin with 2 slots smites (2d8), casts Shield of
  Faith, is then NOT offered a smite (the table reads the offer's stated
  cost across everything held), and a second cast spends nothing and
  gives nothing. Neither leaf changed. Bends: an effect has two ways to
  pay now, drain for its own pool and spend for someone else's, and they
  do not read alike (smite takes three effects where trip attack takes
  two); a when still reads only its own status's pool, so the stated cost
  is what keeps the offer honest; "spend" names the other status by name,
  so the two are coupled by a string. The table is 135 lines and now
  drains pools itself.
- 2026-12-22, one way to pay. Kirk: "Drain could be shorthand for spend
  from my pool. Is there a reason we cannot just use spend? Maybe default
  to same pool?" The reason not to use spend for everything: spend is a
  step (a do, answered by an event), so sneak attack would become two
  effects. The other way round works: drain stays the one way, and an
  effect may say "from": another status the holder has. Its drain, fill
  and when then work on that status's pool; no from means its own. The
  leaf can do this itself because Held already holds all of a creature's
  statuses: the firing loop moved from Status to Held (mechanics 162 to
  189 lines). Gone: the spend kind, the "spent" event, and the table's
  draining and cost checking (table 130 to 98 lines). Divine smite is two
  effects, like trip attack; shield of faith is one. Bends: "from" ties
  two statuses by a name, and nothing checks at load that the other
  status or its resource exists: a missing one means the effect quietly
  does nothing (shown: with the slots taken away, the cast gives nothing);
  a when under "from" skips the fact-name check, so a typo there is not
  caught; with two held statuses of the same name, "from" takes the first.
- 2026-12-22, compile. Kirk: "when we build these we almost want a compile
  on everything that needs to be checked." Built: Book.Compile checks the
  book as a whole, everything one status says about another, and returns
  every problem (103 lines, rulebook only). It finds a from, apply or end
  naming a status not in the book; a drain, fill or when under from naming
  a resource the other does not have; an apply whose with leaves a hole
  empty or fills one that is not there; an offer or save whose answer
  nothing in the same status listens for; an offer whose cost is not what
  the yes drains. Run over the nine books the examples use, it found
  three real things: "wet match" leaves burning's $damage empty (the case
  that used to fail only when carried out), and both offers in the choice
  book stated no cost (fixed). So load has three levels now: one status
  (Decode), one status given (Give, holes), the whole book (Compile).
  What it cannot check, and so is the table's: who "target", "saver" and
  "everyone" are; whether a link's value matches anything; whether a
  chain of applies and ends ever stops; a hole filled with the wrong kind
  of value; a status given from outside the book.
- 2026-12-22, exit list item 9, the table has a seam. The table left the
  tests: status.Table{Book, Holds, Outside, Limit}, one verb, Fire(holder,
  event, parts), 173 lines. Outside is the whole seam, two methods: Roll
  (a d20) and Choose (who, offer). What happened comes back as values
  (Dealt, Saved, Offered), not callbacks: the table takes damage off
  nobody. The tests' table is now a 49-line adapter (lists of rolls and
  answers; formats what happened), and every earlier example passes
  through the real one with its output unchanged. Of the 173 lines, 14
  are 5e (the saving throw); the rest is courier work that knows only the
  step kinds. It refuses, as errors: a status that cannot be given; an end
  naming nothing; a step for a part the event did not name; a save or
  offer with no Outside; more than Limit (100) steps from one event.
  Example_table shows three that Compile passes and only a run can see.
  Found: the old table dropped what a replaced or ended status's last word
  set off from its return (no example read it). Open: after an error,
  what was already changed stays changed (Holds is a map, changed in
  place); "everyone" is everyone the table has heard of; a link's value
  is still made by the caller; the attack walk (item 4) still does not go
  through the table; mode on a save is rolled here but bonus dice are not.
- 2026-12-22, exit list item 8, a whole round (and the rest of item 4).
  Example_round: four creatures, one book of six statuses, every event
  through the Table. The cleric blesses the rogue and fighter under one
  link; the rogue hits the ogre with 1d4 to hit and 1d6 sneak attack; the
  fighter hits, is offered trip attack, the ogre fails its save and is
  prone; the prone ogre attacks the cleric with disadvantage and hits;
  the cleric fails the concentration save and bless leaves everyone; the
  rogue's next attack has advantage on the prone ogre, no bless, and
  sneak attack again. It ran right the first time, with no change to any
  package. Found: an attack is four events at two creatures in a fixed
  order (attack, attacked, roll, damage, damaged), with the mode carried
  from the first pair to the second. That is 25 lines written in the
  example: Table.Fire fires at one holder and nothing in the packages
  knows what an attack is. It is the same kind of thing as the saving
  throw, which is in the Table. Also: the caller still types in the facts
  (enemy_beside_target, reach); bonus dice are listed, not rolled; turn
  order is the example's.
- 2026-12-22, the attack and resolution. Kirk: "attack not having a place
  in here seems like the biggest thing... feels like there is an
  adjustment somewhere that could make it clean", and named dodge (first
  written here with a literal "side": "against_holder", later the paired
  name "attacked"). Two things seen: a happening has two sides and the
  Table fires at one holder (the caller splits and stitches); and an
  attack roll and a save are one procedure. Kirk: "How does resolution
  fit in here? That is the normal roller right?" Looked up
  rulebooks/dnd5e/resolution (66 files, about 11,400 code lines): one
  interaction at a time, everyone passed in, one bus shared; machines for
  strike, save, contest, action, activation, movement, boundary; a machine
  yields Gather (ask and fold), Request (run another machine), Pause,
  Done; the roller is handed in. So the Table is a small stand-in for
  Resolve, and the attack's home is the strike machine. WITHDRAWN: putting
  a d20 test in the Table. KEPT, and stronger: one happening delivered to
  every part, since resolution already asks everyone together. The Table
  should shrink. Kirk: resolution "has went unchecked for a long time. It
  works but I am sure there is room for improvement." Item 10 (reading
  how resolution uses today's effects, noting cleanup candidates) comes
  before any more Table changes.
- 2026-12-22, exit list item 10, resolution read (by a reader agent; five
  of its claims spot-checked against the code, and all five held).
  Resolution reaches today's mechanics/effects only through
  dnd5e/conditions (17 non-test files there import it); the rules of each
  condition are Go code per condition in conditions/: Bless is 17 lines
  of near-data, Sneak Attack is 432 lines of bus handlers with its own
  UsedThisTurn counter. One attack: everyone is attached to one bus, one
  AttackChainEvent for both sides is folded through a staged chain, and
  advantage is "any source" on each side (strike.go:531), as here. Bonus
  dice take a second, value-returning path (DescribeRollContributions).
  Cleanup candidates seen: Sanctuary's rules live in resolution
  (sanctuary.go 173 lines, a special step in strike, a gate in action);
  obey.go hard-codes Prone for Command; two answer paths (chain fold for
  advantage, value call for dice); nine near-identical publish-then-fold
  blocks; seven *_pose.go files, 1,551 lines; long functions (resolveOn
  233 lines). The reader's estimate, a guess: the step driver, costs,
  frames and each machine's flow stay; every fold (about 89 Gather sites),
  attach and teardown, give_status, ended_names and concentration change;
  the Sanctuary and Obey special cases and the dual path go; 30 to 40
  percent of resolution's 11,400 lines touched, with most of the real
  change in conditions/.
- 2026-12-22, the prototype's own resolution. Kirk: "I think in our
  prototype we should have the functionality of resolution we want. We
  will be replacing all the conditions with essentially the book data
  representing them." That overrules the earlier "the Table should
  shrink". Built: package prototypes/effects/resolution; the Table moved
  there out of status. Its verb is Happen(Happening): one thing that
  happens, with its parts, and what each part hears it as (an attack is
  "attack" to the attacker and "attacked" to the target); everyone is
  asked together. One d20 test (ask the happening, cancel the modes, sum
  the bonuses, roll, hold against a number) serves the attack roll and
  the save a status asks for. Strike(attacker, target, facts, armor
  class, damage) is the attack. Fire(holder, event) is Happen with one
  part. The round example's 25-line attack is now one call; every
  example's numbers and results are unchanged (only the wording of roll
  lines changed). Found: attack and attacked are one happening with two
  sides, but damage and damaged are NOT: what the attacker's statuses add
  has to be known before the target hears how much it took, so they are
  two happenings in order. Sizes: resources 98, mechanics 194, status
  358, compile 126, resolution 249. Not in it: resistance applied to
  damage, bonus dice rolled, ability modifiers, costs of actions, pause
  and resume, reactions.
- 2026-12-22, reactions. Kirk agreed reactions were the next thing the
  prototype's resolution should have. Built: a reaction is an offer at a
  point in a happening, paid from a "reactions" status (one reaction,
  filled at turn start) through "from". Shield: Strike now reads the
  target's armor class itself (its sheet's plus what its statuses add on
  "armor_class"), and when a roll hits the target hears "hit" before
  anything else; shield offers there, gives "shielded" (+5 until turn
  start), and Strike reads the armor class again and holds the same roll
  against it. Opportunity attack: a happening "left_reach" heard by the
  creature beside the mover; a new step kind "strike" has the holder
  attack a part, carried out as a strike inside the first. Example_
  reactions: a 15 hits AC 12, shield makes it a miss against 17; the next
  15 misses with no offer (reaction spent, shield still up); a 17 hits;
  the fighter's opportunity attack hits the leaving goblin once and is
  not offered the second time. Neither leaf changed; resolution is 283
  lines. New in the seam: Table.Sheets (armor class, weapon, damage per
  creature), because a status that has its holder attack needs a weapon
  nobody typed in. Bends: Shield costs a reaction AND a spell slot, and
  an effect can pay from only one other status ("from" is one name), so
  the example's shield costs only the reaction; the caller says who is
  "beside" the mover and that reach was left; the offer is answered on
  the spot (no pause and resume); nothing stops a creature reacting to
  its own reaction except the pool.
- 2026-12-22, the door pays. Kirk: "How do we check an action? Seems like
  reaction and action is a similar thing. How do we handle paying an
  action?" Nothing paid an action; a strike was free. The real
  resolution's rule is "the door pays": an interaction carries a Cost,
  charged before its first step, and one that cannot be paid does
  nothing. Built the same: mechanics.Cost is status name -> resource ->
  amount, and Held.Pay takes all of it or none of it (leaf, now 214
  lines). A "turn" status holds an action and a reaction and fills them
  at turn start. Strike has a Cost the attacker pays first; refused, it
  rolls nothing. An offer's Costs is now the payment itself: resolution
  does not ask someone who cannot pay, and takes the cost on a yes; the
  effect that answers yes no longer drains. That settles three open
  things at once: paying from two statuses (Shield costs a reaction from
  "turn" and a slot from "spell slots", all or nothing), the cost written
  twice (it is written once), and offers to someone who cannot pay (the
  when-guards on offers are gone). Example_reactions: the goblin's attack
  costs its action and is refused when spent; the wizard shields once,
  and next time has a reaction but no slot and is not asked. All earlier
  results unchanged except that the fighter with no dice is no longer
  asked. Compile now checks a cost's status and resource names.
  resolution is 303 lines. Left as it was: an effect's own drain, and
  "from", for things that spend without anyone choosing (sneak attack,
  a mark used up); a cast still spends its slot by "from" where it could
  be a cost at the door.
- 2026-12-22, lifecycle rules. Kirk: "I think the lifecycle rules for
  sneak attack and rage could be looked at differently. Maybe we don't
  pay at all. Those payments are a way to end it really right? Could they
  be expressed as a lifecycle rule?" (He raised lifecycle on the 21st and
  it was set aside as a reach; with the examples in hand it fits.) Yes:
  several pools were not payments but memory. Built in the leaf: an
  effect's "once_per" names an event, and the effect does its things at
  most once between one of those events and the next; a status has
  "ends", ways it ends by itself: on these events, when these facts hold,
  and with "unless", only if none of those events was heard since the
  ending last came up. What it remembers is Status.Marks, which the leaf
  reads and keeps, and which is saved. Example_lifecycle, four statuses
  with no pool at all: sneak attack is one effect with once_per
  turn_start (was a pool, a drain and a fill); rage ends on turn_end
  unless attack or damaged (was two pools and three effects); dodging
  ends on turn_start; concentrating ends on a failed concentration save.
  All behave as before, and a used sneak attack saves as a mark and loads
  still used. mechanics is 256 lines. Every earlier example passes
  unchanged; the older books still use pools for these and are not
  converted. Compile now counts an ending as an answer to a save. Still
  real pools: dice, slots, uses, a ward, an action, a count of turns.
- 2026-12-22, the older books converted. Kirk on lifecycle rules: "Yeah
  this feels much better." Converted every memory-only pool in the
  examples: sneak attack and colossus slayer to once_per turn_start; rage
  to ends on turn_end unless attack or damaged; dodging, shielded and
  commanded-to-flee to ends on turn_start; concentrating to ends on a
  failed save; prone to ends on stood_up; guard up and the first
  buckler to ends on attack; guiding bolt's mark to ends on attacked.
  Every result is unchanged; two examples that printed a pool now print
  the mark or nothing. What still ends by an empty pool, all of them a
  real quantity: Armor of Agathys's ward, burning's turns, frenzy's
  rounds, the inspiration die. So ends_when_empty stays, for quantities.
  Pools that remain and never end a status: dice, uses, slots, action,
  reaction, the ring's charge, luck.
- 2026-12-23, pause and resume. Agreed order for what is left: pause and
  resume first, as the one thing that could still change the shape. The
  real resolution freezes each machine's state (a versioned header, six
  kinds of pause, seven *_pose.go files of 1,551 lines). Tried the
  cheaper thing: replay. A call (a happening or a strike) runs on a copy
  of what everyone holds and the copy is kept only if the whole call
  succeeds. Outside.Choose may say "no answer yet"; the call then returns
  a *Paused error (the typed-error pattern again) whose Pause is plain
  data: the call, every die rolled, every answer given, and the question.
  Table.Resume(pause, answer) runs the call again from the unchanged
  state with the same dice and answers, and may pause again.
  Example_pause (resolution's first own test): a fighter's swing pauses
  for the wizard's shield and again for the fighter's trip attack; each
  pause goes through JSON as a server would store it; nothing held
  changes until the last answer, then the action, the die and prone all
  land at once; the same swing with "yes" to shield is a miss. No status,
  effect or kind changed: the shape held. This also closed "a failed
  happening leaves earlier changes behind": nothing is kept on a failure
  now. resolution is 373 lines. Bends: while a call is paused, nothing
  else may change what those creatures hold, or the replay diverges
  (nothing enforces it); a resume redoes all the work before the
  question; what happened before the pause is reported at the pause and
  again at the end.
- 2026-12-23, the wildest spells. Kirk, away from his office: "Let's see
  what are the wikdests spells we can come up with. I would want to find
  something that made a new kind possibly. If we did that and it fit I
  think we can cal this a success." I picked five that each wanted
  something that was not there (they are my picks, not his). All five
  run, in Example_wild, and compile finds nothing wrong with their book.
  Counterspell: a cast is now a call with a point to react at
  (resolution.Cast: the door pays, witnesses hear "cast_seen", then the
  caster hears "cast"); a new kind "cancel" stops it; the stopped spell's
  slot stays spent. This also moved casting to the door. Sanctuary: the
  attacker saves or the attack is stopped before the die, by the same
  "cancel"; it ends on its holder attacking. Mirror Image: a new kind
  "roll", a bare d20 against a number whose result comes back as an
  event; on a pass an image is spent and the hit is cancelled. Warding
  Bond: a "$giver" hole the courier fills with whoever gave the status,
  and a damage amount taken from the event ("amount_from"), so the giver
  takes the same damage. Wild Shape: a new kind "become", an answer to a
  new question "sheet", gives the holder another armor class, weapon and
  damage while held; its hide is a pool that damage drains. Three new
  kinds (cancel, roll, become), and NOTHING changed in either leaf:
  mechanics 256 lines, resources 98, as before; status 410, resolution 466.
  The four words held. Bends: Mirror Image's threshold should depend on
  how many images are left, and a when can ask only empty or some;
  Wild Shape's leftover damage does not carry over to the druid and its
  own hit points are not set aside; "roll" and "save" are nearly one
  kind; "become" keeps the last form if two are held; a status's "to"
  can now be a creature's name as well as a part.
- 2026-12-23, a when can read a count. Kirk: "Not being able to get a
  count: is that for a reason? What are we protecting there?" Nothing: it
  was only the cheapest thing when a when first read the pool. Now a
  resource's name in a when is met by "some", by "empty", or by how much
  there is written as a number ("3"). Mirror Image has its three real
  thresholds (6, 8, 11 for 3, 2, 1 images); the example shows a 7 that
  would have beaten three images failing against two. mechanics is 269
  lines. Still not possible: "at least 2", or comparing two resources.
- 2026-12-23, toward the toolkit. Kirk, on a count in a when: "guessing
  the exact count seems limiting." Exhaustion is the use case (level 3
  and above); an "at least" form is owed. Asked for the plan out of the
  prototype, and decided the saved-data call: "we will be wiping all data
  on the release. We are actually going to move to valkey from redis on
  release so it all goes." So no saved condition is carried over. Found
  while checking the ground: the toolkit already holds rulebooks/dnd5e/
  effects (6,826 lines) and a data-authored half of dnd5e/conditions
  (10,774 lines in all), neither yet compared with the prototype. Three
  readers started on those and on the two real leaves. The prototype has
  never described a status to a player; that is the gap expected.
- 2026-12-23, the reading. Three readers compared the real toolkit with
  the prototype; seven of their claims were spot-checked and held (two
  with a line number a few lines off). Sizes, code lines: mechanics/
  effects 921 plus its machine package 1,196; dnd5e/effects 3,979 (not
  the 6,826 first counted); dnd5e/conditions 10,774, of which 36 named
  conditions written as Go are 6,110. 60 non-test files outside
  conditions import it (resolution 20, session 11, character 8); it has
  119 test files, most pinning bus behaviour and exact reason text.
  rulebooks/dnd5e/status ALREADY EXISTS: it turns an author's status
  effect into the conditions library. Of the 40 named conditions, the
  reader judged about 24 fit as written, the rest do not.
  What the prototype lacks, most likely to add a concept first:
  (1) asking without doing, with three answers (applies, does not,
  depends) and a reason and words for each; a missing fact is "no" in
  the prototype; (2) amounts read live from the holder's sheet (ability
  modifier, class level); holes are fixed when given; (3) a group where
  several are held and only the oldest counts (bless, bane); (4) hearing
  about another creature (ends on the caster's turn; a "given" event the
  receiver can cancel); (5) one giving across several creatures that
  ends when its last recipient is gone; (6) what an observer has seen,
  not the truth; (7) a held status kept as given when the book is
  edited; (8) time outside a fight; (9) an ending's reason. New kinds or
  fields wanted: reroll, a damage factor (immunity, vulnerability), part
  of the attack overridden (martial arts, shillelagh), typed bonus
  damage, dice or a DC taken from the event. Owed fixes: marks are keyed
  by an effect's position; a missing from or a short resource is skipped
  silently at run time. Not modelled at all: a status's display name and
  detail, rules every creature has without holding them, the "cannot"
  and "seen as" queries.
- 2026-12-23, asking without doing (gap 1 of the reading). Kirk: "Yes I
  think we have some good stuff to look into here. You can drive." The
  leaf's one walk over a creature's effects now also records what each
  effect said: applies, does not apply, or depends, with a reason.
  Held.Ask(event) returns those and changes nothing; Fire is the same
  walk, so asking and doing cannot disagree (the real effects package
  states that as a law and keeps it with a shared kind table). A fact the
  caller does not know is the value "unknown"; a when naming it says
  "depends". status.Say gives each kind its words, status.Rows turns
  answers into lines for a player, and resolution.Table.Preview(strike)
  asks both sides about the roll and the damage. Doing is stricter than
  asking: a strike with a fact unknown is refused, naming the status
  that could not answer. Example_preview: with "seen" unknown, the ogre's
  dodging depends, so whether the roll has advantage is unknown, so the
  rogue's sneak attack depends too; after it is used, asking again says
  "already done since the last turn_start". Also here: a count in a when
  takes "3+" (Example_atLeast, exhaustion). mechanics 331 lines,
  resolution 511, say 65. No status, effect or kind changed. Bends: a
  MISSING fact is still "no", where the real code treats it as unknown
  (safer, and it would mean every caller states every fact); reasons are
  sentences made in the leaf, where the real code has reason codes and
  tests pin them; with two alternative whens only the first reason is
  given; endings are not previewed; no display name or detail yet.
- 2026-12-23, amounts read live (gap 2). A bonus may name a number of the
  holder's ("amount_from": "con_mod") or pick its amount or dice by one
  ("by": {"number": "rogue_level", "dice": {"1": "1d6", "3": "2d6"}}).
  The holder's numbers are on its Sheet; resolution lays them under the
  event's numbers as it fires, and status.Fill looks them up, each time.
  A hole is still filled once, when the status is given. Example_live:
  unarmored defense adds con and stops when armor goes on, with no change
  to the status; two-weapon fighting adds the ability modifier; a rogue
  who goes from level 1 to 3 while holding sneak attack rolls 2d6 not
  1d6; rage steps by barbarian level; a sheet with no such number is an
  error naming it. The preview shows the looked-up amount. A damage
  amount taken from the event (warding bond) now goes the same way. Flat
  damage bonuses are now added to the damage dealt (they were dropped).
  The leaf did not change: the event already carried numbers. Bends: the
  sheet's numbers are whatever the caller puts there, so "rogue_level"
  and "con_mod" are a contract with the character that nothing checks
  until the effect fires; compile could check the names against a list.
- 2026-12-23, overlap (gap 3). A third answer to "given again", beside
  replace and stack: "overlap". Each one given is held, and only the one
  given first does anything; when it ends the next takes over; each
  still ends by its own rules. Example_overlap: two clerics bless one
  fighter, the attack adds 1d4 not 2d4, and asking shows the second as
  "does not apply: an earlier blessed already counts"; the first
  cleric's concentration breaks and the second blessing counts. Five
  lines in the leaf. This closes "two Blesses give 2d4", open since the
  concentration step. Open, and Kirk's to rule: first given counts here
  because that is what the real code does today; the 5e text says the
  most potent, or the most recent if they are equal. Not built: a group
  across differently named statuses, which the real code can express.
- 2026-12-23, kept as given (gap 7). Two ways to save a held status now
  sit side by side. ToData saves by name (57 bytes in the example) and
  Load gives it again from the book as the book is now. Book.Keep also
  stores the status as written when it was given (193 bytes), and Load
  then uses that. Example_kept: an author edits "well fed" from +1 to +5;
  the one saved by name is +5 on its next load, the kept one is still
  +1; both remember that today's use is spent. This also takes the sting
  out of marks being keyed by an effect's position: a kept status
  carries the effects those positions refer to. Kirk's to rule: which is
  the default. The real code keeps authored statuses whole, re-checks
  named ones against their definition, and refuses old saves of composed
  ones, so it has all three policies today. A fix to a broken status
  does not reach kept copies.
- 2026-12-23, hearing about another creature (gap 4). Two things a status
  could not hear. Another's turn: Table.Turn(who, at) tells who
  "turn_start" or "turn_end" and everyone else "other_turn_start" or
  "other_turn_end", with the fact "whose"; a when on "whose": "$giver"
  picks the caster's. Being given something: as an apply is carried out
  the receiver first hears "given", with the facts "status" and "giver",
  and a cancel among its answers stops the giving. Example_others:
  guiding bolt's glow counts two of the caster's turn ends and goes, or
  goes on the first attack, which has advantage; poisoned ends on being
  given an antidote; an immune priest refuses a second sanctuary. No
  change to the leaf and no new kind: a hole in a when, a pool, an
  ending, and the cancel from the wild spells. Bends: "the caster's NEXT
  turn" is a pool of 2 drained on each of the caster's turn ends, which
  is right only if it was cast on the caster's own turn; a status with
  no effects or endings ("sanctuary": {}) is allowed and does nothing.
  Sizes now: resources 98, mechanics 336, status 484 plus say 65 and
  compile 154, resolution 570.
- 2026-12-23, two rulings. Kirk on which blessing counts: "The oldest
  blessing applies. You casting bless after me does not mean your dice
  gets used." Overlap stays as built: the first given counts. Kirk on a
  fact nobody states: "I think missing could simply be missing." The
  separate "unknown" value is gone. A when that names a fact the event
  does not carry says "depends: seen is missing"; asking shows it, and
  resolution refuses to carry it out, naming the status that could not
  answer. One example of 36 changed (the preview, which now just leaves
  the fact out); the rest already stated every fact their whens read.
  At the leaf, Held.Fire still skips an effect that depends; refusing is
  resolution's job. Not yet ruled: saved by name or kept as given (Kirk:
  "I don't understand 2").
- 2026-12-23, the game you started is the game you play. Kirk, on a
  status saved by name or kept as given: "What if they removed it? Does
  that remove it for me? In my view, the game you started, the state
  that it was, is the game that you play. If you abandon it and start a
  new one, you get the new one. ... the author may add or remove things
  to kind of rebalance, but we can't guess over how to balance that."
  RULED: a game keeps what it started with. His removal case showed that
  keeping each status whole was the wrong unit: a kept "bless" would
  still fail when it went to give a "blessed" the library had dropped.
  So the per-status copy (Book.Keep, Data.As) is deleted, and the BOOK
  is saved with the game: resolution.Saved is the book, what everyone
  holds by name, and the sheets; Table.Save and resolution.Load.
  Example_game: a game is saved; the author then makes bless 1d6 and
  renames "blessed" out of the library; the saved game loads, the
  fighter still has blessed +1d4, and the cleric can still give the
  removed status to the rogue; a game started today gets the new one.
  A held status stays small (a name and where it has got to), and marks
  keyed by an effect's position are safe, since the effects they refer
  to cannot change within a game. Cost: the book travels with every
  save (194 of 309 bytes here; a real book is far larger, and a store
  could keep one copy per book version and have the game name it).
- 2026-12-23, a correction and seven issues. Kirk: "So bless is a dnd5e
  thing not an encounter thing. I could see a bless rung or something
  and I get what you mean but after this, we will load all the current
  dnd5e conditions in code to be the data that our new system supports."
  So Example_game's "author rebalances bless" mixes two layers: Bless is
  the RULEBOOK's status and ships with the toolkit; an author's status is
  a rune or "well fed". The ruling (a game keeps what it started with)
  stands for authored content; how the rulebook's book and an author's
  sit together in one game is open, and is on the design issue. Parallel
  sessions were asked for; one issue each on rpg-project, every session
  on its own branch cut from prototype/effects, none allowed to change
  the leaves: #1926 the current dnd5e conditions as book data
  (prototype/effects-conditions); #1927 class features and spells of
  levels 1 to 3 (prototype/effects-classes-spells); #1928 monster traits
  and actions (prototype/effects-monsters); #1929 a parity harness in
  its own module (prototype/effects-parity); #1930 what the real
  resolution can drop (reading only); #1931 a tech debt survey of the
  toolkit (reading only); #1932 the design, which needs Kirk and waits
  for the others. This session keeps prototype/effects itself: the
  missing kinds, the remaining gaps, the page.
- 2026-12-23, the last of the leaf, and three kinds. Kirk: "So we should
  be moving out of the prototype right? What do we have left here?" Two
  things that could still touch the leaf, and the kinds the conditions
  session would trip on. All in Example_leftover.
  An ending has a reason. The leaf now reports which statuses ended and
  why (Hear, Leave and Take, beside Fire, End and Give): "emptied", a
  resource it ends without ran out; "rule", one of its own endings came
  up; "ended", something else ended it; "replaced", it was given again.
  The reason is also a fact on the "ends" event, so a status can do
  different things by how it ended. resolution reports each as Ended.
  The last one leaves. When a status that carries a link ends,
  resolution tells everyone still holding that link: "link_ended", with
  how many others still hold it. "concentrating" ends when that is 0. So
  heroism on two creatures ends for the bard when the second one's runs
  out, and not at the first. No new word in the leaf for this: it is an
  event, a fact and an ending.
  Immunity and vulnerability, beside resistance, and all three are now
  APPLIED: the target is asked what it would say to the damage (Ask),
  and then told the amount it takes. Asking without doing is what made
  one event serve as both question and news. This corrected warding
  bond: the bonded squire resists, takes 3 of 6, and the cleric takes 3.
  A save's difficulty can come from the damage (dc, dc_from, dc_half,
  dc_plus): concentration is 10, or half the damage if more. Reroll is
  reported on the hit for whoever rolls the damage dice; the prototype
  rolls none. Damage with no type stated is refused when a status reads
  the type: missing is missing.
  Sizes: resources 98, mechanics 366, status 501 plus say 71 and compile
  154, resolution 656; 37 examples. The prototype is now the bench for
  the book sessions (#1926 to #1928); what is left is design and build.
- 2026-12-23, out of the prototype. Kirk asked whether a state machine
  would have helped. The real code's machines declare "active" 14 times,
  "ended" 11, "waiting" 2 and "counting" 2: nearly all are a status that
  exists and then does not. A stage here is which status is held or how
  much is in a pool; once_per and ends-unless are two-state machines
  with their states hidden. No machine in the leaf; if the book shows
  many staged statuses, stages become a way of writing above it. The
  book sessions were asked to tag STAGED entries. Kirk agreed the design
  (#1932) starts now, alongside the sessions, not after them. The branch
  is the bench, frozen at 35f831ce plus notes. HANDOVER: the overview
  page is the artifact "Effects prototype layers"
  (2928c8c4-a9f5-40de-901f-8258394b7dbd); its generator is now kept at
  prototypes/tools/page/ (gen.py and style.css; run python3 gen.py
  <out>/index.html and update the artifact with the result). Open with
  Kirk: the package names, the rulebook's book beside an author's, a
  frenzy given again leaving exhaustion, parity tests or straight
  replacement.
- 2026-12-23, goal one is the real build. Kirk: "so I think getting this
  prototype implemented properly is goal #1 when we have that there will
  be plenty to do. our modules are tagged so dependencies are stable. I
  think that and maybe a review of tech debt session that can spawn more
  work is better than having multiple sessions playing with a
  prototype." So the bench sessions are HELD until there is a real build
  to write against (#1926 conditions, #1927 classes and spells, #1928
  monsters, #1929 parity; each retitled and commented), and nothing
  waits on them. Going now: the design (#1932), which is the way into
  the build, and the tech debt survey (#1931); the resolution survey
  (#1930) is optional reading. No more work on the prototype itself.
