# Run: 2027-01-01: Obey calls the one rule

This run follows rpg-toolkit#3324 (review 6586316207, item 5) and rpg-toolkit#3325 (review 6586344039, m1 and m3) on story [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949). It touches the `rulebooks/dnd5e/resolution` module only.

## Whether a compulsion can be obeyed is ONE rule, the rulebook's

`status.Compelled.Check` (rulebook v0.349.4) is called at the giving, at the load, and now by `Obey`. Resolution keeps no copy of it:
- `checkCompulsion` and its bridge list (`bridgeWords`) are deleted. The old words `approach`, `flee` and `turned` beside a direction are now checked only by the rulebook's own list (`compelWalkWords`).
- `Member` and `Source` stay required. They are about the turn, not the compulsion.
- **A hole is refused here** (`refuseHoles`). `Check` passes a `$`-value as open, because it also checks a status as written, before a giving fills it. `Obey` is handed what a sheet holds, so a hole there was never filled. Without this refusal, a hand-built `Direction: "$direction"` would pass `Check` and walk toward. The refusal names the field and the hole, in all five fields.
- **The act switch is guarded.** `TestEveryActTheRulebookNamesHasAnArm` gives each act in `status.CompelActs()` to a creature. An act the rulebook adds with no arm here fails that test instead of refusing every creature compelled by it at its turn.
- **The shape space is guarded.** `TestEveryShapeTheRuleAcceptsIsObeyedOrRefusedAsAHole` enumerates the words, whoms, directions, paces and cornered answers. For each field that means its words, a hole, the empty value, and one word outside its set. Every shape `Check` accepts is either obeyed (no hole) or refused as a hole, and none panics.

**No shipped compulsion moved.** Every rulebook status's compulsion is still obeyed (`TestEveryCompulsionARulebookStatusHoldsIsObeyed`), and the data tests for Turned, Command's approach, flee and grovel are unchanged.

The refusal sentences are now the rulebook's own (`compelled's word "flee" goes away and its direction says toward: ...`), so the refusal table's expectations moved to them. Two changes are worth noting:
- **An act by nobody** (`{Word: grovel}`) is refused as `compelled to grovel by nobody`.
- **A way from nobody** is refused as `compelled goes away nobody`.
- Before, both were `was compelled by nobody`.

## The bump

Rulebook v0.349.2 → v0.349.4, encounter v0.350.2 → v0.350.4.
- **One test moved.** `TestADeepeningSiteStatusIsToldWithItsCompelledWord`'s dread shape said `{"kind": "compelled", "word": "flee"}` with no direction. Since #3324 the compiler refuses that, because a walk word is read from its direction. The shape now says the act, `grovel`, `by: $giver`. The test is about a deepening status being told its word, which holds either way.
- The encounter bump (untold target #3320, cornered Dodge #3322) moved nothing here.

## Named or caught is per recipient

`castMachine.names()` answered per cast. The answer now lives on each recipient: `castTargetMachine.caught`, set when the recipient was derived from the footprint.
- **`statusTarget` reads it per index.** A future profile with a named target and a burst beside it (the Ice Knife shape) is right for each recipient.
- **A frozen cast carries it** (`frozenCastStatus.Caught`, one per target). A frame whose marks are missing or short is refused as `ErrBadFrozen`, never read as every recipient named.
- **No shipped profile can express a mix**: `CastProfile.Validate` makes a cast wholly named or wholly area. So the mix is pinned at the machine, where `TestANamedTargetIsWardedAndACaughtOneBesideItIsNot` marks Bane's second target caught by hand. The named wolf is warded; the caught one is not, and saves.
- **No behaviour change:** every recipient of a built cast is marked as `names()` answered before.
- **The frame's wire gains a field:** `"caught"`, always written, and `PauseVersion` goes 8 → 9 (review 6586488666, I1). A pause frozen before this change (a deploy mid-fight) is read as a stale window, `ErrStalePause`, which is reset per ruling E5. It is not a suspect frame. A version-9 frame whose marks are missing or short is `ErrBadFrozen`, and so is a caught mark on a cast that names its targets, which no profile admits today. Lift that check with the first mixed profile.

## Found

- **An Obey refusal today aborts the verb** (true at main, before this change). Session's compelled driver returns it from `Driver.Act`, and the encounter's `selectDecision` returns it. So the verb that reached the turn fails, and every later verb that reaches that turn fails again: one refused compulsion wedges the fight. What a creature does when its compulsion cannot be carried out is what a compulsion MEANS, so it is resolution's rule, not the caller's choice (review 6586488666, m1). It is the next resolution PR: Obey keeps refusing in words, as a typed refusal, beside a resolution-owned answer for the turn (the creature stands, and the refusal is told as the cause). Session then only carries that answer into an intent.

## Mutants

All 16 were killed (`R1`–`R16`):
- holes not refused: all, and each field;
- Check not called;
- the grovel arm gone;
- source not required;
- caught never set;
- read per cast;
- a caught recipient hearing targeted;
- frozen marks dropped;
- resume ignoring marks;
- the length check gone;
- the version not bumped (killed by the stale-window test);
- a caught mark on a named cast admitted.
