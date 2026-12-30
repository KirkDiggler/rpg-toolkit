# Run — 2026-12-30 — the session lists a row per option; the option rides in the row's identity

Slice [rpg-project#1984](https://github.com/KirkDiggler/rpg-project/issues/1984) (S14) of story [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949). Base: `rpg-toolkit` `main` at [`ebbb7b193`](https://github.com/KirkDiggler/rpg-toolkit/commit/ebbb7b193), with [rpg-toolkit#3180](https://github.com/KirkDiggler/rpg-toolkit/pull/3180) merged in at [`fb7505502`](https://github.com/KirkDiggler/rpg-toolkit/commit/fb7505502).

## Shipped

- `rulebooks/dnd5e` pinned at `v0.336.1`, the real tag that carries rpg-toolkit#3171 — [rpg-project#1984](https://github.com/KirkDiggler/rpg-project/issues/1984).
- `AbilityRef.Option` (`json:"option,omitempty"`) is documented as selector material, beside `Giver` — [rpg-project#1984](https://github.com/KirkDiggler/rpg-project/issues/1984).
- `activationIdentity(ref, giver, option)` appends `|option:<len>:<key>`, so a row without an option keeps the bytes it had. `abilityRowLess` orders by option after the giver — [rpg-project#1984](https://github.com/KirkDiggler/rpg-project/issues/1984).
- Activate compiles an option row through `ownDefinition` → `Character.AbilityOptionDefinition` and pays it at the door. An option the sheet does not describe is `ErrStaleDeclaration`. The held-status refusal asks the same helper — [rpg-project#1984](https://github.com/KirkDiggler/rpg-project/issues/1984).
- The package doc, `ActivateInput.DeclarationID`'s doc, Activate's "which activations pay at the door" and `docs/status.md` all say that an option is part of a row's identity and is never supplied by the client — [rpg-project#1984](https://github.com/KirkDiggler/rpg-project/issues/1984).

## Decided

- The bump to v0.336.1 crosses rpg-toolkit#3169, which rpg-project#1993 ports in #3180. I merged #3180's pushed branch rather than redoing its port, so this PR merges after #3180 — [gap](https://github.com/KirkDiggler/rpg-project/issues/1984#issuecomment-8236993791).
- No feature has two options yet (Step of the Wind has one), and a session test cannot add one. The two-option id test and the total-order test are therefore internal tests of `activationIdentity` and `abilityRowLess`. The black-box tests use Step of the Wind's one option — [option_identity_internal_test.go](https://github.com/KirkDiggler/rpg-toolkit/blob/ebbb7b193/rulebooks/dnd5e/session/activations.go#L214-L230).
- Off a turn needed no session code: `features.RefuseOffATurn` already refuses a feature with options (rpg-toolkit#3171's `NeedsATurn`). `TestAnOptionRowOffATurnIsRefused` pins it — [named_abilities.go](https://github.com/KirkDiggler/rpg-toolkit/blob/6b98f67d0/rulebooks/dnd5e/features/named_abilities.go).
- The row's name is the sheet's `AvailableAbility.Name`, which for an option is already the option's name ("Step of the Wind: Disengage"). No session wording was added — [feature_options.go](https://github.com/KirkDiggler/rpg-toolkit/blob/6b98f67d0/rulebooks/dnd5e/character/feature_options.go).
- The stale test removes Step of the Wind from the stored sheet. A sheet that holds the feature but not its option cannot be written with real data. Its row then has no match, and the Activate is stale with nothing spent — [rpg-project#1984](https://github.com/KirkDiggler/rpg-project/issues/1984).

## Found

- The resolution tests the #3171 review named are done. While this slice ran, rpg-toolkit#3183 moved resolution to `v0.336.1` and re-pointed or rewrote all six (`activate_status_test.go:145`, `activation_test.go:362`, `:527`, `:382`, `:874`, `:903`) without deleting any. When I started, resolution was at `v0.335.1` — [rpg-toolkit#3183](https://github.com/KirkDiggler/rpg-toolkit/pull/3183).
- Main moved during the slice: #3180 merged (the base I had stacked on), and so did #3183, #3174, #3181 and #3182 (Step of the Wind gains Dash, in a rulebook version after v0.336.1). Merged in with a merge commit. The session stays pinned at `v0.336.1`, as the brief asked, so its monk lists Disengage only. Dash reaches the session with the next pin. At that pin, `TestAMonksBonusSlotOffersStepOfTheWindDisengage`'s `Len(rows, 1)` has to become two rows (that's this pin's fact, not a law), while the spend and stale tests already pick the Disengage row by its `Option` — [rpg-toolkit#3182](https://github.com/KirkDiggler/rpg-toolkit/pull/3182).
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
