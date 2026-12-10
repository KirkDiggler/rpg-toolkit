# Run — 2026-12-10 — A held status can ask for a save at each of its holder's turn ends

Slice: step 11 of [rpg-project#1670](https://github.com/KirkDiggler/rpg-project/issues/1670), slice issue [rpg-project#1694](https://github.com/KirkDiggler/rpg-project/issues/1694). The RULES half: the roll in the game is the next slice, in `resolution`; here the bench rolls a bare die the story gives.

## Shipped

- `events.TurnEndChecksTopic` / `TurnEndChecksEvent{SubjectID, Round, FollowUps}`: a pointer topic beside `TurnEndTopic`, in the form of `DamageTakenTopic`. `TurnEndTopic` and `TurnEndEvent` are unchanged. Nothing in the game publishes it yet.
- `FollowUp.OnSuccess Consequence`, zero by default: what a passed check does.
- The part `end_on_save` (`{"ability":"con","dc":13}`), hand-written beside a one-state recipe as concentration's damage reaction is: at its HOLDER's turn end it appends one follow-up (saver, ability, difficulty, `OnSuccess` naming its giving's owner with the reason `saved`; a failure does nothing). It ends only by its owner being removed. Bound on its giving's own coordinator, as concentration is.
- The giver's word `until: { save: { ability, dc } }` (`status.Until.Save`), beside `rounds` and `turns`; it says itself; `saved` reads "its holder made the saving throw".
- Three stories (`she_throws_it_off`, `the_count_runs_out_first`, `the_save_is_kept_through_a_save_and_a_load`) with a bench that rolls the dice a story gives.

## Decided

- At one turn's end the turn's end is published first and the asking second, so a `duration` part counts (and may end the giving, detaching the asking) before anything is asked.
- The recipe has one state: the part ends by its owner being removed, which ends the whole giving, so it has no transition of its own.
- The cause of the question is `SaveTriggerFeature` with the giving's origin ref.

## Found

- Every reader and builder of `FollowUp` and `Consequence` builds with keyed literals, and both hold slices so none is comparable: the new field breaks none.

## Mistaken

- None.
