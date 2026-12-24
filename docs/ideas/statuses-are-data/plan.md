# Statuses are data: plan

## Header

- **Goal and scope:** move the shape proven at `prototypes/effects` into the
  toolkit's packages, then replace the D&D 5e conditions written as Go with
  statuses written as data. Not in scope: `mechanics/resources`, new classes or
  spells, the studio's status editor, any change to the words a site may write.
- **Finish line:** every module below merged and tagged inside-out; the castle
  (`rpg-api/content/the-mad-king.yaml`) plays on the operator's :3030 with its
  statuses unchanged; `rulebooks/dnd5e/conditions`, `rulebooks/dnd5e/effects`
  and the legacy `mechanics/effects` API deleted; `implementation.md` written.
  Operator-owned: the open rows R10 to R12 and every item under Open in
  [design.md](design.md); each merge.
- **Authority:** [design.md](design.md); rulings recorded on
  [rpg-project#1932](https://github.com/KirkDiggler/rpg-project/issues/1932).
- **Constraints:** one nearest-`go.mod` module per pull request; consumers pin
  pushed commits while the wave is built; nothing merges to unblock anything;
  testify suites; every exported name commented.
- **Inspected baseline:** rpg-toolkit `origin/main` on 2026-12-23; the bench at
  `prototype/effects` `cede4ed3`.
- **Open items:** tasks 3 to 6 have their sequence and owners here; their task
  contracts are written when the task before them is pushed, because each
  depends on names the earlier task fixes.

## What was measured

| Fact | Where |
|---|---|
| The new leaf's exported names collide with one legacy name, `Amount` | `mechanics/effects` against `prototypes/effects/mechanics` and `resources` |
| `mechanics/effects/machine` has no `go.mod`; it ships in the `mechanics/effects` module | `mechanics/effects/` |
| `mechanics/effects` is imported by `rulebooks/dnd5e` only (conditions 17 files, effects 24, contributions 1, spells 1) and `examples/items` | `git grep` on `origin/main` |
| `mechanics/resources` is imported by `rulebooks/dnd5e/combat` (class resources) and `examples/items` | same |
| `rulebooks/dnd5e/status` is imported by `resolution`, `session`, `features`, `kits` | same |

Two decisions follow, both inside the design:

- **The new leaf is added beside the legacy API** in the `mechanics/effects`
  module, and the legacy files are deleted by the last task. One module version
  then carries both while `rulebooks/dnd5e` is ported condition by condition
  (law 25 needs old and new to build together).
- **Pools live in `mechanics/effects/pools`**, a package of the same module,
  which keeps the legacy `effects.Amount` and the real `mechanics/resources`
  untouched (law 5).

## Sequence

```mermaid
flowchart LR
    T1["1 leaf<br/>mechanics/effects"] --> T2["2 kinds and the game's statuses<br/>rulebooks/dnd5e"]
    T2 --> T3["3 the words compile to statuses<br/>rulebooks/dnd5e"]
    T2 --> T4["4 conditions become data<br/>rulebooks/dnd5e"]
    T2 --> T5["5 the doors<br/>rulebooks/dnd5e/resolution"]
    T3 --> T6["6 session and encounter"]
    T4 --> T6
    T5 --> T6
    T6 --> T7["7 walk, then delete the legacy<br/>mechanics/effects"]
```

| Task | Module | Delivers | Pull request |
|---|---|---|---|
| 1 | `mechanics/effects` | the leaf and its pools, beside the legacy API | one |
| 2 | `rulebooks/dnd5e` | the kinds, events and facts in `status`; the game's statuses; the whole-set check; say and rows | one |
| 3 | `rulebooks/dnd5e` | `status.Compile` produces statuses; the eight gaps in design's Open that the words need | one or more, after task 2 |
| 4 | `rulebooks/dnd5e` | each of the 36 conditions as data, its assertions ported, its Go deleted | several, in parallel by condition family |
| 5 | `rulebooks/dnd5e/resolution` | the doors raise events and carry out steps; pause and resume; damage as taken | one |
| 6 | `rulebooks/dnd5e/session`, `encounter` | giving, saving and loading on the new shape | one each |
| 7 | `mechanics/effects`, then `rulebooks/dnd5e` | the walk on :3030, then the legacy API and packages deleted | one each |

Development order is 1 to 7 on pushed commits. Merge order is the same,
innermost first, after the walk in task 7; each consumer adopts its provider's
tag before it merges. Tasks 3, 4 and 5 are independent of one another once
task 2 is pushed, and task 4 splits across sessions.

## Task 1: the leaf

**Delivers:** laws 1, 4 to 15, 20; R3, R4, R7, R8.
**Owner:** rpg-toolkit, module `mechanics/effects`.
**Prerequisites:** none.
**Files:**

- create `mechanics/effects/pools/pools.go`, `pools/doc.go`, `pools/pools_test.go`
- create `mechanics/effects/status.go`, `when.go`, `held.go`, `ending.go`, and a
  `_test.go` beside each
- modify `mechanics/effects/doc.go` and `README.md`: say that the package holds
  two APIs for the length of the wave and which one is leaving
- no legacy file changes

**Interfaces** (names as on the bench unless noted):

- `pools.Pool`, `pools.Resource{Max, Have}`, `pools.Amount{N, All, From}`,
  `pools.Change{Drain, Fill}`, `*pools.Short`; `Pool.Apply(change, numbers)
  (Pool, error)` returns a new pool and never changes its receiver.
- `effects.Status[D]`, `effects.Effect[D]`, `effects.When`, `effects.Ending`,
  `effects.Cost`, `effects.Held[D]`, `effects.Event`, `effects.Subject`,
  `effects.Facet`, `effects.Value`, `effects.Facts`.
- `effects.State` with `Applies`, `DoesNotApply`, `Depends`;
  `effects.Answer[D]{Status, Effect, State, Why, Do}`.
- `effects.Gone{Status, Link, Why}`; reasons `Emptied`, `ByRule`, `Ended`,
  `Replaced`.
- `Held.Ask(event) []Answer[D]`; `Held.Hear(event) ([]D, Held[D], []Gone)`;
  `Held.Take(status) ([]D, Held[D], []Gone)`;
  `Held.Leave(match, why) ([]D, Held[D], []Gone)`; `Held.Pay(cost) (Held[D], error)`.
- **Changed from the bench:** `Effect.Name` and `Ending.Name`. `Answer.Effect`
  is the effect's name. Marks are keyed by name ("once <effect>", "kept
  <ending>"). `Status.Check() error` refuses an effect with `once_per` or an
  ending with `unless` that has no name, and two effects or two endings with
  one name.
- **Changed from the bench:** `Again` gains `Ignore`; `Replace` is written
  `"replace"` and the zero value is refused by `Status.Check`.

**Behavior:** as the bench's `mechanics` package at `cede4ed3`, with the two
changes above. A missing fact gives `Depends`; `Hear` never fires such an
effect, and `Ask` is what reports it. Refusing the event is the courier's job
(task 5), which asks before it fires.

**Tests** (testify suites; each bench example becomes a suite method with the
same inputs and the bench's pinned output as its assertions):

- `PoolsSuite`: drain, fill, `all`, a named number, short is typed and leaves
  the pool unchanged, an undeclared pool is refused.
- `WhenSuite`: `some`, `empty`, `"3"`, `"3+"`, alternatives are ors, a missing
  fact is `Depends` and names the fact.
- `HeldSuite`: once per event resets on its named event; all-or-nothing pay;
  `ends_when_empty`; an ending's reason reaches the status's own "ends" effect.
- `AgainSuite`: replace, stack, overlap (the oldest answers, the next takes
  over when it ends), ignore.
- `NamesSuite`: marks survive an effect moving position; `Check` refuses a
  missing or repeated name.
- `AskSuite`: `Ask` leaves pools and marks unchanged; `Ask` and `Hear` agree on
  what applies for the same event.

- [ ] Add the suites; confirm they fail to build before the code exists.
- [ ] Bring the bench code across with the two changes; comment every export.
- [ ] Run the checks below.
- [ ] Update `doc.go` and `README.md`.

**Verification:** from `mechanics/effects`: `gofmt -l .` prints nothing;
`go vet ./...` and `go test -race -count=1 ./...` pass, legacy tests included;
the repository's pre-commit gates in `docs/how-to/run-tests.md` pass.
**Completion evidence:** the draft pull request, its pushed head, and the
command output in its description.

## Task 2: the kinds and a game's statuses

**Delivers:** laws 2, 7, 16 to 18, 21; R6.
**Owner:** rpg-toolkit, module `rulebooks/dnd5e`, package `status`.
**Prerequisites:** task 1 pushed; `go get
github.com/KirkDiggler/rpg-toolkit/mechanics/effects@<task 1 head>`.
**Files:** new files in `rulebooks/dnd5e/status` beside the existing compiler
(`kinds.go`, `subjects.go`, `game.go`, `fill.go`, `rows.go` and tests). The
existing `compile.go`, `words.go`, `say.go` and `held_back.go` are not changed
by this task. If a new name collides with an existing export, the new name
yields.
**Interfaces:** the bench's `status` package at `cede4ed3`: the kinds (`mode`,
`bonus`, `resistance`, `immunity`, `vulnerability`, `auto_fail`, `become`,
`reroll`, `apply`, `end`, `save`, `roll`, `offer`, `strike`, `damage`,
`cancel`), subjects and facets as typed constants, `Fill`, `Taken`, `Rows`,
holes filled at a giving. The bench's `Book` becomes the game's statuses: a
value built from the rulebook's set and a site's set, checked whole, with
`Give(id, with)`.
**Behavior and tests:** each bench example in `status/` becomes a suite method
with its pinned output. The full contract is written when task 1 is pushed.
**Verification:** from `rulebooks/dnd5e`: `go vet ./status/...` and
`go test -race -count=1 ./status/...` pass, the existing status tests included.

## Requirement coverage

| Requirement | Task | Proof |
|---|---|---|
| Laws 1, 4 to 15, 20 | 1 | the six suites in task 1 |
| Laws 2, 7, 16 to 18, 21 | 2 | the ported bench examples |
| Laws 22, 23 | 3 | every story under `rulebooks/dnd5e/status/testdata/stories` passes unchanged |
| Laws 24, 25 | 4, 7 | each condition's ported assertions; the packages gone from `origin/main` |
| Law 3, 10, 14 | 5 | the bench's `resolution` examples as suites; a preview equals the firing |
| Law 19 | 6 | a game started, its site status edited, the running game unchanged |
| The castle plays unchanged | 7 | the operator's walk on :3030 |

## Provider and consumer seams

| Provider | Consumer | Contract | Availability | Proof |
|---|---|---|---|---|
| task 1, `mechanics/effects` | task 2, `dnd5e/status` | `Status[D]`, `Held[D]`, `Ask`, `Hear`, `Take`, `Leave`, `Pay`, `pools` | pushed commit, pseudo-version | task 2 builds against the pin |
| task 2, `dnd5e/status` | task 3, `Compile` | a status value and the whole-set check | same module, later commit | the stories |
| task 2, `dnd5e/status` | task 5, `resolution` | kinds as steps, `Fill`, `Taken`, `Rows` | pushed commit | the ported door examples |
| existing `status.Compile` output | `resolution/give_status.go`, `session/statuses.go`, `features`, `kits` | changes shape in task 3 | consumers pinned until task 5 and 6 | task 6 and the walk |
| task 4, the conditions as data | `resolution`, `session`, `character` (60 non-test files import `conditions` today) | each import moves to `status` | task by task | the build, then the walk |
