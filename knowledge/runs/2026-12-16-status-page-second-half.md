# Run — 2026-12-16 — Statuses and effects, second half as built

Slice [rpg-project#1807](https://github.com/KirkDiggler/rpg-project/issues/1807) of [rpg-project#1670](https://github.com/KirkDiggler/rpg-project/issues/1670). Base: `rpg-toolkit` `main` at [`caf27e002`](https://github.com/KirkDiggler/rpg-toolkit/commit/caf27e002cf6239c995ef5854eee21d50978d255).

## Shipped

- Six source-checked drawings of givings, saves, restrictions, endings, display and composition; the component guide puts each drawing beside its key and folded proof — [component guide](../../docs/architecture/components/rulebook-dnd5e-status-effects.md).
- The first half's two-record explanation and glossary distinguish a giving that leaves records from one that attaches none — [one giving, two records](../../docs/architecture/components/rulebook-dnd5e-status-effects.md#one-giving-two-records).

## Found

- Long rest is refused inside a run. Join and Launch can take one on first admission, but use only the recovered and changed character sheets, so no one is told what ended — [rest validation](../../rulebooks/dnd5e/session/rest.go), [first admission](../../rulebooks/dnd5e/session/write.go), [launch](../../rulebooks/dnd5e/session/launch.go).
- The reporting path passes the ending reason code unchanged; `SayEndReason` supplies plain words but has only test callers — [reason renderer](../../rulebooks/dnd5e/effects/say_part.go), [ending names](../../rulebooks/dnd5e/resolution/ended_names.go).
- Damage-path follow-up saves do not pause for a reaction; the concentration follow-up's nested contest cannot suspend — [damage follow-ups](../../rulebooks/dnd5e/resolution/damagetaken.go).
- Free roam does not announce turn ends, so a status cannot ask for a turn-end save there — [rpg-project#1803](https://github.com/KirkDiggler/rpg-project/issues/1803).

## Mistaken

- Review found that a test's historical name did not describe its nine allowed encounter methods, the rest test covered only a short rest, the glossary defined follow-up twice, and the hit-save guard excludes a drop to zero. The guide distinguishes recorded audiences from shared reading, and the redraws connect the parts that ask and the checks that consume the four sheet answers — [component guide](../../docs/architecture/components/rulebook-dnd5e-status-effects.md).
- The reference art treated cures, hits and casts as unreported endings and a standalone save as a cast with no caster. The base reports incidental removals and has an independent `SaveResult` act body — [landing](../../rulebooks/dnd5e/session/land.go), [act folding](../../rulebooks/dnd5e/session/act_family.go).
- The reference art put `Imposed` on the strike itself. The strike carries `Conditions`; each `ConditionOutcome` carries the imposed results and optional contest — [strike shapes](../../rulebooks/dnd5e/resolution/strike.go).
