# How It Plays: Use Cases in Sequence

**Companion to** [`resolution/ARCHITECTURE.md`](../../rulebooks/dnd5e/resolution/ARCHITECTURE.md).
That doc is the *structural* map — what the parts are and where a rule lives.
This one is the *temporal* map — what actually happens, in order, when a verb
runs. One use case per section; each new capability wave adds its case in the
same PR that makes it true (the co-location rule).

Every case carries an honest badge, because a use-case doc that reads the same
whether or not the feature exists is a named defect class here:

- **SHIPPED @ \<versions\>** — this sequence runs today; the diagram is
  checkable against the code and its tests.
- **DESIGNED — wave N** — the vocabulary supports it and the diagram shows the
  intended shape; nothing runs yet.

---

## UC-1 — A character swings a sword · SHIPPED @ session v0.27.0 / resolution v0.12.0

The bread-and-butter path (`session/attack.go`): rpg-api calls one verb with
IDs, and everything between — compile, bus lifetime, machine, chains — happens
inside a single `Resolve` and dies with it. This is ADR-0038 end to end.

```mermaid
sequenceDiagram
    autonumber
    participant API as rpg-api (host)
    participant S as session (seam)
    participant R as resolution
    participant M as Strike machine
    participant B as bus + chains

    API->>S: Attack{Session, Attacker, Target}
    S->>S: openForWrite — load session + encounter blobs via host repositories
    S->>S: character.AssembleAttack(sheet, weapon, cost) — pure data
    S->>R: Resolve(world + cast + resolution.NewAction(definition))
    activate R
    R->>B: create the bus + instrumented surface
    R->>B: attach loop — Raging, Prone … stamped via BusForEffect
    R->>M: Start — validate definition, participants, range, conditions
    R->>R: pay declared cost
    R->>M: drive
    M-->>R: yield Gather(attack chain)
    R->>B: run chain → to-hit breakdown (prof, Bless, prone's range split …)
    M->>M: roll vs target AC → HIT
    M-->>R: yield Gather(damage chain)
    R->>B: run chain → damage fold (Rage +2, immunity, resistance …)
    M->>M: apply damage to the target
    opt ordered ConditionApplication with a SaveGate
        M-->>R: yield Request(contest)
        R->>R: save machine rolls the gate (DC as data, ADR-0039)
        R->>M: outcome — on fail, the consequence lands as condition data
    end
    M-->>R: Done
    R->>B: teardown — nothing survives the call
    deactivate R
    R-->>S: Output{World', DirtyCharacters, DirtyMonsters, Outcome, Hooks}
    S->>S: adopt(World') — the returned world is the only true one now
    S->>S: record the beat, save dirty sheets, commit
    S-->>API: AttackOutput — roll, total, AC faced, hit, damage
    S-->>API: EventStruck on the stream — how everyone else hears
```

What each hop proves:

- **1–3**: the seam takes IDs and blobs only; character assembly produces the
  same inert definition monster factories author directly.
- **6–7**: the one place a bus is born; the attach loop stamps attribution, so
  "this effect subscribed nothing" is an assertable fact in `Hooks`.
- **9, 12**: the machine never touches the bus — it *yields* `Gather` and the
  driver runs the chain. R6 by construction.
- **15–17**: a contested rider is data (`SaveGate`), not a branch in the
  machine. (Reachable via monster actions today; v1 refuses monster
  *attackers* at the seam by name — that case belongs to the behavior work.)
- **19–24**: teardown, adopt, record, save. The host learned nothing about
  rules; the stream — not the RPC response — is how the table hears about it.
- **Preflight before payment**: invalid range or condition declarations roll
  nothing and consume nothing. Resolution charges the caller-supplied cost only
  after `Start` succeeds.

---

## UC-2 — The wizard's Shield: an attack that pauses · DESIGNED — wave 5 (Pose)

The case the whole shape was built for. An orc's attack roll *hits* the
wizard; a reaction window opens **between the roll and the damage**; the
wizard casts Shield (+5 AC until their next turn), and the hit becomes a miss.
The pause is real — it survives the RPC returning, and even the process dying —
because a suspended resolution is nothing but data.

```mermaid
sequenceDiagram
    autonumber
    participant W as wizard's client
    participant API as rpg-api (host)
    participant S as session (seam)
    participant R as resolution
    participant M as Strike machine
    participant L as interrupt ledger (data)

    API->>S: Attack{orc → wizard}
    S->>R: Resolve(…)
    R->>M: drive
    M-->>R: yield Gather(attack) — the driver runs the chain
    M->>M: roll 16 vs AC 13 → HIT
    M-->>R: yield Pose — "you are hit. React?"
    Note over R,L: every yield is a legal suspension point —<br/>the machine's fields are its only state
    R-->>S: suspended — frozen machine + window, as data
    S->>L: persist the ledger + frozen resolution
    S-->>API: response — a pending window for the wizard
    API-->>W: reaction prompt (event stream)
    Note over W,API: seconds pass — or the server restarts.<br/>Nothing is lost, nothing is running.
    W->>API: cast Shield
    API->>S: Answer{window, choice}
    S->>L: load the ledger + frozen resolution
    S->>R: resume
    R->>R: rebuild the bus, re-attach effects + Shield (+5 on the AC chain)
    R->>M: resume at the exact yield
    M->>M: re-check: roll 16 vs AC 18 → MISS
    M-->>R: Done — the damage phase never runs
    R-->>S: Output — Shield persisted on the wizard's blob
    S-->>API: stream: the hit became a miss
```

Why this is drawn now, before it runs:

- **6–8**: `Pose` is the one step kind not yet driven — it arrives with wave 5
  reactions. The custody it needs (`play/interrupt`: Pose, Answer, PendingFor,
  a validated persisted ledger) already exists and must not be rebuilt.
- **7, 13–16**: "re-enterable by construction" is already pinned in shipped
  machines — this diagram is that property paying off, not new design.
- **15**: the bus died with the first call; resume makes a *new* one and
  re-attaches from data. There is no session process to keep alive.
- **17–18**: order matters and the machine owns it: miss means the damage
  phase never runs. That sequencing is exactly why Strike is a machine and
  Shield is a chain subscriber — check ARCHITECTURE.md's "where a rule lives"
  table.

---

## UC-3 — A player palms a die at a table · SHIPPED @ rules v0.304.1 (session v0.277.1; rpg-api dev serves rules v0.313.0 / session v0.285.1)

Lady's Favor, written at a site. Alice's roll is under her cup and she palms one die. `palm` is the game's own move, written `does: { turn: cup, pick: any, to: [3, 1] }`, `asks: { skill: sleight-of-hand }`, `pays: { palm-uses: 1 }`. The structural map of the same path is [table-games.md](components/table-games.md).

```mermaid
sequenceDiagram
    autonumber
    participant W as Alice's browser
    participant API as rpg-api
    participant S as session Manager.TableMove
    participant T as tableplay.Turn
    participant E as handplay (play/game + play/pieces)
    participant H as session tableHost

    W->>API: TableMoveRequest{turn: {index, face, move: "palm"}}
    API->>S: TableMoveInput{Kind: turn, Index, Face, Move}
    S->>S: lock the run, load the sitting, build tableHost (Door, Checker, statuses)
    S->>T: Turn(data, member, move, index, face, host)
    T->>E: load: rulesOf, then handplay.Load (rules built once)
    T->>T: refuseSeat, the cup is hers (ErrNoCup), cheatNamed("palm")
    T->>T: mayCheat: her palm-made count is under palm-uses' start (no limit with no such score)
    T->>E: checkTurn → Table.TurnOf judges the die and the face (nothing rolled, nothing paid)
    T->>H: Would(pay: one use of palm-uses) — asked only when the game writes that score
    T->>E: openAsk(palm) → carryOut → pieces Board.Turn sets the face, the game waits on the ask
    T->>H: Do(pay) → tableDoor.Pay → resolution.Pay spends the use from the game's pool
    T->>H: Read(skill_check: sleight-of-hand), at disadvantage if she watches → tableChecker.RollSkill
    T->>E: answerAsk(total)
    opt she watches and this is her first palm of the hand
        T->>H: Read(remake_at_disadvantage) — her standing watch is made again, worse
    end
    T->>E: AddToScore(palm-made) — the count mayCheat reads, and a later watch reads
    T->>H: compare: each other seat's watch score, or Read(passive_score: perception)
    T->>T: record the steps: turned (Alice alone), compared (record only), spotted (each player who beat it)
    T->>T: a guard who beat it is told caught (tell), inside the verb
    T-->>S: TurnOutput — the steps come back together, in this order, with the data and wallets
    S->>S: apply wallets, save the sitting and sheets, record table_step beats by audience
    S-->>API: TableMoveOutput{Table: Alice's view, Offers: Alice's moves}
    API-->>W: TableMoveResponse (tableconv) — and each step on the act stream as a TableStepAct
```

What each hop proves:

- **6–9: every refusal comes before any roll or payment.** These are the seat, the cup, the move's name, uses left, and the die and face. `Table.TurnOf` is the one rule for a turn: the offer, the judgement before the roll and the turn itself all read it. The Door is asked "would you?" before the face moves.
- **10–12: the face turns, then the use is paid, then the skill is rolled.** A `Do` holds until the verb returns, and is dropped if the verb fails. A palm never hands anyone a second roll.
- **7, 9, 11: a use is paid only when the game counts uses.** With a `palm-uses` score, each palm pays one use through the Door, up to the score's start. With no such score, a palm is free and unlimited.
- **12, 14, 15: watching and palming cost each other.**
  - A palm made while watching is rolled at disadvantage.
  - The standing watch is made again, worse, on the first palm of the hand.
  - A watch made after a palm in the same hand is rolled at disadvantage; it reads the count added at 15.

  These are the table's rules for any face-turning move, not the author's words.
- **17–19: who is told what.** The turned step goes to Alice alone. The compare is kept, told to no client. Each player whose score beat the palm is told, naming Alice; Alice is never told who caught her. A tie goes to the cheater. A guard who beat it is told `caught` through the teller before the verb returns.
- **21–22: the server judges, the clients copy.** rpg-api passes the move's name as sent. The web sends the name its offer gave.

---

## UC-4 — A drinker fails a save · SHIPPED @ rules v0.304.1 (session v0.277.1; rpg-api dev serves rules v0.313.0 / session v0.285.1)

The drinking contest, written at a site. It has no pieces. Its one move is `drink: { onYourTurn: true, asks: { save: constitution }, sets: drinks, outBelow: dc }`, and its effect is `on: [{ moment: ask_failed, move: drink, to: the_player, give: { status: tipsy } }]`. The table has no code for this game. It plays on the verb `Play`, which makes any move this kind of game offers, and on table code every game shares.

```mermaid
sequenceDiagram
    autonumber
    participant W as Bram's browser
    participant API as rpg-api
    participant S as session Manager.TableMove
    participant T as tableplay.Play
    participant E as handplay (play/game)
    participant H as session tableHost

    W->>API: TableMoveRequest{play: {move: "drink"}}
    API->>S: TableMoveInput{Kind: play, Move: "drink"}
    S->>S: lock the run, load the sitting, build tableHost (Door, Checker, statuses)
    S->>T: Play(data, member, move, host)
    T->>T: refuseSeat, he is in the hand, mayPlay: the game offers "drink" to him now
    T->>H: wouldEffects: Would(give_status: tipsy) — before any roll
    T->>E: openAsk(drink) — the game waits on the ask
    T->>H: Read(saving_throw: constitution) → tableChecker.RollSave → resolution.RollSave
    T->>T: record the steps: saved (everyone: seat, move, total), save_working (Bram alone)
    T->>E: Answer(total) → below dc: ask_failed, then he is out
    T->>T: record the step: out (everyone)
    T->>H: doEffects, because the failed save put him out: Do(give_status: tipsy) → tableStatuses.give → askStatus
    T->>E: finish → playAuthored: each guard whose turn follows is told his turn and asked which move to make, then drinks with his own save and steps, and the status if he fails
    T->>E: the hand ends: with one left, settleIfReady settles the kitty, with none left, the engine voids the hand (HandVoided) and the kitty carries
    T-->>S: PlayOutput — the steps come back together, in this order, with the data and wallets
    S->>S: apply wallets, save the sitting and sheets, record table_step beats by audience
    S-->>API: TableMoveOutput{Table: Bram's view, Offers}
    API-->>W: TableMoveResponse, steps as TableStepActs
    Note over W,H: Next hand, his drink is a save at disadvantage — when the site's tipsy writes `disadvantage: saves`.<br/>The rulebook reads the held status inside resolution.RollSave, the table asks nothing new.
```

What each hop proves:

- **6: a change is asked before the roll.** If the host would not give the status, the move is refused with nothing rolled.
- **8–9: the total is public and the working is private.** Everyone sees the seat, the move and the total. Only the roller sees the working. For a guard the working is record only.
- **10–11: the game judges, not the table.** `outBelow: dc` is the game's own rule. The table records what the game did.
- **12: a status is a request like any other, and the table gives one shape of effect.** The table never builds a status. It asks the host, which asks the rulebook. It gives an effect only for `ask_failed` to `the_player` naming the move, once the failed ask has put the seat out. A host that refuses after the roll does not undo the failed save: the save stands, and the record says why.
- **13: the guards play inside Bram's request.** A game with no pieces has no cup to wait under, so each guard's go is played inside the verb. Each guard is told his turn and ASKED: his own machine may name the move he makes (`make: { drink: {} }`). With no answer, or one he cannot make right now, he makes the first move offered him now, in the game's order, that the table can make, and the record says so. The drinking contest offers one move, so his row and the default give the same drink. Who picks is followed in [Table games](components/table-games.md#who-picks-a-guards-move).
- **14: when every seat fails in one round, nobody wins.** The hand is voided and the kitty carries to the next hand.
- **Next hand:** the disadvantage comes from the status on Bram's sheet. Neither the game nor the table knows of it. It is pinned by `TestAStatusAGameGivesRollsTheNextTableSaveAtDisadvantage` (`session/table_game_given_effect_test.go`).

---

## The catalog — cases waiting for their wave

Each of these gets its diagram in the PR that ships it:

| Use case | What it will demonstrate | Arrives with |
|---|---|---|
| A walk that stops at first sight | the trigger at `refreshSight`; a bubble forms | shipped — worth back-filling |
| A fight ends by defeat | endings as data, the #964 mirror | #1024 |
| Monster bites back | monster attackers through the behavior work | behavior lane |
| Action economy spends | Turn choosing actions, Requesting machines below it | #1035 |
| Multiattack | Request(strike) × N — a profile arm, not an economy | shipped — worth back-filling |
| Fireball | no attack roll; per-target save-for-half | breath-weapon machine |
| Grapple on hit | Imposes *without* a gate — direct consequence | second gated condition |
