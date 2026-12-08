# play/pieces — Design (the WHAT)

**Status:** PROPOSED
**Module:** `github.com/KirkDiggler/rpg-toolkit/play/pieces` (package `pieces`)
**Story:** rpg-project#1605, slice S1 (rpg-project#1609). The law is
`ideas/base-game/design.md` in rpg-project (rulings R3, R16, R17, R22).

## Scope

Pieces with a face and a value, where they sit, and who may see them. A source
gives pieces (a die, in v1); a place holds pieces and states who sees them and
how soon after a roll they may be shown; four verbs move pieces and change
faces; a view hands one viewer only what that viewer may see; a sum adds the
stated values. Every place is per player in v1.

**Non-goals (v1):** rolling a die; reading a clock; deciding whose go it is;
decks, finite supplies, deals and draws; matching a pattern; a best subset;
places shared by all players; skills, checks or any rulebook word; event
publication; concurrency safety. Each missing tool waits for the game that
brings it (base-game design R16).

## Rules

- **R1** — The module MUST depend only on `core` and the standard library. It
  MUST NOT import `events`, `dice`, any rulebook, or any `play/` sibling.
- **R2** — No function in this module takes `context.Context`.
- **R3** — Every exported function that takes parameters takes exactly one
  `*XxxInput` struct and guards nil first, returning `ErrNilInput`; mutating
  verbs return `(*XxxOutput, error)`; read-only functions return their value
  and an error. The persistence pair is the family exemption: `ToData()
  BoardData` and `LoadBoard(data BoardData, rules Rules) (*Board, error)`.
- **R4** — Every verb MUST return all `Milestone`s it caused, in causal order,
  in its Output. The module MUST NOT publish or call back.
- **R5** — Verbs MUST be atomic: on a non-nil error, board state is unchanged.
- **R6** — The module MUST NOT read a clock. Every time (`RollInput.At`,
  `RevealInput.At`) is handed in by the caller. A place's shown-after rule
  compares those handed-in times only.
- **R7** — The module MUST NOT contain randomness. Every face arrives from the
  caller (`RollInput.Faces`, `TurnInput.Face`).
- **R8** — Dynamic state MUST round-trip via `ToData` and `LoadBoard` (plain
  JSON-serializable structs, no behavior). `Rules` is configuration: it is
  re-supplied to `LoadBoard` and MUST NOT serialize.
- **R9** — `LoadBoard` MUST reject state no verb can produce, wrapping
  `ErrInvalidData`: no players, a zero or repeated player, a place the rules do
  not name or that is missing or repeated, a piece of an unknown source, a face
  outside its source and not `NoFace`, a fill time on a place never filled, a place marked filled with a zero fill time, or
  pieces that do not add up to what each player started with.
- **R10** — Instances are not safe for concurrent use (family convention).

## Rules (the configuration type)

`Rules` is `Sources`, `Places` and `Start`. A `Face` is a `Name`, a `Value`
and `Marks` the module never reads. `Value` is a plain int: 0 is a real value,
and no value is ever defaulted or inferred from a name. `New` and `LoadBoard`
reject with `ErrBadRules`, naming the field: an empty or repeated face
`Name`, a source with no faces, an unknown `Kind` or `Seen`, a negative
`ShownAfterSeconds`, a holding naming a missing source or place, a
non-positive `Count`, and an empty or repeated source or place `ID`.

## State

Per player, per place: an ordered list of `Piece{Source, Face}` (`Face`
indexes the source's faces, or is `NoFace`), and when a roll last filled the
place. New players hold the `Start` holdings, faceless.

## Verbs

- `Roll` moves every piece in the `From` places, in order, to `To`, and gives
  piece i the face `Faces[i]`; `len(Faces)` must equal the pieces moved
  (`ErrBadFaces`) and each face must be in range (`ErrBadFace`). It stamps `To`
  as filled at `At`. Milestone `rolled`, `Faces` the faces handed in.
- `Reveal` moves every piece in `From` to `To`. It is refused with
  `ErrTooSoon` when `At` is before the time `From` was filled plus its
  `ShownAfterSeconds`. A place never filled by a roll has no wait.
  Milestone `revealed`.
- `Move` sends the picked indexes of `From` to `To` in pick order, and the
  unpicked to `Rest` when set; `ErrBadPick` on range or repeat, `ErrBadPlace`
  when `To` or `Rest` is `From`. It takes `At`: pieces may not leave a place
  still inside its shown-after wait, refused with `ErrTooSoon`, because the
  wait is a rule of the place and no verb carries pieces out of it early.
  Milestone `moved`.
- `Turn` changes one piece's face and returns the old one in `TurnOutput.From`.
  Milestone `turned`, `Faces` the old face then the new. Whether a turn was
  allowed or noticed is the composition's. A turn inside a wait is allowed: it
  moves nothing out.
- `Roll`, `Reveal` and `Move` refuse a zero `At` with `ErrBadTime`, naming the
  field: a zero time would silently void the wait.

Milestones carry the whole truth, hidden faces included (a rolled cup, a
turned face). Like `Pieces` they are for the host, never for a viewer; what a
viewer may see comes only from `ViewFor`.

## View

`Pieces` is the whole truth of a place, for the host. `ViewFor` is what one
viewer may see: every place shows a `Count`, and `Pieces` is nil unless the
place is `SeenEveryone`, or `SeenOwner` and the viewer is that player, and is
always nil for a `CountOnly` place. `SeenNobody` shows no one. A viewer need
not be a player. `Sum` adds the stated `Value` of each piece's face and
refuses a piece with no face with `ErrBadFace`.

## Errors

`ErrNilInput`, `ErrBadRules`, `ErrBadPlayer`, `ErrBadPlace`, `ErrBadFaces`,
`ErrBadFace`, `ErrBadPick`, `ErrBadTime`, `ErrTooSoon`, `ErrInvalidData`. Every returned
error wraps exactly one.
