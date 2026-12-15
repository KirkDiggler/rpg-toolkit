# Run — 2026-12-16 — CI checks changed modules on main

Finding [rpg-project#1814](https://github.com/KirkDiggler/rpg-project/issues/1814) of [rpg-project#1670](https://github.com/KirkDiggler/rpg-project/issues/1670). Base: `rpg-toolkit` `main` at [`f1c60bb77`](https://github.com/KirkDiggler/rpg-toolkit/commit/f1c60bb77a1245c2ce53d7e2a87611e8dd78a659).

## Shipped

- The CI detector considers the whole push when its previous tip is a known ancestor, detects module manifest and checksum changes, and retains full checks for shared infrastructure, `full-check` and manual dispatch — [workflow](../../.github/workflows/ci-optimized.yml).
- The all-modules job gives each test binary 25 minutes, matching the changed-module job — [workflow](../../.github/workflows/ci-optimized.yml).

## Decided

- KirkDiggler, 2026-12-15: a push to `main` checks the modules it changed, not every module · options: every module on every push (as before); nothing on a push · because: modules pin fixed sibling versions so a merge cannot change another module's result, and the all-modules run was red on 50 of 60 pushes and read by nobody · https://github.com/KirkDiggler/rpg-project/issues/1814
- A changed `go.mod` or `go.sum` selects its module · options: `.go` files only · because: a pin-only pull request ran no tests · https://github.com/KirkDiggler/rpg-project/issues/1814

## Found

- No committed `go.mod` uses `replace`; two examples pin sibling commits rather than tags: `examples/behavior` pins `examples/perception` at `d3fdee18fbaa`, and `examples/world` indirectly pins `tools/spatial` at `a8a4dd3fc92a` — [behavior go.mod](../../examples/behavior/go.mod), [world go.mod](../../examples/world/go.mod).

## Mistaken

- None observed during this change — [rpg-project#1814](https://github.com/KirkDiggler/rpg-project/issues/1814).
