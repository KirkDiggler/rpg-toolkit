# Run — 2026-12-11 — An author can ask for a save when something happens

Slice: the last author-facing step of concentration in [rpg-project#1670](https://github.com/KirkDiggler/rpg-project/issues/1670), slice issue [rpg-project#1712](https://github.com/KirkDiggler/rpg-project/issues/1712). Rules level only.

## Shipped

- `end_on_save` learns three optional settings, each defaulting to what it did: when it asks (`on`: the holder's turn end, or the holder being hurt by a hit that landed and did not drop it, the hits concentration asks on), how hard (a number, or `dc_from: damage`, 10 or half the damage, the higher, only on a hit), and which answer ends it (`ends_on`: a success, or a failure, with the new reason `save_failed`). A part without them saves, asks, describes and says exactly what it did; the giver's `until: { save }` compiles to the same text.
- The question is built through `effects/save_question.go` and carries the part's own cause, never the concentration cause.
- An author's held-back word `save_when: { on, ability, dc, ends_on }`, every field written, once per status, an ending. It says itself.
- The bench follows the consequence a hit's question names for the answer. Three stories.

## Decided

- A composed song is not concentration: its own group, its own cause, and nothing that asks "what is this member concentrating on" sees it.

## Found

- One hit asks two saves in the order the held parts attached to the bus (a slice, so stable): the song's, then the blessing's.
- The resolution treats every follow-up on a hit as a concentration check when it tells the result; a question that is not concentration needs its own telling. That is the next slice.

## Mistaken

- None.
