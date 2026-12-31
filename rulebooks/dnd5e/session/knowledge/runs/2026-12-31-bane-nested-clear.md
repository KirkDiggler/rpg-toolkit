# Run — 2026-12-31 — Bane nested clear

Scope and base: [approved brief](https://github.com/KirkDiggler/rpg-project/issues/1924#issuecomment-8265607454), toolkit main [280204845](https://github.com/KirkDiggler/rpg-toolkit/commit/280204845b64acd842ef6370c02cc3b65edfce5e).

## Shipped

- A nested explicit clear cancels only its matching pending count start while keeping the original arming point — [brief](https://github.com/KirkDiggler/rpg-project/issues/1924#issuecomment-8265607454).

## Decided

- Preserve missing-application refusal and timer timing, rather than skipping every missing application or arming before recording — [brief](https://github.com/KirkDiggler/rpg-project/issues/1924#issuecomment-8265607454).

## Found

- Main records before arming and the pilot base matches main for the scoped production files — [Rests on](https://github.com/KirkDiggler/rpg-project/issues/1924#issuecomment-8265629130).
- The nested cancellation regression fails on main with a missing `cast:lasting` application; a missing application at creation remains rejected — [brief](https://github.com/KirkDiggler/rpg-project/issues/1924#issuecomment-8265607454).

## Mistaken

- None observed — [brief](https://github.com/KirkDiggler/rpg-project/issues/1924#issuecomment-8265607454).
