# Run — 2026-12-30 — the session lists a row per option; the option rides in the row's identity

Slice [rpg-project#1984](https://github.com/KirkDiggler/rpg-project/issues/1984) (S14) of story [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949). Base: `rpg-toolkit` `main` at [`ebbb7b193`](https://github.com/KirkDiggler/rpg-toolkit/commit/ebbb7b193), with [rpg-toolkit#3180](https://github.com/KirkDiggler/rpg-toolkit/pull/3180) merged in at [`fb7505502`](https://github.com/KirkDiggler/rpg-toolkit/commit/fb7505502).

## Shipped

- First `rulebooks/dnd5e` `v0.336.1`, the real tag that carries rpg-toolkit#3171. After review, `rulebooks/dnd5e` `v0.337.3` and `resolution` `v0.117.3`, moved together as rpg-project#1986 binds. Then main's own pins, once rpg-toolkit#3193 had moved main's session to `v0.337.4` / `v0.117.4`: never below main, and never above it. The ceiling is the lead's ruling: session does not take `v0.337.5` or later (exhaustion deepens) in this PR. That moves in the integration session PR with rpg-project#2000. Both rulebook pins carry Dash for Step of the Wind and Cunning Action — [review](https://github.com/KirkDiggler/rpg-toolkit/pull/3191#pullrequestreview-6568185069).
- `AbilityRef.Option` (`json:"option,omitempty"`) is documented as selector material, beside `Giver` — [rpg-project#1984](https://github.com/KirkDiggler/rpg-project/issues/1984).
- `activationIdentity(ref, giver, option)` appends `|option:<len>:<key>`, so a row without an option keeps the bytes it had. `abilityRowLess` orders by option after the giver — [rpg-project#1984](https://github.com/KirkDiggler/rpg-project/issues/1984).
- Activate compiles an option row through `ownDefinition` → `Character.AbilityOptionDefinition` and pays it at the door. An option the sheet does not describe is `ErrStaleDeclaration`. The held-status refusal asks the same helper — [rpg-project#1984](https://github.com/KirkDiggler/rpg-project/issues/1984).
- The package doc, `ActivateInput.DeclarationID`'s doc, Activate's "which activations pay at the door" and `docs/status.md` all say that an option is part of a row's identity and is never supplied by the client — [rpg-project#1984](https://github.com/KirkDiggler/rpg-project/issues/1984).

- Closure round, after review:
  - The two length pins are gone (`Len(rows, 1)`, and `rowFor`'s in `off_a_turn_test.go`). Each row is now found by its ref and option.
  - Real tests replace the internal fakes: the monk's two rows have distinct ids and Dash sorts first; Dash banks 30→60 with "30 feet of movement" to her and to the table; the rogue's Cunning Action Dash and Disengage spend no pool and each refuses the other.
  - The Disengage row's id is pinned as a golden value, so the call-site mutant dies.
  - The stale arm in Activate is kept, with a comment explaining why.

  [rpg-toolkit#3191 review](https://github.com/KirkDiggler/rpg-toolkit/pull/3191).

## Decided

- The bump to v0.336.1 crosses rpg-toolkit#3169, which rpg-project#1993 ports in #3180. I merged #3180's pushed branch rather than redoing its port, so this PR merges after #3180 — [gap](https://github.com/KirkDiggler/rpg-project/issues/1984#issuecomment-8236993791).
- One internal test file stays, for the one case no sheet reaches: a row with both a giver and an option, since no item grants a feature with options. It covers the length-prefixed parts and the item row sorting after the member's own option rows. Two options of one feature are tested black-box on the monk and the rogue — [rpg-toolkit#3191](https://github.com/KirkDiggler/rpg-toolkit/pull/3191).
- The stale arm in Activate (`ErrStaleDeclaration` when an option row fails to compile) is kept rather than removed. Selection refuses the reachable case first: a row the sheet stopped listing has no offer. The arm is the backstop for a row the sheet lists but cannot compile. Removing it would let such a row fall through to `AbilityDefinition`, the redirect the slice forbids. No real feature reaches it, and the comment says so — [rpg-toolkit#3191](https://github.com/KirkDiggler/rpg-toolkit/pull/3191).
- Off a turn needed no session code: `features.RefuseOffATurn` already refuses a feature with options (rpg-toolkit#3171's `NeedsATurn`). `TestAnOptionRowOffATurnIsRefused` pins it — [named_abilities.go](https://github.com/KirkDiggler/rpg-toolkit/blob/6b98f67d0/rulebooks/dnd5e/features/named_abilities.go).
- The row's name is the sheet's `AvailableAbility.Name`, which for an option is already the option's name ("Step of the Wind: Disengage"). No session wording was added — [feature_options.go](https://github.com/KirkDiggler/rpg-toolkit/blob/6b98f67d0/rulebooks/dnd5e/character/feature_options.go).
- The stale test removes Step of the Wind from the stored sheet. A sheet that holds the feature but not its option cannot be written with real data. Its row then has no match, and the Activate is stale with nothing spent — [rpg-project#1984](https://github.com/KirkDiggler/rpg-project/issues/1984).

## Found

- The resolution tests the #3171 review named are done. While this slice ran, rpg-toolkit#3183 moved resolution to `v0.336.1` and re-pointed or rewrote all six (`activate_status_test.go:145`, `activation_test.go:362`, `:527`, `:382`, `:874`, `:903`) without deleting any. When I started, resolution was at `v0.335.1` — [rpg-toolkit#3183](https://github.com/KirkDiggler/rpg-toolkit/pull/3183).
- Main moved during the slice: #3180 merged (the base I had stacked on), and so did #3183, #3174, #3181 and #3182 (Step of the Wind gains Dash, in a rulebook version after v0.336.1). Merged in with merge commits. The review folded the next pin (v0.337.3) into this PR, and Dash came with it — [rpg-toolkit#3182](https://github.com/KirkDiggler/rpg-toolkit/pull/3182).
- After the bump and before this change, a level 2 monk's row was listed but Activate refused it with "This ability is used from its description: build the action with Definition and pay its cost at the gate." `TestActivatingStepOfTheWindDisengageSpendsKiAndBonusAndGivesDisengaging` failed on that — [rpg-project#1984](https://github.com/KirkDiggler/rpg-project/issues/1984).
- Control for the walk: the same monk walking away from the skeleton without Step of the Wind draws one swing (a miss). With it, no window and no swing — [rpg-project#1984](https://github.com/KirkDiggler/rpg-project/issues/1984).
- Mutants, each reverted, all killed:
  - Identity ignores the option: killed by the two-option id test.
  - Order ignores the option: killed by the total-order test.
  - Activate ignores the option: killed by the spend-ki test.
  - Row drops `Option`: killed by the bonus-slot test and the spend-ki test.

  [rpg-project#1984](https://github.com/KirkDiggler/rpg-project/issues/1984).

## Mistaken

- A red-check rewrote the untracked internal test with `sed`, and `git checkout` could not restore it, since the file is untracked. I re-applied the two lines and re-ran it green — [rpg-project#1984](https://github.com/KirkDiggler/rpg-project/issues/1984).
