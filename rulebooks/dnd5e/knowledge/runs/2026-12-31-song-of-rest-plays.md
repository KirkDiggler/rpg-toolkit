# Run — 2026-12-31 — Song of Rest plays, rulebook half

This run builds step 1 of Kirk's ruling on the Song of Rest picture ("we can leave it party wide for now ... ideally the bard would do the song, intel lands possibly a status that listens for short rest, has a timeout set and applies if the player short rests"). It is part of [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949), starts from `main` at [`3879ef990`](https://github.com/KirkDiggler/rpg-toolkit/commit/3879ef990), and touches the `rulebooks/dnd5e` module only (`status`, `character`, and one comment in `classes`).

## Shipped

- **The `hit_dice` question.** `character.rollHitDice` asks the held statuses `status.HitDice` before a die is thrown, and only when at least one hit die is spent. Each answer joins the healing's calculation as its own line, named by its status's title, carrying the status's ref and origin, and sourced to its giver (the rester when it names none). A bonus's dice are rolled once and its amount added once; a scale then multiplies the whole, rounding down once ([`hit_dice_statuses.go`](../../character/hit_dice_statuses.go), [`hit_dice.go`](../../status/hit_dice.go)).
  - `Game.ReadHitDice` / `RulebookHitDice` are the readers. A status the sheet cannot read refuses the rest before anything is rolled or spent, as `StatusLimits` does ([`song_of_rest_test.go`](../../character/song_of_rest_test.go)).
  - The question's other users are proved as data and not shipped: a Periapt of Wound Closure is `Scale{2, 1}` on `hit_dice` (a scale's home is now speed or hit_dice), and a flat amount is a `Bonus`. A bonus that subtracts or has a damage type is refused by name ([`rulebook_bard_song_test.go`](../../status/rulebook_bard_song_test.go)).
- **`short_rest_finished`,** modelled on `long_rest_finished`, with its words; its next user is Arcane Recovery ([`subjects.go`](../../status/subjects.go)).
- **`rest_song`** (`status.RestSongID`): given with `die` and `giver`, it answers `hit_dice` with the die, ends on `short_rest_finished` or a long rest (rested), and as it is taken starts a count of 600 rounds whose lapse ends it (expired). A second giving while held is refused: the first song is kept. Its sheet row is titled Song of Rest and carries the bard as its Giver ([`rulebook_bard.go`](../../status/rulebook_bard.go)).
- **`song_of_rest` plays.** On the bard's `short_rest` it gives `rest_song` to the event's `hearers` part (`status.PartHearers`) under the link `song_of_rest`, with the die by bard level: 1d6, 1d8 at 9, 1d10 at 13, 1d12 at 17 ([`rulebook_bard.go`](../../status/rulebook_bard.go)).
- **`Apply.WithBy`:** a value of an apply's With picked by a number, as a bonus's `By` picks its dice. `Fill` writes it, `Game.Check` refuses a key written in both `with` and `with_by`, and the number counts as one the step reads ([`kinds.go`](../../status/kinds.go), [`fill.go`](../../status/fill.go), [`game.go`](../../status/game.go)).

## Decided

- **Only the giving moment is the party rest's.** A Perform act that sings before the rest replaces `song_of_rest`'s one effect; `rest_song`, its hour and its ending stay as they are ([rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949)).
- **Two songs keep the first, for now.** `effects.Again` lives in `mechanics/effects`, another module, so a general "keep the greater" mode is its own PR (second user: Aura of Protection). Every song is a d6 until bard 9, so first-wins changes no number today ([rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949)).
- **A scale on hit dice comes after every bonus, the song's die included,** the one order `SpeedOf` writes ([`hit_dice_statuses.go`](../../character/hit_dice_statuses.go)).
- **The song's link is the literal `song_of_rest`.** A count needs a link for its lapse to name, and a class grant is given with none. Only one song is held per hearer, so holder and link are unique. This belongs to the giving moment that Perform replaces ([`rulebook_bard.go`](../../status/rulebook_bard.go)).

## Found

- **Durable's per-die floor cannot be said as data.** `Bonus.AtLeast` floors a bonus's own amount once, not each die. What is missing is an answer on `hit_dice` that floors each die's face plus modifier (at twice the Constitution modifier); the character's zero floor is Go today. Not built ([rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949)).
- **At this head, resolution refuses a level-2+ bard's short rest,** loud and fail-closed: `ErrBadStep`, "short-rester's song_of_rest names "hearers", who is not here" (probe against resolution at main). Resolution's next dnd5e bump must, in the same PR, fill `hearers` on the bard's short-rest hearing (the encounter's `VoiceHearers`, the bard herself among them), give the song before any hearer's dice are rolled (the bard's rest first, or the song given at the rest's start), and hear `short_rest_finished` after recovery. Without that bump every bard at level 2 or higher cannot short rest ([rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949)).
- **A song given directly already heals through resolution at main:** 6 + 2 + the song's 3 = 11, with a line named Song of Rest sourced to the ally. Because `short_rest_finished` is not heard yet, the song stays held after that rest ([rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949)).
- **The hour is kept on the holder's clock by the host, as Bless's lasting count is:** the courier hands `StatusRoundCountChanges` to the host, which counts world rounds in free roam; the encounter's rest jump (`elapseWorld`) raises the world rounds, so a song armed during a rest and still held after it is due inside the jump. Read, not probed ([rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949)).
- **The sheet row says "sings: gives rest_song to hearers".** `SayDo` names an apply's status by id for every status; a player-words pass on it is its own change ([rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949)).

## Mistaken

- **The first sheet-diff probe printed nothing:** `go test .` hides a passing test's output; rerun with `-v` ([rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949)).
- **The first singer probe used a fighter,** which has no bard level, so it was refused for the missing number before the part was reached; rerun as a bard ([rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949)).
