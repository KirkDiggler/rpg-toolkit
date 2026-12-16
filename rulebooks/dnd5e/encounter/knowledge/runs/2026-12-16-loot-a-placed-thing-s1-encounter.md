# Run — 2026-12-16 — loot a placed thing S1 site and encounter

Slice [rpg-project#1825](https://github.com/KirkDiggler/rpg-project/issues/1825) of story [rpg-project#1824](https://github.com/KirkDiggler/rpg-project/issues/1824). Base: `rpg-toolkit` `main` at [`4f2709cf8`](https://github.com/KirkDiggler/rpg-toolkit/commit/4f2709cf8).

One line per entry. Every line ends with a link.

## Shipped

- A placed prop can be a rulebook item (`item: longsword`, `count: 2`) and `Encounter.Loot` takes it off the floor for everyone with nobody carrying it; the output carries one `TakenItem` — [rpg-toolkit#3069](https://github.com/KirkDiggler/rpg-toolkit/pull/3069).
- `ItemGrant` gains `Rulebook` and `Count`; `dungeonspec.ItemNames` is handed in on the load, decode, compile and read-back inputs; the read-back says a placed item can be looted, by name and count — [rpg-toolkit#3069](https://github.com/KirkDiggler/rpg-toolkit/pull/3069).

## Decided

- A thing leaves the floor with no holder by writing `held:` and never `holds:prop:`; `holdings.go` is unchanged because the fold reads who carries from `holds:prop:` and where a thing is from `held:` — [issue 1825 section 4b](https://github.com/KirkDiggler/rpg-project/issues/1825).
- An item prop is `mutable()`, because a non-mutable placement ignores the journal and would stay on the floor; the sight sweep key gains a per-placement term for it — [rpg-toolkit#3069](https://github.com/KirkDiggler/rpg-toolkit/pull/3069).
- A non-item placed prop the looter can see is the new `ErrNotAnItem`; an already-taken one is the existing `ErrAlreadyHeld`, as `Hold` answers — [issue 1825 section 4b](https://github.com/KirkDiggler/rpg-project/issues/1825).
- An id the looter has not been shown (nonexistent, concealed, reserved, on floor they have not seen) gets ONE refusal carrying both `ErrNotMember` and `ErrNoProp`, before anything that depends on the looter's own state (cannot act, off turn), so a sleeper cannot tell a reserved prop from a nonexistent id — [review of #3069](https://github.com/KirkDiggler/rpg-toolkit/pull/3069#pullrequestreview-6362584307).
- The `looted` beat for a placed thing goes to the looter and to members who can see the prop's cells and the looter, as Hold's `held` beat does, not to the whole roster: a member who has not seen the prop learns neither its id nor its item. The body path's beat is unchanged and still goes to everyone — [review of #3069](https://github.com/KirkDiggler/rpg-toolkit/pull/3069#pullrequestreview-6362584307).
- A written `count: 0` is refused off the YAML source, since a decoded int cannot tell it from absent; a Go-built binding cannot say it — [issue 1825 section 5](https://github.com/KirkDiggler/rpg-project/issues/1825).
- The read-back says "It can be looted." for every item prop, custom ones included, because `Loot` takes any item grant — [issue 1825 section 4d](https://github.com/KirkDiggler/rpg-project/issues/1825).

## Found

- The sight pass's presences list only holdable props, so `mutableWitnesses` never reaches an item prop; the witnesses of a loot are asked in `lootWitnesses`, which registers just that prop's cells — [loot.go](https://github.com/KirkDiggler/rpg-toolkit/blob/feat/loot-a-placed-thing/rulebooks/dnd5e/encounter/loot.go).
- `castleContentHash` does not move: the castle's only `*ItemGrant` is nil, so the new fields are never reached — [contenthash_test.go](https://github.com/KirkDiggler/rpg-toolkit/blob/feat/loot-a-placed-thing/rulebooks/dnd5e/encounter/dungeonspec/contenthash_test.go).
- `session/statuses.go` `siteItemGrants` walks every `ItemGrant` in a compiled site and will now meet a rulebook grant with no block — [statuses.go](https://github.com/KirkDiggler/rpg-toolkit/blob/feat/loot-a-placed-thing/rulebooks/dnd5e/session/statuses.go).

## Mistaken

- The first cut ran the cannot-act refusal before the reserved and not-shown checks, which let a looter who cannot act tell a reserved prop from a nonexistent id; the tests used sheets that state nothing and could not see it; the unseen test now covers sleeper and blind looters — [review of #3069](https://github.com/KirkDiggler/rpg-toolkit/pull/3069#pullrequestreview-6362584307).
- The first cut sent the `looted` beat to the whole roster; fixed to the witnesses — [review of #3069](https://github.com/KirkDiggler/rpg-toolkit/pull/3069#pullrequestreview-6362584307).
- The first cut set aside all of `SightSweeps` in `TestCustomItems_NothingInARunUsesThem`; it now compares the observers keyed and requires each key to differ, and says why the term cannot be subtracted — [review of #3069](https://github.com/KirkDiggler/rpg-toolkit/pull/3069#pullrequestreview-6362584307).
