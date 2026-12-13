# Run — 2026-12-13 — Status wiring: one giving, several receivers

Slice [rpg-project#1775](https://github.com/KirkDiggler/rpg-project/issues/1775) of story [rpg-project#1670](https://github.com/KirkDiggler/rpg-project/issues/1670). Base: `rpg-toolkit` `main` at [`93b947edf`](https://github.com/KirkDiggler/rpg-toolkit/commit/93b947edf10a8fb5b1f08805f7ada9583cf5bf15).

## Shipped

- One prepared application covers all receivers of a giver-kept status, with ordered answers and acts per receiver; tested damage, concentration interruption and recast, self-receipt, departure, repeat and whole refusal — [rpg-project#1775](https://github.com/KirkDiggler/rpg-project/issues/1775).

## Decided

- A status given to several members at once is one giving, as a spell's application is; add ordered `Members` beside `Member` on `GiveStatusInput`, not another function; one-element lists have ordinary semantics. Options closed: one giving per member (only the last keeps a concentration status and the keeper gets one damage ending per application), or a new function beside `GiveStatus`. `ApplicationSpec` already carries several recipients and a maintained cast already uses it that way — [rpg-project#1775](https://github.com/KirkDiggler/rpg-project/issues/1775).
- Refuse several receivers for a status not kept by the giver (including a status that holds nothing), so existing ordinary gives preserve their receiver-owned records, IDs, and result fields. Group results carry one `Resolved`, effects with recipient IDs, and ordered `Receivers` for flags and acts — [rpg-project#1775](https://github.com/KirkDiggler/rpg-project/issues/1775).
- Same-ID all-held groups do nothing under `ignored` or replay acts per receiver under `starts over`, with no new attachments. The lead ruled that a mixed same-ID request is refused whole with `ErrBadAction` naming both sets before any act or sheet change. Every fresh receiver and its healing eligibility are preflighted before replacing, attaching or healing; a later interaction error returns no sheets to save — [rpg-project#1775](https://github.com/KirkDiggler/rpg-project/issues/1775).

## Found

- Session still asks once per member and uses a member-qualified application ID for the ask and timer (`session/statuses.go:189–192,247–258,600–624` at base); the give is told using a single target/address (`session/status_given.go:43–96`). Adoption must ask once for the set, use one giving ID, consume per-receiver answers and actual effect addresses, and save the one resolved interaction. Session and held-back site words were not changed — [rpg-project#1775](https://github.com/KirkDiggler/rpg-project/issues/1775).
- The lead's future mixed rule is not implemented: `starts over` ends the old giving and makes a new one for all requested receivers; `ignored` leaves old receivers alone and joins fresh or previously departed receivers to the same giving. The rules slice needs a live-membership operation: `conditions.PrepareApplication`/`prepareApplication` currently reject an existing ID, `ResumeApplication` requires the original fixed bindings, and `ApplicationBinding.intendedDelivery`, `onApplied`, and `FinalizeRecipient` need a registered intended binding before delivery. A join must extend or reactivate the coordinator's membership before the existing delivery/finalization path can attach it — [rpg-project#1775](https://github.com/KirkDiggler/rpg-project/issues/1775).
- The fresh group path uses existing rules v0.307.0: run the singular `BindDefinition` for each receiver, combine its recipient specs, then prepare one coordinator. No dependency pin changed — [rpg-project#1775](https://github.com/KirkDiggler/rpg-project/issues/1775).

## Mistaken

- The first test fixture put authored `words` outside a fade; the compiler refused it before resolution. Adding the required fades isolated the intended behavioral reds without changing rules — [rpg-project#1775](https://github.com/KirkDiggler/rpg-project/issues/1775).
