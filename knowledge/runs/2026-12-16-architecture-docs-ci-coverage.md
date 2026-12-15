# Run — 2026-12-16 — Run architecture checks on Go and architecture-doc changes

Slice [rpg-project#1809](https://github.com/KirkDiggler/rpg-project/issues/1809) of [rpg-project#1670](https://github.com/KirkDiggler/rpg-project/issues/1670). Base: `rpg-toolkit` `main` at [`dcc69da2d`](https://github.com/KirkDiggler/rpg-toolkit/commit/dcc69da2d639a93f60514d1f4443f861aaf0aa93).

## Shipped

- CI selects the drawings module for Go or architecture-doc changes, and the README tells contributors when the check runs — [workflow](../../.github/workflows/ci-optimized.yml), [draw README](../../docs/architecture/draw/README.md#my-pull-request-failed-this-check).

## Decided

- Check the drawings module on any Go or architecture-doc change · options: only when the module changes; on `main` only · because: otherwise a rename outside the module can be green in its own pull request and turn `main` red after merge · [rpg-project#1809](https://github.com/KirkDiggler/rpg-project/issues/1809).

## Found

- In the detect-step dry runs, a session Go change selected session and draw, an architecture page selected draw alone, the root README selected no module, and a draw Go change selected draw only once — [workflow](../../.github/workflows/ci-optimized.yml).

## Mistaken

- None observed — [rpg-project#1809](https://github.com/KirkDiggler/rpg-project/issues/1809).
