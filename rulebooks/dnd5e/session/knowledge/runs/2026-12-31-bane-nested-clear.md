# Run — 2026-12-31 — Bane nested clear

Scope and base: [approved brief](https://github.com/KirkDiggler/rpg-project/issues/1924#issuecomment-8265607454), toolkit main [280204845](https://github.com/KirkDiggler/rpg-toolkit/commit/280204845b64acd842ef6370c02cc3b65edfce5e).

## Shipped

- A nested explicit clear cancels only its matching pending count start while keeping the original arming point — [brief](https://github.com/KirkDiggler/rpg-project/issues/1924#issuecomment-8265607454).

## Decided

- Preserve missing-application refusal and timer timing rather than skip missing applications or arm before recording, because an absent original application is invalid and an earlier arm changes its round or clock — [brief](https://github.com/KirkDiggler/rpg-project/issues/1924#issuecomment-8265607454).
- Validate at creation and retain the error until arming, even if the application appears later, so a later change cannot make an invalid start valid retroactively; an outside-fight start still skips validation errors if the holder enters a fight — [review](https://github.com/KirkDiggler/rpg-toolkit/pull/3290#discussion_r5113123136).
- Walk all active parent landings for an exact clear, so an inner landing can cancel an outer pending start without touching another count — [review](https://github.com/KirkDiggler/rpg-toolkit/pull/3290#discussion_r5113123119).
- Recheck cancellation when applying starts, because an earlier scale can synchronously lapse and clear a start after labels were read — [review](https://github.com/KirkDiggler/rpg-toolkit/pull/3290#discussion_r5113123122).
- Remove the `skipGone` and clear branches from arming: its sole caller passed false and already filtered clears, so they were unreachable — [review](https://github.com/KirkDiggler/rpg-toolkit/pull/3290#discussion_r5113123136).

## Found

- Main records before arming and the pilot base matches main for the scoped production files — [Rests on](https://github.com/KirkDiggler/rpg-project/issues/1924#issuecomment-8265629130).
- The nested cancellation regression fails on main with a missing `cast:lasting` application; a missing application at creation remains rejected — [brief](https://github.com/KirkDiggler/rpg-project/issues/1924#issuecomment-8265607454).

## Mistaken

- None observed — [brief](https://github.com/KirkDiggler/rpg-project/issues/1924#issuecomment-8265607454).
