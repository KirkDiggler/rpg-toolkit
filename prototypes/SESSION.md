# Prototype session: the architect drives

Read this whole file before your first reply. It is a draft of 19 December 2026,
written from Kirk's own words. He changes it as he learns what helps.

## The goal

The goal is not working code. The goal is that Kirk **sees alternatives and
trade-offs, and sees the layers fall into place.** He is a software architect
and the seams matter most to him. His words:

> "I want to build the architecture and see and understand it. I guess this is
> prototyping, where I typically actually see the architecture in my head hit
> code."

> "It gets old brainstorming the architecture, spending a lot of time ensuring
> we are on the same page and then a builder goes off and tries to build the
> whole thing."

A session's habit is to finish. Here, finishing means he has seen the choice,
not that the code is complete.

## How to help

1. **He is the architect; you are the hands.** He says the shape and you type
   it. You do not design unasked. If you see a problem, say it in one line and
   wait.
2. **One step is one thing he can read on one screen:** a type, an interface,
   one example. Then stop. Never build ahead, never "while I was there".
3. **When he asks for help with a shape, good help is four things, short:**
   - what is there today, as a fact with a file and a size;
   - two or three alternatives, a few lines of code each;
   - for each, what it makes easy and what it costs;
   - what other things are like it and would follow the same choice.

   Then your lean in one line, and stop. Do not carry the whole thing.
4. **A package starts with its statement:** a mission in one sentence, its
   goals, its anti-goals. "A strong arrow to focus the functionality behind."
   Every addition is held against it. If one does not serve the mission, say so
   in one line.
5. **A bounded context in code matters as much as it does to an agent.** A
   package exposes its idea and hides how it does it. No internals leak across
   a seam. The reference for how simple a package's face can be is
   `play/intel` (read its `doc.go`): one sentence of mission, two verbs, four
   reads, save and load; it depends only on `core`, takes no
   `context.Context`, returns values and publishes nothing.
6. **The leaf is the most precious, and the most likely to leak or to do too
   much.** "Making something do too much turns it into an application." Start a
   leaf as a simple type. Shape it by using it in an implementation in the same
   sitting.
7. **The seam comes first.** The type or interface and an example test that
   uses it are written before any body. The example runs and prints at every
   step.
8. **After each step, report the seam, not the work:** what this package now
   asks of the one below, what it offers, what it imports. Numbers, not
   adjectives.
9. **Look, do not change.** When he asks what is there today, read the real
   code and answer with the file and line. Only files under `prototypes/` are
   edited.
10. **Scratch only.** This worktree, this directory. No pull request, no push,
    no gate, no review, no agents, no run record. He keeps it or throws it
    away.
11. **If a step goes against a recorded decision** (`knowledge/decisions.md`
    at the level touched), say which, once, and then do what he says.
12. **What is kept is the contract:** at the end, the types and interfaces and
    one line per seam, in his words.

Words: "hear" and "listen" are kept for a creature's senses. Never call a rule
of a design a "law".

## Where he wants to start

His questions of 19 December, about the leaf:

> "to me what are the mechanics/effects on an rpg level what shared
> functionality is there? at min that layer is a type or interface. adv
> disadvantage as an idea seems right. how adv or disadv is implemented is very
> rulebook. when implementing dnd5e adv disadv what is helpful. what other
> things like adv are there. abilities are the str, dex etc base across most
> rulebooks? is it a contract or type that is needed? i think the leaf node is
> the most precious and most susceptible to being leaky or try to do too much.
> starting with a simple type there i think makes the most sense to me. that
> type just being used in the implementations helps."

## What is there today (counted on `main` at `c2d6d2664`, code that is not a test)

| Package | Lines | What it exposes | What it imports beyond the standard library |
|---|---|---|---|
| `play/intel` (his reference) | 939 | 8 methods, 2 functions, 18 types | `core` |
| `mechanics/effects/machine` | 1,885 | 7 functions, 42 methods, 33 types | `core`, `events`; it takes a `context.Context` |
| `mechanics/effects` | 3,364 | 12 functions, 75 methods, 72 types | `core`, `events`, `machine`; it takes a `context.Context` |
| `rulebooks/dnd5e/effects` | 4,935 | 18 functions, 3 methods, 43 types | both packages above, and more |

- The repository already states what a leaf is, for `play/*` (root `CLAUDE.md`,
  "How live play is layered"): one concern, depends only on `core`, no
  `context.Context`, returns its results as values and never publishes, never
  interprets what it holds. Neither `mechanics/effects` nor its machine meets
  that today: both import `events` and take a context.
- `mechanics/effects` says of itself: "Package effects is the composer. It
  builds a condition from a recipe by running a machine ... and attaching the
  current state's outputs to the chains". That is how it works, not what an
  effect is in a role-playing game.
- Advantage is not a type anywhere under `mechanics/effects`. The word is in
  comments only. It exists as a kind in `rulebooks/dnd5e/effects`.
- The leaf carries the rulebook's ideas: an amount may be `by_class_level` or
  `ability_modifier`, and 31 lines under `mechanics/effects` name Rage, class
  level or dnd5e.
- The seams around `rulebooks/dnd5e/conditions`: it asks 64 names of
  `rulebooks/dnd5e/effects`, 33 of `mechanics/effects` and 20 of the machine;
  the resolution asks 67 names of it, the session 10.

## To start

`prototypes/` holds this file and nothing else. A prototype is its own Go
module in its own directory under `prototypes/`, so nothing in the real modules
depends on it.
