# Run — 2026-12-15 — the session arms and scales a count

Slice [rpg-project#1793](https://github.com/KirkDiggler/rpg-project/issues/1793) of [rpg-project#1670](https://github.com/KirkDiggler/rpg-project/issues/1670). Base: `rpg-toolkit` `main` at [`c1005d4fe9ff8e6acd2f2f4200943da19cb87153`](https://github.com/KirkDiggler/rpg-toolkit/commit/c1005d4fe9ff8e6acd2f2f4200943da19cb87153).

## Shipped

- The one landing applies the resolved round-count list and the announcer returns the lapse's count and cause; the existing ending path tells it without changing the audience — [rpg-project#1793](https://github.com/KirkDiggler/rpg-project/issues/1793).
- Played YAML runs cover both words, fresh and ignored cups, free roam and fight rounds, a rest jump, a cold manager, restarts, keeper versus receiver, used things and state grants; the missing-record and batch tests cover the seam's guards — [rpg-project#1793](https://github.com/KirkDiggler/rpg-project/issues/1793).

## Decided

- The session applies the rules' count changes after every landing, in order · options: only after a status giving (coffee can arrive by a cast or a used thing); the encounter reading the resolution's answer itself (the encounter never sees a status) · because: the session is the one party holding both, and it already arms a giving's own count for the same reason — [rpg-project#1793](https://github.com/KirkDiggler/rpg-project/issues/1793).

## Found

- A giving's own record has the application ID as its exact address source; session now relies on that in two places (ordinary restart and count labels), although the rules do not state it as a promise, and the resolution documents it for an ordinary receiving answer; encounter's timer status is a saved label, not a rule input — [rules construction](https://github.com/KirkDiggler/rpg-toolkit/blob/rulebooks/dnd5e/v0.315.0/rulebooks/dnd5e/conditions/application.go#L254-L277), [resolution address](https://github.com/KirkDiggler/rpg-toolkit/blob/rulebooks/dnd5e/resolution/v0.113.0/rulebooks/dnd5e/resolution/give_status.go#L194-L202).
- Item and table previews drop their unlanded answers on purpose and re-ask after payment/acceptance; a declined, ignored or refused giving publishes no fresh cup. Later semantics for starts-over givings and statuses that hold nothing stay with call 103 — [provider's observed cups](https://github.com/KirkDiggler/rpg-toolkit/pull/3046).
- The encounter's immediate announce runs on the same unsaved scope and the plain and fenced store guarantees are unchanged; a plain sheet saved before a later failure can be durable, but an announcer error does not persist the mutated encounter. The original boundary output still carries the counts when the landing takes saves and endings from its outcome instead — [base landing](https://github.com/KirkDiggler/rpg-toolkit/blob/c1005d4fe9ff8e6acd2f2f4200943da19cb87153/rulebooks/dnd5e/session/land.go#L120-L198).
- One round passes between naturally fresh cups: the played sequence is 10→5, then 4→2 after the mark lapses. In the same round the second ignored cup never scales again. The row reason stays raw at the session boundary — [rpg-project#1793](https://github.com/KirkDiggler/rpg-project/issues/1793).

## Mistaken

- A new fight test initially compared high-water to an increment on the fight-local display clock, and a new kept-story test conflated the keeper's record and the receiver's benefit. The corrected tests prove the world deadline through EndTurn and one removal per affected member, as the existing kept-duration control already expects — [rpg-project#1793](https://github.com/KirkDiggler/rpg-project/issues/1793).
