# Run — 2026-12-31 — Classes to level 3: a fight's start gives surprise, and leaving takes it away

Slice [rpg-project#2066](https://github.com/KirkDiggler/rpg-project/issues/2066) (and #2069's yet_to_act) of story [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949). Base: `main` at [`a67522c75`](https://github.com/KirkDiggler/rpg-toolkit/commit/a67522c75).

## Shipped

- **The giver.** At each `combat_started`, after `fight_start` is heard, the subject is given `yet_to_act`, and `surprised` as well when `Boundary.Surprised` says so (`partGive`, [boundary_statuses.go](../../boundary_statuses.go)). Both go through the courier's one landing (`giveOne`, which reaches `takeStatus` and asks `Holdable`).
- **`left_fight` at a fight's end:** heard at every `combat_ended` subject after `fight_end` (`partLeft`, [boundary_statuses.go](../../boundary_statuses.go)).
- **`left_fight` at a leaver:** a new crossing kind, `leftFight` ("left_fight"), declared here before the encounter names it, as `relocated` and `combat_started` were. It is heard at its subject alone and publishes nothing on the bus ([boundary.go](../../boundary.go)).
- **The facets:** `target_surprised` and `target_yet_to_act` are set on every attack, Yes when the target holds the status and No otherwise, and left out with no courier (`statusTargetHolds`, [status_facts.go](../../status_facts.go)).

## Decided

- **The giving's details** ([rests-on](https://github.com/KirkDiggler/rpg-project/issues/2066#issuecomment-8260515510)):
  - it is given by the subject itself, because nobody gives a fight's start;
  - its origin is the status's own ref, because no origin kind names a fight;
  - it is given under no link.
- **A subject the call was not handed is given nothing, as it hears nothing.** A host passes over a creature with no sheet, and time passing is never refused for it ([surprise_giver_test.go](../../surprise_giver_test.go)).
- **Leaving a fight that goes on is a crossing, not a settlement fact handed in.** The encounter already crosses `combat_started` for a joiner, so a leaver's crossing is its match. Its encounter half is the next PR ([rests-on](https://github.com/KirkDiggler/rpg-project/issues/2066#issuecomment-8260515510)).

## Found

- **A giving cannot pause.** Its `Given` is heard sealed, so an offer met there is passed over and told, never a pause ([surprise_giver_test.go](../../surprise_giver_test.go)).
- **Mutants, all 15 killed** (two first survived; then the facet test split which status each creature holds):
  - no surprised;
  - everyone surprised;
  - no yet_to_act;
  - the wrong origin;
  - no giving;
  - no `left_fight` at a fight's end;
  - `left_fight` before `fight_end`;
  - the leaver hearing `fight_end`;
  - `left_fight` said as `fight_end`;
  - the two facets swapped (two mutants);
  - facets with no courier;
  - always Yes;
  - a subject not handed in refused;
  - the giving routed to the hearing.
- **Session against this resolution** (`feat/1949-session-integration`): 4142 pass, 91 fail, against 4234 pass, 0 fail on main's resolution. Every failure is a transcript or beat pin that now meets `yet_to_act` or `surprised` given or ended; none is an error. That goes on the integration list ([status.md](../../../../../docs/status.md)).

## Mistaken

- My first giver refused a subject not handed in. Session's own boundary cast passes over sheetless monsters and world NPCs, so that refusal would have refused time passing; the giver now gives nothing to such a subject ([surprise_giver_test.go](../../surprise_giver_test.go)).
