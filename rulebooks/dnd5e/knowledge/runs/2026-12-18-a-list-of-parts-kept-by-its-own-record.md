# Run — 2026-12-18 — A list of parts may be kept by its own record

Slice [rpg-project#1868](https://github.com/KirkDiggler/rpg-project/issues/1868) of [rpg-project#1859](https://github.com/KirkDiggler/rpg-project/issues/1859), piece 1 of 3 of "Dodging rebuilt". Base: `rpg-toolkit` `main` at [`1dd7c61e278414f6c7fbb10a027efd0b1eb1633c`](https://github.com/KirkDiggler/rpg-toolkit/commit/1dd7c61e278414f6c7fbb10a027efd0b1eb1633c).

## Shipped

- A third value of `LinkedRole`, `LinkedSelfKept` (saved as `self_kept`): a record kept by itself, with no owner and no members, held by its holder, whose parts end only themselves or that record. `validateLinkedData` refuses one with an owner, with members, or with a part that ends an application — [rpg-project#1868](https://github.com/KirkDiggler/rpg-project/issues/1868).
- A named entry opts in through `selfKeptNamedDescriptor`; no production registry entry does. The generic linked carrier refuses the role, and the default named entries keep refusing every role but a receiver's — [rpg-project#1868](https://github.com/KirkDiggler/rpg-project/issues/1868).
- Every reader of the role in the module was answered for it: the interaction's delivery admits a self-kept record with no owner's claim, `LinkedApplicationInfo` names the record as its own keeper, and `IsHeldByHolder` answers true — [rpg-project#1868](https://github.com/KirkDiggler/rpg-project/issues/1868).
- Eleven tests in `self_kept_test.go`, inside the package, each seen to fail first; the architecture page and `doc.go` say the second way a named list may stand — [rpg-project#1868](https://github.com/KirkDiggler/rpg-project/issues/1868).

## Found

- Before this change, `LinkedCondition.LinkedApplicationInfo` dereferenced the owner of every record that was not a keeper's, and `ApplicationBinding.onApplied` treated every linked record that was not a keeper's as a receiver; a third role reached both — [rpg-project#1868](https://github.com/KirkDiggler/rpg-project/issues/1868).
- `combat`'s member-widening pin type-checks this package's external tests against its non-test source, so an external test cannot reach a test-only hook in an internal test file; the self-kept tests sit inside the package with a stand-in sheet for that reason — [rpg-project#1868](https://github.com/KirkDiggler/rpg-project/issues/1868).
- `resolution`'s `endedNames.once` reads any linked record that is not a receiver's as a keeper's; a self-kept removal is told once there by that branch, which is right by accident of the default arm — [rpg-project#1868](https://github.com/KirkDiggler/rpg-project/issues/1868).

## Mistaken

- The first tests sat outside the package with an exported test hook, which `TestOnlyTheDoorWidensACastMember` refused to type-check; they were moved inside — [rpg-project#1868](https://github.com/KirkDiggler/rpg-project/issues/1868).
