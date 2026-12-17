# Run — 2026-12-16 — refs as built S1: a ref, where each rulebook name is born, the seams it crosses

Slice [rpg-project#1834](https://github.com/KirkDiggler/rpg-project/issues/1834) of story [rpg-project#1833](https://github.com/KirkDiggler/rpg-project/issues/1833). Base: `rpg-toolkit` `main` at [`6226e056`](https://github.com/KirkDiggler/rpg-toolkit/commit/6226e056).

## Shipped

- Three drawings read from the code: `a-ref`, `where-each-name-is-born`, `the-names-across-the-seams`, each checked by the draw module's tests — [rpg-toolkit#3075](https://github.com/KirkDiggler/rpg-toolkit/pull/3075).
- The architecture page for refs, rewritten whole to the status page's form: a drawing, a key, the prose a drawing cannot say, and a folded proof table in each section; the table of authored seats that carry a name is not folded — [the page](../../docs/architecture/components/refs.md).
- The findings, each as its own issue: the vocabulary spelled in five packages outside `refs` — [rpg-toolkit#3072](https://github.com/KirkDiggler/rpg-toolkit/issues/3072); a comment example the code refuses — [rpg-toolkit#3073](https://github.com/KirkDiggler/rpg-toolkit/issues/3073); three exported `core` shapes with no caller — [rpg-toolkit#3074](https://github.com/KirkDiggler/rpg-toolkit/issues/3074).

## Decided

- Ammunition is not drawn as a birthplace of a name: its `Type` says which weapons can use a bundle, and no ref carries it; the issue's F4 said otherwise · options: draw it as the tool can read it, leave it out · because: no ammunition ref exists — [the gap report](https://github.com/KirkDiggler/rpg-project/issues/1834#issuecomment-7761907568).
- The counts are of accessor methods, not of names: a search proves the method count, and two accessors could return one ref — [the first drawing](../../docs/architecture/draw/a_ref.go).
- The wire is a note, not type boxes: the tool reads Go declarations and the wire is proto — [the draw tool's README](../../docs/architecture/draw/README.md).
- A monster's `appearanceRef` and `defaultActivityRef` are "carried to the client as ids; no catalog is read", not "read by nothing": the session projects both — [the comment](https://github.com/KirkDiggler/rpg-toolkit/blob/6226e056/rulebooks/dnd5e/encounter/dungeonspec/single_room.go#L469-L471), [the projection](https://github.com/KirkDiggler/rpg-toolkit/blob/6226e056/rulebooks/dnd5e/session/read.go#L231-L232).
- The page carries no commit pin; rpg-api's counts are read at `bb70cdac` (`origin/dev`) and the page gives the two commands to read them again — [the section](../../docs/architecture/components/refs.md#how-rpg-api-uses-it).
- The drawings were looked at through headless Chrome at `/usr/bin/google-chrome`, not `tools/browser/screenshot.mjs`: the browser build that script expects is not installed, and the slice installs nothing.
- No count of names, uses or lines on the page or in a drawing: nothing checks a count in a note, and each moves with content; lists and one named accessor stand in their place, and the run record and the issues keep theirs as evidence · the operator, 16 December 2026 · [the operator's word](https://github.com/KirkDiggler/rpg-project/issues/1834#issuecomment-7818447611).
- The page states the purpose of the four-part cap, an id in two parts that organizes assets by group, and the first drawing shows such a ref beside the three-part one · the operator: "we went through this at some point and allowed 4 for a purpose" · [the operator's word](https://github.com/KirkDiggler/rpg-project/issues/1834#issuecomment-7818447611).
- A `Proof` block on a components page names at least one Go test, which the checker requires; where a section's facts are files and counts, one row that a test does prove sits beside them (`TestSpellsNamespace`, `TestSingletonSwitchPattern`, `TestWeaponsByID`) — [the checker](../../docs/architecture/draw/proof.go).

## Found

- The rulebook's vocabulary is spelled in five packages outside `refs`; `targeting` and `machines` have no constant anywhere; the encounter module keeps a private copy of eight types — [rpg-toolkit#3072](https://github.com/KirkDiggler/rpg-toolkit/issues/3072).
- `session/attack.go:434` gives `dnd5e:monster-actions:unarmed-strike` as an example; the type is `monster_actions` and unarmed strike is a weapon — [rpg-toolkit#3073](https://github.com/KirkDiggler/rpg-toolkit/issues/3073).
- `core.SourcedRef`, `core.WithSourcedRef` and `core.TypedRef` have no caller in the toolkit or in rpg-api outside tests — [rpg-toolkit#3074](https://github.com/KirkDiggler/rpg-toolkit/issues/3074).
- rpg-api maps a proto enum to a ref through the ref's id, `refs.Weapons.Club().ID`, not the full string; five files outside tests import `refs`, with 133 uses — [the converters](https://github.com/KirkDiggler/rpg-api/blob/bb70cdac/internal/handlers/dnd5e/v1alpha1/character/converters.go#L2028).
- The old page's numbers were from May: 12 importing files and about 400 uses in rpg-api, 18 namespaces, a `core.SourcedRef` the toolkit uses — [the old page](https://github.com/KirkDiggler/rpg-toolkit/blob/6226e056/docs/architecture/components/refs.md); [the new counts](../../docs/architecture/components/refs.md#how-rpg-api-uses-it).
- Of 62 lines that spell a dnd5e ref as a quoted literal outside `refs`, 51 are comments; the other 11 are 8 lines of code and 3 field declarations with an example in a trailing comment — [rpg-toolkit#3072](https://github.com/KirkDiggler/rpg-toolkit/issues/3072).
- No test pins `refs` as a leaf package, or the encounter module's choice not to import the rulebook root; the page cites the import blocks and the comment — [the section](../../docs/architecture/components/refs.md#why-this-is-its-own-package).
- A site's own things take four types, `items`, `coins`, `bundles` and `statuses`, spelled in eight places across four packages — [the second drawing](../../docs/architecture/draw/where_each_name_is_born.go).

## Mistaken

- The issue's F4 was wrong about ammunition; the first read of the package showed it, and the drawing leaves ammunition out — [the gap report](https://github.com/KirkDiggler/rpg-project/issues/1834#issuecomment-7761907568).
- The first draft of the seams drawing said `appearanceRef` was read by nothing; a search found the session's projection, and the row was corrected before the first commit — [the projection](https://github.com/KirkDiggler/rpg-toolkit/blob/6226e056/rulebooks/dnd5e/session/read.go#L231-L232).
- The issue named two pull requests; the drawings and the page are repository-root docs beside two modules, so the slice is three — [the slice](https://github.com/KirkDiggler/rpg-project/issues/1834).
