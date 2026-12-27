# Run — 2026-12-27 — The resolution carries statuses only

PR [rpg-toolkit#3137](https://github.com/KirkDiggler/rpg-toolkit/pull/3137) of [rpg-project#1859](https://github.com/KirkDiggler/rpg-project/issues/1859), designed in [rpg-toolkit#3134](https://github.com/KirkDiggler/rpg-toolkit/pull/3134). It pins the leaf ([rpg-toolkit#3135](https://github.com/KirkDiggler/rpg-toolkit/pull/3135)), the rules ([rpg-toolkit#3136](https://github.com/KirkDiggler/rpg-toolkit/pull/3136)) and the encounter ([rpg-toolkit#3138](https://github.com/KirkDiggler/rpg-toolkit/pull/3138)) at pushed commits.

## Shipped

- Every door resolves on held statuses alone: the courier carries each hearing, and no condition is attached, published or read — [rpg-toolkit#3137](https://github.com/KirkDiggler/rpg-toolkit/pull/3137).
- Every call is given the game (`ErrNoGame`), `StabilizationTargets` included; `WorsenSkillRoll`, which loads no sheet, is the one call without it — [review thread](https://github.com/KirkDiggler/rpg-toolkit/pull/3137#discussion_r5067733980).
- A cast is one door: a save delivers at most one effect, and only to its target (`statusCarried`) — [rpg-toolkit#3137](https://github.com/KirkDiggler/rpg-toolkit/pull/3137).
- A relocate's place is the giving's (`GiveStatusInput.Place`); the keeper's record of a kept giving carries none — [rpg-toolkit#3137](https://github.com/KirkDiggler/rpg-toolkit/pull/3137).
- A reaction's outcome carries the origin its giving recorded (`ReactionOutcome.Origin`) — [rpg-toolkit#3137](https://github.com/KirkDiggler/rpg-toolkit/pull/3137).
- A broken world status is refused, loudly, at every giving door (`status.ErrBroken`) — [rpg-toolkit#3137](https://github.com/KirkDiggler/rpg-toolkit/pull/3137).
- A yes is charged only when it lands: every door that resumes a frozen offer pays through `payIfLands`, which charges nothing when the offering status is no longer held — [review thread](https://github.com/KirkDiggler/rpg-toolkit/pull/3137#discussion_r5067733968).
- The README, ARCHITECTURE, AGENTS and package doc, the four drawings and the proof rows this module broke, are brought to the code — [review](https://github.com/KirkDiggler/rpg-toolkit/pull/3137#pullrequestreview-6522921946).

## Decided

- The activated beat of a status telling is an identity, not a source: `encounter.ActivationIdentity` has no origin, so `StatusAct` carries none — [rpg-toolkit#3137](https://github.com/KirkDiggler/rpg-toolkit/pull/3137).
- A payment asks the payer's statuses nothing, so a blessed payer pays with or without the caster handed in; the twin that waited for the legacy refusal is converted to pin that (`TestTwinPayAsksNoCasterOfABlessedPayer`) — [review thread](https://github.com/KirkDiggler/rpg-toolkit/pull/3137#discussion_r5067733941).
- The twin of the legacy two-phase delivery is deleted: a giving is one courier step, so no source can leave a delivery unfinalized, and the claim has no counterpart — [review thread](https://github.com/KirkDiggler/rpg-toolkit/pull/3137#discussion_r5067733948).
- `ErrStatusesUnheard` and `ErrWardUnreadable` are deleted: nothing returns either — [review thread](https://github.com/KirkDiggler/rpg-toolkit/pull/3137#discussion_r5067733972).

## Found

- A yes to an offer whose status ended while the pause waited spent the reactor's reaction and did nothing; now it is neither charged nor told (`AnswerLandsTestSuite`) — [review thread](https://github.com/KirkDiggler/rpg-toolkit/pull/3137#discussion_r5067733968).
- Two copies at one address (one name, one link) are reachable: two givers' Sanctuaries given with no link stand side by side, as its recast ending replaces only by giver. The courier fires an answer back at the first copy by name and link (`courier.fireBack`), so the second copy's ask is heard by the first. It is unobservable at this head: Sanctuary is the one rulebook status that stacks and asks, and either copy answers a failed save alike (`TestEitherCopyAnswersAFailedSaveAlike`). A status whose answer read its own copy would need the address to carry `status.GivenKey` — [rpg-project#1932](https://github.com/KirkDiggler/rpg-project/issues/1932), [review thread](https://github.com/KirkDiggler/rpg-toolkit/pull/3137#discussion_r5067733979).
- The courier calls none of the leaf's `Fire`, `Give`, `End`, `HearAt` or `pools.Apply`; it uses only the leaf's types and values — [rpg-toolkit#3135](https://github.com/KirkDiggler/rpg-toolkit/pull/3135).
- The legacy effects-package concentration part still appends a follow-up question on a hit, and resolution reads none; the `concentrating` status asks its own save — [review thread](https://github.com/KirkDiggler/rpg-toolkit/pull/3137#discussion_r5067733935).
- `docs/architecture/draw` is its own module, and this PR changes it beside the resolution module, against the one-module-per-PR rule, because the check fails on what this module removed — [review](https://github.com/KirkDiggler/rpg-toolkit/pull/3137#pullrequestreview-6522921946).

## Mistaken

- Three fail-closed lines had no test leaning on them: an `End` naming neither status nor link (it would have ended every status its holder holds), a `MakeAttack` at a door without the hook (`ErrStepNotHere`), and the resume's held-status guard. Each is pinned now, and each pin was proven by mutation — [review thread](https://github.com/KirkDiggler/rpg-toolkit/pull/3137#discussion_r5067733953).
- The README, ARCHITECTURE and package doc went on describing the deleted machinery after the code moved, and the architecture check was not run before the PR was posted — [review](https://github.com/KirkDiggler/rpg-toolkit/pull/3137#pullrequestreview-6522921946).
- Two twins skipped on every run without being declared, beside the two that were — [review thread](https://github.com/KirkDiggler/rpg-toolkit/pull/3137#discussion_r5067733941).
- A first counterpart test on Command could not fail, because Command's own status has no free hole; it was rebuilt on True Strike's status carried by Command's save — [rpg-toolkit#3137](https://github.com/KirkDiggler/rpg-toolkit/pull/3137).
