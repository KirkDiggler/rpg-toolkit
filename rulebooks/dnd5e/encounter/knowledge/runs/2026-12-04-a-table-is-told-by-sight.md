# Run — 2026-12-04 — a table step is told to its seats and to those who see one

Slice [rpg-project#1544](https://github.com/KirkDiggler/rpg-project/issues/1544) of story [rpg-project#1458](https://github.com/KirkDiggler/rpg-project/issues/1458), the encounter PR.

## Shipped

- `TableStepDetail.Seats []MemberID` (`json:"-"`): set, with neither `Told` nor `RecordOnly`, a table step is told to the seats and to everyone who sees one of them as the step is appended — [rpg-project#1544](https://github.com/KirkDiggler/rpg-project/issues/1544).
- `Encounter.tableAudience`: the seats plus `Witnesses(seat)` for each placed seat, sorted and once each; `appendTrainAndNotice` asks it per beat, so sight is judged at each step — [rpg-project#1544](https://github.com/KirkDiggler/rpg-project/issues/1544).
- Refusals before anything is appended: `Seats` with `Told` or `RecordOnly` is `ErrInvalidData`; a seat that is not a member is `ErrNotMember`; a seat named twice is `ErrInvalidData` — [rpg-project#1544](https://github.com/KirkDiggler/rpg-project/issues/1544).

## Decided

- A seat that is not placed on the map is told and has no witnesses, so the step is not refused for it — [rpg-project#1544](https://github.com/KirkDiggler/rpg-project/issues/1544).
- The fixture's "walk into sight" is the range of the watcher's own sight changing between two steps, since the audience is the sight answer at the moment of the append and a walk is one way to change it — [rpg-project#1544](https://github.com/KirkDiggler/rpg-project/issues/1544).

## Found

- `Witnesses(seat)` always names the seat itself, so a placed seat is in the audience without being added; the explicit add matters only for an unplaced seat, and no fixture can place nobody, so no test fails when it is dropped — [rpg-project#1544](https://github.com/KirkDiggler/rpg-project/issues/1544).
- Nothing in the sight code fights the definition: sneaking and sight areas count through the one answer, which `TestASneakerUnseenIsNotTold` pins — [rpg-project#1544](https://github.com/KirkDiggler/rpg-project/issues/1544).
- The one pin that moved is the `TableStepDetail` field list in `outcome_test.go`, which gains `Seats`. No other audience, recognition or sharing test changed — [rpg-project#1544](https://github.com/KirkDiggler/rpg-project/issues/1544).

## Mistaken

- none observed
