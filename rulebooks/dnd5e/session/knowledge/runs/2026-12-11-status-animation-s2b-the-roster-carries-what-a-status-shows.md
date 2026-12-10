# Run — 2026-12-11 — status animation S2b the roster carries what a status shows

Slice [rpg-project#1722](https://github.com/KirkDiggler/rpg-project/issues/1722) of story [rpg-project#1715](https://github.com/KirkDiggler/rpg-project/issues/1715). Base: `rpg-toolkit` `main` at [`4f152e3c4`](https://github.com/KirkDiggler/rpg-toolkit/commit/4f152e3c4).

One line per entry. Every line ends with a link: a PR, an issue comment, a commit, or a design section anchor. This file rides on the work PR, under the `knowledge/runs/` of the lowest directory that contains everything the PR changed. The ingest reads it once and adds a `processed:` line at the top; nobody else edits it after merge.

## Shipped

- The session answers the encounter's `StatusShows` on the value installed as the conditions seam, from each sheet's `SeenAs`, and `PublicMember` carries `StatusActivityRef` and `StatusVisualRefs` for creatures and players, from the viewer's sight testimony, and from the viewer's own sheet on the viewer's own row — [issue 1722](https://github.com/KirkDiggler/rpg-project/issues/1722).

## Decided

- A sheet that cannot be read, a door, a monster with no sheet and a player with no stored sheet are left out of the answer rather than refused, as `Conditions` leaves them as unknown, because every path that plays such a sheet refuses it strictly and a refusal here would fail every sight refresh — [rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/1722#issuecomment-7602407969).
- `SeenAsOutput` joins the allow-list of pure readers `TestSessionConstructsNoCheck` keeps, because the seam reads two plain ids out of the sheet's own answer and builds and runs no condition — [rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/1722#issuecomment-7602407969).
- No new re-check path in this slice: the existing condition freshness re-check is proven by tests for a giving to a creature and to a player, and an ending with a fight's end on a creature and on a player. An ending on a player by a rest is NOT proven: the roster is right and the watcher is told no sight change, ruled out of this slice — [issue 1725](https://github.com/KirkDiggler/rpg-project/issues/1725), [ruling](https://github.com/KirkDiggler/rpg-project/issues/1722#issuecomment-7602699982).

## Found

- A giving, and an ending with a fight's end, re-capture the watchers and tell each who sees the member a sight change through `recheckChangedConditions`; a status that ends on a player by a rest does not tell the watcher (the verb's own sight refresh captures it silently first), and a change that leaves the set of held (ref, source) addresses the same draws no re-check — [issue 1725](https://github.com/KirkDiggler/rpg-project/issues/1725), [rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/1722#issuecomment-7602407969).
- The gatehouse's guard stands out of a fighter's reach, so a fight-ended status is shown on the sparring guard — [rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/1722#issuecomment-7602407969).

## Mistaken

- The `Rests on` comment was posted after the first code was written, not before; the facts it states were checked against the code and the tests — [rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/1722#issuecomment-7602407969).
