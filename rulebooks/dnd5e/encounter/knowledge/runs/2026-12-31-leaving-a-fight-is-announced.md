# Run — 2026-12-31 — Classes to level 3: leaving a fight is announced

Slice [rpg-project#2066](https://github.com/KirkDiggler/rpg-project/issues/2066) (encounter half of `left_fight`) of story [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949). Base: `main` at [`47dba8b3c`](https://github.com/KirkDiggler/rpg-toolkit/commit/47dba8b3c).

## Shipped

- **`LeftFight` ("left_fight"): a member leaving a fight that goes on is announced.**
  - It is one crossing about the leaver, on the round of the fight left.
  - It is told from the one door every leaving goes through, `transfer` to the world clock: the host's Transfer, a fallen member dropped out, and a member opposed to nobody stepped out.
  - It is told once the leaver is on the world clock, before the fight hands on a turn.
  - Sources: [turndriver.go](../../turndriver.go), [clocks.go](../../clocks.go).
- **A fight that ends announces no leaving.** That covers the last member out; each member hears `combat_ended`, as before ([left_fight_announced_test.go](../../left_fight_announced_test.go)).
- **A leaving whose hearing pauses resumes with the fight it left.**
  - The pause names the leaver, who is in no fight now, so the resume would otherwise drive no fight and report the leaver as whose turn it is.
  - `boundaryPause.fightLeft` (persisted as `BoundaryPauseData.FightLeft`) points the resume at the running fight instead.
  - Source: [boundary_pause.go](../../boundary_pause.go).

## Decided

- **The leaving is announced from the transfer itself, not read from the settlement.** The encounter already announces a joiner's `combat_started` from the same door; a leaver's crossing is its match ([rests-on](https://github.com/KirkDiggler/rpg-project/issues/2066#issuecomment-8260515510)).
- **Every pause a leaving is told into is marked `fightLeft`.** That includes a pause already open, not only one the leaving opened. A leaving told during another pause still holds back the fight's drive (`driveIfStillRunning` refuses while paused), so the resume owes it either way. When the paused member is itself in the fight, the mark changes nothing: one fight runs at a time ([clocks.go](../../clocks.go)).

## Found

- **Merge order: resolution [rpg-toolkit#3279](https://github.com/KirkDiggler/rpg-toolkit/pull/3279) must reach session before or with this.**
  - A nested probe of session (`feat/1949-session-integration`) with this encounter and main's resolution refused every leaving: `resolution: invalid boundary set: boundary 0 has unknown kind "left_fight"`.
  - With #3279's resolution it is 4146 pass / 91 fail, identical to main's encounter (the 91 are #3279's own transcript pins).
  - Resolution #3279's own suite with this encounter is 2072 pass / 0 fail, identical.
  - Source: [status.md](../../../../../docs/status.md).
- **A turn inherited by a player when the active member leaves is told no `turn_started`.** Seen in a probe: when the active member leaves, the next member becomes active with no `turn_started` announced. This predates this change and is not chased here ([clocks.go](../../clocks.go)).
- **Mutants: 8/8 killed.**
  - The covered mutants are: no announcement; the wrong round; a swallowed refusal; no `fightLeft`; `fightLeft` only for an active leaver; the resume ignoring it; and `fightLeft` dropped on save, and on load.
  - The active-leaver mutant was killed by the resume's `Next`, which named the leaver.
  - Source: [left_fight_announced_test.go](../../left_fight_announced_test.go).

## Mistaken

- **My first `fightLeft` was set only when the leaver held the fight's turn.** A probe of a driven monster's turn in which a fallen member's leaving paused showed the resume then reported the leaver as whose turn it was, against `ResumeOutput.Next`'s contract. It is now set for every leaving that paused ([left_fight_announced_test.go](../../left_fight_announced_test.go)).
- **I then guarded it to pauses the leaving itself opened.** That was unneeded, and wrong for a leaving told into an open pause. I removed it ([clocks.go](../../clocks.go)).
