# Run — 2026-11-29 — the front gate plays in the new pieces S7e

Slice [rpg-project#1339](https://github.com/KirkDiggler/rpg-project/issues/1339) of story [rpg-project#989](https://github.com/KirkDiggler/rpg-project/issues/989). Base: `rpg-toolkit` `main` at [`2901da55`](https://github.com/KirkDiggler/rpg-toolkit/commit/2901da55).

## Shipped

- `testdata/the-front-gate-walk.yaml` (the lead's site, copied as it stood, 545 lines) and `front_gate_walk_test.go` (nine tests, eight passing, one skipped as a gap) — [rpg-project#1339](https://github.com/KirkDiggler/rpg-project/issues/1339).
- No production file and no existing file changed — [rpg-project#1339](https://github.com/KirkDiggler/rpg-project/issues/1339).

## Decided

- The party is walked into the yard from the road rather than set down there: a sighting lands on a step, and a member set down in the stored world is seen by no one until they step — [rpg-project#1339](https://github.com/KirkDiggler/rpg-project/issues/1339).
- Alice stands at (-4,9) and bob at (-5,9) for the claim tests, both within two of both guards; the door is reached round the guards by (-3,9), (-2,8), (-2,7), (-3,7) — [rpg-project#1339](https://github.com/KirkDiggler/rpg-project/issues/1339).
- Test 1 asks for one hail per guard (two lines, both guards being within two of the first cell), not one line in all — [rpg-project#1339](https://github.com/KirkDiggler/rpg-project/issues/1339).
- Test 7's walk back is nine steps from six cells behind the wall, so the walk pays a round and can stop where Held was given — [rpg-project#1339](https://github.com/KirkDiggler/rpg-project/issues/1339).
- A hail stops a walk without addressing it, so the walk-on twin continues on `Hailed` where `walkOn` continues on `Addressed` — [rpg-project#1339](https://github.com/KirkDiggler/rpg-project/issues/1339).
- A creature's note is read by what a line that requires it offers; `standing` as `warned` is required by no line, so Test 2 does not read it and Test 3's seizure proves it — [rpg-project#1339](https://github.com/KirkDiggler/rpg-project/issues/1339).

## Found

- A hail lands once per guard: both guards are within two of (-5,10), so alice is told two hails there, one from each — [rpg-project#1339](https://github.com/KirkDiggler/rpg-project/issues/1339).
- Both guards hear a claim said to either: after `guest` to gate-1, gate-1 offers `troupe` and not `guest`, gate-2 still offers all three; `troupe` to gate-2 then seizes alice, held once, offered `come-quietly` and `never-alive` by both — [rpg-project#1339](https://github.com/KirkDiggler/rpg-project/issues/1339).
- The march starts after one Wait, not in the verb: the guard's machine hears the topic he noted at the next round — [rpg-project#1339](https://github.com/KirkDiggler/rpg-project/issues/1339).
- Gap: the second member marched is told fade out, words, set down and fade in with no five rounds of their own; the clock rose by 6 (the Wait and alice's five) — [gap](https://github.com/KirkDiggler/rpg-project/issues/1339#issuecomment-7253140823).
- `never-alive` forms the fight inside the verb; both guards are hostile; Held is gone from alice's sheet — [rpg-project#1339](https://github.com/KirkDiggler/rpg-project/issues/1339).
- A seized wanted member (bob, six cells behind the wall) holds Held on the walk back, which stopped after seven of nine steps; with four steps it took one Wait — [rpg-project#1339](https://github.com/KirkDiggler/rpg-project/issues/1339).
- Proofs, each in the site file only and then undone: (b) `apply_status` to `the_one_named` fails Test 4 at "bob holds Held too"; (c) `on: seen` out of `posted` fails Test 7 at "bob holds Held after one Wait"; (d) taking the `admitting` give out is refused by the site's compiler (`write at least one give`, and `"admitted" is a topic ... nobody could ever note it`), and with it given `about: the_gone` Test 8 fails at alice's walk (`Gate Guard bars the way`); (a) is not run, Test 5 being skipped — [rpg-project#1339](https://github.com/KirkDiggler/rpg-project/issues/1339).

## Mistaken

- Alice was first set down in the yard in the stored world and offered nothing: no guard saw her, the sighting having landed on no step; the tests were corrected to walk her in — [rpg-project#1339](https://github.com/KirkDiggler/rpg-project/issues/1339).
- A first hail walk-on helper took `walkOn`, which stops on a hail it does not treat as an address; the twin was written — [rpg-project#1339](https://github.com/KirkDiggler/rpg-project/issues/1339).
