# Who hears a missed examination

## Shipped
- [Interaction ownership audit](https://github.com/KirkDiggler/rpg-api/issues/1049): examine the shipped altar with a low roll, check the actor's verdict, and read the narration as actor, witness and absent member.

## Decided
- Fork the existing passage play at the altar before anyone learns the successful answer, rather than repeating [the API's castle walk](https://github.com/KirkDiggler/rpg-api/blob/a1ddae17/internal/integration/session/interact_acceptance_test.go).

## Found
- The existing [successful examination](https://github.com/KirkDiggler/rpg-toolkit/blob/41348d6e/rulebooks/dnd5e/session/castle_interact_test.go) and a failed check both publish addressed narration, but choose different authored replies.

## Mistaken
- A passing test for the successful row did not protect the failed sentence that the [API walk](https://github.com/KirkDiggler/rpg-api/issues/1049#issuecomment-7494164712) was locking.
