# Statuses are data: what merged

Shipped. Read off `main` on 2026-12-28. The law is [design.md](design.md);
this page records only what merged and what differed from the plan.

## Tags

| module | tag | pull request |
|---|---|---|
| `mechanics/effects` | `mechanics/effects/v0.10.0` | [#3135](https://github.com/KirkDiggler/rpg-toolkit/pull/3135) |
| `rulebooks/dnd5e` | `rulebooks/dnd5e/v0.326.0` | [#3136](https://github.com/KirkDiggler/rpg-toolkit/pull/3136) |
| `rulebooks/dnd5e/encounter` | `rulebooks/dnd5e/encounter/v0.349.0` | [#3138](https://github.com/KirkDiggler/rpg-toolkit/pull/3138) |
| `rulebooks/dnd5e/resolution` | `rulebooks/dnd5e/resolution/v0.116.0` | [#3137](https://github.com/KirkDiggler/rpg-toolkit/pull/3137) |
| `rulebooks/dnd5e/session` | `rulebooks/dnd5e/session/v0.302.0` | [#3139](https://github.com/KirkDiggler/rpg-toolkit/pull/3139) |
| rpg-api | on `dev` | [rpg-api#1417](https://github.com/KirkDiggler/rpg-api/pull/1417) |
| rpg-dnd5e-web | on `dev` | [rpg-dnd5e-web#1645](https://github.com/KirkDiggler/rpg-dnd5e-web/pull/1645) |

## What landed

- The leaf: `Status`, `Held`, `Ask`, `Hear`, pools, endings with a reason.
- The root: the 5e kinds, the rulebook's statuses as Go values in eleven
  families, the author's word table and its compiler, a game joined from
  the rulebook and a world's list, inert loading, origins, a spell's reach,
  places and senses. The `conditions`, `dnd5e/effects` and
  `monstertraits` packages are gone.
- The courier: one path, every call given the game; offers that pause;
  places heard on every door and on each world round.
- The encounter: a sighting's rows carry what each status was given with;
  a version 5 site's `areas:`; a site names statuses by id only.
- The session: the world's list asked of the host on every verb; the
  site's names judged at content check and launch.
- rpg-api: a world's list stored by world, with `AuthoringService`
  put, delete, list, export and import; the dev world seeded with the
  castle's five statuses by `sandboxseed` fixture `world-statuses`
  (`world-exports/the-mad-king.statuses.yaml`).
- The web: the status words the server sends.

## Where it differed from the plan

- **Site statuses went away.** The plan had sites writing status words and
  an interim list gathering them. Rulings R83, R101 and R102 moved every
  word to the world's list; a site names ids only.
- **A world's list is stored by the host, not in the game**, and shared
  by export and import (R101, R103), not by a starter list in the server.
- **Authored places were built inside the wave** as `areas:` (R98), with
  the world round they needed.
- **Counts tick on the holder's clock** (R99), and a spell's time no
  longer ends with its fight (R104).
- **The leaf's legacy composer and `machine` package were not deleted**
  (the plan's last task): nothing outside `mechanics/effects` imports
  them, and they still sit there.

## The executed plans

`plan.md`, `courier-plan.md`, `session-plan.md` and the wave's status page
were the working record while the wave was built. They are read at the
branch's head before this page replaced them:
[a6d6c206](https://github.com/KirkDiggler/rpg-toolkit/tree/a6d6c20694bc9e442dfb20bcbbeb695aeafd9977/docs/ideas/statuses-are-data).
