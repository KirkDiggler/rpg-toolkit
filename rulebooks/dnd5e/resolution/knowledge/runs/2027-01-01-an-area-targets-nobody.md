# Run: 2027-01-01: An area targets nobody

This run builds call 25a on story [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949), from comments 8290692970 and 8291697680 and m1 of review 6585992794 on rpg-toolkit#3320. Kirk's ruling: "we can tie it into our idea of targeted. area affects are on the area, no targeting." It touches the `rulebooks/dnd5e/resolution` module only.

## The one idea of targeted

**A creature is TARGETED when a cast or an attack NAMES it. An area's recipients are CAUGHT.**

What "targeted" already meant, found by name:
- **`status.Targeted`:** its godoc says "the holder being chosen as the target of a spell". That was right all along. Resolution raised it for every cast recipient (`cast_status.go`, statusTarget), named or caught, and that was the bug.
- **An attack's targeting is `status.Attacked`:** an attack always names one target, so it is unchanged.
- **`target_holds`:** a fact on an attack about its named target. It is unchanged.
- **A cast's recipients:**
  - named by the caller (`ActionInput.TargetIDs`), or derived from the footprint (`ActionInput.AreaMembers`, `combatActions.CastTargetArea`);
  - the machine already recorded which (`castMachine.derivedTargets`), and `castMachine.names` reads it. (Since [2027-01-01-obey-calls-the-one-rule](2027-01-01-obey-calls-the-one-rule.md), the answer is per recipient, `castTargetMachine.caught`, and `names` is gone.)
  - `CastProfile.Validate` binds an area to the area rule, so no profile both names a target and has an area. No shipped spell does.
- **The encounter's hostile intent per recipient (`encounter/cast.go`, `hostileIntent`):** it is about harm, not targeting. A caught enemy is still attacked, and the faction still turns. It is unchanged.
- **Sanctuary's own words:** "an attack or a harmful spell" that targets the warded creature. It wards a named target only.

## Shipped

- **An area recipient hears no `targeted`** (`castMachine.statusTarget`, `names`). It goes straight to the spell's reach: its own save, then damage, healing or statuses. The Warded outcome therefore cannot fall on a caught creature. Warded and Unperceived, the pair rpg-toolkit#3320 refuses, can no longer meet on an area recipient. They can still meet on a NAMED target of an affects cast under Sanctuary, because a named target is targeted and affects casts sample Unperceived. No SHIPPED profile does this: the rulebook ships no affects profile, and the Turn Undead shape is an area. `CastProfile.Validate` does admit a named affects profile, and on one the pair is reachable (review 6586344039 m3 probed it). It stays the encounter's refusal.
- **A named target hears `targeted` exactly as before.**

## Statuses on `targeted` (the finding per status)

- **sanctuary, "ward against spells":** the only shipped status that listens on `targeted`. A caught creature is no longer warded. This is the ruled change.
- No site content in rpg-game-assets, rpg-deployment or dungeon-content writes `"targeted"`. The world format has no word for it, so only a raw shape could.

## What a caught creature hears

- `cast_seen`, as every participant but the caster does, caught or not, with spell and attacker;
- `save`, for its own save, with ability and seen but no spell fact;
- `damage`, `damaged` and `hurt`, for the damage;
- `given`, for a status landing.

**Gap, named and not built:** no moment says "caught in an area". An author cannot write "when I am caught in an area": nothing tells a caught creature apart from a named one.

## Tests moved

None. The whole module passed unchanged: no existing test had Sanctuary meet an area.

## Evidence

- Each of these failed first with a `WardOutcome` on the caught creature:
  - `TestAWardedCreatureCaughtInAnAreaSavesAndBurnsAndANamedOneIsStillWarded`: Burning Hands on a warded wolf, then Bane on the same wolf.
  - `TestAHiddenWardedUndeadCaughtByTheTurningIsTurnedNotWarded`: the Turn Undead shape on a hidden warded undead.
- `TestACastNamesItsTargetsOnlyWhenTheCallerNamedThem` holds the idea in the machine.
- Mutants: 5 of 5 killed.
- `go test -race ./...` passes, `golangci-lint` reports 0 issues, and `go fmt` and `go mod tidy` leave the tree clean.
