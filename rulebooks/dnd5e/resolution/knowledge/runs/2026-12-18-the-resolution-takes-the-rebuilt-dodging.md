# Run — 2026-12-18 — The resolution takes the rebuilt Dodging

Slice [rpg-project#1876](https://github.com/KirkDiggler/rpg-project/issues/1876) of [rpg-project#1859](https://github.com/KirkDiggler/rpg-project/issues/1859). Base: `rpg-toolkit` `main` at [`90ad4c605`](https://github.com/KirkDiggler/rpg-toolkit/commit/90ad4c605).

## Shipped

- The resolution pins the rules at `v0.324.0` (from `v0.317.0`); `mod tidy` moved no other pin, and no non-test file changed — [rpg-project#1876](https://github.com/KirkDiggler/rpg-project/issues/1876).
- Its tests make Dodging through the rules' door for a ref with the Dodge ability's identity (`newDodging`), and each keeps what it proved — [rpg-project#1876](https://github.com/KirkDiggler/rpg-project/issues/1876).

## Found

- Only Dodging's rebuild changed what the tests see: no test failed on the rules changes from `v0.318.0` to `v0.323.0` (the next-turn label, the self-kept role, a named entry told from its parts, the attack wording) — [rpg-project#1876](https://github.com/KirkDiggler/rpg-project/issues/1876).
- Dodging's address now carries its holder as its source, so the activation's applied effect, a held row's id (`target:dnd5e:conditions:dodging@<holder>`) and the stored ref's form changed; a strike whose frame lacks Dodging's holding still fails closed, now with the part's words, "authoritative frame lacks configured holding detail" — [rpg-project#1876](https://github.com/KirkDiggler/rpg-project/issues/1876).
- Dodge's activation now hands over a next-turn wait (`{hero, hero-dodge, next-turn}` in `Output.NextTurnsAwaited`); the hand-written one handed over none — [rpg-project#1876](https://github.com/KirkDiggler/rpg-project/issues/1876).
- A boundary still does not tell Dodging's ending: `readEndedNames` and `statusesEnded` read only the linked-effects ref, though `BoundaryOutcome.Ended`'s comment says "held as a linked condition", and Dodging is now one — [rpg-project#1876](https://github.com/KirkDiggler/rpg-project/issues/1876).
- No content, cast declaration or non-test code of the resolution gives Dodging by an on-hit or cast declaration; only the Dodge ability gives it — [rpg-project#1876](https://github.com/KirkDiggler/rpg-project/issues/1876).

## Mistaken

- None observed — [rpg-project#1876](https://github.com/KirkDiggler/rpg-project/issues/1876).
