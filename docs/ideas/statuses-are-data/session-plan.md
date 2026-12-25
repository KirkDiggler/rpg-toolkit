# Session and creation on statuses: implementation plan

Detail of `docs/ideas/statuses-are-data/plan.md` task 6 for
`rulebooks/dnd5e/session`, and the part of creation that lives in
`rulebooks/dnd5e` (`character`, `monster`, `features`, `spells`,
`combat/actions`, `status`). Written to the shape of
`rpg-project/.agents/skills/design/planning.md`, beside
[courier-plan.md](courier-plan.md), whose tasks are named R1–R13 here.

## Header

- **Goal and scope.** Every creature the toolkit creates holds statuses
  (`[]status.Data`), never condition blobs, with the numbers each giving
  needs. Session builds one `*status.Game` per verb from the rulebook's
  statuses and the site's statuses compiled at launch and saved with the
  game, passes it to every resolution entry, gives site statuses by id,
  reads what a creature holds through the rulebook's readers, answers
  status offers, and no longer imports `rulebooks/dnd5e/conditions`.
  **Non-goals:** the courier itself (courier plan), `encounter` (its shapes
  do not change; only the ref strings it is handed do), rpg-api,
  `status.CompileStatus` (task 3, another worker), writing statuses (task
  4), the deletion of the legacy packages (task 7).
- **Finish line.** Two kinds of pull request, one nearest-`go.mod` module
  each: (a) module `rulebooks/dnd5e` for tasks C0–C4 (one PR, or one per
  task if the owner prefers), and (b) module `rulebooks/dnd5e/session` for
  tasks S1–S7, pinned to the pushed heads of `rulebooks/dnd5e`,
  `rulebooks/dnd5e/resolution` and `rulebooks/dnd5e/encounter`. `go vet`,
  `go test -race -count=1 ./...` and the pre-commit gates green at each
  head; every test named below present and passing; the session PR ready
  for review only after S7. Merge waits for the walk (plan task 7) and the
  providers' tags, inside-out. Operator-owned: the flags under "For the
  operator to rule", each merge, the walk on :3030.
- **Authority.** `design.md` (laws 1–25; law 19: a game keeps the site
  statuses it started with, the rulebook's are never saved); `plan.md`
  task 6; rulings on rpg-project#1932; the courier plan's decisions Q1–Q5;
  the brief's decisions (one flip; session builds `*status.Game`; a missing
  fact refuses; port the old behaviour).
- **Constraints.** Session owns no rules (`rulebooks/dnd5e/CLAUDE.md`;
  session `AGENTS.md`): it builds the game and carries data, and every
  question about what a status does is asked through a rulebook reader.
  S2 (no inner type crosses the boundary), S3/S12 (repositories trade data,
  key-value), S4 (load-act-save per verb). testify suites; every export
  commented; session's CI test budget
  (`.github/testbudget/<module>.allow`). Release wipes stored data, so no
  saved shape needs a migration.
- **Inspected baseline.**
  - `origin/main` `rulebooks/dnd5e/session` (pins `dnd5e v0.325.0`,
    `resolution v0.115.2`, `encounter v0.348.1`).
  - `origin/feat/status-kinds` `rulebooks/dnd5e` at `154f4ee4` (status
    package, `character`, `monster`, `features`, `classes`).
  - `origin/feat/status-compile` at `8629c50c` (`status.CompileStatus`,
    `report-compile.md`).
  - `origin/feat/resolution-status-facts` at `383c1f75` (R1, R2: `Input.Game`
    and the `Game` field on `GiveStatusInput`, `LongRestInput` and the
    other entries).
- **Sequence.** Development: C0 first; S1 now (R2 is pushed); C1–C4 beside
  the courier's R-tasks; S2–S6 each after the R-task it consumes; S7 last.
  Merge: `mechanics/effects`, `rulebooks/dnd5e` (tasks 2–4 and C0–C4),
  `resolution`, `encounter` (if touched), then this session PR.
- **Open items.** Q1–Q7 below carry a recommendation each; F1–F4 are the
  operator's.

## How session works on statuses (the answers)

### The game per verb [S1]

- **Where the site's statuses live.** `SessionData` gains
  `Statuses map[string]json.RawMessage` (`json:"statuses,omitempty"`): the
  site's statuses compiled at launch, by id, as `status.GameInput.Site`
  reads them. It is written once, in `Manager.Launch`, beside `Tables`, and
  never again: law 19, and the memory "game keeps the content it started
  with" (an author's later edit reaches only games started afterwards). The
  rulebook's statuses are never saved: `status.Rulebook()` is read at every
  verb, so a rules fix reaches running games.
- **How they are compiled.** `launchStatuses(dungeon) (map[string]json.RawMessage, error)`
  *new* (`statuses_game.go`): for each id of `siteStatusGrants(dungeon)` in
  `sortedGrantIDs` order, and each thing's `StatusGiving` the site's props
  and loot define, `status.CompileStatus(&status.CompileInput{ID, Status,
  Until: untilOf(grant.Until)})`, merging each output's `Site` (the
  status, its keeper's record `<id>-kept`, and `concentrating` when it
  writes concentration, see Q3). Then `status.NewGame(&status.GameInput{
  Rulebook: status.Rulebook(), Site: merged})` and `Check()`; any error
  refuses the launch with `ErrUnknownContent`, naming the status and its
  path. `CheckContent` runs the same function, so the studio's save and
  the launch refuse alike.
- **Where the game is built.** `func (s *writeScope) game() (*status.Game, error)`
  *new*: `status.NewGame` over `status.Rulebook()` and `s.data.Statuses`,
  built at the first call and kept for the verb. A read-only path that
  holds a `*SessionData` (`read.go`, `sheets.go`) calls
  `gameOf(data *SessionData)` *new*, the same builder. No game is kept
  across verbs (S4).
- **Where it is handed over.** Every resolution input the session builds
  sets `Game`: `resolution.Input` (`capabilities.go` `ask.input()`,
  `activate.go`, `activate_npc.go`, `announcer.go`, `attack.go`,
  `cast.go`, `compelled.go`, `dash.go`, `disengage.go`, `mover.go`,
  `react.go`, `striker.go`, `death_save.go`, `conceal.go`,
  `table_checker.go`), `GiveStatusInput` (`statuses.go`), `LongRestInput`
  and `ShortRestInput` (`rest.go`), `DepartInput` (`depart.go`),
  `InformAttackInput` (`effects.go`), `ProjectCharacterInput`
  (`entities.go`), `CheckInput` (`conceal.go`, `table_checker.go`). Those
  carry `Game` at `383c1f75`. Four more read sheets and have no `Game`
  field yet, an ask of the courier (P-R2b): `ParticipationInput`
  (`participation.go`, `participation_memo.go`, `offers.go`), the target
  lists (`casts.go`, `known_casts.go`), `PayInput` (`table_door.go`) and
  `CheckResumeInput` (`landings.go`). R2's `requireGame` refuses a
  participant holding statuses with no game, so a missed site is a
  failing test, not a silent one.

### Creatures are created holding statuses [C1, C2, S4]

Every place that mints a condition blob today, and the status it gives
instead (`status.Data{ID, With}`; validated at creation by giving it from
a rulebook-only game, so a wrong `With` fails at creation, not at the first
verb):

| where | today | instead | per-giving numbers and holes |
|---|---|---|---|
| `character/draft.go` `compileConditions` (Finalize) | `conditions.FreeReactions(id)` | `status.FreeReactions()` *new*: `{ID: "opportunity_attack"}` | none |
| same, class grants (`classes/grant.go:180, 209, 214, 291`) | `unarmored_defense` `{"variant": "barbarian"/"monk"}`, `martial_arts`, `sneak_attack` | the same ids; `ConditionRef` becomes a status giving `{ID, With}` | unarmored defense: `mod` = `"con_mod"` (barbarian) or `"wis_mod"` (monk), `with_shield` = `"yes"` or `"no"`; martial arts and sneak attack read the holder's `monk_level` / `rogue_level` at firing |
| same, fighting style choice (`fightingstyles.ConditionRef`) | `fighting_style_*` conditions | the same ids | none |
| `character/draft.go` `compileFeatures` (Light, Tempest cleric) | features with a `uses` config; the sheet's `resources.WardingFlare` / `WrathOfTheStorm` pools | the features stay for display; the character also holds `warding_flare` / `wrath_of_the_storm` | `uses` = max(1, Wis modifier). Not `save_dc`: wrath reads the holder's own from the event. The sheet pools are removed (the status pool is the one home, F2) |
| `character/advance.go` `buildGranted` (level-up) | class grant conditions | statuses as above | as above |
| `monster/monsters/*.go` (`AddTraitData`) | `MustImmunityJSON`, `MustVulnerabilityJSON`, `MustNimbleEscapeJSON` | `AddStatus(status.Data)` *new*: `immunity`, `vulnerability`, `nimble_escape` | `type` (`"poison"`, `"psychic"`, `"bludgeoning"`) |
| `monstertraits/prepare.go` | loads trait blobs onto the monster | nothing to load: a monster's statuses are data; the package's trait half goes with task 7 | none |
| `session/entities.go` NPC mint | `conditions.FreeReactions(id)` appended to `data.Conditions` | `data.Statuses = append(data.Statuses, status.FreeReactions()...)` | none |

Features that give a status when used ([C3], [C4]), and what each must
give:

| feature or spell | today | instead | numbers |
|---|---|---|---|
| `features/rage.go`, `rage_named_ability.go` | `EffectProfile.Condition{Ref: raging, Parameters: {"damage_bonus": "barbarian level"}}`; the bonus read at the strike | `EffectProfile.Status{ID: "raging", With}` | `damage_bonus`: the rage table (2; 3 from 9th; 4 from 16th) worked out in `Definition` from the owner's barbarian level; an NPC or item rage its fixed number |
| `features/reckless_attack.go` | publishes `ConditionAppliedTopic` | a status giving on its `Definition` | none |
| `features/step_of_the_wind.go` (disengage) | publishes `ConditionAppliedTopic` | a status giving on its `Definition` | none |
| `features/bardic_inspiration.go` | publishes `inspired` with its die | `EffectProfile.Status{ID: "inspired", With{"die": "1d6"}}` to the target | `die`; `giver` is filled by the courier |
| `features/refuse_while_holding.go` | `GetConditions` and `conditions.DisplayFor` | reads `Statuses()` ids; the reason names the rulebook status's title | none |
| `spells` (cast applications, root module) | `ConditionApplication` with parameters | status givings with `With` and the casting's `link` | blade ward `turn_ends: 2`; command `turn_ends: 1`, `word`; sanctuary `save_dc` (the caster's); shillelagh `slot`, `item`, `ability`; true strike `target`; bless, bane, shield of faith, faerie fire, divine favor, guidance, resistance: `link`, and `concentrating` on the caster under the same link |
| (no giver today) | `brutal_critical`, `improved_critical` are granted by no class grant | when a grant gives them: improved critical `crit_from: 19` (18 for Superior Critical); brutal critical none (it reads `weapon_die` and the barbarian level at firing) | see F1 |

`combat/actions` carries the giving: `StatusGiving` gains
`With map[string]any` and accepts an empty `Defined` when `ID` is a
rulebook status; `EffectProfile.Condition` and `ConditionApplication`
stop being written by C3/C4 and are deleted in task 7. Resolution's R9
gives `EffectProfile.Status` through the courier.

### What session reads of what a creature holds [S3]

Session reads held statuses in two ways, and never asks a `Held` itself:

- **By id, with no game:** whether an id is held, and its link and giver,
  read off `[]status.Data` (`character.Data.Statuses`,
  `monster.Data.Statuses`). Inspiration, compulsion presence, nimble
  escape, the application lookups and the landing's held list are this.
- **By the rulebook's readers:** `status.ReadSheet(held status.Held,
  facts status.SheetFacts) (status.SheetRead, error)` *new* (C0) asks the questions with no facts
  but `what` and returns: `Cannot` (for `move`, `act`, `notice`, `speak`,
  the statuses taking each, through `CannotAny`), `Seen` (`SeenFrom` over
  `appearance`), `Compelled` (`CompelledBy` over `sheet`), `Initiative`
  (the `Bonus` amounts on `initiative`, each with its status), and
  `MaxHitPoints` (the `Bonus` amount on `max_hit_points`). `held` comes
  from `(*status.Game).LoadHeld([]status.Data) (status.Held, error)` *new*
  (C0). Session maps `SheetRead` into encounter's shapes and nothing more.

| session file | reads today | instead |
|---|---|---|
| `conditions_seen.go` | `conditions.HeldAddresses`, `loaded.SeenAs()` | the held list as `encounter.ConditionKey{ConditionRef: status.RefOf(id).String(), SourceID: Link}`; `statusShownFrom` takes `status.Seen` from `ReadSheet` |
| `read.go:213` | `loaded.SeenAs()` (the viewer's own row) | `ReadSheet(...).Seen` |
| `sheets.go` `monsterHeldReads`, `heldReads` | `CannotMove/Speak/Act/Notice`, `GetConditions` → `heldStatusIDs` / `heldConditionIDs` | `ReadSheet(...).Cannot`; `SheetFacts.Statuses` = held ids the site owns, `SheetFacts.HeldConditions` = held ids the rulebook owns (split by `status.Rulebook()`'s names) |
| `sheets.go` `bonusDisengageOf`, `registryName` | `conditions.HoldsRef(nimble_escape)`, `conditions.DisplayFor` | `nimble_escape` among the ids; its title from the rulebook status |
| `inspiration.go` | `conditions.HoldsRef(inspired)` | `inspired` among the ids |
| `participation.go`, `participation_memo.go` | `HoldsRef(commanded)`, `storedConditionsOf` | `commanded` among the ids |
| `compelled.go` | `conditions.DecodeCommanded` → `CommandedConditionData` | `ReadSheet(...).Compelled` (word and caster), first given wins, as today |
| `initiative.go` | `sheet.Initiative()` → `conditions.InitiativeContribution` | the sheet's own Dexterity modifier as today, plus `ReadSheet(...).Initiative`, one `initiative.Modifier` per status, `Source: {Ref: status.RefOf(id), Name: title}` |
| `information.go` | `conditions.DisplayFor(effect.Ref)` over `InformAttackOutput` effects | `InformAttackOutput.Rows`, `ByTarget`, `HeldByTarget` (`[]status.Row`, R11): each row's `Title`, `State`, `Does`, `Why` |
| `status_given.go` `heldAddress` | `conditions.HeldAddresses` | the held `Data` whose `Link` is the application → `ConditionAddress{Member, ConditionRef: status.RefOf(id).String(), SourceID: Link}` |
| `status_landing.go` `heldFacts` | `conditions.LoadJSON` of each blob, `isHeldCondition` | the ids held and their `With["giver"]`; a fleeting status is never held, so nothing to filter |
| `statuses.go` `ConditionNames`, `heldConditionIDs`, `ruleRecordAtApplication`, `siteStatusAtApplication`, `storedConditionsOf` | `conditions.StatusNames`, `conditions.LoadJSON` | `StatusNames()` *new* (id → title over `status.Rulebook()`, replacing `ConditionNames` for hosts); lookups by `Link` over `[]status.Data` |
| `sheets.go:207, 238`, `write.go:1353` (fingerprints) | stored conditions | stored statuses |

### Giving a site status [S2]

Today session compiles the author's words at each giving
(`compileGrantedStatus` → `status.Compile`) and hands the library to
`resolution.GiveStatus{Library, StatusID}`. Instead:

- `askGiving` builds `GiveStatusInput{Game: scope.game(), StatusID: id,
  With: {"link": application}}`; nothing is compiled at the giving. The
  application id stays `statusApplicationID(session, id, member)` (or
  `keptStatusApplicationID` for a kept status) and becomes the status's
  `Link`, so `Lapse{ApplicationID}` and `Count` find it.
- A kept status gives the receiver `<id>` and the giver `<id>-kept` with the
  same link, the keeper's record only when the receiver took it
  (`report-compile.md`); that pairing is resolution's (R9), and session
  passes the giver as today.
- What was `WhenGivenDone` per receiver arrives as `Output.Acts`
  (`StatusAct`, R3); `carryOutTogether` and `callerPieces` read it. The
  order and the "a refused piece ends that member's giving" rule are
  unchanged.
- Round counts: the compiled status starts its own `Count` on `taken`;
  resolution reports it in `Output.StatusRoundCountChanges`, which
  `land.go` already arms. `armOrClear` (arming from `grant.Until`) is
  deleted, so a count is armed by one road. `NextTurnsAwaited` stays as it
  is (F4).
- `refuseThingStatusAhead`, `refuseDueAhead`, `refuseNoRoomAhead` ask the
  compiled status from the game (`Game.Give` of the id, its `Show` /
  `Relocate` / `Pass` steps) instead of a fresh `Compile`.

### Pauses and choosers [S5]

- **Who answers.** Each door input gains `Chooser` (R4). Session passes
  `seatChooser(scope)` *new*: for a holder seated by no player (a monster,
  a world NPC, an unseated character) it answers yes (decision Q5, the old
  autofire); for a seated player it declines, so the door pauses and the
  player is asked.
- **The pause.** `PauseStatusOffer` is stored like every pause
  (`pendingWindow` holds the `resolution.Pause` whole). Differences from
  `PausePostRoll`: its audience may be anyone (the protector, the warded
  target), so `attack.go:372`'s "posed to its roller" check applies only
  to `PausePostRoll`; `openWindow` records a roll window when `Ask.Roll` is
  set (guidance, resistance, inspiration on `rolled`) and a reaction
  window otherwise; `reactDeclaration` reads the reaction slot from
  `Pause.Cost` as today (R4 prices the `turn` part there). `windowVersion`
  goes to 2 with `PauseVersion` 5; stale windows are `ErrStalePause`.
- **The answer.** `Manager.React` resumes through the same
  `resolution.Resume` path; a yes pays at the door. Nothing session-side
  reads the offer's status.

### Concentration, ended statuses and inform rows [S6]

- `land.go`, `landings.go`: `ConcentrationChecks` / `ConcentrationBreaks`
  are empty on the new path (courier plan seam R7/R13). The concentration
  save is one of `Output.Saved` (its `For` is `concentration`) and the
  break is an `Output.Ended` entry for `concentrating` with Why `damaged`
  or `dropped_to_zero`; `RecordActivationInput.ConcentrationChecks/Breaks`
  are filled from those, so the encounter's record keeps its shape.
- `Output.Ended`'s `ActivationResult` now names `dnd5e:statuses:<id>` and
  `Detail` is the ending's Why; session passes it through unchanged.
- `information.go` builds its rows from `status.Row` (above).

## Prerequisites owned elsewhere (precise asks)

| id | owner (module) | ask | needed by |
|---|---|---|---|
| P-R2 | courier (resolution) | `Input.Game` and the `Game` field on the entry inputs; `ErrNoGame` | S1 (pushed, `b085550f`) |
| P-R2b | courier | `Game` on `ParticipationInput`, `HealingTargetsInput` / `RangedHealingTargetsInput` / `StabilizationTargetsInput`, `KnownCreatureTargetsInput`, `PayInput`, `CheckResumeInput`, with `requireGame` | S1 |
| P-R3 | courier | `Output.Acts []StatusAct`; `Count` → `StatusRoundCountChanges` | S2 |
| P-R4 | courier | `PauseStatusOffer`, `PauseVersion` 5, `Chooser` on each door input | S5 |
| P-R7 | courier | concentration on `Saved`/`Ended`; `ConcentrationChecks/Breaks` empty | S6 |
| P-R9 | courier | `GiveStatus` by id from the game, giving under `With["link"]`; the kept pair; `EffectProfile.Status` with `With` given by the courier | S2, C3, C4 |
| P-R11 | courier | `InformAttackOutput.Rows/ByTarget/HeldByTarget` | S6 |
| P-compile | task 3 (`status.CompileStatus`) | pushed at `8629c50c`; Q2 and Q3 below ask two changes | S1 |
| P-4 | task 4 (`status.Rulebook()`) | `concentrating` in the rulebook (Q3) | S2, S6 |

## Tasks

### Task C0: The rulebook's readers for a host

**Delivers:** session reads held statuses without owning a rule.
**Owner:** `rulebooks/dnd5e`, package `status` (the status-kinds branch's
owner, or a commit on top of it).
**Prerequisites:** status `154f4ee4`.
**Files:** create `status/host.go`, `status/host_test.go`.
**Interfaces:**
- `func Find(saved []Data, id string) (Data, bool)` — the first held
  status with that id; replaces `conditions.HoldsRef` and the
  concentration query (see "Exports other packages call").
- `func FreeReactions() []Data` — `[{ID: "opportunity_attack"}]`; the one
  list (the old `conditions.FreeReactions`' doc, one entry).
- `func (g *Game) LoadHeld(saved []Data) (Held, error)` — `Load` of each,
  in order; fails naming the id.
- `type SheetRead struct { Cannot map[effects.Value][]string; Seen Seen;
  Compelled *Compelled; CompelledBy string; Initiative []Sourced; MaxHitPoints []Sourced }`
  and `type Sourced struct { Status, Title string; Amount int }`.
- `func ReadSheet(held Held, facts SheetFacts) (SheetRead, error)` (the
  facts from the sheet's `SheetFacts()`, M1; M2 adds `ArmorClass` and
  `ReadWield`) — asks `can` four times
  (`what` set), `appearance`, `sheet`, `initiative`, `max_hit_points`, with
  `Fill` over no numbers but the holder's own given numbers (`FillFor`); a
  `Depends` answer is an error naming the status and fact (law 9).
- `func RulebookGame() (*Game, error)` — a game over `Rulebook()` alone,
  for creation's validation (`NewGame` once per call; no cache unless Q6
  measures one is needed).
**Tests** (`HostSuite`): `TestFindReturnsTheFirstWithThatID`;
`TestFindMissesAnAbsentID`; `TestFreeReactionsIsTheOpportunityAttack`;
`TestLoadHeldNamesTheBadID`; `TestReadSheetCannotMoveNamesItsStatuses`
(a site `held` status with `cannot: move`); `TestReadSheetSeenAndCompelled`
(commanded `word: flee`, giver `c1`); `TestReadSheetInitiativeIsPerStatus`
(warmed-up +1); `TestReadSheetMaxHitPoints` (feasted +2);
`TestReadSheetRefusesADependsAnswer`.
**Verification:** from `rulebooks/dnd5e`: `go vet ./status/...`;
`go test -race -count=1 -run HostSuite ./status/...`.

### Task C1: Characters are created holding statuses

**Delivers:** the character half of the creation table.
**Owner:** `rulebooks/dnd5e`, `character`, `classes`.
**Prerequisites:** C0.
**Files:** `character/draft.go` (`compileConditions` → `compileStatuses`,
Finalize writes `Data.Statuses`, `Data.Conditions` empty),
`character/advance.go` (`buildGranted` gives statuses; the level-up commit
appends to `Statuses`), `classes/grant.go` (`ConditionRef` →
`StatusRef{ID string; With map[string]any}`; the three grants above),
`fightingstyles/fightingstyles.go` (`StatusID(style)`), the cleric
branch of `compileFeatures` (also gives the two statuses with `uses`), and
`character/resources` use of `WardingFlare` / `WrathOfTheStorm` (removed
from the sheet's pools, F2).
**Interfaces:** `classes.StatusRef`; `fightingstyles.StatusID(style)
(string, bool)`.
**Also:** the sheet gets no game and no status reader (rulings in "The
root module's own flip"): its old readers stay until M5/M6, and their
replacements live with callers that hold a game (M2's `ReadSheet`,
`ReadWield`, `View`; the courier). `IsMartialArtsWeapon` moves to
`weapons.IsMonkWeapon` in M1.
**Behavior:** each giving goes through `RulebookGame().Give` then
`status.ToData`, so a giving the rulebook refuses fails Finalize with the
id named. The character's `GetConditions` is empty for a new character;
the courier reads its statuses.
**Tests** (`DraftStatusesSuite`, unseeded characters through `Finalize`):
`TestABarbarianHoldsUnarmoredDefenseWithCon` (`With{mod: con_mod,
with_shield: yes}`); `TestAMonkHoldsUnarmoredDefenseWithWisAndMartialArts`;
`TestARogueHoldsSneakAttack`; `TestAFighterHoldsTheChosenStyle`;
`TestEveryCharacterHoldsTheOpportunityAttack`;
`TestALightClericHoldsWardingFlareWithItsUses` (Wis 16 → `uses` 3; Wis 8
→ 1); `TestATempestClericHoldsWrathWithoutASaveDC`;
`TestNoCharacterIsCreatedHoldingAConditionBlob`;
`TestLevelUpGivesTheGrantsStatuses` (monk 1→2 keeps one martial arts).
Re-expressed: the draft tests that assert `Conditions` contents.
**Verification:** `go test -race -count=1 ./character/... ./classes/...`.

### Task C2: Monsters are created holding statuses

**Delivers:** the monster half of the creation table.
**Owner:** `rulebooks/dnd5e`, `monster`, `monster/monsters`.
**Prerequisites:** C0.
**Files:** `monster/monster.go` (`AddStatus(status.Data)` *new*;
`AddTraitData` callers gone), `monster/monsters/{animated_armor, goblin,
goblin_boss, skeleton, skeleton_captain, zombie}.go`,
`monster/spend_profile.go` (nimble escape read from `Statuses()` ids).
**Tests:** `TestASkeletonHoldsItsVulnerabilityAndImmunity` (`With{type:
bludgeoning}`, `With{type: poison}`); `TestAnAnimatedArmorHoldsTwoImmunities`;
`TestAGoblinHoldsNimbleEscape`; `TestNimbleEscapeIsReadFromStatuses`
(spend profile). Re-expressed: catalog tests asserting trait blobs.
**Verification:** `go test -race -count=1 ./monster/...`.

### Task C3: Features give statuses when used

**Delivers:** the feature rows of the creation table; five feature files
stop importing `conditions`.
**Owner:** `rulebooks/dnd5e`, `features`, `combat/actions`.
**Prerequisites:** C0; R9 for the end-to-end tests (resolution carries the
giving).
**Files:** `combat/actions/effect.go` (`StatusGiving.With`, rulebook ids
without `Defined`; `Validate` accordingly), `features/rage.go`,
`rage_named_ability.go` (the table in `rageDamageBonus(level) int` *new*:
2, 3 from 9, 4 from 16; `conditions.RagingBindings` gone),
`reckless_attack.go`, `step_of_the_wind.go`, `bardic_inspiration.go`
(their `Activate` publishes become a status giving on `Definition`, the
one way to use them, as Rage already is), `refuse_while_holding.go`.
**Tests:** `TestRageGivesItsBonusByLevel` (1 → 2, 9 → 3, 16 → 4);
`TestAnNPCRageGivesItsFixedBonus`; `TestRecklessAttackGivesItsStatus`;
`TestStepOfTheWindDisengageGivesDisengaging`;
`TestBardicInspirationGivesTheDieToTheTarget`;
`TestRefuseWhileRagingReadsStatuses`.
**Verification:** `go test -race -count=1 ./features/... ./combat/...`.

### Task C4: Casts give statuses

**Delivers:** the spell rows of the creation table.
**Owner:** `rulebooks/dnd5e`, `spells` (and the cast applications'
types).
**Prerequisites:** C3 (`StatusGiving.With`); `concentrating` in
`Rulebook()` (P-4); R9 consumes it.
**Files:** `spells/cast.go` and each spell's application (blade ward,
command, sanctuary and its immunity, shillelagh, true strike, guiding
bolt, bless, bane, shield of faith, faerie fire, divine favor, guidance,
resistance, vicious mockery).
**Behavior:** each application names the status id and its `With`; a
concentration spell gives its statuses and `concentrating` under the
casting's link, in that order; sanctuary is given before
`sanctuary_immune`.
**Tests:** one per spell: its giving's id and `With`, through
`RulebookGame().Give` (`TestBladeWardGivesTwoTurnEnds`,
`TestCommandGivesOneTurnEndAndTheWord`,
`TestSanctuaryGivesTheCastersSaveDC`, `TestBlessGivesConcentrationOnItsLink`,
and the rest).
**Verification:** `go test -race -count=1 ./spells/...`.

### Task S1: The game per verb

**Delivers:** law 19 at the seam; every resolution entry gets the game.
**Owner:** `rulebooks/dnd5e/session`.
**Prerequisites:** R2 (pushed); `status.CompileStatus` (pushed
`8629c50c`); pins: `go get` dnd5e at the status-compile head merged with
status-kinds (or the courier's dnd5e pin), resolution at `383c1f75` or
later.
**Files:** `data.go` (`SessionData.Statuses`), create `statuses_game.go`
(`launchStatuses`, `writeScope.game`, `gameOf`), `launch.go` (write it),
`statuses.go` (`CheckContent` through `launchStatuses`; the
condition-id refusal becomes the rulebook-id refusal, same message and
path), and the `Game:` line in every file listed under "Where it is
handed over".
**Tests** (`StatusesGameSuite`):
- `TestLaunchSavesTheSitesStatusesCompiled`: the six testdata sites;
  `SessionData.Statuses` holds each site status id, and `NewGame` over it
  checks clean.
- `TestARunningGameKeepsItsStatusesAfterTheSiteChanges`: launch, then edit
  the site's `prayed` in the registry; the next verb gives the old one
  (law 19).
- `TestARulebookFixReachesARunningGame`: a status the rulebook defines is
  read from `Rulebook()` at the verb, not from the saved session.
- `TestCheckContentAndLaunchRefuseAlike`: a site status that takes a
  rulebook id (`prone`), and one `NewGame` refuses.
- `TestEveryResolutionEntryIsGivenTheGame`: a character holding
  `opportunity_attack` through attack, move, cast, rest, depart, inform,
  project → no `ErrNoGame` (after C1; until then, a sheet given a status
  by hand).
- The castle: `TestTheCastleCompilesAtLaunch` (the five statuses,
  `report-compile.md`).
**Verification:** from the session worktree: `go vet ./...`;
`go test -race -count=1 -run 'StatusesGame|Launch|CheckContent' ./...`;
the test budget.

### Task S2: Giving a site status by id

**Delivers:** "Giving a site status" above.
**Owner:** session, `statuses.go`, `land.go`, `given.go`.
**Prerequisites:** S1; R3, R9.
**Files:** `statuses.go` (`askGiving`, `compileGrantedStatus` deleted,
`armOrClear` deleted, `readStatusAnswers`, the ahead checks),
`land.go` (thing statuses), `given.go`, `status_given.go` (the giving
half).
**Tests:** the existing `status_*_test.go` and line-giving suites keep
their assertions (they are behaviour: who holds what after which line);
new `TestAGivingCarriesItsLink`, `TestTheRoundCountIsArmedOnce` (a
`rounds` status arms one timer, from `StatusRoundCountChanges`),
`TestAKeptStatusGivesTheKeepersRecordOnlyWhenTaken`,
`TestActsArriveInTheOrderWritten` (marched-to-the-cells: fade out,
words, pass 5, relocate, fade in).
**Verification:** `go test -race -count=1 -run 'Status|Line|Given|Kept|Land' ./...`.

### Task S3: Reading what is held

**Delivers:** "What session reads" above; nine of the eleven session files
stop importing `conditions`.
**Owner:** session.
**Prerequisites:** S1; C0.
**Files:** `conditions_seen.go`, `read.go` (one call), `sheets.go`,
`sheet_facts_memo.go`, `inspiration.go`, `participation.go`,
`participation_memo.go`, `compelled.go`, `initiative.go`,
`status_given.go` (the reading half), `status_landing.go`, `statuses.go`
(names and lookups), `write.go` (fingerprints).
**Interfaces:** `StatusNames() map[string]string` replaces
`ConditionNames()` for hosts (rpg-api passes it to `dungeonspec` and
`readback`; that consumer moves in rpg-api's own PR).
**Tests:** re-expressed with statuses, same assertions:
`conditions_seen_test.go`, `sheets_test.go` cannot-move / passive
perception rows, `inspiration_test.go`, `compelled_test.go`,
`initiative_test.go`, `status_landing_test.go`; new
`TestHeldConditionsAndStatusesSplitByOwner`,
`TestAViewerSeesTheirOwnStatusShown`,
`TestAWarmedUpMemberRollsInitiativePlusOne`.
**Verification:** `go test -race -count=1 -run 'Seen|Sheet|Inspir|Compel|Initiative|Landing|Participation' ./...`.

### Task S4: Monsters minted at the seam

**Delivers:** the `session/entities.go` row; `entities.go` stops importing
`conditions`.
**Owner:** session.
**Prerequisites:** C0, C2.
**Files:** `entities.go`.
**Tests:** `TestASpawnedMonsterHoldsTheOpportunityAttack`;
`TestASpawnedSkeletonHoldsItsTraitsAsStatuses`; re-expressed entities
tests.
**Verification:** `go test -race -count=1 -run 'Entit|Spawn|NPC' ./...`.

### Task S5: Status offers and choosers

**Delivers:** "Pauses and choosers" above.
**Owner:** session, `window.go`, `attack.go`, `landings.go`
(`openWindow`), `react.go`, the door inputs' `Chooser`.
**Prerequisites:** R4, R6 (strike offers), R12 (opportunity attack).
**Tests:** `TestAMonstersProtectionFiresWithoutAPause`;
`TestAPlayersProtectionIsAskedOfThatPlayer` (a window posed to the
protector, not the attacker); `TestGuidanceOffersAfterTheRollAndJoinsIt`
(roll window, take → total raised); `TestDecliningAStatusOfferCostsNothing`;
`TestAStaleWindowIsRefused` (`windowVersion` 1).
**Verification:** `go test -race -count=1 -run 'React|Window|Attack|Offer' ./...`.

### Task S6: Concentration, endings and preview rows

**Delivers:** "Concentration, ended statuses and inform rows" above;
`information.go` stops importing `conditions`.
**Owner:** session, `land.go`, `landings.go`, `information.go`,
`effects.go`.
**Prerequisites:** R7, R11; S5 (shares `landings.go`).
**Tests:** re-expressed concentration telling (the record still names the
check and the break); `TestThePreviewRowsAreTheRulebooksRows` (blessed
applies "+1d4", dodging depends "seen is missing").
**Verification:** `go test -race -count=1 -run 'Concentrat|Inform|Information' ./...`.

### Task S7: No conditions in session

**Delivers:** law 24 for session.
**Prerequisites:** S1–S6; R13; C1–C4.
**Files:** remove the last `conditions` imports and the
`dnd5eEvents.ConditionBehavior` helpers (`isHeldCondition`,
`heldStatusIDs`, `heldConditionIDs`); `go mod tidy` in this module only.
**Tests:** `TestSessionImportsNoConditions` (parses every non-test file's
imports); the whole suite.
**Verification:** `go test -race -count=1 ./...`; `go vet ./...`;
`git grep -n 'dnd5e/conditions"' -- '*.go'` in the module prints nothing.

## Session's remaining work, split for parallel builders

Read off `origin/feat/session-statuses` `f0d6ca92`. Done there:
- S1, the game per verb (`2b39af89`, `statuses_game.go`: `statusGameOf`,
  `writeScope.game`, `launchStatuses`, `SessionData.Statuses`);
- a giving by id with no definition accepted by the rulebook (`3f99cc6c`);
- the six new `combat/actions` fields classified as selector identity
  (`f0d6ca92`);
- no site `concentrating` (`933f7de7`).

The branch pins resolution `d1f1e3cf`, root `d4a94b34` and encounter
`v0.348.1`. Everything below is cut from session's head after P0, and
merged back into `feat/session-statuses` by the session driving the
wave. That is a merge, never a rebase.

**Rules for every piece:**
- A file is owned by one piece. Another piece may touch it only by the one
  line named.
- `write.go`, `data.go` and `session.go` are owned by nobody past P0.
  Additions there are one line, and never a restructure.
- Every suite that exercises statuses sets `Config.StatusesLive` (P0).
- A piece that finds it needs another piece's file stops and reports
  rather than editing it.

### P0: pins and the live switch (first, alone)
- **Owns:** `go.mod`, `go.sum`, `statuses_game.go`; one line in
  `session.go` (`Config.StatusesLive bool`, doc: "off by default; removed
  at the flip").
- **Does:**
  - pins resolution at the spine head with courier-giving merged
    (`65183901` or later);
  - pins root at `776956e2` or later;
  - `writeScope.game()` and the read-side game return no game unless
    `StatusesLive` is set (decision R30). With no game, every call takes
    the legacy path under R29.
- **Needs:** resolution's interim path rule (`0d09efb0`); root
  `status.NewGame`, `Game.Has`.
- **Tests:**
  - `TestNoGameIsPassedWhileStatusesAreOff`;
  - `TestTheGameIsPassedWhenStatusesAreLive`;
  - `TestAGameWithAConditionHolderTakesTheLegacyPath`;
  - the whole suite green with the switch off. This is the bar every
    later piece keeps.
- **Why first:** every other piece needs these pins and the switch to
  write its tests.

### P1: giving site statuses as statuses (S2)
- **Owns:** `statuses.go`, `status_given.go`, `status_landing.go`,
  `given.go`, `land.go`, `table_statuses.go`.
- **Touches by one line:** `write.go`, which applies the giving's output.
- **Needs:**
  - resolution `GiveStatus` / `GiveStatusInput{StatusID, ApplicationID,
    Again, …}`, `Output.Acts`, `Output.Ended`,
    `StatusRoundCountChanges`, `Lapse`;
  - root `Game.Has`, `Game.Give`, `status.Data`.
- **Tests:** S2's list (a site status given by id with
  `With{"link": application}`; `armOrClear` gone; a lapse ends it by
  link), plus `TestASiteStatusGivenTwiceFollowsItsAgain`.
- **Order:** after P0. Parallel with P2–P8.

### P2: the activation link
- **Owns:** `activate.go`, `activate_npc.go`, `activations.go`, `dash.go`,
  `disengage.go`, `carried_removals.go`.
- **Does:** every `resolution.NewActivation` and action input carries
  the session's application id as `ActivationInput.ApplicationID` /
  `StatusApplicationID`. Ending the activation releases its statuses by
  that link.
- **Needs:** resolution `ActivationInput.ApplicationID` (`26ef65ff`),
  `ActionInput.StatusApplicationID`, and the release at depart
  (`d8a03630`).
- **Tests:**
  - `TestRageGivesRagingUnderItsActivationsLink`;
  - `TestEndingAnActivationEndsWhatItGave`;
  - `TestDashAndDisengageCarryTheirLink` (Dash's movement stays the
    economy's, R33).
- **Order:** after P0. Parallel with all the others.

### P3: reading sheets (S3)
- **Owns:** `sheets.go`, `read.go`, `compelled.go`, `inspiration.go`,
  `initiative.go`, `participation.go`, `participation_memo.go`,
  `standing.go`, `sheet_facts_memo.go`, `offers.go`.
- **Does:**
  - every held read goes through `status.ReadSheet(held,
    sheet.SheetFacts())`, `status.Find` and `StatusNames`, over
    `Game.LoadHeld` (the wield reader is **not** wired into session, R49:
    the courier asks the wield);
  - the sheet's status rows come from `status.View`;
  - a fact a sheet does not know stays unsaid (R34).
- **Needs:**
  - root `status.ReadSheet`, `View`, `Find`, `StatusNames`,
    `Game.LoadHeld`;
  - `Character.SheetFacts()`, `Monster.SheetFacts()`,
    `Character.HeldStatusView`.
- **Tests:** S3's list, plus `TestTheSheetsStatusRowsCarryStatusRefs`
  and `TestAnUnknownFactIsLeftUnsaid`.
- **Order:** after P0 and P7a (its rows go into P7a's wire fields).
  Parallel with the rest.

### P4: the sighting's `Given`
- **Owns:** `conditions_seen.go`.
- **Touches by one line:** `status_given.go` (P1's), to set `Given` on
  the `ConditionAddress` it builds.
- **Does:** each sighting key carries what its status was given with,
  so the preview can give a seen status again (resolution's
  `sightedGiven` then reads `key.Given`).
- **Needs:** encounter `ConditionKey.Given` (#3138, `9f7158bd`; its
  shape is being reworked). The session pin of encounter moves to
  #3138's head.
- **Tests:**
  - `TestASightingCarriesWhatItsStatusWasGivenWith`;
  - `TestAChangedGivingIsAChangedSighting`;
  - resolution's preview test that gives a seen status again, run
    through session.
- **Order:** after P0. **Blocked on #3138's final shape.** The work can
  start, but it cannot settle until #3138 does. Parallel otherwise.

### P5: the preview's status rows (S6, rows)
- **Owns:** `information.go`, `effects.go`.
- **Does:** maps `InformAttackOutput.StatusRows`, `StatusRowsByTarget`,
  `StatusRowsHeldByTarget` and `StatusRowsOthersByTarget` into P7a's wire
  fields. It deletes the `conditions.DisplayFor` read.
- **Needs:** resolution `InformAttackOutput.StatusRows*` (R11), root
  `status.Row`.
- **Tests:** `TestThePreviewShowsTheActorsStatusRows`,
  `TestThePreviewShowsWhatATargetHolds`,
  `TestThePreviewShowsABystandersProtection`.
- **Order:** after P0 and P7a. Parallel with the rest.

### P6: pause and resume of a statuses offer (S5)
- **Owns:** `window.go`, `attack.go`, `react.go`, `landings.go`,
  `seats.go`.
- **Does:**
  - stores a `PauseStatusOffer` pause whole (`windowVersion` 2,
    `PauseVersion` 5);
  - resumes it with the seated player's `Answer`;
  - seats a `StatusChooser` for an unseated character or monster (Q7).
- **Needs:** resolution `PauseStatusOffer`, `Pause{Ask, Cost, Frozen}`,
  `StatusChooser`, `Take`, and the `Chooser` fields on the strike,
  save, check and cast inputs (`cca79e0a` for casts).
- **Tests:** S5's list, plus `TestAPausedOpportunityAttackResumesWithTheAnswer`
  and `TestAStaleWindowIsRefused`.
- **Order:** after P0. Parallel with the rest. It must not share
  `attack.go` or `landings.go` with P9; P9 touches them by one line,
  through P6's helpers.

### P7: the wire for rpg-api
- **P7a (small, right after P0):**
  - **Owns:** `types.go`, the session's output types.
  - **Declares:** every new wire field, empty, each with its doc:
    - the sheet's `Statuses []StatusRow{Ref, Title, Giver, Have}`;
    - the preview's status rows by actor, by target, held by target and
      others by target.
  - **Why first:** P3 and P5 fill these fields; declaring them once
    keeps those two from editing one file.
- **P7b (after P3 and P5):**
  - **Owns:** a session-level golden or round-trip test of the
    projection.
  - **Does:** proves the refs are `dnd5e:statuses:<id>` on the wire.
  - **Feeds:** rpg-api's A1 maps these fields; that is rpg-api's PR,
    not a session piece.
- **Tests:** P7a, `TestTheWireDeclaresTheStatusRows` (field list
  pinned); P7b, `TestTheProjectionCarriesStatusRefs`.

### P8: monsters minted holding statuses (S4)
- **Owns:** `entities.go`.
- **Does:** the NPC mint gives `status.FreeReactions()` as statuses, not
  the old blob.
- **Needs:** root `status.FreeReactions`, `Monster.AddStatus`.
- **Tests:** `TestAMintedMonsterHoldsTheOpportunityAttack`.
- **Order:** after P0. Parallel.

### P9: a cast's lasting and concentration (S6, endings)
- **Owns:** `cast.go`, `castoutcome.go`, `act.go`, `act_bodies.go`,
  `act_family.go`.
- **Touches by one line:** `turn.go`, `rest.go`, `depart.go`,
  `death_save.go`.
- **Does:** session stops tracking a cast's duration and concentration
  itself. It reads them from `spell_lasting` and `concentrating` under
  the cast's link (R32), and from `Output.Ended`/`Saved`.
- **Needs:** root `status.SpellLastingID`, `ConcentratingID`; resolution
  `Output.Ended` and `StatusRoundCountChanges`.
- **Tests:**
  - `TestACastsDurationCountsTheCastersTurnEnds`;
  - `TestAFightsEndEndsTheCastsLasting`;
  - `TestASecondConcentrationEndsTheFirst`;
  - `TestALongRestEndsALasting`.
- **Caution:** I did not read these files. "concentrat" appears in 23
  session files, so the builder maps them first and reports any file
  outside this list.
- **Order:** after P0, beside P6 under P6's caution.

### What cannot run in parallel, and why
- **P0 before everything.** It sets the pins and the switch, and no
  piece's statuses test can be written without them.
- **P7a before P3 and P5.** They write into one wire type; declaring it
  once removes the only shared file between them.
- **P4 is bounded by #3138.** Encounter's key shape is still moving, and
  a session built on a moving key is rework.
- **P6 and P9 meet at `attack.go` and `landings.go`.** One owner (P6),
  and P9 adds only one-line calls.
- **S7** (session imports no `conditions`) is last, after every piece
  and after M6's root deletions.

With P0 and P7a landed, **P1, P2, P3, P5, P6, P8 and P9 can run at once
on seven branches**, and P4 can run as far as #3138 allows.

### Before the flip commit (creatures stop being given conditions)

Each line was read off the pushed heads on 2026-12-24:
- root `status-kinds` `4677cfd0`; `status-flip` is the same commit, with
  no trial commits yet;
- resolution `a6d53c54`;
- encounter `fae711cd`;
- session `31f308ab`.

**Met** means the named test exists at that head and the head's CI
passes (`gh pr checks`); session's CI has one check still pending.
**Not met** means the test does not exist yet, or the condition is
false. No line here was run locally by the planner.

| # | condition | test or command | state |
|---|---|---|---|
| 1 | Root green and lint-clean at the flip candidate | from `rulebooks/dnd5e`: `go test -race -count=1 ./...`; `golangci-lint run ./...` at `status-flip` | **not met**: `status-flip` has no flip commit yet. The stable head `4677cfd0` passes CI |
| 2 | Every giver gives the status beside its condition (M4) | `go test ./features/... ./combatabilities/... ./spells/... ./character/...` at `4677cfd0` (M4 commits `77ddfe20`, `d90ceb81`, `694ea9b3`) | **met** |
| 3 | The flip's own tests, written red-first on `status-flip` | `TestNoCharacterIsCreatedHoldingAConditionBlob`, `TestNoCatalogMonsterHoldsATraitBlob`, `TestNothingGivenByAnAbilityIsACondition` | **not met**: none exist |
| 4 | Sheets offer facts and views | `SheetFactsSuite`, the `HeldStatusView` suite (`6bdb92a7`), and `status`'s `ReadSheet`/`View`/`RulebookSheet` tests | **met** |
| 5 | Every door has its statuses path, and the walk passes | from `rulebooks/dnd5e/resolution`: `go test -race -count=1 ./...`; `TestWalkSuite` (`TestAFinalizedFighterStrikesACatalogSkeleton`) | **met** at `a6d53c54` (pinned to root `4677cfd0`, not to a flip candidate) |
| 6 | Unarmored Defense armor class on the statuses path | `TestUnarmoredDefenseTakesTheHigher`, `TestProjectCharacterShowsTheSameArmorClass` | **met** |
| 7 | Sneak attack dice follow the sheet's level | `TestSneakAttackAtRogueThreeReadsTheSheetsLevel`, `TestSneakAttacksOncePerTurnResetsOnItsHoldersLongRest` | **met** |
| 8 | Traits answer on the dealt amount | `TestImmunityNegatesDamageThroughTheOwnedFold`, `TestAPoisonImmuneSaverTakesNothingFromASpell`, vulnerability through `TestAFinalizedFighterStrikesACatalogSkeleton` | **met** |
| 9 | Undead Fortitude on the statuses path | a fortitude test at the damage door (the courier plan's R7 four) | **not met**: no test by that name at `a6d53c54` |
| 10 | The opportunity attack fires for a created character | `TestLeavingReachOffersTheOpportunityAttack`, `TestAnAskedOpportunityPausesTheStepAndResumes`, `TestADownedReactorTakesNoOpportunityAttack` | **met** for the door. The "finalized character" form (`TestAFinalizedCharacterTakesItsOpportunityAttack`) does not exist: **partly met** |
| 11 | Only the right creature hears (group 8) | `TestAStatusHeldByABystanderChangesNoAttack`, `TestABystandersStatusChangesNoDamage` | **partly met**: saves and checks (`TestABystandersStatusChangesNoSaveOrCheck`) and the one listener table (`TestEachSubjectIsRaisedAtItsListener`) do not exist |
| 12 | Session plays on statuses alone | from `rulebooks/dnd5e/session`: `go test -race -count=1 ./...`; `TestALaunchedRunPlaysOnStatusesOnly` (records its attack, `e32c0b61`); `TestNoGameIsPassedWhileStatusesAreOff` | **met** at `31f308ab` (CI pending) |
| 13 | Session's pieces all merged | P0–P9 commits on `31f308ab` | **met**. P9's concentration-break and area follow-up tests are skipped (`d98c7da0`); they are owed before the flip |
| 14 | Sheets held by hand in session fixtures | the fixtures that build creatures by hand hold neither system | **not met**: listed in design.md's Open. Each such fixture must be given its statuses, or it tests nothing after the flip |
| 15 | The switch goes with the flip | `TestTheGameIsAlwaysPassed`, which replaces the switch tests, in session's flip commit, pinned together with root's flip | **not met**: not written. **Ordering trap:** after the flip, a call with no game runs the legacy path with nothing held |
| 16 | Encounter's sighting shape final | #3138 at `fae711cd` (`SeenCondition` rows); `go test ./...` from `rulebooks/dnd5e/encounter`; session pins it (`f2e7d2b4`) | **met**, pending #3138's review |
| 17 | rpg-api builds on the flipped pins | in rpg-api: `go build ./... && go test ./internal/...`, with the toolkit pins bumped to the flip pair | **not met**: no flip pair exists yet |

## Parallel work and order

| track | tasks | files it owns | runs beside |
|---|---|---|---|
| readers | C0 | `status/host.go` | everything |
| creation | C1, C2 | `character`, `classes`, `fightingstyles`, `monster` | C3, S1 |
| features and casts | C3 → C4 | `features`, `combat/actions`, `spells` | C1, C2 |
| session spine | S1 → S2 | `data.go`, `launch.go`, `statuses*.go`, `land.go`, `given.go` | S3 (after S1) |
| reading | S3, then S4 | the S3 list; `entities.go` | S2, S5 |
| pauses | S5 → S6 | `window.go`, `attack.go`, `landings.go`, `react.go`, `information.go`, `effects.go` | S2, S3 |
| root flip | M1, M2 → M3, M4 → M5; M6 last | `character`, `monster`, `monstertraits`, `combat`, `combatabilities`, `weapons`, `status` (M2) | C0 first; R1–R7 beside |
| deletion | S7 | all of the above | last |

Against the courier: S1 needs only R2 (pushed) and can start now. S2 after
R3 and R9; S5 after R4, R6 and R12; S6 after R7 and R11; S7 after R13.
C3 and C4 are what R9 gives; their unit tests need no courier.

**The one flip.** R2's guard refuses a participant holding statuses at a
door still on the condition path. So a session test that creates a
character through C1 passes only once every door it reaches is flipped.
Session therefore adopts the C1/C2 pins in S3/S4 only after the courier
branch has flipped the doors those tests reach (R6 for an attack, R10 for a
turn, R12 for a move); before then, session tests give statuses by hand
where a door is flipped and keep condition fixtures where it is not. The
walk (plan task 7) runs on all heads together. **This misses the root
module's own readers**: see "The root module's own flip" below, which
replaces this paragraph's order for C1/C2 pins.

## The root module's own flip

"The one flip" above covers resolution's doors and session's pins. It
missed the root module (`rulebooks/dnd5e` minus its nested `encounter`,
`resolution` and `session` modules), whose own readers still read the old
conditions. The creation worker measured it on `8be731ca`: with Finalize
giving no conditions, 25 `character` tests fail; with `AddTraitData` a
no-op, tests fail in `monster`, `monster/monsters` and `monstertraits`.
C1/C2 are therefore pushed additive: creatures hold statuses beside the
old conditions and trait blobs (`8be731ca`; `5b366c94` adds the sheet's
numbers). A door's shape is per call until R13: the statuses path when
any participant holds statuses, legacy otherwise, and a mixed cast is
refused both ways. A creature holding both is refused at every door, so
nothing can be walked until the root module stops giving conditions.

**Rulings this section is built on (lead, after the creation worker's
report).** An earlier version of this section moved root readers onto
statuses. That premise failed: a moved reader gives the old answer only
where every giver gives both, and in play nothing does yet (rage, bless,
shield of faith, dodge, the site statuses session gives). A sheet has no
game, so a sheet-side reader could never load a site status. So:
1. **The sheet never gets a game.** A sheet exposes its facts through
   one call, `SheetFacts()`. Readers live with callers that hold a game:
   the courier, and session through `status.ReadSheet` and a new
   `status.ReadWield`.
2. **Root readers are not moved.** `Character.CannotMove`, `SeenAs`,
   `EffectiveAC` and the rest stay legacy and untouched until they are
   deleted. Each behaviour claim is re-pointed at the caller that takes
   over.
3. **No reader reads both systems.** Two already do:
   `CanMakeMartialArtsBonusAttack` (character, called by session
   `offers.go:449`) and `Monster.CostOfDisengage` (called by session
   `disengage.go`). Both become statuses-only in M5. They read by id,
   with no game: `Find(.., "martial_arts")` and `Find(.., "nimble_escape")`.
4. **The new status view is built beside the old one.** Its rows carry
   `status.RefOf(id)` (`dnd5e:statuses:<id>`). That is a wire change,
   planned below.
5. **M4 (features, casts, abilities) gives statuses beside conditions
   until M5.**

### Every root reader of conditions, and who replaces it

These are the non-test files in the root module, outside `conditions`,
the rulebook's `effects` and `status`, that import `conditions` or name
`ConditionBehavior`, the condition topics or `ACChain`, at `8be731ca`
(from a grep, checked against the seams survey). "Callers outside root"
is a grep of resolution, session and encounter at the same head
(encounter's `CannotMove`/`CannotAct` are its own capability names, not
these methods). **This table is M5's checklist.** A reader is deleted
only when its replacing task is pushed and that task's test, named in
the next table, is green.

| root reader | callers outside root | replaced by (owner task) |
|---|---|---|
| `Character.EffectiveAC`, `Monster.EffectiveAC`, `combat.GetEffectiveAC`, `combat/ac.go` `ACChain` | resolution `projection.go:199`, `strike.go:440` (legacy path) | at a door: R5 (`ArmorClassOf` through the courier). On a sheet in play: S3 (`ReadSheet(held, SheetFacts()).ArmorClass`). Out of play (`character/equipment_display.go`'s AC line, rpg-api's character view): Q11's `status.RulebookSheet` |
| `CannotMove`/`Act`/`Notice`/`Speak` (character, monster) | session `sheets.go`, `offers.go`, `standing.go` | S3 (`ReadSheet.Cannot`); R3 (`Can act` before pricing); R12 (can move) |
| `SeenAs` (character, monster) | session `conditions_seen.go`, `read.go` | S3 (`ReadSheet.Seen`); R1 (`FacetHolderSeen`) |
| `Initiative`, `HitPointMaximumBonus` (character, monster) | session `initiative.go` | S3 (`ReadSheet.Initiative`, `.MaxHitPoints`); R3 (the `Heal` cap reads the max) |
| `ConcentrationHeld`, `ConcentrationQuery*` | resolution `action.go` | R9 (`Find(.., "concentrating")`, the link); S6 (concentration from Saved/Ended) |
| `DescribeSelectedRollContributions` | none outside root | R6/R8 (`Tally`'s overlap); Q9 for any sheet display |
| `GetConditions` (character, monster) | resolution `cast.go`, `contest.go`, `depart.go`, `ended_names.go`, `inform.go`; session `sheets.go` | R2 (the held door loads `Statuses()`); R8, R9, R11 at those doors; S3 |
| `character/attack_definition.go` (`WeaponAttackOverride`), `IsMartialArtsWeapon` in `spend_profile.go` | through resolution's strike | `status.ReadWield(held, facts)` *new* (M2), called by R6 (the courier) only; session does not wire it (R49); `weapons.IsMonkWeapon` (M1) for the catalogue fact |
| `CanMakeMartialArtsBonusAttack` (reads both today) | session `offers.go:449` | M5: statuses only (`Find(Statuses(), "martial_arts")` and `IsMonkWeapon` of the main hand) |
| `Monster.CostOfDisengage` (reads both today) | session `disengage.go` | M5: statuses only |
| `StatusView`'s condition rows (`status_view.go`: `DescribeCondition`, `LinkedCondition`, `MarkDetail`) | rpg-api `orchestrators/character/view.go:249`, `v2/character/character_data.go:200` | M3: status rows beside them (`status.View(held)`), produced in play by S3 and out of play by Q11; rpg-api maps them (A1) |
| sheet numbers through the frame (`TestSheetFactsSuite`'s subject) | resolution's frame | M1 (`SheetFacts().Numbers`, from `5b366c94`'s `Numbers()`); R1 reads it |
| `Character` storage and the bus (`ConditionApplied/Removed/StateChangedTopic`, `ConditionAddressOf`, `ConditionRemovalMatches`), `sheet_keeper.go`, `monster/load.go` subscriptions | resolution (legacy write-back), session (`status_given.go`) | R2 (the held door writes `[]status.Data` back; changes return as values); S2 (`Gone{Status, Link}` against `(id, link)`) |
| `character/load.go` `loadEffects`, `RollerBinder`; `monstertraits/loader.go`, `prepare.go` | none outside root | R2 (load `Statuses()`); R7 (immunity, vulnerability, undead fortitude answer at the damage door; the courier rolls) |
| free reaction firing (the opportunity attack condition on the bus) | resolution `movement.go` | R12 |
| `draft.go` `compileConditions`, `advance.go`, `monster/monsters/*.go` `Must*JSON` | none | M5 stops them; `compileStatuses` and `mustGive` (built) |
| `character/equipment_conditions.go` | none | M4 (equipping gives the thing's status beside); R9 carries it |
| `combatabilities/{dodge,disengage,help,hide}.go`, `features/*` publishes, `rage_named_ability.go`, `refuse_while_holding.go`, `spells/cast.go`, `maintenance.go`, `shillelagh.go`, `combat/actions/attack.go`, `effect.go`, `cast.go`, `information.go` | session (the offer and activation verbs) | M4 gives beside; M5 drops the condition half; R9 carries the giving; S2 gives site statuses. `refuse_while_holding` reads `Find` (by id, no game) |
| `events/events.go`, `scope.go` (`ConditionBehavior`, the topics); `contributions/configured_effects.go` | resolution, session | M6, after R13 and S7 |

**A finding the rulings leave open: M5 cannot delete the readers that the
nested modules' legacy paths still call.** Resolution's legacy door path
lives until R13 and calls `EffectiveAC`, `GetEffectiveAC`,
`ConcentrationHeld` and `GetConditions`. Session calls `Cannot*`,
`SeenAs`, `Initiative` and `GetConditions` until S3/S7. A root head
without those methods fails both modules' builds the moment they pin it.
**Decided (Q12, 2026-12-24):** split the deletion.
- **M5 (the flip)** stops giving conditions. It makes the two dual
  readers statuses-only. It deletes only the readers with no caller
  outside root: `DescribeSelectedRollContributions`, `load.go`'s
  condition half, `monstertraits`, `sheet_keeper.go`, the creation
  halves, and `equipment_conditions.go`'s condition half.
- **M6** deletes the rest once R13 and S7 have removed their callers.

The kept readers are dead for new creatures: after M5 nothing holds a
condition, and release wipes stored data. They still compile, so
resolution and session can bump to M5 without first finishing R13 and S7.

### Root tests: what each claim becomes

Old readers stay untouched until deleted, so their tests stay green and
unchanged until the reader goes. The rule: **a test is deleted only with
its reader, and only after its claim's replacement test, named here, is
green.** Classified by file name and the creation report's runs; the
worker of each deletion confirms per test.

| test file(s) | claim | replacement test (task) | old test goes in |
|---|---|---|---|
| `TestUnarmoredDefenseACTestSuite`, `effective_ac_attached_test.go`, `monster/effective_ac_test.go` | Unarmored Defense sets AC by Con/Wis, not with armor | R5 `TestAFinalizedBarbarianAndMonkAreArmoredByUnarmoredDefense` (shield yes/no per class); C0/M2 `TestReadSheetArmorClassUnarmoredDefense` | M6 |
| `cannot_act_activation_test.go`, `monster/cannot_act_test.go`, `cannot_move_test.go`, `seen_as_test.go` | a held status stops acting/moving; how a creature is seen | C0 `TestReadSheetCannotMoveNamesItsStatuses`, `TestReadSheetSeenAndCompelled`; S3's sheet tests; R3 `TestAnIncapacitatedHolderIsNotOffered` | M6 |
| `concentration_test.go` | one concentration at a time | R9 `TestASecondConcentrationEndsTheFirst`; C4's giving test | M6 |
| `attack_definition_test.go`, `martial_arts_attack_test.go`, `spend_profile_test.go` | shillelagh and martial arts change the weapon; monk weapons | M2 `ReadWieldSuite` (shillelagh's ability and die, martial arts' dex and die); R6/R7 at the door; M1 `TestIsMonkWeaponMatchesTheOldTable` | M5 (`spend_profile`), M6 (the rest) |
| `sheet_facts_test.go` (`TestARogueAtLevelThreeRollsTwoDice`, `TestALevelThreeRogueSavedWithOneDieRollsTwo`, `TestNoWrittenEffectCarriesALevel`) | dice follow the sheet's level, never a saved one | M1 `TestSheetFactsSayRogueLevelThree` and `TestNoHeldStatusCarriesALevel`; R7 `TestSneakAttackDiceFollowTheRogueLevel` | M6 |
| `free_reactions_test.go` | a finalized character stores its free reaction and it fires | `DraftStatusesSuite` (built, stores); R12 `TestAFinalizedCharacterTakesItsOpportunityAttack` (fires) | M5 |
| `status_view_test.go` and the three named status-view tests, `ClericFinalizeSuite.TestStatusProjectionAfterFinalizationAndReload` | a player sees each held effect by name, after reload | M3 `ViewSuite` (`TestEveryRowCarriesTheStatusRef`, `TestTitlesEqualTheOldNames` per class, `TestTheGiverIsTheSource`); S3's sheet row test; A1's mapping test | M6 (with the old rows) |
| `blessed_test.go` | bless adds its die to attacks and saves | R6 `TestBlessAddsItsDieToAttacksAndSavesOnly`; C4 giving | M6 |
| `nobody_rages_twice_test.go` (character, monster), `one_condition_per_identity_test.go`, `features/rage_while_raging_test.go`, `refuse_held_status_test.go` | one rage at a time; refusing while held | status `Again: Ignore` tests (status branch); C1's `withoutHeld`; C3 `TestRefuseWhileRagingReadsStatuses` | M5 |
| `features/rage_test.go`, `rage_named_ability_test.go`, `reckless_attack_test.go`, `bardic_inspiration_test.go`, `combatabilities/dodge_test.go`, `help_hide_test.go`, `spells/cast_test.go`, `linked_delivery_test.go`, `catalog_coverage_test.go` | using it gives the effect; the effect does X | M4's giving tests (beside); the courier table (courier-plan.md, "Test coverage") for what it does | M5 (giving half), M6 (effect half) |
| `monster/monsters/*TraitsLoadedFromData`, `monstertraits/undead_fortitude_attach_test.go`, `effect_scoping_test.go` | traits apply to damage; only the holder hears | R7 `TestImmunityAndVulnerabilityAnswerOnTheDealtAmount` (catalog skeleton, animated armor), R7's fortitude tests; R3 `TestEachSubjectIsRaisedAtItsListener` | M5 |
| `*TraitsIncludedInData`, `TestAnimatedArmorCarriesBothImmunities`, `TestNimbleEscapeContentSuite`, the goblin golden, `TestAMonsterThatSpentNothingSavesNoAccount`, `conditions_test.go` (5), `TestFightingStyleCreationSuite` (8), `TestFighterFinalizeSuite` Archery/GWF | the old blob's content | re-expressed on `Statuses()` (`CatalogStatusesSuite`, `DraftStatusesSuite`, built) | M5 |
| `integration/fighter_encounter_test.go`, `rogue_encounter_test.go`, `rage_helper_test.go` | a fight through the bus | W0 and its siblings in resolution | M5 |
| `composed_fixture_test.go`, `concentration_fixture_test.go`, `named_linked_fixture_test.go`, `linked_source_test.go`, `mark_detail_test.go`, `held_raise_level_test.go`, `load_test.go` (condition half), `roller_binding_test.go`, the rage described/helper files, `monster/condition_removed_test.go`, `held_raise_test.go`, `monstertraits/*` machinery (`attach_noop_internal`, `attach_rollback`, `load`, `loader`, `monster_carries_a_condition`) | machinery (bus, blobs, fixtures, roller, address) | none (law 24) | with the code: M5 if root-only, else M6 |

### The status view on the wire

Today a condition row reaches the player through two paths:
- **v2:** `character.StatusView` → rpg-api
  `v2/character/character_data.go:200`, `ConditionView{Ref:
  refToProto(condition.Ref), Name, Detail, SourceMember}`. The full ref
  passes through, so the web receives `dnd5e:conditions:<id>`.
- **v1alpha1:** `converters.go:1429`. `LoadJSON` of each blob, then
  `DescribeCondition`; it keys `conditionIDToEnum` and
  `conditionIDToFightingStyle` on **the id only** (`loaded.Ref().ID`).

What changes:
- **v2.** The new rows carry `status.RefOf(id)`, so the same proto
  message (`encounterv2pb.Ref{Module, Type, Id}`) carries
  `dnd5e:statuses:<id>`. No proto change. Anything that keys on the
  full ref or on `Type == "conditions"` breaks. In rpg-api I found
  none: a grep of `internal/` for `refs.Conditions.` and `"conditions"`
  finds only the v1alpha1 id switches. In the web, a grep of `src/` for
  the literal `dnd5e:conditions:` finds only `src/concepts/*/fixtures.ts`.
  The same ref change reaches breakdown sources (`RollSource.Ref` from
  R6/R7) and encounter's seen keys (`ConditionKey.ConditionRef`, S3).
- **v1alpha1.** Its id switches keep working, because the status ids
  equal the old condition ids. What changes is where the id comes from:
  `Data.ID` of each held status, not `LoadJSON`.

**Task A1 (rpg-api, one PR on the wave's pins):** map the new rows in
both handlers. v2 sets `ConditionView` from the status rows (ref, title,
giver as `SourceMember`). v1alpha1 reads the held ids and titles from the
same rows and drops `LoadJSON`/`DescribeCondition` (Q8). Tests: the
handlers' converter tests with a fighter holding `fighting_style_dueling`
and a status-held condition; one test asserts the ref type `statuses`.
**Check before W1:** grep the web's live `src/` (not only fixtures) and
the HUD's icon and colour maps for any key on the ref's type.

### Tasks M1–M6

All in `rulebooks/dnd5e` (root module).

- **M1: `SheetFacts()`.** `Character.SheetFacts()` and
  `Monster.SheetFacts()` return `status.SheetFacts{Sheet int` (the
  sheet's own AC, `SheetAC`)`; Armored, Shield bool; Numbers
  map[string]int` (folds `5b366c94`'s `Numbers()`)`; Wielded
  []Wielded{Slot, Item string; Weapon *core.Ref; Monk bool}}`. The type
  is defined in `status`, so the sheet imports `status` and never the
  reverse. `IsMartialArtsWeapon` moves to `weapons.IsMonkWeapon`, and
  `Wielded.Monk` reads it.
  *Tests:* `SheetFactsSuite` (`TestSheetFactsSayRogueLevelThree`,
  `TestNoHeldStatusCarriesALevel`, armored, shield, monk weapon in the
  main hand); `TestIsMonkWeaponMatchesTheOldTable`.
  *Additive:* yes.
- **M2: the readers for callers with a game** (status package; C0
  extended).
  - `ReadSheet(held Held, facts SheetFacts) (SheetRead, error)` gains
    `ArmorClass int` (`ArmorClassOf` over `armor_class` answers).
    **Built** (`status-kinds` `4737289e`).
  - `ReadWield(held Held, facts WieldFacts, numbers map[string]int)
    ([]SourcedUse, error)`, with `SourcedUse{Status, Title string; Use
    Use}`. It returns one entry per status that applies, in held order,
    not merged, so the attack assembly sees who offered what (Martial
    Arts and Shillelagh on one club). **Built** (`2ea7b412`). The courier
    asks the wield; session does not call it (R49).
  - `View(held Held) []StatusRow`, with
    `StatusRow{Ref *core.Ref; Title, Giver string; Have map[string]int}`
    (`RefOf(id)`, `TitleOf`, `With["giver"]`). **Not built yet.**
  - `RulebookSheet(saved []Data, facts SheetFacts) (SheetRead,
    []StatusRow, error)` (Q11, decided). **Not built yet.** Contract:
    - loads `saved` over `RulebookGame()` and returns `ReadSheet(held,
      facts)` and `View(held)` from the one load;
    - it is the only reader for a sheet with no session (rpg-api's
      character view, `equipment_display.go`'s AC line);
    - an id the rulebook does not have fails the whole call, naming the
      id (F6's default), and nothing partial is returned;
    - a `Depends` answer fails as `ReadSheet`'s does;
    - it holds no cache beyond `RulebookGame()`'s.

    Tests: `TestRulebookSheetReadsAMonksArmorClass`,
    `TestRulebookSheetRowsCarryStatusRefs`,
    `TestRulebookSheetRefusesASiteStatusNamingIt`.

  *Tests:* `ReadSheetSuite` adds AC; `ReadWieldSuite`; `ViewSuite`.
  *Additive:* yes.
- **M3: the status view beside the old.** No change to
  `character.StatusView`. The new rows come from `View`: in play through
  session's sheet projection (S3 adds `Statuses []status.StatusRow` beside
  the condition rows), out of play through Q11's `RulebookSheet`. rpg-api
  maps them in A1.
  *Additive:* yes, until M6 deletes the old rows.
- **M4: using an ability, a cast or an item gives a status beside its
  condition.** This is C3 and C4 as written, plus `combatabilities`
  (dodge, disengage, help, hide) and `equipment_conditions.go`, on the
  `feat/status-features` worker's branch. Both the status and the
  condition are given, so a creature using one is mixed and refused at
  the doors until M5. That does not change what can be walked, since
  nothing can be walked before M5.
  *Tests:* each giving's id and `With` (C3/C4's lists).
- **M5: the flip commit.**
  - Finalize, Advance, the catalog and M4's givers stop giving
    conditions and trait blobs.
  - `CanMakeMartialArtsBonusAttack` and `CostOfDisengage` become
    statuses-only.
  - The cleric's sheet pools go (F2).
  - The readers with no caller outside root are deleted, with their
    tests (Q12).
  - New tests: `TestNoCharacterIsCreatedHoldingAConditionBlob` (every
    class, Finalize and Advance to 3), `TestNoCatalogMonsterHoldsATraitBlob`,
    and `TestNothingGivenByAnAbilityIsACondition`.
- **M6: the old readers and package go.** These are the readers kept by
  Q12, `StatusView`'s condition rows, `conditions`, the rulebook's
  `effects`, `combat/ac.go`, `events`' `ConditionBehavior` and topics,
  and `contributions/configured_effects.go`. M6 runs after R13, S7 and
  A1, and is the last commit of the wave.

**What must be true before M5 lands (checkable).** The line-by-line
checklist with a named test or command each is in "Session's remaining
work" → "Before the flip commit"; the list below is its summary.
1. M1–M4 are pushed and the module is green.
2. For every row of the reader table that M5 deletes or changes, the
   replacing task is pushed and its replacement test (test table) is
   green. That means R7 (traits, fortitude), R12 (the free reaction
   fires), R3 (the listener table), C3's refusal test, and the
   status-branch `Again` tests.
3. For every reader M5 keeps (Q12), its replacement exists by M6.
   This is not an M5 gate.
4. C0's `RulebookGame` and `FreeReactions` exist, and C1's TODOs point
   at them.
5. F2, Q11 and Q12 are decided (2026-12-24).
6. `go test ./...` from `rulebooks/dnd5e` is green and `golangci-lint`
   is clean.
7. Resolution and session bump to M5's head only when every door their
   tests reach is on statuses: R5–R7, R10 and R12 for resolution, and S1
   and S4 for session (the NPC mint stops writing `FreeReactions` blobs).

### The first walks, and the order

**W0: the smallest walk, recommended first; no flip.** A resolution test,
`TestAFinalizedFighterStrikesACatalogSkeleton`:
- Resolution pins the creation head and finalizes a dueling fighter
  wielding a warhammer one-handed.
- It takes the catalog skeleton (vulnerable to bludgeoning).
- A test helper, `statusesOnly`, clears `Conditions` and the trait blobs
  from both creatures' data before loading.
- It runs one Strike through `Resolve`.
- In play: `dueling` (+2, `NoCrit`), `vulnerability` (doubled after the
  bonus), and `opportunity_attack` held and silent.

*Needs:* M1 (R1 reads `SheetFacts()`), and R1, R3, R5, R6 and R7 (R2 is
built). No session and no rpg-api. It proves the courier on creatures
created for real, and `statusesOnly` is the bridge every R-task test uses
until M5 deletes it.

**W1: the first live walk on :3030.** Create a fighter in the web, enter a
site, and attack a skeleton beside you. The script moves the fighter into
reach and nobody leaves reach, so no offer is posed.

*Needs:*
- toolkit root: C0, M1, M2, M4, M5;
- resolution: R1, R3, R5, R6, R7, R10, R12;
- session: S1, S3 (session's own sheet reads must stop reading conditions
  before the sheets hold none), S4;
- rpg-api: a pin bump. Without A1 the character view shows no statuses:
  acceptable for W1, not for W2.

*Check before W1:* whether the web's action menu previews through a
resolution door (`AssessActionEffects` via session's information). If it
does, R11 joins W1's set.

**Order:**

| step | toolkit root | resolution | session / rpg-api | walk |
|---|---|---|---|---|
| 1 now | C0; M1, M2 | R1, R3 | S1 | |
| 2 | M4 (beside) | R5, R6, R7 + W0 | | **W0** (test) |
| 3 | | R10, R12, R9 | S3 (with M3's rows), S4 | |
| 4 | **M5** (gates above) | bump to M5 | bump to M5 | |
| 5 | | (R11 if the menu needs it) | rpg-api pin bump | **W1** on :3030 |
| 6 | | R4, R8, R11 | S2, S5, S6; A1 | W2 (offers, saves, abilities, site statuses, the status view) |
| 7 | M6 | R13 | S7 | the wave's walk |

## Requirement coverage

| requirement | task(s) | proof |
|---|---|---|
| Session builds `*status.Game` per verb | S1 | `TestEveryResolutionEntryIsGivenTheGame` |
| Law 19: a game keeps its site statuses; the rulebook's are never saved | S1 | `TestARunningGameKeepsItsStatusesAfterTheSiteChanges`, `TestARulebookFixReachesARunningGame` |
| Creatures created holding statuses with the numbers they need | C1, C2, S4 | the `DraftStatusesSuite`, monster and spawn tests |
| A giving without its number is refused, never defaulted | C0, C1, C3, C4 | each creation test gives through `RulebookGame().Give`; `TestTheUsesAreGiven` (status) |
| Session owns no rules | C0, S3 | every held read goes through `ReadSheet` or an id lookup |
| Site statuses given by id; one road for round counts | S2 | `TestAGivingCarriesItsLink`, `TestTheRoundCountIsArmedOnce` |
| Status offers paused and answered; NPCs answer yes | S5 | `TestAMonstersProtectionFiresWithoutAPause`, `TestAPlayersProtectionIsAskedOfThatPlayer` |
| Law 14 at the seam: preview rows are the rulebook's | S6 | `TestThePreviewRowsAreTheRulebooksRows` |
| Law 24 for session and creation | S7, task 7 | the import test |
| Cross-project acceptance: an unseeded character from creation through sheet reads, offers, rest | C1, S1–S6, walk | the walk on :3030 (pending until then) |

## Provider/consumer seams

| provider | consumer | contract | availability | proof |
|---|---|---|---|---|
| `status.Rulebook()`, `NewGame`, `Data`, `ToData`, `Load` | S1, C1–C4 | the game and saved statuses | pushed `154f4ee4` | S1 suite |
| `status.CompileStatus` (task 3) | S1 | `CompileStatusOutput.Site` merged into `GameInput.Site` | pushed `8629c50c`, not on status-kinds | `TestLaunchSavesTheSitesStatusesCompiled` |
| C0 | S3, S4, C1–C4 | `FreeReactions`, `LoadHeld`, `ReadSheet`, `RulebookGame` | not built | `HostSuite` |
| C1, C2 | S3, S4, resolution tests | characters and monsters with `Statuses` | not built | the creation suites |
| C3, C4 | R9 | `EffectProfile.Status{ID, With}` | not built | R9's giving tests |
| R2 | S1 | `Input.Game`, entry `Game` fields | pushed `b085550f` | S1 suite |
| R3 | S2 | `Output.Acts`, `StatusRoundCountChanges` from `Count` | courier plan | S2 suite |
| R4 | S5 | `PauseStatusOffer`, `Chooser` | courier plan | S5 suite |
| R7 | S6 | concentration on `Saved`/`Ended` | courier plan | S6 suite |
| R9 | S2 | `GiveStatus` by id, kept pair | courier plan | S2 suite |
| R11 | S6 | `[]status.Row` on `InformAttackOutput` | courier plan | S6 suite |
| S3 `StatusNames()` | rpg-api | replaces `ConditionNames()` for `dungeonspec` / `readback` | this PR | rpg-api's own PR |
| encounter | S2, S3 | `ConditionKey`, `ActivationResult`, `StatusShown` unchanged in shape; refs now `dnd5e:statuses:<id>` | unchanged | encounter suites untouched |

## Plan checks and findings

- Every task names its tests and asserts behaviour the old code or the
  status godoc pins; no test asserts a question below.
- Finding: no class grant gives `brutal_critical` or `improved_critical`
  today, and the catalog's zombie and wolf hold no `undead_fortitude` or
  `pack_tactics`. Nothing to port; F1 asks whether to add them.
- Finding: `CompileStatus` bakes a giving's `rounds` into the compiled
  status, so one site id given with two different `Until` rounds cannot
  share one entry (Q2).
- Finding: `CompileStatus` writes a site `concentrating`, and `NewGame`
  refuses a site id that is a rulebook id; task 4's spells already give a
  rulebook `concentrating` by name (Q3).
- Finding: `report-compile.md` asks two things of the courier that belong
  in its expectations: raise `dropped_to_zero` before `hurt` on a lethal
  blow, and raise no `hurt` for a blow of 0. Both are R7's.

## Exports other packages call, and what replaces each

Every exported name in `conditions` that another package calls, with its
owner and replacement. The list is part 4 of the independent
reconciliation, checked against `origin/main` callers. Resolution's own
machinery is in courier-plan.md ("Resolution's exports, and what replaces
each"). Every name here is deleted with `conditions` (S7). Its callers
move first, in the task named.

**Already named on the status branch:**

| export (callers) | replacement | task |
|---|---|---|
| `CannotAct`/`Move`/`Notice`/`Speak` (character, monster) | `CannotAny`, through `ReadSheet` | C0, C1, C2 |
| `SeenAs` (character, monster, status) | `SeenFrom`, through `ReadSheet` | C0, C1, C2 |
| `DecodeCommanded`, `CommandedConditionData` (session) | `CompelledBy`, through `ReadSheet` | S3 |
| `WeaponAttackOverride` (character, `combat/weaponattack`) | `UseOf` | C1 |
| `LoadJSON`, `CreateFromRef` (character, combatabilities, events, monster, monstertraits, resolution, session) | `Game.Load`, `Game.Give` | C1–C4, S1–S4, R2 |
| `New*Condition` (combatabilities, features, resolution) | `Give` by id | C3, R9 |
| `Must{Immunity,Vulnerability,NimbleEscape}JSON` (`monster/monsters`) | `AddStatus` with `$type` | C2 |
| `InspiredDie`/`InspiredName` (features) | giving `inspired` with `$die` | C3 |
| `RagingBindings`/`RagingDamageBonus` (features) | the feature gives `damage_bonus` | C3 |

**Not named on the branch until now:**

| export (callers) | owner | replacement | task |
|---|---|---|---|
| `HoldsRef` (features `refuse_while_holding`, monster, session `sheets`/`inspiration`/`participation`) | status | `func Find(saved []Data, id string) (Data, bool)`: the first held status with that id. One lookup; the caller reads `Link` or `With` from it when it needs more than "held". | C0; callers in C2, C3, S3 |
| `FreeReactions`, `FreeReactionRefs` (character, resolution, session) | status | `func FreeReactions() []Data` (`[{ID: "opportunity_attack"}]`). The ids, where a caller wants only ids, are `Data.ID` of each. | C0; callers in C1, S4, R12 |
| `ConcentrationHeld`, `ConcentrationQuery*` (character, `resolution/action.go`) | status (the status), resolution | the rulebook's `concentrating` status (Q3), read with `Find(saved, "concentrating")`. What is concentrated on is the found status's `Link`, the casting's link. Casting a second concentration spell ends the first through the courier's giving (`End{Link}` on the old link before the new giving). | status task 4 (writes it); C4 (spells give it); R9 (resolution reads `Find`); the character's old reader stays until M6 |
| `HeldAddresses`, `ConditionAddressOf`, `ConditionRemovalMatches` (character, monster, resolution `frame.go`, session `conditions_seen`, `status_given`) | status, character, monster | the address of a held status is `(Data.ID, Data.Link)`. Removing one is the held door's write-back (R2: the sheet's `[]status.Data` is replaced whole). Session compares a result's `Gone{Status, Link}` against it. Resolution's frame addresses through the held door. No new function in `status`. | R2, S2, S3 |
| `DescribeCondition`, `DisplayFor`, `StatusNames`, `InstanceDetailOf`, `MarkDetail`, `Display` (rpg-api, character `status_view.go`, features, resolution `depart`/`activation`/`contest`/`give_status`, session) | status, character | the title is `status.TitleOf(held, id)` over the loaded statuses. The detail is `Rows` for what it does. The giver is `With["giver"]` (the courier's `GiverHole`). The table session needs is `StatusNames()` (S3's read table). The rows a player sees are `status.View(held)` (M2), built by a caller with a game, beside the old `StatusView` rows (M3). | M2, M3, S3; R9 (resolution's departure detail is `Gone.Why` + `TitleOf`) |
| rpg-api `conditions.LoadJSON` + `conditions.DescribeCondition` (`internal/handlers/dnd5e/v1alpha1/character/converters.go:1429-1433`) | rpg-api, against character | the handler stops reading condition blobs. It maps the status rows (M3; "The status view on the wire", A1). `conditionIDToEnum` and `conditionIDToFightingStyle` keep working, because the status ids equal the old condition ids (`fighting_style_dueling` and the rest). The opaque `source`/`duration` read from the blob goes: source comes from the view, and duration from session's round counts. One rpg-api PR, on the toolkit wave's pushed pins. | A1 (Q8) |
| `DescribeSelectedRollContributions` (character, monster) | status | the oldest-of-a-kind selection is `Tally`'s overlap, done in the courier. For the sheet, the contributions shown are `Rows` over `Held.Ask` on `rolled` with the roll kind. | C0 adds `ReadSheet`'s rolls only if a caller still shows them (Q9) |
| `Initiative`, `InitiativeContribution`, `HitPointMaximumBonus`, `HeldBonusInput` (character, monster, session `initiative.go`) | status | `ReadSheet(held).Initiative` and `.MaxHitPoints`, each `[]Sourced{Status, Title, Amount}`. Session's `modifiersFor` takes `[]status.Sourced` (`RollSource{Name: Title}`, ref from `Status`). The sheet's own readers stay until M6. | C0; S3; R3 |
| `RollerBinder` (character `load.go`, monstertraits) | courier | nothing replaces it: no status rolls. The courier rolls with the verb's `Input.Roller`. Loading stops binding. | C1, C2 delete the binding; R7 rolls |
| `IsMartialArtsWeapon` (character `spend_profile.go`; the facts maker for `FacetMonkWeapon`) | `weapons` | `weapons.IsMonkWeapon(ref *core.Ref) bool`, moved, not rewritten. It is a catalogue fact, not a status. Until C1 lands it, R1's facts maker calls the old function, and R13's import test fails if it still does. | M1 (moves it); R1 (calls it) |
| `HeldWeapon`, `ShillelaghConfig` (spells `shillelagh.go`, character `casting.go`) | spells | the cast gives `shillelagh` with `With{"slot": s, "item": id}` for one weapon. `spells.HeldWeapon` stays spells' own type, as the cast's candidates. The old config carried every candidate, but the status names one (F5). | C4 |
| `SanctuaryCondition`, `SanctuaryName`, `ErrWardWithoutDC`, `GuidedCondition`, `OpportunityAttackCondition`, and resolution's application and definition machinery | courier | courier-plan.md, "Resolution's exports, and what replaces each". | R2–R13 |

Not counted: `MartialArtsInput`, `SneakAttackInput`, `UnarmoredDefenseInput`
and their constructors are called only from an rpg-api worktree devseed,
not from rpg-api main.

## Open questions, each with a recommendation

- **Q1: where the site's compiled statuses are saved.** `SessionData` or
  `EncounterData`. **Recommendation: `SessionData.Statuses`.** The session
  is the table (it holds sheets, NPCs and tables), nothing in the encounter
  reads a status (`status_landing.go`'s own law), and a site status is read
  only by the verbs session runs.
- **Q2: one id given with different rounds.** `CompileStatus` bakes the
  giving's `rounds` into `Count.Rounds`. **Recommendation:** ask the
  compile owner to write `Count{RoundsFrom: "rounds"}` and have the giving
  pass `With{"rounds": N}` from the line's `Until`; until then, S1 refuses
  a site whose same id carries two different `Until`s, naming both paths.
- **Q3: `concentrating`, the rulebook's or the site's.** **Recommendation:
  the rulebook's.** Task 4 writes it once (save on `hurt` at DC 10 or half
  the damage, ability `$ability`, `End{Link, To: everyone}` on `Ends`, ends
  on `dropped_to_zero`), the spells and `CompileStatus` both give it by id,
  and `CompileStatus` stops emitting a site entry. Otherwise the first site
  with a concentration status fails `NewGame` once the rulebook adds it.
- **Q4: where the sheet questions are read.** Session could ask
  `Held.Ask` itself. **Recommendation: `status.ReadSheet` (C0).** The
  questions and their readers (`CannotAny`, `SeenFrom`, `CompelledBy`,
  `Tally`) are the rulebook's; the seam only maps the answer.
- **Q5: an item carrying a status from another game.** A thing's
  `StatusGiving.Defined` travels with the item; a game knows only the
  statuses compiled at its launch. **Recommendation:** compile, at launch,
  every status a thing in the site or in a launching party member's
  inventory defines; a status the game does not have is refused when given
  (`Game.Give`: "the game does not have …"), never compiled late. This is a
  missing-data default, so it is F3.
- **Q6: the cost of a game per verb.** `NewGame` encodes the rulebook's 43
  statuses each time. **Recommendation:** measure in S1 against the test
  budget and the live keep's verb times; if it costs more than a
  millisecond, the status owner caches the rulebook's encoded form behind
  `NewGame` (a fix to the rulebook still reaches the next process).
- **Q7: who answers an offer for a character no player is seated at.**
  **Recommendation: yes, as for a monster.** A seated player is asked.
- **Q8: rpg-api's character handler reads condition blobs directly.**
  It calls `conditions.LoadJSON` and `conditions.DescribeCondition`.
  **Recommendation:** A1: rpg-api maps the status rows (M3) instead, in
  one rpg-api PR on the wave's pushed pins. The toolkit cannot delete `conditions` (S7) until no
  tagged rpg-api build needs it. Pins make that safe, but the delete
  should not be tagged before rpg-api has a branch off it.
- **Q9: does anyone still show selected roll contributions on a sheet?**
  `DescribeSelectedRollContributions` feeds character and monster.
  **Recommendation:** C1 and C2 check their callers. If the only reader
  is the roll itself, delete it with the courier's `Tally`. If a sheet
  shows it, C0 adds `ReadSheet.Rolls []Sourced` from `Held.Ask` on
  `rolled`.
- **Q10: where the monk-weapon predicate lives.** **Recommendation:
  `weapons.IsMonkWeapon`.** It is a fact about the catalogue, not about a
  status. Both the facts maker and character's strike costing read it,
  and `status` should not import the weapon catalogue for one predicate.

- **Q11: the sheet out of play. DECIDED 2026-12-24 (lead; the
  operator's to overturn on rpg-project#1932): yes, as recommended;
  built in M2 with the contract there.** rpg-api's character view and
  `equipment_display.go`'s AC line read a sheet with no session and so
  no game, and the sheet itself never gets one. **Recommendation:**
  `status.RulebookSheet(saved []Data, facts SheetFacts) (SheetRead,
  []StatusRow, error)` (M2). It loads over `RulebookGame()` and returns
  `ReadSheet` and `View` in one call, and rpg-api calls it with
  `Statuses()` and `SheetFacts()`. A site status held out of play is an
  error naming its id (fail closed, F6).
- **Q12: what M5 may delete. DECIDED 2026-12-24 (lead; the operator's
  to overturn): yes.** M5 stops giving conditions and deletes only the
  readers with no caller outside the root module. M6 deletes the rest
  once resolution (R13) and session (S7) no longer call them.
  Resolution's legacy path (until R13) and
  session (until S3/S7) still call `EffectiveAC`, `GetEffectiveAC`,
  `Cannot*`, `SeenAs`, `Initiative`, `ConcentrationHeld` and
  `GetConditions`. **Recommendation:** M5 deletes only the readers with
  no caller outside root. M6 deletes the rest after R13 and S7. Kept
  readers are dead for new creatures but compile, so the nested modules
  can bump to M5 before their own deletions.

## For the operator to rule

- **F1 (gameplay eligibility).** Zombies have no Undead Fortitude and
  wolves no Pack Tactics in the catalog, and no class grant gives Brutal
  Critical or Improved Critical. All four statuses now work. Add them to
  the catalog and the grants in this wave, or keep the catalog as it is?
  Recommendation: keep the catalog as it is in this wave (port, not
  extend) and open a small issue per creature.
- **F2 — DECIDED 2026-12-24 by the session driving the wave (design
  R26), the operator's to overturn; no longer a gate on M5.** The uses'
  one home is the status's own pool, sized by the giving's `uses`,
  resized at a long rest; the sheet's count goes at M5.
  (missing-data default, behaviour) Warding Flare's and Wrath's
  uses move from the sheet's pools to the status pool, sized at creation
  by the Wisdom modifier. A Wisdom change mid-day cannot resize it without
  a new word. Recommendation: resize at the next long rest (the cleric
  report's), and remove the sheet pools.
- **F3 (missing-data default).** Q5: what a game does with an item whose
  status it was not launched with. Recommendation as Q5.
- **F4 (behaviour).** `CompileStatus` always starts the next-turn count;
  the old resolution armed it only outside a fight. Recommendation: the
  host keeps arming it only outside a fight (`land.go` unchanged), so a
  turn start inside a fight still ends it first, as today.

- **F5 (gameplay eligibility).** Shillelagh's old configuration carried
  every held club or quarterstaff, and the status names one `$slot` and
  `$item`. A caster holding two eligible weapons must pick one.
  Recommendation: the cast takes the weapon as its target (one giving);
  with one candidate it is picked without asking. This matches the
  spell's "a club or quarterstaff you are holding".

- **F6 (missing-data default).** Can a site status outlive its run
  onto a sheet read out of play (a curse carried home)? Today every site
  status ends on `run_ended`. Recommendation: no. Out of play, a site
  status is an error naming it (Q11), and a status meant to travel is
  written into the rulebook. **Built as the default until ruled.**
  **What a player would see:** if a site status somehow survived its run
  (a bug, or a future status that does not end on `run_ended`), that
  character's sheet would not open outside a game. rpg-api's character
  view would return an error naming the status id, and the player would
  see a failed load of that character rather than a sheet missing the
  status. Inside a game nothing changes: the game knows its site's
  statuses.

## What I did not read

- The bodies of most session files beyond the lines cited; `act*.go`,
  `table_*.go`, `sharing.go`, `turn*.go`, `move.go` past their
  resolution calls. The list of files that set `Game` comes from a grep of
  resolution inputs and `Participants:`, not from tracing every verb.
- `spells/` (C4 is written from the status godoc and the cleric and
  spellsclocks reports, not from the spells' code), `kits`, and the
  `dungeonspec` / `readback` hosts of `ConditionNames`.
- rpg-api; `encounter` beyond `SheetFacts` and the shapes named.
- Nothing was built or run.
