# Run — 2026-12-16 — a rulebook thing in a site is a full ref

Slice [rpg-project#1830](https://github.com/KirkDiggler/rpg-project/issues/1830) of story [rpg-project#1824](https://github.com/KirkDiggler/rpg-project/issues/1824). Base: `rpg-toolkit` `main` at [`774f23393`](https://github.com/KirkDiggler/rpg-toolkit/commit/774f23393f9cfb7c30907fca74b17ce31b49e133).

## Shipped

- `tool:` and `item:` carry their full toolkit refs through the compiled field, saved data and loot grant; `ItemGrant.Ref()` replaces the `Rulebook` flag, and read-back looks the display name up by ref — [rpg-toolkit#3069](https://github.com/KirkDiggler/rpg-toolkit/pull/3069).
- The full castle golden has two changed tool values and the cells golden has one (`thieves-tools` → `dnd5e:tools:thieves-tools`); `castleContentHash` changed from `1faea27fc7d7e97111c9198e98807f4fc29f96fb96b1f10c4aee93a25fb2dbac` to `7cb78df811d4ffbcd23c3fe45da8896bb025f8c0b660792979a4f273bf9b1832` — [rpg-toolkit#3069](https://github.com/KirkDiggler/rpg-toolkit/pull/3069).

## Decided

- The bare-word rulebook form from #1821 and #1825 was withdrawn: the wire needs the same ref as the toolkit, including its category, and a plain id names only the site's custom item. The ref itself makes the flag and both ambiguity refusals unnecessary — [rpg-project#1830 §2](https://github.com/KirkDiggler/rpg-project/issues/1830).
- Rolled tools take `dnd5e:tools` only; placed rulebook items take `weapons`, `armor`, `tools`, or `equipment`. Nil names leave a valid tool ref unverified but do not admit a rulebook item — [rpg-project#1830 §2](https://github.com/KirkDiggler/rpg-project/issues/1830).

## Found

- With full-ref table keys, the old lookup already preserved and displayed those strings; the new tests distinguish explicit ref grammar and grant identity from mere matching strings in a table — [rpg-toolkit#3069](https://github.com/KirkDiggler/rpg-toolkit/pull/3069).
- `session` still produces bare tool keys and reads grants as custom item blocks; it is outside this correction — [rpg-project#1830 §7](https://github.com/KirkDiggler/rpg-project/issues/1830).

## Mistaken

- The earlier slices let a table entry define the meaning of a bare word, so a site's custom item and a rulebook thing could compete for the same spelling. The compiler now checks ref shape and category before looking up a rulebook name — [rpg-project#1830](https://github.com/KirkDiggler/rpg-project/issues/1830).
- The first full gate caught a stale exact sentence for an undeclared prop item in `TestDungeonspec_CustomItemsAreRefusedWhereTheyAreWrong`; the focused run had exercised the positive custom item control but not that refusal. The test now pins the actionable sentence at the same path — [rpg-toolkit#3069](https://github.com/KirkDiggler/rpg-toolkit/pull/3069).
