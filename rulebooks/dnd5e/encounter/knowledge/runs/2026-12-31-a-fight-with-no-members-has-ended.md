# Run — 2026-12-31 — Classes to level 3: a fight with no members has ended

What rpg-toolkit#3249's review left in encounter ([rpg-project#2074](https://github.com/KirkDiggler/rpg-project/issues/2074)), for story [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949). Module `rulebooks/dnd5e/encounter` only.

## Shipped

- **A fight its members leave until none is left ends out loud.** Before this, the last member's move to the world clock (`Transfer`), or the last member's `Exit`, pruned the bubble silently. Nothing was told: no `bubble-dissolved`, no `FightEnded` and no `combat_ended`, and the last member was listed as having left a fight that went on.
- **How it ends now:** the member whose leaving would empty the fight (`lastIn`) does not leave it. Instead the fight ends through `dissolveBubble` with that member still in it, so it is told the way every other ending is: one beat, a `FightEnded` naming them, and `combat_ended` for them.
- **The cause depends on the caller.**
  - The host's `Transfer` and `Exit` are decisions, so the cause is `decision`.
  - A participation pass that removes a fallen last member, in a fight kept for its turn order, is `defeat`.
  - No new cause is added, so session's sealed set reads it unchanged.
- **The answer and the beats:** `TransferOutput.Seq` is the ending's beat when the move ended the fight. No `transferred` beat is written then.
- **Pins and docs:**
  - `FirstRound` is pinned where it differs from `Round`: a join seated for the next round.
  - `Round` and `FirstRound` are documented as 0 meaning not recorded (joins told before rpg-toolkit#2509).

## Proof

- **Failing first:** the Transfer and Exit doors (`drained_fight_test.go`).
- **Control:** a leaving that leaves someone behind ends nothing and announces nothing. The leaver is first of two in the order, which kills a too-wide `lastIn`.
- **The participation door:** `TestAPassThatRemovesTheLastMemberOfAKeptFightEndsItByDefeat`.
- **The AST guard on every caller of `dissolveBubble`** now names five paths: `transfer` and `leaveAnyClock` are added with their tests.
- **Mutants**, each tried and restored, all killed:
  - FirstRound copied from Round;
  - Transfer not ending the fight;
  - Exit not ending the fight;
  - `lastIn` true for two members;
  - the host's cause swapped;
  - the participation cause swapped.
- **Session:** its integration branch (edcfb9fd8) with a replace onto this tree has zero reds before and zero after.

## Found

- **Who hears `combat_ended`.** The fight ending is told to the member it held when it ended. Members who left it earlier were told only as leavers. Whether leaving a fight that goes on ends what lasts for the fight (Rage) is [rpg-project#2078](https://github.com/KirkDiggler/rpg-project/issues/2078), and that is the operator's call.
- **Left as they were** (#2074's comment items 4–5): members present at formation appear only in `bubble-formed`, and a member who exits mid-fight from a fight that goes on is told as `exited`.
