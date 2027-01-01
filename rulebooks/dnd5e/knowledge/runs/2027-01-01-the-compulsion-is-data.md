# Run — 2027-01-01 — The compulsion is data on the status

This run is the rulebook part of call 21b on story [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949) (rulings in comments 8272633619 and 8288915759). The ruling: a compulsion's shape is data on the status (whom, toward or away, walk or dash, what it does when cornered), one general driver reads it, an author can write "cowed", and Dodge becomes something every creature can do. 21x: ending farther than 30 feet is enough for now, a named gap. 21y: a compelled player's turn is taken for her, and she is told why. No new timing machinery. The run starts from `main` at `1cac9e453` and touches the `rulebooks/dnd5e` module only (`status`, `spells`, `monster`). Nothing here is read yet by resolution, encounter or session.

## Shipped

- **`Compelled` carries its shape as data** (`status/kinds.go`): `By` (whom: `$giver` or a named creature), `Direction` (`toward`, `away`), `Pace` (`walk`, `dash`), `Cornered` (`dodge`, `stand`). `Word` stays, for an act that is more than a walk (grovel) and, until resolution and session read the data, beside every shipped compulsion.
- **The rule** (on `Compelled`): a Direction drives the turn; without one, the Word is an act. The bridge words (`approach`, `flee`, `turned`: `compelWalkWords`) stand beside data only when their data goes their own way.
- **`Game.Check` refuses in words** (`checkCompelled`, `status/decode.go`): a compulsion that compels nothing; a way with nobody to measure from; a word outside each set; a pace or cornered with no direction; a direction without both its pace and its cornered (the Go path now asks what the author path asks: no silent default); an act word (grovel) beside a direction; a bridge word whose direction is the other one (approach toward; flee, turned away). The review's probes are refused at the giving too. The whole-set check writes a compulsion's holes as stand-ins a giving could fill (`standInCompelled`, `status/game.go`), so a hole is not read as empty.
- **The sheet says it** (`sayCompelled`, `status/rows.go`): "compelled to go away from cleric-1, dashing, and to dodge when cornered (turned)". A word-only compulsion reads as before.
- **Turned as data:** away from the giver, dash, cornered dodge (2014 Turn Undead).
- **Command's words as data** (`spells.commandCompulsions`): each option writes its compulsion into the commanded status's new holes (`$direction`, `$pace`, `$cornered`). Approach is toward, walk, stand. Flee is away, DASH, stand: 2014's "by the fastest available means" is a Dash, the reading turned's data takes, and 2014 is primary. Nothing reads Pace yet, so nothing fires differently today; once the driver reads the data, a fled creature Dashes. Open item: rpg-project `ideas/when-things-fire/design.md`, under Open; one word of data if Kirk rules a walk. Grovel is an act (falls prone): it cannot be a way, so its holes are empty and its word carries it.
- **An author's compulsion in a world's words:** the change `compelled: {moves, pace, cornered}`, all three required, no when; whom is the one who gave it. HELD BACK (four lines in `held_back.go`) until resolution and session read the data: a world list refuses it in words; below the line it compiles and reads back off the sheet as data.
- **Any creature can Dodge, the rulebook side:** `monster.CostOfDodge`, one action for every sheet, beside `CostOfDash` and `CostOfDisengage`. The `dodging` status was already holder-agnostic; what stopped a monster was that nothing priced its Dodge, no encounter driver chose it, and no session seam gave it.

## Found

- A Go status can hole only a string field, so commanded's data is three flat holes, not an object. A given commanded without them is refused at the giving, and a SAVED one fails the whole sheet's load (`LoadHeld`, `ReadSheetOf`), not just that status. It bites only a long-lived stack mid-Command across a rebuild; no migration is owed (release wipes data). The fixtures that give commanded by hand move with the follow-on.
- Word and data could both be set with no winner (review m1): the rule above is now enforced as far as it can be while the bridge words live. After resolution reads the data, a rulebook step drops the bridge words and Check refuses any Word beside a Direction.
- A held word's object words (compelled's moves, pace, cornered) are listed in the released table unless each is held back on its own: they are held on their own lines.

## Not here

- Resolution reading the data (`Obey` keeps only the act words), encounter's run flag and cornered Dodge, session's driver passing the data and telling the player why: each named in the PR.
- Halt: not on Command's shipped menu. It is no walk (stays still, no action), so it would be an act word like grovel.
- The path may pass within 30 feet of the turner: 21x, a named gap.
- Turned's "or try to escape from an effect that prevents it from moving" is not in the data: a grappled turned creature would Dodge where RAW tries the escape first. Named beside 21x; `Cornered` can grow an `escape` word later.

## Gates

- Mutants: 36 of 36 killed (`status`, `spells`, `monster`), the review's minors included.
- `go test -race ./...`, `golangci-lint`, `go fmt`, `go mod tidy` clean.
