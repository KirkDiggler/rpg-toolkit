# Run — 2026-12-30 — classes to level 3 s40: a refused choice in player words

Slice [rpg-project#2019](https://github.com/KirkDiggler/rpg-project/issues/2019) of story [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949). Base: `rpg-toolkit` `main` at [`da29f9492`](https://github.com/KirkDiggler/rpg-toolkit/commit/da29f9492).

## Shipped

- One refusal, `choices.notOffered`, now serves every answer a choice did not offer: subclass, cantrip, spell, fighting style, skill, tool, language, and equipment from a category. It replaces eight id-showing sentences. See [rpg-project#2019 rests-on](https://github.com/KirkDiggler/rpg-project/issues/2019#issuecomment-8240649693).

## Decided

- A known thing not offered is named: "Wild Magic is not offered". An answer that is no thing at all is quoted as sent: `There is no subclass called "not-a-thing"`. See [rpg-project#2019 rests-on](https://github.com/KirkDiggler/rpg-project/issues/2019#issuecomment-8240649693).
- A fighting style's name is its rulebook status's title, because the style package names only constants. An equipment bundle has no catalogue, so one the choice does not hold is quoted. See [rpg-project#2019 rests-on](https://github.com/KirkDiggler/rpg-project/issues/2019#issuecomment-8240649693).

## Found

- The shared message at `validation.go:568` served three kinds; six more refusals in the same file each had their own id-showing words. See [rpg-project#2019 rests-on](https://github.com/KirkDiggler/rpg-project/issues/2019#issuecomment-8240649693).
- `session` pins two of the old sentences. They change at its re-pin. rpg-toolkit#3195 merged first, so this PR changes its Wild Magic assertion from `wild-magic` to the new words. See [rpg-project#2019 rests-on](https://github.com/KirkDiggler/rpg-project/issues/2019#issuecomment-8240649693).

## Mistaken

- Nothing this run. See [rpg-project#2019](https://github.com/KirkDiggler/rpg-project/issues/2019).
